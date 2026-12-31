// Package build is `oro build`: an Oroboros program made an artifact.
//
// It follows the entry file's imports, stages the export named `main`, emits
// one complete source file, and hands it to the host's own toolchain, which is
// declared in the target file as data, like everything else (docs/spec/build.md).
package build

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/java"
	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// Options are what a build is asked.
type Options struct {
	Targets, Path string // the folders of target declarations, and of modules
	Src, Target   string
	Out           string // the artifact, the source's stem where it is empty
	IR            string // a file for the IR's text, or the reason to FILE.err; it changes nothing that is built
	BigRepr       string // `limbs` or `host`, in place of what the target declares
	Checked, Keep bool
	Draft         bool         // a draft (ADR 0321), checked too
	ToRun         bool         // the artifact is for this machine to run, now
	Orders        *emit.Orders // where it is not nil, an order drawn for a program's processes (ir/orders.go), and what is learned of them
	Notes         io.Writer    // where what the compiler remarks is written, standard error where nil
}

// Run builds o.Src, and says what was wrong with it.
func Run(o Options) error {
	return compile(o, func(string) {})
}

// compile builds o.Src on the part of the target it mentions, and under ORO_PART a refused one on the whole again, to see that the two say one thing (emit/loadpart.go). A remark is never written
// to standard output, which is the program's where it is run at once (`oro run`); emitted is told the code made.
func compile(o Options, emitted func(code string)) error {
	if o.Notes == nil {
		o.Notes = os.Stderr
	}
	part, err := buildOn(false, &heldNotes{to: o.Notes}, o, emitted)
	if err != nil && part {
		of := err
		_, err = buildOn(true, &heldNotes{to: o.Notes}, o, emitted)
		emit.PartRefused(o.Src, of, err)
	}
	return err
}

// heldNotes keeps what a compile notes until its code is made, a refused compile on a part noting nothing; from then on, and at a refusal of the whole, what is noted is written.
type heldNotes struct {
	to   io.Writer
	said []byte
	made bool
}

func (h *heldNotes) Write(b []byte) (int, error) {
	if h.made {
		return h.to.Write(b)
	}
	h.said = append(h.said, b...)
	return len(b), nil
}

func (h *heldNotes) release() {
	if !h.made {
		h.made = true
		_, _ = h.to.Write(h.said)
	}
}

// buildOn is one build, on the whole target or what src mentions of it; part is whether something was left out and the program's code is not yet made, so that an error is a refusal the whole may take back.
func buildOn(whole bool, notes *heldNotes, o Options, emitted func(code string)) (part bool, err error) {
	src, target, out, path, keep, checked := o.Src, o.Target, o.Out, o.Path, o.Keep, o.Checked || o.Draft
	layers, err := emit.SearchPath(src, o.Targets)
	if err != nil {
		return part, err
	}
	tg, part, err := emit.LoadTargetFor(whole, src, target, layers, libDirs(src, path))
	if !part {
		defer notes.release()
	}
	if err != nil {
		return part, err
	}
	// WHICH CODE GENERATOR COMPILES THIS TARGET, asked of the TARGET and not of
	// the flag, and asked HERE so a target that cannot answer is refused before
	// anything is reduced (target-system.md §1.1).
	backend, err := tg.ResolveBackend()
	if err != nil {
		return part, err
	}
	if backend == emit.OwnPrinter && o.ToRun {
		return part, fmt.Errorf("target %q has a printer of its own, and nothing here runs what it writes: `oro gen` writes it", target)
	}
	// AN OVERRIDE, NOT A DECISION. The target declares which representation it
	// prefers, because that declaration is a measurement somebody took. This
	// exists so the alternative can be measured on the same program, and so the
	// two can be checked against each other — a change of storage that changed
	// an answer would be ADR 0009's rule broken at the representation boundary.
	if o.BigRepr != "" {
		if o.BigRepr != "limbs" && o.BigRepr != "host" {
			return part, fmt.Errorf("-big-repr is `limbs` or `host`, got %q", o.BigRepr)
		}
		tg.BigRepr = o.BigRepr
	}
	tg.Orders = o.Orders
	if tg.Build == "" && tg.Artifact == "" {
		return part, fmt.Errorf("target %q declares neither `build \"cmd\"` nor `artifact \"file\"`, so it can "+
			"emit source but not produce a deliverable; use `oro gen` instead", target)
	}
	text, err := os.ReadFile(src)
	if err != nil {
		return part, err
	}
	// A TARGET FRAGMENT IS NOT A PROGRAM. `provides TARGET PATH { … }` is read by
	// the target loader — a fragment of the model written where the library
	// lives — so a file that says nothing else has nothing to emit, and saying so
	// beats reporting its first word as unexpected.
	if core.IsFragment(string(text)) {
		return part, fmt.Errorf("%s is a target fragment — it declares provides … and nothing else, "+
			"so there is no program here to build", src)
	}
	// THE PROGRAM, READ IN J (spec/j.md, ADR 0068).
	forms, err := core.ReadCompiled(string(text), src, filepath.SplitList(path))
	if err != nil {
		return part, fmt.Errorf("%s: %w", src, err)
	}
	// THE LLVM LAYER'S PARAMETER IS IN SCOPE OF THE RUN (ADR 0093): the entry is
	// composed with Σ_OS's exit below, so its module is loaded with the program.
	if b, _ := tg.ResolveBackend(); b == "llvm" {
		forms = append([]core.Form{{Kind: "use", Name: "llvm/os", Alias: "#llvm-os"}}, forms...)
	}
	entry := ""
	var fA *ir.Func
	var leg *ir.Legality
	// THE EVALUATOR (docs/spec/eval.md, ADR 0203), the compiler since step 5(d); the old one's route went at 5(e1)
	r, err := core.LoadResolved(forms, core.SearchPathOf(src, libDirs(src, path)), tg)
	if err != nil {
		return part, fmt.Errorf("%s: %w", src, err)
	}
	var beside []*ir.Func
	if o.Draft {
		r.Draft = &core.Draft{}
	}
	if fA, beside, leg, entry, err = eval.Run(tg, r, checked, func(n string) { fmt.Fprintln(notes, "note:", n) }); err != nil {
		if fe := (*eval.FileError)(nil); errors.As(err, &fe) { // a loading refusal says the file
			return part, eval.Told(tg, r, "oro", checked, fmt.Errorf("%s: %w", src, err))
		}
		return part, eval.Told(tg, r, "oro", checked, err)
	}
	if leg.Ops > 0 || leg.Loops > 0 {
		fmt.Fprintf(notes, "note: %d of %d integer operations bounded; "+
			"%d of %d loop(s) proven terminating\n",
			leg.Proven, leg.Ops, leg.Halts, leg.Loops)
	}
	// BOUNDED BY DEFAULT (ADR 0019). `-checked` is the second escape: the IR
	// has written `trap` where the proof failed.
	if checked {
		// SAID, NOT ONLY DONE: an operation `-checked` turned into a trap is one
		// the compiler did not prove, and a caller that asked for the trap may
		// still need to know it was taken — the differential harness holds every
		// case to being proven unless it declares otherwise. The line is stable.
		// An operation neither proven nor trapped is refused (finding 93).
		if err := leg.CheckedRefusal(entry, tg); err != nil {
			return part, err
		}
		if leg.Proven < leg.Ops {
			closed := ""
			if leg.Closed > 0 {
				closed = fmt.Sprintf("; %d more closed on the word under them (Lemma C)", leg.Closed)
			}
			by := "-checked"
			if o.Draft {
				by = "a draft"
			}
			fmt.Fprintf(notes, "note: %s: %d of %d integer operation(s) are traps, not proofs%s\n",
				by, leg.Ops-leg.Proven-leg.Closed, leg.Ops, closed)
		}
	} else if err := leg.Refusal(entry, tg); err != nil {
		return part, err
	}
	if err := leg.SizeRefusal(entry, tg); err != nil {
		return part, err
	}
	if s := o.Orders.Said(); s != "" {
		fmt.Fprintln(notes, "note: "+s)
	}
	// DIVISION BY A POWER OF TWO IS A SHIFT (ir/shift.go, cmd/gen).
	if shifts := ir.SelectShifts(tg, fA); shifts > 0 {
		fmt.Fprintf(notes, "note: %d division(s) became a shift or a mask\n", shifts)
	}
	// THE BACKEND IS THE TARGET'S, NOT THE FLAG'S (target-system.md §1.1).
	//
	// This switch read the -target FLAG STRING and fell through to the Go
	// backend for anything it did not recognise, so a target directory named
	// anything of its own was compiled by the wrong generator — silently, with
	// the first sign of it being MASM refusing a file full of Go control flow
	// (win32-2026-09-06 §6). There is no default now: a target that cannot say
	// which backend compiles it is refused before any work is done.
	var code string
	var calleeIR []*ir.Func
	// with is the program's functions as print writes each, the entry's first
	with := func(print func(*emit.Target, *ir.Func) (string, error)) (string, error) {
		code, err := print(tg, fA)
		for _, f := range beside {
			var c string
			if err == nil {
				c, err = print(tg, f)
				code += "\n" + c
			}
		}
		return code, err
	}
	switch backend {
	case "js":
		code, err = with(js.FromFunc)
	case "java":
		code, err = with(java.FromFunc)
	case "llvm":
		code, err = llvm.FromFunc(tg, fA)
		if err == nil {
			// AND EACH PROGRAM FUNCTION IT CALLS (ADR 0101), defined once
			funcs := map[string]string{"oro-main": code}
			var cs map[string]string
			cs, calleeIR, err = llvm.Callees(tg, fA, nil)
			for n, c := range cs {
				funcs[n] = c
			}
			code = llvm.File(tg, funcs, "oro-main")
		}
	case "go":
		code, err = with(golang.FromFunc)
	case emit.OwnPrinter:
		fs := append([]*ir.Func{fA}, beside...)
		for _, f := range fs {
			if err == nil {
				err = ir.ToP(tg, f)
			}
		}
		if err == nil {
			if code, err = Printed(tg, ir.PrinterText(tg, target, fs), o.Targets, path); err != nil {
				return part, err
			}
		}
	default:
		return part, fmt.Errorf("no code generator for backend %q", backend)
	}
	if err != nil {
		return part, eval.Renamed(err, fA.Name, "main") // the printers verify the IR, and name its function
	}
	// THE IR (ADR 0032, ADR 0038), the IR_P the printer read, as `gen -ir`
	// writes it. The differential runner reads it: its cases' entry points are
	// compiled here and never by the emission sweep.
	if o.IR != "" {
		p := &ir.Program{Target: target, Stage: ir.StageP, Funcs: append(append([]*ir.Func{fA.Clone()}, beside...), calleeIR...)}
		_ = ir.WriteFile(o.IR, tg, p, nil)
	}

	part = false // the program is accepted, and what is refused from here on is the host's to say
	notes.release()
	if out == "" {
		out = strings.TrimSuffix(filepath.Base(src), ".oro")
	}
	if out, err = filepath.Abs(out); err != nil {
		return part, err
	}
	if err := asksDLLs(tg, code, out); err != nil {
		return part, err
	}
	work, err := os.MkdirTemp("", "oro-build-")
	if err != nil {
		return part, err
	}
	if !keep {
		defer os.RemoveAll(work)
	}
	emitted(code)
	if err := tg.WriteProgram(work, code, "oro-main"); err != nil {
		return part, err
	}

	// A host with no compile step delivers the emitted source itself. Copy it
	// first, so a `build` command that only checks has something to check —
	// and again afterwards, for a toolchain that PRODUCES the artifact rather
	// than being handed a destination. `go build -o` takes one; ml64 and link
	// do not, and neither does any toolchain driven through a script.
	copyArtifact := func(must bool) error {
		if tg.Artifact == "" {
			return nil
		}
		b, err := os.ReadFile(filepath.Join(work, tg.Artifact))
		if err != nil {
			if !must && os.IsNotExist(err) {
				return nil
			}
			return err
		}
		return os.WriteFile(out, b, 0o644)
	}
	if err := copyArtifact(false); err != nil {
		return part, err
	}
	// Print this BEFORE running the toolchain: a failed build is exactly when
	// you need to see the source, and printing it afterwards hid it.
	if keep {
		fmt.Fprintln(notes, "source kept in", work)
	}
	// AN ARTIFACT BUILT BEFORE IS READ BACK (hostmemo.go): the host build is a function of the work directory, the command, the
	// toolchain and its environment, and a program emitted again byte for byte is most of what the book and the differential build
	key, keyed := "", false
	if tg.Build != "" && !keep {
		key, keyed = hostKey(tg.Build, work, hostTools(buildArgs(tg.Build, out, work)[0], work))
		if keyed && hostRecall(key, out) {
			if lp := os.Getenv("ORO_BUILD_LOG"); lp != "" {
				if f, err := os.OpenFile(lp, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
					fmt.Fprintf(f, "%s stored\n", target)
					f.Close()
				}
			}
			fmt.Fprintf(notes, "wrote %s\n", out)
			return part, nil
		}
	}
	if tg.Build != "" {
		argv := buildArgs(tg.Build, out, work)
		tool := argv[0]
		if !strings.ContainsAny(tool, `/\:`) { // one of a folder is found from work, as the system does
			if p, err := emit.ToolPath(tool); err == nil {
				tool = p
			}
		}
		cmd := exec.Command(tool, argv[1:]...)
		cmd.Dir = work
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr // a toolchain's words are no output of the program's
		t0 := time.Now()
		if err := cmd.Run(); err != nil {
			return part, fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
		}
		// ORO_BUILD_LOG appends each host build's target and milliseconds to a
		// file: how the check's cost in host toolchains was measured
		// (docs/check-research.md §4, item 3)
		if lp := os.Getenv("ORO_BUILD_LOG"); lp != "" {
			if f, err := os.OpenFile(lp, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				fmt.Fprintf(f, "%s %d\n", target, time.Since(t0).Milliseconds())
				f.Close()
			}
		}
	}
	if keep {
		fmt.Fprintf(notes, "source kept in %s\n", work)
	}
	if err := copyArtifact(true); err != nil {
		return part, err
	}
	if keyed {
		hostStore(key, out)
	}
	fmt.Fprintf(notes, "wrote %s\n", out)
	return part, nil
}

func libDirs(entry, extra string) []string {
	dirs := []string{filepath.Dir(entry)}
	for _, d := range filepath.SplitList(extra) {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// buildArgs is a target's build command as its arguments: split at its spaces and then filled, so that a path with a space is one argument. Filled first, `go build -o C:\Users\John Smith\…` was four, and nobody of that name ran a program.
// PlantBuildFilledFirst (TestAFoldersNameMayHaveASpace).
func buildArgs(command string, paths ...string) []string {
	if PlantBuildFilledFirst {
		return strings.Fields(emit.Fill(command, paths...))
	}
	args := strings.Fields(command)
	for i, a := range args {
		if n := strings.Count(a, "%s"); n > 0 && len(paths) >= n {
			args[i], paths = emit.Fill(a, paths[:n]...), paths[n:]
		}
	}
	return args
}

// PlantBuildFilledFirst fills the command and then splits it, as before.
var PlantBuildFilledFirst bool

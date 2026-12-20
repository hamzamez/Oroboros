// Command build turns an Oroboros program into an artifact.
//
//	build -target=go -o hello examples/hello.oro
//
// It follows the entry file's imports, reduces the export named `main`, emits
// one complete source file, and hands it to the host's own toolchain — which is
// declared in the target file as data, like everything else (docs/spec/build.md).
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
	"github.com/hamzamez/Oroboros/ir/golang"
	"github.com/hamzamez/Oroboros/ir/java"
	"github.com/hamzamez/Oroboros/ir/js"
	"github.com/hamzamez/Oroboros/ir/llvm"
)

func main() {
	// the planted faults through the environment, as gen reads them: a fault named here and not switched on would time or run the
	// program as built without it (heapone-2026-12-16, a comparison of two identical builds)
	core.PlantsFromEnv()
	target := flag.String("target", "go", "target to build for")
	dir := flag.String("targets", "targets", "search path for target declarations; the source's own directory is always the nearest layer")
	path := flag.String("path", "lib", "search path for imported modules")
	out := flag.String("o", "", "artifact to write (default: the source's stem)")
	flag.BoolVar(&ir.WordsOnly, "words", false,
		"hold no integer exactly for its size: an operation past the machine's words and the double word is refused, not held in ℤ (ir/exact.go)")
	checkedFlag := flag.Bool("checked", false,
		"rewrite integer operations the compiler cannot bound to the target's checked form")
	keep := flag.Bool("keep", false, "keep the emitted source and print where it is")
	flag.StringVar(&irOut, "ir", "", "also lower what the backend receives to the IR (docs/spec/ir.md), verify it, and write its canonical text to `FILE`, or the reason to FILE.err; it changes nothing that is built")
	bigRepr := flag.String("big-repr", "", "storage for a value above the target's word: `limbs` or `host`, overriding what the target declares. The BOUND is the declaration's either way, so this changes how a program is stored and not what it computes")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: build [-target=NAME] [-o ARTIFACT] SRC.oro\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*dir, flag.Arg(0), *target, *out, *path, *keep, *checkedFlag, *bigRepr); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

func run(targetDir, src, target, out, path string, keep, checked bool, bigRepr string) error {
	emit.ResetImports()
	layers, err := emit.SearchPath(src, targetDir)
	if err != nil {
		return err
	}
	tg, err := emit.LoadTargetLayers(target, layers, libDirs(src, path))
	if err != nil {
		return err
	}
	// WHICH CODE GENERATOR COMPILES THIS TARGET, asked of the TARGET and not of
	// the flag, and asked HERE so a target that cannot answer is refused before
	// anything is reduced (target-system.md §1.1).
	backend, err := tg.ResolveBackend()
	if err != nil {
		return err
	}
	// AN OVERRIDE, NOT A DECISION. The target declares which representation it
	// prefers, because that declaration is a measurement somebody took. This
	// exists so the alternative can be measured on the same program, and so the
	// two can be checked against each other — a change of storage that changed
	// an answer would be ADR 0009's rule broken at the representation boundary.
	if bigRepr != "" {
		if bigRepr != "limbs" && bigRepr != "host" {
			return fmt.Errorf("-big-repr is `limbs` or `host`, got %q", bigRepr)
		}
		tg.BigRepr = bigRepr
	}
	if tg.Build == "" && tg.Artifact == "" {
		return fmt.Errorf("target %q declares neither `build \"cmd\"` nor `artifact \"file\"`, so it can "+
			"emit source but not produce a deliverable; use cmd/gen instead", target)
	}
	text, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	// A TARGET FRAGMENT IS NOT A PROGRAM. `provides TARGET PATH { … }` is read by
	// the target loader — a fragment of the model written where the library
	// lives — so a file that says nothing else has nothing to emit, and saying so
	// beats reporting its first word as unexpected.
	if core.IsFragment(string(text)) {
		return fmt.Errorf("%s is a target fragment — it declares provides … and nothing else, "+
			"so there is no program here to build", src)
	}
	// THE PROGRAM, READ IN J (spec/j.md, ADR 0068).
	forms, err := core.ReadCompiled(string(text), src, filepath.SplitList(path))
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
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
	r, err := core.LoadResolved(forms, core.SearchPath(libDirs(src, path)), tg)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	if fA, leg, entry, err = eval.Run(tg, r, checked, func(n string) { fmt.Fprintln(os.Stderr, "note:", n) }); err != nil {
		if fe := (*eval.FileError)(nil); errors.As(err, &fe) { // a loading refusal says the file
			return fmt.Errorf("%s: %w", src, err)
		}
		return err
	}
	if leg.Ops > 0 || leg.Loops > 0 {
		fmt.Fprintf(os.Stderr, "note: %d of %d integer operations bounded; "+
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
			return err
		}
		if leg.Proven < leg.Ops {
			closed := ""
			if leg.Closed > 0 {
				closed = fmt.Sprintf("; %d more closed on the word under them (Lemma C)", leg.Closed)
			}
			fmt.Fprintf(os.Stderr, "note: -checked: %d of %d integer operation(s) are traps, not proofs%s\n",
				leg.Ops-leg.Proven-leg.Closed, leg.Ops, closed)
		}
	} else if err := leg.Refusal(entry, tg); err != nil {
		return err
	}
	if err := leg.SizeRefusal(entry, tg); err != nil {
		return err
	}
	// DIVISION BY A POWER OF TWO IS A SHIFT (ir/shift.go, cmd/gen).
	if shifts := ir.SelectShifts(tg, fA); shifts > 0 {
		fmt.Fprintf(os.Stderr, "note: %d division(s) became a shift or a mask\n", shifts)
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
	switch backend {
	case "js":
		code, err = js.FromFunc(tg, fA)
	case "java":
		code, err = java.FromFunc(tg, fA)
	case "llvm":
		code, err = llvm.FromFunc(tg, fA)
		if err == nil {
			// AND EACH PROGRAM FUNCTION IT CALLS (ADR 0101), defined once
			funcs := map[string]string{"oro-main": code}
			var cs map[string]string
			cs, calleeIR, err = llvm.Callees(tg, fA)
			for n, c := range cs {
				funcs[n] = c
			}
			code = llvm.File(tg, funcs, "oro-main")
		}
	case "go":
		code, err = golang.FromFunc(tg, fA)
	default:
		return fmt.Errorf("no code generator for backend %q", backend)
	}
	if err != nil {
		return err
	}
	// THE IR (ADR 0032, ADR 0038), the IR_P the printer read, as `gen -ir`
	// writes it. The differential runner reads it: its cases' entry points are
	// compiled here and never by the emission sweep.
	if irOut != "" {
		p := &ir.Program{Target: target, Stage: ir.StageP, Funcs: append([]*ir.Func{fA.Clone()}, calleeIR...)}
		_ = ir.WriteFile(irOut, tg, p, nil)
	}

	if out == "" {
		out = strings.TrimSuffix(filepath.Base(src), ".oro")
	}
	if out, err = filepath.Abs(out); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "oro-build-")
	if err != nil {
		return err
	}
	if !keep {
		defer os.RemoveAll(work)
	}
	lastCode = code
	if err := tg.WriteProgram(work, code, "oro-main"); err != nil {
		return err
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
		return err
	}
	// Print this BEFORE running the toolchain: a failed build is exactly when
	// you need to see the source, and printing it afterwards hid it.
	if keep {
		fmt.Println("source kept in", work)
	}
	// AN ARTIFACT BUILT BEFORE IS READ BACK (hostmemo.go): the host build is a function of the work directory, the command, the
	// toolchain and its environment, and a program emitted again byte for byte is most of what the book and the differential build
	key, keyed := "", false
	if tg.Build != "" && !keep {
		key, keyed = hostKey(tg.Build, work, hostTools(strings.Fields(emit.Fill(tg.Build, out, work))[0], work))
		if keyed && hostRecall(key, out) {
			if lp := os.Getenv("ORO_BUILD_LOG"); lp != "" {
				if f, err := os.OpenFile(lp, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
					fmt.Fprintf(f, "%s stored\n", target)
					f.Close()
				}
			}
			fmt.Printf("wrote %s\n", out)
			return nil
		}
	}
	if tg.Build != "" {
		argv := strings.Fields(emit.Fill(tg.Build, out, work))
		cmd := exec.Command(argv[0], argv[1:]...)
		cmd.Dir = work
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		t0 := time.Now()
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(argv, " "), err)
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
		fmt.Printf("source kept in %s\n", work)
	}
	if err := copyArtifact(true); err != nil {
		return err
	}
	if keyed {
		hostStore(key, out)
	}
	fmt.Printf("wrote %s\n", out)
	return nil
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

// irOut is -ir's file.
var irOut string

// lastCode is the code the last run emitted: what a test reads to see a
// plant's effect where running cannot (a callback's convention, which user32
// tolerates either way on i686).
var lastCode string

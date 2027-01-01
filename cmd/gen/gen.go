// Package gen is `oro gen`: an Oroboros program compiled for a target, and the host's source written.
//
// The target is loaded from targets/NAME, a data file and not Go source. A
// program declares no targets of its own; which names are primitive comes
// entirely from the target file, which is the whole of ADR 0002's parameter.
package gen

import (
	"errors"
	"fmt"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// Options are what a compile is asked.
type Options struct {
	Targets, Path string // the folders of target declarations, and of modules
	Src, Target   string
	Out           string // the file, standard output where it is empty
	Name          string // what each emitted function's name begins with
	Package       string // the Go package the file declares, where the target's backend is Go; PackageSaid that a person said it
	PackageSaid   bool
	BigRepr       string // `limbs` or `host`, in place of what the target declares
	IR            string // a file for the canonical text of the IR the backend printed
	Claims        string // a file for each function whose claims are proven, as the prover hands it over, IR_A text: what an oracle runs (eval's TestWhatIsProvenIsTrue)
	Runtime       string // each export also at its own name with this LLVM calling convention: a triple's runtime, what its code generator calls (ADR 0123)
	Checked       bool
	Draft         bool                                                              // a draft (ADR 0321), checked too
	Printed       func(tg *emit.Target, text, targets, path string) (string, error) // what a target's own printer writes of the IR's text (cmd/build's, ADR 0315)
}

// Run compiles o.Src, and says what was wrong with it.
func Run(o Options) error {
	// WHAT IS PROVEN, AS TEXT (readers-2026-12-10): each function whose claims the prover proved, as it hands it over (IR_A,
	// claims in it), so an oracle runs what was proven without compiling it again; written whether the compile is refused
	// or not, a refusal coming after what was proven before it
	var proven []*ir.Func
	again := func() {}
	if o.Claims != "" {
		ir.ProveHook = func(_ *emit.Target, f *ir.Func) { proven = append(proven, f.Clone()) }
		again = func() { proven = nil }
	}
	// RESOLUTION ON THE TREES, COMPARED (frontend-research step 3): each definition's global names by its tree and by its term
	if os.Getenv("ORO_TREECOMPARE") != "" { // these two, for a developer, are the process's: such a compile runs alone
		core.CompareTreeResolution = true
	}
	err := compile(o, again)
	// A JUDGE'S COMPLAINT IS A REFUSAL: a line beside the code was part of a baseline once it was accepted, and ten were, of two days' batches, read by nobody (judgeread-2027-01-01)
	if ds := core.TreeResolutionDiffs; core.CompareTreeResolution && len(ds) > 0 && !PlantTreeDiffsSaidAlone {
		err = fmt.Errorf("names are resolved one way on the trees and another on the terms, a fault of the compiler's:\n%s", strings.Join(ds, "\n"))
	}
	if o.Claims != "" {
		text := ir.Print(&ir.Program{Target: o.Target, Stage: ir.StageA, Funcs: proven})
		if werr := os.WriteFile(o.Claims, []byte(text), 0o644); werr != nil && err == nil {
			err = werr
		}
	}
	return err
}

// PlantTreeDiffsSaidAlone takes a program whose trees and terms resolve otherwise (TestResolutionOnTheTreesOfSetsAndLiftedFunctions).
var PlantTreeDiffsSaidAlone bool

// compile compiles o.Src on the part of the target it mentions, and under ORO_PART a refused one on the whole again, to see that the two say one thing (emit/loadpart.go). What a part's compile noted is dropped with it, and `again` forgets what else it recorded.
func compile(o Options, again func()) error {
	var notes []string
	note := func(n string) { notes = append(notes, n) }
	part, err := runOn(false, note, o)
	if err != nil && part {
		notes = nil
		again()
		of := err
		_, err = runOn(true, note, o)
		emit.PartRefused(o.Src, of, err)
	}
	for _, n := range notes {
		fmt.Fprintln(os.Stderr, "note:", n)
	}
	return err
}

// runOn is one compile, on the whole target or what src mentions of it, and whether something was left out.
func runOn(whole bool, note func(string), o Options) (part bool, err error) {
	src, target, out, name, path := o.Src, o.Target, o.Out, o.Name, o.Path
	layers, err := emit.SearchPath(src, o.Targets)
	if err != nil {
		return part, err
	}
	tg, part, err := emit.LoadTargetFor(whole, src, target, layers, libDirs(src, path))
	if err != nil {
		return part, err
	}
	// A PACKAGE-LEVEL NAME IS THE PROGRAM'S: gen writes a file into a package that may hold others (the gauntlet's)
	tg.Printed().GoUnit = emit.GoUnitOf(name)
	// WHICH CODE GENERATOR COMPILES THIS TARGET, asked of the TARGET and not of
	// the flag, and asked HERE so a target that cannot answer is refused before
	// anything is reduced (target-system.md §1.1).
	backend, err := tg.ResolveBackend()
	if err != nil {
		return part, err
	}
	if err := o.checkPackage(backend); err != nil {
		return part, err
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
	// THE EVALUATOR (docs/spec/eval.md), beside the old compiler while it is built: every entry point, then the file
	r, err := core.LoadResolved(forms, core.SearchPathOf(src, libDirs(src, path)), tg)
	if err != nil {
		return part, fmt.Errorf("%s: %w", src, err)
	}
	prefix := name
	if prefix == "" {
		prefix = "gen"
	}
	if o.Draft {
		r.Draft, o.Checked = &core.Draft{}, true
	}
	us, err := eval.Compile(tg, r, prefix, o.Checked, note)
	if fe := (*eval.FileError)(nil); errors.As(err, &fe) { // a loading refusal says the file, as the old path's does
		return part, eval.Told(tg, r, prefix, o.Checked, fmt.Errorf("%s: %w", src, err))
	} else if err != nil { // a refusal staging finds says the definition it is in
		return part, eval.Told(tg, r, prefix, o.Checked, err)
	}
	funcs := map[string]string{}
	for _, u := range us {
		funcs[u.Name] = u.Code
	}
	var code string
	switch backend {
	case "js":
		code = tg.Printed().JSFile(funcs)
	case "java":
		class := strings.TrimSuffix(filepath.Base(out), ".java") // a class is in the file of its name
		if out == "" {
			class = strings.TrimSuffix(filepath.Base(src), ".oro")
		}
		code = tg.Printed().JavaFile(class, funcs)
	case "go":
		code = tg.Printed().File(o.Package, funcs)
	case "llvm": // and the program functions each entry calls, the outlined ones among them, the module's own
		inner := map[string]bool{}
		var irFuncs []*ir.Func
		for _, u := range us {
			cs, fs, err := llvm.Callees(tg, u.Func, inner)
			if err != nil {
				return part, fmt.Errorf("%s: %w", src, err)
			}
			for n, c := range cs {
				funcs[n], inner[n] = c, true
			}
			for _, g := range fs { // in the text as the file has them, kept to the module (ADR 0038)
				g = g.Clone()
				g.Internal = inner[g.Name]
				irFuncs = append(irFuncs, g)
			}
		}
		for _, u := range us {
			if !inner[u.Name] || llvm.PlantCalleePrintedEach { // a definition's body is written with what calls it
				irFuncs = append(irFuncs, u.Func)
			}
		}
		if o.IR != "" {
			if err := os.WriteFile(o.IR, []byte(ir.Print(&ir.Program{Target: target, Stage: ir.StageP, Funcs: irFuncs})), 0o644); err != nil {
				return part, err
			}
		}
		code = llvm.FileOf(tg, funcs, "", inner)
		// A TRIPLE'S RUNTIME (ADR 0123): each export also at the symbol the code generator calls, by its convention. The
		// evaluator's path wrote none, and windows32's print_int linked no __alldiv (stepfive, (d)(iii))
		if o.Runtime != "" {
			for _, u := range us {
				e, err := llvm.RuntimeEntry(funcs[u.Name], strings.ReplaceAll(u.Local, "-", "_"), o.Runtime)
				if err != nil {
					return part, err
				}
				code += "\n" + e
			}
		}
	case emit.OwnPrinter:
		var irFuncs []*ir.Func
		for _, u := range us {
			irFuncs = append(irFuncs, u.Func)
		}
		text := ir.PrinterText(tg, target, irFuncs)
		if o.IR != "" {
			if err := os.WriteFile(o.IR, []byte(text), 0o644); err != nil {
				return part, err
			}
		}
		if o.Printed == nil {
			return part, fmt.Errorf("target %q has a printer of its own, and nothing here compiles it", target)
		}
		if code, err = o.Printed(tg, text, o.Targets, path); err != nil {
			return part, err
		}
	default:
		return part, fmt.Errorf("no code generator for backend %q", backend)
	}
	// THE IR'S TEXT on every backend, the printers' whole input (ADR 0038): the entry points as printed, which the check's
	// ir step reprints each program from; LLVM's above, with the functions each calls
	if o.IR != "" && backend != "llvm" && backend != emit.OwnPrinter {
		var irFuncs []*ir.Func
		for _, u := range us {
			irFuncs = append(irFuncs, u.Func)
		}
		if err := os.WriteFile(o.IR, []byte(ir.Print(&ir.Program{Target: target, Stage: ir.StageP, Funcs: irFuncs})), 0o644); err != nil {
			return part, err
		}
	}
	if out == "" {
		_, err := io.WriteString(os.Stdout, code)
		return part, err
	}
	return part, os.WriteFile(out, []byte(code), 0o644)
}

// checkPackage refuses a package name Go cannot declare, and the flag on a
// target whose backend is not Go, where it would name nothing: a flag that
// changes nothing and says so is no flag the program can be wrong about.
func (o Options) checkPackage(backend string) error {
	if o.PackageSaid && backend != "go" {
		return fmt.Errorf("-package names the Go package the emitted file declares, and this target's backend is %s, whose file has none", backend)
	}
	if !token.IsIdentifier(o.Package) || o.Package == "_" {
		return fmt.Errorf("-package %q is not a Go package name: a package clause takes an identifier, not `_` and not a keyword", o.Package)
	}
	return nil
}

// libDirs is the search path: the entry file's own directory first, so a
// program can keep its modules beside it, then whatever -path adds.
func libDirs(entry, extra string) []string {
	dirs := []string{filepath.Dir(entry)}
	for _, d := range filepath.SplitList(extra) {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

// firstLine is a message's first line: a definition's fallback reason, said once.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

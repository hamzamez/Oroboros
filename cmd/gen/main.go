// Command gen compiles an Oroboros program for a target and writes the result.
//
// The target is loaded from targets/NAME.oro — a data file, not Go source. A
// program declares no targets of its own; which names are primitive comes
// entirely from the target file, which is the whole of ADR 0002's parameter.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
	"oroboros/ir/llvm"
)

func main() {
	core.PlantsFromEnv() // a test's planted faults, through the environment (ir's tests)
	dir := flag.String("targets", "targets", "search path for target declarations; the source's own directory is always the nearest layer")
	name := flag.String("name", "", "name for the emitted function (defaults to the source's stem)")
	path := flag.String("path", "lib", "search path for imported modules")
	bigRepr := flag.String("big-repr", "", "storage for a value above the target's word: `limbs` or `host`, overriding what the target declares. The BOUND is the declaration's either way, so this changes how a program is stored and not what it computes")
	flag.BoolVar(&ir.WordsOnly, "words", false,
		"hold no integer exactly for its size: an operation past the machine's words and the double word is refused, not held in ℤ (ir/exact.go)")
	checked := flag.Bool("checked", false,
		"rewrite integer operations the compiler cannot bound to the target's checked form")
	flag.StringVar(&runtimeCC, "runtime", "", "print each export also at its own name, with this LLVM calling convention (`x86_stdcallcc`): the module is a triple's runtime, what its code generator calls (ADR 0123)")
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile of this compile to `FILE` (go tool pprof)")
	claimsOut := flag.String("claims", "", "write each function whose claims are proven, as the prover hands it over, to `FILE` as IR_A text: what an oracle runs (eval's TestWhatIsProvenIsTrue)")
	flag.StringVar(&irOut, "ir", "", "also lower what the backend receives to the IR (docs/spec/ir.md), verify it, and write its canonical text to `FILE`; a lowering or verification failure is written to FILE.err and changes nothing that is emitted")
	flag.StringVar(&goPackage, "package", "gauntlet", "the Go package the emitted file declares, on a target whose backend is Go: an identifier, not `_` and not a keyword")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: gen [-targets DIR] [-name N] SRC.oro TARGET OUT\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "package" {
			packageSet = true
		}
	})
	if flag.NArg() != 3 {
		flag.Usage()
		os.Exit(2)
	}
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "gen:", err)
			os.Exit(2)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintln(os.Stderr, "gen:", err)
			os.Exit(2)
		}
	}
	// WHAT IS PROVEN, AS TEXT (readers-2026-12-10): each function whose claims the prover proved, as it hands it over (IR_A,
	// claims in it), so an oracle runs what was proven without compiling it again; written whether the compile is refused
	// or not, a refusal coming after what was proven before it
	var proven []*ir.Func
	if *claimsOut != "" {
		ir.ProveHook = func(_ *emit.Target, f *ir.Func) { proven = append(proven, f.Clone()) }
	}
	// RESOLUTION ON THE TREES, COMPARED (frontend-research step 3): each definition's global names by its tree and by its term
	core.CompareTreeResolution = os.Getenv("ORO_TREECOMPARE") != ""
	err := run(*dir, flag.Arg(0), flag.Arg(1), flag.Arg(2), *name, *path, *checked, *bigRepr)
	for _, d := range core.TreeResolutionDiffs {
		fmt.Fprintln(os.Stderr, "treecompare:", d)
	}

	if *cpuprofile != "" {
		pprof.StopCPUProfile()
	}
	if *claimsOut != "" {
		text := ir.Print(&ir.Program{Target: flag.Arg(1), Stage: ir.StageA, Funcs: proven})
		if werr := os.WriteFile(*claimsOut, []byte(text), 0o644); werr != nil && err == nil {
			err = werr
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(targetDir, src, target, out, name, path string, checked bool, bigRepr string) error {
	// each file its own imports, as cmd/build has them: a compile refused
	// after printing a function left its packages for the next in the same
	// process (a test's), an unused `fmt` and `math/big` in a later program
	emit.ResetImports()
	// A PACKAGE-LEVEL NAME IS THE PROGRAM'S: gen writes a file into a package that may hold others (the gauntlet's)
	emit.GoUnit = emit.GoUnitOf(name)
	defer func() { emit.GoUnit = "" }()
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
	if err := checkPackage(backend); err != nil {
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
	forms, err := core.ReadModule(string(text), src, core.ModulePath(src, filepath.SplitList(path)))
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	// THE EVALUATOR (docs/spec/eval.md), beside the old compiler while it is built: every entry point, then the file
	r, err := core.LoadResolved(forms, core.SearchPath(libDirs(src, path)), tg)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	prefix := name
	if prefix == "" {
		prefix = "gen"
	}
	us, err := eval.Compile(tg, r, prefix, checked, func(n string) { fmt.Fprintln(os.Stderr, "note:", n) })
	if fe := (*eval.FileError)(nil); errors.As(err, &fe) { // a loading refusal says the file, as the old path's does
		return fmt.Errorf("%s: %w", src, err)
	} else if err != nil { // a refusal staging finds says the definition it is in
		return err
	}
	funcs := map[string]string{}
	for _, u := range us {
		funcs[u.Name] = u.Code
	}
	var code string
	switch backend {
	case "js":
		code = emit.JSFile(funcs)
	case "java":
		code = emit.JavaFile(strings.TrimSuffix(filepath.Base(out), ".java"), funcs)
	case "go":
		code = emit.File(goPackage, funcs)
	case "llvm": // and the program functions each entry calls, the outlined ones among them, the module's own
		inner := map[string]bool{}
		var irFuncs []*ir.Func
		for _, u := range us {
			cs, fs, err := llvm.Callees(tg, u.Func)
			if err != nil {
				return fmt.Errorf("%s: %w", src, err)
			}
			for n, c := range cs {
				funcs[n], inner[n] = c, true
			}
			irFuncs = append(irFuncs, u.Func)
			for _, g := range fs { // in the text as the file has them, kept to the module (ADR 0038)
				g = g.Clone()
				g.Internal = inner[g.Name]
				irFuncs = append(irFuncs, g)
			}
		}
		if irOut != "" {
			if err := os.WriteFile(irOut, []byte(ir.Print(&ir.Program{Target: target, Stage: ir.StageP, Funcs: irFuncs})), 0o644); err != nil {
				return err
			}
		}
		code = llvm.FileOf(tg, funcs, "", inner)
		// A TRIPLE'S RUNTIME (ADR 0123): each export also at the symbol the code generator calls, by its convention. The
		// evaluator's path wrote none, and windows32's print_int linked no __alldiv (stepfive, (d)(iii))
		if runtimeCC != "" {
			for _, u := range us {
				e, err := llvm.RuntimeEntry(funcs[u.Name], strings.ReplaceAll(u.Local, "-", "_"), runtimeCC)
				if err != nil {
					return err
				}
				code += "\n" + e
			}
		}
	default:
		return fmt.Errorf("no code generator for backend %q", backend)
	}
	// THE IR'S TEXT on every backend, the printers' whole input (ADR 0038): the entry points as printed, which the check's
	// ir step reprints each program from; LLVM's above, with the functions each calls
	if irOut != "" && backend != "llvm" {
		var irFuncs []*ir.Func
		for _, u := range us {
			irFuncs = append(irFuncs, u.Func)
		}
		if err := os.WriteFile(irOut, []byte(ir.Print(&ir.Program{Target: target, Stage: ir.StageP, Funcs: irFuncs})), 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(out, []byte(code), 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", out)
	return nil
}

// irOut is -ir's file.
var irOut string

// runtimeCC is -runtime's calling convention (ADR 0123).
var runtimeCC string

// goPackage is -package's name, the Go package the emitted file declares;
// packageSet says the flag was given. Its default is the gauntlet's package,
// gauntlet/go, which every recorded emission declares.
var (
	goPackage  = "gauntlet"
	packageSet bool
)

// checkPackage refuses a package name Go cannot declare, and the flag on a
// target whose backend is not Go, where it would name nothing: a flag that
// changes nothing and says so is no flag the program can be wrong about.
func checkPackage(backend string) error {
	if packageSet && backend != "go" {
		return fmt.Errorf("-package names the Go package the emitted file declares, and this target's backend is %s, whose file has none", backend)
	}
	if !token.IsIdentifier(goPackage) || goPackage == "_" {
		return fmt.Errorf("-package %q is not a Go package name: a package clause takes an identifier, not `_` and not a keyword", goPackage)
	}
	return nil
}

// writeIR is ir.WriteFile on -ir's file.
func writeIR(tg *emit.Target, p *ir.Program, errs []string) {
	_ = ir.WriteFile(irOut, tg, p, errs)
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

// allSigs is every signature the program declares. The fixed-limb rung's width
// comes from the whole program rather than from one function, because reduction
// inlines every non-exported call and `main` has no signature at all — see
// emit/biglimb.go's LimbWidth.
func allSigs(p *core.Program) []*core.Sig {
	out := make([]*core.Sig, 0, len(p.Sigs))
	for _, s := range p.Sigs {
		out = append(out, s)
	}
	return out
}

// firstLine is a message's first line: a definition's fallback reason, said once.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

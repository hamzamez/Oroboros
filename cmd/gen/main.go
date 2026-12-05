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
	"sort"
	"strings"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
	"oroboros/ir/golang"
	"oroboros/ir/java"
	"oroboros/ir/js"
	"oroboros/ir/llvm"
)

func main() {
	dir := flag.String("targets", "targets", "search path for target declarations; the source's own directory is always the nearest layer")
	name := flag.String("name", "", "name for the emitted function (defaults to the source's stem)")
	path := flag.String("path", "lib", "search path for imported modules")
	bigRepr := flag.String("big-repr", "", "storage for a value above the target's word: `limbs` or `host`, overriding what the target declares. The BOUND is the declaration's either way, so this changes how a program is stored and not what it computes")
	flag.BoolVar(&ir.WordsOnly, "words", false,
		"hold no integer exactly for its size: an operation past the machine's words and the double word is refused, not held in ℤ (ir/exact.go)")
	checked := flag.Bool("checked", false,
		"rewrite integer operations the compiler cannot bound to the target's checked form")
	flag.StringVar(&runtimeCC, "runtime", "", "print each export also at its own name, with this LLVM calling convention (`x86_stdcallcc`): the module is a triple's runtime, what its code generator calls (ADR 0123)")
	flag.BoolVar(&useEval, "eval", true, "stage the program by the evaluator (docs/spec/eval.md), the default since step 5(d); -reducer the old compiler until 5(e) deletes it")
	flag.BoolFunc("reducer", "stage the program by the old reducer, until step 5(e) deletes it (rewrite-research §6)", func(string) error { useEval = false; return nil })
	cpuprofile := flag.String("cpuprofile", "", "write a CPU profile of this compile to `FILE` (go tool pprof)")
	flag.StringVar(&irOut, "ir", "", "also lower what the backend receives to the IR (docs/spec/ir.md), verify it, and write its canonical text to `FILE`; a lowering or verification failure is written to FILE.err and changes nothing that is emitted")
	flag.StringVar(&goPackage, "package", "gauntlet", "the Go package the emitted file declares, on a target whose backend is Go: an identifier, not `_` and not a keyword")
	flag.BoolVar(&reportRequires, "report-requires", false,
		"print the interval analysis's verdict on every contract obligation reduction left (ADR 0028, requires.go)")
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
	err := run(*dir, flag.Arg(0), flag.Arg(1), flag.Arg(2), *name, *path, *checked, *bigRepr)
	if *cpuprofile != "" {
		pprof.StopCPUProfile()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

var useEval = true // the evaluator, the default since step 5(d) (stepfive-2026-12-03, its list); -reducer the old one until 5(e)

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
	if useEval {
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
		var text string
		switch backend {
		case "js":
			text = emit.JSFile(funcs)
		case "java":
			text = emit.JavaFile(strings.TrimSuffix(filepath.Base(out), ".java"), funcs)
		case "go":
			text = emit.File(goPackage, funcs)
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
			text = llvm.FileOf(tg, funcs, "", inner)
			// A TRIPLE'S RUNTIME (ADR 0123): each export also at the symbol the code generator calls, by its convention. The
			// evaluator's path wrote none, and windows32's print_int linked no __alldiv (stepfive, (d)(iii))
			if runtimeCC != "" {
				for _, u := range us {
					e, err := llvm.RuntimeEntry(funcs[u.Name], strings.ReplaceAll(u.Local, "-", "_"), runtimeCC)
					if err != nil {
						return err
					}
					text += "\n" + e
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
		if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
			return err
		}
		fmt.Printf("wrote %s\n", out)
		return nil
	}
	prog, terms, err := core.LoadWithDefs(forms, core.SearchPath(libDirs(src, path)), tg)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	env, err := tg.Env(prog)
	if err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	// Name resolution, over EVERY definition rather than only what reduction
	// reaches — a typo in unused code was previously invisible.
	if err := env.CheckProgram(terms); err != nil {
		return fmt.Errorf("%s: %w", src, err)
	}
	for _, n := range env.Shadowed() {
		fmt.Fprintf(os.Stderr, "note: %s is defined here and provided natively by target %q; "+
			"the target's is used\n", n, target)
	}

	// A signature is checked against the TARGET's native implementation as
	// well as against the definition — the one job no host compiler can do,
	// since the two live on different targets (docs/spec/types.md).
	if err := emit.CheckSignatures(tg, prog, env, ir.CheckClaim(tg, allSigs(prog))); err != nil {
		return err
	}
	// A CLAIMED CONSTANT IS DECIDED WHERE IT IS WRITTEN (ADR 0072, finding 45).
	if err := ir.DecideConstantClaims(tg, prog, env, allSigs(prog)); err != nil {
		return err
	}
	// A DEFINITION'S CONTRACT IS CHECKED AT ITS CALLS (ADR 0028), from here on:
	// the units below are the program's calls. CheckSignatures, above, reduced
	// every signed definition on its own with its parameters free, and those are
	// not calls the program makes.
	reqs := emit.InstallRequires(env, prog)

	// A program's entry points are its EXPORTS, and an emitted function is named
	// after the export it came from. Naming by position — GenGeneric0,
	// GenGeneric1 — was the last thing modules left unfinished (modules.md §1).
	//
	// A file with no `(export …)` still works: its anonymous top-level terms are
	// named from the source stem, as before. That is the whole of the fallback.
	type unit struct {
		name string
		qual string // the fully qualified export, so its signature can be found
		term *core.Term
		// local is the export's own name, a runtime entry's symbol (ADR 0123)
		local string
	}
	var units []unit
	prefix := name
	if prefix == "" {
		prefix = "gen"
	}
	for _, q := range prog.Exports {
		local := q
		if i := strings.LastIndex(local, "."); i >= 0 {
			local = local[i+1:]
		}
		// an entry point's host name is the one the program wrote (ADR 0161)
		local = strings.TrimSuffix(local, core.OwnSuffix)
		units = append(units, unit{name: prefix + "-" + local, qual: q, term: prog.Defs[q], local: local})
	}
	if len(units) == 0 {
		stem := name
		if stem == "" {
			stem = "gen-" + strings.TrimSuffix(filepath.Base(src), ".oro")
		}
		for i, t := range terms {
			n := stem
			if len(terms) > 1 {
				n = fmt.Sprintf("%s-%d", stem, i)
			}
			units = append(units, unit{name: n, term: t})
		}
	}

	// A PROGRAM IS A SET OF FUNCTIONS, and its IR's text lists them by name
	// (spec §10.1). They are printed in that order too, so the emitted file is
	// what a printer reading the text would write: x86's labels and literals are
	// numbered across the file, and in export order two programs' files were not
	// a function of their IR (irtext-2026-10-04).
	sort.SliceStable(units, func(i, j int) bool { return units[i].name < units[j].name })
	// THE DEFINITIONS KEPT AS FUNCTIONS (ADR 0113), as cmd/build: chosen once for
	// every entry, one that cannot be kept dropped and the program emitted again
	// with it inlined (P4).
	var entries []string
	for _, u := range units {
		if u.qual != "" {
			entries = append(entries, u.qual)
		}
	}
	drop := map[string]bool{}
	var funcs map[string]string
	var irProg *ir.Program
	var calleeFuncs []*ir.Func
	var irErrs []string
	for {
		K, kerr := ir.Keep(tg, prog, env, reqs, entries, allSigs(prog), drop)
		var kd *ir.KeepDrop
		if errors.As(kerr, &kd) {
			drop[kd.Name] = true
			fmt.Fprintf(os.Stderr, "note: %s\n", firstLine(kd.Error()))
			continue
		}
		if kerr != nil {
			return kerr
		}
		funcs = map[string]string{}
		irProg = &ir.Program{Target: target, Stage: ir.StageP}
		// the program functions the entries call (ADR 0101), each once
		calleeSeen := map[string]bool{}
		calleeFuncs = nil
		irErrs = nil
		err := func() error {
			for _, u := range units {
				nf, err := core.NormalizeUnder(prog.Sigs[u.qual], u.term, env, core.DefaultFuel)
				if err != nil {
					return err
				}
				// THE λs AT A CALLBACK'S FIELD (ADR 0133), each built once.
				if err := ir.BuildCallbacks(tg, env, reqs, allSigs(prog)); err != nil {
					return err
				}
				// A JOIN POINT IS NOT JUMPED OUT OF (tables.md §2.5): refused before any
				// pass walks a clause chain.
				// η FOR PRODUCTS (tables.md §2.5): a host call's several results at a
				// producer's exit become the tuple a tuple pattern takes apart.
				nf = emit.EtaTails(tg, nf)
				nf = emit.MaterializeResult(nf)
				nf = emit.MaterializeHostArgs(tg, nf)
				if err := emit.CheckJoins(tg, nf); err != nil {
					return fmt.Errorf("%s: %w", u.name, err)
				}
				if reportRequires {
					reportResidual(reqs, tg, prog.Sigs[u.qual], nf)
				}
				if nf, err = emit.DischargeRequires(reqs, tg, u.name, prog.Sigs[u.qual], nf,
					func(x *core.Term) (*core.Term, error) { return ir.DischargeRanges(tg, prog.Sigs[u.qual], x) }); err != nil {
					return err
				}
				fname := u.name
				// THE PIPELINE (ir.Entry): products, the rung above the word, the checks
				// on terms, the decision, the unsigned word and the postcondition, as
				// every driver takes them.
				fA, leg, err := ir.Entry(tg, fname, fname, prog.Sigs[u.qual], nf, allSigs(prog), checked,
					func(n ir.Note) {
						switch n.Kind {
						case ir.NoteFlattened:
							fmt.Fprintf(os.Stderr, "note: %s: %d product access(es) flattened\n", fname, n.N)
						case ir.NoteRefine:
							fmt.Fprintln(os.Stderr, "note:", n.Text)
						case ir.NoteBig:
							fmt.Fprintf(os.Stderr, "note: %s: %d operation(s) in arbitrary precision\n", fname, n.N)
						case ir.NoteWord:
							fmt.Fprintf(os.Stderr, "note: %s: %d operation(s) or conversion(s) in the unsigned word\n", fname, n.N)
						}
					})
				if err != nil {
					return err
				}
				if leg.Ops > 0 || leg.Loops > 0 {
					fmt.Fprintf(os.Stderr, "note: %s: %d of %d integer operations bounded; "+
						"%d of %d loop(s) proven terminating\n",
						fname, leg.Proven, leg.Ops, leg.Halts, leg.Loops)
				}
				// BOUNDED BY DEFAULT (ADR 0019). `-checked` is the second escape: the
				// IR has written `trap` where the proof failed.
				if err := leg.RefusalUnder(fname, tg, checked); err != nil {
					return err
				}
				if err := leg.SizeRefusal(fname, tg); err != nil {
					return err
				}
				// DIVISION BY A POWER OF TWO IS A SHIFT where the decision's facts put
				// the dividend in [0, 2^shift-width) (shiftdiv-2026-09-03, ir/shift.go).
				if shifts := ir.SelectShifts(tg, fA); shifts > 0 {
					fmt.Fprintf(os.Stderr, "note: %s: %d division(s) became a shift or a mask\n", fname, shifts)
				}
				// The BACKEND, not the flag — see cmd/build and target-system.md §1.1.
				var code string
				switch backend {
				case "js":
					code, err = js.FromFunc(tg, fA)
				case "java":
					code, err = java.FromFunc(tg, fA)
				case "llvm":
					code, err = llvm.FromFunc(tg, fA)
					// AND EACH PROGRAM FUNCTION IT CALLS (ADR 0101), once per program
					if err == nil {
						var cs map[string]string
						var cf []*ir.Func
						cs, cf, err = llvm.Callees(tg, fA)
						for n, c := range cs {
							if _, have := funcs[n]; !have {
								funcs[n] = c
							}
						}
						for _, c := range cf {
							if !calleeSeen[c.Name] {
								calleeSeen[c.Name] = true
								calleeFuncs = append(calleeFuncs, c)
							}
						}
					}
				case "go":
					code, err = golang.FromFunc(tg, fA)
				default:
					return fmt.Errorf("no code generator for backend %q", backend)
				}
				if err != nil {
					return err
				}
				funcs[fname] = code
				// THE IR (ADR 0032, ADR 0038): the IR_P the printer just read, which is
				// the published contract. It is written beside the code; cmd/check's
				// `ir` step reads it and prints it again (docs/spec/ir.md §10, §11).
				if irOut != "" {
					irProg.Funcs = append(irProg.Funcs, fA.Clone())
				}
			}
			return nil
		}()
		if n, ok := ir.KeptCallee(err, K); ok {
			drop[n] = true
			continue
		}
		// P4'S NET (ADR 0102, 0113): a contract proves less than its sites
		// (Theorem 3), so a refusal with K ≠ ∅ may be K's. K = ∅ is then the
		// verdict, and no definition is kept.
		if err != nil && len(K) > 0 {
			for n := range K {
				drop[n] = true
			}
			fmt.Fprintf(os.Stderr, "note: every definition inlined: kept, %s\n", firstLine(err.Error()))
			continue
		}
		if err != nil {
			return err
		}
		if len(K) > 0 {
			fmt.Fprintf(os.Stderr, "note: %d definition(s) kept as functions, %d inlined by their contracts\n", len(K), len(drop))
			// each kept definition's proofs, once, as an entry's are reported
			for _, kc := range ir.KeptCounts(tg) {
				fmt.Fprintf(os.Stderr, "note: %s (kept): %d of %d integer operations bounded; "+
					"%d of %d loop(s) proven terminating\n", kc.Name, kc.Proven, kc.Ops, kc.Halts, kc.Loops)
			}
		}
		break
	}
	if irOut != "" {
		irProg.Funcs = append(irProg.Funcs, calleeFuncs...)
	}
	var text2 string
	switch backend {
	case "js":
		text2 = emit.JSFile(funcs)
	case "java":
		base := filepath.Base(out)
		text2 = emit.JavaFile(strings.TrimSuffix(base, ".java"), funcs)
	case "llvm":
		text2 = llvm.File(tg, funcs, "")
		// A TRIPLE'S RUNTIME (ADR 0123): each export at the symbol the code
		// generator calls, by its convention
		if runtimeCC != "" {
			for _, u := range units {
				if u.qual == "" {
					continue
				}
				sym := strings.ReplaceAll(u.local, "-", "_")
				e, err := llvm.RuntimeEntry(funcs[u.name], sym, runtimeCC)
				if err != nil {
					return err
				}
				text2 += "\n" + e
			}
		}
	case "go":
		text2 = emit.File(goPackage, funcs)
	default:
		return fmt.Errorf("no code generator for backend %q", backend)
	}
	if err := os.WriteFile(out, []byte(text2), 0o644); err != nil {
		return err
	}
	if irOut != "" {
		writeIR(tg, irProg, irErrs)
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

package emit_test

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

func winTarget(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatalf("load windows target: %v", err)
	}
	return tg
}

// between returns the emitted lines from the first label starting with `from`
// to the first starting with `to`.
func between(code, from, to string) string {
	lines := strings.Split(code, "\n")
	start := -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if start < 0 && strings.HasPrefix(t, from) && strings.HasSuffix(t, ":") {
			start = i + 1
		} else if start >= 0 && strings.HasPrefix(t, to) && strings.HasSuffix(t, ":") {
			return strings.Join(lines[start:i], "\n")
		}
	}
	return ""
}

func allProgSigs(p *core.Program) []*core.Sig {
	out := make([]*core.Sig, 0, len(p.Sigs))
	for _, s := range p.Sigs {
		out = append(out, s)
	}
	return out
}

// reduce normalizes the definition t of a program in J on target.
func reduce(t *testing.T, src, target string) *core.Term {
	t.Helper()
	forms, err := core.Read(src)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	tg, err := emit.LoadTarget("../targets/" + target + ".oro")
	if err != nil {
		t.Fatalf("target: %v", err)
	}
	prog, _, err := tg.LoadProgram(forms)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	env, err := tg.Env(prog)
	if err != nil {
		t.Fatalf("env: %v", err)
	}
	t0, ok := prog.Defs["t"]
	if !ok {
		t.Fatalf("the program defines no t")
	}
	out, err := core.Normalize(t0, env, core.DefaultFuel)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	return out
}

// goNative is the NATIVE Go target, targets/go/. A target that does not know
// a name raises no obligation for it: the first draft of these tests ran on
// the portable layer, whose names were not the `go.` ones, and passed
// vacuously.
func goNative(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatalf("load native go target: %v", err)
	}
	return tg
}

// litTarget declares one host call over a byte table, as `hex.Encode` does —
// on the host asked for, because the two hosts spell that byte table
// differently and that difference is the point.
func litTarget(t *testing.T, host string) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/" + host)
	if err != nil {
		t.Fatal(err)
	}
	form := "len(%s)"
	if host == "java" {
		form = "%s.length"
	}
	tg.SetPrim("x.take", emit.Prim{Name: "x.take", Args: []string{"array int 0 255"},
		Result: "int", Kind: "expr", Form: form, Pure: true})
	return tg
}

// lit builds `(array e…)`.
func lit(vs ...int64) *core.Term {
	kids := []*core.Term{core.Name("array")}
	for _, v := range vs {
		kids = append(kids, core.Int(v))
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// takes builds the two shapes a literal reaches a declared parameter through:
// straight into the call, and bound by a `let` the body then hands over.
func takes(l *core.Term) map[string]*core.Term {
	return map[string]*core.Term{
		"argument": core.Fn(nil, core.App(core.Name("x.take"), l)),
		"let-bound": core.Fn(nil, core.App(core.Name("let"), l,
			core.Fn([]string{"d"}, core.App(core.Name("x.take"), core.Name("d"))))),
	}
}

// mapSrc is the program these tests emit. It goes through the REAL pipeline —
// read, load, reduce — because the emitter never sees source: reduction turns
// `case` into the Church eliminator applied to the read, and
// `((m k) (fn (#t #p) …))` is the shape the backend has to know. Handing the
// emitter a beta-redex would test a term nothing emits, and the residual cannot
// simply be pasted in because the reader does not round-trip a desugared loop.
// n ∈ 0..8: at most 8 inserts into a map of capacity 8 (ADR 0121), which the compiler that ships decides; k a word, since an
// entry's Int is ℤ (ADR 0147) and a map read at a key of any size waits on a trigger (finding 111)
const mapSrc = "use go\nexport fn run(n ∈ 0..8, k ∈ -2^63..2^63-1) (Int) {\n    m = build_map(8,\n        fn(m) {\n            loop m = m, i = 0 {\n                go.`>=`(i, n) -> m\n                else -> again(insert(m, i, go.`*`(i, 10)), go.`+`(i, 1))\n            }\n        })\n    case m[k] { 'some(v) -> v; 'none -> -1 }\n}\n"

func mustRead(t *testing.T, src string) *core.Term {
	t.Helper()
	term, err := core.ReadTerm(src)
	if err != nil {
		t.Fatal(err)
	}
	return term
}

func receiveTarget(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	tg.SetPrim("x.decode", emit.Prim{Name: "x.decode", Args: []string{"string"},
		Results: []string{"int -2147483648 2147483647", "int"},
		Kind:    "expr", Form: "utf8.DecodeRuneInString(%s)", Import: "unicode/utf8"})
	tg.SetPrim("x.rev8", emit.Prim{Name: "x.rev8", Args: []string{"int 0 255"},
		Result: "int 0 255", Kind: "expr", Form: "bits.Reverse8(uint8(%s))", Import: "math/bits"})
	tg.SetPrim("x.count", emit.Prim{Name: "x.count", Args: []string{"string"},
		Result: "int", Kind: "expr", Form: "utf8.RuneCountInString(%s)", Import: "unicode/utf8"})
	return tg
}

func strSig(p string) *core.Sig {
	return &core.Sig{Params: []core.SigParam{{Name: p, Type: "string"}}, Result: "int"}
}

func sigOf(t *testing.T, decl string) *core.Sig {
	t.Helper()
	src := "fn sq(n ∈ " + decl + ") (Int) { n }"
	forms, err := core.Read(src)
	if err != nil {
		t.Fatalf("read sig %s: %v", decl, err)
	}
	for _, f := range forms {
		if f.Sig != nil && f.Name == "sq" {
			return f.Sig
		}
	}
	t.Fatalf("read %s: no claim", src)
	return nil
}

// refineOn runs the REFINEMENT pass, which is where a bounds obligation is
// discharged. genOn only emits, and the hole below was invisible until this
// existed — the emitter is perfectly happy to write `a[i]` for any i.
func refineOn(t *testing.T, target, src, name string) error {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/" + target)
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := tg.LoadProgram(forms)
	if err != nil {
		t.Fatal(err)
	}
	env, err := tg.Env(prog)
	if err != nil {
		t.Fatal(err)
	}
	q := prog.Exports[0]
	nf, err := core.Normalize(prog.Defs[q], env, core.DefaultFuel)
	if err != nil {
		t.Fatal(err)
	}
	_, err = emit.Refine(tg, name, prog.Sigs[q], nf)
	return err
}

// normGo reads, loads and reduces a program's first export against the Go
// target, returning the residual and its signature.
func normGo(t *testing.T, src string) (*emit.Target, *core.Term, *core.Sig) {
	t.Helper()
	tg := goNative(t)
	forms, err := core.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	prog, _, err := tg.LoadProgram(forms)
	if err != nil {
		t.Fatal(err)
	}
	env, err := tg.Env(prog)
	if err != nil {
		t.Fatal(err)
	}
	q := prog.Exports[0]
	nf, err := core.Normalize(prog.Defs[q], env, core.DefaultFuel)
	if err != nil {
		t.Fatal(err)
	}
	return tg, nf, prog.Sigs[q]
}

// decision is what the IR's decision says of a residual (ir.Decide, spec §7):
// the counted integer operations and the proven ones, the loops and the ones
// proven to terminate, and each unproven operation with its interval.
type decision struct {
	Ops, Proven, Loops, Terminates int
	Unproven                       []string
}

// decideOn lowers a residual and decides it, as the drivers do before the
// representation selections. It is the instrument for a test that pins what the
// compiler proves of a shape.
func decideOn(t *testing.T, tg *emit.Target, sig *core.Sig, nf *core.Term) decision {
	t.Helper()
	f, err := ir.Lower(tg, "t", sig, emit.EraseAscriptions(nf), ir.Options{Decided: true})
	if err != nil {
		t.Fatalf("lowering: %v", err)
	}
	leg := ir.Decide(tg, f, false)
	return decision{Ops: leg.Ops, Proven: leg.Proven, Loops: leg.Loops, Terminates: leg.Halts, Unproven: leg.Unproven}
}

// entryTerm is the term a test reduces: the program's definition t, J having
// no bare term at the top level (jswitch, step 5b).
func entryTerm(t *testing.T, prog *core.Program, terms []*core.Term) *core.Term {
	t.Helper()
	if len(terms) > 0 {
		return terms[0]
	}
	if d, ok := prog.Defs["t"]; ok {
		return d
	}
	t.Fatal("the program defines no t")
	return nil
}

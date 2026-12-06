package emit_test

import (
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

func winTarget(t *testing.T) *emit.Target {
	t.Helper()
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatalf("load windows target: %v", err)
	}
	return tg
}

func allProgSigs(p *core.Program) []*core.Sig {
	out := make([]*core.Sig, 0, len(p.Sigs))
	for _, s := range p.Sigs {
		out = append(out, s)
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

// lit builds `(array e…)`.
func lit(vs ...int64) *core.Term {
	kids := []*core.Term{core.Name("array")}
	for _, v := range vs {
		kids = append(kids, core.Int(v))
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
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

// decision is what the IR's decision says of a program (ir.Decide, spec §7): the counted integer operations and the proven ones,
// the loops and the ones proven to terminate, and each unproven operation with its interval (decideSrc, staged by the evaluator).
type decision struct {
	Ops, Proven, Loops, Terminates int
	Unproven                       []string
}

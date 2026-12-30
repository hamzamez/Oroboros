package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// AN ANSWER IS STORED UNDER ALL IT RESTS ON (fitstore.go): the question, how it is asked, and what the decision found of the values and marked on the operations, each of which another key. FAULT: what was found is left out, and
// what is proven of an x below 10 is taken for any x.
func TestAnAnswersKeyHasWhatWasFound(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	was := NoCache
	NoCache = false
	defer func() { NoCache = was }()
	key := func(change func(f *Func, q *Stmt)) string {
		t.Helper()
		tg, p, err := compilePath(t, written(t, "export fn f(x ∈ 0..100, y ∈ 0..100) (Int) { x + y }"), "go", Options{})
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		f.facts = runAnalysis(tg, f, true).fs
		f.Body.Stmts = append(f.Body.Stmts, Stmt{Op: ORequire, Args: []V{f.Params[0]}, Claim: &Claim{Of: "a fit", What: "a fit", Asked: true, P: Cmp("ge", &Expr{K: EArg}, Const(0))}})
		change(f, &f.Body.Stmts[len(f.Body.Stmts)-1])
		k, ok := fitsKey(tg, f)
		if !ok {
			t.Fatal("nothing is stored: this test asks nothing")
		}
		return k
	}
	nothing := func(*Func, *Stmt) {}
	below := func(f *Func, _ *Stmt) { f.facts[f.Params[0]].v = iv{hi: ei(9)} }
	of := key(nothing)
	if key(nothing) != of {
		t.Fatal("one function has two keys")
	}
	for what, change := range map[string]func(*Func, *Stmt){
		"what is known of a value": below,
		"the question":             func(_ *Func, q *Stmt) { q.Claim.P = Cmp("ge", &Expr{K: EArg}, Const(1)) },
		"what it is asked of":      func(f *Func, q *Stmt) { q.Args = []V{f.Params[1]} },
		"whether it is sought":     func(_ *Func, q *Stmt) { q.Claim.Unsought = true },
		"what was proven before":   func(f *Func, _ *Stmt) { s := &f.Body.Stmts[len(f.Body.Stmts)-2]; s.Lemma, s.Type = true, "int 0 9" },
	} {
		if key(change) == of {
			t.Errorf("%s is no part of the key", what)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantFitsWithoutFacts = true
	defer func() { PlantFitsWithoutFacts = false }()
	if key(nothing) != key(below) {
		t.Error("with what was found left out, another fact is another key: the test cannot fail")
	}
}

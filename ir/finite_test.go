package ir

import (
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A FORMULA OF FINITE RANGES IS ITS CASES (finite.go): what Closed answers is what the formula says over ℤ, asked of the run's own evaluator, which has every integer; and where a case leaves the machine
// integer it answers nothing.
func TestAFormulaOfFiniteRangesIsItsCases(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var term func(d int, vs []string) *Expr
	var prop func(d int, vs []string) *Prop
	term = func(d int, vs []string) *Expr {
		if d == 0 || r.Intn(4) == 0 {
			if len(vs) > 0 && r.Intn(3) > 0 {
				return &Expr{K: EVar, X: vs[r.Intn(len(vs))]}
			}
			n := int64(r.Intn(9) - 4)
			if r.Intn(12) == 0 {
				n <<= 60
			}
			return Const(n)
		}
		if r.Intn(6) == 0 {
			return &Expr{K: EIte, Cond: prop(0, vs), L: term(d-1, vs), R: term(d-1, vs)}
		}
		if r.Intn(6) == 0 {
			return &Expr{K: ESym, X: []string{"&", "|", "⊕"}[r.Intn(3)], Args: []*Expr{term(d-1, vs), term(d-1, vs)}}
		}
		return Binary([]ExprKind{EAdd, ESub, EMul, EDiv, ERem, EMod}[r.Intn(6)], term(d-1, vs), term(d-1, vs))
	}
	prop = func(d int, vs []string) *Prop {
		switch k := r.Intn(6); {
		case d > 0 && k < 2:
			x := string(rune('a' + len(vs)))
			lo := int64(r.Intn(7) - 4)
			dom := All(Cmp("le", Const(lo), &Expr{K: EVar, X: x}), Cmp("lt", &Expr{K: EVar, X: x}, Const(lo+int64(r.Intn(6)))))
			return &Prop{K: []PropKind{PForall, PExists}[k], X: x, Subs: []*Prop{dom, prop(d-1, append(vs[:len(vs):len(vs)], x))}}
		case d > 0 && k == 2:
			return Neg(prop(d-1, vs))
		case d > 0 && k == 3:
			return All(prop(d-1, vs), prop(d-1, vs))
		case d > 0 && k == 4:
			return Any(prop(d-1, vs), prop(d-1, vs))
		}
		return Cmp([]string{"eq", "ne", "lt", "le", "gt", "ge"}[r.Intn(6)], term(2, vs), term(2, vs))
	}
	said, no := 0, 0
	for i := 0; i < 20000; i++ {
		p := prop(4, nil)
		got, known := Closed(p)
		if !known {
			no++
			continue
		}
		in := &interp{}
		want, ok := in.propAt(p, nil, nil)
		if !ok {
			continue
		}
		said++
		if got != want {
			t.Fatalf("%s: its cases say %v and the run %v", p.Show(nil), got, want)
		}
	}
	if said < 5000 || no < 100 {
		t.Errorf("%d formulas were compared and %d left unsaid: the search shows little", said, no)
	}
	x := &Expr{K: EVar, X: "x"}
	past := &Prop{K: PForall, X: "x", Subs: []*Prop{All(Cmp("le", Const(1), x), Cmp("le", x, Const(2))), Cmp("gt", Binary(EMul, x, Const(1<<62)), Const(9))}}
	if holds, known := Closed(past); known {
		t.Errorf("∀ x ∈ 1..2 : x * 2^62 > 9 has a case past the machine integer, and is said %v", holds)
	}
	// a remainder and its modulus, each of a machine integer, whose sum is of none (found by this search's seed 5, 2026-12-28)
	near := &Prop{K: PForall, X: "x", Subs: []*Prop{All(Cmp("le", Const(0), x), Cmp("le", x, Const(9))), Cmp("lt", Binary(EMod, Binary(EAdd, x, Const(1<<62)), Const(1<<62+10000)), Const(10))}}
	if holds, known := Closed(near); holds || !known {
		t.Errorf("x + 2^62 leaves itself of 2^62 + 10000, which is not below 10, and is said %v, %v", holds, known)
	}
	if !planted.Due(t) {
		return
	}
	PlantFiniteModWraps = true
	if holds, _ := Closed(near); !holds {
		t.Error("PlantFiniteModWraps: the law is not said true, so this test cannot see it")
	}
	PlantFiniteModWraps = false
	PlantFiniteWraps = true
	defer func() { PlantFiniteWraps = false }()
	if holds, known := Closed(&Prop{K: PForall, X: "x", Subs: []*Prop{All(Cmp("le", Const(2), x), Cmp("le", x, Const(2))), past.Subs[1]}}); !known || holds {
		t.Errorf("PlantFiniteWraps: x * 2^62 > 9 at 2 is said %v, %v: the fault is not what wraps", holds, known)
	}
}

// A FORMULA'S ANSWER IS KEPT (finite.go): it is of its text, so what was run once is not run again, and another formula of as many cases is another.
func TestAFormulasAnswerIsKept(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	defer func(d bool) { NoCache = d }(NoCache)
	NoCache = false
	// ∀ a, b, c ∈ 0..99 : (a + b) + c = a + (b + c), or with a difference in one place
	law := func(op ExprKind) *Prop {
		v := func(x string) *Expr { return &Expr{K: EVar, X: x} }
		p := Cmp("eq", Binary(op, Binary(op, v("a"), v("b")), v("c")), Binary(op, v("a"), Binary(op, v("b"), v("c"))))
		for _, x := range []string{"c", "b", "a"} {
			p = &Prop{K: PForall, X: x, Subs: []*Prop{All(Cmp("le", Const(0), v(x)), Cmp("le", v(x), Const(99))), p}}
		}
		return p
	}
	want := func(what string, p *Prop, yes bool, hits, stores int) {
		t.Helper()
		h, s := AnswerStats.Hits.Get(), AnswerStats.Stores.Get()
		holds, known := Closed(p)
		if h, s = AnswerStats.Hits.Get()-h, AnswerStats.Stores.Get()-s; holds != yes || !known || h != hits || s != stores {
			t.Errorf("%s: %v, known %v, %d of the store and %d stored; want %v, %d, %d", what, holds, known, h, s, yes, hits, stores)
		}
	}
	want("a law", law(EAdd), true, 0, 1)
	want("asked again", law(EAdd), true, 1, 0)
	want("one that is none", law(ESub), false, 0, 1)
	want("and again", law(ESub), false, 1, 0)
	NoCache = true
	want("with no store", law(EAdd), true, 0, 0)
	NoCache = false
	if !planted.Due(t) {
		return
	}
	PlantClosedKeyNoText = true
	defer func() { PlantClosedKeyNoText = false }()
	Closed(law(EAdd))
	if holds, _ := Closed(law(ESub)); !holds {
		t.Error("keyed by nothing it says, another formula should have been given the first one's answer")
	}
}

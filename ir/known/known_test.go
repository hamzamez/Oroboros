package known_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hamzamez/oroboros/ir/known"
	"github.com/hamzamez/oroboros/presburger"
)

func named(n string) func() *presburger.Formula {
	return func() *presburger.Formula { return presburger.Prop(n) }
}

// follows is whether goal is proven from the facts at the point way, where each of came is so.
func follows(way []known.Point, goal *presburger.Formula, came []string, facts ...known.Fact) bool {
	s := known.At(way)
	for _, f := range facts {
		s.Add(f)
	}
	for _, c := range came {
		s.Suppose(presburger.Prop(c))
	}
	s.Suppose(presburger.Not(goal))
	return presburger.NewContext().Quick(s.All()) == presburger.Unsat
}

// EACH WAY A FACT WAS KNOWN WHERE IT DOES NOT HOLD, ATTEMPTED (reached, holds and laws-2026-12-14): the function is `if … { A: x > 5; loop { B: x > 7 } } else { E }` by its statement 2, and past it.
func TestAFactIsKnownWhereItHolds(t *testing.T) {
	body := known.Body()
	a, e := body.Part(named("then")), body.Part(named("else"))
	b := a.Part(named("left"))
	x := presburger.Var("x")
	above := func(n int64) *presburger.Formula { return presburger.Ge(x.Add(presburger.Const(n+1), -1)) }
	inA, inB := known.Said(a.Head(), above(5)), known.Said(b.Head(), above(7))
	after, inE, deep := []known.Point{body.Past(3)}, []known.Point{e.Past(0), body.Past(2)}, []known.Point{b.Past(1), a.Past(1), body.Past(2)}
	for _, c := range []struct {
		what string
		way  []known.Point
		goal *presburger.Formula
		came []string
		by   []known.Fact
		want bool
	}{
		{"an arm's, in it", deep, above(5), nil, []known.Fact{inA}, true},
		{"an arm's, after it", after, above(5), nil, []known.Fact{inA}, false},
		{"an arm's, in the other", inE, above(5), nil, []known.Fact{inA}, false},
		{"an arm's, after it, where it was taken", after, above(5), []string{"then"}, []known.Fact{inA}, true},
		{"a loop's in the arm, where the arm was taken", after, above(7), []string{"then"}, []known.Fact{inB}, false},
		{"a loop's in the arm, where both were come to", after, above(7), []string{"then", "left"}, []known.Fact{inB}, true},
		{"what follows from both, after", after, above(6), []string{"then"}, []known.Fact{known.From(above(6), inA, inB)}, false},
		{"what is false in an arm, after it", after, above(5), nil, []known.Fact{known.Said(a.Head(), presburger.Or())}, false},
		{"a later statement's", after, above(5), nil, []known.Fact{known.Said(body.Past(3), above(5))}, false},
		{"an earlier one's", after, above(5), nil, []known.Fact{known.Said(body.Past(2), above(5))}, true},
		{"an instance of a later law", after, above(5), nil, []known.Fact{known.From(above(5), known.Said(body.Past(4), above(9)))}, false},
		{"a law of arithmetic", inE, above(5), nil, []known.Fact{known.Always(above(5))}, true},
	} {
		if got := follows(c.way, c.goal, c.came, c.by...); got != c.want {
			t.Errorf("%s: known %v, and to be %v", c.what, got, c.want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a fact that says nothing is added")
		}
	}()
	known.At(after).Add(known.Fact{})
}

// WHAT NO PLACE IS ASKED OF IS A SHORT LIST, each with why it needs none. The compiler makes every other fact say where; one more of these is to be argued for here.
func TestWhatIsKnownAnywhereIsAList(t *testing.T) {
	want := map[string]map[string]int{
		"Always": {
			"prove.go": 5, // the name of a choice, which its join defines; a value of no region (of); what is computed of others, a product's and a quotient's laws (a side with no home); a spec's equation, under its domain; and a function's law, F(x̄) ∈ its set and what it promises, with x̄ ∈ its sets and its `where` the law's own premise (lawMet)
			// equal reads at equal places, equal quotients, an instance under its ∀'s name, the quotient's adjunction at a number, equal functions at equal arguments; the two planted faults; and six laws of ℤ with their premises in
			// them, true of any integers and so of any place: the adjunction at a term, a quotient by its divisor, a product and its factor, the same strictly, a product and its factor's bound, and a quotient times its divisor, less than the divisor below what was divided
			"content.go": 12,
		},
		"Suppose": {"prove.go": 1}, // a question's own, and a rank's through it (suppose)
		"Follows": {"spec.go": 1},  // an equation known, multiplied
		"suppose": {"prove.go": 1, "rank.go": 2},
	}
	files, _ := filepath.Glob("../*.go")
	if len(files) < 50 {
		t.Fatal("the prover's files are not here")
	}
	got := map[string]map[string]int{}
	for what := range want {
		got[what] = map[string]int{}
	}
	use := regexp.MustCompile(`(?:known|q|by)\.(Always|Suppose|Follows|suppose)\b`)
	for _, f := range files {
		if regexp.MustCompile(`_test\.go$`).MatchString(f) {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range use.FindAllStringSubmatch(string(src), -1) {
			got[m[1]][filepath.Base(f)]++
		}
	}
	for what, by := range got {
		for f, n := range by {
			if n != want[what][f] {
				t.Errorf("%s in %s: %d, and the list says %d", what, f, n, want[what][f])
			}
		}
		for f, n := range want[what] {
			if by[f] != n {
				t.Errorf("%s in %s: %d, and the list says %d", what, f, by[f], n)
			}
		}
	}
}

// WHAT IS KNOWN IS A SET: a fact told again where it was told adds nothing, and the same formula told of another point is another fact, since what it rests on
// is (bigcompile-2026-12-23: a choice of four results was known four times, and in what each of its arms knew four times again).
func TestAFactToldAgainIsKnownOnce(t *testing.T) {
	body := known.Body()
	a, e := body.Part(named("then")), body.Part(named("else"))
	f := presburger.Ge(presburger.Var("x"))
	s := known.At([]known.Point{body.Past(3)})
	for i := 0; i < 3; i++ {
		s.Add(known.Said(a.Head(), f))
	}
	if s.Len() != 1 {
		t.Errorf("one fact told three times is known %d times", s.Len())
	}
	if _, ok := s.Add(known.Said(e.Head(), f)); !ok || s.Len() != 2 {
		t.Errorf("the same said in the other arm is another fact; %d known", s.Len())
	}
	if _, ok := s.Add(known.Always(f)); !ok || s.Len() != 3 {
		t.Errorf("and said of every point is another; %d known", s.Len())
	}
}

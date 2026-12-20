package presburger

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/hamzamez/Oroboros/planted"
)

// A DISJUNCTION IS READ WHEN IT MOVES (simplex.go, unmoved; moved-2026-12-19), and the search is the one that read every disjunction at every round: the same answer by the same
// choices, the same bounds moved and the same pivots, over random questions of many disjunctions, from a fresh seed. Planted: a disjunction counted once and for good.
func TestADisjunctionIsReadWhenItMoves(t *testing.T) {
	seed := time.Now().UnixNano() % 1e9
	type end struct {
		r                  Result
		made, steps, clock int
	}
	run := func(fs []*Formula) (all []end) {
		quickEnded = func(q *quick) { all = append(all, end{made: q.made, steps: q.steps, clock: int(q.clock)}) }
		defer func() { quickEnded = nil }()
		c := NewContext()
		r := c.Quick(fs)
		w := c.Within(fs, 12)
		return append(all, end{r: r}, end{r: w})
	}
	r := rand.New(rand.NewSource(seed))
	term := func() Lin {
		l := Const(int64(r.Intn(21) - 10))
		for i := 0; i < 1+r.Intn(3); i++ {
			l = l.Add(Var(fmt.Sprintf("x%d", r.Intn(6))), int64(r.Intn(7)-3))
		}
		return l
	}
	var f func(d int) *Formula
	f = func(d int) *Formula {
		switch {
		case d > 0 && r.Intn(3) > 0:
			xs := make([]*Formula, 2+r.Intn(3))
			for i := range xs {
				xs[i] = f(d - 1)
			}
			if r.Intn(3) == 0 {
				return And(xs...)
			}
			return Or(xs...)
		case r.Intn(5) == 0:
			return Prop(fmt.Sprintf("p%d", r.Intn(4)))
		case r.Intn(5) == 0:
			return EqF(term())
		case r.Intn(5) == 0:
			return Not(f(0))
		}
		return Ge(term())
	}
	n, made, other, got := planted.Sample(4000), 0, 0, map[Result]int{}
	for i := 0; i < n; i++ {
		fs := make([]*Formula, 6+r.Intn(14))
		for k := range fs {
			fs[k] = f(3)
		}
		a := run(fs)
		PlantEveryRoundReadsAll = true
		b := run(fs)
		PlantEveryRoundReadsAll = false
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Fatalf("seed %d, question %d: %v, and reading every disjunction %v\n%v", seed, i, a, b, fs)
		}
		got[a[len(a)-2].r]++
		for _, e := range a {
			made += e.made
		}
		if planted.Due(t) {
			PlantMovedUnread = true
			if fmt.Sprint(run(fs)) != fmt.Sprint(b) {
				other++
			}
			PlantMovedUnread = false
		}
	}
	t.Logf("seed %d: %d questions, %v by answer, %d choices made; %d differ where nothing is seen to move", seed, n, got, made, other)
	if made < n/2 || len(got) < 2 {
		t.Errorf("%d choices over %d questions and answers %v: too little is searched to compare", made, n, got)
	}
	if planted.Due(t) && other == 0 {
		t.Error("with no move seen every search is the same: the test cannot see one")
	}
}

package presburger

import (
	"fmt"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// ALL THE SEARCHES OF A QUESTION HAVE ONE BUDGET. Nine numbers of 0..7, no two alike, is false, and every way of ordering them is tried before that is known. Each search is ended by its own budget, and a question makes hundreds.
func TestAQuestionsSearchesHaveOneBudget(t *testing.T) {
	v := func(i int) Lin { return Var(fmt.Sprintf("x%d", i)) }
	fs := []*Formula{Ge(v(0))}
	for i := range 9 {
		fs = append(fs, Ge(v(i)), Ge(Const(7).Add(v(i), -1)))
		for j := range i {
			fs = append(fs, Not(EqF(v(i).Add(v(j), -1))))
		}
	}
	work := func() (sum int) {
		quickEnded = func(q *quick) { sum += q.work }
		defer func() { quickEnded = nil }()
		NewContext().Lazily(fs, true)
		return sum
	}
	was := LazyWork
	LazyWork = 100_000
	defer func() { LazyWork = was }()
	if n := work(); n > 2*LazyWork { // the last search is ended where it next reads its facts, and one that another asks for begins
		t.Errorf("a question with a budget of %d did %d", LazyWork, n)
	}
	if !planted.Due(t) {
		return
	}
	PlantLazyUncounted = true
	defer func() { PlantLazyUncounted = false }()
	if n := work(); n <= 2*LazyWork {
		t.Errorf("each search by itself, the question did %d, so this test cannot see the rule", n)
	} else {
		t.Logf("%d with none", n)
	}
}

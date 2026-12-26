package ir

import (
	"fmt"
	"testing"

	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/presburger"
)

// AN ANSWER IS OF ITS QUESTION (answer.go): asked again, by another prover, it is the store's; one fact changed, or their order, it is another question's. A false answer kept is a false claim proven, so the fault gives
// a question the answer of one with as many facts.
func TestAnAnswerIsOfItsQuestion(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	defer func(d bool) { NoCache = d }(NoCache)
	NoCache = false
	was := answerWorth
	answerWorth = 0
	defer func() { answerWorth = was }()
	x := func(i int) presburger.Lin { return presburger.Var(fmt.Sprintf("x%d", i)) }
	// x0 < x1 < … < x9 and xk < x0, which nothing satisfies where k > 0, or x0 < xk, which many do
	chain := func(up bool) []*presburger.Formula {
		var fs []*presburger.Formula
		for i := 0; i < 9; i++ {
			fs = append(fs, presburger.Ge(x(i+1).Add(x(i), -1).Add(presburger.Const(1), -1)))
		}
		d := x(0).Add(x(9), -1)
		if up {
			d = x(9).Add(x(0), -1)
		}
		return append(fs, presburger.Ge(d))
	}
	ask := func(fs []*presburger.Formula) (yes bool, hits, stores int) {
		h, s := AnswerStats.Hits.Get(), AnswerStats.Stores.Get()
		yes = (&prover{ctx: presburger.NewContext()}).refuted(fs, true)
		return yes, AnswerStats.Hits.Get() - h, AnswerStats.Stores.Get() - s
	}
	want := func(what string, fs []*presburger.Formula, yes bool, hits, stores int) {
		t.Helper()
		if y, h, s := ask(fs); y != yes || h != hits || s != stores {
			t.Errorf("%s: refuted %v, %d of the store and %d stored; want %v, %d, %d", what, y, h, s, yes, hits, stores)
		}
	}
	want("a circle", chain(false), true, 0, 1)
	want("asked again", chain(false), true, 1, 0)
	want("a chain, as many facts", chain(true), false, 0, 1)
	want("and again", chain(true), false, 1, 0)
	turned := chain(false)
	turned[0], turned[1] = turned[1], turned[0]
	want("in another order, another question", turned, true, 0, 1)
	NoCache = true
	want("with no store", chain(false), true, 0, 0)
	NoCache = false
	if !planted.Due(t) {
		return
	}
	PlantAnswerKeyNoFacts = true
	defer func() { PlantAnswerKeyNoFacts = false }()
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	want("the fault: a circle", chain(false), true, 0, 1)
	want("the fault: the chain is given its answer", chain(true), true, 1, 0)
}

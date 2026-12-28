package ir

import (
	"fmt"
	"testing"
	"time"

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

// AN ANSWER IS OF THE PROCEDURES AND OF NO MORE OF THE COMPILER: one that another compiler stored is read, and one that other procedures stored is not.
func TestAnAnswerIsOfTheProcedures(t *testing.T) {
	defer func(d bool, w time.Duration, exe string, code func() string) {
		NoCache, answerWorth, exeSum, presburger.Code = d, w, exe, code
	}(NoCache, answerWorth, exeHash(), presburger.Code)
	NoCache, answerWorth = false, 0
	x := presburger.Var("x")
	none := []*presburger.Formula{presburger.Ge(x), presburger.Ge(presburger.Const(-1).Add(x, -1))} // 0 ≤ x and x ≤ -1
	// again says whether an answer stored is read once what is given it has changed
	again := func(change func()) bool {
		t.Setenv("ORO_CACHE_DIR", t.TempDir())
		ask := func() {
			if !(&prover{ctx: presburger.NewContext()}).refuted(none, true) {
				t.Error("a number of none is not refuted")
			}
		}
		ask()
		change()
		h := AnswerStats.Hits.Get()
		ask()
		return AnswerStats.Hits.Get() > h
	}
	n := 0
	compiler := func() { n++; exeSum = fmt.Sprint("another ", n) }
	procedures := func() { n++; s := fmt.Sprint("another ", n); presburger.Code = func() string { return s } }
	if !again(compiler) {
		t.Error("another compiler with the same procedures asks again")
	}
	if again(procedures) {
		t.Error("other procedures read what these answered")
	}
	if !planted.Due(t) {
		return
	}
	PlantAnswerOfTheCompiler = true
	if again(compiler) {
		t.Error("PlantAnswerOfTheCompiler: read still, so this test cannot see it")
	}
	PlantAnswerOfTheCompiler = false
	PlantAnswerOfAnyCode = true
	defer func() { PlantAnswerOfAnyCode = false }()
	if !again(procedures) {
		t.Error("PlantAnswerOfAnyCode: not read, so this test cannot see it")
	}
}

// A QUICK QUESTION THAT HAS GONE LONG LOOKS FOR ITS ANSWER, whichever of the three it is, and gets the one a search gives. And an answer is of the procedure it was asked of: to the long search a question is refuted or not, and to the quick one
// it may have a model too, so what is stored of the one is not said by the other.
func TestAnAnswerIsOfItsProcedure(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	defer func(d bool, a, l, q time.Duration) { NoCache, answerWorth, lookWorth, quickWorth = d, a, l, q }(NoCache, answerWorth, lookWorth, quickWorth)
	NoCache, answerWorth, lookWorth, quickWorth = false, 0, 0, 0
	x, y := presburger.Var("x"), presburger.Var("y")
	for what, c := range map[string]struct {
		fs   []*presburger.Formula
		want presburger.Result
	}{
		"none": {[]*presburger.Formula{presburger.Ge(x), presburger.Ge(presburger.Const(-1).Add(x, -1))}, presburger.Unsat},
		"one":  {[]*presburger.Formula{presburger.Ge(x), presburger.Ge(presburger.Const(5).Add(x, -1))}, presburger.Sat},
		"a ∀":  {[]*presburger.Formula{presburger.Ge(x), presburger.Forall("y", presburger.Ge(y.Add(x, -1)))}, presburger.Unknown},
	} {
		ask := func(stored bool) (presburger.Result, int) {
			NoCache = !stored
			h := AnswerStats.Hits.Get()
			r := (&prover{ctx: presburger.NewContext()}).quickly(c.fs)
			return r, AnswerStats.Hits.Get() - h
		}
		if r, _ := ask(false); r != c.want {
			t.Fatalf("%s: %v with no store, want %v", what, r, c.want)
		}
		if r, h := ask(true); r != c.want || h != 0 {
			t.Errorf("%s: %v, %d read, the first time", what, r, h)
		}
		if r, h := ask(true); r != c.want || h != 1 {
			t.Errorf("%s: %v, %d read, asked again; want %v of the store", what, r, h, c.want)
		}
	}
	// one question to both: what the long search says of it is not the quick one's
	fs := []*presburger.Formula{presburger.Ge(x), presburger.Ge(presburger.Const(7).Add(x, -1))}
	both := func() presburger.Result {
		t.Setenv("ORO_CACHE_DIR", t.TempDir())
		NoCache = false
		p := &prover{ctx: presburger.NewContext()}
		p.refuted(fs, false)
		return p.quickly(fs)
	}
	if r := both(); r != presburger.Sat {
		t.Errorf("after another procedure's answer the quick one says %v", r)
	}
	if !planted.Due(t) {
		return
	}
	PlantAnswerOfAnyKind = true
	r := both()
	PlantAnswerOfAnyKind = false
	if r == presburger.Sat {
		t.Error("PlantAnswerOfAnyKind: the quick procedure answers for itself, so this test cannot see it")
	}
}

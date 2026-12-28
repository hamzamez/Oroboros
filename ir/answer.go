package ir

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
	"github.com/hamzamez/oroboros/tally"
)

// A QUESTION OF THE ARITHMETIC IS CLOSED: its facts say all that it is of, so its answer is a function of its text, whatever program, claim or target asked it. A definition's whole verdict is stored under the
// definition's text already (verdict.go), which one constant changed makes another; the questions its claims come to are mostly the ones they were. One constant changed in `examples/io/freq.oro` compiled in 12.1 s, 6 of
// them one law of a sort's comparator asked again of the same facts. So the answer of a question that took long is stored on the machine, as an instance is (instcache.go): the refutation found, and that none was,
// which a refusal pays for as dearly. What it holds is one bit and no fact of the program.
//
// It is a memo and changes no verdict: the key holds the procedures' own text, their faults and every bound of the search, and the facts as they stand, their order with them, since where a bound ends the search the order may
// decide it. IT IS OF THE PROCEDURES AND NOT OF THE COMPILER: they read nothing else of it (presburger/code.go), so a compiler changed anywhere else asks no question again. Until 2026-12-28 the key held the whole executable, and an
// edit of a printer had every one searched for anew.

// answerWorth is how long a question must have taken for its answer to be stored: a read of the store is about a tenth of a millisecond.
var answerWorth = 20 * time.Millisecond

// AnswerStats counts the questions answered by the store, and those stored.
var AnswerStats struct{ Hits, Stores tally.N }

// PlantAnswerKeyNoFacts keys a question by how many facts it has (TestAnAnswerIsOfItsQuestion).
var PlantAnswerKeyNoFacts bool

// PlantAnswerOfTheCompiler keys it by the whole compiler as well, as before (TestAnAnswerIsOfTheProcedures); PlantAnswerOfAnyCode by no text of the procedures, so that what an older one answered is read (the same).
var PlantAnswerOfTheCompiler, PlantAnswerOfAnyCode bool

// refuted says the facts have no model, by a search of few choices and then of what a counterexample breaks (lazy.go); last, that no other attempt follows.
func (x *prover) refuted(hyps []*presburger.Formula, last bool) bool {
	ask := func() bool {
		return x.ctx.Within(hyps, QuickChoices) == presburger.Unsat || x.ctx.Lazily(hyps, last) == presburger.Unsat
	}
	if NoCache || cacheDir() == "" {
		return ask()
	}
	trimOne.Do(trimCache)
	code := presburger.Code()
	if PlantAnswerOfAnyCode {
		code = "any"
	}
	h := sha256.New()
	fmt.Fprintf(h, "answer\x00%s\x00%s\x00%d %d %v %d %d %v %d\x00", code, core.ActivePlantsOf("presburger"), QuickChoices, presburger.LazyRounds, presburger.LazyTaken, presburger.RowBudget, presburger.MemoBound, last, len(hyps))
	if PlantAnswerOfTheCompiler {
		h.Write([]byte(exeHash()))
	}
	if !PlantAnswerKeyNoFacts {
		var b []byte
		for _, f := range hyps {
			b = f.Key(b[:0])
			h.Write(b)
		}
	}
	dir, key := filepath.Join(cacheDir(), "answers-"+code[:min(16, len(code))]), hex.EncodeToString(h.Sum(nil))
	p := filepath.Join(dir, key[:2], key)
	if b, err := os.ReadFile(p); err == nil && len(b) == 1 {
		AnswerStats.Hits.Inc()
		now := time.Now()
		_ = os.Chtimes(dir, now, now) // the trim keeps what was read last
		return b[0] == '1'
	}
	from := time.Now()
	yes := ask()
	if time.Since(from) >= answerWorth {
		b := []byte("0")
		if yes {
			b[0] = '1'
		}
		writeEntry(p, b)
		AnswerStats.Stores.Inc()
	}
	return yes
}

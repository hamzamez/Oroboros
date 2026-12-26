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
// It is a memo and changes no verdict: the key holds the compiler, its faults and every bound of the search, and the facts as they stand, their order with them, since where a bound ends the search the order may
// decide it.

// answerWorth is how long a question must have taken for its answer to be stored: a read of the store is about a tenth of a millisecond.
var answerWorth = 20 * time.Millisecond

// AnswerStats counts the questions answered by the store, and those stored.
var AnswerStats struct{ Hits, Stores tally.N }

// PlantAnswerKeyNoFacts keys a question by how many facts it has (TestAnAnswerIsOfItsQuestion).
var PlantAnswerKeyNoFacts bool

// refuted says the facts have no model, by a search of few choices and then of what a counterexample breaks (lazy.go); last, that no other attempt follows.
func (x *prover) refuted(hyps []*presburger.Formula, last bool) bool {
	ask := func() bool {
		return x.ctx.Within(hyps, QuickChoices) == presburger.Unsat || x.ctx.Lazily(hyps, last) == presburger.Unsat
	}
	exe := exeHash()
	if NoCache || exe == "" || cacheDir() == "" {
		return ask()
	}
	h := sha256.New()
	fmt.Fprintf(h, "answer\x00%s\x00%s\x00%d %d %v %d %d %v %d\x00", exe, core.ActivePlants(), QuickChoices, presburger.LazyRounds, presburger.LazyTaken, presburger.RowBudget, presburger.MemoBound, last, len(hyps))
	if !PlantAnswerKeyNoFacts {
		var b []byte
		for _, f := range hyps {
			b = f.Key(b[:0])
			h.Write(b)
		}
	}
	p := cachePath(hex.EncodeToString(h.Sum(nil)))
	if b, err := os.ReadFile(p); err == nil && len(b) == 1 {
		AnswerStats.Hits.Inc()
		now := time.Now()
		_ = os.Chtimes(filepath.Join(cacheDir(), exeDir()), now, now)
		return b[0] == '1'
	}
	from := time.Now()
	yes := ask()
	if time.Since(from) >= answerWorth {
		b := []byte("0")
		if yes {
			b[0] = '1'
		}
		writeCached(filepath.Base(p), b)
		AnswerStats.Stores.Inc()
	}
	return yes
}

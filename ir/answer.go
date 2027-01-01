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

// lookWorth is how long a quick question must have gone before it looks for its answer, and quickWorth how long it must have taken for its answer to be stored. A million of them are asked in a run of 240 tests and nineteen in twenty end
// within a millisecond: a look at each would cost more than the asking (dearquestions-2026-12-28).
var lookWorth, quickWorth = 2 * time.Millisecond, 5 * time.Millisecond

// PlantAnswerOfAnyKind keys a question without the procedure it was asked of (TestAnAnswerIsOfItsProcedure).
var PlantAnswerOfAnyKind bool

// answerPath is where the answer of a question to a procedure is, a file of one byte.
func answerPath(kind string, hyps []*presburger.Formula, last bool) (dir, path string) {
	code := presburger.Code()
	if PlantAnswerOfAnyCode {
		code = "any"
	}
	if PlantAnswerOfAnyKind {
		kind = "answer"
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%s\x00%s\x00%d %d %v %d %d %d %v %d\x00", kind, code, core.ActivePlantsOf("presburger"), QuickChoices, presburger.LazyRounds, presburger.LazyTaken, presburger.LazyWork, presburger.RowBudget, presburger.MemoBound, last, len(hyps))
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
	key := hex.EncodeToString(h.Sum(nil))
	dir = filepath.Join(cacheDir(), "answers-"+code[:min(16, len(code))])
	return dir, filepath.Join(dir, key[:2], key)
}

// writeByte stores one byte at a path, where it goes and by no other file and no renaming: a file of one byte is read whole or as none (answered), so nobody reads a part of it. Written as the rest of the store is, and its folder asked for each
// time, a first compile spent a seventh of its time on it (onebyte-2027-01-01). Two that write it write the same.
func writeByte(path string, b byte) {
	if os.WriteFile(path, []byte{b}, 0o644) != nil && os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		_ = os.WriteFile(path, []byte{b}, 0o644)
	}
}

// answered is the byte stored at a path.
func answered(dir, path string) (byte, bool) {
	b, err := os.ReadFile(path)
	if err != nil || len(b) != 1 {
		return 0, false
	}
	AnswerStats.Hits.Inc()
	now := time.Now()
	_ = os.Chtimes(dir, now, now) // the trim keeps what was read last
	return b[0], true
}

// refuted says the facts have no model, by a search of few choices and then of what a counterexample breaks (lazy.go); last, that no other attempt follows.
func (x *prover) refuted(hyps []*presburger.Formula, last bool) bool {
	return x.stored("answer", hyps, last, func() bool {
		return x.ctx.Within(hyps, QuickChoices) == presburger.Unsat || x.ctx.Lazily(hyps, last) == presburger.Unsat
	})
}

// stored is the answer of a question that is long mostly, looked for before it is asked.
func (x *prover) stored(kind string, hyps []*presburger.Formula, last bool, ask func() bool) bool {
	if NoCache || x.unstored || cacheDir() == "" {
		return ask()
	}
	trimOne.Do(trimCache)
	dir, path := answerPath(kind, hyps, last)
	if b, ok := answered(dir, path); ok {
		return b == '1'
	}
	from := time.Now()
	yes := ask()
	if time.Since(from) >= answerWorth {
		b := []byte("0")
		if yes {
			b[0] = '1'
		}
		writeByte(path, b[0])
		AnswerStats.Stores.Inc()
	}
	return yes
}

// quickly is the quick procedure's answer, which looks for itself once the question has gone long, and is stored where it took long.
func (x *prover) quickly(hyps []*presburger.Formula) presburger.Result {
	if NoCache || x.unstored || cacheDir() == "" {
		return x.ctx.Quick(hyps)
	}
	var path string
	known := false
	from := time.Now()
	r := x.ctx.Remembering(hyps, lookWorth, func() (presburger.Result, bool) {
		trimOne.Do(trimCache)
		var dir string
		dir, path = answerPath("quick", hyps, false)
		b, ok := answered(dir, path)
		known = ok && b >= '0' && b <= '2'
		return presburger.Result(b - '0'), known
	})
	if path != "" && !known && time.Since(from) >= quickWorth {
		writeByte(path, '0'+byte(r))
		AnswerStats.Stores.Inc()
	}
	return r
}

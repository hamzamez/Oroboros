package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/tally"
)

// AN ANSWER TO A QUESTION IS OF A TEXT TOO (verdict.go). Whether an operation fits its word (fit.go) is asked of the prover as a claim is, and was the one thing asked of it that was forgotten: a program compiled again, its every claim taken as
// proven, asked its fits anew, 13 s of the 22 of `num/unitless` and a fifth of `text/expenses` (fitstore-2026-12-30). So the answers of a round are stored, each a yes or a no.
//
// A NO IS STORED, where a refusal of a claim is not: it refuses nothing and says no reason. The operation is left as its interval has it, and what is said of it is said of that.
//
// THE KEY is all the prover reads: the text with the questions in it, what the target says of each operation, how each question is asked, and, which a claim's proof finds of the text alone and a question is given, what the decision found: each
// value's fact, in the order the text names them, and each operation's mark.

// PlantFitsForgotten asks every question again, as before, and PlantFitsWithoutFacts leaves what the decision found out of the key (TestAnAnswerToAFitIsStored).
var PlantFitsForgotten, PlantFitsWithoutFacts bool

// QuestionsSought counts the questions whose proof was sought, for tests.
var QuestionsSought tally.N

// FitsRead counts the rounds of questions answered from the store.
var FitsRead tally.N

// fitsOpen is which of f's questions, each a statement of it, are not answered yes: proveWith's, or the store's.
func fitsOpen(tg *emit.Target, f *Func) map[*Claim]bool {
	var asked []*Claim
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed {
				asked = append(asked, s.Claim)
			}
		}
	})
	left := map[*Claim]bool{}
	key, keep := "", false
	if !PlantFitsForgotten {
		key, keep = fitsKey(tg, f)
	}
	if keep {
		if b, ok := readCached(key); ok && len(b) == len(asked) {
			for i, c := range asked {
				if b[i] != 'y' {
					left[c] = true
				}
			}
			FitsRead.Inc()
			return left
		}
	}
	back := runFirst(tg, f, left)
	QuestionsSought.Add(len(asked) - len(left))
	_, open := proveWith(tg, f, nil, true, nil)
	back()
	for _, s := range open {
		left[s.Claim] = true
	}
	if keep {
		b := make([]byte, len(asked))
		for i, c := range asked {
			if b[i] = 'y'; left[c] {
				b[i] = 'n'
			}
		}
		writeCached(key, b)
	}
	return left
}

// PlantQuestionUnrun asks the prover what a run says no to, as before (TestAQuestionIsRunFirst).
var PlantQuestionUnrun bool

// runFirst takes out of f the questions that a run of it says no to, which are put into left, until back is called.
//
// A QUESTION IS RUN BEFORE IT IS ASKED (runends-2027-01-01), as a claim is (runfalse.go) and a relation (relations.go). Most questions are answered no, and the prover says no when it has tried all it has: of the questions whether a number of a loop falls each
// time round, 28 of num/period's were answered no in 5.8 s and 7 yes in 0.06, in a first compile of 12. A run that goes round once has the values. It may only take a question away: what is left is proven as before.
func runFirst(tg *emit.Target, f *Func, left map[*Claim]bool) (back func()) {
	if PlantQuestionUnrun {
		return func() {}
	}
	no := counters(tg, f)
	stood := map[*Region][]Stmt{}
	f.Walk(func(r *Region) {
		if gone := func(s Stmt) bool { return s.Op == ORequire && no[s.Claim] }; slices.ContainsFunc(r.Stmts, gone) {
			stood[r] = r.Stmts
			r.Stmts = slices.DeleteFunc(slices.Clone(r.Stmts), gone)
		}
	})
	for c := range no {
		left[c] = true
	}
	return func() {
		for r, ss := range stood {
			r.Stmts = ss
		}
	}
}

// fitsKey is what the answers to f's questions are stored under, false where nothing is stored.
func fitsKey(tg *emit.Target, f *Func) (string, bool) {
	if ProveHook != nil || NoCache {
		return "", false
	}
	said := proofText(tg, f)
	b := []byte(said + "\nfits\n")
	of := func(vs ...V) {
		for _, v := range vs {
			x := f.facts[v]
			b = append(b, flags(x.hasLn, x.hasEl))
			b = putIV(putIV(putIV(b, x.v), x.ln), x.el)
			for _, c := range x.cols.list() {
				b = putIV(append(b, 1), c)
			}
			b = append(b, 0)
		}
	}
	if !PlantFitsWithoutFacts {
		of(f.Params...)
	}
	f.Walk(func(r *Region) {
		if PlantFitsWithoutFacts {
			return
		}
		of(r.Params...)
		for _, p := range r.Pis {
			of(p.V)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			b = append(b, flags(s.Lemma, s.Digit, s.Held, s.Realized, s.FromTerm, s.Halts), byte(s.Mode))
			if c := s.Claim; c != nil {
				b = append(b, flags(c.Assumed, c.Asked, c.Unsought, c.Theorem))
			}
			b = append(append(b, s.Type...), 0)
			of(s.Res...)
		}
	})
	return instanceCacheKey(tg, "fits", f.Name, string(b), said)
}

// flags is up to eight truth values in a byte.
func flags(bs ...bool) (x byte) {
	for i, b := range bs {
		if b {
			x |= 1 << i
		}
	}
	return x
}

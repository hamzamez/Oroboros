package ir

import (
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE FACTS OF A FUNCTION NOTHING HAS CHANGED ARE THE ONES IT HAD (lastfacts-2026-12-20).
//
// The interval analysis is a function A(T, f) of the target's declarations and of f's parameters, types and body. Each pass after the decision
// that reads facts asked A afresh, and over the corpus 48 s of 162 s of analysis were of a function no pass had changed since the one before: ι's
// realizations, the double word, the obligation at each call. So a function keeps its last analysis: the target's version, what it was then, and
// its facts; and one who asks for facts alone is given those where f is what it was.
//
// WHAT IT WAS IS COMPARED, NOT HASHED: a copy of the body is kept, and the two are walked field by field (sameBody), which answers no at the first
// difference. So a hit is the theorem A(T, f) = A(T, f), with no key to have left something out of. Four fields of a statement the analysis does
// not read, marks of the passes, are not compared, and provenance; the test counts the structs' fields, so one added later is read here or the test
// fails. A claim's formula is replaced and never written in, so the copy holds a claim of its own and the formula is asked to be the same one.
//
// ONLY THE COMPILER'S OWN PASSES ARE ANSWERED SO, from `legal` to the end of `represent` and while a library's instance is built (heads-2026-12-20): a planted fault is no part of what is compared, and a test that analyses a
// function, plants one and analyses it again asks twice.
//
// This is not the analysis memo removed on 2026-12-19, a table of many functions' answers under a hash, which was off for three weeks: one answer,
// on the function it is of, dead with it.

// analysed is a function's last analysis.
type analysed struct {
	tg      *emit.Target
	version int64
	repr    string
	params  []V
	types   []string
	body    *Region
	fs      []fact
}

// PlantLastFactsOfAnother gives a function's last facts whatever its body has become (TestLastFactsAreTheFacts).
var PlantLastFactsOfAnother bool

// lastFactsGiven, when a test sets it, is told of each answer given without an analysis.
var lastFactsGiven func(tg *emit.Target, f *Func, fs []fact)

// keepFacts makes fs f's last analysis. A target made by hand has no version, and nothing is kept of it.
func (f *Func) keepFacts(tg *emit.Target, fs []fact) {
	f.last = nil
	if tg.Version() == 0 || !f.remembers {
		return
	}
	of := f.Clone()
	of.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Claim != nil {
				c := *s.Claim
				s.Claim = &c
			}
		}
	})
	f.last = &analysed{tg: tg, version: tg.Version(), repr: tg.BigRepr, params: of.Params, types: of.Types, body: of.Body, fs: slices.Clone(fs)}
}

// lastFacts is f's facts where its last analysis was of it as it is.
func (f *Func) lastFacts(tg *emit.Target) ([]fact, bool) {
	l := f.last
	if l == nil || l.tg != tg || l.version != tg.Version() || l.repr != tg.BigRepr || len(l.fs) != f.NV() {
		return nil, false
	}
	if !PlantLastFactsOfAnother && (!slices.Equal(l.params, f.Params) || !slices.Equal(l.types, f.Types) || !sameBody(l.body, f.Body)) {
		return nil, false
	}
	fs := slices.Clone(l.fs) // a pass writes in what it is given
	if lastFactsGiven != nil {
		lastFactsGiven(tg, f, fs)
	}
	return fs, true
}

func sameBody(a, b *Region) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.T == b.T && a.Cond == b.Cond && slices.Equal(a.Params, b.Params) && slices.Equal(a.Args, b.Args) && slices.Equal(a.Pis, b.Pis) &&
		slices.EqualFunc(a.Stmts, b.Stmts, sameStmt) && sameBody(a.Then, b.Then) && sameBody(a.Else, b.Else)
}

// wraps is what the analysis reads of a mode: whether the operation's value is its residue, in a word or two. A decision writes `exact` on what it proved, and the next pass to ask a fact had every loop of the program solved again for it (ownkit-2026-12-23). PlantModeCompared.
func (m Mode) wraps() Mode {
	if m == MWrap || m == MWrapPair || PlantModeCompared {
		return m
	}
	return MNone
}

// PlantModeCompared takes a decision's modes for a change of the function (TestADecisionsModesAreNoChange).
var PlantModeCompared bool

func sameStmt(a, b Stmt) bool {
	return a.Op == b.Op && a.Mode.wraps() == b.Mode.wraps() && a.Name == b.Name && sameTerm(a.Lit, b.Lit) && a.Type == b.Type && a.Scoped == b.Scoped && a.Via == b.Via &&
		a.Realized == b.Realized && a.FromTerm == b.FromTerm && a.Lemma == b.Lemma && a.Digit == b.Digit && a.RawW == b.RawW &&
		sameClaim(a.Claim, b.Claim) && slices.Equal(a.Args, b.Args) && slices.Equal(a.Res, b.Res) && slices.Equal(a.Store, b.Store) &&
		slices.EqualFunc(a.Sub, b.Sub, sameBody)
}

// sameClaim is a claim that says the same: its words, which no fact reads, left out.
func sameClaim(a, b *Claim) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.P == b.P && a.Assumed == b.Assumed && a.Asked == b.Asked && a.Unsought == b.Unsought && a.Theorem == b.Theorem
}

// sameTerm is one literal: nothing writes a term, so one pointer is one term, and two are asked no further.
func sameTerm(a, b *core.Term) bool { return a == b }

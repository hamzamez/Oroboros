package ir

import "github.com/hamzamez/oroboros/emit"

// WHAT DOING SOMETHING DOES beside giving its results (ADR 0269, effects-research §2): a footprint, what of the memory and the world is read, written and made, and
// the ways it may not come back. Of two in sequence, of two arms, of a loop's rounds it is the union, so one pass over a region is it, and it is one meaning that every
// reader puts its own condition to. What a declaration does not say is the top. Eleven walks each had a rule, and a host given a function that never ends was called where
// one looked and dropped where another did.

// Ways are the ways of not coming back.
type Ways uint8

const (
	Abandons Ways = 1 << iota // the program is stopped: `abandon`, a trap under -checked
	Endless                   // a loop not proven to end
)

// Effect is one.
type Effect struct {
	Calls   string // the first host's call that is not pure: it reads and writes the world and what it is given, and may not come back
	Cells   bool   // a cell written, or lent to be
	Asks    bool   // a cell read
	Stores  bool   // a table or a map written, which the IR threads as a new version
	Makes   bool   // a table or a map made to be filled
	Partial bool   // a division, which has a value only where its obligation holds: done early it may stop the machine
	Loops   bool   // a loop, proven to end or not
	Claims  bool   // a claim owed
	Assumes bool   // a claim taken
	Out     Ways

	// Written is no effect: it is done by a statement of the host's, so a printer writes it at its place and never inside an expression. Declared pure and not read, it goes as any other.
	Written bool
}

// PlantStatementIsAnEffect takes a pure call written as a statement for one that does something (TestAPureStatementNotReadIsLeftOut).
var PlantStatementIsAnEffect bool

// Or is the union.
func (e Effect) Or(f Effect) Effect {
	if e.Calls == "" {
		e.Calls = f.Calls
	}
	e.Cells, e.Asks, e.Stores, e.Makes = e.Cells || f.Cells, e.Asks || f.Asks, e.Stores || f.Stores, e.Makes || f.Makes
	e.Loops, e.Claims, e.Assumes, e.Out = e.Loops || f.Loops, e.Claims || f.Claims, e.Assumes || f.Assumes, e.Out|f.Out
	e.Partial, e.Written = e.Partial || f.Partial, e.Written || f.Written
	return e
}

// Seen is whether anyone but the reader of its results can tell that it was done: it wrote the world or a cell, or did not come back. A table written is a new version of
// it, a result. What is not seen and not read may be left out (effects-research §3; with Endless, Benton, Kennedy, Beringer and Hofmann 2007 §8).
func (e Effect) Seen() bool { return e.Calls != "" || e.Cells || e.Out != 0 }

// Effects are those of a function's statements and regions, each found once.
type Effects struct {
	tg  *emit.Target
	fns map[V]*Region // the λs, whose effect is their call's
	of  map[*Region]Effect
}

// EffectsOf reads body, a function's or a part of one that holds the λs it gives to calls.
func EffectsOf(tg *emit.Target, body *Region) *Effects {
	x := &Effects{tg: tg, fns: map[V]*Region{}, of: map[*Region]Effect{}}
	(&Func{Body: body}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OFn && len(s.Res) > 0 && len(s.Sub) == 1 {
				x.fns[s.Res[0]] = s.Sub[0]
			}
		}
	})
	return x
}

// Region is the effect of running r.
func (x *Effects) Region(r *Region) Effect {
	if r == nil {
		return Effect{}
	}
	if e, ok := x.of[r]; ok {
		return e
	}
	var e Effect
	for i := range r.Stmts {
		e = e.Or(x.Stmt(&r.Stmts[i]))
	}
	if r.T == TBranch {
		e = e.Or(x.Region(r.Then)).Or(x.Region(r.Else))
	} // an end that is not reached does nothing: what stands before it did not come back
	x.of[r] = e
	return e
}

// Stmt is the effect of doing s. Making a λ has none, and THE CALL IT IS GIVEN TO HAS ITS BODY'S, the latent effect (Lucassen and Gifford 1988). PlantLatentEffectUnread.
func (x *Effects) Stmt(s *Stmt) Effect {
	var e Effect
	if s.Mode == MTrap {
		e.Out |= Abandons
	}
	switch s.Op {
	case OFn:
		if s.Type == ProofRegion && len(s.Sub) == 1 && !PlantProofPruned { // no call is given it: what it claims is owed where it stands
			e.Claims = x.Region(s.Sub[0]).Claims
		}
		return e
	case OCall:
		q, ok := x.tg.Prims.Get(s.Name)
		if !ok || !q.Pure || PlantStatementIsAnEffect && q.Kind == "stmt" {
			e.Calls, e.Out = s.Name, e.Out|Abandons|Endless
		}
		e.Written = ok && q.Kind == "stmt"
		for _, a := range s.Args {
			if b := x.fns[a]; b != nil && !PlantLatentEffectUnread {
				e = e.Or(x.Region(b))
			}
		}
	case OCellSet, OCellRef, OCellFresh:
		e.Cells = true
	case OCellGet:
		e.Asks = true
	case OSet, OInsert:
		e.Stores = true
	case ONew, ONewMap, OTabulate:
		e.Makes = true
	case ODiv, ORem, OMod:
		e.Partial = true
	case ORequire:
		e.Claims = true
	case OAssume:
		e.Assumes = true
	case OLoop:
		e.Loops = true
		if !s.Halts && !PlantEndlessUnread {
			e.Out |= Endless
		}
	}
	for _, sub := range s.Sub {
		e = e.Or(x.Region(sub))
	}
	return e
}

// PlantLatentEffectUnread takes a call given a λ for doing no more than the host does (TestALatentEffectKeepsTheCall, TestACallOfWhatNeverEndsStays).
// PlantEndlessUnread takes every loop to end (TestACallOfWhatNeverEndsStays).
var PlantLatentEffectUnread, PlantEndlessUnread bool

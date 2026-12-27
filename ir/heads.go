package ir

import (
	"slices"
	"strings"
	"sync/atomic"

	"github.com/hamzamez/oroboros/emit"
)

// A LOOP'S INVARIANT IS CARRIED FROM ONE DECISION TO THE NEXT, AND ASKED (heads-2026-12-20).
//
// A function is decided again after each pass that writes operations in it, and each decision searched every loop's invariant from nothing: rounds from the
// first values, widened, then narrowed, and an inner loop's again in each round of the outer's. But a representation changes no value (ADR 0210), so the
// integers a loop's variable takes are those it took. What was found of them is the first thing to ask.
//
// Let F be the loop's round, monotone on facts. x with init ⊑ x and F(x) ⊑ x is above the least fixed point (Tarski 1955), so it is an invariant, whoever
// thought of it. So a loop keeps its last one, and the next decision asks it in one round: where the round gives it back it is the answer, the body evaluated under it; where
// it does not, or the loop has a variable it says nothing of, the search is made as before. A round that gives back less says the loop gives less than it did: it would hold still, and stay too wide.
//
// UNDER -checked NOTHING IS CARRIED, the premise being false there: an operation that traps is in the word after, so what follows takes fewer values than before. And no round says so: of `b := b * b` whose product traps, 1..10^30
// gives 1..10^30 back, holding itself up, where the least is the word. A loop over digits was then refused its division (demand-2026-12-20). PlantHeadsUnderChecked. NOTHING IS BELIEVED: a pass that changed the program is answered as a
// new program is.
//
// Five things it is not asked of. A loop that begins from another first value than it did. A variable whose type changed, an integer become a numeral, whose fact was the integer's and is now of its digits. One with an
// open end, a number's, since ⊤ is a fixed point of every round and would stay where a search now finds an end. And another function's loop: each compile of a function has a
// tag, its copy's the same.
//
// THE DECISIONS BEFORE THE VERDICT ASK THEM TOO (decidedonce-2026-12-26). They were left out because the claims, there until they are proven, tell the analysis more; but what held under a claim now proven holds without it, and it is asked. A program
// of 300 lines was decided five times at the whole price before its representations were chosen, and a dozen times after at a twelfth of it. PlantVerdictsHeadsUnasked.

// loopHeads is a loop's invariant as the analysis before the trip bounds found it: each variable's type and fact.
type loopHeads struct {
	tag int64
	vs  []V
	ty  []string
	fs  []fact
	// init are the first values' facts then
	init []fact
}

var headTags atomic.Int64

// PlantHeadsForgotten finds each loop's invariant again in each decision, as before, and PlantHeadsBelieved takes the one carried with no round that asks it
// (TestACarriedInvariantIsAsked). PlantHeadsUnderChecked carries them where an operation may trap (TestAPowerPastTheWordIsHeldInZ).
var PlantHeadsForgotten, PlantHeadsBelieved, PlantHeadsUnderChecked bool

// PlantVerdictsHeadsUnasked searches each loop again in the decisions before the verdict, and PlantCopysHeadsUnread in the entry's first after its copy's, as before (TestAProgramsLoopsAreSearchedOnce).
var PlantVerdictsHeadsUnasked, PlantCopysHeadsUnread bool

// HeadsAsked, when a test sets it, is told whether each invariant carried held.
var HeadsAsked func(held bool)

// remember has f keep its last analysis (lastfacts.go) and its loops' invariants while it is compiled; `carries` has the second read, its verdict taken;
// forget ends both.
func (f *Func) remember() {
	f.remembers = true
	if f.tag == 0 { // but where it was given its copy's (HeadsOf)
		f.tag = headTags.Add(1)
	}
}

// HeadsOf gives f the invariants found of g, the copy of it whose marks carry their calls' arguments (CallFacts): one program, its loops' variables of one name in both, so what holds of a loop there holds here, and is asked here as any other carried.
// PlantCopysHeadsUnread.
func (f *Func) HeadsOf(g *Func) {
	if g.tag == 0 || PlantCopysHeadsUnread {
		return
	}
	of := map[V]*loopHeads{}
	each := func(f *Func, do func(*Stmt)) {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OLoop && len(s.Sub) > 0 && len(s.Sub[0].Params) > 0 {
					do(s)
				}
			}
		})
	}
	each(g, func(s *Stmt) { of[s.Sub[0].Params[0]] = s.heads })
	each(f, func(s *Stmt) { s.heads = of[s.Sub[0].Params[0]] })
	f.tag = g.tag
}
func (f *Func) forget() {
	f.remembers, f.carries, f.last, f.tag, f.bodies = false, false, nil, 0, nil
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			r.Stmts[i].heads = nil
		}
	})
}

// keepHeads notes cur as the loop's invariant.
func (a *intervals) keepHeads(s *Stmt, init, cur []fact) {
	if a.f.tag == 0 {
		return
	}
	h := &loopHeads{tag: a.f.tag, vs: slices.Clone(s.Sub[0].Params), fs: slices.Clone(cur), init: slices.Clone(init)}
	for _, p := range h.vs {
		h.ty = append(h.ty, a.f.Types[p])
	}
	s.heads = h
}

// heads is the invariant carried for the loop, nil where there is none to ask.
func (a *intervals) heads(s *Stmt, init []fact) []fact {
	h := s.heads
	if h == nil || !a.f.carries || h.tag != a.f.tag || PlantHeadsForgotten {
		return nil
	}
	out := make([]fact, len(init))
	for i, p := range s.Sub[0].Params {
		k := slices.Index(h.vs, p)
		if k < 0 || h.ty[k] != a.f.Types[p] || h.fs[k].open(a.tg, h.ty[k]) || h.init[k] != init[i] || joinF(h.fs[k], init[i]) != h.fs[k] {
			return nil
		}
		out[i] = h.fs[k]
	}
	return out
}

// PlantTextsEndOpen takes a text, a truth, an address, or a table of them for a number whose ends are not known, as before: a loop with one among its variables was asked nothing (TestATextHasNoEndToFind).
var PlantTextsEndOpen bool

// PlantHostValuesEndOpen takes a value of the host's own for such a number, as before: the loops over a file's text or a list of handles, and all inside them, were searched again in each decision (TestAHostsValueHasNoEndToFind).
var PlantHostValuesEndOpen bool

// open says a fact of a value of type ty leaves an end open, which another search might find. A number has ends; a text, a truth value, an address and a value of the host's own have none, nor has a table of them but its length.
func (x fact) open(tg *emit.Target, ty string) bool {
	base := ty
	for {
		in, ok := strings.CutPrefix(base, "array ")
		if !ok {
			in, ok = strings.CutPrefix(base, "buffer ")
		}
		if !ok {
			break
		}
		base = in
	}
	if (base == "string" || base == "bool" || base == "ptr") && !PlantTextsEndOpen || hostSet(tg, base) && !PlantHostValuesEndOpen {
		return x.hasLn && !x.ln.bot && !x.ln.finite()
	}
	end := func(i iv) bool { return !i.bot && !i.finite() }
	return !x.hasLn && !x.hasEl && end(x.v) || x.hasLn && end(x.ln) || x.hasEl && end(x.el)
}

// renamed is h with its variables renamed, those with no name now left out.
func (h *loopHeads) renamed(m func(V) (V, bool)) *loopHeads {
	if h == nil {
		return nil
	}
	out := &loopHeads{tag: h.tag}
	for i, v := range h.vs {
		if w, ok := m(v); ok {
			out.vs, out.ty, out.fs, out.init = append(out.vs, w), append(out.ty, h.ty[i]), append(out.fs, h.fs[i]), append(out.init, h.init[i])
		}
	}
	return out
}

package ir

import "github.com/hamzamez/oroboros/core"

// WHAT A VARIABLE IS EVER GIVEN BOUNDS IT (claimhull-2026-12-30).
//
// A loop's variable is given a value where the loop starts and one at each jump. Follow each back through what only hands a value on: a name for it, an arm of a choice, another variable of this loop or of one inside it. Where every road ends at a constant, at a value of outside or at
// one that is said to be in a set, `the S`, the variable is in the hull of those: H = init ⊔ S1 ⊔ … ⊔ Sn. It is an invariant by what a copy is, with no round asked, since a value handed on is the value: a variable handed to itself adds nothing.
//
// WHY IT IS NEEDED. A climb stops at the thresholds, one a round, and a program written into one loop has hundreds: a count of 0..600, raised by one and clamped, passed from constant to constant for thirty-five rounds and was then let go to ∞. No descent takes that back, for the arm that hands the count on
// unchanged gives ∞ again. So three counts of a game had no end, and with a call's answer among what they touch the program was made of numerals of any length.
//
// HOW IT IS USED. As one more place to stop, and for nothing else: what a widening makes of a variable is met with H where the round's own fact is inside H. The round that gives nothing new is asked as ever, so H is believed of nobody, and a fact is never wider for it. PlantHullUnread.
var PlantHullUnread bool

// hulls answers H for each variable of one loop, computed where it is asked for.
type hulls struct {
	a     *intervals
	s     *Stmt
	init  []fact
	is    []iv
	known []int8 // 0 not asked, 1 none, 2 is[i]
}

// loopParam is a variable of a loop, by its place.
type loopParam struct {
	s *Stmt
	i int
}

// loopPlaces is what the roads of a loop's variables pass through: the variables of it and of the loops inside it, and all that its body defines.
type loopPlaces struct {
	params map[V]loopParam
	own    map[V]bool
}

func (a *intervals) placesOf(s *Stmt) *loopPlaces {
	if p := a.places[s]; p != nil {
		return p
	}
	p := &loopPlaces{params: map[V]loopParam{}, own: map[V]bool{}}
	defs, _ := defsOf(s.Sub[0])
	for _, v := range defs {
		p.own[v] = true
	}
	add := func(s *Stmt) {
		for i, v := range s.Sub[0].Params {
			p.params[v], p.own[v] = loopParam{s, i}, true
		}
	}
	add(s)
	(&Func{Body: s.Sub[0]}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OLoop {
				add(&r.Stmts[i])
			}
		}
	})
	if a.places == nil {
		a.places = map[*Stmt]*loopPlaces{}
	}
	a.places[s] = p
	return p
}

// within is what a widening of variable i gives, met with H where the round's fact is inside it.
func (h *hulls) within(i int, round, wide fact) fact {
	if PlantHullUnread || wide.v == round.v || wide.v.bot {
		return wide
	}
	if h.known == nil {
		h.known, h.is = make([]int8, len(h.init)), make([]iv, len(h.init))
	}
	if h.known[i] == 0 {
		h.known[i] = 1
		if x, ok := h.of(i); ok {
			h.known[i], h.is[i] = 2, x
		}
	}
	if x := h.is[i]; h.known[i] == 2 && meetIV(round.v, x) == round.v {
		wide.v = meetIV(wide.v, x)
	}
	return wide
}

func (h *hulls) of(i int) (iv, bool) {
	a, p := h.a, h.a.placesOf(h.s)
	out, seen := ivBot, map[V]bool{}
	var from func(v V) bool
	param := func(l loopParam) bool {
		if l.s == h.s {
			out = joinIV(out, h.init[l.i].v)
		} else if !from(l.s.Args[l.i]) {
			return false
		}
		for _, args := range exitsOf(l.s.Sub[0], TContinue) {
			if !from(args[l.i]) {
				return false
			}
		}
		return true
	}
	from = func(v V) bool {
		v = a.pl(v)
		if seen[v] {
			return true
		}
		seen[v] = true
		if l, ok := p.params[v]; ok {
			return param(l)
		}
		if !p.own[v] { // of outside, whose fact stands while this loop climbs
			out = joinIV(out, a.fs[v].v)
			return true
		}
		d := a.def[v]
		if d == nil {
			return false
		}
		switch d.Op {
		case OConst:
			out = joinIV(out, a.fs[v].v)
			return true
		case OThe:
			if len(d.Args) != 1 || d.Name == AfterName || a.tg.Word.Exceeds(d.Type) || core.UnboundedRange(d.Type) {
				return from(d.Args[0])
			}
			x := a.declared(d.Type).v
			out = joinIV(out, x)
			return x.finite()
		case OCall:
			if lo, hi, ok := core.IntRangeBig(a.f.Types[v]); !ok || lo == nil || hi == nil || a.tg.Word.Exceeds(a.f.Types[v]) {
				return false
			}
			out = joinIV(out, a.declared(a.f.Types[v]).v)
			return true
		case OIf, OLoop:
			at, k := 0, TYield
			for d.Res[at] != v {
				at++
			}
			if d.Op == OLoop {
				k = TBreak
			}
			for _, r := range d.Sub {
				for _, args := range exitsOf(r, k) {
					if at >= len(args) || !from(args[at]) {
						return false
					}
				}
			}
			return true
		}
		return false
	}
	ok := param(loopParam{h.s, i})
	return out, ok && !out.bot
}

package ir

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE SET OF A CELL THAT A KEPT FUNCTION AND ITS PROGRAM SHARE IS THE LEAST ONE THAT HOLDS WHAT IS STORED IN IT (slotset-2026-12-24).
//
// Such a cell is a place of the program's, read by a call `~get` and written by `~set`, and nothing is known at a read but the place's own set: another call of the host's may have come between. Where the
// program says no set, by lending the cell to a definition that does, it was the whole word, so `left - 1` behind `left == 0` was refused, and `(n + 1) mod 1000` was computed in two words.
//
// The set is an invariant of the place: S with every stored value in S wherever every read is in S. The least interval that is one is the fixed point of S ↦ S ⊔ stores(f under S) from the value the
// place begins with, reached by ascending and widened to the numbers the function writes. All the stores must be here to be seen, so it is asked only where a kept function is part of its program's own body.

// PlantSlotOfItsFirstValue takes the first value's interval for the invariant (TestAKeptCellsSetIsItsStores).
var PlantSlotOfItsFirstValue bool

// PlantSlotOfTheWord leaves each the whole word, as before (TestAKeptCellsSetIsItsStores).
var PlantSlotOfTheWord bool

// PlantSlotSigned lets a cell be of the signed word alone, as first built (TestAKeptCellsSetIsItsStores).
var PlantSlotSigned bool

// PlantSlotClimbShort gives an ascent up where the function writes more numbers than it has rounds, as before (TestAKeptCellsSetIsItsStores).
var PlantSlotClimbShort bool

// SlotSetsFound says that target tg's kept cells are given their sets here, so a cell no one gave a set is claimed of the evaluator to be in one of the host's words, and which is chosen here.
func SlotSetsFound(tg *emit.Target) bool {
	b, _ := tg.ResolveBackend()
	return !PlantSlotOfTheWord && (b == "go" || b == "js")
}

// EitherWord is the set of what one of tg's two words holds, the signed or the unsigned: "" where it has one alone.
func EitherWord(tg *emit.Target) string {
	if !tg.Word.Unsigned || PlantSlotSigned || !SlotSetsFound(tg) {
		return ""
	}
	return fmt.Sprintf("int %d %d", tg.Word.Lo, uint64(1<<64-1))
}

// PlantCellRoundsWhole evaluates every loop again in each round, as before (TestTheCellsRoundsEvaluateWhatChanged).
var PlantCellRoundsWhole bool

// PlantCellReadOfOldSet leaves a cell's read the set it had, so a loop that reads it is known as the one of the round before (the same).
var PlantCellReadOfOldSet bool

func slotSets(tg *emit.Target, f *Func) {
	if !SlotSetsFound(tg) {
		return
	}
	type cell struct {
		gets, sets []V // what a read answers, and what a write is given
		in         iv
		// tried is how many of the host's words it has been tried at, where its stores' own ends found no set: the signed one, the unsigned, and the signed again, owed
		tried int
	}
	cells := map[slotLeaf]*cell{}
	var order []slotLeaf
	word := fmt.Sprintf("int %d %d", tg.Word.Lo, tg.Word.Hi)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			n, k, op, ok := slotLeafOf(s.Name)
			if !ok || core.IsHostSlot(s.Name) || op != "get" && op != "set" {
				continue
			}
			if p, ok := tg.Prims.Get(s.Name); !ok || p.Result != word {
				continue
			}
			at := slotLeaf{n, k}
			c := cells[at]
			if c == nil {
				c = &cell{in: iv{bot: true}}
				cells[at], order = c, append(order, at)
			}
			if op == "get" {
				c.gets = append(c.gets, s.Res...)
			} else {
				c.sets = append(c.sets, s.Args...)
			}
		}
	})
	if len(order) == 0 {
		return
	}
	// what an end is widened to: the numbers written in the function, and their neighbours; and where those are too many to climb, those a value is compared with, which
	// alone stop it: a page's `if t < 2^50 { t + 1 }` was given up on for the digits its other functions write (claimends-2026-12-25). PlantSlotClimbShort.
	var ends, guards []ep
	compared, written := map[V]bool{}, map[V]int64{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			t := &r.Stmts[i]
			if t.Op == OConst && t.Lit != nil && t.Lit.Kind == core.KInt && len(t.Res) == 1 {
				written[t.Res[0]] = t.Lit.Int
			}
			if t.Op == OLt || t.Op == OLe || t.Op == OGt || t.Op == OGe || t.Op == OEq || t.Op == ONe {
				for _, a := range t.Args {
					compared[a] = true
				}
			}
		}
	})
	for v, n := range written {
		for d := int64(-1); d <= 1; d++ {
			if e, ok := ei(n).add(ei(d)); ok {
				ends = append(ends, e)
				if compared[v] {
					guards = append(guards, e)
				}
			}
		}
	}
	for _, es := range [][]ep{ends, guards} {
		slices.SortFunc(es, func(x, y ep) int {
			switch {
			case x.lt(y):
				return -1
			case y.lt(x):
				return 1
			}
			return 0
		})
	}
	// a slot is of the set its two calls are declared at, which the analysis reads
	say := func(at slotLeaf, set string) {
		_ = tg.RegisterSlotLeaf(at.n, at.k, set)
		for _, v := range cells[at].gets {
			if !PlantCellReadOfOldSet {
				f.Types[v] = set
			}
		}
	}
	text := func(x iv) string { return fmt.Sprintf("int %d %d", x.lo.big(), x.hi.big()) }
	whole := func(x iv) bool {
		if x.bot || x.nlo || x.phi {
			return true
		}
		lo, hi := x.lo.big(), x.hi.big()
		unsigned := tg.Word.Unsigned && lo.Sign() >= 0 && hi.BitLen() <= 64 && !PlantSlotSigned // a generator's state, a hash: the word read unsigned holds it
		return !unsigned && !tg.Word.Contains(lo, hi)
	}
	// WHAT READS NO CELL THAT CHANGED IS NOT EVALUATED AGAIN: a loop's body is known by its text (carried.go), which says each value's set, a cell's read with them (`say`). So one table serves every round,
	// though each declares a cell again.
	carry := &carriedBodies{tg: tg, repr: tg.BigRepr}
	run := func() []fact {
		a := newIntervals(tg, f)
		if !PlantCellRoundsWhole {
			a.carried, a.numbered = carry, &carry.facts
			carry.was, carry.is = carry.is, map[bodyKey]*carriedBody{}
		}
		a.region(f.Body)
		carry.was = nil
		return a.fs
	}
	either, u64 := EitherWord(tg), fmt.Sprintf("int 0 %d", uint64(1<<64-1))
	claimed := map[V]*Stmt{} // a store's value, where it is claimed to be in either word
	if either != "" {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OThe && s.Type == either && len(s.Res) == 1 {
					claimed[s.Res[0]] = s
				}
			}
		})
	}
	given := func(v V) V { // what is stored, before it is claimed of a word
		if s := claimed[v]; s != nil {
			return s.Args[0]
		}
		return v
	}
	words := []iv{{lo: ei(tg.Word.Lo), hi: ei(tg.Word.Hi)}, {lo: ei(0), hi: u64Max}}
	// next tries c at the next of the host's words: the signed; the unsigned, where its values may be past the signed and are never below 0; and else the signed, each store owing it
	next := func(at slotLeaf, c *cell) {
		c.tried++
		if c.tried == 2 && either != "" {
			c.in = words[1]
			say(at, u64)
			return
		}
		c.in = words[0]
		say(at, word)
	}
	fs := run()
	for _, at := range order {
		c := cells[at]
		if len(c.sets) == 0 { // written before anything else can be: the value it begins with
			delete(cells, at)
			continue
		}
		if x := fs[given(c.sets[0])].v; !whole(x) {
			c.in = x
			say(at, text(c.in))
		} else {
			next(at, c)
		}
	}
	owed := map[*cell]bool{}
	last := 32
	if PlantSlotClimbShort {
		last = 16
	}
	for round := 0; ; round++ {
		if round > 16 {
			ends = guards
		}
		fs, same := run(), true
		for _, at := range order {
			c := cells[at]
			if c == nil || owed[c] {
				continue
			}
			x := c.in
			for _, v := range c.sets {
				if !PlantSlotOfItsFirstValue {
					x = joinIV(x, fs[given(v)].v)
				}
			}
			if x == c.in {
				continue
			}
			same = false
			if c.tried > 0 {
				next(at, c)
				owed[c] = c.tried > 2 || either == ""
				continue
			}
			if round >= 2 && !whole(x) {
				if x.lo != c.in.lo {
					if k := endBelow(ends, x.lo); k >= 0 {
						x.lo = ends[k]
					} else {
						x.nlo = true
					}
				}
				if x.hi != c.in.hi {
					if k := endAbove(ends, x.hi); k < len(ends) {
						x.hi = ends[k]
					} else {
						x.phi = true
					}
				}
			}
			if whole(x) || round > last {
				next(at, c)
				continue
			}
			c.in = x
			say(at, text(x))
		}
		if same {
			break
		}
	}
	if len(claimed) == 0 {
		return
	}
	// each store is claimed of the set found: of the signed word where nothing less was, and owes it there if it may be past it
	of, due := map[*Stmt]string{}, map[*Stmt]bool{}
	for _, at := range order {
		if c := cells[at]; c != nil {
			for _, v := range c.sets {
				if s := claimed[v]; s != nil {
					of[s], due[s] = word, owed[c]
					if !tg.Word.Contains(c.in.lo.big(), c.in.hi.big()) {
						of[s] = text(c.in)
					}
				}
			}
		}
	}
	f.Walk(func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if ty := of[s]; ty != "" {
				if due[s] {
					c := Claim{Of: core.ClaimDef}
					if n := len(out); n > 0 && out[n-1].Op == ORequire && out[n-1].Claim != nil && len(out[n-1].Args) == 1 && out[n-1].Args[0] == s.Args[0] {
						c = *out[n-1].Claim // the claim of either word, which is made this one's
						out = out[:n-1]
					}
					arg := &Expr{K: EArg}
					c.P = All(Cmp("ge", arg, Const(tg.Word.Lo)), Cmp("le", arg, Const(tg.Word.Hi)))
					out = append(out, Stmt{Op: ORequire, Args: []V{s.Args[0]}, Line: s.Line, Src: s.Src, Claim: &c})
				}
				s.Type = ty
				f.Types[s.Res[0]] = ty
			}
			out = append(out, *s)
		}
		r.Stmts = out
	})
}

func endBelow(es []ep, x ep) int {
	k := -1
	for i, e := range es {
		if !x.lt(e) {
			k = i
		}
	}
	return k
}

func endAbove(es []ep, x ep) int {
	for i, e := range es {
		if !e.lt(x) {
			return i
		}
	}
	return len(es)
}

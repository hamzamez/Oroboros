package eval

import (
	"os"
	"slices"
	"strconv"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// tail evaluates a loop's body: each path ends in an exit of *xs or a back edge of *cs (abstract.md §2.5).
func (e *ev) tail(t Exp, en *env, xs, cs *[]exit) {
	if !t.jumps() {
		v := e.eval(t, en)
		e.cur.T = ir.TBreak
		if e.cur.closed {
			e.cur.T = ir.TUnreachable
		}
		*xs = append(*xs, exit{e.cur, v, e.store, e.ren})
		return
	}
	switch t := t.(type) {
	case Again:
		vs := e.evals(t.Args, en)
		e.carried(vs)
		if e.again != nil {
			e.again(vs)
		}
		e.cur.T = ir.TContinue
		if e.cur.closed {
			e.cur.T = ir.TUnreachable
		}
		*cs = append(*cs, exit{e.cur, tup{vs: vs}, e.store, e.ren})
	case If:
		c := e.eval(t.C, en)
		if b, ok := truth(c); ok {
			if b {
				e.notTaken(t.inB)
			} else {
				e.notTaken(t.inA)
			}
			if b {
				e.tail(t.A, en, xs, cs)
			} else {
				e.tail(t.B, en, xs, cs)
			}
			return
		}
		// A LOOP'S GUARD IS A CONDITION as an `if`'s is: unchecked, an integer guard was the IR verifier's to refuse, "a branch on
		// %4, which is big" (specj-2026-12-12). PlantGuardUnchecked leaves it so.
		if !PlantGuardUnchecked {
			e.condition(c)
		}
		cv := e.atom(c)
		if e.cur.closed {
			e.cur.T = ir.TUnreachable
			return
		}
		r := e.cur
		th, el := &region{Region: &ir.Region{}}, &region{Region: &ir.Region{}}
		r.T, r.Cond, r.Then, r.Else = ir.TBranch, cv, th.Region, el.Region
		a, b, both := e.arms(func() Val { e.tail(t.A, en, xs, cs); return nil }, func() Val { e.tail(t.B, en, xs, cs); return nil })
		e.within(th, func() { e.assume(cv, true); a() })
		e.within(el, func() { e.assume(cv, false); b() })
		both(nil)
	case Where:
		e.where(t, en)
		e.tail(t.Body, en, xs, cs)
	case Cell:
		in := e.begun(t.Init, en, func() *env { return e.cell(t, en) })
		e.tail(t.Body, in, xs, cs)
	case Build:
		if PlantArmsBufferIsBare {
			e.tail(t.Body, &env{[]Val{e.newBuffer(t, en)}, en}, xs, cs)
			return
		}
		// its first store says of what its elements are, here as elsewhere, and the arm is read again (building)
		nx, nc := len(*xs), len(*cs)
		e.building(t, func() Val {
			*xs, *cs = (*xs)[:nx], (*cs)[:nc]
			e.tail(t.Body, e.begun(t.N, en, func() *env { return &env{[]Val{e.newBuffer(t, en)}, en} }), xs, cs)
			return nil
		})
	case Adopt:
		e.tail(t.Body, &env{[]Val{e.adopt(e.apartFrom(e.eval(t.X, en), t.X, en, t.Body))}, en}, xs, cs)
	case The:
		e.tail(t.X, en, xs, cs)
	case App:
		f, as := e.called(t, en)
		if !PlantTailBindsUnread {
			e.functionStatement(t, as)
		}
		for {
			switch g := f.(type) {
			case clo:
				e.underClause(g)
				as = heldBy(g.lam, e.header(g, as))
				if len(g.lam.Params) != len(as) {
					e.refuse("a function of %d argument(s) is given %d", len(g.lam.Params), len(as))
				}
				if !PlantTailBindsUnread {
					e.binds(g, as)
				}
				path := e.path
				e.path = along(path, t.node)
				e.tail(g.lam.Body, &env{as, g.env}, xs, cs)
				e.path = path
				return
			case tup:
				if len(as) == 1 {
					f, as = as[0], g.vs
					continue
				}
			case absent: // after a crash
				e.cur.T = ir.TUnreachable
				*xs = append(*xs, exit{e.cur, absent{}, e.store, e.ren})
				return
			case rule, graph, tab, mapv, dyn, mapLit:
				// a read eliminated: its value's components are what the arm is given
				if len(as) == 1 {
					if l, ok := as[0].(clo); ok {
						_ = l
						e.refuse("%s is taken apart as a product", e.kindSaid(f))
					}
				}
			}
			break
		}
		e.refuse("a loop's arm goes round through %s", e.kindSaid(f))
	default:
		e.refuse("a loop's arm goes round where no tail is")
	}
}

// logicLoop is a loop's value in a claim, from a state. WHERE EACH ROUND'S STATE IS KNOWN, whatever its guards are, the loop is what its rounds are, each inside the one before, `if t[0] != 0 { t[0] } else if t[1] != 0 { t[1] } else { 0 }`: its equation
// μF = F(μF) opened as many times as the run has rounds, and the run is the proof that they are so many (ADR 0217 item 2). The code keeps its loop, for a claim is never printed. So an order by the fields of a record, one after the other, is an order,
// and not a function with a loop in it, of which nothing is known. Any other state is a loop's. PlantLoopNotOpened; PlantOpenedRoundLost.
//
// OF THE PROGRAM'S OWN VALUES A LOOP STAYS THE LOOP IT IS, for a guard has asked it as code: `if fits(t) { join(t) }`, join's `where` fits(t), of a t of two entries, was opened in the claim and not in the guard, and the one no longer followed from the
// other. So where the claim can be proven at its elements it is (byPromise), its loop run there and known equal to what it opens to (openedLoop); one that speaks of a quantified variable, which no guard has asked, is opened. PlantLoopOfTheProgramsOpened.
//
// AND A LOOP WITH AN EFFECT IS NOT OPENED: a claim has none (ADR 0049), and `say(2) == 2` of a say that prints was accepted, its prints run for nobody. PlantEffectOpened.
func (e *ev) logicLoop(t Loop, en *env, state []Val, rounds *int) Val {
	if *rounds == 0 && e.logic != nil && e.byPromise && e.logic.n == 0 && !PlantLoopOfTheProgramsOpened {
		panic(undecided{loopInFormula})
	}
	if *rounds == 0 && !PlantEffectOpened && e.impurity(clo{lam: Lam{Params: t.Params, Body: t.Body}, env: en}) != "" {
		panic(undecided{loopInFormula})
	}
	if *rounds++; *rounds > openedRounds || PlantLoopNotOpened || t.Body.jumps() && !static(tup{vs: state}) {
		panic(undecided{loopInFormula})
	}
	RoundsOpened.Inc()
	e.named(state)
	return e.logicTail(t, en, t.Body, &env{state, en}, rounds)
}

// openedLoop is the same in the code a claim is proven on (element.go), where what is called has a promise and no formula, as an order of texts has. That code is the proof's and is not printed.
//
// A LOOP THAT DID NOT END IS NOT OPENED AGAIN IN THE OPENING IT STANDS IN: one over a table whose length is not known has a known state in every round and goes on past any number of them, which openedRounds rounds find out, and a loop around it, as
// endless, found it out anew in each of its own: 64 to the power of how deep they are, 4 GB and no end for three of the library's `format.columns` (the merge check of 2026-12-30). PlantEndlessLoopOpenedAgain.
func (e *ev) openedLoop(t Loop, en *env, inits []Val) (v Val, ok bool) {
	if e.byCode == nil || e.logic != nil || PlantLoopNotOpened || !static(tup{vs: inits}) || len(t.Params) > 0 && e.endless[&t.Params[0]] {
		return nil, false
	}
	rounds := 0
	e.openings++
	defer func() {
		if e.openings--; e.openings == 0 {
			e.endless = nil
		} else if rounds > openedRounds && len(t.Params) > 0 && !PlantEndlessLoopOpenedAgain {
			if e.endless == nil {
				e.endless = map[*string]bool{}
			}
			e.endless[&t.Params[0]] = true
		}
	}()
	start, held, store := e.snap(), e.during, copyStore(e.store)
	defer func() {
		if x := recover(); x != nil {
			if _, is := x.(undecided); !is {
				panic(x)
			}
			e.back(held)
			e.undo(start)
			e.store = store
			v, ok = nil, false
		}
	}()
	return e.logicLoop(t, en, inits, &rounds), true
}

// alsoOpened says of a loop's value in a proof's code that it is what the loop opens to, number for number and truth for truth: μF = F(μF), so it is true.
func (e *ev) alsoOpened(v, opened Val) {
	as, bs := atoms(v), atoms(opened)
	if len(as) != len(bs) || e.cur.closed {
		return
	}
	for i, a := range as {
		d, ok := a.(dyn)
		if !ok || d.v < 0 {
			continue
		}
		if s := e.sortOf(a); s != "bool" && s != "int" {
			continue
		}
		if p, args, _ := e.formula(func() Val { return e.prim("=", []Val{a, bs[i]}) }); p != nil {
			e.assumeThat(p, args, "#opened")
		}
	}
}

// PlantLoopOfTheProgramsOpened opens any loop of known rounds in a claim (TestAGuardsLoopIsTheClaims).
var PlantLoopOfTheProgramsOpened bool

// PlantEffectOpened opens a loop whatever it does (TestAGuardsLoopIsTheClaims).
var PlantEffectOpened bool

// RoundsOpened counts the rounds written out for claims, for the tests.
var RoundsOpened tally.N

// PlantEndlessLoopOpenedAgain opens a loop that did not end once more in each round of the loop around it (TestALoopThatDoesNotEndIsOpenedOnce).
var PlantEndlessLoopOpenedAgain bool

// openedRounds is how many rounds of a loop a claim may be written out by.
const openedRounds = 64

// PlantLoopNotOpened leaves a claim over any loop undecided, as before (TestAClaimReadsALoopOfKnownRounds).
var PlantLoopNotOpened bool

// PlantOpenedRoundLost has a round that goes on answer what the first state's does, one round too few (TestAClaimReadsALoopOfKnownRounds).
var PlantOpenedRoundLost bool

func (e *ev) logicTail(l Loop, out *env, t Exp, en *env, rounds *int) Val {
	if !t.jumps() {
		return e.eval(t, en)
	}
	switch t := t.(type) {
	case Again:
		vs := e.evals(t.Args, en)
		if PlantOpenedRoundLost && *rounds > 1 {
			return vs[0]
		}
		return e.logicLoop(l, out, vs, rounds)
	case If:
		return e.chosen(t, e.eval(t.C, en), func() Val { return e.logicTail(l, out, t.A, en, rounds) }, func() Val { return e.logicTail(l, out, t.B, en, rounds) })
	case The:
		return e.logicTail(l, out, t.X, en, rounds)
	case App:
		if f, as := e.called(t, en); f != nil {
			if g, ok := f.(clo); ok {
				if as = heldBy(g.lam, as); len(g.lam.Params) == len(as) {
					e.named(as)
					return e.logicTail(l, out, g.lam.Body, &env{as, g.env}, rounds)
				}
			}
		}
	}
	panic(undecided{loopInFormula})
}

// PlantArmsBufferIsBare has a buffer made in a loop's arm be of bare values, whatever is stored in it (TestABufferOfALoopsArmLearnsItsShape).
var PlantArmsBufferIsBare bool

// PlantGuardUnchecked leaves a loop's guard of any kind to the IR's verifier (TestARefusalIsInTheProgramsWords).
var PlantGuardUnchecked bool

// loop is an iteration (spec/eval.md §4): its state the variables and what the places hold, each leaf of it a back edge changes a
// variable of the IR's loop, the least such set, found from below.
func (e *ev) loop(t Loop, en *env) (res Val) {
	inv := e.inv
	e.inv = nil
	if e.logic != nil {
		rounds := 0
		return e.logicLoop(t, en, e.evals(t.Inits, en), &rounds)
	}
	inits := e.evals(t.Inits, en)
	if e.cur.closed {
		return absent{}
	}
	if !t.Body.jumps() {
		return e.eval(t.Body, &env{inits, en})
	}
	wasTurn := e.turn
	e.turn = &t
	defer func() { e.turn = wasTurn }()
	e.carried(inits)
	if v, ok := e.staticLoop(t, en, inits, inv); ok {
		return v
	}
	if e.byCode != nil && (e.byCode.under || PlantLoopOfTheProgramsOpened) {
		if v, ok := e.openedLoop(t, en, inits); ok {
			return v
		}
	} else if e.byCode != nil && !e.byCode.inLoop && e.byCode.home != nil && e.cur != e.byCode.home && !PlantOpenedInAnArm {
		e.byCode.inArm = e.byCode.inArm || !PlantLoopNotOpened && static(tup{vs: inits})
	} else if e.byCode != nil && !e.byCode.inLoop {
		by := e.byCode
		by.inLoop = true // what is said of a loop within it would be in its text, which is then not the guard's
		defer func() {   // after it, for the tables an opened round makes would be the loop's, as little; res is nil where it was refused, which passes through
			if by.inLoop = false; res != nil {
				if v, ok := e.openedLoop(t, en, inits); ok {
					e.alsoOpened(res, v)
				}
			}
		}()
	}
	if v, ok := e.textLoop(t, en, inits, inv); ok {
		return v
	}
	e.invariant(inv, inits, true, true)
	was := e.again
	defer func() { e.again = was }()
	// what it settled on a round of the loop around it before (warm.go)
	key, before := e.remembered(t.node)
	memory := e.settles
	defer func() { e.settles = memory }()
	var inner map[uint64]*settled
	if before != nil {
		inner = before.in
	}
	begin := func() (Val, map[int]Val) {
		state, store := opened(tup{vs: inits}), copyStore(e.store)
		if before == nil {
			return state, store
		}
		state = begunAs(state, before.vars)
		for id, vars := range before.places {
			if v, ok := store[id]; ok && id <= e.nloc {
				store[id] = begunAs(v, vars)
			}
		}
		return state, store
	}
	state, store := begin()
	mark := e.b.Next()
	for round := 0; ; round++ {
		LoopRounds.Inc()
		e.settles = &settling{was: inner, now: map[uint64]*settled{}, nth: map[uint64]int{}}
		if round > 200 {
			e.refuse("a loop's state does not settle")
		}
		body := &region{Region: &ir.Region{}, many: true}
		var xs, cs []exit
		gen := func(v, first Val) Val {
			as := atoms(v)
			enter := atoms(first)
			out := make([]Val, len(as))
			for i, a := range as {
				out[i] = a
				if _, ok := a.(changes); ok {
					p := e.b.Fresh()
					body.Params = append(body.Params, p)
					out[i] = dyn{p}
					if len(enter) == len(as) {
						e.sortIs(p, e.leafSort(enter[i]))
						if t := e.tagOf(enter[i]); t != "" && !PlantLoopTagOfNoSet {
							e.tagsOf[p] = t // a tag's variable is of the set it enters with, which every back edge is asked for (loopSort)
						}
					}
					if d, ok := enter0(enter, i, len(as)); ok { // an address is of the set of the one it enters with, which every back edge is asked for (loopSort)
						if _, is := core.AddressOf(e.hostTy[d.v]); is && !PlantAddressSetForgotten {
							e.hostTy[p], e.sorts[p] = e.hostTy[d.v], e.sorts[d.v]
						}
					}
				}
			}
			return with(v, out)
		}
		leaves := gen(state, opened(tup{vs: inits}))
		now := closed(leaves)
		// a loop variable is shown by its binder's name in a message (`p * p`, not `… * …`)
		if vs, ok := now.(tup); ok && len(vs.vs) == len(t.Params) {
			for i, x := range vs.vs {
				if d, ok := x.(dyn); ok && d.v >= 0 && t.Params[i] != "" {
					if e.binder == nil {
						e.binder = map[ir.V]string{}
					}
					e.binder[d.v] = t.Params[i] // its source name, for reading the residual back (ADR 0212)
					if e.names == nil {
						e.names = map[ir.V]*core.Term{}
					}
					if _, named := e.names[d.v]; !named {
						e.names[d.v] = core.Name(t.Params[i])
					}
				}
			}
		}
		held := make(map[int]Val, len(store))
		outer := e.nloc
		for id := 1; id <= outer; id++ {
			if v, ok := store[id]; ok {
				held[id] = gen(v, e.store[id])
			}
		}
		snap := e.snap()
		gone := len(e.log)
		e.within(body, func() {
			e.store = copyStore(held)
			e.invariant(inv, now.(tup).vs, false, false)
			e.again = func(vs []Val) { e.invariant(inv, vs, true, false) }
			e.tail(t.Body, &env{now.(tup).vs, en}, &xs, &cs)
		})
		inner = e.settles.now
		e.settles = memory
		// A PLACE THE BODY MAKES ITS OWN IS ITS OWN AT THE ENTRY: where a place enters holding a value and a back edge brings a
		// buffer's version of it (a host it was lent to wrote its copy, own), every round after the first would copy it again;
		// the copy is the entry's, once, and the loop carries the place's storage (lp: ConstantTimeCopy in a loop copied six
		// bytes a round). PlantOwnEachRound leaves the copy in the body.
		if own := e.ownAtEntry(store, outer, cs); len(own) > 0 {
			e.undo(snap)
			e.forget(gone)
			for _, p := range own {
				e.store[p.l] = e.ownedAt(e.store[p.l], p.path)
			}
			state, store = begin()
			mark = e.b.Next()
			continue
		}
		// A LOOP THAT ENTERS WITH A TABLE AND GOES ROUND WITH A PART OF ONE carries a part throughout, the whole its first: `loop s = t { …; again(s[1:len(s)]) }`
		if is := partsLater(inits, cs); len(is) > 0 {
			e.undo(snap)
			e.forget(gone)
			for _, i := range is {
				inits[i] = seg{b: inits[i], lo: integer(0), hi: e.length(inits[i])}
			}
			state, store = begin()
			mark = e.b.Next()
			continue
		}
		for k := range cs {
			cs[k].val = openedAs(state, cs[k].val)
		}
		changed := false
		state2, store2 := state, copyStore(store)
		for _, c := range cs {
			if c.r.closed {
				continue
			}
			state2 = e.widen(state2, leaves, c.val, &changed)
			for id := 1; id <= outer; id++ {
				if v, ok := store2[id]; ok {
					store2[id] = e.widen(v, held[id], c.store[id], &changed)
				}
			}
		}
		if changed {
			state, store = state2, store2
			e.undo(snap)
			e.forget(gone)
			continue
		}
		if before != nil && !PlantWarmBelieved && !e.leastState(before, state, leaves, store, held, cs) { // not the loop it was taken for: from nothing
			before, inner = nil, nil
			e.undo(snap)
			e.forget(gone)
			state, store = begin()
			continue
		}
		if len(cs) == 0 {
			// it never goes round: its body, evaluated where it is
			e.undo(snap)
			e.forget(gone)
			return e.eval(t.Body, &env{inits, en})
		}
		if memory != nil {
			s := &settled{vars: variablesOf(state, opened(tup{vs: inits})), places: map[int][]bool{}, in: inner}
			for id := 1; id <= outer; id++ {
				if v, ok := store[id]; ok {
					if vars := variablesOf(v, e.store[id]); vars != nil {
						s.places[id] = vars
					}
				}
			}
			memory.now[key] = s
		}
		pick := func(assumed, actual Val, put func(Val)) {
			as, bs := atoms(assumed), like(assumed, actual)
			if len(as) != len(bs) {
				e.refuse("a loop's state is %s and then %s", e.kindSaid(assumed), e.kindSaid(actual))
			}
			for i := range as {
				if _, ok := as[i].(changes); ok {
					put(bs[i])
				}
			}
		}
		each := func(val Val, s map[int]Val, put func(Val)) {
			pick(state, val, put)
			for id := 1; id <= outer; id++ {
				if v, ok := store[id]; ok {
					pick(v, s[id], put)
				}
			}
		}
		var args []ir.V
		each(opened(tup{vs: inits}), e.store, func(v Val) { args = append(args, e.atom(v)) })
		for _, c := range cs {
			if c.r.closed {
				continue
			}
			c.r.Args = nil
			each(c.val, c.store, func(w Val) { c.r.Args = append(c.r.Args, e.lift(w, c.r)) })
		}
		// P3 is of places: what a loop's back edge carries is written over only where it is a buffer's version (a live table or
		// map, or a dead scope's table, which may be reused in place); a value entering a loop variable is rebound, not written
		// (render1's q = a, its numeral read again after the loop)
		live := map[ir.V]bool{}
		liveAtoms(tup{vs: inits}, live)
		for id := 1; id <= outer; id++ {
			if v, ok := e.store[id]; ok {
				liveAtoms(v, live)
			}
		}
		for _, a := range args {
			if live[a] || PlantLoopWritesValues {
				e.writes(dyn{a}, "the loop")
			}
		}
		v, st, res := e.merge(xs, mark, e.store)
		e.store = st
		e.pendingFor(body)
		e.emit(ir.Stmt{Op: ir.OLoop, Args: args, Res: res, Sub: []*ir.Region{body.Region}, Node: t.node})
		open := false
		for _, x := range xs {
			open = open || !x.r.closed
		}
		if !open {
			// every path goes round or crashes: nothing follows it
			e.cur.closed = true
		}
		return v
	}
}

// enter0 is the i-th of the values a loop enters with, where they are as many as its variables.
func enter0(enter []Val, i, n int) (dyn, bool) {
	if len(enter) != n {
		return dyn{}, false
	}
	d, ok := enter[i].(dyn)
	return d, ok
}

// ownAtEntry are the parts of places that enter the loop holding a value and that a back edge brings back as a buffer's version: each is
// given its own copy in front of the loop. A record's part is one as a whole place is: `l.t` was copied again by every round that wrote it, n² for n stores. PlantPartOwnEachRound.
func (e *ev) ownAtEntry(store map[int]Val, outer int, cs []exit) (own []place) {
	if PlantOwnEachRound {
		return nil
	}
	for id := 1; id <= outer; id++ {
		if _, ok := store[id]; !ok {
			continue
		}
		var back []Val
		for _, c := range cs {
			if !c.r.closed {
				back = append(back, c.store[id])
			}
		}
		ownParts(e.store[id], back, nil, func(path []string) { own = append(own, place{l: id, path: path}) })
	}
	return own
}

// ownParts says each part of v, a value, that one of back has a buffer's version of.
func ownParts(v Val, back []Val, path []string, say func([]string)) {
	switch v := v.(type) {
	case tab:
		if v.live {
			return
		}
	case graph, rule:
	case rec:
		for i, l := range v.labels {
			var parts []Val
			for _, b := range back {
				if r, ok := b.(rec); ok && slices.Equal(r.labels, v.labels) {
					parts = append(parts, r.vs[i])
				}
			}
			if len(parts) > 0 && !PlantPartOwnEachRound {
				ownParts(v.vs[i], parts, append(slices.Clone(path), l), say)
			}
		}
		return
	default:
		return
	}
	for _, b := range back {
		if t, ok := b.(tab); ok && t.live {
			say(path)
			return
		}
	}
}

// ownedAt is v with a buffer of its own at a part.
func (e *ev) ownedAt(v Val, path []string) Val {
	if len(path) == 0 {
		return e.adopt(v)
	}
	return e.override(v, path[0], e.ownedAt(e.get(v, path[0]), path[1:]))
}

// PlantPartOwnEachRound leaves the copy of a record's table in the loop's body, as before (TestARecordsTableIsWrittenInPlace).
var PlantPartOwnEachRound bool

// PlantOwnEachRound leaves a lent place's copy in the loop's body, made every round (TestALentValueIsCopied).
var PlantOwnEachRound bool

// widen is the assumed state over what a back edge brings: a leaf it changes is a variable.
func (e *ev) widen(assumed, now, got Val, changed *bool) Val {
	all := func(v Val) Val {
		as := append([]Val(nil), atoms(v)...)
		for i := range as {
			if _, ok := as[i].(changes); !ok {
				*changed = true
			}
			as[i] = changes{}
		}
		return with(v, as)
	}
	_, gotAbsent := got.(absent)
	switch assumed.(type) {
	case changes:
		if len(atoms(got)) != 1 && !gotAbsent {
			e.refuse("a loop's variable is one value and then %s", e.kindSaid(got))
		}
		if !gotAbsent {
			e.loopSort(now, got)
		}
		return assumed
	case absent:
		if gotAbsent {
			return assumed
		}
		switch got.(type) {
		case tab, mapv, tup, rec:
			*changed = true
			return all(got)
		}
		*changed = true
		return changes{}
	}
	if same(now, got, 1<<30) {
		if as, bs := atoms(now), atoms(got); len(as) == len(bs) { // one number, which two sets' tags may be
			for i, x := range as {
				if e.tagOf(x) != e.tagOf(bs[i]) {
					e.loopSort(x, bs[i])
				}
			}
		}
		return assumed
	}
	if gotAbsent {
		return all(assumed)
	}
	each := func(a, n, g []Val) []Val {
		if len(a) != len(g) || len(a) != len(n) {
			e.refuse("a loop's state changes its shape")
		}
		o := make([]Val, len(a))
		for i := range a {
			o[i] = e.widen(a[i], n[i], g[i], changed)
		}
		return o
	}
	switch a := assumed.(type) {
	case tup:
		g, ok1 := got.(tup)
		n, ok2 := now.(tup)
		if ok1 && ok2 {
			return a.with(each(a.vs, n.vs, g.vs))
		}
	case rec:
		g, ok1 := got.(rec)
		n, ok2 := now.(rec)
		if ok1 && ok2 {
			return rec{a.labels, each(a.vs, n.vs, g.vs)}
		}
	case tab:
		n, _ := now.(tab)
		switch g := got.(type) {
		case tab:
			if len(g.cols) != len(a.cols) {
				e.refuse("a loop's state is a table of one shape and then of another")
			}
			return tab{shape: a.shape, cols: each(a.cols, n.cols, g.cols), live: a.live && g.live, strided: a.strided}
		case dyn:
			if len(a.cols) == 1 {
				return tab{shape: a.shape, cols: each(a.cols, n.cols, []Val{g}), live: false}
			}
		case graph, rule:
			return all(tab{shape: a.shape, cols: a.cols})
		}
	case mapv:
		n, _ := now.(mapv)
		if g, ok := got.(mapv); ok {
			sh := g.shape
			if sh == nil {
				sh = a.shape
			}
			if (a.shape == nil) != (sh == nil) {
				*changed = true
			}
			return mapv{sh, e.widen(a.v, n.v, g.v, changed), a.live && g.live, a.cap}
		}
	case graph, rule:
		// a static table that changes is one the program has
		switch g := got.(type) {
		case tab:
			return all(tab{shape: g.shape, cols: g.cols})
		case graph, rule:
			sh := e.element(assumed)
			return all(tab{shape: sh, cols: make([]Val, len(atoms(sh)))})
		case dyn:
			return all(tab{shape: dyn{-1}, cols: []Val{g}})
		}
	case dyn, lit, num, mapLit:
		switch g := got.(type) {
		case dyn, lit, num, length:
			e.loopSort(assumed, g)
			*changed = true
			return changes{}
		case tab:
			if _, ok := assumed.(dyn); ok && len(g.cols) == 1 {
				return all(tab{shape: g.shape, cols: g.cols})
			}
		case mapv:
			*changed = true
			return all(g)
		}
	}
	if isFunction(assumed) && isFunction(got) {
		e.refuse("a variable of this loop is a function, and another after a round: which one is not known before the program runs, and a function is no value of the run " +
			"(closures-direction.md). Call it in the round, and carry what it answers")
	}
	e.refuse("a loop's state is %s and then %s", e.kindSaid(assumed), e.kindSaid(got))
	return nil
}

// loopSort refuses a loop's variable whose back edge brings a value of another sort than it holds: a variable is one value, of one
// sort, as a choice's is (join.go). `loop i = 0 { …; else -> again("x") }` printed `v3 = "x"` into a Go int, since the evaluator
// (emitstaged-2026-12-06). PlantLoopSortsUnchecked widens them so again.
func (e *ev) loopSort(was, got Val) {
	if PlantLoopSortsUnchecked || e.logic != nil || e.shaping != 0 {
		return
	}
	if s, t := e.tagOf(was), e.tagOf(got); s != "" || t != "" {
		if s != "" && t != "" && s != t && !PlantLoopTagOfNoSet {
			e.refuse("a loop's variable is a value of %s, and a back edge brings a value of %s: two variants are two sets, whatever their shapes (ADR 0196)", core.ShowSet(s), core.ShowSet(t))
		}
		return
	}
	if e.twoSets(was, got) {
		e.refuse("a loop's variable is %s, %s, and a back edge brings %s, %s: a value is of one sort", e.kindSaid(was), e.armSaid(was), e.kindSaid(got), e.armSaid(got))
	}
}

// PlantLoopTagOfNoSet: a tag carried around a loop is of no set (TestATagReadBackIsOfItsSet).
var PlantLoopTagOfNoSet bool

// PlantLoopSortsUnchecked widens a loop's variable over a back edge of another sort, as before (emit's
// TestALoopsVariableIsOfOneSort).
var PlantLoopSortsUnchecked bool

// snap and undo forget the code and the places of a round that did not settle.
type snap struct{ stmts, nloc, led int }

func (e *ev) snap() snap { return snap{len(e.cur.Stmts), e.nloc, e.prog.led.at()} }

func (e *ev) undo(s snap) {
	e.cur.Stmts = e.cur.Stmts[:s.stmts]
	e.nloc = s.nloc
	e.prog.led.back(s.led)
}

// liveAtoms are the atoms of v that are a buffer's version: a live table's or map's, or a fresh table's, whose storage the
// evaluator may write in place.
func liveAtoms(v Val, out map[ir.V]bool) {
	mark := func(x Val) {
		if d, ok := x.(dyn); ok {
			out[d.v] = true
		}
	}
	switch v := v.(type) {
	case tup:
		for _, x := range v.vs {
			liveAtoms(x, out)
		}
	case rec:
		for _, x := range v.vs {
			liveAtoms(x, out)
		}
	case tab:
		if v.live || len(v.fresh) > 0 {
			for _, c := range v.cols {
				mark(c)
			}
		}
	case mapv:
		if v.live {
			mark(v.v)
		}
	}
}

// PlantLoopWritesValues marks every atom a loop's back edge changes as written over, values too: K(ℕ*)'s render1, which reads its
// numeral after a loop that began with it, is refused (TestATheoryInstanceIsStagedByTheEvaluator's K(ℕ*)).
var PlantLoopWritesValues bool

// A LOOP WHOSE STATE STAYS STATIC IS RUN (ADR 0217, staticloop-research): `loop` is the fixed point μF of its round F, and where
// the state s₀ is static and every round's is, its value is Fᵏ(s₀) at the first exit its run reaches, the evaluator's own β
// applied k times. The run is its own proof: a finite trace from s₀ to an exit is the proof that the loop ends from s₀, so no
// termination analysis is asked. StaticLoopFuel is the compile's budget, not a proof: a run not ended within it, a round that
// makes a statement (a claim decided true is none), takes two edges or leaves its state dynamic, and the loop is staged as
// eval.md §4 stages it. Its invariant is decided at each state it reaches, and its claims at each round. PlantLoopNeverRun stages
// every loop (TestALoopWhoseStateStaysStaticIsRun).
func (e *ev) staticLoop(t Loop, en *env, inits []Val, inv *clo) (Val, bool) {
	// UNDER -checked A LOOP IS CODE: an operation the decision does not prove traps where the run leaves the word, and a run by
	// staging computes in ℤ, so a value that would trap reached its word's sink whole and the program was refused where it ran
	// and stopped (ADR 0217 item 7)
	if PlantLoopNeverRun || StaticLoopFuel == 0 || e.logic != nil || e.prog != nil && (e.prog.checked || t.node != 0 && e.prog.costly[t.node]) || !static(tup{vs: inits}) {
		return nil, false
	}
	outer := e.nloc
	other := map[int]bool{} // the cells whose contents are not known, which the loop is not to name
	for id := 1; id <= outer; id++ {
		if v, ok := e.store[id]; ok && !static(v) {
			if other[id] = true; PlantCellInScopeKeepsALoop {
				return nil, false
			}
		}
	}
	if len(other) > 0 && !e.ofKnown(t.Body, en, new(int)) {
		return nil, false
	}
	was := e.again
	defer func() { e.again = was }()
	state := inits
	store := copyStore(e.store)
	start := e.snap()
	// A RUN HAS A BUDGET OF STEPS as of rounds: one that costs more is left as code, and what it cost is given back, for a program is not refused for a run it did not ask for. PlantRunWithoutBudget.
	from, most := e.steps, e.mostSteps
	if at := from + staticLoopSteps; !PlantRunWithoutBudget && (most == 0 || at < most) {
		e.mostSteps = at
	}
	defer func() { e.mostSteps = most }()
	fail := func() (Val, bool) {
		e.undo(start)
		if !PlantRunWithoutBudget {
			if e.prog != nil && e.steps > e.mostSteps && (e.steps-from > staticLoopSteps || PlantInnerLoopBlamed) { // it, and not the loop round it, whose budget may end inside this one; nor is it tried again at another call, or another round of a loop round it
				if e.prog.costly == nil {
					e.prog.costly = map[int]bool{}
				}
				e.prog.costly[t.node] = true
			}
			e.steps = from
		}
		return nil, false
	}
	for round := 0; round < StaticLoopFuel; round++ {
		body := &region{Region: &ir.Region{}, many: true}
		var xs, cs []exit
		gone := len(e.log)
		// A REFUSAL IN A ROUND is the loop's to make as code: the same claim decided on the loop written down, in the decision's
		// words (an invariant false at a state the run reached is not kept by every `again`)
		refused := false
		func() {
			held := e.during
			defer e.quiet()()
			defer func() {
				if x := recover(); x != nil {
					if _, ok := x.(refusal); !ok {
						panic(x)
					}
					e.back(held)
					refused = true
				}
			}()
			e.within(body, func() {
				e.store = copyStore(store)
				// its invariant at the state it reached: owed on entry and at each back edge, here at each state the run reaches
				// (where it is proven of every state, and is believed, a state that is known tells nothing by it: said, it was a statement, and the run was none)
				if !e.believed {
					e.invariant(inv, state, true, round == 0)
				}
				e.again = func([]Val) {}
				e.tail(t.Body, &env{state, en}, &xs, &cs)
			})
		}()
		e.forget(gone)
		if refused {
			return fail()
		}
		for _, st := range body.Stmts { // a claim decided true is no statement; any other is code
			if !(st.Op == ir.ORequire && st.Claim != nil && st.Claim.P.K == ir.PTrue) {
				return fail()
			}
		}
		if len(body.Pis) > 0 || len(e.cur.Stmts) != start.stmts {
			return fail()
		}
		var open []exit
		cont := false
		for _, c := range cs {
			if !c.r.closed {
				open, cont = append(open, c), true
			}
		}
		for _, x := range xs {
			if !x.r.closed {
				open = append(open, x)
			}
		}
		if len(open) != 1 {
			return fail()
		}
		o := open[0]
		next := copyStore(store)
		for id := 1; id <= outer; id++ {
			if v, ok := o.store[id]; ok {
				if other[id] { // left as it was, or the round wrote it, by a function a record holds: the loop's code writes it
					if !sameValue(v, store[id]) && !PlantRoundsWriteLost {
						return fail()
					}
					continue
				}
				if !static(v) {
					return fail()
				}
				next[id] = v
			}
		}
		on := e.reachedPast(o, outer)
		if len(on) > 0 && cont {
			return fail() // a variable that is a function over a place of the round before
		}
		if len(on) == 0 {
			e.nloc = start.nloc
		}
		if !cont {
			if !static(o.val) {
				return fail()
			}
			for id := range on {
				if !static(o.store[id]) {
					return fail()
				}
				next[id] = o.store[id]
				e.store[id] = next[id]
			}
			for id := 1; id <= outer; id++ {
				if v, ok := next[id]; ok {
					e.store[id] = v
				}
			}
			e.ranLoop(t.node)
			return o.val, true
		}
		t2, ok := o.val.(tup)
		if !ok || !static(t2) || e.anyTwoSets(state, t2.vs) { // a variable of two sets is refused of the loop as code (loopSort)
			return fail()
		}
		state, store = t2.vs, next
	}
	return fail()
}

// ofKnown is whether a tree, under one binder, names nothing but what is known: no value of the run's, and no cell that holds one, itself or by a function it names. A LOOP OVER WHAT IS KNOWN IS RUN WHATEVER ELSE IS IN SCOPE: with any cell of the program's changed by then it
// was left as code, and a `where` on its value refused, `called(array { 4, 5, 6 }, 5)` under a table written once (the library's rules look a name up so; prolog-2026-12-26). A loop that names one is not tried: a round staged for nothing, twice for each loop inside it.
func (e *ev) ofKnown(x Exp, en *env, seen *int) bool {
	ok := true
	walkExp(x, 1, func(x Exp, d int) bool {
		if *seen++; *seen > 4000 {
			ok = false
		}
		v, is := x.(Var)
		if !ok || !is || v.D < d {
			return ok
		}
		switch v := en.at(v.D-d, v.I).(type) {
		case place:
			ok = static(e.store[v.l])
		case clo:
			ok = v.env == nil || e.ofKnown(v.lam.Body, v.env, seen)
		default:
			ok = static(v)
		}
		return ok
	})
	return ok
}

// PlantRoundsWriteLost runs a loop past a cell a round of it writes by a function a record holds, and loses what was written (TestAKnownLoopIsRunBesideACell).
var PlantRoundsWriteLost bool

// PlantCellInScopeKeepsALoop leaves as code any loop with a cell in scope whose contents are not known, as before (TestAKnownLoopIsRunBesideACell).
var PlantCellInScopeKeepsALoop bool

// staticLoopSteps is the applications a loop's run may take: a second or so of work.
const staticLoopSteps = 500_000

// PlantRunWithoutBudget lets a loop's run spend the whole of staging's steps, as before (TestARunThatCostsTooMuchIsCode).
var PlantRunWithoutBudget bool

// StaticLoopFuel is the rounds a static loop's run may take at compile time (ADR 0217 item 3); 0 stages every loop as code, for a
// test of what the decision does with a loop over literals (ORO_STATIC_FUEL says it to a process).
var StaticLoopFuel = staticFuel()

func staticFuel() int {
	if n, err := strconv.Atoi(os.Getenv("ORO_STATIC_FUEL")); err == nil && n >= 0 {
		return n
	}
	return 4096
}

// PlantLoopNeverRun stages every loop as code, as before ADR 0217.
var PlantLoopNeverRun bool

// static says a value has no part the program computes at run time.
func static(v Val) bool {
	for _, a := range atoms(v) {
		switch a.(type) {
		case dyn, changes:
			return false
		}
	}
	return true
}

// ranLoop counts a loop staging ran as proven to end, its run the proof (ADR 0217 item 5), at the entry being staged.
func (e *ev) ranLoop(node int) {
	if e.prog == nil || node == 0 {
		return
	}
	if e.prog.ran == nil {
		e.prog.ran = map[string]map[int]bool{}
	}
	if e.prog.ran[e.fname] == nil {
		e.prog.ran[e.fname] = map[int]bool{}
	}
	e.prog.ran[e.fname][node] = true
}

// carried is what a loop owes of the values its variables take, at entry and at each jump: a relevant one is used on every path of a
// round (errors.md §7.1), the loop's λ binding it as any λ does. `loop r = os.WriteFile(p, b) { i > 3 -> 0; else -> again(…) }` looked at
// none of its results and compiled (specj-2026-12-12). PlantLoopVariableUnowed.
func (e *ev) carried(vs []Val) {
	if e.turn == nil || PlantLoopVariableUnowed || e.logic != nil {
		return
	}
	for i, v := range vs {
		if i < len(e.turn.Params) {
			e.bound(e.turn.Params[i], v, e.turn.Body, i, nil)
		}
	}
}

// PlantLoopVariableUnowed lets a loop's variable drop a relevant value, as before (TestAFailureDroppedBeforeAJump).
var PlantLoopVariableUnowed bool

// PlantInnerLoopBlamed leaves as code for good the loop in which the budget of one round it ended, as before (TestTheLoopThatCostsIsLeft).
var PlantInnerLoopBlamed bool

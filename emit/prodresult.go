package emit

import (
	"fmt"
	"strings"

	"oroboros/core"
)

// A TUPLE MADE WHERE β CANNOT REACH IT — tables.md §2.5, ADR 0031.
//
// `(let (tuple x₁ … xₘ) P body)` reads as `(P (fn (x₁ … xₘ) body))`, the
// product's eliminator applied to P (binding.md §5). When P is a `tuple` term,
// an `if` or a `let`, the reducer finishes the job: β substitutes, and
// case-of-case pushes the eliminator inward. When P is a `build` or a `loop`, it
// cannot, and the residual keeps the shape
//
//	((build n (fn (b) … (loop F z̄) …)) (fn (x̄) body))
//
// whose every TAIL is an m-tuple `(fn (#k) (#k c₁ … cₘ))`. This file says what
// that shape is, once, for every pass that meets it.
//
// THE PROJECTION. Pⱼ is P with every tail tuple replaced by its j-th component.
// It is case-of-case with the eliminator (fn (x̄) xⱼ), which is pure and so may
// be copied into every tail, and so
//
//	⟦Pⱼ⟧ = πⱼ ⟦P⟧
//
// by the product's universal property. That is the component law (ADR 0031 §3)
// made executable: whatever an analysis knows of Pⱼ's value, it knows of xⱼ. A
// projection is ANALYSED, never emitted, since emitting m of them would run P's
// effects m times. Emission is a join point instead (each backend's emitJoin).

// tupleArity recognises a tuple term, `(fn (#k) (#k c₁ … cₘ))`, and returns m.
// `#k` is the reader's binder for a tuple and no program can write it.
func tupleArity(t *core.Term) (int, bool) {
	if t == nil || t.Kind != core.KFn || len(t.Params) != 1 || !core.IsTupleBinder(t.Params[0]) {
		return 0, false
	}
	b := t.Closed()
	if b.Kind != core.KApp || len(b.Kids) < 3 || b.Kids[0].Kind != core.KBound ||
		b.Kids[0].Depth != 0 || b.Kids[0].Index != 0 {
		return 0, false
	}
	return len(b.Kids) - 1, true
}

// tupleElim recognises `(P (fn (x₁ … xₘ) body))` with m ≥ 2 and P a producer
// whose every tail is an m-tuple. The host call's own form, a primitive applied
// to its continuation, is multiPrimCall's and is not this.
func tupleElim(tg *Target, t *core.Term) (prod, k *core.Term, ok bool) {
	if t == nil || t.Kind != core.KApp || len(t.Kids) != 2 {
		return nil, nil, false
	}
	prod, k = t.Kids[0], t.Kids[1]
	if k.Kind != core.KFn || len(k.Params) < 2 || prod.Kind != core.KApp {
		return nil, nil, false
	}
	if _, _, _, isHost := multiPrimCall(tg, t); isHost {
		return nil, nil, false
	}
	if _, ok := projectTail(tg, prod, 0, len(k.Params)); !ok {
		return nil, nil, false
	}
	return prod, k, true
}

// Component is the function whose result is the j-th component of t's, where every tail
// of t's body is a tuple of one size; its other components are not its result's.
func Component(tg *Target, t *core.Term, j int) (*core.Term, bool) {
	if t == nil || t.Kind != core.KFn {
		return nil, false
	}
	for m := j + 1; m <= 8; m++ {
		if m < 2 {
			continue
		}
		if p, ok := projectTail(tg, t.Closed(), j, m); ok {
			return core.FnClosed(t.Params, p), true
		}
	}
	return nil, false
}

// projections returns P₁ … Pₘ.
func projections(tg *Target, prod *core.Term, m int) []*core.Term {
	out := make([]*core.Term, m)
	for j := range out {
		out[j], _ = projectTail(tg, prod, j, m)
	}
	return out
}

// projectTail builds Pⱼ, or reports that some tail of t is not an m-tuple.
//
// It works on the CLOSED term and opens no binder: a tail tuple is replaced in
// place by its component, and OpenWith is what makes that exact, since it
// instantiates `#k` and moves every reference that looked through the tuple's
// binder one level out. So Pⱼ is valid wherever t was, with no fresh names and
// nothing to capture.
func projectTail(tg *Target, t *core.Term, j, m int) (*core.Term, bool) {
	if n, ok := tupleArity(t); ok {
		if n != m {
			return nil, false
		}
		return t.OpenWith([]*core.Term{core.Name("#k")}).Kids[1+j], true
	}
	if t.Kind != core.KApp || len(t.Kids) == 0 {
		return nil, false
	}
	// A host call with several results passes its continuation's tail through,
	// and so does a tuple pattern over a loop whose body jumps out (ADR 0139).
	if kk, ok := continuation(tg, t); ok {
		nb, ok := projectTail(tg, kk.Closed(), j, m)
		if !ok {
			return nil, false
		}
		return core.App(t.Kids[0], core.FnClosed(kk.Params, nb)), true
	}
	// A TUPLE PATTERN OVER A LOOP OR A SCOPE, (P (fn (x̄) b)): a join point
	// (ADR 0031), b run once after P with its components bound, so its tail is
	// b's. A definition answering a pair from a map loop, inlined, is that
	// pattern inside a scope's tail (examples/map/twosum.oro on Go).
	if len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && len(t.Kids[1].Params) >= 1 &&
		isProducer(tg, t.Kids[0]) && !PlantJoinTailUnread {
		k := t.Kids[1]
		nb, ok := projectTail(tg, k.Closed(), j, m)
		if !ok {
			return nil, false
		}
		return core.App(t.Kids[0], core.FnClosed(k.Params, nb)), true
	}
	op := t.Kids[0]
	if op.Kind != core.KName {
		return nil, false
	}
	// AN EXIT INTO ∅ IS IN EVERY PRODUCT (ADR 0090): πⱼ ∘ h = h for h into the
	// initial object, so a crash is its own j-th component, whatever m is
	if tg.IsBottom(op.Name) && !PlantCrashExitHasNoComponents {
		return t, true
	}
	if op.Name == core.RequireWhereName && len(t.Kids) == 4 {
		inner, ok := projectTail(tg, t.Kids[3], j, m)
		if !ok {
			return nil, false
		}
		return withKid(t, 3, inner), true
	}
	p, known := tg.Prims[op.Name]
	if !known {
		return nil, false
	}
	switch {
	case (p.Kind == "table-build" || p.Kind == "map-build") && len(t.Kids) == 3 &&
		t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1:
		lam := t.Kids[2]
		nb, ok := projectTail(tg, lam.Closed(), j, m)
		if !ok {
			return nil, false
		}
		return withKid(t, 2, core.FnClosed(lam.Params, nb)), true
	case p.Kind == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1:
		lam := t.Kids[2]
		nb, ok := projectTail(tg, lam.Closed(), j, m)
		if !ok {
			return nil, false
		}
		return withKid(t, 2, core.FnClosed(lam.Params, nb)), true
	case p.Kind == "cond" && len(t.Kids) == 4:
		a, ok1 := projectTail(tg, t.Kids[2], j, m)
		b, ok2 := projectTail(tg, t.Kids[3], j, m)
		if !ok1 || !ok2 {
			return nil, false
		}
		return withKid(withKid(t, 2, a), 3, b), true
	case p.Kind == "iterate" && len(t.Kids) >= 3 && t.Kids[1].Kind == core.KFn:
		lam := t.Kids[1]
		nb, ok := projectExits(tg, lam.Closed(), j, m)
		if !ok {
			return nil, false
		}
		return withKid(t, 1, core.FnClosed(lam.Params, nb)), true
	}
	return nil, false
}

// projectExits projects a loop body's EXITS: every leaf of its clause chain
// that is not an `again` (iteration.md §2). The four forms a clause chain is
// made of are walked, as every walker of one must (CLAUDE.md): `again`, `if`,
// `let`, and a host call's continuation.
func projectExits(tg *Target, t *core.Term, j, m int) (*core.Term, bool) {
	if markOnChain(t) && !PlantMarkEndsChain {
		inner, ok := projectExits(tg, t.Kids[3], j, m)
		if !ok {
			return nil, false
		}
		return withKid(t, 3, inner), true
	}
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		if t.Kids[0].Name == "again" {
			return t, true
		}
		if p, ok := tg.Prims[t.Kids[0].Name]; ok {
			switch {
			case p.Kind == "cond" && len(t.Kids) == 4:
				a, ok1 := projectExits(tg, t.Kids[2], j, m)
				b, ok2 := projectExits(tg, t.Kids[3], j, m)
				if !ok1 || !ok2 {
					return nil, false
				}
				return withKid(withKid(t, 2, a), 3, b), true
			case p.Kind == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == core.KFn:
				lam := t.Kids[2]
				nb, ok := projectExits(tg, lam.Closed(), j, m)
				if !ok {
					return nil, false
				}
				return withKid(t, 2, core.FnClosed(lam.Params, nb)), true
			}
		}
	}
	if kk, ok := continuation(tg, t); ok {
		nb, ok := projectExits(tg, kk.Closed(), j, m)
		if !ok {
			return nil, false
		}
		return core.App(t.Kids[0], core.FnClosed(kk.Params, nb)), true
	}
	return projectTail(tg, t, j, m)
}

func withKid(t *core.Term, i int, k *core.Term) *core.Term {
	c := *t
	c.Kids = append([]*core.Term(nil), t.Kids...)
	c.Kids[i] = k
	return &c
}

// PlantCrashExitHasNoComponents refuses a crash at an exit a tuple pattern takes
// apart, as before: a loop writing a buffer with an `abandon` arm is refused by
// CheckJoins (TestACrashBesideAStoreLeavesTheBufferAsItIs).
var PlantCrashExitHasNoComponents bool

// PlantJoinTailUnread leaves a tuple pattern over a loop unread by
// projectTail, as before: a scope whose tail is one is refused by CheckJoins.
var PlantJoinTailUnread bool

// CheckJoins refuses what tables.md §2.5 names as not built: a scope whose value
// is a function term (R1: a closure, which could carry a buffer out unfrozen; a
// variant is the tuple (tag, payload), ADR 0041, and is ADR 0031's product). An
// `again` inside a join point's body is accepted since ADR 0139, every walker
// of a clause chain reading the pattern as a `let` (joinLet). It runs on the
// residual before any pass reads a clause chain.
func CheckJoins(tg *Target, t *core.Term) error {
	var err error
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if err != nil || t == nil {
			return
		}
		if isScopeTerm(tg, t) {
			if bad := badTail(tg, t.Kids[2].Closed()); bad != nil {
				err = fmt.Errorf("a scope's value is a table, a value with no buffer in it, or a " +
					"tuple of them (tables.md §2.5); this one is a function term: a closure, or a " +
					"tuple component that is one.\n  A closure made inside a scope may hold a buffer " +
					"that outlives it unfrozen, so it is not built (R1). Return what the closure " +
					"would read, as a tuple, and build the closure after the scope. A variant is " +
					"not this: its value is the tuple (tag, payload) (ADR 0041).")
				return
			}
		}
		// A TUPLE PATTERN OVER A SCOPE OR A LOOP needs every exit to give m
		// values: a tuple of them, or, by η, a host call declaring m results,
		// which EtaTails has already expanded. Anything else would reach
		// lowering with no components to bind.
		if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn &&
			len(t.Kids[1].Params) >= 2 && isProducer(tg, t.Kids[0]) {
			if _, _, _, host := multiPrimCall(tg, t); !host {
				m := len(t.Kids[1].Params)
				if _, ok := projectTail(tg, t.Kids[0], 0, m); !ok {
					err = fmt.Errorf("a tuple pattern of %d names takes apart a `build` or a `loop`, so "+
						"every exit must give %d values: a tuple (a, b, …) of them, or a host call that "+
						"declares %d results (tables.md §2.5). An exit gives something else: a single "+
						"value, a tuple of another size, or a call declaring another number of results.",
						m, m, m)
					return
				}
			}
		}
		// AN `again` AFTER A JOIN POINT is a back edge of the enclosing loop
		// (ADR 0139): the pattern is a `let` of several names, which every walker
		// of a clause chain reads (joinLet), and the reader keeps it in a tail, so
		// it is accepted. ADR 0134 refused it here.
		for _, c := range t.Kids {
			walk(c)
		}
	}
	walk(t)
	return err
}

// jumpsOut reports an `again` that is not inside a loop of its own.
func jumpsOut(tg *Target, t *core.Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		if t.Kids[0].Name == "again" {
			return true
		}
		if p, ok := tg.Prims[t.Kids[0].Name]; ok && p.Kind == "iterate" {
			for _, z := range t.Kids[2:] {
				if jumpsOut(tg, z) {
					return true
				}
			}
			return false // its own body's `again`s are its own
		}
	}
	for _, c := range t.Kids {
		if jumpsOut(tg, c) {
			return true
		}
	}
	return false
}

// PlantMarkEndsChain reads an obligation's mark on a clause chain as an exit: a tuple
// pattern over a loop whose body owes one is refused (TestASegmentIsLentToADefinition).
var PlantMarkEndsChain bool

// markOnChain is whether t is an obligation on a clause chain: the mark is the chain it
// is on, which every walker of one reads.
func markOnChain(t *core.Term) bool {
	return t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == core.RequireWhereName
}

// eraseExits replaces every exit of a loop body with one marker: the body's
// back-edge skeleton (content.go, bodyKey). The four forms of a clause chain are
// walked; a leaf that is not an `again` is an exit.
func eraseExits(tg *Target, t *core.Term) *core.Term {
	if markOnChain(t) && !PlantMarkEndsChain {
		return withKid(t, 3, eraseExits(tg, t.Kids[3]))
	}
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		if t.Kids[0].Name == "again" {
			return t
		}
		if p, ok := tg.Prims[t.Kids[0].Name]; ok {
			switch {
			case p.Kind == "cond" && len(t.Kids) == 4:
				return withKid(withKid(t, 2, eraseExits(tg, t.Kids[2])), 3, eraseExits(tg, t.Kids[3]))
			case p.Kind == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == core.KFn:
				lam := t.Kids[2]
				return withKid(t, 2, core.FnClosed(lam.Params, eraseExits(tg, lam.Closed())))
			}
		}
	}
	if kk, ok := continuation(tg, t); ok {
		return core.App(t.Kids[0], core.FnClosed(kk.Params, eraseExits(tg, kk.Closed())))
	}
	return exitMark
}

var exitMark = core.Name("#exit")

// isScopeTerm recognises `(build n (fn (b) …))` and `build-map`'s.
// isProducer is a scope or a loop: a term whose value only its exits give.
func isProducer(tg *Target, t *core.Term) bool {
	if isScopeTerm(tg, t) {
		return true
	}
	// a φ: a conditional taken apart where it stands (core/phi.go)
	if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && tg.Prims[t.Kids[0].Name].Kind == "cond" {
		return true
	}
	if t.Kind != core.KApp || len(t.Kids) < 2 || t.Kids[0].Kind != core.KName {
		return false
	}
	p, ok := tg.Prims[t.Kids[0].Name]
	return ok && p.Kind == "iterate"
}

func isScopeTerm(tg *Target, t *core.Term) bool {
	if t.Kind != core.KApp || len(t.Kids) != 3 || t.Kids[0].Kind != core.KName ||
		t.Kids[2].Kind != core.KFn || len(t.Kids[2].Params) != 1 {
		return false
	}
	p, ok := tg.Prims[t.Kids[0].Name]
	return ok && (p.Kind == "table-build" || p.Kind == "map-build")
}

// PlantUnitIsAClosure reads a scope's unit as a function: a block with a buffer that ends in
// a loop giving nothing is then refused (TestABlockWithABufferEndsInALoop).
var PlantUnitIsAClosure bool

// badTail finds a scope tail that is a function term, alone or as a tuple's
// component: R1's case (tables.md §2.5). Tails are walked through the forms
// projectTail walks, and a loop's through its exits.
func badTail(tg *Target, t *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if _, ok := tupleArity(t); ok {
		for _, c := range t.OpenWith([]*core.Term{core.Name("#k")}).Args() {
			if c.Kind == core.KFn {
				return c
			}
		}
		return nil
	}
	// THE UNIT, λk. k, is the product of no factors and holds nothing
	if core.IsUnit(t) && !PlantUnitIsAClosure {
		return nil
	}
	if t.Kind == core.KFn {
		return t
	}
	if kk, ok := continuation(tg, t); ok {
		return badTail(tg, kk.Closed())
	}
	if t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return nil
	}
	if t.Kids[0].Name == "again" {
		return nil
	}
	p, ok := tg.Prims[t.Kids[0].Name]
	if !ok {
		return nil
	}
	switch {
	case p.Kind == "cond" && len(t.Kids) == 4:
		if b := badTail(tg, t.Kids[2]); b != nil {
			return b
		}
		return badTail(tg, t.Kids[3])
	case p.Kind == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == core.KFn:
		return badTail(tg, t.Kids[2].Closed())
	case p.Kind == "iterate" && len(t.Kids) >= 3 && t.Kids[1].Kind == core.KFn:
		return badTail(tg, t.Kids[1].Closed())
	case isScopeTerm(tg, t):
		return badTail(tg, t.Kids[2].Closed())
	}
	return nil
}

// ═══ η FOR PRODUCTS (tables.md §2.5, "A tail is any term of the product's
// type")
//
// A producer's exit gives C₁ × … × Cₘ however it is spelled. The only exit of
// that type that is not a tail tuple is a host call with m declared results,
// and η for products, p = ⟨π₁ p, …, πₘ p⟩, rewrites it to one:
//
//	(p ā)  =  ((p ā) (fn (x₁ … xₘ) (tuple x₁ … xₘ)))
//
// The call is evaluated once, where it was, and its continuation runs once
// (ADR 0027), so the rewrite changes no effect. It runs after reduction and
// before any pass reads a clause chain, on the producers a tuple pattern takes
// apart, so that every pass that finds components by their tail tuples
// (projectTail and its readers, lowering) sees one.

// EtaTails rewrites every host-call exit of a producer that a tuple pattern of
// m ≥ 2 names eliminates into its η-expanded tuple.
func EtaTails(tg *Target, t *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, EtaTails(tg, t.Closed()))
	}
	if t.Kind != core.KApp {
		return t
	}
	// A MAP'S READ IS AN OPTION, taken apart by the continuation it is applied to: the map is
	// named around the two
	if len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && t.Kids[0].Kind == core.KApp &&
		appliedTable(tg, t.Kids[0]) && !PlantAppliedTableLeft {
		e, i := EtaTails(tg, t.Kids[0].Kids[0]), EtaTails(tg, t.Kids[0].Kids[1])
		read := core.App(core.App(&core.Term{Kind: core.KBound}, core.Shift(i, 0, 1)), core.Shift(EtaTails(tg, t.Kids[1]), 0, 1))
		return core.App(core.Name("let"), e, core.FnClosed([]string{"#t"}, read))
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = EtaTails(tg, k)
	}
	out := &core.Term{Kind: core.KApp, Kids: kids}
	if len(kids) == 2 && kids[1].Kind == core.KFn && len(kids[1].Params) >= 2 && kids[0].Kind == core.KApp {
		if _, _, _, isHost := multiPrimCall(tg, out); !isHost {
			m := len(kids[1].Params)
			if prod, changed := etaTail(tg, kids[0], m); changed {
				if _, ok := projectTail(tg, prod, 0, m); ok {
					return core.App(prod, kids[1])
				}
			}
		}
	}
	if r := letOfProductRead(out); r != nil && !PlantReadNamedWhole {
		return r
	}
	if appliedTable(tg, out) && !PlantAppliedTableLeft {
		return core.App(core.Name("let"), kids[0],
			core.FnClosed([]string{"#t"}, core.App(&core.Term{Kind: core.KBound}, core.Shift(kids[1], 0, 1))))
	}
	return out
}

// A READ NAMED BEFORE A STORE IS ITS COMPONENTS (the book's finding 175). `r = m[5]; m[5] := 2; case r
// { … }` binds the read where it is written, (let (m 5) (fn (r) B)), and a product has no one name: it is
// η's expansion, r = λk. k ē, so the let is the eliminator, ((m 5) (fn (ē) B[r := λk. k ē])), the read in
// its own place and each of its uses β. A map's option and a table of tuples' element are both it.
//
// letOfProductRead is that term, or nil: t is a let of a variable's read whose name B eliminates.
func letOfProductRead(t *core.Term) *core.Term {
	if t.Kind != core.KApp || len(t.Kids) != 3 || t.Kids[0].Kind != core.KName || t.Kids[0].Name != "let" ||
		t.Kids[2].Kind != core.KFn || len(t.Kids[2].Params) != 1 {
		return nil
	}
	v, lam := t.Kids[1], t.Kids[2]
	if v.Kind != core.KApp || len(v.Kids) != 2 || v.Kids[0].Kind != core.KBound || v.Kids[1].Kind == core.KFn {
		return nil
	}
	n := 0
	var find func(x *core.Term, depth int)
	find = func(x *core.Term, depth int) {
		if x == nil || n > 0 {
			return
		}
		if x.Kind == core.KApp && len(x.Kids) == 2 && x.Kids[0].Kind == core.KBound && x.Kids[0].Depth == depth &&
			x.Kids[0].Index == 0 && x.Kids[1].Kind == core.KFn && len(x.Kids[1].Params) >= 2 {
			n = len(x.Kids[1].Params)
			return
		}
		d := depth
		if x.Kind == core.KFn {
			d++
		}
		for _, k := range x.Kids {
			find(k, d)
		}
	}
	find(lam.Closed(), 0)
	if n == 0 {
		return nil
	}
	const whole = "#read-whole"
	var names []string
	var parts []*core.Term
	for j := 0; j < n; j++ {
		names = append(names, fmt.Sprintf("#read-part%d", j))
		parts = append(parts, core.Name(names[j]))
	}
	var put func(x *core.Term) *core.Term
	put = func(x *core.Term) *core.Term {
		switch {
		case x == nil:
			return nil
		case x.Kind == core.KName && x.Name == whole:
			return core.Fn([]string{"#k"}, core.App(core.Name("#k"), parts...))
		case x.Kind == core.KApp && len(x.Kids) == 2 && x.Kids[0].Kind == core.KName && x.Kids[0].Name == whole &&
			x.Kids[1].Kind == core.KFn && len(x.Kids[1].Params) == n:
			return put(x.Kids[1].OpenWith(parts))
		case x.Kind != core.KApp && x.Kind != core.KFn:
			return x
		}
		kids := make([]*core.Term, len(x.Kids))
		for i, k := range x.Kids {
			kids[i] = put(k)
		}
		// a product the elimination left at its own eliminator: ⟨ē⟩ f = f ē
		if x.Kind == core.KApp && len(kids) == 2 && kids[0] != x.Kids[0] && isProductTerm(kids[0]) && kids[1].Kind == core.KFn {
			if es := kids[0].Closed().Args(); len(es) == len(kids[1].Params) {
				out := make([]*core.Term, len(es))
				for i, e := range es {
					out[i] = core.Shift(e, 0, -1)
				}
				return core.App(kids[1], out...)
			}
		}
		c := *x
		c.Kids = kids
		return &c
	}
	return core.App(v, core.Fn(names, put(lam.OpenWith([]*core.Term{core.Name(whole)}))))
}

// PlantReadNamedWhole leaves a read of a product to one name, as before: `r = m[5]; m[5] := 2; case r { … }` is
// refused as an index past a length (TestAReadNamedBeforeAStore).
var PlantReadNamedWhole bool

// A TABLE IS NAMED BEFORE IT IS READ: (E i), E no variable, is (let E (fn (t) (t i))), which
// every pass reads, the index's obligation among them. `row(200)[100]`, a definition's table
// read where it is made, had no name to index.
//
// E is an application of a primitive that answers a table: a scope, a loop, a conditional, a
// host's. A variable's read read again is a table of tables (tables.md), and a λ at the
// argument an eliminator.
func appliedTable(tg *Target, t *core.Term) bool {
	if len(t.Kids) != 2 || t.Kids[1].Kind == core.KFn || t.Kids[0].Kind != core.KApp {
		return false
	}
	e := t.Kids[0]
	if len(e.Kids) == 0 || e.Kids[0].Kind != core.KName {
		return false
	}
	p, ok := tg.Prims[e.Kids[0].Name]
	if !ok {
		return false
	}
	switch p.Kind {
	case "table-build", "map-build", "iterate", "loop", "loop2", "cond", "let", "table-alloc", "map-keys":
		return true
	}
	return p.Kind == "expr" && len(p.Results) < 2 && strings.HasPrefix(p.Result, "array ")
}

// PlantAppliedTableLeft leaves a table read where it is made, refused at lowering
// (TestATableIsNamedBeforeItIsRead).
var PlantAppliedTableLeft bool

// hostTuple is `(p ā)` for a primitive p declaring exactly m results, applied
// to its declared arguments: a term of an m-fold product with no tail tuple.
func hostTuple(tg *Target, t *core.Term, m int) bool {
	if t == nil || t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName {
		return false
	}
	p, ok := tg.Prims[t.Kids[0].Name]
	return ok && len(p.Results) == m && len(t.Kids)-1 == len(p.Args)
}

// etaExpand is the right-hand side of η: `((p ā) (fn (#r0 … #rₘ₋₁) (tuple …)))`.
// The continuation is closed apart from its own binders, so it may stand under
// any binder the call does.
func etaExpand(t *core.Term, m int) *core.Term {
	names := make([]string, m)
	comps := []*core.Term{core.Name("#k")}
	for i := range names {
		names[i] = fmt.Sprintf("#r%d", i)
		comps = append(comps, core.Name(names[i]))
	}
	tuple := core.Fn([]string{"#k"}, &core.Term{Kind: core.KApp, Kids: comps})
	return core.App(t, core.Fn(names, tuple))
}

// etaTail rewrites t's tails, walked as projectTail walks them, and reports
// whether any changed.
func etaTail(tg *Target, t *core.Term, m int) (*core.Term, bool) {
	if hostTuple(tg, t, m) {
		return etaExpand(t, m), true
	}
	if _, ok := tupleArity(t); ok || t.Kind != core.KApp || len(t.Kids) == 0 {
		return t, false
	}
	if kk, ok := continuation(tg, t); ok {
		nb, ch := etaTail(tg, kk.Closed(), m)
		return core.App(t.Kids[0], core.FnClosed(kk.Params, nb)), ch
	}
	op := t.Kids[0]
	if op.Kind != core.KName {
		return t, false
	}
	if op.Name == core.RequireWhereName && len(t.Kids) == 4 {
		inner, ch := etaTail(tg, t.Kids[3], m)
		return withKid(t, 3, inner), ch
	}
	p, known := tg.Prims[op.Name]
	if !known {
		return t, false
	}
	body := func(i int, walk func(*core.Term, int) (*core.Term, bool)) (*core.Term, bool) {
		lam := t.Kids[i]
		nb, ch := walk(lam.Closed(), m)
		return withKid(t, i, core.FnClosed(lam.Params, nb)), ch
	}
	switch {
	case (p.Kind == "table-build" || p.Kind == "map-build" || p.Kind == "let") && len(t.Kids) == 3 &&
		t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1:
		return body(2, func(x *core.Term, m int) (*core.Term, bool) { return etaTail(tg, x, m) })
	case p.Kind == "cond" && len(t.Kids) == 4:
		a, c1 := etaTail(tg, t.Kids[2], m)
		b, c2 := etaTail(tg, t.Kids[3], m)
		return withKid(withKid(t, 2, a), 3, b), c1 || c2
	case p.Kind == "iterate" && len(t.Kids) >= 3 && t.Kids[1].Kind == core.KFn:
		return body(1, func(x *core.Term, m int) (*core.Term, bool) { return etaExits(tg, x, m) })
	}
	return t, false
}

// etaExits rewrites a loop body's exits, walked as projectExits walks them.
func etaExits(tg *Target, t *core.Term, m int) (*core.Term, bool) {
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		if t.Kids[0].Name == "again" {
			return t, false
		}
		if p, ok := tg.Prims[t.Kids[0].Name]; ok {
			switch {
			case p.Kind == "cond" && len(t.Kids) == 4:
				a, c1 := etaExits(tg, t.Kids[2], m)
				b, c2 := etaExits(tg, t.Kids[3], m)
				return withKid(withKid(t, 2, a), 3, b), c1 || c2
			case p.Kind == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == core.KFn:
				lam := t.Kids[2]
				nb, ch := etaExits(tg, lam.Closed(), m)
				return withKid(t, 2, core.FnClosed(lam.Params, nb)), ch
			}
		}
	}
	if kk, ok := continuation(tg, t); ok {
		nb, ch := etaExits(tg, kk.Closed(), m)
		return core.App(t.Kids[0], core.FnClosed(kk.Params, nb)), ch
	}
	return etaTail(tg, t, m)
}

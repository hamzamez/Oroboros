package core

import (
	"fmt"
	"strings"
)

// A BUFFER IN PROGRAM ORDER (ADR 0052, spec/local.md §2.1).
//
// A buffer is a state binder whose value is a table: a cell written element by
// element, Ref(Seq(A)) with point update. Its meaning is §3's state-passing
// translation S, whose image is the single-threaded programs (Schmidt 1985),
// which are today's threaded ones. D writes each new form by its equation, so
// S meets only cell writes, `(set b (set b i v))` being b := set(b, i, v), and
// the one new clause, the BORROW: a call that lends a buffer at a linear
// parameter, whose callee hands it back first, then its result, a unit result
// dropped (B × 1 ≅ B):
//
//	S⟦f(…, b, …)⟧ = let (b', r̄) = f(…, b, …) in (r̄, σ[b ↦ b'])
//
// RULES R0–R4 are Reynolds' syntactic control of interference (1978) and the
// freshness of a buffer's value; checkPlace decides them on each place's scope,
// so that S's image is single-threaded by construction.

// BorrowDecl is what a callee says about the buffers it borrows: the indices of
// its linear parameters, and how many components its result has after the
// buffers it hands back (0 for a unit result).
type BorrowDecl struct {
	Params  []int
	Results int
}

// BorrowDeclTerm is the form a target hands the loader, (borrows RESULTS i…).
func BorrowDeclTerm(d BorrowDecl) *Term {
	kids := []*Term{Name("borrows"), Int(int64(d.Results))}
	for _, i := range d.Params {
		kids = append(kids, Int(int64(i)))
	}
	return &Term{Kind: KApp, Kids: kids}
}

func readBorrowDecl(t *Term) (BorrowDecl, error) {
	if t == nil || t.Kind != KApp || len(t.Kids) < 3 {
		return BorrowDecl{}, fmt.Errorf("a borrows form is (borrows RESULTS i…), got %s", t)
	}
	var ints []int
	for _, k := range t.Kids[1:] {
		if k.Kind != KInt {
			return BorrowDecl{}, fmt.Errorf("a borrows form is (borrows RESULTS i…), got %s", t)
		}
		ints = append(ints, int(k.Int))
	}
	return BorrowDecl{Results: ints[0], Params: ints[1:]}, nil
}

// At reports whether argument i of a call is a borrowed parameter.
func (d BorrowDecl) At(i int) bool { return d.at(i) }

func (d BorrowDecl) at(i int) bool {
	for _, p := range d.Params {
		if p == i {
			return true
		}
	}
	return false
}

// isBorrowScope reports a λ body whose parameters are places: (#borrow p…
// (fn (p…) body)).
func isBorrowScope(t *Term) bool {
	if t.Kind != KApp || len(t.Kids) < 3 || t.Kids[0].Kind != KName || t.Kids[0].Name != BorrowName {
		return false
	}
	lam := t.Kids[len(t.Kids)-1]
	return lam.Kind == KFn && len(lam.Params) == len(t.Kids)-2
}

// BorrowsOf is what a definition's value says it borrows, when it is a λ whose
// body is a borrow scope: its places' parameter indices, and whether its body
// is a unit, by the declarations known so far.
//
// product says the definition's header declares a product result, A₁ × … × Aₙ:
// then, as a host call declaring n results, it hands back its n factors after
// the buffers, flat (ADR 0112). Without such a header its value is one
// component, whatever it is, so a caller binds it whole.
func BorrowsOf(def *Term, known map[string]BorrowDecl, product bool) (BorrowDecl, bool) {
	if def == nil || def.Kind != KFn {
		return BorrowDecl{}, false
	}
	body := def.Body()
	if !isBorrowScope(body) {
		return BorrowDecl{}, false
	}
	lam := body.Kids[len(body.Kids)-1]
	var d BorrowDecl
	for _, p := range lam.Params {
		for i, q := range def.Params {
			if p == q {
				d.Params = append(d.Params, i)
			}
		}
	}
	if !unitBody(lam.Body(), known) {
		d.Results = 1
		// A BODY WHOSE VALUE IS A PRODUCT hands back its factors after the
		// buffers, as a host call with several results does (ADR 0112).
		if n := tailArity(lam.Body()); product && n > 1 {
			d.Results = n
		}
	}
	return d, true
}

// tailArity is n when every tail of a body is an n-tuple, λk. k a₁ … aₙ, and 0
// otherwise: the body's value is then a product of n factors, B₁ × … × Bₙ.
// The tails are unitBody's: an `if`'s arms, a let's body, an elimination's
// continuations (a `case`'s arms among them), a loop's exits; a crash
// (abandon) is in every product (0 is initial, ADR 0090), so it agrees with any.
func tailArity(t *Term) int {
	switch {
	case t.Kind == KFn && len(t.Params) == 1 && strings.HasPrefix(t.Params[0], "#k"):
		if b := t.Body(); b.Kind == KApp && len(b.Kids) >= 3 && b.Kids[0].Kind == KName && b.Kids[0].Name == t.Params[0] {
			return len(b.Kids) - 1
		}
		return 0
	case t.Kind != KApp || len(t.Kids) == 0:
		return 0
	case headIs(t, "abandon"), isAgain(t):
		return -1 // no value here: a crash, or a jump back into the loop
	}
	op, args := t.Kids[0], t.Kids[1:]
	join := func(ts ...*Term) int {
		n := -1
		for _, x := range ts {
			m := tailArity(x)
			switch {
			case m == 0:
				return 0
			case m < 0:
			case n < 0:
				n = m
			case m != n:
				return 0
			}
		}
		return n
	}
	switch {
	case headIs(t, RequireWhereName) && len(args) == 3:
		// A MARK'S VALUE IS ITS BODY'S (ADR 0028): a loop's invariant (j.md
		// §2.8) wraps the loop it states, and its condition is never run.
		return tailArity(args[2])
	case headIs(t, "if") && len(args) == 3:
		return join(args[1], args[2])
	case headIs(t, "loop") && len(args) >= 1 && args[0].Kind == KFn:
		return exitArity(args[0].Body())
	case op.Kind == KFn && len(op.Params) == len(args): // a let, a seq
		return tailArity(op.Body())
	}
	// AN ELIMINATION: each λ argument is a continuation, a case's arms
	var ks []*Term
	for _, a := range args {
		if a.Kind != KFn {
			return 0
		}
		ks = append(ks, a.Body())
	}
	if len(ks) == 0 {
		return 0
	}
	return join(ks...)
}

// exitArity is tailArity over a loop's chain: every exit, the jumps aside.
func exitArity(t *Term) int {
	switch {
	case isAgain(t):
		return -1
	case headIs(t, "if") && len(t.Kids) == 4:
		a, b := exitArity(t.Kids[2]), exitArity(t.Kids[3])
		switch {
		case a == 0 || b == 0:
			return 0
		case a < 0:
			return b
		case b < 0 || a == b:
			return a
		}
		return 0
	case t.Kind == KApp && len(t.Kids) >= 2 && t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == len(t.Kids)-1:
		return exitArity(t.Kids[0].Body())
	}
	return tailArity(t)
}

// unitBody reports whether a body's value is the unit at every tail: `()`, a
// write, or a borrow whose result is the unit. The unit law B × 1 ≅ B then
// drops it from the callee's value (spec/local.md §2.1).
func unitBody(t *Term, borrows map[string]BorrowDecl) bool {
	switch {
	case isUnit(t):
		return true
	case t.Kind == KFn:
		return false
	case t.Kind != KApp || len(t.Kids) == 0:
		return false
	}
	op, args := t.Kids[0], t.Kids[1:]
	switch {
	case headIs(t, "set") && len(args) == 2:
		return true
	case headIs(t, IgnoreName) && len(args) == 1 && !PlantIgnoreNoUnit:
		return true // !_A : A → 1
	case headIs(t, "if") && len(args) == 3:
		return unitBody(args[1], borrows) && unitBody(args[2], borrows)
	case headIs(t, "loop") && len(args) >= 1 && args[0].Kind == KFn:
		return unitExits(args[0].Body(), borrows)
	case op.Kind == KFn && len(op.Params) == len(args): // a let, a seq
		return unitBody(op.Body(), borrows)
	case len(args) == 1 && args[0].Kind == KFn: // an elimination's continuation
		return unitBody(args[0].Body(), borrows)
	case op.Kind == KName:
		if d, ok := borrows[op.Name]; ok {
			return d.Results == 0
		}
	}
	return false
}

// unitExits is unitBody over a loop's chain: every exit, the jumps aside.
func unitExits(t *Term, borrows map[string]BorrowDecl) bool {
	switch {
	case isAgain(t):
		return true
	case headIs(t, "if") && len(t.Kids) == 4:
		return unitExits(t.Kids[2], borrows) && unitExits(t.Kids[3], borrows)
	case t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == len(t.Kids)-1:
		return unitExits(t.Kids[0].Body(), borrows)
	case t.Kind == KApp && len(t.Kids) == 2 && t.Kids[1].Kind == KFn:
		return unitExits(t.Kids[1].Body(), borrows)
	}
	return unitBody(t, borrows)
}

// isUnit is the unit's term, the empty tuple (fn (#k) (#k)).
// PlantTupleRedexKept leaves a tuple taken apart where it is written as the application it
// is: `(x, y) = (b[i], b[j])` with a store into b after it is then refused as a function
// that mentions b (TestATupleIsTakenApartWhereItIsWritten).
var PlantTupleRedexKept bool

// tuplesOpened is t with each tuple applied to the λ that takes it apart as the bindings it
// is, (λk. k v₁ … vₘ)(λx̄. B) ⟶ let x₁ = v₁ in … let xₘ = vₘ in B: β twice and the order the
// components are written in, before the state translation, which would take the tuple for a
// function of the places its components read.
func tuplesOpened(t *Term, n *int) *Term {
	if t == nil || len(t.Kids) == 0 || PlantTupleRedexKept {
		return t
	}
	if t.Kind == KFn {
		b := tuplesOpened(t.Closed(), n)
		if b == t.Closed() {
			return t
		}
		return FnClosed(t.Params, b)
	}
	if t.Kind == KApp && len(t.Kids) == 2 {
		tup, k := t.Kids[0], t.Kids[1]
		if tup.Kind == KFn && len(tup.Params) == 1 && IsTupleBinder(tup.Params[0]) && k.Kind == KFn {
			*n++
			bind := fmt.Sprintf("#tk%d", *n)
			b := tup.OpenWith([]*Term{Name(bind)})
			if b.Kind == KApp && len(b.Kids) == len(k.Params)+1 && len(k.Params) > 1 &&
				b.Kids[0].Kind == KName && b.Kids[0].Name == bind {
				names, vars := make([]string, len(k.Params)), make([]*Term, len(k.Params))
				for i := range names {
					*n++
					names[i] = fmt.Sprintf("#tk%d", *n)
					vars[i] = Name(names[i])
				}
				out := k.OpenWith(vars)
				for i := len(names) - 1; i >= 0; i-- {
					f := Fn([]string{names[i]}, out)
					f.Params = []string{k.Params[i]}
					out = App(f, b.Kids[i+1])
				}
				return tuplesOpened(out, n)
			}
		}
	}
	kids := make([]*Term, len(t.Kids))
	changed := false
	for i, x := range t.Kids {
		kids[i] = tuplesOpened(x, n)
		changed = changed || kids[i] != x
	}
	if !changed {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// NotEmpty is `s != ""`, λ(s): s is no product of no generators (ADR 0163).
func NotEmpty(s *Term) *Term {
	return App(Name("if"), App(Name("="), s, Str("")), Bool(false), Bool(true))
}

// IsUnit reports the unit, λk. k.
func IsUnit(t *Term) bool { return isUnit(t) }

func isUnit(t *Term) bool {
	if t.Kind != KFn || len(t.Params) != 1 || !IsTupleBinder(t.Params[0]) {
		return false
	}
	b := t.Body()
	return b.Kind == KApp && len(b.Kids) == 1 && b.Kids[0].Kind == KName && b.Kids[0].Name == t.Params[0]
}

// tupleTerm is the product of ts, or the one term itself.
func tupleTerm(ts []*Term) *Term {
	if len(ts) == 1 {
		return ts[0]
	}
	return Fn([]string{"#k"}, App(Name("#k"), ts...))
}

// writes reports whether t writes the state binder x: a write, a borrow that
// lends x, or a host writing x as a cell. A loop carries what it writes
// (spec/local.md §2.1); what it only reads is free in it.
func (c *cellTr) writes(t *Term, x string) bool {
	if t == nil || len(t.Kids) == 0 {
		return false
	}
	if t.Kind == KFn {
		return c.writes(t.Kids[0], x)
	}
	if headIs(t, "set") && len(t.Kids) == 3 && t.Kids[1].Kind == KName && t.Kids[1].Name == x {
		return true
	}
	if d, ok := c.borrowCallOf(t); ok {
		for i, a := range t.Kids[1:] {
			if d.at(i) && a.Kind == KName && a.Name == x {
				return true
			}
		}
	}
	if d, ok := c.cellCall(t); ok {
		for i, a := range t.Kids[1:] {
			if d.at(i) && a.Kind == KName && a.Name == x {
				return true
			}
		}
	}
	for _, k := range t.Kids {
		if c.writes(k, x) {
			return true
		}
	}
	return false
}

// phis is the state binders written by an if whose branches are statements,
// unit-valued and with no jump, in binding order: its value is a φ on them
// (cell.go).
func (c *cellTr) phis(a, b *Term) []string {
	if hasOwnAgain(a) || hasOwnAgain(b) || !unitBody(a, c.borrows) || !unitBody(b, c.borrows) {
		return nil
	}
	var xs []string
	for _, n := range c.xs {
		if c.writes(a, c.userOf(n)) || c.writes(b, c.userOf(n)) {
			xs = append(xs, n)
		}
	}
	return xs
}

// borrowCallOf reports a call of a callee that borrows, whatever its arguments.
func (c *cellTr) borrowCallOf(t *Term) (BorrowDecl, bool) {
	if t == nil || t.Kind != KApp || len(t.Kids) == 0 || t.Kids[0].Kind != KName {
		return BorrowDecl{}, false
	}
	d, ok := c.borrows[t.Kids[0].Name]
	return d, ok
}

// borrowCall reports a call that lends places: a callee that borrows, with a
// place in scope at every linear parameter. A call of one with something else
// there lends nothing S can rebind, and is left as written.
func (c *cellTr) borrowCall(t *Term) (BorrowDecl, bool) {
	d, ok := c.borrowCallOf(t)
	if !ok {
		return d, false
	}
	for _, i := range d.Params {
		if i+1 >= len(t.Kids) {
			return d, false
		}
		a := t.Kids[i+1]
		if a.Kind != KName || !c.places[a.Name] {
			return d, false
		}
	}
	return d, true
}

// translateBorrow is S⟦·⟧ of a call that lends places, with k its continuation
// when it is eliminated, nil when it stands as a statement or a value: the
// callee's value is the lent buffers' last versions, then its result's
// components, and each place is rebound to its version under its own name.
func (c *cellTr) translateBorrow(call *Term, d BorrowDecl, k *Term, inLoop bool, carried []string) (*Term, error) {
	var lent []string
	for _, i := range d.Params {
		lent = append(lent, call.Kids[i+1].Name)
	}
	// A BORROW THAT ALSO FILLS OUT-CELLS (ADR 0048, 0112): f : B × X × T* → R,
	// keeping no address, is observably B × X × T → B × T × R, so the call's
	// value is the lent buffers' versions, then the out-cells' values, then the
	// declared result's components. Each `out S` is a fresh cell, read after
	// the call.
	//
	// AND A CELL IN SCOPE BESIDE A BORROW (callbacks-buffer-research step 4,
	// InitOnceExecuteOnce's block beside a lent table): the state is the
	// product B × C, threaded as its factors are. The cell's argument is ADR
	// 0048's reference to a fresh copy of its value, (#ref x), and after the
	// call x is rebound to (#deref r): f : B × X × C → B × C × R.
	var outAt []int
	type inout struct {
		at      int
		cell    string
		written *Term // the cell before the call, which a struct's read-back reads
	}
	var inouts []inout
	var cd CellDecl
	if cd, ok := c.cellCall(call); ok {
		call = cd.fillOuts(call)
	}
	args := append([]*Term(nil), call.Kids[1:]...)
	if d0, ok := c.cellCall(call); ok {
		cd = d0
		if err := lentOnce(call, cd.at); err != nil {
			return nil, err
		}
		for i, a := range args {
			if !cd.at(i) {
				continue
			}
			if !isOut(a) {
				if a.Kind == KName && c.isCell(a.Name) && !c.places[a.Name] && !PlantBorrowCellRefused {
					inouts = append(inouts, inout{i, a.Name, a})
					args[i] = c.hostCellRef(cd, i, a)
					continue
				}
				return nil, fmt.Errorf("%s lends a buffer and fills a cell; beside a borrow a cell argument is "+
					"`out S` or a cell in scope (spec/local.md §6, ADR 0112)", ShowTerm(call))
			}
			ty := TypeName(a.Kids[1])
			if a.Kids[1].Kind == KStr { // a filled out-result's set (ADR 0131)
				ty = a.Kids[1].Str
			}
			if ty == "" {
				return nil, fmt.Errorf("%s: `out S` takes a set, got %s", ShowTerm(call), ShowTerm(a.Kids[1]))
			}
			args[i] = App(Name(FreshName), Str(ty))
			outAt = append(outAt, i)
		}
		if len(outAt) > 0 && k == nil {
			return nil, fmt.Errorf("%s lends a buffer and fills a cell, so its value is the cells' and the "+
				"result's: bind them, `(c, r) = …` (spec/local.md §6)", ShowTerm(call))
		}
	}
	var body *Term
	var outParams, resParams []string
	if k != nil {
		k = c.apartOf(k, len(outAt), d.Results)
		if len(k.Params) != len(outAt)+d.Results {
			return nil, fmt.Errorf("%s hands back its buffer, and its result has %d component(s); the λ it "+
				"is applied to takes %d (spec/local.md §2.1)", ShowTerm(call), len(outAt)+d.Results, len(k.Params))
		}
		outParams, resParams = k.Params[:len(outAt)], k.Params[len(outAt):]
		for _, p := range k.Params {
			c.locals[p] = true
		}
		b, err := c.stLoop(k.Body(), inLoop, carried)
		if err != nil {
			return nil, err
		}
		body = b
	}
	head := call.Kids[0]
	return c.thread(args, inLoop, carried, true, func(vs []*Term) *Term {
		call := App(head, vs...)
		if k != nil {
			binders := make([]string, len(lent))
			for j, b := range lent {
				binders[j] = c.in(b) // the place's state, rebound to the handed-back version
			}
			inner := body
			// each cell in scope takes its reference's value, after the call
			for j := len(inouts) - 1; j >= 0; j-- {
				io := inouts[j]
				inner = App(Fn([]string{c.in(io.cell)}, inner), c.hostCellBack(cd, io.at, vs[io.at], io.written))
			}
			if len(outAt) > 0 {
				// AFTER THE CALL, each out-cell's value, read through its reference.
				outs := make([]*Term, len(outAt))
				for j, i := range outAt {
					outs[j] = App(Name(DerefName), vs[i])
				}
				inner = App(Fn(outParams, body), outs...)
			}
			return App(call, Fn(append(binders, resParams...), inner))
		}
		// a cell in scope: its slot of the state is its reference's value
		cellsAfter := func(after []*Term) {
			for _, io := range inouts {
				for i, x := range c.xs {
					if c.userOf(x) == io.cell {
						after[i] = c.hostCellBack(cd, io.at, vs[io.at], io.written)
					}
				}
			}
		}
		if d.Results == 0 && len(lent) == 1 && len(inouts) == 0 {
			// THE HANDED-BACK BUFFER ALONE goes in its place's slot of the state,
			// as an element write's store does (cell.go).
			after := c.state()
			for i, x := range c.xs {
				if c.userOf(x) == lent[0] {
					after[i] = call
				}
			}
			return tupOf(Unit(), after)
		}
		rs := make([]string, d.Results)
		rv := make([]*Term, d.Results)
		for j := range rs {
			rs[j] = c.fresh()
			rv[j] = Name(rs[j])
		}
		value := Unit()
		if d.Results > 0 {
			value = tupleTerm(rv)
		}
		// THE HANDED-BACK BUFFERS are versions, bound under fresh names and put
		// in the state in their places' stead; β puts each where it is used
		// once, first (reduce.go, firstUse).
		nv := make([]string, len(lent))
		after := c.state()
		for j, b := range lent {
			nv[j] = c.freshVersion()
			for i, x := range c.xs {
				if c.userOf(x) == b {
					after[i] = Name(nv[j])
				}
			}
		}
		cellsAfter(after)
		names := append(nv, rs...)
		if len(names) == 1 {
			return App(Fn(names, tupOf(value, after)), call)
		}
		return App(call, Fn(names, tupOf(value, after)))
	})
}

// PlantBorrowCellRefused refuses a cell in scope beside a borrow, as before:
// TestABufferWrittenInAnOrderedHost must see InitOnceExecuteOnce's squares
// refused again.
var PlantBorrowCellRefused bool

// checkPlace decides R0–R4 for the place b over its scope's body (spec/local.md
// §2.1). borrowed says b is a λ's borrowed parameter, the caller's, which the
// λ's value never names (R4).
func (c *cellTr) checkPlace(body *Term, b string, borrowed bool) error {
	pc := &placeCheck{c: c, b: b, borrowed: borrowed}
	return pc.walk(body, true)
}

type placeCheck struct {
	c        *cellTr
	b        string
	borrowed bool
}

func (pc *placeCheck) is(t *Term) bool { return t.Kind == KName && t.Name == pc.b }

func (pc *placeCheck) refuse(rule, what string, t *Term) error {
	return fmt.Errorf("%s: the buffer %s %s (%s; spec/local.md §2.1, ADR 0052): %s",
		rule, ShowName(pc.b), what, map[string]string{
			"R0": "a buffer's value is fresh",
			"R1": "a buffer is named only by its binder",
			"R2": "a call borrows a buffer once",
			"R3": "no closure over a buffer",
			"R4": "the scope's value freezes the buffer, and a borrowed one is the caller's",
		}[rule], ShowTerm(t))
}

// walk checks every occurrence of b in t; tail says t is a tail of the scope's
// body, where its value is the scope's.
func (pc *placeCheck) walk(t *Term, tail bool) error {
	switch t.Kind {
	case KName:
		if pc.is(t) {
			if !tail {
				return pc.refuse("R1", "is named as a value", t)
			}
			if pc.borrowed {
				return pc.refuse("R4", "is the value of the λ that borrows it", t)
			}
		}
		return nil
	case KFn:
		if mentionsName(t, pc.b) {
			// A TUPLE AT A TAIL is the scope's value, a product of frozen buffers
			// and values (ADR 0031); any other λ is a closure.
			if body := t.Body(); len(t.Params) == 1 && IsTupleBinder(t.Params[0]) && headIs(body, t.Params[0]) {
				for _, k := range body.Kids[1:] {
					if pc.is(k) {
						if !tail {
							return pc.refuse("R1", "is a component of a tuple", t)
						}
						if pc.borrowed {
							return pc.refuse("R4", "is the value of the λ that borrows it", t)
						}
						continue
					}
					if err := pc.walk(k, false); err != nil {
						return err
					}
				}
				return nil
			}
			return pc.refuse("R3", "is mentioned by a function", t)
		}
		return nil
	case KApp:
	default:
		return nil
	}
	op, args := t.Kids[0], t.Kids[1:]
	switch {
	case headIs(t, RequireWhereName) && len(args) == 3 && !PlantMarkIsAClosure:
		// A MARK'S CONDITION IS LOGIC (ADR 0049), decided and never run, so a
		// buffer it mentions, a loop's invariant over len(b) (j.md §2.8), is no
		// use of the buffer and no closure over it: only its body is a value.
		return pc.walk(args[2], tail)
	case headIs(t, "set") && len(args) == 2 && pc.is(args[0]):
		// A WRITE of b: an element's, b := set(b, i, v) or set((b i), j, v); a
		// move in a concurrent assignment, b := #w; nothing else (R0).
		v := args[1]
		if headIs(v, "set") && len(v.Kids) == 4 {
			at := v.Kids[1]
			for at.Kind == KApp && len(at.Kids) == 2 {
				if err := pc.walk(at.Kids[1], false); err != nil {
					return err
				}
				at = at.Kids[0]
			}
			if pc.is(at) {
				return pc.walks(v.Kids[2:])
			}
		}
		if v.Kind == KName && strings.HasPrefix(v.Name, "#w") {
			return nil
		}
		return pc.refuse("R0", "is given a value that is not fresh", t)
	case headIs(t, "set") && len(args) == 2 && pc.is(args[1]):
		return pc.refuse("R1", "is the value written to another place", t)
	case headIs(t, "set") && len(args) == 3 && (pc.is(args[0]) || pc.indexes(args[0])):
		return pc.refuse("R1", "is stored into outside its own write, which makes a second version", t)
	case headIs(t, "again"):
		for _, a := range args {
			if pc.is(a) {
				return pc.refuse("R1", "is handed to a jump; the loop carries it", t)
			}
		}
		return pc.walks(args)
	case pc.is(op):
		// AN INDEX: b[i], and b[i][j] through the application above it.
		return pc.walks(args)
	case op.Kind == KApp && len(op.Kids) == 2 && pc.is(op.Kids[0]):
		if err := pc.walk(op.Kids[1], false); err != nil {
			return err
		}
		return pc.walks(args)
	case (headIs(t, "build") || headIs(t, "build-map") || headIs(t, AdoptName)) && len(args) == 2 && args[1].Kind == KFn,
		isCellScope(t):
		// A REGION'S λ RUNS ONCE, NOW: build's, or a nested scope's.
		if err := pc.walk(args[0], false); err != nil {
			return err
		}
		return pc.walk(args[1].Body(), tail)
	case headIs(t, "if") && len(args) == 3:
		if err := pc.walk(args[0], false); err != nil {
			return err
		}
		if err := pc.walk(args[1], tail); err != nil {
			return err
		}
		return pc.walk(args[2], tail)
	case headIs(t, "loop") && len(args) >= 1 && args[0].Kind == KFn:
		if err := pc.walks(args[1:]); err != nil {
			return err
		}
		return pc.walk(args[0].Body(), tail)
	case op.Kind == KFn && len(op.Params) == len(args):
		// A LET, A SEQ, or a concurrent assignment's bindings: b bound to a #w
		// is moved, legal when the assignment writes b too (R0's permutation).
		moves := len(op.Params) > 0 && strings.HasPrefix(op.Params[0], "#w")
		for _, a := range args {
			if pc.is(a) {
				if !moves {
					return pc.refuse("R1", "is bound to another name", t)
				}
				if !pc.writesItself(op.Body()) {
					return pc.refuse("R0", "is moved to another place, and its own is not written in the same assignment", t)
				}
				continue
			}
			if err := pc.walk(a, false); err != nil {
				return err
			}
		}
		return pc.walk(op.Body(), tail)
	case len(args) == 1 && args[0].Kind == KFn && !pc.isTupleLam(args[0]):
		// AN ELIMINATION: the scrutinee, then the continuation, a tail if t is.
		if err := pc.walk(op, false); err != nil {
			return err
		}
		return pc.walk(args[0].Body(), tail)
	}
	// A CALL: b once among its arguments (R2), by reference.
	if op.Kind == KName || op.Kind == KApp {
		n := 0
		for _, a := range args {
			if pc.is(a) {
				n++
			}
		}
		if n > 1 && !PlantR2Off {
			return pc.refuse("R2", "is handed to one call twice", t)
		}
		if pc.is(op) {
			return pc.refuse("R1", "is applied", t)
		}
		if err := pc.walk(op, false); err != nil {
			return err
		}
		for i, a := range args {
			if pc.is(a) {
				continue
			}
			// A λ THE HOST APPLIES DURING THE CALL THAT ONLY READS b (ADR 0143,
			// callbacks-buffer-research §3.6): b's version at the call is a
			// value, no store reaches it while the host runs (the λ writes
			// nothing and the host holds nothing of ours), and the body is pure,
			// so it is sound under any host, by Theorem D, with no order and no
			// count. Its body is walked for R1; R3's reason, a buffer two
			// threads could hold, is an escaping callback's.
			// AND ONE THAT WRITES b under a host that promises its order, which
			// lends b to the call through its lending variant (emit/lend.go):
			// the host's sequence threads it, Theorem T₁ with a table
			lends := writesBuffer(a, pc.b) && pc.c.lendsTo(op, i)
			if a.Kind == KFn && pc.c.callbackArg(op, i) && (lends || !PlantBufferReadRefused && !writesBuffer(a, pc.b)) {
				if err := pc.walk(a.Body(), false); err != nil {
					return err
				}
				continue
			}
			if err := pc.walk(a, false); err != nil {
				return err
			}
		}
		return nil
	}
	return pc.walks(t.Kids)
}

// PlantBufferReadRefused refuses a λ at a host's callback parameter that only
// reads a buffer, by R3, as before: TestABufferOnlyReadIsAValueAtTheCall must
// see the delimiter search refused again.
var PlantBufferReadRefused bool

// callbackArg says the call's i-th argument is at a host's callback parameter.
func (c *cellTr) callbackArg(op *Term, i int) bool {
	if op.Kind != KName {
		return false
	}
	for _, cb := range c.cbs[op.Name] {
		if cb.Index == i {
			return true
		}
	}
	return false
}

// lendsTo says the call's i-th argument is a callback its host calls in an
// order it promises, and the host has a lending variant (emit/lend.go).
func (c *cellTr) lendsTo(op *Term, i int) bool {
	if op.Kind != KName || PlantBufferLendRefused {
		return false
	}
	if _, ok := c.borrows[op.Name+LendSuffix]; !ok {
		return false
	}
	for _, cb := range c.cbs[op.Name] {
		if cb.Index == i && cb.Ordered {
			return true
		}
	}
	return false
}

// writesBuffer says t writes the buffer b: its element write `b := set(b, …)`,
// a store into it, or a move of it.
func writesBuffer(t *Term, b string) bool {
	if t == nil {
		return false
	}
	if headIs(t, "set") && len(t.Kids) >= 3 && t.Kids[1].Kind == KName && t.Kids[1].Name == b {
		return true
	}
	for _, k := range t.Kids {
		if writesBuffer(k, b) {
			return true
		}
	}
	return false
}

func (pc *placeCheck) walks(ts []*Term) error {
	for _, t := range ts {
		if err := pc.walk(t, false); err != nil {
			return err
		}
	}
	return nil
}

// indexes reports b[i], b[i][j], … : an application chain headed by b.
func (pc *placeCheck) indexes(t *Term) bool {
	for t.Kind == KApp && len(t.Kids) == 2 {
		t = t.Kids[0]
	}
	return pc.is(t)
}

func (pc *placeCheck) isTupleLam(t *Term) bool {
	return len(t.Params) == 1 && IsTupleBinder(t.Params[0])
}

// writesItself reports whether a concurrent assignment's writes include b.
func (pc *placeCheck) writesItself(t *Term) bool {
	for {
		if headIs(t, "set") && len(t.Kids) == 3 && pc.is(t.Kids[1]) {
			return true
		}
		if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KFn {
			if headIs(t.Kids[1], "set") && len(t.Kids[1].Kids) == 3 && pc.is(t.Kids[1].Kids[1]) {
				return true
			}
			t = t.Kids[0].Body()
			continue
		}
		return false
	}
}

// PlantMarkIsAClosure reads a mark's condition as a value, so an invariant over
// a buffer is refused as a closure over it (R3): TestALoopsInvariantIsHoaresRule
// must catch it.
var PlantMarkIsAClosure bool

// PlantR2Off lets one buffer be handed to one call twice, R2's hole: the
// premise of `noalias` on a lent buffer (ir/llvm.tableAttr), which
// TestALentBufferIsNoalias must see LLVM read once R2 is gone.
var PlantR2Off bool

// PlantIgnoreNoUnit reads `ignore(e)` as a value that may be any: a conditional whose arm ends in one is no φ, and what
// follows it is copied (TestAStatementThatWritesIsAJoin).
var PlantIgnoreNoUnit bool

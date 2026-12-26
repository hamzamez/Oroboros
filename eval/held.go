package eval

import (
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHAT OWES A USE, AND WHERE IT IS HELD (errors.md §7, held-failures-research). A value of a relevant variant is used on every path of what
// holds it: a name, or one version of a `var`, whose scope ends where the next is written (ADR 0047: a store is a new version). One judgement
// for both, U(e, k), whether what is held before e is read on every path through e and what follows it, k that question at e's end:
//
//	a read                    ⊤
//	r := e                    U(e, ⊥)        the version ends here, and k is the new one's
//	a; b                      U(a, U(b, k))
//	if c { a } else { b }     U(c, U(a, k) ∧ U(b, k))
//	abandon                   ⊤
//	a loop                    the greatest L with L = U(its body, k), `again` being L
//
// A backward analysis on two points (Kildall 1973): each loop is settled by its second pass. A name is a cell nothing writes.

// owes is where in a value something owed stands: the labels of a record that lead to it, one path for each, and none for a tuple or a table,
// which are taken whole. A product owes what its components owe (ADR 0043 item 3), and a table what an element does. A rule owes nothing: its
// elements are made where they are read, so of one that is never read nothing has run.
func owes(v Val) [][]string {
	whole := [][]string{nil}
	switch t := v.(type) {
	case tup:
		if t.rel != nil {
			return whole
		}
		for _, x := range t.vs {
			if !PlantProductOwesNothing && len(owes(x)) > 0 {
				return whole
			}
		}
	case rec:
		var out [][]string
		for i, x := range t.vs {
			for _, p := range owes(x) {
				out = append(out, append([]string{t.labels[i]}, p...))
			}
		}
		if !PlantProductOwesNothing {
			return out
		}
	case graph:
		for _, x := range t.vs {
			if !PlantProductOwesNothing && len(owes(x)) > 0 {
				return whole
			}
		}
	case tab:
		if !PlantProductOwesNothing && t.shape != nil && len(owes(t.shape)) > 0 {
			return whole
		}
	case mapv:
		if !PlantProductOwesNothing && t.shape != nil && len(owes(t.shape)) > 0 {
			return whole
		}
	}
	return nil
}

// PlantProductOwesNothing asks the outermost value alone, as before (TestAFailureHeldIsUsed).
var PlantProductOwesNothing bool

// known is what a binder of a tree stands for in the walk: the thing asked of, or a component of it; a function written where the program is;
// or, both empty, anything else.
type known struct {
	held bool
	path []string
	fn   *Lam
	at   *binders
	tag  bool // the tag of the variant whose payload is asked of
}

// binders are the binders around a tree, innermost first.
type binders struct {
	of []known
	up *binders
}

func (n *binders) get(v Var) known {
	for d := v.D; d > 0 && n != nil; d-- {
		n = n.up
	}
	if n == nil || v.I < 0 || v.I >= len(n.of) {
		return known{}
	}
	return n.of[v.I]
}

// uses is one walk: of the component at path of what is held.
type uses struct {
	path  []string
	unrun func(App, int) bool
	defn  func(string) (*Lam, func(int) bool) // a definition, and which of its parameters are lent a place
	again bool
	after map[int]bool // of each store, by its node: whether what it wrote is read on every path from there
	mute  bool         // a walk that only asks, and records nothing
	of    *payload     // what is asked of, where a case bound it: a constructor's payload
	wrote bool
}

// under is whether a component p holds, or is part of, the one asked of.
func (u *uses) under(p []string) bool {
	n := min(len(p), len(u.path))
	for i := 0; i < n; i++ {
		if p[i] != u.path[i] {
			return false
		}
	}
	return true
}

// inside is whether the component asked of is p or a part of it.
func (u *uses) inside(p []string) bool { return len(p) <= len(u.path) && u.under(p) }

// root is the component of the held thing a tree is, `x` or `x.l.m`.
func (u *uses) root(x Exp, n *binders) ([]string, bool) {
	switch t := x.(type) {
	case Var:
		k := n.get(t)
		return k.path, k.held
	case Get:
		if p, ok := u.root(t.X, n); ok {
			return append(append([]string(nil), p...), t.L), true
		}
	}
	return nil, false
}

// seq is trees evaluated in order.
func (u *uses) seq(n *binders, k bool, ts ...Exp) bool {
	for i := len(ts) - 1; i >= 0; i-- {
		if ts[i] != nil {
			k = u.before(ts[i], n, k)
		}
	}
	return k
}

// function is a λ given to what may run it any number of times, never where maybe says so: each run is followed by another or by what follows.
func (u *uses) function(l Lam, n *binders, k, maybe bool) bool {
	again := u.again
	u.again = PlantAgainUses
	defer func() { u.again = again }()
	in := &binders{make([]known, len(l.Params)), n}
	r := u.before(l.Body, in, k)
	r = u.before(l.Body, in, k && r)
	if maybe {
		return r && k
	}
	return r
}

// writes is whether a λ's body writes the held thing.
func (u *uses) writes(l Lam, n *binders) bool {
	was, mute := u.wrote, u.mute
	u.wrote, u.mute = false, true
	u.function(l, n, true, false)
	w := u.wrote
	u.wrote, u.mute = was || w, mute
	return w
}

// payload is a variant's slot, by the case that binds it: the constructors whose payload stands there, of which a walk rules out one after another.
type payload struct{ holds map[string]bool }

// arms is U of a conditional's two arms. A CONSTRUCTOR'S PAYLOAD IS THERE WHERE THE VALUE IS OF IT (errors.md §7): in the arm of another there is nothing to use. `case r { 'err(e) -> …; 'ok(inner) -> inner }`, inner a Result, was refused, since the first arm does not read it. PlantPayloadEverywhere asks
// it of every arm.
func (u *uses) arms(t If, n *binders, k bool) (bool, bool) {
	c, ok := tagTest(t.C, n)
	if !ok || u.of == nil {
		return u.before(t.A, n, k), u.before(t.B, n, k)
	}
	a := !u.of.holds[c] || u.before(t.A, n, k)
	if !u.of.holds[c] {
		return a, u.before(t.B, n, k)
	}
	was := u.of
	defer func() { u.of = was }()
	rest := map[string]bool{}
	for x := range was.holds {
		if x != c {
			rest[x] = true
		}
	}
	u.of = &payload{rest}
	return a, len(rest) == 0 || u.before(t.B, n, k)
}

// tagTest is the constructor a case's test asks its tag of.
func tagTest(c Exp, n *binders) (string, bool) {
	a, ok := c.(App)
	if !ok || len(a.Args) != 2 {
		return "", false
	}
	f, isF := a.F.(Glob)
	v, isV := a.Args[0].(Var)
	g, isG := a.Args[1].(Glob)
	if !isF || f.Name != "=" || !isV || !isG || !n.get(v).tag {
		return "", false
	}
	w, ok := strings.CutSuffix(core.TagWord(g.Name), "#tag")
	return w[strings.LastIndexByte(w, '.')+1:], ok
}

// PlantPayloadEverywhere asks a payload of every arm of its case, as before (TestAResultHoldsAResult).
var PlantPayloadEverywhere bool

// before is U(x, k).
func (u *uses) before(x Exp, n *binders, k bool) bool {
	under := func(body Exp, of ...known) bool { return u.before(body, &binders{of, n}, k) }
	if p, ok := u.root(x, n); ok {
		return k || u.under(p)
	}
	switch t := x.(type) {
	case Var:
		if f := n.get(t); f.fn != nil { // a function by its name, handed to something
			return u.function(*f.fn, f.at, k, false)
		}
	case Glob:
		return k || t.Name == "abandon"
	case Lam:
		return u.function(t, n, k, false)
	case Tuple:
		in := &binders{nil, n}
		for i := len(t.Xs) - 1; i >= 0; i-- {
			k = u.before(t.Xs[i], in, k)
		}
		return k
	case App:
		return u.call(t, n, k)
	case If:
		a, b := u.arms(t, n, k)
		if PlantEveryPathOneArm {
			return u.before(t.C, n, a || b)
		}
		return u.before(t.C, n, a && b)
	case Loop:
		again := u.again
		in := &binders{make([]known, len(t.Params)), n}
		if put, ok := fills(t); ok && !PlantFillIsALoop {
			u.again = k
			u.again = k && u.before(put, in, k)
			r := u.before(put, in, k)
			u.again = again
			return u.seq(n, r, t.Inits...)
		}
		// A JUMP (errors.md §7.1) goes to the round's beginning, so what it is worth is what the round is: the greatest such, since a path
		// that goes round for ever ends nowhere and owes nothing. Of a name, which no round writes, that is ⊤.
		u.again = true
		r := u.before(t.Body, in, k)
		if !r && !PlantRoundUnasked {
			u.again = false
			r = u.before(t.Body, in, k)
		}
		u.again = again
		return u.seq(n, r, t.Inits...)
	case Again:
		// One bound inside the round ends at the jump: it is used by what the jump is given or not at all.
		return u.seq(n, u.again, t.Args...)
	case Rec:
		return u.seq(n, k, t.Xs...)
	case Get:
		return u.before(t.X, n, k)
	case With:
		// AN OVERRIDE CARRIES EVERY COMPONENT BUT ITS OWN: x with { l : e } reads all of x and not x.l (data.md §4), so a failure at l is not
		// read by being written over
		if p, ok := u.root(t.X, n); ok {
			if at := append(append([]string(nil), p...), t.L); u.under(p) && (!u.inside(at) || PlantOverrideReads) {
				return true
			}
			return u.before(t.V, n, k)
		}
		return u.seq(n, k, t.X, t.V)
	case Cell:
		return u.seq(n, under(t.Body, known{}), t.Init)
	case Build:
		return u.seq(n, under(t.Body, known{}), t.N)
	case Adopt:
		return u.seq(n, under(t.Body, known{}), t.X)
	case Borrow:
		of := make([]known, len(t.Xs))
		var rest []Exp
		for i, y := range t.Xs {
			if v, ok := y.(Var); ok && n.get(v).held && u.after != nil {
				of[i] = n.get(v)
			} else {
				rest = append(rest, y)
			}
		}
		return u.seq(n, under(t.Body, of...), rest...)
	case Assign:
		if u.after == nil && !u.mute { // of a name, and a definition's place written is its caller's to ask of
			return u.seq(n, k, t.X, t.P)
		}
		if p, ok := u.root(t.P, n); ok && u.inside(p) {
			u.wrote = true
			if !u.mute {
				if was, seen := u.after[t.node]; !seen || was {
					u.after[t.node] = k
				}
			}
			return u.before(t.X, n, PlantStoreKeeps && k)
		}
		if _, ok := u.root(t.P, n); ok {
			return u.before(t.X, n, k)
		}
		return u.seq(n, k, t.X, t.P)
	case Ignore:
		return u.before(t.X, n, k)
	case Require:
		return u.before(t.X, n, k)
	case Where:
		if t.Def == core.LoopInvariantDef && !PlantInvariantUses { // never run, and 𝒰 reads none: a failure only an invariant speaks of is dropped
			return u.before(t.Body, n, k)
		}
		return u.seq(n, k, t.Cond, t.Body)
	case Claim:
		return u.before(t.X, n, k)
	case The:
		return u.before(t.X, n, k)
	case Notation:
		return u.before(t.X, n, k)
	case Written:
		return u.seq(n, k, append([]Exp{t.A, t.E}, t.Xs...)...)
	case Round:
		return u.before(t.X, n, k)
	case MapLit:
		for i := len(t.Rows) - 1; i >= 0; i-- {
			k = u.seq(n, k, t.Rows[i][0], t.Rows[i][1])
		}
		return k
	case Segment:
		return u.seq(n, k, t.B, t.Lo, t.Hi)
	case Spread:
		return u.before(t.X, n, k)
	}
	return k
}

// call is an application: what is applied, what it is given, and then its body where the program says it.
func (u *uses) call(t App, n *binders, k bool) bool {
	body := func(l Lam, at *binders, of []known) bool {
		again := u.again
		if _, here := t.F.(Lam); !here {
			u.again = PlantAgainUses // a body elsewhere jumps in its own loops
		}
		r := u.before(l.Body, &binders{of, at}, k)
		u.again = again
		return r
	}
	plain := make([]bool, len(t.Args)) // the arguments that are values, evaluated in order before the call
	for i := range plain {
		plain[i] = true
	}
	values := func(k bool) bool {
		for i := len(t.Args) - 1; i >= 0; i-- {
			if plain[i] {
				k = u.before(t.Args[i], n, k)
			}
		}
		return k
	}
	// callbacks are the functions the call is given, run in it
	callbacks := func(k bool) bool {
		for i := len(t.Args) - 1; i >= 0; i-- {
			if l, ok := t.Args[i].(Lam); ok && plain[i] {
				plain[i] = false
				k = u.function(l, n, k, u.unrun != nil && u.unrun(t, i))
			}
		}
		return k
	}
	switch f := t.F.(type) {
	case Lam:
		of := make([]known, len(f.Params))
		for i, a := range t.Args {
			if i >= len(of) {
				break
			}
			if l, ok := a.(Lam); ok {
				of[i] = known{fn: &l, at: n}
				// bound to a name, a function runs where the name is applied. Asked of a name, it counts where it is written, as 𝒰 has it: a
				// name's value is one, whenever it is read
				plain[i] = u.after == nil && !u.mute || PlantFunctionWhereWritten
			} else if p, ok := u.root(a, n); ok && f.Params[i] == "#wb" { // `p.l := e` is `p := #wb with { l : e }`, #wb being p
				of[i], plain[i] = known{held: true, path: p}, false
			}
		}
		return values(body(f, n, of))
	case Glob:
		if f.Name == "abandon" {
			return values(true)
		}
		if l, lent := u.callee(f.Name); l != nil && len(l.Params) == len(t.Args) {
			of, follow := make([]known, len(l.Params)), false
			for i, a := range t.Args { // a place it is lent is its caller's, and a function it is given runs where it applies it
				if p, ok := u.root(a, n); ok && lent != nil && lent(i) {
					of[i], plain[i], follow = known{held: true, path: p}, false, true
				} else if g, ok := a.(Lam); ok && u.writes(g, n) {
					of[i], plain[i], follow = known{fn: &g, at: n}, false, true
				}
			}
			if follow {
				k = body(*l, nil, of)
			}
		}
		return values(callbacks(k))
	case Var:
		if g := n.get(f); g.fn != nil && len(g.fn.Params) == len(t.Args) {
			k = body(*g.fn, g.at, make([]known, len(t.Args)))
			return values(callbacks(k))
		}
	}
	// A VALUE APPLIED IS A PRODUCT TAKEN APART, `(a, b) = p`: its one continuation runs once, after it, and jumps where the application stands
	for i := len(t.Args) - 1; i >= 0; i-- {
		if l, ok := t.Args[i].(Lam); ok {
			plain[i] = false
			k = u.before(l.Body, &binders{make([]known, len(l.Params)), n}, k)
		}
	}
	return u.before(t.F, n, values(k))
}

// callee is a definition of the program, asked only of a cell: a name's value is given to one, and its binder there asks.
func (u *uses) callee(name string) (*Lam, func(int) bool) {
	if u.defn == nil || u.after == nil {
		return nil, nil
	}
	return u.defn(name)
}

// everyPath is whether every path through a λ's body that ends uses its i-th binder, or the component of it at path.
func everyPath(body Exp, i int, path []string, unrun func(App, int) bool, holds *payload) bool {
	of := make([]known, i+1)
	of[0].tag = holds != nil
	of[i].held = true
	u := &uses{path: path, unrun: unrun, again: PlantAgainUses, of: holds}
	return u.before(body, &binders{of, nil}, false)
}

// fills is what one round puts of the loop a `var`'s table is filled by (core/scope.go's localBinder, its index `#i`, which no program names). It is the
// table's rule at an index, read as the rule is where no `var` holds the table, a function (𝒰 counts its body): not a loop that may go no round, where
// `var o := array { r : _ ∈ 0..3 }` left r unused.
func fills(t Loop) (Exp, bool) {
	if len(t.Params) != 2 || t.Params[0] != "#i" {
		return nil, false
	}
	b, ok := t.Body.(If)
	if !ok {
		return nil, false
	}
	_, ok = b.B.(Again)
	return b.B, ok
}

// PlantFillIsALoop reads it as a loop, as before (TestTheEvaluatorsRelevanceIsUsages, mail/parts).
var PlantFillIsALoop bool

// PlantAgainUses reads a jump round the loop a variable is bound in as a use of it, as before (TestAFailureDroppedBeforeAJump).
var PlantAgainUses bool

// PlantInvariantUses counts a loop's invariant as a use of what it speaks of, as before (TestAFailureInItsSetIsStillOwed).
var PlantInvariantUses bool

// PlantRoundUnasked takes a jump as a use whatever the round it goes to does; PlantStoreKeeps goes on with a version past the store that ends
// it; and PlantOverrideReads has an override read the component it writes over (TestAFailureHeldIsUsed, TestStoresAgreeWithTheirPaths).
var PlantRoundUnasked, PlantStoreKeeps, PlantOverrideReads bool

// PlantFunctionWhereWritten counts what a function reads of a `var` where the function is written, not where it is applied (TestAFailureHeldIsUsed).
var PlantFunctionWhereWritten bool

// payloadOf is the constructors whose payload the i-th of a case's binders holds, nil where the binders are no case's.
func (e *ev) payloadOf(l Lam, as []Val, i int) *payload {
	if i == 0 || !strings.HasPrefix(l.Params[0], "#t") || !strings.HasPrefix(l.Params[i], "#p") || PlantPayloadEverywhere {
		return nil
	}
	sum := e.prog.Sums[e.tagOf(as[0])]
	if sum == nil {
		return nil
	}
	out := map[string]bool{}
	for _, v := range sum.Variants {
		if sum.SlotOf(v.Name) == i-1 {
			out[v.Name] = true
		}
	}
	return &payload{out}
}

// bound refuses a relevant value its binder does not use on every path.
func (e *ev) bound(x string, v Val, body Exp, i int, holds *payload) {
	// A CASE IS ITS SCRUTINEE'S USE (ADR 0043, 0162): the parts a pattern's expansion binds (core/pattern.go's #v, #q) are taken
	// apart by the case whatever arm is chosen, an arm `_` the program's own, so (url.Parse(a), url.Parse(b)) matched with a `_`
	// arm is used, where the expansion tests the second only when the first succeeds. PlantCasePartsOwed.
	if (strings.HasPrefix(x, "#v") || strings.HasPrefix(x, "#q")) && !PlantCasePartsOwed {
		return
	}
	if x == "#wb" { // what an override is made of, which its cell or its name still holds: asked there
		return
	}
	for _, path := range owes(v) {
		if everyPath(body, i, path, e.unrun, holds) {
			continue
		}
		// said as the checker says it (core/reduce.go): what the value is, and how it is lost
		at := core.ShowName(x)
		for _, l := range path {
			at += "." + l
		}
		what := "the value bound to " + at
		how := "the binder " + at + " is not used on every path"
		if strings.HasPrefix(x, "#") || x == "_" {
			what, how = "a value", "it is discarded"
		}
		if from := gaveIt(v, path); from != "" {
			what = "the result of " + core.ShowName(from)
		}
		e.refuse("%s is a value of a relevant type (spec/errors.md §7), and %s: use it, or discard it with ignore(…)", what, how)
	}
}

// gaveIt is the definition whose result the owed value at path is, "" where it is of none or is one of several.
func gaveIt(v Val, path []string) string {
	for _, l := range path {
		r, ok := v.(rec)
		if !ok {
			return ""
		}
		v = nil
		for i, n := range r.labels {
			if n == l {
				v = r.vs[i]
			}
		}
	}
	if t, ok := v.(tup); ok && t.rel != nil {
		return t.rel.from
	}
	return ""
}

// placeUses is, of the component at path of a place whose scope is body, whether what it begins with is read on every path before it is written
// or the scope ends, and the same of what each store writes, by its node.
func placeUses(body Exp, path []string, unrun func(App, int) bool, defn func(string) (*Lam, func(int) bool)) (first bool, after map[int]bool) {
	u := &uses{path: path, unrun: unrun, again: PlantAgainUses, after: map[int]bool{}, defn: defn}
	first = u.before(body, &binders{[]known{{held: true}}, nil}, false)
	return first, u.after
}

// PLACES. A place's scope is the body its binder stands over, where each store's question is answered, once.
type heldScope struct {
	body  Exp
	first map[string]bool         // of each component, whether what the place begins with is read
	after map[string]map[int]bool // and what each store wrote there
}

// opens notes a new place's scope.
func (e *ev) opens(l int, body Exp) {
	if e.held == nil {
		e.held = map[int]*heldScope{}
	}
	e.held[l] = &heldScope{body: body, first: map[string]bool{}, after: map[string]map[int]bool{}}
}

// stored refuses a relevant value written into a place, by the store at node or, 0, as what it begins with, that some path does not read before
// the place is written again or its scope ends.
func (e *ev) stored(p place, v Val, node int, line int32) {
	s := e.held[p.l]
	if s == nil || e.logic != nil || PlantHeldUnasked {
		return
	}
	for _, q := range owes(v) {
		path := append(append([]string(nil), p.path...), q...)
		key := strings.Join(path, ".")
		if s.after[key] == nil {
			s.first[key], s.after[key] = placeUses(s.body, path, e.unrun, func(n string) (*Lam, func(int) bool) {
				if e.p.Defs[n] == nil {
					return nil, nil
				}
				if f, ok := e.callee(n).(clo); ok {
					return &f.lam, e.modes(n, f)
				}
				return nil, nil
			})
		}
		read, asked := s.after[key][node]
		if node == 0 {
			read, asked = s.first[key], true
		}
		if read || !asked {
			continue
		}
		name := e.placeName[p.l]
		at := core.ShowName(name)
		for _, l := range path {
			at += "." + l
		}
		if name == "" || strings.HasPrefix(name, "#") {
			at = "a `var`"
		}
		what := "a value"
		if from := gaveIt(v, q); from != "" {
			what = "the result of " + core.ShowName(from) + ", a value"
		}
		if line != 0 {
			e.line = line // the value's own, where the statement's is of what is around it
		}
		e.refuse("%s holds %s of a relevant type (spec/errors.md §7), and on some path nothing reads %s before it is written again or its block ends: "+
			"use it first, or discard it with ignore(…)", at, what, at)
	}
}

// PlantHeldUnasked asks nothing of what a `var` holds, as before (TestAFailureHeldIsUsed).
var PlantHeldUnasked bool

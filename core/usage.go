package core

import (
	"maps"
	"strconv"
	"strings"
)

// 𝒰, USAGE — docs/spec/abstract.md §8.1, on the trees.
//
// The usage of a name in a tree is the set of counts of its uses over the tree's
// paths, abstracted by its convex hull (an exact interval abstraction, Cousot and
// Cousot 1977). Sequence adds; an additive eliminator — `if`, `case`, the arms of
// `try` and `expect`, a loop's clauses — joins its branches; and ∅ is the path
// that never reaches the end of the name's scope: `abandon`, whose value is in 0,
// and the back edge of a loop the name is bound outside. ∅ absorbs a sum and is
// the unit of a join.
//
// A RELEVANT name is used on every path that ends normally: its usage is ∅, or
// its least count is at least 1 (ADR 0043). This file computes that predicate on
// trees, the specification of what the evaluator's relevance check computes on its
// own syntax (eval's everyPath, refined by the arms staging proves dead); eval's
// TestTheEvaluatorsRelevanceIsUsages holds the walk to it on every parameter of the
// corpus: 𝒰's "used" is the walk's, and the walk says no more than 𝒰 where nothing
// is handed on (hamza, 2026-12-06: 𝒰 kept as the evaluator's oracle).
//
// HANDING ON. A name passed bare to a definition, or to a λ written in place, is
// used as that parameter is used in the receiver's body: usage inference
// (errors.md §7.2). A compound argument is evaluated, so the uses inside it
// count whatever the receiver does with its value.

// Usage is an interval of counts, or ∅ (Ended).
type Usage struct {
	Lo, Hi int // Hi < 0 is unbounded
	Ended  bool
}

var (
	unused = Usage{}
	once   = Usage{Lo: 1, Hi: 1}
	ended  = Usage{Ended: true}
)

// Plus is sequence: uses add, and a path that has ended stays ended.
func (a Usage) Plus(b Usage) Usage {
	if a.Ended || b.Ended {
		return ended
	}
	hi := a.Hi + b.Hi
	if a.Hi < 0 || b.Hi < 0 {
		hi = -1
	}
	return Usage{Lo: a.Lo + b.Lo, Hi: hi}
}

// Join is a choice between paths: the hull of both, an ended path adding none.
func (a Usage) Join(b Usage) Usage {
	switch {
	case a.Ended:
		return b
	case b.Ended:
		return a
	}
	u := Usage{Lo: min(a.Lo, b.Lo), Hi: max(a.Hi, b.Hi)}
	if a.Hi < 0 || b.Hi < 0 {
		u.Hi = -1
	}
	return u
}

// Relevant reports whether a usage meets relevance: used on every path that
// ends normally.
func (a Usage) Relevant() bool { return a.Ended || a.Lo >= 1 }

// UsageEnv holds the definitions a name may be handed to, by the name a tree
// calls them by.
type UsageEnv struct {
	Defs     map[string]*Lam
	consumed map[string]Usage
	open     map[string]bool // those being worked out, true once one of them is asked for
}

// PlantTagReadAsDefinition reads a tag applied as the definition of its spelling (TestATagIsNoDefinitionsCall).
var PlantTagReadAsDefinition bool

// ParamUsage is the usage of a definition's parameter j in its body: what
// handing it a value does with the value.
func (u *UsageEnv) ParamUsage(name string, j int) Usage {
	key := name + "/" + strconv.Itoa(j)
	if v, ok := u.consumed[key]; ok {
		if _, on := u.open[key]; on {
			u.open[key] = true
		}
		return v
	}
	if u.consumed == nil {
		u.consumed, u.open = map[string]Usage{}, map[string]bool{}
	}
	// A DEFINITION THAT NAMES ITSELF (ADR 0289) is the least fixed point, from ∅, no path yet: what a call of itself adds is what the paths found so far say. The hull's upper end may rise at
	// each round, so it is given up after three.
	l := u.Defs[name]
	u.consumed[key], u.open[key] = ended, false
	defer delete(u.open, key)
	for round := 0; ; round++ {
		was := maps.Clone(u.consumed)
		v := u.Of(l.Params[j], l.Body, false)
		for _, b := range l.Borrows {
			if b == l.Params[j] {
				// A BORROWED PARAMETER IS HANDED BACK on every path, the λ's value
				// carrying it (ADR 0052 item 3, spec/local.md §2.1).
				v = v.Plus(once)
			}
		}
		if v = v.Join(was[key]); v == was[key] || !u.open[key] { // the last found, or one that names itself nowhere
			u.consumed[key] = v
			return v
		}
		if round >= 3 {
			v.Hi = -1
		}
		u.consumed = was // what it was found under is asked again
		u.consumed[key] = v
	}
}

// Of is 𝒰ₓ(t). outer is set once the walk has entered the body of a loop that x
// is bound outside, where a back edge ends x's path (ADR 0015, abstract.md §8.1).
func (u *UsageEnv) Of(x string, t Tail, outer bool) Usage {
	switch t := t.(type) {
	case *Var:
		// a projection x.l reads x (ADR 0128 item 3): a use of it, as x is
		if t.Name == x || strings.HasPrefix(t.Name, x+".") {
			return once
		}
		return unused
	case *Lit, *EmptyList:
		return unused
	case *Lam:
		if binds(t.Params, x) {
			return unused
		}
		return u.Of(x, t.Body, outer)
	case *Apply:
		return u.apply(x, t, outer)
	case *Index:
		return u.Of(x, t.Table, outer).Plus(u.Of(x, t.At, outer))
	case *Let:
		return u.let(x, t.Binds, t.Body, outer)
	case *TLet:
		return u.let(x, t.Binds, t.Body, outer)
	case *TLocal:
		sum := unused
		for _, b := range t.Binds {
			sum = sum.Plus(u.Of(x, b.Init, outer))
			if b.Name == x {
				return sum
			}
		}
		return sum.Plus(u.Of(x, t.Body, outer))
	case *Seq:
		return u.seq(x, t.Xs[:len(t.Xs)-1], t.Xs[len(t.Xs)-1], outer)
	case *TSeq:
		return u.seq(x, t.Xs, t.Last, outer)
	case *If:
		return u.Of(x, t.C, outer).Plus(u.Of(x, t.A, outer).Join(u.Of(x, t.B, outer)))
	case *TIf:
		return u.Of(x, t.C, outer).Plus(u.Of(x, t.A, outer).Join(u.Of(x, t.B, outer)))
	case *And: // (and a b …) = (if a (and b …) false)
		return u.chain(x, t.Xs, outer, false)
	case *Or: // (or a b …) = (if a true (or b …))
		return u.chain(x, t.Xs, outer, true)
	case *Not:
		return u.Of(x, t.X, outer)
	case *Cond:
		return u.cond(x, t.Arms, outer)
	case *Case:
		pats, bodies := make([]Expr, len(t.Arms)), make([]Tail, len(t.Arms))
		for i, a := range t.Arms {
			pats[i], bodies[i] = a.Pat, a.Body
		}
		return u.Of(x, t.Scrut, outer).Plus(u.arms(x, pats, bodies, outer))
	case *TCase:
		// The eliminator's arms are additive, as a Case's are, and each a tail.
		pats, bodies := make([]Expr, len(t.Arms)), make([]Tail, len(t.Arms))
		for i, a := range t.Arms {
			pats[i], bodies[i] = a.Pat, a.Body
		}
		return u.Of(x, t.Scrut, outer).Plus(u.arms(x, pats, bodies, outer))
	case *Monad:
		return u.monad(x, t.Form, t.Items, t.Body, outer)
	case *TMonad:
		return u.monad(x, t.Form, t.Items, t.Body, outer)
	case *Loop:
		return u.loop(x, t, outer)
	case *Local:
		sum := unused
		for _, b := range t.Binds {
			sum = sum.Plus(u.Of(x, b.Init, outer))
			if b.Name == x {
				return sum
			}
		}
		return sum.Plus(u.Of(x, t.Body, outer))
	case *BuildMap:
		sum := unused
		for i, c := range t.Caps {
			sum = sum.Plus(u.Of(x, c, outer))
			if t.Names[i] == x {
				return sum
			}
		}
		return sum.Plus(u.Of(x, t.Body, outer))
	case *The:
		return u.Of(x, t.Set, outer).Plus(u.Of(x, t.E, outer))
	case *Again:
		if outer {
			return ended
		}
		return u.sum(x, t.Args, outer)
	case *Write:
		// Every value, then each place's indices: the order D evaluates them;
		// an element write uses its place's current version, p := set(p, i, v).
		s := u.sum(x, t.Values, outer)
		for _, p := range t.Places {
			s = s.Plus(u.sum(x, p.At, outer))
			if p.Name == x && len(p.At)+len(p.Path) > 0 {
				s = s.Plus(once)
			}
		}
		return s
	}
	return unused
}

func (u *UsageEnv) sum(x string, es []Expr, outer bool) Usage {
	s := unused
	for _, e := range es {
		s = s.Plus(u.Of(x, e, outer))
	}
	return s
}

// apply is an application: abandon ends the path; a definition or a λ written
// in place, with its arity, receives a bare x as its parameter is used; and any
// other application, of a host or of a computed function, is strict in all it
// contains, so passing x to it is a use.
func (u *UsageEnv) apply(x string, t *Apply, outer bool) Usage {
	if v, ok := t.Fn.(*Var); ok && v.Name == "abandon" {
		return u.sum(x, t.Args, outer).Plus(ended)
	}
	var recv func(j int) Usage
	switch f := t.Fn.(type) {
	case *Lam:
		if len(f.Params) == len(t.Args) {
			recv = func(j int) Usage { return u.Of(f.Params[j], f.Body, false) }
		}
	case *Var:
		// A TAG IS NO DEFINITION (ADR 0159: no binder binds one): `'call(r)` is a constructor applied, strict in r, whatever
		// definition shares its spelling. Read as the definition `fn call(r) { array { 'call(r) } }`, the parameter's usage
		// asked for itself and the walk never ended (the JSON grammar's combinators, payloadsets-2026-12-18), and elsewhere a
		// tag took a definition's usage. PlantTagReadAsDefinition reads it so.
		if l, ok := u.Defs[f.Name]; ok && f.Name != x && len(l.Params) == len(t.Args) && (!f.Tag || PlantTagReadAsDefinition) {
			recv = func(j int) Usage { return u.ParamUsage(f.Name, j) }
		}
	}
	if recv == nil {
		return u.Of(x, t.Fn, outer).Plus(u.sum(x, t.Args, outer))
	}
	s := unused
	for j, a := range t.Args {
		if v, ok := a.(*Var); ok && v.Name == x {
			s = s.Plus(recv(j))
			continue
		}
		s = s.Plus(u.Of(x, a, outer))
	}
	if l, ok := t.Fn.(*Lam); ok && !binds(l.Params, x) {
		s = s.Plus(u.Of(x, l.Body, outer)) // a λ written in place sees x itself
	}
	return s
}

// let binds in sequence: each value is evaluated, a bare x handed to its binder
// is used as the binder is, and a binder named x ends x's scope.
func (u *UsageEnv) let(x string, binds []LetBind, body Tail, outer bool) Usage {
	if len(binds) == 0 {
		return u.Of(x, body, outer)
	}
	b, rest := binds[0], binds[1:]
	var s Usage
	if v, ok := b.Value.(*Var); ok && v.Name == x {
		switch p := b.Pat.(type) {
		case *PVar:
			s = u.let(p.Name, rest, body, outer) // handed to the binder
		case *PWild:
			s = unused // handed to `_`, which binds nothing: dropped
		default:
			s = once // a tuple pattern takes it apart where it stands: a use
		}
	} else {
		s = u.Of(x, b.Value, outer)
	}
	if patNames(b.Pat, x) {
		return s
	}
	return s.Plus(u.let(x, rest, body, outer))
}

func (u *UsageEnv) seq(x string, pre []Expr, last Tail, outer bool) Usage {
	return u.sum(x, pre, outer).Plus(u.Of(x, last, outer))
}

// chain is `and` (on false) or `or` (on true): the first operand is evaluated,
// then either the rest or nothing.
func (u *UsageEnv) chain(x string, xs []Expr, outer, or bool) Usage {
	if len(xs) == 0 {
		return unused
	}
	if len(xs) == 1 {
		return u.Of(x, xs[0], outer)
	}
	return u.Of(x, xs[0], outer).Plus(u.chain(x, xs[1:], outer, or).Join(unused))
}

func (u *UsageEnv) cond(x string, arms []CondArm, outer bool) Usage {
	if len(arms) == 1 || arms[0].Guard == nil {
		return u.Of(x, arms[0].Body, outer)
	}
	return u.Of(x, arms[0].Guard, outer).Plus(u.Of(x, arms[0].Body, outer).Join(u.cond(x, arms[1:], outer)))
}

// monad is `try` and `expect`: the value is evaluated, then either the success
// arm, with its pattern's binder, or a failure arm: `try`'s returns the failure
// and uses nothing, `expect`'s crashes, a path that ends.
func (u *UsageEnv) monad(x, form string, items []Expr, body Tail, outer bool) Usage {
	if len(items) < 2 {
		return u.sum(x, items, outer).Plus(u.Of(x, body, outer))
	}
	v := u.Of(x, items[1], outer)
	ok := unused
	if !patBinds(items[0], x) {
		ok = u.Of(x, body, outer)
	}
	fail := unused
	if form == "expect" {
		fail = ended
	}
	return v.Plus(ok.Join(fail))
}

// loop is ADR 0015's: the initial values are evaluated, then the clauses, a
// guard before its body, a loop variable named x ending x's scope; a back edge
// ends the path of a name bound outside the loop.
func (u *UsageEnv) loop(x string, t *Loop, outer bool) Usage {
	s := u.sum(x, t.Inits, outer)
	if binds(t.Vars, x) {
		return s
	}
	var walk func(i int) Usage
	walk = func(i int) Usage {
		a := t.Arms[i]
		if a.Else {
			return u.Of(x, a.Body, true)
		}
		body := unused
		if !armBinds(a, x) {
			body = u.Of(x, a.Body, true)
		}
		guard := unused
		switch {
		case a.Guard != nil:
			guard = u.Of(x, a.Guard, true)
		case a.When != nil && !armBinds(a, x):
			guard = u.Of(x, a.When, true)
		}
		return guard.Plus(body.Join(walk(i + 1)))
	}
	return s.Plus(walk(0))
}

func binds(names []string, x string) bool {
	for _, n := range names {
		if n == x {
			return true
		}
	}
	return false
}

func patNames(p Pat, x string) bool {
	switch p := p.(type) {
	case *PVar:
		return p.Name == x
	case *PTuple:
		return binds(p.Names, x)
	}
	return false
}

func armBinds(a LoopArm, x string) bool {
	for _, p := range a.Pats {
		if patNames(p, x) {
			return true
		}
	}
	return false
}

// patBinds reports whether a `case` or `try` pattern, kept as written, binds x:
// `(c x)` does.
func patBinds(p Expr, x string) bool {
	a, ok := p.(*Apply)
	if !ok {
		return false
	}
	if v, ok := a.Fn.(*Var); ok {
		switch v.Name {
		case PatIfMark:
			return patBinds(a.Args[0], x)
		case PatLitMark:
			return false
		case PatTagMark: // the tag is no binder; its payload's pattern may be
			for _, k := range a.Args[1:] {
				if v, ok := k.(*Var); ok && v.Name == x || patBinds(k, x) {
					return true
				}
			}
			return false
		case PatNameMark, PatInMark:
			w, ok := a.Args[0].(*Var)
			return ok && w.Name == x
		}
	}
	for _, k := range a.Args {
		if v, ok := k.(*Var); ok && v.Name == x {
			return true
		}
		if patBinds(k, x) {
			return true
		}
	}
	return false
}

// arms is a case's arms' usage of x. The path that takes arm i has run the guards
// above it whose patterns matched, which it may or may not have (unused ⊔ gⱼ), and
// arm i's own guard, then its body. The last arm's guard is proven and not run
// (ADR 0162). With no guard this is the join of the bodies.
func (u *UsageEnv) arms(x string, pats []Expr, bodies []Tail, outer bool) Usage {
	var out, before Usage
	for i, p := range pats {
		au, g := unused, unused
		if !patBinds(p, x) {
			au = u.Of(x, bodies[i], outer)
			if a, ok := p.(*Apply); ok && i < len(pats)-1 {
				if v, ok := a.Fn.(*Var); ok && v.Name == PatIfMark {
					g = u.Of(x, a.Args[1], outer)
				}
			}
		}
		path := before.Plus(g).Plus(au)
		if i == 0 {
			out = path
		} else {
			out = out.Join(path)
		}
		before = before.Plus(unused.Join(g))
	}
	return out
}

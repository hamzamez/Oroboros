package core

// A CALL OF A FUNCTION NOT YET KNOWN HAS THE EFFECT IT WILL HAVE (the book's finding 235).
//
// β's side condition (ADR 0010) asks whether an argument does anything, and (x a), x a variable, was a value: for a table it is, x(a) a read.
// For a function it is a call, whose effect is its body's, the arrow's latent effect (Lucassen and Gifford 1988), known when the function is. A
// definition's body is normalized before its λ is put in it, so `rep(f) { f(1); f(2); 6 }` dropped both calls and answered 6.
//
// What a variable may hold is decided on the whole program, the least solution of what flows where (0-CFA, Shivers 1991): each λ is a value, a
// parameter holds what its calls give it, a call's value is what the bodies of the λs its head holds answer; and whether a λ does anything is
// the least solution beside it. A call (x a…) of a variable that may hold a λ that does something is ((#fn x) a…), impure while x is
// a variable, so β binds it where it is written and neither drops, copies nor moves it, and (v a…) as soon as x is v. A program whose
// unknown functions do nothing is as it was.

// FnCallName marks the head of a call of a variable whose function may do something, and that variable handed on.
const FnCallName = "#fn"

// PlantLatentUnread calls a function not yet known pure, as before: `rep(fn(w) { io.print_int(w) })` prints
// nothing (TestACallOfAnUnknownFunctionIsMade).
var PlantLatentUnread bool

func isFnCall(op *Term) bool {
	return op.Kind == KApp && len(op.Kids) == 2 && op.Kids[0].Kind == KName && op.Kids[0].Name == FnCallName
}

func isTupleLam(t *Term) bool { return len(t.Params) == 1 && IsTupleBinder(t.Params[0]) }

type lamSet map[*Term]bool

type lamSlot struct {
	lam *Term
	i   int
}

// latent is the flow's solution so far.
type latent struct {
	e      *Env
	vals   map[lamSlot]lamSet
	res    map[*Term]lamSet
	eff    map[*Term]bool
	defs   map[string]lamSet
	change bool
}

// MarkLatent marks, in each of the program's definitions, the calls of functions not known there whose effects are
// not none. It may be asked again: what is marked stays so.
func (e *Env) MarkLatent(p *Program) {
	if PlantLatentUnread {
		return
	}
	l := &latent{e: e, vals: map[lamSlot]lamSet{}, res: map[*Term]lamSet{}, eff: map[*Term]bool{}, defs: map[string]lamSet{}}
	for {
		l.change = false
		for _, q := range p.Order {
			if d := p.Defs[q]; d != nil {
				v, _ := l.eval(d, nil, nil)
				l.defs[q] = l.into(l.defs[q], v)
			}
		}
		if !l.change {
			break
		}
	}
	any := false
	for _, x := range l.eff {
		any = any || x
	}
	if !any {
		return
	}
	for _, q := range p.Order {
		if d := p.Defs[q]; d != nil {
			p.Defs[q] = l.mark(d, nil)
		}
	}
}

// into is a with b's λs, and the solution's change if any is new.
func (l *latent) into(a, b lamSet) lamSet {
	for x := range b {
		if !a[x] {
			if a == nil {
				a = lamSet{}
			}
			a[x], l.change = true, true
		}
	}
	return a
}

func (l *latent) give(lam *Term, i int, v lamSet) {
	if i < len(lam.Params) && len(v) > 0 {
		s := lamSlot{lam, i}
		l.vals[s] = l.into(l.vals[s], v)
	}
}

// body is a λ's body, whose value and effect are the λ's when it is applied.
func (l *latent) body(f *Term, env []*Term, loop *Term) {
	v, eff := l.eval(f.Closed(), append(env[:len(env):len(env)], f), loop)
	l.res[f] = l.into(l.res[f], v)
	if eff && !l.eff[f] {
		l.eff[f], l.change = true, true
	}
}

// apply is what each λ of fs answers of args, and whether any does something.
func (l *latent) apply(fs lamSet, args []lamSet) (lamSet, bool) {
	var v lamSet
	eff := false
	for f := range fs {
		for i, a := range args {
			l.give(f, i, a)
		}
		v = union(v, l.res[f])
		eff = eff || l.eff[f] && !isTupleLam(f)
		if len(f.Params) < len(args) { // a curried call: what it answers is applied too
			for g := range l.res[f] {
				v = union(v, l.res[g])
				eff = eff || l.eff[g]
				for i, a := range args[len(f.Params):] {
					l.give(g, i, a)
				}
			}
		}
	}
	return v, eff
}

func union(a, b lamSet) lamSet {
	if len(a) == 0 {
		return b
	}
	out := lamSet{}
	for x := range a {
		out[x] = true
	}
	for x := range b {
		out[x] = true
	}
	return out
}

// eval is what t may be, and whether evaluating it does something: env the λs around it, innermost last, loop the innermost loop's.
func (l *latent) eval(t *Term, env []*Term, loop *Term) (lamSet, bool) {
	if t == nil {
		return nil, false
	}
	switch t.Kind {
	case KBound:
		if i := len(env) - 1 - t.Depth; i >= 0 && i < len(env) {
			return l.vals[lamSlot{env[i], t.Index}], false
		}
		return nil, false
	case KName:
		if d, ok := l.e.Defs[t.Name]; ok && !l.e.Prim[t.Name] {
			if d != nil && d.Kind == KFn {
				return lamSet{d: true}, false
			}
			return l.defs[t.Name], false
		}
		return nil, false
	case KFn:
		l.body(t, env, loop)
		return lamSet{t: true}, false
	case KApp:
	default:
		return nil, false
	}
	op, args := t.Kids[0], t.Kids[1:]
	if isFnCall(t) {
		return l.eval(args[0], env, loop)
	}
	if isFnCall(op) {
		op = op.Kids[1]
	}
	vals := func(ts []*Term) ([]lamSet, bool) {
		out, eff := make([]lamSet, len(ts)), false
		for i, a := range ts {
			v, e := l.eval(a, env, loop)
			out[i], eff = v, eff || e
		}
		return out, eff
	}
	if op.Kind == KName {
		switch {
		case op.Name == "again":
			vs, eff := vals(args)
			if loop != nil {
				for i, v := range vs {
					l.give(loop, i, v)
				}
			}
			return nil, eff
		case op.Name == "loop" && len(args) > 0 && args[0].Kind == KFn:
			vs, eff := vals(args[1:])
			for i, v := range vs {
				l.give(args[0], i, v)
			}
			l.body(args[0], env, args[0])
			return l.res[args[0]], eff || l.eff[args[0]]
		case op.Name == RequireWhereName && len(args) == 3:
			return l.eval(args[2], env, loop)
		case op.Name == RequireName && len(args) == 4, op.Name == ClaimName && len(args) >= 3:
			return l.eval(args[len(args)-1], env, loop)
		case op.Name == AscribeName && len(args) == 2:
			return l.eval(args[1], env, loop)
		case op.Name == GetName || op.Name == RecName || op.Name == WithName || op.Name == ElimName || op.Name == PhiName || op.Name == "if":
			vs, eff := vals(args)
			var v lamSet
			for _, x := range vs {
				v = union(v, x)
			}
			return v, eff
		case l.e.Prim[op.Name] || l.e.Defs[op.Name] == nil:
			// a host's, or the language's: a λ it is given it may apply
			vs, eff := vals(args)
			var v lamSet
			for _, x := range vs {
				for f := range x {
					v = union(v, l.res[f])
					eff = eff || l.eff[f]
				}
			}
			if op.Name == "let" && len(args) == 2 {
				for f := range vs[1] {
					l.give(f, 0, vs[0])
				}
			}
			return v, eff || l.e.Prim[op.Name] && !l.e.Pure[op.Name]
		}
	}
	fs, e1 := l.eval(op, env, loop)
	vs, e2 := vals(args)
	v, e3 := l.apply(fs, vs)
	// what takes a product or a sum apart runs, and so does a host's answer's
	taken := len(fs) == 0
	for f := range fs {
		taken = taken || isTupleLam(f)
	}
	for _, a := range args {
		e3 = e3 || taken && a.Kind == KFn && l.eff[a] && !isTupleLam(a)
	}
	return v, e1 || e2 || e3
}

// does is whether a variable may hold a λ that does something.
func (l *latent) does(fs lamSet) bool {
	for f := range fs {
		if l.eff[f] && !isTupleLam(f) {
			return true
		}
	}
	return false
}

// mark is t with each call of a variable that may do something marked, and each such variable handed on.
func (l *latent) mark(t *Term, env []*Term) *Term {
	if t == nil || len(t.Kids) == 0 || isFnCall(t) {
		return t
	}
	if t.Kind == KFn {
		return &Term{Kind: KFn, Params: t.Params, Kids: []*Term{l.mark(t.Closed(), append(env[:len(env):len(env)], t))}}
	}
	op := t.Kids[0]
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = l.mark(k, env)
	}
	if isFnCall(op) {
		return &Term{Kind: t.Kind, Kids: kids, Tag: t.Tag}
	}
	// a product's own continuation, in its λ: its components are its arguments
	if i := len(env) - 1 - op.Depth; op.Kind == KBound && i >= 0 && isTupleLam(env[i]) {
		return &Term{Kind: t.Kind, Kids: kids, Tag: t.Tag}
	}
	fs, _ := l.eval(op, env, nil)
	if (op.Kind == KBound || isRecForm(op, GetName, 2)) && l.does(fs) {
		kids[0] = App(Name(FnCallName), kids[0])
	}
	// handed to a definition, or to a function not known
	if op.Kind == KName && l.e.Defs[op.Name] != nil && !l.e.Prim[op.Name] || op.Kind == KBound && len(fs) > 0 {
		for i, a := range t.Kids[1:] {
			if a.Kind == KBound {
				if v, _ := l.eval(a, env, nil); l.does(v) {
					kids[1+i] = App(Name(FnCallName), a)
				}
			}
		}
	}
	return &Term{Kind: t.Kind, Kids: kids, Tag: t.Tag}
}

// fnCall is ((#fn x) a…): (x a…) where x is no variable, and itself, its arguments normal, where it is one; and (#fn x) alone, a
// variable handed on, likewise.
//
//go:noinline
func (e *Env) fnCall(op *Term, args []*Term, fuel *int) (*Term, error) {
	if op.Kind == KName {
		x, err := normalize(args[0], e, fuel)
		if err != nil || !e.unknownFn(x) || isFnCall(x) {
			return x, err
		}
		return App(op, x), nil
	}
	x := op.Kids[1]
	if !e.unknownFn(x) {
		return normalize(&Term{Kind: KApp, Kids: append([]*Term{x}, args...)}, e, fuel)
	}
	kids := []*Term{op}
	for _, a := range args {
		n, err := normalize(a, e, fuel)
		if err != nil {
			return nil, err
		}
		kids = append(kids, n)
	}
	return &Term{Kind: KApp, Kids: kids}, nil
}

// unknownFn is whether x is a variable, or a variable's component, whose function is not known yet.
func (e *Env) unknownFn(x *Term) bool {
	return x.Kind == KBound || x.Kind == KName && e.outer(x, 0) || isRecForm(x, GetName, 2) || isFnCall(x)
}

// runName opens a λ whose purity is asked: what it is given is asked of where it is given, so a call of its own parameter is as pure as
// that (an effect-polymorphic arrow: the latent effect is the argument's).
const runName = "#run"

func openRun(f *Term) *Term {
	names := make([]*Term, len(f.Params))
	for i := range names {
		names[i] = Name(runName)
	}
	return f.OpenWith(names)
}

// latentArg is whether a, given to what op runs, is a function whose call does something: a definition's or a host's name, or one not yet
// known.
func (e *Env) latentArg(op, a *Term, seen map[string]bool) bool {
	if PlantLatentUnread || op.Kind == KName && op.Name == FnCallName {
		return false
	}
	switch {
	case isFnCall(a):
		return e.unknownFn(a.Kids[1])
	case a.Kind == KName && e.Prim[a.Name]:
		return !e.Pure[a.Name]
	case a.Kind == KName:
		d := e.Defs[a.Name]
		return d != nil && d.Kind == KFn && !isTupleLam(d) && !e.pureName(a.Name, seen)
	}
	return false
}

// stripFnCalls is t as a message shows it, a marked call its variable's.
func stripFnCalls(t *Term) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	if isFnCall(t) {
		return stripFnCalls(t.Kids[1])
	}
	for i, k := range t.Kids {
		if n := stripFnCalls(k); n != k {
			c := *t
			c.Kids = append([]*Term(nil), t.Kids...)
			c.Kids[i] = n
			for j := i + 1; j < len(c.Kids); j++ {
				c.Kids[j] = stripFnCalls(c.Kids[j])
			}
			return &c
		}
	}
	return t
}

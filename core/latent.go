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

// PlantLatentUnread calls a function not yet known pure, as before: a constant `x = call(io.print_int)` is accepted, its print dropped
// (TestACallOfAnUnknownFunctionIsMade).
var PlantLatentUnread bool

func isFnCall(op *Term) bool {
	return op.Kind == KApp && len(op.Kids) == 2 && op.Kids[0].Kind == KName && op.Kids[0].Name == FnCallName
}

func isTupleLam(t *Term) bool { return len(t.Params) == 1 && IsTupleBinder(t.Params[0]) }

// unknownFn is whether x is a variable, or a variable's component, whose function is not known yet.
func (e *Env) unknownFn(x *Term) bool {
	return x.Kind == KBound || x.Kind == KName && e.outer(x, 0) || isRecForm(x, GetName, 2) || isFnCall(x)
}

// runName opens a λ whose purity is asked: what it is given is asked of where it is given, so a call of its own parameter is as pure as
// that (an effect-polymorphic arrow: the latent effect is the argument's).
//
// IT IS NO DEFINITION'S NAME. A windows build makes its entry one, `#run`, which this was too: refused, a program is compiled again on the same tables, and there a pair, `(fn (k) (k 1 "x"))`, was a call of the
// entry, so a refusal was given for a table of pairs being "a computation" and not for its reason (the book's finding 349). PlantOpenedIsTheEntry.
const runName = "#opened"

// PlantOpenedIsTheEntry opens a λ at the entry's name, as before (TestABuildIsRefusedForItsReason).
var PlantOpenedIsTheEntry bool

func openRun(f *Term) *Term {
	names, n := make([]*Term, len(f.Params)), runName
	if PlantOpenedIsTheEntry {
		n = "#run"
	}
	for i := range names {
		names[i] = Name(n)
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

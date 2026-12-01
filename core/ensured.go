package core

import (
	"fmt"
	"strings"
)

// A DEFINITION'S `ensure` IS A FACT OF ITS CALLER (Hoare's procedure rule, the book's
// finding 159). f ∈ Π(x ∈ P). {r : ψ} is decided at the definition (ADR 0072), so where a
// call's value is bound, `x = f(ā)` or `(x, y) = f(ā)`, ψ[ā/p̄, x/r] holds in what follows:
// the binding is the binding and its assertion, owed by nobody (ProvenFactDef). It is the
// header that says it, and not the body a call is inlined to, where a loop's facts may no
// longer be derivable.
//
// ψ IS OF VALUES, so it is read only where they are: an argument that is a name, a
// literal or arithmetic over them is itself; a buffer lent to the call is another value
// after it, b′ in ψ, which is what the caller's name is from there on, and what ψ says of
// b, the one before, is read by its length alone, which lending keeps.
//
// PROVEN, AND NOT MERELY STATED: a claim the logic does not read is another procedure's
// (strings' predicates, a view), and a definition over a function that is no symbol of the
// logic is decided for each instance, so neither is a fact here; every other definition of
// the program with an `ensure` is decided, or the program is refused
// (emit.CheckSignatures).
func ensuredCalls(p *Program, terms []*Term) []*Term {
	if PlantEnsureForgotten {
		return terms
	}
	facts := map[string]*Sig{}
	for q, sig := range p.Sigs {
		if d := p.Defs[q]; sig != nil && sig.Claim != nil && d != nil && d.Kind == KFn &&
			len(d.Params) == len(sig.Params) && ArithClaim(sig.Claim) && ensureReadable(sig) {
			facts[q] = sig
		}
	}
	if len(facts) == 0 {
		return terms
	}
	e := &ensurer{facts: facts}
	for _, q := range p.Order {
		if d := p.Defs[q]; d != nil {
			p.Defs[q] = e.walk(d)
		}
	}
	out := make([]*Term, len(terms))
	for i, t := range terms {
		out[i] = e.walk(t)
	}
	return out
}

// PlantEnsureForgotten leaves a call's binding without its definition's `ensure`, as
// before (TestAnEnsureIsItsCallersFact).
var PlantEnsureForgotten bool

// PlantEnsureAnyValue reads a lent parameter's value after the call as the one before it
// (TestAnEnsureIsItsCallersFact).
var PlantEnsureAnyValue bool

// PlantPrimedIsTheOld gives a primed name no value at the caller
// (TestALentBuffersEnsure).
var PlantPrimedIsTheOld bool

// ensureReadable says a header's claim is of values its caller has.
func ensureReadable(sig *Sig) bool {
	for _, pm := range sig.Params {
		switch {
		case pm.Name == "":
			return false
		case pm.Arrow != nil || pm.Type == "any" || strings.HasPrefix(pm.Type, CallbackPrefix):
			if mentionsName(sig.Claim, pm.Name) {
				return false
			}
		case PlantEnsureAnyValue:
		case IsCell(pm.Type):
			if mentionsName(sig.Claim, pm.Name) || mentionsDotted(sig.Claim, pm.Name) ||
				mentionsName(sig.Claim, pm.Name+"'") || mentionsDotted(sig.Claim, pm.Name+"'") {
				return false
			}
		case IsBuffer(pm.Type):
			if !onlyItsLength(sig.Claim, pm.Name) {
				return false
			}
		}
	}
	return true
}

// mentionsDotted says t reads a field of x, `x.l`.
func mentionsDotted(t *Term, x string) bool {
	if t.Kind == KName && strings.HasPrefix(t.Name, x+".") {
		return true
	}
	for _, k := range t.Kids {
		if mentionsDotted(k, x) {
			return true
		}
	}
	return false
}

// onlyItsLength says every occurrence of x in t is (len x).
func onlyItsLength(t *Term, x string) bool {
	if t.Kind == KName {
		return t.Name != x
	}
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == "len" &&
		t.Kids[1].Kind == KName && t.Kids[1].Name == x {
		return true
	}
	for _, k := range t.Kids {
		if !onlyItsLength(k, x) {
			return false
		}
	}
	return true
}

type ensurer struct {
	facts map[string]*Sig
	n     int
}

func (e *ensurer) walk(t *Term) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	if t.Kind == KFn {
		return e.under(t, nil)
	}
	if t.Kind == KApp && len(t.Kids) == 2 {
		h, a := t.Kids[0], t.Kids[1]
		switch {
		// ((fn (x) rest) (f ā))
		case h.Kind == KFn && len(h.Params) == 1 && e.call(a) != nil && len(e.call(a).Results) < 2:
			return App(e.under(h, func(xs []*Term) *Term { return e.fact(a, xs) }), e.walk(a))
		// ((f ā) (fn (x y) rest))
		case a.Kind == KFn && e.call(h) != nil && len(e.call(h).Results) == len(a.Params) && len(a.Params) > 1:
			return App(e.walk(h), e.under(a, func(xs []*Term) *Term { return e.fact(h, xs) }))
		}
	}
	kids := make([]*Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = e.walk(k)
		// A CALL WRITTEN AS AN ARGUMENT is its value bound where it stands, f(g(a)) = let x = g(a) in f(x)
		if i > 0 && t.Kind == KApp && e.call(k) != nil && len(e.call(k).Results) < 2 && !PlantArgumentsEnsureForgotten {
			x := []*Term{Name(EnsuredArg)}
			if c := e.fact(k, x); c != nil {
				kids[i] = App(Fn([]string{EnsuredArg}, App(Name(RequireWhereName), Str(ProvenFactDef), c, x[0])), kids[i])
			}
		}
		changed = changed || kids[i] != k
	}
	if !changed {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// PlantArgumentsEnsureForgotten leaves a call that is an argument without its definition's `ensure`
// (TestTinyRetroPadsTitle).
var PlantArgumentsEnsureForgotten bool

// under is the λ t walked, with fact's claim of its parameters, if any, assumed in its
// body. Opened at names of its own and closed again, its hints kept.
func (e *ensurer) under(t *Term, fact func([]*Term) *Term) *Term {
	names, args := make([]string, len(t.Params)), make([]*Term, len(t.Params))
	for i := range t.Params {
		e.n++
		names[i] = fmt.Sprintf("#en%d", e.n)
		args[i] = Name(names[i])
	}
	body := e.walk(t.OpenWith(args))
	if fact != nil {
		if c := fact(args); c != nil {
			body = App(Name(RequireWhereName), Str(ProvenFactDef), c, body)
		}
	}
	out := Fn(names, body)
	out.Params = t.Params
	return out
}

// call is the header of the definition t applies, if its `ensure` is a fact.
func (e *ensurer) call(t *Term) *Sig {
	if t.Kind != KApp || t.Kids[0].Kind != KName {
		return nil
	}
	sig := e.facts[t.Kids[0].Name]
	if sig == nil || len(t.Kids)-1 != len(sig.Params) {
		return nil
	}
	return sig
}

// fact is the claim of call t whose results are xs, nil where an argument it names is
// no value the caller has.
func (e *ensurer) fact(t *Term, xs []*Term) *Term {
	sig := e.call(t)
	at := map[string]*Term{}
	claim := sig.Claim
	for i, pm := range sig.Params {
		a := t.Kids[i+1]
		// LENT A SEGMENT, what is claimed of the table is claimed of it, and what is handed
		// back is the segment of the buffer after: x' is b'[lo:hi] (core/segdef.go)
		if IsBuffer(pm.Type) && isSegmentOfVar(a) && a.Kids[1].Kind == KName && !PlantPrimedIsTheOld {
			lo, hi, ok := a.Kids[2], a.Kids[3], true
			if !valueTerm(lo) || !valueTerm(hi) {
				return nil
			}
			at := a.Kids[1]
			for _, x := range []string{pm.Name, pm.Name + "'"} {
				if claim, ok = ofSegment(claim, x, at, lo, hi); !ok {
					return nil
				}
			}
			continue
		}
		if mentionsName(sig.Claim, pm.Name) || mentionsDotted(sig.Claim, pm.Name) {
			if !valueTerm(a) {
				return nil
			}
			if mentionsDotted(sig.Claim, pm.Name) && a.Kind != KName {
				return nil
			}
		}
		at[pm.Name] = a
		if IsBuffer(pm.Type) && a.Kind == KName && !PlantPrimedIsTheOld {
			at[pm.Name+"'"] = a
		}
		if mentionsName(sig.Claim, pm.Name+"'") && at[pm.Name+"'"] == nil {
			return nil // no place of the caller's whose value it is
		}
	}
	if len(xs) == 1 {
		at[ResultName] = xs[0]
	} else {
		for j, x := range xs {
			at[ResultComponent(j)] = x
		}
	}
	// AND ITS RESULTS' SETS, claims as its formula is, decided where it is (ADR 0072)
	if c := rangeClaim(sig.Result, Name(ResultName)); c != nil && len(xs) == 1 {
		claim = conj(c, claim)
	}
	for j, ty := range sig.Results {
		if c := rangeClaim(ty, Name(ResultComponent(j))); c != nil {
			claim = conj(c, claim)
		}
	}
	return substAll(claim, at)
}

// valueTerm is a name, a literal, or arithmetic over them: no evaluation is in it, so it
// is its own value wherever the names are.
func valueTerm(t *Term) bool {
	switch t.Kind {
	case KName, KInt, KBool, KDec, KStr:
		return true
	case KApp:
		if t.Kids[0].Kind != KName {
			return false
		}
		switch t.Kids[0].Name {
		case "+", "-", "*", "len":
		default:
			return false
		}
		for _, k := range t.Kids[1:] {
			if !valueTerm(k) {
				return false
			}
		}
		return true
	}
	return false
}

// ArithClaim reports a claim built only from comparisons, Boolean constants and names, and
// the connectives: one the logic decides (emit's arithClaim is this at a target's names).
func ArithClaim(t *Term) bool {
	switch t.Kind {
	case KBool:
		return true
	case KApp:
	default:
		return false
	}
	if t.Kids[0].Kind != KName {
		return false
	}
	args := t.Kids[1:]
	switch n := t.Kids[0].Name; {
	case (n == ForallName || n == ExistsName) && len(args) == 2 && args[1].Kind == KFn:
		return ArithClaim(args[1].Kids[0])
	case n == ImpliesName || n == IffName || n == "if":
		for _, a := range args {
			if !ArithClaim(a) {
				return false
			}
		}
		return true
	case len(args) == 2 && (n == "<" || n == "<=" || n == ">" || n == ">=" || n == "=" || n == "!="):
		return true
	}
	return false
}

// EnsuredArg is the binder of a call that is an argument, under its definition's `ensure`.
const EnsuredArg = "#ea"

// factsOut is a strict operation's application with each argument that is a call's value under its `ensure` bound before it,
// p(let x = g(a) in x under φ) = let x = g(a) in p(x) under φ: the commuting conversion at an argument, where what is
// evaluated before it is pure, so the order is what it was. A contract of p is then of a name that something is known of.
//
//go:noinline
func (e *Env) factsOut(out []*Term) *Term {
	t := &Term{Kind: KApp, Kids: out}
	if out[0].Kind != KName || !e.Prim[out[0].Name] || out[0].Name == "if" || out[0].Name == "let" || PlantArgumentsEnsureForgotten {
		return t
	}
	for i := 1; i < len(out); i++ {
		a := out[i]
		// A PRODUCT UNDER AN OBLIGATION: the obligation stands around the call, p(#reqw φ v) = #reqw φ p(v), and the argument is the
		// product it is, which a host's struct takes apart (a definition with a `where` that answers a record)
		if IsRequireWhere(a) && !IsProvenFact(a) && !PlantProductsMarkKept {
			in, ms := peelWheres(a)
			if _, rec := isRecValue(in); rec {
				kids := append([]*Term(nil), out...)
				kids[i] = in
				return wrapWheres(e.factsOut(kids), ms)
			}
		}
		if a.Kind == KApp && len(a.Kids) == 3 && a.Kids[0].Kind == KName && a.Kids[0].Name == "let" && a.Kids[2].Kind == KFn &&
			len(a.Kids[2].Params) == 1 && a.Kids[2].Params[0] == EnsuredArg {
			names := e.freshNames(1, append([]*Term{a}, out...)...)
			body := a.Kids[2].OpenWith([]*Term{Name(names[0])})
			kids := append([]*Term(nil), out...)
			if IsProvenFact(body) && body.Kids[3].Kind == KName && body.Kids[3].Name == names[0] {
				kids[i] = Name(names[0])
				in := e.factsOut(kids)
				return App(Name("let"), a.Kids[1], Fn(names, App(body.Kids[0], body.Kids[1], body.Kids[2], in)))
			}
		}
		if a.Kind != KFn && !e.pureTerm(a, map[string]bool{}) {
			return t
		}
	}
	return t
}

// PlantProductsMarkKept leaves an obligation's mark around a record that is an argument: a host's struct does not take it apart, and
// the program does not lower (TestTinyRetroPadsFont).
var PlantProductsMarkKept bool

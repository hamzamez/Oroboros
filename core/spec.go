package core

import (
	"strings"
)

// A SPEC WITH NO BODY IS A SYMBOL OF THE LOGIC (ADR 0145, 0200). A target declares `spec f(x ∈ S, …) (R)`, a function
// nobody computes: what a host promises of it, in a callback's claim or an `ensure`, is all that is known of it, and
// congruence. An uninterpreted symbol proves nothing about an argument but what it was given: from message(m, w, l) alone,
// message(t) follows exactly where t = (m, w, l) does, since {(m, w, l)} is a model of it. So a fact only the host can
// give is one only the host gives.
//
// IT STANDS IN A CLAIM AND NOWHERE ELSE (j.md's J7), a `where`, an `ensure` or an `assert`: what never prints is not
// computed. And not in an `invariant`: a fact of one call of a callback, kept as a loop's, would outlive the call.
//
// χ, THE CHARACTERISTIC FUNCTION, reads one in Bool: Bool ≅ {0, 1}, so `message(…)` in a claim is the linear fragment's
// message(…) == 1, the symbol's set 0..1. A refusal shows it as it was written (Unspec).

// Specs is what a target declares of the logic.
type Specs interface {
	// Spec says whether q is a spec with no body, and whether it is in Bool.
	Spec(q string) (spec, boolean bool)
}

// PlantSpecComputed lets a spec stand in a computation (TestASpecIsTheLogics).
var PlantSpecComputed bool

// SpecClaim is the claim t with each spec in Bool its equation.
func SpecClaim(t *Term, sp func(string) (bool, bool)) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "=" &&
		t.Kids[2].Kind == KInt && t.Kids[1].Kind == KApp && t.Kids[1].Kids[0].Kind == KName {
		if is, b := sp(t.Kids[1].Kids[0].Name); is && b {
			return t // an equation already
		}
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = SpecClaim(k, sp)
	}
	if t.Kind == KApp && t.Kids[0].Kind == KName {
		if is, b := sp(t.Kids[0].Name); is && b {
			return App(Name("="), &out, Int(1))
		}
	}
	return &out
}

// Unspec is SpecClaim undone, for a message.
func Unspec(t *Term, sp func(string) (bool, bool)) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "=" &&
		t.Kids[2].Kind == KInt && t.Kids[2].Int == 1 && t.Kids[1].Kind == KApp && t.Kids[1].Kids[0].Kind == KName {
		if is, b := sp(t.Kids[1].Kids[0].Name); is && b {
			return Unspec(t.Kids[1], sp)
		}
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = Unspec(k, sp)
	}
	return &out
}

// QualifySpecs is t with each bare name that is a spec of the module mod its qualified one, and each `a.f` through the
// module's import a; bound names are not specs.
func QualifySpecs(t *Term, mod string, uses map[string]string, bound map[string]bool, sp func(string) (bool, bool)) *Term {
	if t == nil {
		return nil
	}
	if t.Kind == KName {
		if bound[t.Name] {
			return t
		}
		if i := strings.LastIndex(t.Name, "."); i > 0 {
			if path, ok := uses[t.Name[:i]]; ok {
				if is, _ := sp(path + "." + t.Name[i+1:]); is {
					return Name(path + "." + t.Name[i+1:])
				}
			}
			return t
		}
		if is, _ := sp(qualify(mod, t.Name)); is && mod != "" {
			return Name(qualify(mod, t.Name))
		}
		return t
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = QualifySpecs(k, mod, uses, bound, sp)
	}
	return &out
}

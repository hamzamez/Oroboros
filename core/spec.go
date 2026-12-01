package core

import (
	"fmt"
	"sort"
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

// PlantSpecInvariant lets a spec stand in a loop's invariant.
var PlantSpecInvariant bool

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

// specClaims reads the program's claims so, and refuses a spec anywhere else.
func specClaims(p *Program, terms []*Term, th TargetTheory) error {
	s, ok := th.(Specs)
	if !ok {
		return nil
	}
	claim := func(t *Term, mod string) *Term {
		return SpecClaim(QualifySpecs(t, mod, nil, nil, s.Spec), s.Spec)
	}
	var walk func(t *Term, mod string) (*Term, error)
	walk = func(t *Term, mod string) (*Term, error) {
		if t == nil {
			return nil, nil
		}
		if t.Kind == KName {
			if is, _ := s.Spec(t.Name); is && !PlantSpecComputed {
				return nil, fmt.Errorf("%s is the logic's: a spec with no body is computed by nothing, and stands only in a "+
					"`where`, an `ensure` or an `assert` (ADR 0200)", ShowName(t.Name))
			}
			return t, nil
		}
		if len(t.Kids) == 0 {
			return t, nil
		}
		out := *t
		out.Kids = append([]*Term(nil), t.Kids...)
		for i, k := range t.Kids {
			if IsRequireWhere(t) && i == 2 && t.Kids[1].Kind == KStr {
				switch t.Kids[1].Str {
				case AssertDef:
					out.Kids[i] = claim(k, mod)
					continue
				case LoopInvariantDef:
					if n := specIn(k, mod, s); n != "" && !PlantSpecInvariant {
						return nil, fmt.Errorf("%s is the logic's, and a loop's `invariant` holds it past the call it is a fact of: "+
							"state it in the header of what reads it (ADR 0200)", ShowName(n))
					}
					out.Kids[i] = claim(k, mod)
					continue
				}
			}
			x, err := walk(k, mod)
			if err != nil {
				return nil, err
			}
			out.Kids[i] = x
		}
		return &out, nil
	}
	for _, q := range p.Order {
		x, err := walk(p.Defs[q], moduleName(q))
		if err != nil {
			return fmt.Errorf("%s: %w", ShowName(q), err)
		}
		p.Defs[q] = x
	}
	for i, t := range terms {
		x, err := walk(t, "")
		if err != nil {
			return err
		}
		terms[i] = x
	}
	var qs []string
	for q := range p.Sigs {
		qs = append(qs, q)
	}
	sort.Strings(qs)
	for _, q := range qs {
		c := p.Sigs[q] // in place: the header is this program's, and others hold it
		for _, f := range []**Term{&c.Where, &c.Written, &c.Ensures, &c.Claim} {
			if specIn(*f, moduleName(q), s) != "" {
				*f = claim(*f, moduleName(q))
			}
		}
	}
	return nil
}

func moduleName(q string) string {
	if i := strings.LastIndex(q, "."); i > 0 {
		return q[:i]
	}
	return ""
}

// specIn is a spec t names, or "".
func specIn(t *Term, mod string, s Specs) string {
	if t == nil {
		return ""
	}
	if t.Kind == KName {
		for _, n := range []string{t.Name, qualify(mod, t.Name)} {
			if is, _ := s.Spec(n); is {
				return n
			}
		}
		return ""
	}
	for _, k := range t.Kids {
		if n := specIn(k, mod, s); n != "" {
			return n
		}
	}
	return ""
}

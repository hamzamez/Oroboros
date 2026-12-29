package emit

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHAT A CALL GIVES, IT GIVES WHERE IT SUCCEEDED (ADR 0306). C answers whether it did what it was asked, and leaves what it gives in a cell:
//
//	{emp}  (h, r) = OpenProcessToken(p, a)  {r ≠ 0 ⇒ h ↦ _}
//
// so a claim of a cell, or of a part of a struct, may stand under a condition on the answer, `ensure (r != 0 ⇒ h ↦ _)`. The condition is a set of integers S, r ∈ S, a union of intervals; and a path on which r is known to be
// outside it was given nothing and owes nothing, as the path where an `Option` is 'none owes nothing (ir/taken.go).

// When is that set, as intervals of ℤ; nil is all of it.
type When [][2]int64

// Excludes says that no integer that is `rel c` is in the set.
func (w When) Excludes(known When) bool { return w != nil && len(meet(w, known)) == 0 }

// Known is what a comparison with a number tells of its other side.
func Known(rel string, c int64) (When, bool) {
	least, most := int64(math.MinInt64), int64(math.MaxInt64) // no answer of a C call lies further out
	below, above := When{}, When{}
	if c > least {
		below = When{{least, c - 1}}
	}
	if c < most {
		above = When{{c + 1, most}}
	}
	at := When{{c, c}}
	switch rel {
	case "eq", "=":
		return at, true
	case "ne", "!=":
		return append(below, above...), true
	case "lt", "<":
		return below, true
	case "le", "<=":
		return append(below, at...), true
	case "gt", ">":
		return above, true
	case "ge", ">=":
		return append(at, above...), true
	}
	return nil, false
}

// Meet is what is known of an integer that is in both.
func (w When) Meet(o When) When {
	switch {
	case w == nil:
		return o
	case o == nil:
		return w
	}
	return meet(w, o)
}

// Outside is what of w is not in o.
func (w When) Outside(o When) When {
	if o == nil {
		return When{}
	}
	return w.Meet(outside(o)) // of nil, the rest of ℤ
}

// With is what is in either.
func (w When) With(o When) When {
	if w == nil || o == nil {
		return nil
	}
	out := slices.Clone(w)
	for _, x := range o {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

func meet(a, b When) When {
	out := When{}
	for _, x := range a {
		for _, y := range b {
			if lo, hi := max(x[0], y[0]), min(x[1], y[1]); lo <= hi {
				out = append(out, [2]int64{lo, hi})
			}
		}
	}
	return out
}

// whenGiven takes a claim that stands under a condition apart, `φ ⇒ x ↦ _`: the condition's set, and the claims under it.
func (p *Prim) whenGiven(c *core.Term) (when When, claims []*core.Term, err error) {
	if c.Kind != core.KApp || len(c.Kids) != 3 || c.Kids[0].Kind != core.KName || c.Kids[0].Name != core.ImpliesName {
		return nil, []*core.Term{c}, nil
	}
	claims = conjuncts(c.Kids[2])
	if !slices.ContainsFunc(claims, func(t *core.Term) bool { _, _, ok := core.Given(t); return ok }) {
		return nil, []*core.Term{c}, nil
	}
	for _, t := range claims {
		x, _, given := core.Given(t)
		s, _, _, part := core.GivenPart(t)
		if part {
			x = s
		}
		if part && strings.HasSuffix(x, "'") {
			continue // of a struct it writes in place, which partSteps asks
		}
		if i := slices.Index(p.Names, x); !given || !slices.Contains(p.Outs, i) {
			return nil, nil, fmt.Errorf("claims `%s` under a condition: what is given where the call succeeded is what it leaves in a cell, a result beside its answer (ADR 0306)", core.ShowTerm(t))
		}
	}
	answer := core.ResultName
	for j := 1; p.Said[core.ResultComponent(j)] != ""; j++ { // beside a struct it is the last of several, after what the cells were left with
		answer = core.ResultComponent(j)
	}
	when, ok := whenSet(c.Kids[1], answer)
	if !ok {
		return nil, nil, fmt.Errorf("claims what it gives where `%s`: the condition is its answer compared with a number, `r != 0 ⇒ h ↦ _`, or several of those with && and || (ADR 0306)", core.ShowTerm(c.Kids[1]))
	}
	if len(when) == 0 {
		return nil, nil, fmt.Errorf("claims what it gives where `%s`, which is never (ADR 0306)", core.ShowTerm(c.Kids[1]))
	}
	return when, claims, nil
}

// under tells the step of a cell's claim g of the answer p's condition is of.
func (p Prim) under(g *Prim, when When) error {
	if when == nil {
		return nil
	}
	of := p.Result
	if n := len(p.Results); n > 0 { // the tables it is lent to write come first
		of = p.Results[n-1]
	}
	if !strings.HasPrefix(of, "int") {
		return fmt.Errorf("%s claims what it gives under a condition, and it answers no integer that would say so (ADR 0306)", core.ShowName(p.Name))
	}
	g.When, g.Args, g.Names = when, append(g.Args, of), append(g.Names, core.ResultName)
	return nil
}

// whenSet is the set a formula over the answer alone describes.
func whenSet(t *core.Term, answer string) (When, bool) {
	if t.Kind != core.KApp || t.Kids[0].Kind != core.KName {
		return nil, false
	}
	if len(t.Kids) == 4 && t.Kids[0].Name == "if" {
		c, ok := whenSet(t.Kids[1], answer)
		if !ok {
			return nil, false
		}
		arm := func(t *core.Term) (When, bool) {
			if t.Kind == core.KBool {
				if t.IsTrue() {
					return When{{math.MinInt64, math.MaxInt64}}, true
				}
				return When{}, true
			}
			return whenSet(t, answer)
		}
		a, ok1 := arm(t.Kids[2])
		b, ok2 := arm(t.Kids[3])
		return append(meet(c, a), meet(outside(c), b)...), ok1 && ok2
	}
	if len(t.Kids) != 3 {
		return nil, false
	}
	x, n, rel := t.Kids[1], t.Kids[2], t.Kids[0].Name
	if x.Kind != core.KName || x.Name != answer || n.Kind != core.KInt {
		return nil, false
	}
	return Known(rel, n.Int)
}

// outside is the rest of ℤ.
func outside(w When) When {
	out := When{{math.MinInt64, math.MaxInt64}}
	for _, x := range w {
		below, _ := Known("lt", x[0])
		above, _ := Known("gt", x[1])
		out = meet(out, append(below, above...))
	}
	return out
}

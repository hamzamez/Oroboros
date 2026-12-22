package eval

import (
	"github.com/hamzamez/oroboros/core"
)

// A PURE ARROW'S ARGUMENT OWES ITS PURITY (ADR 0178): a parameter whose set is `fn(u ∈ S, …) (R) pure` is a function symbol of the
// logic, its applications at equal arguments one value, so the definition's claim is proven of a function. A λ that writes a
// place it captures, or runs an effect, is no function, and the claim proven of one is false of it: max3 given a comparator
// counting its calls. The evaluator took it. What the argument does is read off its tree: an assignment to a variable bound
// outside it writes a captured place; an application of an impure primitive, or of a definition whose body has one, runs an
// effect. PlantArgPurityUnowed takes it again.

// impurity is why f is no function, or "".
func (e *ev) impurity(f Val, seen map[string]bool) string {
	switch g := f.(type) {
	case glob:
		if p, ok := e.tg.Prims.Get(g.name); ok && !p.Pure {
			return "runs an effect, " + core.ShowName(g.name)
		}
		if d := e.p.Defs[g.name]; d != nil && !seen[g.name] {
			seen[g.name] = true
			if why := e.impurity(e.global(g.name), seen); why != "" {
				return why
			}
		}
	case clo:
		why := e.bodyImpurity(g, seen)
		if why == "runs an effect" && g.def != "" {
			why += ", " + core.ShowName(g.def)
		}
		return why
	}
	return ""
}

// bodyImpurity is what a closure's body does that no function does.
func (e *ev) bodyImpurity(c clo, seen map[string]bool) (why string) {
	walkExp(c.lam.Body, 0, func(x Exp, d int) bool {
		if why != "" {
			return false
		}
		switch t := x.(type) {
		case Assign:
			if v, ok := baseVar(t.P); ok && v.D > d && c.env != nil {
				name := "a place it captures"
				if p, ok := c.env.at(v.D-d-1, v.I).(place); ok && e.placeName[p.l] != "" {
					name = core.ShowName(e.placeName[p.l])
				}
				why = "writes " + name
			}
		case App:
			// a lemma used, or a spec, is of the logic: it runs nothing (nearbits-2026-12-22; PlantLemmaImpure reads it as a value, which it is not)
			if g, ok := t.F.(Glob); ok && (e.prog.logicKind(g.Name) == "" || PlantLemmaImpure) {
				if p, ok := e.tg.Prims.Get(g.Name); ok && !p.Pure {
					why = "runs an effect"
				} else if e.p.Defs[g.Name] != nil && !seen[g.Name] {
					seen[g.Name] = true
					if c2, ok := e.global(g.Name).(clo); ok && e.bodyImpurity(c2, seen) != "" {
						why = "runs an effect"
					}
				}
			}
		}
		return true
	})
	return why
}

// baseVar is the variable a place expression names, through its components and windows.
func baseVar(x Exp) (Var, bool) {
	switch t := x.(type) {
	case Var:
		return t, true
	case Get:
		return baseVar(t.X)
	case Segment:
		return baseVar(t.B)
	}
	return Var{}, false
}

// walkExp visits x and what is under it, each with the number of scopes opened since the walk began (everyPath's frames).
func walkExp(x Exp, d int, f func(Exp, int) bool) {
	if x == nil || !f(x, d) {
		return
	}
	all := func(d int, ts ...Exp) {
		for _, t := range ts {
			walkExp(t, d, f)
		}
	}
	switch t := x.(type) {
	case Lam:
		all(d+1, t.Body)
	case Tuple:
		all(d+1, t.Xs...)
	case App:
		all(d, t.F)
		all(d, t.Args...)
	case If:
		all(d, t.C, t.A, t.B)
	case Loop:
		all(d, t.Inits...)
		all(d+1, t.Body)
	case Again:
		all(d, t.Args...)
	case Rec:
		all(d, t.Xs...)
	case Get:
		all(d, t.X)
	case With:
		all(d, t.X, t.V)
	case Cell:
		all(d, t.Init)
		all(d+1, t.Body)
	case Borrow:
		all(d, t.Xs...)
		all(d+1, t.Body)
	case Build:
		all(d, t.N)
		all(d+1, t.Body)
	case Adopt:
		all(d, t.X)
		all(d+1, t.Body)
	case Assign:
		all(d, t.P, t.X)
	case Ignore:
		all(d, t.X)
	case Require:
		all(d, t.X)
	case Where:
		all(d, t.Cond, t.Body)
	case Claim:
		all(d, t.X)
	case The:
		all(d, t.X)
	case Notation:
		all(d, t.X)
	case Round:
		all(d, t.X)
	case MapLit:
		for _, r := range t.Rows {
			all(d, r[0], r[1])
		}
	case Segment:
		all(d, t.B, t.Lo, t.Hi)
	case Spread:
		all(d, t.X)
	case Owned:
		all(d, t.X)
	}
}

// owesPurity refuses an argument that is no function at a definition's pure arrow.
func (e *ev) owesPurity(def string, i int, q core.SigParam, a Val) {
	if q.Arrow == nil || PlantArgPurityUnowed || e.logic != nil {
		return
	}
	if _, _, pure := core.ArrowParts(q.Arrow); !pure {
		return
	}
	if why := e.impurity(e.read(a), map[string]bool{}); why != "" {
		e.refuse("argument %d of %s, at its pure arrow %s, %s: a pure arrow's argument is a function, which writes no place it "+
			"captures and runs no effect (ADR 0178)", i+1, core.ShowName(def), core.ShowName(q.Name), why)
	}
}

// PlantLemmaImpure reads a lemma a function's body uses as a value of it (TestAComparatorsFunctionMayUseALemma).
var PlantLemmaImpure bool

// PlantArgPurityUnowed takes a pure arrow's argument whatever it does (TestAPureArrowsArgumentIsAFunction).
var PlantArgPurityUnowed bool

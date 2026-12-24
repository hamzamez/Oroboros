package core

import "fmt"

// A HOST DECLARATION IS A DEFINITION WITH A HOST BODY (docs/spec/abstract.md §2.6, ADR 0051): its `sig` read into that tree,
// which HostSig (D) writes back. Moved from emit (ADR 0220 step 4.4), so that J's target reader can build the tree beside the
// datum and the loader read the primitive off D's image once.

// StaticParam is one static parameter of a declaration: its name, and the set T when it ranges over T's subsets (`E ⊆ T`).
type StaticParam struct {
	Name     string
	SubsetOf string
}

// StaticParamsOf reads a declaration's head: nil for a bare name, and for `(f B…)` each B, `E` or `(E (subsets T))`.
func StaticParamsOf(head *Term) ([]StaticParam, error) {
	if head.Kind != KApp {
		return nil, nil
	}
	if len(head.Kids) < 2 || head.Kids[0].Kind != KName {
		return nil, fmt.Errorf("a declaration's head is a name, or a λ over its static parameters; got %s", head)
	}
	var out []StaticParam
	seen := map[string]bool{}
	for _, b := range head.Kids[1:] {
		var sp StaticParam
		switch {
		case b.Kind == KName:
			sp.Name = b.Name
		case b.Kind == KApp && len(b.Kids) == 2 && b.Kids[0].Kind == KName &&
			hostWord(b.Kids[1]) == "subsets" && len(b.Kids[1].Kids) == 2 && b.Kids[1].Kids[1].Kind == KName:
			sp.Name, sp.SubsetOf = b.Kids[0].Name, b.Kids[1].Kids[1].Name
		default:
			return nil, fmt.Errorf("%s: a static parameter is a name, ranging over every set, or "+
				"`E ⊆ T`, ranging over the subsets of T; got %s (spec/typevalues.md §4)",
				ShowTerm(head.Kids[0]), b)
		}
		if seen[sp.Name] {
			return nil, fmt.Errorf("%s binds %s twice", ShowTerm(head.Kids[0]), sp.Name)
		}
		seen[sp.Name] = true
		out = append(out, sp)
	}
	return out, nil
}

// hostWord is the head of `(word …)`, or a bare word itself, or "".
func hostWord(t *Term) string {
	switch {
	case t.Kind == KName:
		return t.Name
	case t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName:
		return t.Kids[0].Name
	}
	return ""
}

// HostDefOf reads one host declaration's `sig` into its tree (abstract.md §2.6, ADR 0051): name its name, names its parameters'
// names ("" for a positional one) and nargs their count, static its static parameters, variadic whether its last parameter
// is the list. The loader's reading of the same datum gives them (emit's hostDef), and so can J's target reader, which builds
// the datum: one reading of a declaration into its tree.
func HostDefOf(f *Term, name string, names []string, nargs int, static []StaticParam, variadic bool, path string) (*DefDecl, error) {
	var ps []*Term // the parameters as written, `none` dropped
	switch a := f.Kids[2]; {
	case a.Kind == KApp:
		for _, k := range a.Kids {
			if k.Kind != KName || k.Name != "none" {
				k, _ = ParamOf(k) // its name is in names
				ps = append(ps, k)
			}
		}
	case a.Kind == KName && a.Name != "none":
		ps = []*Term{a}
	}
	if len(ps) != nargs {
		return nil, fmt.Errorf("%s: sig %s: %d parameters read as %d", path, name, len(ps), nargs)
	}
	var h HostBody
	var c Claim
	for _, k := range f.Kids[4:] {
		switch w := hostWord(k); {
		case k.Kind == KName:
			h.Markers = append(h.Markers, w)
		case w == "where" || w == "ensures":
			e, err := TermTree(k.Kids[1])
			if err != nil {
				return nil, fmt.Errorf("%s: sig %s: %w", path, name, err)
			}
			// A TREE HAS ONE PRECONDITION AND ONE POSTCONDITION: a datum with two is the image of no tree, refused, never one
			// of the two dropped (TestARepeatedWhereOrEnsuresIsRefused; the conjunction is `&&`)
			if w == "where" {
				if c.Pre != nil {
					return nil, fmt.Errorf("%s: sig %s: a second `where`: a declaration states one, the conjunction of its conditions", path, name)
				}
				c.Pre = e
			} else {
				if c.Post != nil {
					return nil, fmt.Errorf("%s: sig %s: a second `ensure`: a declaration states one, the conjunction of its conditions", path, name)
				}
				c.Post = e
			}
		case w == "over" || w == "calls-len":
			// a callback's parameters a table's elements, or its count at most a
			// table's length (ADR 0175), carried to the target loader
			var o []int
			for _, x := range k.Kids[1:] {
				if x.Kind == KInt {
					o = append(o, int(x.Int))
				}
			}
			if w == "over" {
				h.Over = append(h.Over, o)
			} else {
				h.CallsLen = append(h.CallsLen, o)
			}
		case w == "kept":
			for _, x := range k.Kids[1:] {
				if x.Kind == KInt {
					h.Kept = append(h.Kept, int(x.Int))
				}
			}
		case w == "outs":
			// a C call's out-results, cell parameters a caller omits (ADR 0131)
			for _, x := range k.Kids[1:] {
				if x.Kind == KInt {
					h.Outs = append(h.Outs, int(x.Int))
				}
			}
		case w == "inplace" && len(k.Kids) == 3 && k.Kids[1].Kind == KInt && k.Kids[2].Kind == KInt:
			h.InPlace = append(h.InPlace, [2]int{int(k.Kids[1].Int), int(k.Kids[2].Int)})
		case w == "host":
			// A C FUNCTION (ADR 0094) has no template: its `(call "F" conv)` is a
			// clause like any other, and the rest follow it.
			clauses := k.Kids[3:]
			if hostWord(k.Kids[2]) == "call" {
				h.Kind, clauses = k.Kids[1].Name, k.Kids[2:]
			} else {
				h.Kind, h.Template = k.Kids[1].Name, k.Kids[2].Str
			}
			for _, hc := range clauses {
				e, err := TermTree(hc)
				if err != nil {
					return nil, fmt.Errorf("%s: sig %s: %w", path, name, err)
				}
				h.Clauses = append(h.Clauses, e)
			}
		}
	}
	lam := &Lam{Claim: &c}
	for i, k := range ps {
		name, ty := "", k
		if len(names) == nargs && names[i] != "" {
			name, ty = names[i], k.Kids[1]
		}
		e, err := TermTree(ty)
		if err != nil {
			return nil, fmt.Errorf("%s: sig %s: %w", path, name, err)
		}
		set, mode := paramMode(e, variadic && i == len(ps)-1)
		c.Params = append(c.Params, ClaimParam{Name: name, Set: set, Mode: mode})
		if name == "" {
			name = "_"
		}
		lam.Params = append(lam.Params, name)
	}
	e, err := TermTree(f.Kids[3])
	if err != nil {
		return nil, fmt.Errorf("%s: sig %s: %w", path, name, err)
	}
	c.Result, c.ResultModes = resultModes(e)
	// STATIC PARAMETERS ARE AN OUTER λ (spec/typevalues.md §4): AsType is
	// λ(E ∈ subsets(error). λ(err ∈ error; …; host)), curried, its binders' sets
	// sets of sets. The host's λ is the one without a body (HostLam).
	var value Expr = lam
	if len(static) > 0 {
		outer := &Lam{Claim: &Claim{}, Body: lam}
		for _, sp := range static {
			var set Expr
			if sp.SubsetOf != "" {
				set = hostApplied("subsets", &Var{Name: sp.SubsetOf})
			}
			outer.Params = append(outer.Params, sp.Name)
			outer.Claim.Params = append(outer.Claim.Params, ClaimParam{Name: sp.Name, Set: set})
		}
		value = outer
	}
	return &DefDecl{Name: name, Value: value, Host: &h}, nil
}

// paramMode separates a parameter's usage from its set.
func paramMode(ty Expr, variadicList bool) (Expr, Mode) {
	switch {
	case hostFormer(ty, "buffer"):
		return hostApplied("array", hostArg(ty)), Linear
	case hostFormer(ty, "cell"):
		return hostArg(ty), InOut
	case variadicList && hostFormer(ty, "array") && hostFormer(hostArg(ty), "cell"):
		return hostApplied("array", hostArg(hostArg(ty))), InOut
	}
	return ty, NoMode
}

// resultModes separates the result binder's usage from its set: a buffer handed
// back, alone or as a component of a tuple result.
func resultModes(rt Expr) (Expr, []Mode) {
	if hostFormer(rt, "buffer") {
		return hostApplied("array", hostArg(rt)), []Mode{Linear}
	}
	t, ok := rt.(*Apply)
	if !ok || len(t.Args) == 0 {
		return rt, nil
	}
	if v, isVar := t.Fn.(*Var); !isVar || v.Name != "tuple" {
		return rt, nil
	}
	modes := make([]Mode, len(t.Args))
	comps := append([]Expr(nil), t.Args...)
	linear := false
	for i, k := range t.Args {
		if hostFormer(k, "buffer") {
			comps[i], modes[i], linear = hostApplied("array", hostArg(k)), Linear, true
		}
	}
	if !linear {
		return rt, nil
	}
	return &Apply{Fn: t.Fn, Args: comps}, modes
}

// former reports a type former applied to one argument, `(buffer V)`.
func hostFormer(t Expr, name string) bool {
	a, ok := t.(*Apply)
	if !ok || len(a.Args) != 1 {
		return false
	}
	v, ok := a.Fn.(*Var)
	return ok && v.Name == name
}

func hostArg(t Expr) Expr { return t.(*Apply).Args[0] }

func hostApplied(name string, x Expr) Expr {
	return &Apply{Fn: &Var{Name: name}, Args: []Expr{x}}
}

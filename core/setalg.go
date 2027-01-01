package core

import "math/big"

// A UNION, AN INTERSECTION OR A DIFFERENCE OF INTEGER RANGES, at a header (ADR 0061 item 1, typevalues.md §1; specj-2026-12-12). The
// finite unions of intervals of ℤ are a Boolean algebra, and each has one normal form, its maximal intervals in order. So a set written
// with ∪, ∩ and ∖ over ranges is
//
//	one interval:   that range, `0..9 ∩ 5..29` = 5..9
//	several:        the separation { n ∈ hull : l₁ ≤ n ≤ h₁ ∨ … }, which a header states as its set and its `where` (separated)
//
// and nothing new reaches what reads a header. Until then each was refused, in words that were another thing's: `0..9 ∪ 20..29` *is a
// variant*, `0..9 ∖ 5..6` *is not a parameterised variant type in scope*. Membership in such a set was a test already (member-2026-11-24).
func algebraic(e Expr) (Expr, bool) {
	if PlantSetAlgebraUnread {
		return nil, false
	}
	if op, _, _ := setOperator(e); op == "" {
		return algebraicWithin(e)
	}
	r, ok := exprRegion(e)
	if !ok {
		if PlantSetOperatorsOfRanges {
			return nil, false
		}
		base, phi, ok := formOf(e) // of any two sets of one shape (setform.go)
		if !ok {
			return nil, false
		}
		return separate(base, phi), true
	}
	if len(r) == 0 {
		return rangeExpr(emptyInterval()), true // ∅, refused where a header's set is (notAType)
	}
	if len(r) == 1 {
		return rangeExpr(r[0]), true
	}
	const n = "#n"
	x := &Var{Name: n}
	var arms []Expr
	for _, p := range r {
		var both []Expr
		if p.lo != nil {
			both = append(both, &Apply{Fn: &Var{Name: "<="}, Args: []Expr{endExpr(p.lo, ""), x}})
		}
		if p.hi != nil {
			both = append(both, &Apply{Fn: &Var{Name: "<="}, Args: []Expr{x, endExpr(p.hi, "")}})
		}
		if len(both) == 1 {
			arms = append(arms, both[0])
		} else {
			arms = append(arms, &And{Xs: both})
		}
	}
	hull := interval{r[0].lo, r[len(r)-1].hi}
	return &Apply{Fn: &Var{Name: SepName}, Args: []Expr{x, rangeExpr(hull), &Or{Xs: arms}}}, true
}

// PlantSetAlgebraUnread leaves a set of the algebra to the readers that take it for a variant, as before (TestAUnionOfRangesIsASet).
var PlantSetAlgebraUnread bool

// PlantSetOperatorsOfRanges leaves ∪, ∩ and ∖ of any sets but ranges unread, as before (TestTheOperatorsOnSetsAreMembership).
var PlantSetOperatorsOfRanges bool

// emptyInterval is ∅ as a range whose ends are the wrong way round.
func emptyInterval() interval { return interval{big.NewInt(1), big.NewInt(0)} }

// exprRegion is a set expression over integer ranges as its maximal intervals, ok false for any other set.
func exprRegion(e Expr) (region, bool) {
	switch e := e.(type) {
	case *Var:
		return allInts(), e.Name == "int"
	case *Apply:
		v, ok := e.Fn.(*Var)
		if !ok || len(e.Args) != 2 {
			return nil, false
		}
		if v.Name == "int" {
			lo, ok1 := exprEnd(e.Args[0])
			hi, ok2 := exprEnd(e.Args[1])
			if !ok1 || !ok2 {
				return nil, false
			}
			if lo != nil && hi != nil && lo.Cmp(hi) > 0 {
				return region{}, true
			}
			return region{{lo, hi}}, true
		}
		a, ok1 := exprRegion(e.Args[0])
		b, ok2 := exprRegion(e.Args[1])
		if !ok1 || !ok2 {
			return nil, false
		}
		switch v.Name {
		case "∪":
			return a.union(b), true
		case "∩":
			return a.meet(b), true
		case "∖":
			return a.meet(b.complement()), true
		}
	}
	return nil, false
}

// exprEnd is a range's closed end, nil where it is infinite.
func exprEnd(e Expr) (*big.Int, bool) {
	if v, ok := e.(*Var); ok && (v.Name == "+inf" || v.Name == "-inf") {
		return nil, true
	}
	if !literalEnd(e) {
		return nil, false
	}
	var term func(e Expr) *Term
	term = func(e Expr) *Term {
		switch e := e.(type) {
		case *Lit:
			return e.T
		case *Apply:
			kids := []*Term{Name(e.Fn.(*Var).Name)}
			for _, a := range e.Args {
				kids = append(kids, term(a))
			}
			return &Term{Kind: KApp, Kids: kids}
		}
		return Name("?")
	}
	return EvalEndpoint(term(e))
}

// meet is the intersection of two regions.
func (r region) meet(s region) region {
	var out region
	for _, a := range r {
		for _, b := range s {
			p := a
			if p.lo == nil || b.lo != nil && b.lo.Cmp(p.lo) > 0 {
				p.lo = b.lo
			}
			if p.hi == nil || b.hi != nil && b.hi.Cmp(p.hi) < 0 {
				p.hi = b.hi
			}
			if p.lo == nil || p.hi == nil || p.lo.Cmp(p.hi) <= 0 {
				out = append(out, p)
			}
		}
	}
	return region{}.union(out)
}

// complement is ℤ ∖ r, r its maximal intervals in order.
func (r region) complement() region {
	out := region{}
	var lo *big.Int // the next piece's low end, nil for −∞
	one := big.NewInt(1)
	for _, p := range r {
		if p.lo != nil {
			out = append(out, interval{lo, new(big.Int).Sub(p.lo, one)})
		}
		if p.hi == nil {
			return out
		}
		lo = new(big.Int).Add(p.hi, one)
	}
	return append(out, interval{lo, nil})
}

func rangeExpr(p interval) Expr {
	return &Apply{Fn: &Var{Name: "int", Made: true}, Args: []Expr{endExpr(p.lo, "-inf"), endExpr(p.hi, "+inf")}}
}

func endExpr(n *big.Int, infinite string) Expr {
	switch {
	case n == nil:
		return &Var{Name: infinite}
	case n.IsInt64():
		return &Lit{T: Int(n.Int64())}
	}
	return &Lit{T: bigLiteral(n.String())}
}

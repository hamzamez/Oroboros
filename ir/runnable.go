package ir

import "github.com/hamzamez/oroboros/core"

// Unrunnable is why a formula is no computation, "" where it is one: a claim that is one may be run where it stands (eval/runclaim.go).
func Unrunnable(p *Prop) string { return runnable(p, map[string]bool{}) }

func runnable(p *Prop, vars map[string]bool) string {
	if q := ElementSought(p); q != nil {
		return runnable(q, vars)
	}
	switch p.K {
	case PTrue, PFalse:
		return ""
	case PCmp:
		if why := termRunnable(p.L, vars); why != "" {
			return why
		}
		return termRunnable(p.R, vars)
	case PBool:
		return termRunnable(p.L, vars)
	case PAnd, POr, PNot:
		for _, q := range p.Subs {
			if why := runnable(q, vars); why != "" {
				return why
			}
		}
		return ""
	case PForall, PExists:
		lo, hi, rest := RangeOf(p)
		if lo == nil || hi == nil {
			return "it is of every integer, or of a set without end"
		}
		in := map[string]bool{p.X: true}
		for v := range vars {
			in[v] = true
		}
		for _, x := range []*Expr{lo, hi} {
			if why := termRunnable(x, vars); why != "" {
				return why
			}
		}
		for _, q := range append(rest, p.Subs[1]) {
			if why := runnable(q, in); why != "" {
				return why
			}
		}
		return ""
	}
	return "a claim of this form is of the logic alone"
}

func termRunnable(x *Expr, vars map[string]bool) string {
	if x == nil {
		return ""
	}
	switch x.K {
	case EConst, EArg, EVar:
		return ""
	case EAdd, ESub, EMul, EDiv, ERem, EMod, EAt:
		if why := termRunnable(x.L, vars); why != "" {
			return why
		}
		return termRunnable(x.R, vars)
	case ELen:
		return termRunnable(x.L, vars)
	case EIte:
		if why := runnable(x.Cond, vars); why != "" {
			return why
		}
		if why := termRunnable(x.L, vars); why != "" {
			return why
		}
		return termRunnable(x.R, vars)
	}
	return "it speaks of " + core.ShowName(x.X) + ", a function of the logic"
}

// ElementSought is x ∈ elems(t) as it is computed, ∃ k ∈ 0..len(t) - 1 : t[k] = x; nil where p is another claim.
func ElementSought(p *Prop) *Prop {
	if p.K != PCmp || p.Rel != "eq" || p.L.K != ESym || p.L.X != core.ElemsName || len(p.L.Args) != 2 && len(p.L.Args) != 4 {
		return nil
	}
	t, x, k := p.L.Args[0], p.L.Args[len(p.L.Args)-1], &Expr{K: EVar, X: "#sought"}
	lo, hi := Const(0), &Expr{K: ELen, L: t}
	if len(p.L.Args) == 4 { // of a segment's, t[lo:hi]
		lo, hi = p.L.Args[1], p.L.Args[2]
	}
	return &Prop{K: PExists, X: k.X, Subs: []*Prop{
		All(Cmp("le", lo, k), Cmp("lt", k, hi)),
		Cmp("eq", &Expr{K: EAt, L: t, R: k}, x)}}
}

// RangeOf is the range a quantifier's variable is in, lo..hi, and what else its set says of it; nil where an end is not said.
func RangeOf(p *Prop) (lo, hi *Expr, rest []*Prop) {
	var of func(d *Prop)
	of = func(d *Prop) {
		if d.K == PAnd {
			for _, q := range d.Subs {
				of(q)
			}
			return
		}
		if d.K == PTrue {
			return
		}
		if d.K == PCmp {
			l, r, rel := d.L, d.R, d.Rel
			if r.K == EVar && r.X == p.X && !l.Mentions(p.X) { // the variable on the left
				l, r, rel = r, l, map[string]string{"lt": "gt", "le": "ge", "gt": "lt", "ge": "le"}[rel]
			}
			if l.K == EVar && l.X == p.X && !r.Mentions(p.X) {
				switch {
				case rel == "ge" && lo == nil:
					lo = r
					return
				case rel == "gt" && lo == nil:
					lo = Binary(EAdd, r, Const(1))
					return
				case rel == "le" && hi == nil:
					hi = r
					return
				case rel == "lt" && hi == nil:
					hi = Binary(ESub, r, Const(1))
					return
				}
			}
		}
		rest = append(rest, d)
	}
	of(p.Subs[0])
	return lo, hi, rest
}

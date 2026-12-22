package plan

import "github.com/hamzamez/oroboros/ir"

// LoopVarsIn are the loops' variables of f that region r uses and does not bind.
func LoopVarsIn(f *ir.Func, pl *Plan, r *ir.Region) []ir.V {
	vars := map[ir.V]bool{}
	f.Walk(func(x *ir.Region) {
		for i := range x.Stmts {
			if s := &x.Stmts[i]; s.Op == ir.OLoop && len(s.Sub) == 1 {
				for _, v := range s.Sub[0].Params {
					vars[pl.Res(v)] = true
				}
			}
		}
	})
	var out []ir.V
	for _, v := range Captured(pl, r) {
		if vars[v] {
			out = append(out, v)
		}
	}
	return out
}

// Captured are the values r uses and does not bind, a statement's or a parameter's, in the order it uses them.
func Captured(pl *Plan, r *ir.Region) []ir.V {
	bound := map[ir.V]bool{}
	var out []ir.V
	seen := map[ir.V]bool{}
	use := func(v ir.V) {
		if v >= 0 {
			if v = pl.Res(v); !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	var walk func(x *ir.Region)
	walk = func(x *ir.Region) {
		if x == nil {
			return
		}
		for _, v := range x.Params {
			bound[pl.Res(v)] = true
		}
		for _, pi := range x.Pis {
			if pi.Other >= 0 {
				use(pi.Other)
			}
			use(pi.Of)
		}
		for i := range x.Stmts {
			s := &x.Stmts[i]
			for _, a := range s.Args {
				use(a)
			}
			for _, v := range s.Res {
				if v >= 0 {
					bound[pl.Res(v)] = true
				}
			}
			for _, sub := range s.Sub {
				walk(sub)
			}
		}
		for _, a := range x.Args {
			use(a)
		}
		use(x.Cond)
		walk(x.Then)
		walk(x.Else)
	}
	walk(r)
	var free []ir.V
	for _, v := range out {
		if !bound[v] {
			free = append(free, v)
		}
	}
	return free
}

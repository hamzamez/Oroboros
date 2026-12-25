package plan

import "github.com/hamzamez/oroboros/ir"

// A TEXT WRITTEN IN PLACE IS ONE VARIABLE (ir/growtext.go): every version of it is one object, so a join of versions of one is a φ of one variable, which is that variable: φ(x, x) = x, and
// a loop's φ(x₀, q) = x₀ where every `continue` hands on q itself. The inner loops first, with their own variable taken for nothing known, so no conclusion rests on an assumption.

func (p *Plan) aliasGrown(r *ir.Region) {
	q, ok := p.Tg.Prims.Get("concat!")
	if !ok || len(q.Args) != 2 || r == nil {
		return
	}
	p.grown(r, q.Args[0])
}

func (p *Plan) grown(r *ir.Region, ty string) {
	if r == nil {
		return
	}
	// one answers the variable that the j-th value is at every exit by t of these regions, or -1 where there is none or more than one
	one := func(t ir.Term, j int, rs ...*ir.Region) ir.V {
		of := ir.V(-1)
		for _, r := range rs {
			for _, e := range Exits(r, t) {
				v := p.Res(e[j])
				if of >= 0 && v != of {
					return -1
				}
				of = v
			}
		}
		return of
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, sub := range s.Sub {
			p.grown(sub, ty)
		}
		switch s.Op {
		case ir.OLoop:
			for j, x := range s.Sub[0].Params {
				if p.F.Types[x] == ty && one(ir.TContinue, j, s.Sub[0]) == x {
					p.Alias[x] = s.Args[j]
				}
			}
			for j, x := range s.Res {
				if of := one(ir.TBreak, j, s.Sub[0]); of >= 0 && p.F.Types[x] == ty {
					p.Alias[x] = of
				}
			}
		case ir.OIf:
			for j, x := range s.Res {
				if of := one(ir.TYield, j, s.Sub...); of >= 0 && p.F.Types[x] == ty {
					p.Alias[x] = of
				}
			}
		}
	}
	p.grown(r.Then, ty)
	p.grown(r.Else, ty)
}

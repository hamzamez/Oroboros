package eval

import (
	"oroboros/emit"
	"oroboros/ir"
)

// prune removes what nothing reads: a statement with no effect and no reader, a φ's component, a loop's variable that only itself
// is computed of. What is needed is the least set that holds what has an effect, what is claimed and what the function answers, and
// each needed value's operands. A loop stays: one that does not end is no value.
func prune(tg *emit.Target, body *ir.Region, params []ir.V) {
	p := &pruner{tg: tg, def: map[ir.V]*ir.Stmt{}, of: map[ir.V]ir.Pi{}, pis: map[ir.V][]ir.Pi{}, owner: map[ir.V]*ir.Stmt{}, need: map[ir.V]bool{}}
	p.index(body)
	p.roots(body, true)
	for len(p.work) > 0 {
		v := p.work[len(p.work)-1]
		p.work = p.work[:len(p.work)-1]
		p.operands(v)
	}
	p.sweep(body)
}

type pruner struct {
	tg    *emit.Target
	def   map[ir.V]*ir.Stmt
	of    map[ir.V]ir.Pi    // a π's value
	pis   map[ir.V][]ir.Pi  // what is known of a value on its arms, which the decision reads whoever else does
	owner map[ir.V]*ir.Stmt // a loop's variable's loop
	need  map[ir.V]bool
	work  []ir.V
}

func (p *pruner) index(r *ir.Region) {
	for _, q := range r.Pis {
		p.of[q.V] = q
		p.pis[q.Of] = append(p.pis[q.Of], q)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			p.def[v] = s
		}
		if s.Op == ir.OLoop {
			for _, v := range s.Sub[0].Params {
				p.owner[v] = s
			}
		}
		for _, sub := range s.Sub {
			p.index(sub)
		}
	}
	if r.T == ir.TBranch {
		p.index(r.Then)
		p.index(r.Else)
	}
}

func (p *pruner) mark(v ir.V) {
	if !p.need[v] {
		p.need[v] = true
		for _, q := range p.pis[v] {
			p.mark(q.V)
		}
		p.work = append(p.work, v)
	}
}

// effect says whether a statement is done whether or not it is read.
func (p *pruner) effect(s *ir.Stmt) bool {
	switch s.Op {
	case ir.OCall:
		q, ok := p.tg.Prims[s.Name]
		return !ok || !q.Pure
	case ir.ORequire, ir.OAssume, ir.OCellSet, ir.OCellRef, ir.OCellFresh, ir.OCellGet:
		return true
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg:
		return s.Mode == ir.MTrap
	}
	return false
}

// acts says whether a region does anything.
func (p *pruner) acts(r *ir.Region) bool {
	if r.T == ir.TUnreachable {
		return true
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if p.effect(s) || s.Op == ir.OLoop {
			return true
		}
		for _, sub := range s.Sub {
			if p.acts(sub) {
				return true
			}
		}
	}
	return r.T == ir.TBranch && (p.acts(r.Then) || p.acts(r.Else))
}

// roots marks what is needed whoever reads it: outer says the region is the function's, whose exits are its answer.
func (p *pruner) roots(r *ir.Region, outer bool) {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if p.effect(s) {
			for _, a := range s.Args {
				p.mark(a)
			}
		}
		switch s.Op {
		case ir.OIf:
			if p.acts(s.Sub[0]) || p.acts(s.Sub[1]) {
				p.mark(s.Args[0])
			}
		case ir.OFn:
			// a callback's region answers its host
			p.answers(s.Sub[0])
			for _, a := range s.Args {
				p.mark(a)
			}
		}
		for _, sub := range s.Sub {
			p.roots(sub, false)
		}
		if s.Op == ir.OLoop {
			p.guards(s.Sub[0])
		}
	}
	if outer {
		p.answers(r)
	}
	if r.T == ir.TBranch {
		p.mark(r.Cond)
		p.roots(r.Then, false)
		p.roots(r.Else, false)
	}
}

func (p *pruner) answers(r *ir.Region) {
	if r.T == ir.TYield {
		for _, a := range r.Args {
			p.mark(a)
		}
	}
	if r.T == ir.TBranch {
		p.answers(r.Then)
		p.answers(r.Else)
	}
}

// guards marks what decides where a loop goes.
func (p *pruner) guards(r *ir.Region) {
	if r.T == ir.TBranch {
		p.mark(r.Cond)
		p.guards(r.Then)
		p.guards(r.Else)
	}
}

// exits are a region's edges of one kind.
func exits(r *ir.Region, t ir.Term, f func(*ir.Region)) {
	if r.T == t {
		f(r)
	}
	if r.T == ir.TBranch {
		exits(r.Then, t, f)
		exits(r.Else, t, f)
	}
}

func at(vs []ir.V, v ir.V) int {
	for i, w := range vs {
		if w == v {
			return i
		}
	}
	return -1
}

// operands marks what v is computed of.
func (p *pruner) operands(v ir.V) {
	if o, ok := p.of[v]; ok {
		p.mark(o.Of)
		p.mark(o.Other)
		return
	}
	if l := p.owner[v]; l != nil {
		j := at(l.Sub[0].Params, v)
		if j < len(l.Args) {
			p.mark(l.Args[j])
		}
		exits(l.Sub[0], ir.TContinue, func(r *ir.Region) { p.mark(r.Args[j]) })
		return
	}
	s := p.def[v]
	if s == nil {
		return
	}
	switch s.Op {
	case ir.OIf:
		p.mark(s.Args[0])
		j := at(s.Res, v)
		for _, sub := range s.Sub {
			exits(sub, ir.TYield, func(r *ir.Region) { p.mark(r.Args[j]) })
		}
	case ir.OLoop:
		j := at(s.Res, v)
		exits(s.Sub[0], ir.TBreak, func(r *ir.Region) { p.mark(r.Args[j]) })
	case ir.OTabulate:
		p.mark(s.Args[0])
		p.answers(s.Sub[0])
	default:
		for _, a := range s.Args {
			p.mark(a)
		}
	}
}

func keep(vs []ir.V, ok []bool) []ir.V {
	out := vs[:0:0]
	for i, v := range vs {
		if i < len(ok) && ok[i] {
			out = append(out, v)
		}
	}
	return out
}

func (p *pruner) needed(vs []ir.V) []bool {
	ok := make([]bool, len(vs))
	for i, v := range vs {
		ok[i] = p.need[v]
	}
	return ok
}

func (p *pruner) sweep(r *ir.Region) {
	var pis []ir.Pi
	for _, q := range r.Pis {
		if p.need[q.V] {
			pis = append(pis, q)
		}
	}
	r.Pis = pis
	var out []ir.Stmt
	for i := range r.Stmts {
		s := r.Stmts[i]
		live := p.effect(&s)
		for _, v := range s.Res {
			live = live || p.need[v]
		}
		switch s.Op {
		case ir.OIf:
			live = live || p.acts(s.Sub[0]) || p.acts(s.Sub[1])
		case ir.OLoop, ir.OFn:
			live = true
		case ir.OConst:
			// a π reads it, whose other side it is
			live = true
		}
		if !live {
			continue
		}
		switch s.Op {
		case ir.OIf:
			ok := p.needed(s.Res)
			for _, sub := range s.Sub {
				exits(sub, ir.TYield, func(r *ir.Region) { r.Args = keep(r.Args, ok) })
			}
			s.Res = keep(s.Res, ok)
		case ir.OLoop:
			ok := p.needed(s.Res)
			exits(s.Sub[0], ir.TBreak, func(r *ir.Region) { r.Args = keep(r.Args, ok) })
			s.Res = keep(s.Res, ok)
			ok = p.needed(s.Sub[0].Params)
			exits(s.Sub[0], ir.TContinue, func(r *ir.Region) { r.Args = keep(r.Args, ok) })
			s.Args = keep(s.Args, ok)
			s.Sub[0].Params = keep(s.Sub[0].Params, ok)
		}
		for _, sub := range s.Sub {
			p.sweep(sub)
		}
		out = append(out, s)
	}
	r.Stmts = out
	if r.T == ir.TBranch {
		p.sweep(r.Then)
		p.sweep(r.Else)
	}
}

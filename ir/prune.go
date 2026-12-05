package ir

import (
	"oroboros/emit"
)

// Prune removes what nothing reads: a statement with no effect and no reader, a φ's component, a loop's variable that only itself
// is computed of. What is needed is the least set that holds what has an effect, what is claimed and what the function answers, and
// each needed value's operands. A loop stays: one that does not end is no value.
func Prune(tg *emit.Target, body *Region, params []V) {
	p := &pruner{tg: tg, def: map[V]*Stmt{}, of: map[V]Pi{}, pis: map[V][]Pi{}, owner: map[V]*Stmt{}, need: map[V]bool{}}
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
	def   map[V]*Stmt
	of    map[V]Pi    // a π's value
	pis   map[V][]Pi  // what is known of a value on its arms, which the decision reads whoever else does
	owner map[V]*Stmt // a loop's variable's loop
	need  map[V]bool
	work  []V
}

func (p *pruner) index(r *Region) {
	for _, q := range r.Pis {
		p.of[q.V] = q
		p.pis[q.Of] = append(p.pis[q.Of], q)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		for _, v := range s.Res {
			p.def[v] = s
		}
		if s.Op == OLoop {
			for _, v := range s.Sub[0].Params {
				p.owner[v] = s
			}
		}
		for _, sub := range s.Sub {
			p.index(sub)
		}
	}
	if r.T == TBranch {
		p.index(r.Then)
		p.index(r.Else)
	}
}

func (p *pruner) mark(v V) {
	if !p.need[v] {
		p.need[v] = true
		for _, q := range p.pis[v] {
			p.mark(q.V)
		}
		p.work = append(p.work, v)
	}
}

// effect says whether a statement is done whether or not it is read.
func (p *pruner) effect(s *Stmt) bool {
	switch s.Op {
	case OCall:
		q, ok := p.tg.Prims[s.Name]
		if !ok || !q.Pure {
			return true
		}
		// A LATENT EFFECT IS ITS CALL'S (finding 139, ADR 0143): a pure host applying a λ that writes a cell has the λ's
		// effect, so the call stays when its answer is unread. Dropped, its λ was left used 0 times (W16), EqualFunc's count.
		// PlantLatentCallPruned drops it again.
		for _, a := range s.Args {
			if d := p.def[a]; d != nil && d.Op == OFn && len(d.Sub) == 1 && p.acts(d.Sub[0]) && !PlantLatentCallPruned {
				return true
			}
		}
		return false
	case ORequire, OAssume, OCellSet, OCellRef, OCellFresh, OCellGet:
		return true
	case OAdd, OSub, OMul, ONeg:
		return s.Mode == MTrap
	}
	return false
}

// acts says whether a region does anything.
func (p *pruner) acts(r *Region) bool {
	if r.T == TUnreachable {
		return true
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if p.effect(s) || s.Op == OLoop {
			return true
		}
		for _, sub := range s.Sub {
			if p.acts(sub) {
				return true
			}
		}
	}
	return r.T == TBranch && (p.acts(r.Then) || p.acts(r.Else))
}

// roots marks what is needed whoever reads it: outer says the region is the function's, whose exits are its answer.
func (p *pruner) roots(r *Region, outer bool) {
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if p.effect(s) {
			for _, a := range s.Args {
				p.mark(a)
			}
		}
		switch s.Op {
		case OIf:
			if p.acts(s.Sub[0]) || p.acts(s.Sub[1]) {
				p.mark(s.Args[0])
			}
		case OFn:
			// a callback's region answers its host
			p.answers(s.Sub[0])
			for _, a := range s.Args {
				p.mark(a)
			}
		}
		for _, sub := range s.Sub {
			p.roots(sub, false)
		}
		if s.Op == OLoop {
			p.guards(s.Sub[0])
		}
	}
	if outer {
		p.answers(r)
	}
	if r.T == TBranch {
		p.mark(r.Cond)
		p.roots(r.Then, false)
		p.roots(r.Else, false)
	}
}

func (p *pruner) answers(r *Region) {
	if r.T == TYield {
		for _, a := range r.Args {
			p.mark(a)
		}
	}
	if r.T == TBranch {
		p.answers(r.Then)
		p.answers(r.Else)
	}
}

// guards marks what decides where a loop goes.
func (p *pruner) guards(r *Region) {
	if r.T == TBranch {
		p.mark(r.Cond)
		p.guards(r.Then)
		p.guards(r.Else)
	}
}

// exits are a region's edges of one kind.
func exits(r *Region, t Term, f func(*Region)) {
	if r.T == t {
		f(r)
	}
	if r.T == TBranch {
		exits(r.Then, t, f)
		exits(r.Else, t, f)
	}
}

func at(vs []V, v V) int {
	for i, w := range vs {
		if w == v {
			return i
		}
	}
	return -1
}

// operands marks what v is computed of.
func (p *pruner) operands(v V) {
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
		exits(l.Sub[0], TContinue, func(r *Region) { p.mark(r.Args[j]) })
		return
	}
	s := p.def[v]
	if s == nil {
		return
	}
	switch s.Op {
	case OIf:
		p.mark(s.Args[0])
		j := at(s.Res, v)
		for _, sub := range s.Sub {
			exits(sub, TYield, func(r *Region) { p.mark(r.Args[j]) })
		}
	case OLoop:
		j := at(s.Res, v)
		exits(s.Sub[0], TBreak, func(r *Region) { p.mark(r.Args[j]) })
	case OTabulate:
		p.mark(s.Args[0])
		p.answers(s.Sub[0])
	default:
		for _, a := range s.Args {
			p.mark(a)
		}
	}
}

func keep(vs []V, ok []bool) []V {
	out := vs[:0:0]
	for i, v := range vs {
		if i < len(ok) && ok[i] {
			out = append(out, v)
		}
	}
	return out
}

func (p *pruner) needed(vs []V) []bool {
	ok := make([]bool, len(vs))
	for i, v := range vs {
		ok[i] = p.need[v]
	}
	return ok
}

func (p *pruner) sweep(r *Region) {
	var pis []Pi
	for _, q := range r.Pis {
		if p.need[q.V] {
			pis = append(pis, q)
		}
	}
	r.Pis = pis
	var out []Stmt
	for i := range r.Stmts {
		s := r.Stmts[i]
		live := p.effect(&s)
		for _, v := range s.Res {
			live = live || p.need[v]
		}
		switch s.Op {
		case OIf:
			live = live || p.acts(s.Sub[0]) || p.acts(s.Sub[1])
		case OLoop, OFn:
			live = true
		case OConst:
			// a π reads it, whose other side it is
			live = true
		}
		if !live {
			continue
		}
		switch s.Op {
		case OIf:
			ok := p.needed(s.Res)
			for _, sub := range s.Sub {
				exits(sub, TYield, func(r *Region) { r.Args = keep(r.Args, ok) })
			}
			s.Res = keep(s.Res, ok)
		case OLoop:
			ok := p.needed(s.Res)
			exits(s.Sub[0], TBreak, func(r *Region) { r.Args = keep(r.Args, ok) })
			s.Res = keep(s.Res, ok)
			ok = p.needed(s.Sub[0].Params)
			exits(s.Sub[0], TContinue, func(r *Region) { r.Args = keep(r.Args, ok) })
			s.Args = keep(s.Args, ok)
			s.Sub[0].Params = keep(s.Sub[0].Params, ok)
		}
		for _, sub := range s.Sub {
			p.sweep(sub)
		}
		out = append(out, s)
	}
	r.Stmts = out
	if r.T == TBranch {
		p.sweep(r.Then)
		p.sweep(r.Else)
	}
}

// PlantLatentCallPruned drops an unread pure call whose λ acts (TestALatentEffectKeepsTheCall).
var PlantLatentCallPruned bool

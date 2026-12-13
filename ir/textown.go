package ir

import (
	"oroboros/core"
	"oroboros/emit"
)

// A CONSTANT JOINS TEXTS MADE HERE AS A COPY (textloop-2026-12-13). On a layer where a text is a table (ADR 0117) a constant's is static data and nobody's, and a text `++` or `decimal` made
// is the function's, to be released where it dies. A join of the two, the `""` a loop begins from and what its round puts in front, or `if c { "x" } else { decimal(n) }`, is at one time
// the one and at another the other, so the release pass gave it no owner and none of them was ever freed. The monoid's identity is the cure: c ++ "" = c, and `++` makes its answer, so
// each constant that flows into such a join goes in as a copy and the join has one owner.
//
// A class is the values a text is under its renamings and joins. It is copied into only where every other source of it is a text made here: with a parameter's, an element's or a host's
// beside, the class has an owner elsewhere whatever its constants are, and the copy would buy nothing.

// PlantConstantJoinsAsItIs leaves a constant its static data at a join (TestATextBuiltInALoopIsReleased).
var PlantConstantJoinsAsItIs bool

// ownConstants copies each constant text that joins only texts made here, and says how many.
func ownConstants(tg *emit.Target, f *Func) int {
	if PlantConstantJoinsAsItIs {
		return 0
	}
	def, pi := map[V]*Stmt{}, map[V]V{}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			pi[p.V] = p.Of
		}
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
	})
	up := map[V]V{} // union-find over the joins
	var find func(v V) V
	find = func(v V) V {
		if u, ok := up[v]; ok && u != v {
			up[v] = find(u)
			return up[v]
		}
		return v
	}
	root := func(v V) V {
		for {
			if u, ok := pi[v]; ok {
				v = u
			} else if d := def[v]; d != nil && d.Op == OThe {
				v = d.Args[0]
			} else {
				return v
			}
		}
	}
	type flow struct {
		to  V
		arg *V
		at  *Region
		i   int // before statement i of at
	}
	var flows []flow
	joined := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			into := func(dst []V, args []V, at *Region, i int) {
				for j := range args {
					if j < len(dst) && isString(f.Types[dst[j]]) {
						joined[dst[j]] = true
						flows = append(flows, flow{dst[j], &args[j], at, i})
					}
				}
			}
			switch s.Op {
			case OLoop:
				body := s.Sub[0]
				into(body.Params, s.Args, r, i)
				exits(body, TContinue, func(t *Region) { into(body.Params, t.Args, t, len(t.Stmts)) })
				exits(body, TBreak, func(t *Region) { into(s.Res, t.Args, t, len(t.Stmts)) })
			case OIf:
				for _, sub := range s.Sub {
					exits(sub, TYield, func(t *Region) { into(s.Res, t.Args, t, len(t.Stmts)) })
				}
			}
		}
	})
	constant := func(v V) bool {
		d := def[v]
		return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KStr
	}
	for _, e := range flows {
		if s := root(*e.arg); joined[s] {
			up[find(s)] = find(e.to)
		}
	}
	made, foreign := map[V]bool{}, map[V]bool{}
	for _, e := range flows {
		s := root(*e.arg)
		switch d := def[s]; {
		case joined[s], constant(s):
		case d != nil && d.Op == OCall && textMakers[d.Name]:
			made[find(e.to)] = true
		default:
			foreign[find(e.to)] = true
		}
	}
	fresh := func() V {
		v := V(len(f.Types))
		f.Types = append(f.Types, "string")
		return v
	}
	copies := map[*Region]map[int][]Stmt{}
	n := 0
	for _, e := range flows {
		if c := find(e.to); !constant(root(*e.arg)) || !made[c] || foreign[c] {
			continue
		}
		none, own := fresh(), fresh()
		if copies[e.at] == nil {
			copies[e.at] = map[int][]Stmt{}
		}
		copies[e.at][e.i] = append(copies[e.at][e.i],
			Stmt{Op: OConst, Lit: core.Str(""), Res: []V{none}, FromTerm: true}, Stmt{Op: OCall, Name: "concat", Args: []V{*e.arg, none}, Res: []V{own}, FromTerm: true})
		*e.arg = own
		n++
	}
	for r, at := range copies {
		var out []Stmt
		for i := 0; i <= len(r.Stmts); i++ {
			out = append(out, at[i]...)
			if i < len(r.Stmts) {
				out = append(out, r.Stmts[i])
			}
		}
		r.Stmts = out
	}
	if n > 0 {
		f.facts = nil
	}
	return n
}

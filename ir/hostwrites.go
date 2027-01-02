package ir

import (
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// WHAT THE HOST WRITES IN A TABLE IS STORED THERE, as what the program stores is (ADR 0322 item 3). A table's element is the join of all that is put in it (joinFlows), and a host call that
// fills one with its own floats puts NaN and the infinities among them: the table is of the host's set, F64 ⊆ it, whatever numbers the program put there first. `array { 3.5 : _ ∈ 0..n - 1 }`
// given to be filled was refused as a table of numbers where `array { 0.0 : … }`, whose zeros are no store, was taken (ctables-2026-12-31).
//
// THE JOIN IS OF ONE STORAGE, every version of it: the versions are one table's bytes, held one way, so the set is the same before the call as after. One of them that something else types, a
// parameter or what a function answered, is of a set its owner goes on reading, which nothing here can raise, and the call is refused (writesNumbers). A header is asked what it leaves in a table
// it is lent besides, so one raised by mistake would be refused there, saying less.

// PlantHostWriteUnjoined leaves the table of what the program alone stored, as before (TestATableTheHostFillsIsTheHosts).
var PlantHostWriteUnjoined bool

// writesOf is the host's set of doubles a call writes in the table at place j, or "".
func writesOf(tg *emit.Target, p emit.Prim, j int) string {
	if j >= len(p.Args) || !p.HostCall() || emit.StoresNothingNew(p, j) {
		return ""
	}
	if e := core.BufferElem(flatOf(tg, p.Args[j])); tg.IsHostDouble(e) {
		return e
	}
	return ""
}

// joinHostWrites gives each storage the host writes its doubles in the host's set, at every version of it.
func joinHostWrites(tg *emit.Target, f *Func, decl map[V]string) {
	if PlantHostWriteUnjoined {
		return
	}
	written := map[V]string{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall {
				p := tg.Prims.At(s.Name)
				for j, a := range s.Args {
					if e := writesOf(tg, p, j); e != "" && core.IsF64Set(core.ArrayElem(unbuffer(f.Types[a]))) {
						written[a] = e
					}
				}
			}
		}
	})
	if len(written) == 0 {
		return
	}
	up := make([]V, len(f.Types))
	for v := range up {
		up[v] = V(v)
	}
	find := func(v V) V {
		for up[v] != v {
			up[v] = up[up[v]]
			v = up[v]
		}
		return v
	}
	one := func(a, b V) {
		if a >= 0 && b >= 0 {
			up[find(a)] = find(b)
		}
	}
	each := func(res []V, exits ...[]V) {
		for _, e := range exits {
			for j, a := range e {
				if j < len(res) {
					one(res[j], a)
				}
			}
		}
	}
	given := map[V]bool{} // typed by something else
	for _, v := range f.Params {
		given[v] = true
	}
	for v := range decl {
		given[v] = true
	}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			one(pi.V, pi.Of)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case OSet, OThe, ORestrict, OFreeze:
				one(s.Res[0], s.Args[0])
			case OIf:
				each(s.Res, exitsOf(s.Sub[0], TYield)...)
				each(s.Res, exitsOf(s.Sub[1], TYield)...)
			case OLoop:
				each(s.Sub[0].Params, s.Args)
				each(s.Sub[0].Params, exitsOf(s.Sub[0], TContinue)...)
				each(s.Res, exitsOf(s.Sub[0], TBreak)...)
			case OFn:
				if k := len(s.Args); k > 0 && len(s.Sub) == 1 && len(s.Sub[0].Params) >= k {
					ps := s.Sub[0].Params
					each(ps[len(ps)-k:], s.Args)
				}
			case OCall:
				p := tg.Prims.At(s.Name)
				mine := map[int]bool{} // the results that are its arguments' next versions
				if k := p.Lends(); k > 0 && p.LendArg+k <= len(s.Args) && len(s.Res) >= k {
					for j := 0; j < k; j++ {
						one(s.Res[j], s.Args[p.LendArg+j])
						mine[j] = true
					}
					if p.Kind == "stmt" && len(s.Res) > k && len(s.Args) > p.Value {
						one(s.Res[k], s.Args[p.Value])
						mine[k] = true
					}
				} else if p.Kind == "stmt" && len(s.Res) > 0 && len(s.Args) > p.Value {
					one(s.Res[0], s.Args[p.Value])
					mine[0] = true
				}
				for j, v := range s.Res {
					if !mine[j] {
						given[v] = true
					}
				}
			}
		}
	})
	sets, held := map[V]string{}, map[V]bool{}
	for v, e := range written {
		sets[find(v)] = e
	}
	for v := range given {
		if core.IsF64Set(core.ArrayElem(unbuffer(f.Types[v]))) {
			held[find(v)] = true
		}
	}
	for v := range f.Types {
		root := find(V(v))
		if e := sets[root]; e != "" && !held[root] {
			if pre, el := elementOf(f.Types[v]); core.IsF64Set(el) {
				f.Types[v] = pre + e
			}
		}
	}
}

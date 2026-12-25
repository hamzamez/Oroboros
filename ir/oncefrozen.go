package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A VAR'S VALUE IS ONE TABLE HOWEVER OFTEN IT IS GIVEN (ADR 0205, P3). Where a `var` is sent in a message, or put where a table is wanted, the evaluator freezes it there, so a version of it given twice, or read after it was given, was frozen
// twice or read after its end, and the program was refused for a later store it has not: `send(e, 'say(u)); send(f, 'say(u)); u[0]`.
//
// A version that is stored into by nothing has one value from where it is made, so it is frozen there, once, and what reads it reads that. A version that a store takes is left: what is kept of it past the store is P3's, and is refused.
func onceFrozen(tg *emit.Target, f *Func) {
	if PlantFrozenAtEachUse {
		return
	}
	type use struct {
		s    *Stmt
		at   loc
		arg  int
		read bool
	}
	uses := map[V][]use{}
	names := map[V][]V{} // those a guard gives a buffer in its arm
	guard := map[V]bool{}
	frozen := false
	buffer := func(v V) bool { return v >= 0 && int(v) < len(f.Types) && strings.HasPrefix(f.Types[v], "buffer ") }
	c := &relCtx{tg: tg, f: f, parent: map[*Region]loc{}, loopOf: map[*Region]bool{}, def: map[V]loc{}}
	var walk func(r *Region)
	walk = func(r *Region) {
		for _, p := range r.Params {
			c.def[p] = loc{r, -1}
		}
		for _, p := range r.Pis {
			if buffer(p.Of) {
				names[p.Of], guard[p.V] = append(names[p.Of], p.V), true
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			at := loc{r, i}
			for j, a := range s.Args {
				if !buffer(a) {
					continue
				}
				read := false
				switch s.Op {
				case OFreeze:
					read, frozen = true, true
				case ORequire, OAssume:
					read = true
				case OIndex, OLen, ORead:
					read = j == 0
				case OCall:
					read = tg.Observes(tg.Prims.At(s.Name), j)
				}
				uses[a] = append(uses[a], use{s, at, j, read})
			}
			for _, v := range s.Res {
				c.def[v] = at
			}
			for _, sub := range s.Sub {
				c.parent[sub] = at
				c.loopOf[sub] = s.Op == OLoop || s.Op == OTabulate
				walk(sub)
			}
		}
		end := loc{r, len(r.Stmts)}
		for j, a := range r.Args {
			if buffer(a) {
				uses[a] = append(uses[a], use{nil, end, j, false})
			}
		}
		if r.T == TBranch {
			c.parent[r.Then], c.parent[r.Else] = end, end
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
	if !frozen {
		return
	}
	// every use of b, and of the names a guard gives it; false where one is no read
	var all func(b V) ([]use, bool)
	all = func(b V) ([]use, bool) {
		out := slices.Clone(uses[b])
		for _, u := range uses[b] {
			if !u.read {
				return nil, false
			}
		}
		for _, v := range names[b] {
			of, ok := all(v)
			if !ok {
				return nil, false
			}
			out = append(out, of...)
		}
		return out, true
	}
	to := map[V]V{}
	put := map[*Region][]relIns{}
	for _, b := range sorted(uses) {
		d := c.def[b]
		if d.r == nil || guard[b] {
			continue
		}
		us, ok := all(b)
		if !ok {
			continue
		}
		again := false
		for _, u := range us {
			if u.s.Op != OFreeze {
				continue
			}
			again = again || c.loopBetween(d.r, u.at)
			for _, w := range us {
				again = again || c.mayFollow(d.r, u.at, w.at)
			}
		}
		if !again {
			continue
		}
		z := V(len(f.Types))
		f.Types = append(f.Types, finished(f.Types[b]))
		to[b] = z
		put[d.r] = append(put[d.r], relIns{b, d.i + 1})
		for _, u := range us {
			if u.s.Op == OFreeze {
				to[u.s.Res[0]] = z
			}
		}
		var read func(b V)
		read = func(b V) {
			for _, v := range names[b] {
				f.Types[v] = finished(f.Types[v])
				read(v)
			}
		}
		read(b)
	}
	if len(to) == 0 {
		return
	}
	of := func(v V) V {
		if z, ok := to[v]; ok {
			return z
		}
		return v
	}
	var again func(r *Region)
	again = func(r *Region) {
		for i := range r.Pis {
			r.Pis[i].Of = of(r.Pis[i].Of)
		}
		var out []Stmt
		given := func(i int) {
			for _, p := range put[r] {
				if p.i == i {
					out = append(out, Stmt{Op: OFreeze, Args: []V{p.v}, Res: []V{to[p.v]}})
				}
			}
		}
		for i := range r.Stmts {
			given(i)
			s := r.Stmts[i]
			for _, sub := range s.Sub {
				again(sub)
			}
			if s.Op == OFreeze {
				if _, ok := to[s.Res[0]]; ok {
					continue // it is that one
				}
			}
			s.Args = slices.Clone(s.Args)
			for j, a := range s.Args {
				s.Args[j] = of(a)
			}
			out = append(out, s)
		}
		given(len(r.Stmts))
		r.Stmts = out
		for j, a := range r.Args {
			r.Args[j] = of(a)
		}
		if r.T == TBranch {
			r.Cond = of(r.Cond)
			again(r.Then)
			again(r.Else)
		}
	}
	again(f.Body)
	f.facts = nil
}

// PlantFrozenAtEachUse freezes it wherever it is given, as before (TestAVarIsGivenAsOftenAsItIsNamed).
var PlantFrozenAtEachUse bool

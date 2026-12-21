package ir

import "github.com/hamzamez/oroboros/core"

// A DIFFERENCE COMPARED WITH 0 IS ITS TERMS COMPARED, where nothing else reads it: ℤ is an ordered group, its order invariant
// under translation, so x − y R 0 ⇔ x R y and 0 R x − y ⇔ y R x for R among < ≤ > ≥ = ≠, exactly (the reducer's
// differenceCompared, ADR 0114, stated on IR_A). Where every reader of the difference is such a comparison, the difference
// need not exist: no subtraction, and no intermediate past the word (a comparator's x − y; the double word's signed order,
// sread(h) < 0, which is (h + 2⁶³) mod B < 2⁶³ and which the orders' laws then read as h's sign). Where anything else reads it,
// it stays, and every comparison with it: an arm's π of d is a fact of d that x R y does not give an interval domain (a table's
// size d after its guard, freq).
//
// The difference's names are its own: an ascription of d is d (the identity on its set, which d's own claim states), and a π of
// d against 0 is d under its arm's relation. They go with it, their readers d's.
func DifferenceCompared(f *Func) bool {
	if core.PlantDifferenceKept {
		return false
	}
	def := map[V]*Stmt{}
	readers := map[V][]*Stmt{} // the statements reading each value
	pis := map[V][]Pi{}        // the πs reading each value, as Of or as Other
	other := map[V]bool{}      // read otherwise: a terminator, a condition
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				def[v] = s
			}
			for _, a := range s.Args {
				readers[a] = append(readers[a], s)
			}
		}
		for _, a := range r.Args {
			other[a] = true
		}
		if r.T == TBranch {
			other[r.Cond] = true
		}
		for _, p := range r.Pis {
			pis[p.Of] = append(pis[p.Of], p)
			if p.Other != p.Of {
				pis[p.Other] = append(pis[p.Other], p)
			}
		}
	})
	zero := func(v V) bool {
		d := def[v]
		return d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt && d.Lit.Int == 0
	}
	compared := func(s *Stmt) bool { return s.Op.IsCmp() && s.Name == "" && len(s.Args) == 2 }
	dead := map[*Stmt]bool{}
	deadPi := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			d := &r.Stmts[i]
			if d.Op != OSub || d.Mode != MNone && d.Mode != MExact || len(d.Args) != 2 || len(d.Res) != 1 || dead[d] {
				continue
			}
			// the difference's names, and every comparison with 0 that reads one
			names := []V{d.Res[0]}
			member := map[V]bool{d.Res[0]: true}
			stmts := []*Stmt{d}
			var cmps []*Stmt
			var piVs []V
			ok := true
			for k := 0; k < len(names) && ok; k++ {
				v := names[k]
				if other[v] {
					ok = false
					break
				}
				for _, s := range readers[v] {
					switch {
					case s.Op == OThe && len(s.Args) == 1 && len(s.Res) == 1:
						if !member[s.Res[0]] {
							member[s.Res[0]] = true
							names, stmts = append(names, s.Res[0]), append(stmts, s)
						}
					case compared(s) && (zero(s.Args[0]) && member[s.Args[1]] || zero(s.Args[1]) && member[s.Args[0]]):
						cmps = append(cmps, s)
					default:
						ok = false
					}
				}
				for _, p := range pis[v] {
					if !(p.Of == v && zero(p.Other) || p.Other == v && zero(p.Of)) || p.Len {
						ok = false
						break
					}
					if p.Of == v && !member[p.V] { // the difference under its arm's relation
						member[p.V] = true
						names, piVs = append(names, p.V), append(piVs, p.V)
					}
					if p.Other == v { // 0 named under its relation to d: a π of the constant, d's reader
						if len(readers[p.V]) > 0 || other[p.V] || len(pis[p.V]) > 0 {
							ok = false
							break
						}
						piVs = append(piVs, p.V)
					}
				}
			}
			if !ok || len(cmps) == 0 {
				continue
			}
			x, y := d.Args[0], d.Args[1]
			for _, s := range cmps {
				if zero(s.Args[1]) && member[s.Args[0]] {
					s.Args = []V{x, y}
				} else {
					s.Args = []V{y, x}
				}
			}
			for _, s := range stmts {
				dead[s] = true
			}
			for _, v := range piVs {
				deadPi[v] = true
			}
		}
	})
	if len(dead) == 0 {
		return false
	}
	f.Walk(func(r *Region) {
		kept := r.Stmts[:0]
		for i := range r.Stmts {
			if !dead[&r.Stmts[i]] {
				kept = append(kept, r.Stmts[i])
			}
		}
		r.Stmts = kept
		ps := r.Pis[:0]
		for _, p := range r.Pis {
			if !deadPi[p.V] {
				ps = append(ps, p)
			}
		}
		r.Pis = ps
	})
	return true
}

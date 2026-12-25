package ir

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A MAP OF NUMERALS IS A MAP OF INDICES INTO A TABLE OF THEM (mapvalues-research §2). Where the target has no integer of any size
// of its own, a value past the word is K(ℕ*)'s numeral, a table that is owned: put somewhere it is that place's, freed where it is
// written over and at its holder's death, and read out of it as a borrow ending at the holder's next write (ownnum.go). A map's
// value class is a table's element (ztable.go), and the map factors through a table exactly:
//
//	m : K ⇀ ℤ   =   t ∘ m′,   m′ : K ⇀ [0, c]  injective,   t : [0, c] → ℤ
//
// with c the map's capacity. A key's index is its place of first insertion, |dom m′| then, which the capacity's claim (ADR 0121)
// keeps in [0, c], so t has c + 1 places and every index is in its domain without a proof of its own. Each operation is its
// image under the factorization:
//
//	new-map(c)        ↦  new-map(c), new(c + 1)                       a map of words, and a table of numerals filled with the zero
//	insert(m, k, v)   ↦  j = (read m′ k)'s index, or |dom m′|;  insert(m′, k, j);  set(t, j, v)
//	read(m, k)        ↦  (tag, j) = read(m′, k);  (tag, t[j])          j = 0 when k is absent (map_get), whose place exists
//	len(m), keys(m)   ↦  len(m′), keys(m′)
//
// and every variable holding a map holds the pair, a loop's, a choice's and a region's alike. So nothing is built for a map's
// numerals: their table is a table of numerals, its ownership, its drop glue and its overwrites the table's rules, and m′ a map of
// words, realized as any (maps.go). An insert of a key already present inserts it again at its own index, which changes nothing,
// and so needs no choice over the map's version.

// splitNumeralMaps factors each map whose values are integers of any size, and says whether f had one. A map crossing a function's
// boundary is not built: refused, saying so. A literal is the map of its keys to their positions and the table of its values; a copy
// copies both.
func splitNumeralMaps(tg *emit.Target, f *Func) (bool, error) {
	if PlantMapNumeralsInCells {
		return false, nil
	}
	return splitMaps(tg, f, core.BigType)
}

// splitMaps factors the maps whose values are elem, a numeral or a text (maptext.go).
func splitMaps(tg *emit.Target, f *Func, elem string) (bool, error) {
	texts := elem == "string"
	valued := func(ty string) bool {
		_, v, ok := core.MapTypes(ty)
		return ok && v == elem
	}
	comp := map[V]V{}
	for v, ty := range f.Types {
		if valued(ty) {
			comp[V(v)] = -1
		}
	}
	if len(comp) == 0 || texts && !mapsStay(f, comp) {
		return false, nil
	}
	// a live map's table is a buffer, a frozen one's a table, as the maps' realization has them (typing.go's buffers)
	tableTy := "buffer " + elem
	live := buffers(tg, f)
	for v := range comp {
		k, _, _ := core.MapTypes(f.Types[v])
		f.Types[v] = "map " + k + " int"
		comp[v] = V(len(f.Types))
		if live[v] {
			f.Types = append(f.Types, tableTy)
		} else {
			f.Types = append(f.Types, "array "+elem)
		}
	}
	for _, p := range f.Params {
		if _, ok := comp[p]; ok {
			return true, fmt.Errorf("%w: a map of integers past the word as a function's parameter", ErrNoLimbForm)
		}
	}
	for _, ty := range f.Results {
		if valued(ty) {
			return true, fmt.Errorf("%w: a map of integers past the word as a function's result", ErrNoLimbForm)
		}
	}
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	// A GUARD'S NAME FOR A MAP (a π, `len(m) < c` in its arm) IS THE MAP, so its table is the map's: named apart, it was a value nothing defined, and the store under the guard was
	// into that (remove-2026-12-24). A π's map is defined before it, so the regions are taken outermost first. PlantGuardedMapUnpaired names it apart.
	if !PlantGuardedMapUnpaired {
		f.Walk(func(r *Region) {
			for _, p := range r.Pis {
				if c, ok := comp[p.Of]; ok {
					comp[p.V] = c
				}
			}
		})
	}
	pair := func(vs []V) []V {
		var out []V
		for _, v := range vs {
			out = append(out, v)
			if c, ok := comp[v]; ok {
				out = append(out, c)
			}
		}
		return out
	}
	var err error
	var region func(r *Region)
	region = func(r *Region) {
		if len(r.Binders) == len(r.Params) && len(r.Binders) > 0 {
			var bs []string
			for i, p := range r.Params {
				bs = append(bs, r.Binders[i])
				if _, ok := comp[p]; ok {
					bs = append(bs, r.Binders[i]+"#values")
				}
			}
			r.Binders = bs
		}
		r.Params = pair(r.Params)
		r.Args = pair(r.Args) // every map's companion is named before the walk, so a terminator's is known wherever it stands
		var out []Stmt
		for _, s := range r.Stmts {
			for _, sub := range s.Sub {
				region(sub)
			}
			m := V(-1)
			if len(s.Args) > 0 {
				if _, ok := comp[s.Args[0]]; ok {
					m = s.Args[0]
				}
			}
			switch {
			case s.Op == ONewMap && len(s.Res) == 1 && texts && comp[s.Res[0]] > 0:
				var size V
				out = append(out, s)
				out, size = numberOf(f, out, firstPlaces)
				out = emptyTexts(f, out, size, comp[s.Res[0]])
			case s.Op == ONewMap && len(s.Res) == 1 && comp[s.Res[0]] > 0:
				out = append(out, s)
				one, c1 := fresh("int"), fresh("int")
				out = append(out,
					Stmt{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
					Stmt{Op: OAdd, Mode: MExact, Args: []V{s.Args[0], one}, Res: []V{c1}, FromTerm: true},
					Stmt{Op: ONew, Args: []V{c1}, Res: []V{comp[s.Res[0]]}, FromTerm: true})
			case s.Op == OInsert && m >= 0 && len(s.Args) == 3:
				tag, j0, n, zero, some, j := fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("bool"), fresh("int")
				then := &Region{T: TYield, Args: []V{j0}}
				els := &Region{T: TYield, Args: []V{n}}
				out = append(out,
					Stmt{Op: ORead, Args: []V{m, s.Args[1]}, Res: []V{tag, j0}, FromTerm: true},
					Stmt{Op: OLen, Args: []V{m}, Res: []V{n}, FromTerm: true},
					Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}, FromTerm: true},
					Stmt{Op: OEq, Args: []V{tag, zero}, Res: []V{some}, FromTerm: true},
					Stmt{Op: OIf, Args: []V{some}, Res: []V{j}, Sub: []*Region{then, els}, FromTerm: true},
					Stmt{Op: OInsert, Args: []V{m, s.Args[1], j}, Res: s.Res})
				t := comp[m]
				if texts {
					out, t = growTexts(f, out, t, j)
				}
				out = append(out, Stmt{Op: OSet, Args: []V{t, j, s.Args[2]}, Res: []V{comp[s.Res[0]]}, FromTerm: true})
			case s.Removes() && m >= 0 && texts:
				out = removeText(f, out, s, comp[m], comp[s.Res[0]])
			case s.Removes() && m >= 0:
				// m[k ↦ ⊥] = t ∘ m′[k ↦ ⊥], and m′'s values are the places 0..|dom m′|−1, each once, which the next insert takes the
				// next of: so the place left, j, is given the last one's numeral, and the key that had the last has j (the realized
				// term's, lang.oro's mapw_drop_dense). Where k is absent j and the last are 0, and t[0] := t[0].
				tag, j0, n, zero, one, last, some, j, c, x := fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("bool"), fresh("int"), fresh("int"), fresh(core.BigType)
				out = append(out,
					Stmt{Op: ORead, Args: []V{m, s.Args[1]}, Res: []V{tag, j0}, FromTerm: true},
					Stmt{Op: OLen, Args: []V{m}, Res: []V{n}, FromTerm: true},
					Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}, FromTerm: true},
					Stmt{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
					Stmt{Op: OSub, Mode: MExact, Args: []V{n, one}, Res: []V{last}, FromTerm: true},
					Stmt{Op: OEq, Args: []V{tag, zero}, Res: []V{some}, FromTerm: true},
					Stmt{Op: OIf, Args: []V{some}, Res: []V{j, c}, Sub: []*Region{{T: TYield, Args: []V{j0, last}}, {T: TYield, Args: []V{zero, zero}}}, FromTerm: true},
					Stmt{Op: OInsert, Name: denseMap, Args: s.Args, Res: s.Res},
					Stmt{Op: OIndex, Args: []V{comp[m], c}, Res: []V{x}, FromTerm: true},
					Stmt{Op: OSet, Args: []V{comp[m], j, x}, Res: []V{comp[s.Res[0]]}, FromTerm: true})
			case s.Op == ORead && m >= 0 && len(s.Res) == 2:
				j := fresh("int")
				out = append(out,
					Stmt{Op: ORead, Args: []V{m, s.Args[1]}, Res: []V{s.Res[0], j}},
					Stmt{Op: OIndex, Args: []V{comp[m], j}, Res: []V{s.Res[1]}, FromTerm: true})
			case s.Op == OFreeze && m >= 0 && len(s.Res) == 1:
				out = append(out, s, Stmt{Op: OFreeze, Args: []V{comp[m]}, Res: []V{comp[s.Res[0]]}, FromTerm: true})
			case (s.Op == OLen || s.Op == OKeys) && m >= 0:
				out = append(out, s)
			case s.Op == OMap && len(s.Res) == 1 && comp[s.Res[0]] > 0:
				// a literal: each key at its position, the values a table in that order
				n := len(s.Args) / 2
				args := make([]V, 0, len(s.Args))
				var pos []V
				for i := 0; i < n; i++ {
					c := fresh("int")
					out = append(out, Stmt{Op: OConst, Lit: core.Int(int64(i)), Res: []V{c}, FromTerm: true})
					args = append(args, s.Args[2*i], c)
					pos = append(pos, c)
				}
				size := fresh("int")
				t := fresh(tableTy)
				if texts {
					out = append(out, Stmt{Op: OMap, Args: args, Res: s.Res})
					out, size = numberOf(f, out, n+1)
					out = emptyTexts(f, out, size, t)
				} else {
					out = append(out,
						Stmt{Op: OMap, Args: args, Res: s.Res},
						Stmt{Op: OConst, Lit: core.Int(int64(n + 1)), Res: []V{size}, FromTerm: true},
						Stmt{Op: ONew, Args: []V{size}, Res: []V{t}, FromTerm: true})
				}
				for i := 0; i < n; i++ {
					next := comp[s.Res[0]]
					if i < n-1 {
						next = fresh(tableTy)
					}
					out = append(out, Stmt{Op: OSet, Args: []V{t, pos[i], s.Args[2*i+1]}, Res: []V{next}, FromTerm: true})
					t = next
				}
				if n == 0 {
					out[len(out)-1].Res = []V{comp[s.Res[0]]}
				}
			case s.Op == OCopyMap && m >= 0 && len(s.Res) == 1:
				// a copy: the map of indices the host's or the layer's copy, the table one of the same length, each numeral put
				// in it read out of the source, so copied (contract.go)
				out = append(out, Stmt{Op: OCopyMap, Args: []V{m}, Res: s.Res})
				out = copyNumerals(f, out, comp[m], comp[s.Res[0]], elem)
			default:
				for _, a := range s.Args {
					if _, ok := comp[a]; ok && err == nil && s.Op != OLoop {
						err = fmt.Errorf("%w: a map of integers past the word given to %s", ErrNoLimbForm, s.Op)
					}
				}
				if s.Op == OLoop || s.Op == OIf {
					s.Args = pair(s.Args)
					s.Res = pair(s.Res)
				}
				out = append(out, s)
			}
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	return true, err
}

// PlantGuardedMapUnpaired gives a guard's name for a map a table of its own, which nothing defines, as before (TestAGuardedMapOfNumeralsIsTheMap).
var PlantGuardedMapUnpaired bool

// PlantPlacesLeftOpen removes a key of a map of places and leaves the last place's key where it was, its numeral moved (TestAKeyIsRemoved).
var PlantPlacesLeftOpen bool

// denseMap names a removal from a map whose values are 0..|dom m|−1, each once.
const denseMap = "dense"

// copyNumerals is to, a fresh table of from's length holding from's numerals, each put there and so copied.
func copyNumerals(f *Func, out []Stmt, from, to V, elem string) []Stmt {
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	ty := f.Types[to]
	ln, made, i0 := fresh("int"), fresh(ty), fresh("int")
	i, b, n, done, x, one, next, set := fresh("int"), fresh(ty), fresh("int"), fresh("bool"), fresh(elem), fresh("int"), fresh("int"), fresh(ty)
	body := &Region{Params: []V{i, b}, Stmts: []Stmt{
		{Op: OLen, Args: []V{b}, Res: []V{n}, FromTerm: true},
		{Op: OGe, Args: []V{i, n}, Res: []V{done}, FromTerm: true},
	}, T: TBranch, Cond: done,
		Then: &Region{T: TBreak, Args: []V{b}},
		Else: &Region{Stmts: []Stmt{
			{Op: OIndex, Args: []V{from, i}, Res: []V{x}, FromTerm: true},
			{Op: OSet, Args: []V{b, i, x}, Res: []V{set}, FromTerm: true},
			{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
			{Op: OAdd, Args: []V{i, one}, Res: []V{next}, FromTerm: true},
		}, T: TContinue, Args: []V{next, set}},
	}
	return append(out,
		Stmt{Op: OLen, Args: []V{from}, Res: []V{ln}, FromTerm: true},
		Stmt{Op: ONew, Args: []V{ln}, Res: []V{made}, FromTerm: true},
		Stmt{Op: OConst, Lit: core.Int(0), Res: []V{i0}, FromTerm: true},
		Stmt{Op: OLoop, Args: []V{i0, made}, Res: []V{to}, Sub: []*Region{body}, FromTerm: true})
}

// PlantMapNumeralsInCells leaves a map of numerals unfactored, its values in the word's cells: windows refuses Catalan's numbers
// (TestAMapsValuesAreAnyIntegers).
var PlantMapNumeralsInCells bool

// PlantMapSplitLate factors a map of numerals after the constants are read (LowerLimbs): a read joined with a constant, `case m[i]
// { 'some(x) -> x; 'none -> 0 }`, is then no choice among borrows, and its numeral is copied each time (TestAMapsValuesAreAnyIntegers).
var PlantMapSplitLate bool

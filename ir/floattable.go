package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE OF A FORMAT NARROWER THAN A DOUBLE'S (ADR 0291 item 5). Let F ⊆ F64 be a format the target states a memory for, C's `float` on LLVM, ι : F ↪ F64 its inclusion, `fpext`, and r its rounding, `fptrunc`, a retraction: r ∘ ι = id. A table t ∈ [0, n) → F64 is
// held as r ∘ t, and read as ι ∘ r ∘ t, which is t exactly where t's image lies in F. So the width is a choice with a premise, and the premise is of the whole class: the tables that flow into one another are one storage (Theorem D′), and one of them that holds
// a number outside F would be rounded where the program wrote no rounding.
//
// WHICH CLASS IS HELD SO: one that a header or a call says is of F, a boundary where the other side reads it so, and what does not lie in F is then refused; and one that nothing fixes where all it holds lies in F and something in it was made there, by a rounding onto F, a parameter
// of F or a read of such a table. Constants alone make none: `array { 0.5, 0.25 }` is a table of doubles, whatever format its numbers have.
//
// A table of tables, a map's values and a cell keep doubles inside, and say so in their types (doublesInside).

// asksFloatTable says f has a table of such numbers anywhere: said of it, or inside another, whose types are then the double's.
func asksFloatTable(tg *emit.Target, f *Func) bool {
	if len(tg.Memory) == 0 || emit.PlantFloatTableWide {
		return false
	}
	found := slices.ContainsFunc(append(slices.Clone(f.Types), f.Results...), func(ty string) bool {
		return tg.FloatTable(ty) != "" || strings.Contains(ty, core.FloatSetName+" ") && !core.IsF64Set(ty) && !core.IsCell(ty)
	})
	eachFloatTable(tg, f, func(V, string) { found = true })
	return found
}

// eachFloatTable gives each table of f that is said to be of a format's memory, and its type there.
func eachFloatTable(tg *emit.Target, f *Func, has func(v V, ty string)) {
	if len(tg.Memory) == 0 {
		return
	}
	at := func(v V, ty string) {
		if w := tg.FloatTable(ty); w != "" && v >= 0 {
			has(v, w)
		}
	}
	for _, p := range f.Params {
		at(p, f.Types[p])
	}
	for _, ys := range exitsOf(f.Body, TYield) {
		for j, y := range ys {
			if j < len(f.Results) {
				at(y, f.Results[j])
			}
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case OThe:
				at(s.Res[0], s.Type)
				at(s.Res[0], f.Types[s.Res[0]])
			case OCellRef: // a C struct's tables, as a call's
				if _, rec, ok := tg.CStruct(s.Type); ok && s.Type != "" {
					for j, ty := range tg.StoredLeaves(rec) {
						if j < len(s.Args) {
							at(s.Args[j], ty)
						}
					}
				}
			case OCall:
				p := tg.Prims.At(s.Name)
				for j, a := range s.Args {
					if j < len(p.Args) {
						at(a, tg.Flat(p.Args[j]))
					}
				}
				for j, v := range s.Res {
					at(v, resultType(p, j))
				}
			}
		}
	})
}

// floatTables keeps which tables are of a narrower format's memory, before their types are the double's.
func (d *doubles) floatTables() {
	eachFloatTable(d.tg, d.f, func(v V, ty string) {
		if d.floats == nil {
			d.floats = map[V]string{}
		}
		d.floats[v] = ty
	})
	for j, ty := range d.f.Results {
		if w := d.tg.FloatTable(ty); w != "" {
			if d.floatRes == nil {
				d.floatRes = map[int]string{}
			}
			d.floatRes[j] = w
		}
	}
	for v, ty := range d.f.Types {
		if w := d.tg.FloatTable("array " + ty); w != "" { // a number said to be of the format
			if d.narrow == nil {
				d.narrow = map[V]string{}
			}
			d.narrow[V(v)] = w
		}
		d.f.Types[v] = doublesInside(d.tg, ty)
	}
}

// storeFloats gives each class of tables that is of a format's memory that type, where all it ever holds is proven to be numbers of the format, and refuses the program where it is not.
func (d *doubles) storeFloats(a *dfacts) error {
	made := d.madeFloats()
	if len(d.floats) == 0 && len(made) == 0 {
		return nil
	}
	c := d.f.Clone()
	c.facts = a.ints
	for v, ty := range d.floats {
		c.Types[v] = ty
	}
	for j, ty := range d.floatRes {
		c.Results[j] = ty
	}
	if err := classTypes(d.tg, c, &floatClasses{made: made, lies: func(v V, ty string) bool {
		g, _ := elemGrid(d.tg, ty)
		return core.ArrayElem(unbuffer(d.f.Types[v])) == core.F64Name && (a.get(v).within(maxOf(g)) || PlantFloatTableUnproven)
	}}); err != nil {
		return err
	}
	if err := d.storedInC(a); err != nil {
		return err
	}
	for v := range d.f.Types {
		if d.tg.FloatTable(c.Types[v]) == "" || d.tg.IsHostDouble(core.ArrayElem(unbuffer(d.f.Types[v]))) {
			continue // what C made is of its set, and no number to be asked of
		}
		g, _ := elemGrid(d.tg, c.Types[v])
		if x := a.get(V(v)); !x.within(maxOf(g)) && !PlantFloatTableUnproven {
			line := int32(0)
			if s := a.def[V(v)]; s != nil {
				line = s.Line
			}
			return refusedAt(d.f, []failed{{line, fmt.Sprintf("one table is held in one way, and this one is said to be of %s, in %d bytes an element, where it also holds a number not proven to be one (it is in %s): round each number put in it onto the set, or make a table of the set, array { round(%[1]s, t[k]) : k ∈ 0..len(t)-1 }, and hand that on",
				core.ShowSet(core.FloatType(g, nil, nil)), ElemBytes(d.tg, c.Types[v]), x)}}, " (ADR 0291 item 5)")
		}
	}
	for v := range d.f.Types {
		if w := d.tg.FloatTable(c.Types[v]); w != "" {
			d.f.Types[v] = w
		}
	}
	for j, ty := range c.Results {
		if d.tg.FloatTable(ty) != "" && j < len(d.f.Results) {
			d.f.Results[j] = ty
		}
	}
	return nil
}

// storedInC refuses a number the program stores in a table held as the host's floats, where it is not proven to be one. What C made is of its set and nothing is asked of it, and a table C writes in is of that set whole (joinHostWrites):
// so what the program puts there is asked of store by store, or a tenth kept beside C's numbers was read back as the nearest float, and no rounding had been written (crows-2027-01-01).
func (d *doubles) storedInC(a *dfacts) error {
	if PlantStoredInCUnasked {
		return nil
	}
	var bad []failed
	d.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			var put []V
			switch s.Op {
			case OSet:
				put = s.Args[2:]
			case OArray:
				put = s.Args
			case OTabulate:
				for _, sub := range s.Sub {
					for _, xs := range exitsOf(sub, TYield) {
						put = append(put, xs...)
					}
				}
			}
			if len(put) == 0 {
				continue
			}
			t := d.f.Types[s.Res[0]]
			if e := core.ArrayElem(unbuffer(t)); !d.tg.IsHostDouble(e) || d.tg.OwedAt(e) == "" {
				continue
			}
			g, _ := elemGrid(d.tg, t)
			for _, x := range put {
				if at := a.get(x); len(bad) == 0 && !d.tg.IsHostDouble(d.f.Types[x]) && !at.within(maxOf(g)) {
					bad = append(bad, failed{s.Line, fmt.Sprintf("the host holds this table as its %s, and a number put in it is not proven to be one (it is in %s): round it onto the set, round(%s, …)",
						core.ShowSet(core.ArrayElem(unbuffer(t))), at, core.ShowSet(core.FloatType(g, nil, nil)))})
				}
			}
		}
	})
	if len(bad) > 0 {
		return refusedAt(d.f, bad, " (ADR 0322)")
	}
	return nil
}

// PlantStoredInCUnasked asks nothing of a number put in a table of the host's floats, as before (TestANumberBesideTheHostsIsOne).
var PlantStoredInCUnasked bool

// floatClasses is what the choice of a class nothing fixes asks: the tables something of a format was put in, and whether all a table ever holds lies in it.
type floatClasses struct {
	made map[V]string
	lies func(v V, ty string) bool
}

func (q *floatClasses) choose(nv int, isTable func(V) bool, find func(V) V, choose func(V, string)) {
	is := map[V]string{}
	for v := range V(nv) {
		if ty := q.made[v]; ty != "" && isTable(v) {
			if had := is[find(v)]; had != "" && had != ty {
				ty = "no" // of two formats: the double's
			}
			is[find(v)] = ty
		}
	}
	if len(is) == 0 {
		return
	}
	for v := range V(nv) {
		if ty := is[find(v)]; isTable(v) && ty != "" && (ty == "no" || !q.lies(v, ty)) {
			delete(is, find(v))
		}
	}
	for v := range V(nv) {
		if ty := is[find(v)]; isTable(v) && ty != "" {
			choose(v, ty)
		}
	}
}

// madeFloats are the tables of doubles that something made in a narrower format is put in, and the type of a table of that format.
func (d *doubles) madeFloats() map[V]string {
	if len(d.tg.Memory) == 0 || emit.PlantFloatTableWide {
		return nil
	}
	of := map[V]string{} // a value made in a format, or a table of such values
	seeds := false
	for v, c := range d.calls {
		if ty := d.tg.FloatTable("array " + core.FloatType(c.r.onto, nil, nil)); ty != "" {
			of[v], seeds = ty, true
		}
	}
	for v, ty := range d.floats {
		of[v], seeds = "array "+core.ArrayElem(unbuffer(ty)), true
	}
	for v, ty := range d.narrow {
		of[v], seeds = ty, true
	}
	if !seeds {
		return nil
	}
	for grew := true; grew; {
		grew = false
		flow := func(to, from V) {
			if to >= 0 && from >= 0 && of[to] == "" && of[from] != "" {
				of[to], grew = of[from], true
			}
		}
		exits := func(r *Region, k Term, res []V) {
			for _, xs := range exitsOf(r, k) {
				for j, x := range xs {
					if j < len(res) {
						flow(res[j], x)
					}
				}
			}
		}
		d.f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				flow(pi.V, pi.Of)
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch s.Op {
				case OThe, ONeg, ORestrict, OFreeze, OIndex:
					flow(s.Res[0], s.Args[0])
				case OSet:
					flow(s.Res[0], s.Args[0])
					flow(s.Res[0], s.Args[2])
				case OArray:
					for _, x := range s.Args {
						flow(s.Res[0], x)
					}
				case OTabulate:
					for _, sub := range s.Sub {
						exits(sub, TYield, s.Res)
					}
				case OIf:
					exits(s.Sub[0], TYield, s.Res)
					exits(s.Sub[1], TYield, s.Res)
				case OLoop:
					for j, q := range s.Sub[0].Params {
						flow(q, s.Args[j])
					}
					exits(s.Sub[0], TContinue, s.Sub[0].Params)
					exits(s.Sub[0], TBreak, s.Res)
				}
			}
		})
	}
	for v := range of {
		if core.ArrayElem(unbuffer(d.f.Types[v])) != core.F64Name {
			delete(of, v)
		}
	}
	return of
}

// PlantFloatTableUnproven narrows a table whatever it holds, and a double put in it is rounded in silence (TestATableOfFloatsIsFourBytesAnElement).
var PlantFloatTableUnproven bool

// doublesInside is ty with the format of the numbers that a table of tables or a map holds the double's: only a table by itself is held narrower.
func doublesInside(tg *emit.Target, ty string) string {
	if len(tg.Memory) == 0 || !strings.Contains(ty, core.FloatSetName+" ") {
		return ty
	}
	var inside func(ty string, deep bool) string
	inside = func(ty string, deep bool) string {
		if core.IsF64Set(ty) {
			if deep {
				return core.F64Name
			}
			return ty
		}
		for _, prefix := range []string{"array ", "buffer ", "cell "} {
			if e, ok := strings.CutPrefix(ty, prefix); ok {
				return prefix + inside(e, deep || !core.IsF64Set(e))
			}
		}
		if k, v, ok := core.MapTypes(ty); ok {
			return "map " + k + " " + inside(v, true)
		}
		return ty
	}
	return inside(ty, false)
}

// floatsApart says two types of one table are of numbers held in another number of bytes.
func floatsApart(tg *emit.Target, a, b string) bool {
	return floatElem(tg, a) && floatElem(tg, b) && ElemBytes(tg, unbuffer(a)) != ElemBytes(tg, unbuffer(b))
}

// floatElem says that a table's elements are numbers of a format, or a host's: held in a double, or in fewer bytes.
func floatElem(tg *emit.Target, ty string) bool {
	e := core.ArrayElem(unbuffer(ty))
	return core.IsF64Set(e) || tg.IsHostDouble(e)
}

// elemGrid is the format a table's elements are held in, a host's set of a narrower type's values its own numbers'.
func elemGrid(tg *emit.Target, ty string) (core.Grid, bool) {
	e := core.ArrayElem(unbuffer(ty))
	if g := tg.OwedAt(e); g != "" {
		e = g
	}
	return core.FloatGrid(e)
}

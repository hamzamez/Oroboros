package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A MAP ON THE LLVM LAYER IS REALIZED AFTER THE DECISION (ADR 0120).
//
// ρ_M takes a map of capacity c to the table t of 3n cells, n = slots(c), and
// each map operation to a term over that table (targets/llvm/lang.oro's
// map_*), a homomorphism h with d(h(op(m))) = op(d(m)) for the abstraction
// d(t) = {(t[3s+1], t[3s+2]) : t[3s] = 1}:
//
//	build-map(c){m. B}  ↦  build(cells(c)){t. h(B)}
//	insert(m, k, v)     ↦  map_put(t, k, v)     the table lent, written in place
//	read(m, k)          ↦  map_get(t, k)        the option's (tag, payload)
//	keys(m)             ↦  map_keys(t)
//	len(m)              ↦  map_size(t)
//	map {k : v, …}      ↦  map_of(ks, vs)
//
// It runs on the decided function and before storage, so the decision, the
// refinement layer before it and the facts saw the map, and the table a
// `build-map` becomes is allocated and released as every table is. Each
// instance is checked once against its own header and refined (Instance), and
// the decision taken again decides its arithmetic under the site's facts.
//
// A map's type becomes the table's, the instance's own parameter type, so
// nothing after this pass learns a map existed.

// RealizeMaps substitutes the map operations' realizations in f and reports
// how many.
func RealizeMaps(tg *emit.Target, f *Func) (int, error) {
	if !tg.States() || PlantMapsUnrealized {
		return 0, nil
	}
	// a live map's table is a live table, `(buffer …)`, as a table buffer's type says, so a function made of a block that
	// stores into one (the outliner, its parameters typed as their arguments) takes it live (ADR 0216's lent copy)
	liveMap := buffers(tg, f)
	def := func(op string) (string, bool) {
		names, _, ok := tg.RealizedNames(op)
		if !ok || len(names) == 0 || !tg.IsDefinition(names[0]) {
			return "", false
		}
		return names[0], true
	}
	if _, ok := def(core.InsertName); !ok {
		return 0, nil
	}
	if !PlantMapOfTablesUntold {
		for _, ty := range f.Types {
			if _, el, ok := core.MapTypes(unbuffer(ty)); ok && core.ArrayElem(el) != "" {
				return 0, fmt.Errorf("a map whose values are tables is not built on %s (docs/decisions/not-built.md): keep the tables in a table, and in the map the place of each", tg.Name)
			}
		}
	}
	if split, err := splitTextMaps(tg, f); err != nil {
		return 0, err
	} else if split {
		liveMap = buffers(tg, f)
	}
	isMap := func(v V) bool {
		_, _, ok := core.MapTypes(f.Types[v])
		return ok
	}
	table := ""
	lit := map[V]bool{} // the literals' key and value tables
	count := 0
	ren := map[V]V{}
	var err error
	// A CONSTANT THIS PASS MADE IS A STATIC ARGUMENT (InstanceAt): the term is staged at it, its stride's arithmetic linear
	konstOf := map[V]int64{}
	atConst := func(args []V) (map[int]int64, []V) {
		fixed := map[int]int64{}
		var rest []V
		for i, a := range args {
			if k, ok := konstOf[a]; ok && !PlantInstanceUnfixed {
				fixed[i] = k
				continue
			}
			rest = append(rest, a)
		}
		return fixed, rest
	}
	inline := func(out []Stmt, op string, args, res []V) []Stmt {
		name, ok := def(op)
		if !ok {
			if err == nil {
				err = fmt.Errorf("a map's %s has no realization on target %s (ADR 0120)", strings.TrimPrefix(op, "#"), tg.Name)
			}
			return out
		}
		fixed, rest := atConst(args)
		args = rest
		c, e := InstanceAt(tg, name, fixed)
		if e != nil {
			if err == nil {
				err = e
			}
			return out
		}
		// THE TABLE'S TYPE is the realization's own parameter, a table of the
		// word: the cells hold flags, keys and values alike.
		if table == "" {
			for _, p := range c.Params {
				if e := core.ArrayElem(c.Types[p]); e != "" && e != "string" {
					table = c.Types[p]
					break
				}
			}
		}
		count++
		return inlineInto(f, out, c, args, res, ren)
	}
	// A PRODUCT'S SLOTS (lang.oro's mapw_*): a value of w ≥ 2 components is
	// held in w cells of a slot of 2 + w, each operation written for w from
	// the slot's terms, named in the module that realizes `insert`.
	slotsOf := func(m V) int { return mapSlots(f.Types[m]) }
	// A STRING'S KEY (lang.oro's maps_*) is its own probe, at every w ≥ 1
	byString := func(m V) bool {
		k, _, ok := core.MapTypes(f.Types[m])
		return ok && k == "string"
	}
	wide := func(m V) bool { return slotsOf(m) >= 2 || byString(m) }
	// probe names an operation that reads keys: an integer's, or a string's
	probe := func(m V, op string) string {
		if byString(m) {
			return "maps-" + op
		}
		return "mapw-" + op
	}
	// stride is the w the slot's terms are given: the components' count, or
	// with the fault 1, so a slot of three cells holds w components and the
	// next slot's flag is overwritten (TestAProductIsAMapsValue)
	stride := func(m V) int {
		if PlantMapStrideOne {
			return 1
		}
		return slotsOf(m)
	}
	helper := func(name string) string {
		base, _ := def(core.InsertName)
		return base[:strings.LastIndex(base, ".")+1] + name
	}
	konst := func(out []Stmt, n int) ([]Stmt, V) {
		v := V(len(f.Types))
		konstOf[v] = int64(n)
		f.Types = append(f.Types, fmt.Sprintf("int %d %d", n, n))
		return append(out, Stmt{Op: OConst, Lit: core.Int(int64(n)), Res: []V{v}}), v
	}
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	// A MAP'S TABLE GROWS WITH ITS CONTENTS (ADR 0215): before an insert's claim, `map-grow(t, s)` (`maps-grow` for a key
	// that is a string), the table's successor, realized after the release pass by lang's term
	grow := func(out []Stmt, m V, span int) ([]Stmt, V) {
		if PlantMapGrowNone {
			return out, m
		}
		var sv V
		out, sv = konst(out, span)
		g := fresh(f.Types[m])
		name := "map-grow"
		if byString(m) {
			name = "maps-grow"
		}
		return append(out, Stmt{Op: OCall, Name: name, Args: []V{m, sv}, Res: []V{g}}), g
	}
	call := func(out []Stmt, name string, args, res []V) []Stmt {
		fixed, rest := atConst(args)
		args = rest
		c, e := InstanceAt(tg, helper(name), fixed)
		if e != nil {
			if err == nil {
				err = e
			}
			return out
		}
		if table == "" {
			for _, p := range c.Params {
				if e := core.ArrayElem(c.Types[p]); e != "" && e != "string" {
					table = c.Types[p]
					break
				}
			}
		}
		count++
		return inlineInto(f, out, c, args, res, ren)
	}
	// A VALUE'S CELL IS A WORD, so one that is no integer is held by an injection into the
	// words and read by its retraction: a Boolean's 0 and 1, a string's address (lang.oro's
	// key cell, the same), each the identity on what was stored. An absent key's payload is
	// the zero cell, which no program reads.
	valueType := func(m V, j int) string {
		_, val, _ := core.MapTypes(f.Types[m])
		if parts := core.ProdTypes(val); len(parts) >= 2 {
			if j < len(parts) {
				return parts[j]
			}
			return ""
		}
		return val
	}
	asCell := func(out []Stmt, ty string, v V) ([]Stmt, V) {
		switch tg.ValueType(ty) {
		case "bool":
			t := fresh("int 0 1")
			var one, zero V
			a, b := []Stmt{}, []Stmt{}
			a, one = konst(a, 1)
			b, zero = konst(b, 0)
			return append(out, Stmt{Op: OIf, Args: []V{v}, Res: []V{t},
				Sub: []*Region{{Stmts: a, T: TYield, Args: []V{one}}, {Stmts: b, T: TYield, Args: []V{zero}}}}), t
		case "string":
			t := fresh("int")
			return append(out, Stmt{Op: OCall, Name: "llvm/str.address", Args: []V{v}, Res: []V{t}}), t
		}
		return out, v
	}
	// ofCell gives the cell a payload is read into, and the statements that retract it
	ofCell := func(ty string, v V) (V, []Stmt) {
		switch tg.ValueType(ty) {
		case "bool":
			t := fresh("int")
			s, zero := konst(nil, 0)
			return t, append(s, Stmt{Op: ONe, Args: []V{t, zero}, Res: []V{v}})
		case "string":
			t, p := fresh("int"), fresh("ptr")
			return t, []Stmt{{Op: OCall, Name: "llvm.pointer", Args: []V{t}, Res: []V{p}},
				{Op: OCall, Name: "llvm/str.at", Args: []V{p}, Res: []V{v}}}
		}
		return v, nil
	}
	// A READ KEEPS ITS FACT: the decision bounded what is read by what was inserted, a map's
	// cells, and the table of cells holds the flags and the keys beside them, one hull for
	// the three. So a payload is ascribed the fact it had, as a pair's result is (pairs.go).
	facts := f.facts
	ascribed := func(m V, payloads []V) ([]V, []Stmt) {
		res := append([]V(nil), payloads...)
		var the []Stmt
		for j, v := range payloads {
			if t, back := ofCell(valueType(m, j), v); back != nil {
				res[j], the = t, append(the, back...)
				continue
			}
			if int(v) >= len(facts) || PlantMapReadFactLost {
				continue
			}
			x := facts[v].v
			if x.bot || !x.finite() || !x.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
				continue
			}
			t := fresh(f.Types[v])
			the = append(the, Stmt{Op: OThe, Type: fmt.Sprintf("int %d %d", x.lo, x.hi), Args: []V{t}, Res: []V{v}})
			res[j] = t
		}
		return res, the
	}
	// A READ AND THE INSERT AFTER IT, ONE PROBE: `m[k] := f(m[k])` asks the one table about the one key twice, and where
	// nothing between the two statements mentions the map or the key, the insert's slot is the one the read's probe passed
	// through. So the pair is one upsert on the grown table (growing is the identity on the map, so the read's answer is
	// FIND's on it), the read's tag and payload read off its answer, and the insert's components stored at the slot it
	// encodes, with no growth or probe of its own. upserts maps the insert's index to the table and the answer.
	type upsert struct{ t, r V }
	pairs := func(r *Region) map[int]int {
		at := map[int]int{}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ORead || !wide(s.Args[0]) {
				continue
			}
			m, k := s.Args[0], s.Args[1]
			for j := i + 1; j < len(r.Stmts); j++ {
				t := &r.Stmts[j]
				if t.Op == OInsert && !t.Removes() && t.Args[0] == m && t.Args[1] == k {
					at[i] = j
					break
				}
				if readsAny(t, map[V]int{m: 0, k: 0}) && !PlantUpsertAcross {
					break
				}
			}
		}
		return at
	}
	var region func(r *Region)
	region = func(r *Region) {
		var out []Stmt
		pair := map[int]int{}
		if !PlantUpsertNone {
			pair = pairs(r)
		}
		upserts := map[int]upsert{}
		for i := range r.Stmts {
			s := r.Stmts[i]
			for _, sub := range s.Sub {
				region(sub)
			}
			switch {
			case s.Op == OCopyMap:
				// copy-map(m) ↦ the table of its cells copied, and a string key's String with it (ADR 0216)
				at := len(out)
				if byString(s.Args[0]) {
					var sv V
					out, sv = konst(out, 2+stride(s.Args[0]))
					out = call(out, "maps-copy", []V{s.Args[0], sv}, s.Res)
				} else {
					out = call(out, "map-copy", []V{s.Args[0]}, s.Res)
				}
				// THE COPY IS A BUFFER (a map buffer, live from where it stands, as `new-map`'s is): the term answers its table
				// as a value, frozen, and the program stores into it after; the freeze is dropped and the table taken as it
				// is, as a table's adopt takes a fresh table's storage (eval.go)
				if y, ok := ren[s.Res[0]]; ok && !PlantMapCopyFrozen {
					for j := len(out) - 1; j >= at; j-- {
						if out[j].Op == OFreeze && len(out[j].Res) == 1 && out[j].Res[0] == y {
							ren[s.Res[0]] = out[j].Args[0]
							out = append(out[:j], out[j+1:]...)
							break
						}
					}
				}
			case s.Op == ONewMap && wide(s.Res[0]):
				var w V
				out, w = konst(out, stride(s.Res[0]))
				cells := fresh("int")
				out = call(out, "mapw-cells", []V{s.Args[0], w}, []V{cells})
				s.Op, s.Args = ONew, []V{cells}
				out = append(out, s)
			case s.Op == ONewMap:
				cells := V(len(f.Types))
				f.Types = append(f.Types, "int")
				out = inline(out, "build-map", s.Args, []V{cells})
				s.Op, s.Args = ONew, []V{cells}
				out = append(out, s)
			case s.Removes():
				// remove(m, k) ↦ the table with k's slot closed by those after it (lang.oro's map_shift); where the values are
				// the places of a table of numerals, the last place's key takes the one left (mapnum.go)
				op := "remove"
				if s.Name == denseMap && !PlantPlacesLeftOpen {
					op = "drop-dense"
				}
				var w V
				out, w = konst(out, stride(s.Args[0]))
				if byString(s.Args[0]) {
					// the key taken out is ended, or not: Release says which (share.go)
					key, ok := fresh("int"), fresh("bool")
					out = call(out, probe(s.Args[0], op), []V{s.Args[0], s.Args[1], w}, []V{s.Res[0], key})
					if termRealized(tg, releaseKey) {
						out = append(out, Stmt{Op: OCall, Name: releaseKey, Args: []V{key, s.Res[0]}, Res: []V{ok}, FromTerm: true})
					}
					continue
				}
				out = call(out, probe(s.Args[0], op), []V{s.Args[0], s.Args[1], w}, s.Res)
			case s.Op == OInsert && wide(s.Args[0]):
				// insert(m, k, v₀ … v_{w−1}) ↦ x = claim(t, k, w); set(t, x, j, vⱼ) for each j
				var cur, x V
				if u, ok := upserts[i]; ok {
					// the slot the read's upsert encoded: no growth, no probe
					x = fresh("int")
					out = call(out, "mapw-slot", []V{u.r}, []V{x})
					cur = u.t
				} else {
					var w V
					out, w = konst(out, stride(s.Args[0]))
					t1 := fresh(f.Types[s.Args[0]])
					x = fresh("int")
					var g V
					out, g = grow(out, s.Args[0], 2+stride(s.Args[0]))
					out = call(out, probe(s.Args[0], "claim"), []V{g, s.Args[1], w}, []V{t1, x})
					cur = t1
				}
				for j, v := range s.Args[2:] {
					var jv V
					out, v = asCell(out, valueType(s.Args[0], j), v)
					out, jv = konst(out, j)
					next := s.Res[0]
					if j < len(s.Args)-3 {
						next = fresh(f.Types[s.Args[0]])
					}
					out = call(out, "mapw-set", []V{cur, x, jv, v}, []V{next})
					cur = next
				}
			case s.Op == ORead && wide(s.Args[0]):
				// read(m, k) ↦ x = find(t, k, w); (tag(x), at(t, x, 0), …)
				var w V
				out, w = konst(out, stride(s.Args[0]))
				x := fresh("int")
				tab := s.Args[0]
				if j, ok := pair[i]; ok {
					var g V
					out, g = grow(out, s.Args[0], 2+stride(s.Args[0]))
					tab = fresh(f.Types[s.Args[0]])
					out = call(out, probe(s.Args[0], "upsert"), []V{g, s.Args[1], w}, []V{tab, x})
					upserts[j] = upsert{tab, x}
				} else {
					out = call(out, probe(s.Args[0], "find"), []V{s.Args[0], s.Args[1], w}, []V{x})
				}
				out = call(out, "mapw-tag", []V{x}, []V{s.Res[0]})
				res, the := ascribed(s.Args[0], s.Res[1:])
				for j, v := range res {
					var jv V
					out, jv = konst(out, j)
					out = call(out, "mapw-at", []V{tab, x, jv}, []V{v})
				}
				out = append(out, the...)
			case s.Op == OKeys && wide(s.Args[0]):
				var w V
				out, w = konst(out, stride(s.Args[0]))
				out = call(out, probe(s.Args[0], "keys"), []V{s.Args[0], w}, s.Res)
			case s.Op == OLen && len(s.Args) == 1 && isMap(s.Args[0]) && wide(s.Args[0]):
				var w V
				out, w = konst(out, stride(s.Args[0]))
				out = call(out, "mapw-size", []V{s.Args[0], w}, s.Res)
			case s.Op == OInsert:
				var v V
				out, v = asCell(out, valueType(s.Args[0], 0), s.Args[2])
				var g V
				out, g = grow(out, s.Args[0], 3)
				out = inline(out, core.InsertName, []V{g, s.Args[1], v}, s.Res)
			case s.Op == ORead:
				res, the := ascribed(s.Args[0], s.Res[1:])
				out = inline(out, "read", s.Args, append([]V{s.Res[0]}, res...))
				out = append(out, the...)
			case s.Op == OKeys:
				out = inline(out, "keys", s.Args, s.Res)
			case s.Op == OLen && len(s.Args) == 1 && isMap(s.Args[0]):
				out = inline(out, "map-len", s.Args, s.Res)
			case s.Op == OMap:
				// a literal: its keys and values as two tables, filled by one loop
				var ks, vs []V
				for j := 0; j+1 < len(s.Args); j += 2 {
					v := s.Args[j+1]
					out, v = asCell(out, valueType(s.Res[0], 0), v)
					ks, vs = append(ks, s.Args[j]), append(vs, v)
				}
				kt, vt := V(len(f.Types)), V(len(f.Types)+1)
				f.Types = append(f.Types, "", "")
				lit[kt], lit[vt] = true, true
				out = append(out, Stmt{Op: OArray, Args: ks, Res: []V{kt}}, Stmt{Op: OArray, Args: vs, Res: []V{vt}})
				if byString(s.Res[0]) {
					delete(lit, kt)
					f.Types[kt] = "array string"
					out = call(out, "maps-of", []V{kt, vt}, s.Res)
					break
				}
				out = inline(out, "map", []V{kt, vt}, s.Res)
			default:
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
	if err != nil || count == 0 {
		return count, err
	}
	// A π ON A MAP'S LENGTH states len(m) = |dom m|, which the realization
	// makes the table's cell count, map_size its domain's: the π is renamed
	// to its source, the same map, and the fact it carried is map_size's.
	// Kept, it stated (len t) of the table, which its guard does not imply (W6).
	if !PlantMapLenPiKept {
		f.Walk(func(r *Region) {
			out := r.Pis[:0]
			for _, pi := range r.Pis {
				if pi.Len && isMap(pi.Of) {
					ren[pi.V] = pi.Of
					continue
				}
				out = append(out, pi)
			}
			r.Pis = out
		})
	}
	// A STRING KEY'S SLOT, recorded before a map's type becomes the table's: the drop glue's stride (Func.keyStride)
	for v := range f.Types {
		if isMap(V(v)) && byString(V(v)) && !PlantKeyStrideLost {
			if f.keyStride == nil {
				f.keyStride = map[V]int{}
			}
			f.keyStride[V(v)] = 2 + stride(V(v))
		}
	}
	// A MAP'S TYPE IS THE TABLE'S from here on, and the literal's two tables
	// are tables of the word.
	for v, ty := range f.Types {
		if _, _, ok := core.MapTypes(ty); ok || lit[V(v)] {
			f.Types[v] = table
			if ok && v < len(liveMap) && liveMap[v] && strings.HasPrefix(table, "array ") && !PlantLiveMapArrayTyped {
				f.Types[v] = "buffer " + strings.TrimPrefix(table, "array ")
			}
		}
	}
	f.rename(ren)
	Canonicalize(f)
	f.facts = nil
	return count, nil
}

// PlantMapOfTablesUntold lets a map of tables go on to a verifier's fault, as before (TestATableInAMapIsAsTheMapHoldsIt).
var PlantMapOfTablesUntold bool

// PlantMapGrowNone inserts with no growth: a map's table keeps the 16 slots it starts with, and a map holding more keys
// answers wrongly (cmd/build's TestAMapsTableGrowsWithItsContents).
var PlantMapGrowNone bool

// PlantLiveMapArrayTyped types a live map's table `(array …)` as before: a function the outliner makes of a block that grows
// and stores into a map it is given takes it frozen, and W7 refuses the store (cmd/build's TestAMapValueIntoAVarIsACopy).
var PlantLiveMapArrayTyped bool

// PlantMapCopyFrozen leaves a map copy's table frozen as its term answers it: a store into the copy after is then refused by
// W7 (cmd/build's TestAMapValueIntoAVarIsACopy).
var PlantMapCopyFrozen bool

// PlantUpsertAcross pairs a read with the insert after it of the same key whatever is between them: a read of the map
// between then sees the key the upsert claimed, present with a zero payload (cmd/build's TestAReadAndItsInsertAreOneProbe).
var PlantUpsertAcross bool

// PlantUpsertNone pairs nothing, each read its own FIND and each insert its own growth and CLAIM, as before the fusion:
// the answers stay, and the module has two probes where it had one (the same test).
var PlantUpsertNone bool

// PlantKeyStrideLost records no slot's stride: a map keyed by strings is then released shallow, its keys leaked
// (TestAMapsKeysAreReleasedWithIt).
var PlantKeyStrideLost bool

// PlantMapsUnrealized leaves the map operations for the printer, which on the
// LLVM layer has none (TestAKeyIsRemoved).
var PlantMapsUnrealized bool

// PlantMapReadFactLost ascribes no read its fact: a count kept in a map is bounded on every
// target but this layer's (TestACountKeptInAMapIsBounded).
var PlantMapReadFactLost bool

// PlantMapStrideOne gives a product's slot terms w = 1 whatever its width.
var PlantMapStrideOne bool

// PlantMapLenPiKept keeps a π on a map's length through the realization, and
// IR_P does not verify (TestAMapsLengthComparedIsItsDomains).
var PlantMapLenPiKept bool

package eval

import (
	"fmt"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// fitsWithin asks what fits asks of a value, of what is in it: `m ∈ Map(String, Int)` is no map of integers, and Array(String) no table of them. What a
// literal holds is here, and what a table the program has holds is known once it is typed, so that is claimed of the IR (ir/sorts.go).
func (e *ev) fitsWithin(v Val, ty, where string) {
	if e.logic != nil || ir.PlantInnerKindsUnasked {
		return
	}
	ty = unbuffer(e.tg.UnfoldType("", ty))
	el := core.ArrayElem(ty)
	k, x, isMap := core.MapTypes(ty)
	inner := func(v Val, ty, in string) {
		if PlantInnerSizesUnasked {
			e.fits(v, ty, where+": "+in)
			e.fitsWithin(v, ty, where+": "+in)
			return
		}
		e.ofKind(v, ty, where+": "+in) // its size and its parts too: `array { (1, 2, 3) }` is no Array((Int, Int))
	}
	claims := func(v Val, ty string) {
		if d, ok := v.(dyn); ok && d.v >= 0 {
			e.b.OwesSort(d.v, ty, where+": "+e.nameOf(v), e.line)
		}
	}
	switch w := e.read(v).(type) {
	case graph:
		if el == "" {
			return
		}
		for i, y := range w.vs {
			inner(y, el, fmt.Sprintf("in entry %d of a table", i+1))
		}
	case rule:
		if n, ok := w.n.(lit); ok && el != "" && e.kindOf(el) != "" && n.t.Kind == core.KInt && n.t.Int > 0 {
			var y Val
			e.scratch(func() { y = e.ruleElement(w, integer(0).(lit)) })
			inner(y, el, "in entry 1 of a table")
		}
	case seg:
		e.fitsWithin(w.b, ty, where)
	case tab:
		if cs := core.ProdTypes(el); len(cs) == len(w.cols) && len(cs) > 1 {
			for i, c := range w.cols {
				claims(c, "array "+cs[i])
			}
		} else if flat := !slices.ContainsFunc(cs, func(c string) bool {
			_, sum := e.prog.variant(c)
			return sum || core.IsRecord(c) || core.ProdTypes(c) != nil
		}); flat && len(cs) > 1 && !PlantInnerSizesUnasked {
			e.refuse("%s: %s is a table of rows of %d values, but %s is required here, of %d", where, e.nameOf(v), len(w.cols), core.ShowSet(ty), len(cs))
		} else if len(w.cols) == 1 && el != "" {
			claims(w.cols[0], ty)
		}
	case mapv:
		if isMap {
			claims(w.v, ty)
		}
	case mapLit:
		if !isMap {
			return
		}
		for i, r := range w.rows {
			inner(r[0], k, fmt.Sprintf("in row %d of a map", i+1))
			inner(r[1], x, fmt.Sprintf("in row %d of a map", i+1))
		}
	}
}

// ofSize asks that a product is of as many parts as its set, and a record of its set's labels. The rest of a value's kind is asked part by part, and a part more or less
// was asked by nobody where nothing read it (consargs-2026-12-23).
func (e *ev) ofSize(v Val, ty, where string) {
	if e.logic != nil || PlantInnerSizesUnasked {
		return
	}
	switch w := e.read(v).(type) {
	case tup:
		if _, sum := e.prog.variant(ty); sum || w.variantOf(e) != "" && w.variantOf(e) != plainProduct {
			return
		}
		if cs := core.ProdTypes(ty); cs != nil && len(cs) != len(w.vs) {
			e.refuse("%s: %s is of %d values, but %s is required here, of %d", where, e.nameOf(v), len(w.vs), core.ShowSet(ty), len(cs))
		}
	case rec:
		if core.IsRecord(ty) {
			e.labels(w, ty, "")
		}
	}
}

// PlantInnerSizesUnasked asks nothing of how many parts a value in a table, a map or a payload has, as before (TestAProductIsOfItsSetsSize).
var PlantInnerSizesUnasked bool

// ofKind asks that v is of ty's kind, by recursion on the set: a variant's slots each of its payload's, whatever the tag, a product's and a record's
// parts each of its own, and a table's or a map's contents (fitsWithin). It is the part of v ∈ ty that needs no proof, so it is asked where nothing is read.
func (e *ev) ofKind(v Val, ty, where string) {
	if e.logic != nil || ty == "" {
		return
	}
	ty = e.prog.denotes(unbuffer(ty))
	if ty == core.UnitType { // held as itself or, through a host or a join, as 0
		if k := e.sortOf(v); k != "" && k != "int" && k != "tuple" {
			e.refuse("%s: %s is %s, but () is required here", where, e.nameOf(v), e.setOfVal(v))
		}
		return
	}
	e.ofItsVariant(v, ty, where)
	switch w := e.read(v).(type) {
	case absent:
		return
	case tup:
		if vr, ok := e.prog.variant(ty); ok {
			for j, s := range vr.slots {
				if vr.unit[j] {
					s = core.UnitType
				}
				if len(w.vs) == len(vr.slots)+1 && len(vr.of[j]) > 0 {
					e.ofKind(w.vs[j+1], s, where+", '"+vr.of[j][0].name)
				}
			}
			return
		}
		if cs := core.ProdTypes(ty); cs != nil && len(cs) == len(w.vs) {
			for i, c := range cs {
				e.ofKind(w.vs[i], c, fmt.Sprintf("%s.%d", where, i+1))
			}
			return
		}
		e.ofSize(v, ty, where)
	case rec:
		if ls, ts := core.RecordFields(ty); core.IsRecord(ty) {
			e.ofSize(v, ty, where)
			for i, l := range ls {
				for j, n := range w.labels {
					if n == l {
						e.ofKind(w.vs[j], ts[i], where+"."+l)
					}
				}
			}
			return
		}
	}
	e.fits(v, e.tg.UnfoldType("", ty), where)
	e.fitsWithin(v, ty, where)
	if ty != "any" && !ir.PlantHeaderTakesAnyObject { // a parameter whose set is not said claims nothing
		e.hostsOwn(v, ty, where)
	}
}

// rowsOneSort asks a literal map's rows that its keys are of one sort, and its values, as a literal table's entries are.
func (e *ev) rowsOneSort(rows [][2]Val) {
	if ir.PlantInnerKindsUnasked {
		return
	}
	ks, xs := make([]Val, len(rows)), make([]Val, len(rows))
	for i, r := range rows {
		ks[i], xs[i] = r[0], r[1]
		e.keyKind(r[0])
	}
	e.ofOneSort(ks, "a map's keys are of one sort, and the key of its row")
	e.ofOneSort(xs, "a map's values are of one sort, and the value of its row")
}

package eval

import (
	"fmt"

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
		e.fits(v, ty, where+": "+in)
		e.fitsWithin(v, ty, where+": "+in)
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

// rowsOneSort asks a literal map's rows that its keys are of one sort, and its values, as a literal table's entries are.
func (e *ev) rowsOneSort(rows [][2]Val) {
	if ir.PlantInnerKindsUnasked {
		return
	}
	ks, xs := make([]Val, len(rows)), make([]Val, len(rows))
	for i, r := range rows {
		ks[i], xs[i] = r[0], r[1]
	}
	e.ofOneSort(ks, "a map's keys are of one sort, and the key of its row")
	e.ofOneSort(xs, "a map's values are of one sort, and the value of its row")
}

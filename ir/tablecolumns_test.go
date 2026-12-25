package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A place whose residue nobody knows is in any column: a store there is in each, and a read of the hull. One that is known is a multiple of the row's width and a constant.
func TestAnUnknownPlaceIsInAnyColumn(t *testing.T) {
	const n, two, one, twice, next, m, free = V(0), V(1), V(2), V(3), V(4), V(5), V(6)
	a := &intervals{f: &Func{Types: make([]string, 7)}, piOf: names{m: next}, def: map[V]*Stmt{two: {Op: OConst, Lit: core.Int(2)}, one: {Op: OConst, Lit: core.Int(1)},
		twice: {Op: OMul, Args: []V{n, two}}, next: {Op: OAdd, Args: []V{twice, one}}, free: {Op: OAdd, Args: []V{n, one}}}}
	row := fact{hasEl: true, el: rangeIV(0, 999), cols: toColumns([]iv{rangeIV(0, 9), rangeIV(0, 999)})}
	holds := func() bool {
		in := func(i V) []iv { return a.stored(row, i, exactIV(50)).list() }
		return a.column(row, twice) == rangeIV(0, 9) && a.column(row, m) == rangeIV(0, 999) && a.column(row, free) == rangeIV(0, 999) &&
			in(m)[0] == rangeIV(0, 9) && in(twice)[0] == rangeIV(0, 50) && in(free)[0] == rangeIV(0, 50)
	}
	if !holds() {
		t.Error("a read or a store is not of its column")
	}
	wrapped := *a.def[next]
	wrapped.Mode = MWrap
	was := a.def[next]
	a.def[next] = &wrapped
	if a.column(row, m) != rangeIV(0, 999) {
		t.Error("a wrapped sum")
	}
	if _, ok := a.residue(next, 2, 8); ok {
		t.Error("a sum mod 2⁶⁴ has no residue mod a row's width")
	}
	a.def[next] = was
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"an unknown place in no column": &PlantColumnStoredElsewhere, "a sum's residue its first operand's": &PlantResidueOfASumUnread} {
		*p = true
		if holds() {
			t.Errorf("the fault is not seen: %s", name)
		}
		*p = false
	}
}

// A NAME OF THE SAME VALUE COSTS NOTHING (wall 18): a place named a dozen times, as each field of a row put in once named it again, is in its column still. A program of twelve fields is
// cmd/gen's TestARowOfManyFieldsIsPutInWhole, whose places are no longer named so often.
func TestAPlaceNamedOftenIsInItsColumn(t *testing.T) {
	const n, two, one, twice, next, first, often = V(0), V(1), V(2), V(3), V(4), V(5), 12
	a := &intervals{f: &Func{Types: make([]string, int(first)+often)}, piOf: names{}, def: map[V]*Stmt{two: {Op: OConst, Lit: core.Int(2)}, one: {Op: OConst, Lit: core.Int(1)},
		twice: {Op: OMul, Args: []V{n, two}}, next: {Op: OAdd, Args: []V{twice, one}}}}
	of := next
	for v := first; v < first+often; v++ {
		a.piOf[v], of = of, v
	}
	row := fact{hasEl: true, el: rangeIV(0, 999), cols: toColumns([]iv{rangeIV(0, 999), rangeIV(0, 9)})}
	if got := a.column(row, of); got != rangeIV(0, 9) {
		t.Errorf("a place named %d times holds %v", often, got)
	}
	if !planted.Due(t) {
		return
	}
	PlantNamesCounted = true
	defer func() { PlantNamesCounted = false }()
	if a.column(row, of) == rangeIV(0, 9) {
		t.Error("PlantNamesCounted is not seen")
	}
}

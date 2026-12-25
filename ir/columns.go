package ir

import (
	"unique"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
)

// THE HULL OF A MAP OF PRODUCTS IS THE PRODUCT OF ITS COLUMNS' HULLS. What the interval analysis knows of a table's elements is one interval, `el`, the join of everything stored; of values that are products it is the
// join over the components too, so a count of 0..9 beside a total of 0..100 was 0..100. The reduced product (Cousot and Cousot 1979) keeps an interval for each column beside the join, which is what everyone who does not
// know a column reads. No columns are every column's `el`.
//
// AND OF A TABLE OF PRODUCTS, held flat, row i's component j at w·i + j: its columns are the residues mod w, so a read or a store at an index known mod w is of one of them, and at any other of any (the set of a
// table's elements a function of its index's class, Granger's congruences, 1989). A table's columns begin where a function is given one of a set that says them, `list ∈ Array(record { x ∈ 0..9, y ∈ 0..999 })`: held as one
// interval, `list[n].x` was of 0..999, and what the body left in such a list was not known to be in its set, though it had written nothing (the raylib session's wall 16).
//
// They are interned, so that two facts are compared by ==, as every memo of the analysis does.
type column struct {
	at   iv
	rest columns
}

type columns struct{ of unique.Handle[column] }

// PlantColumnsJoined knows of each column what is known of them all (TestAMapsClaimIsOfItsValuesByEachRule).
var PlantColumnsJoined bool

// PlantColumnUnreduced reads a column without what is known of them all (TestAMapsClaimIsOfItsValuesByEachRule).
var PlantColumnUnreduced bool

func toColumns(xs []iv) columns {
	var out columns
	if len(xs) < 2 || PlantColumnsJoined {
		return out
	}
	for k := len(xs) - 1; k >= 0; k-- {
		out = columns{unique.Make(column{xs[k], out})}
	}
	return out
}

func (c columns) none() bool { return c == columns{} }

func (c columns) list() (out []iv) {
	for ; !c.none(); c = c.of.Value().rest {
		out = append(out, c.of.Value().at)
	}
	return out
}

// columns is what is known of each of w columns.
func (f fact) columns(w int) []iv {
	xs := f.cols.list()
	if len(xs) == w {
		return xs
	}
	xs = make([]iv, w)
	for k := range xs {
		xs[k] = ivTop
		if f.hasEl {
			xs[k] = f.el
		}
	}
	return xs
}

// read is what a read of each of w columns gives: a column is inside the hull of them all, which the rule of a loop's count tightens alone (trip.go), so it is the meet, the product's reduction. It is made where a column
// is read and not where one is widened, since a reduced operand can keep a widening from ending.
func (f fact) read(w int) []iv {
	xs := f.columns(w)
	if f.hasEl && !PlantColumnUnreduced {
		for k := range xs {
			xs[k] = meetIV(xs[k], f.el)
		}
	}
	return xs
}

// colsBy is an operation of two hulls, column by column.
func colsBy(a, b fact, op func(x, y iv) iv) columns {
	w := max(len(a.cols.list()), len(b.cols.list()))
	if w == 0 || !a.hasEl || !b.hasEl {
		return columns{}
	}
	xs, ys := a.columns(w), b.columns(w)
	for k := range xs {
		xs[k] = op(xs[k], ys[k])
	}
	return toColumns(xs)
}

// columnAt is what is known of the element at i of m, whose rows are of w: the column's that i is always in.
func (f fact) columnAt(i presburger.Lin, w int) (iv, bool) {
	if f.cols.none() {
		return iv{}, false
	}
	for c, x := range f.read(w) {
		if _, ok := divided(i.Add(presburger.Const(int64(c)), -1), int64(w)); ok {
			return x, true
		}
	}
	return iv{}, false
}

// PlantRowsJoined knows of a table's columns what is known of them all, as before (TestATablesColumnsAreEachInItsSet).
var PlantRowsJoined bool

// PlantColumnStoredElsewhere puts what is stored at an unknown index in no column (TestAnUnknownPlaceIsInAnyColumn).
var PlantColumnStoredElsewhere bool

// PlantResidueOfASumUnread takes a sum's residue for its first operand's (TestAnUnknownPlaceIsInAnyColumn).
var PlantResidueOfASumUnread bool

// rowsOf gives a parameter its columns' sets, unless a host may write in it.
func (a *intervals) rowsOf(v V) {
	sets := a.f.rows[v]
	if len(sets) == 0 || PlantRowsJoined {
		return
	}
	if _, written := a.hostWritesTo(v); written {
		return
	}
	// A FIELD OF NO INTEGERS, a Bool's or a String's, is a column nothing is known of, and of the whole row nothing is then known but by its columns
	xs := make([]iv, len(sets))
	for k, t := range sets {
		if _, _, number := core.RangeEnds(t); t == "int" {
			xs[k] = rangeIV(a.tg.Word.Lo, a.tg.Word.Hi)
		} else if xs[k] = ivTop; number {
			xs[k] = a.rangeOf(t)
		}
	}
	if !a.fs[v].hasEl {
		a.fs[v].hasEl, a.fs[v].el = true, ivTop
	}
	a.fs[v].cols = toColumns(xs)
}

// column is what a read of t at the index i gives.
func (a *intervals) column(t fact, i V) iv {
	if t.cols.none() {
		return t.el
	}
	xs := t.read(len(t.cols.list()))
	if c, ok := a.residue(i, len(xs), 8); ok {
		return xs[c]
	}
	return t.el
}

// stored are t's columns with x put in at the index i: in its own, or, where that is not known, in each.
func (a *intervals) stored(t fact, i V, x iv) columns {
	xs := t.cols.list()
	if len(xs) == 0 {
		return t.cols
	}
	c, ok := a.residue(i, len(xs), 8)
	for k := range xs {
		if ok && k == c || !ok && !PlantColumnStoredElsewhere {
			xs[k] = joinIV(xs[k], x)
		}
	}
	return toColumns(xs)
}

// PlantConstantsOfALoopAlone knows a constant's residue only where a loop's thresholds were asked (TestAFlagBesideANumberKeepsItsSet).
var PlantConstantsOfALoopAlone bool

// PlantNamesCounted counts each name of a place among the steps the residue may take, as before (TestAPlaceNamedOftenIsInItsColumn).
var PlantNamesCounted bool

// residue is v mod w, where v's operations say it: a multiple of w and a constant, as the evaluator writes a row's place.
func (a *intervals) residue(v V, w, depth int) (int, bool) {
	// A NAME OF THE SAME VALUE COSTS NOTHING: each field put in names the row's place again, so a row of eight had its last at a place not known, whichever field was last by the alphabet (the raylib session's wall 18). PlantNamesCounted.
	if of, ok := a.piOf[v]; ok && (depth > 0 || !PlantNamesCounted) {
		if PlantNamesCounted {
			depth--
		}
		return a.residue(of, w, depth)
	}
	d := a.def[v]
	// read where it stands: the constants gathered for a loop's thresholds are there only where a loop is, and in straight code no place was known (flagrow-2026-12-25). PlantConstantsOfALoopAlone.
	if d != nil && d.Op == OConst && d.Lit.Kind == core.KInt && (!PlantConstantsOfALoopAlone || a.consts != nil) {
		k := d.Lit.Int
		return int(((k % int64(w)) + int64(w)) % int64(w)), true
	}
	if d == nil || depth == 0 || len(d.Args) != 2 || d.Mode == MWrap || d.Mode == MWrapPair || d.Op != OAdd && d.Op != OSub && d.Op != OMul {
		return 0, false
	}
	x, okx := a.residue(d.Args[0], w, depth-1)
	y, oky := a.residue(d.Args[1], w, depth-1)
	switch {
	case d.Op == OMul && (okx && x == 0 || oky && y == 0):
		return 0, true
	case !okx || !oky:
		return 0, false
	case d.Op == OAdd && PlantResidueOfASumUnread:
		return x, true
	case d.Op == OAdd:
		return (x + y) % w, true
	case d.Op == OSub:
		return (x - y + w) % w, true
	}
	return x * y % w, true
}

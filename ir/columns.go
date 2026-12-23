package ir

import (
	"unique"

	"github.com/hamzamez/oroboros/presburger"
)

// THE HULL OF A MAP OF PRODUCTS IS THE PRODUCT OF ITS COLUMNS' HULLS. What the interval analysis knows of a table's elements is one interval, `el`, the join of everything stored; of values that are products it is the
// join over the components too, so a count of 0..9 beside a total of 0..100 was 0..100. The reduced product (Cousot and Cousot 1979) keeps an interval for each column beside the join, which is what everyone who does not
// know a column reads. No columns are every column's `el`.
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

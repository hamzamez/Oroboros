package eval

import (
	"math/big"

	"oroboros/core"
	"oroboros/ir"
)

// A NOTATION'S VALUE IS COMPUTED WHILE COMPILING (ADR 0251 item 3): k(args) { w } is k(args, w), a closed term. Where staging
// computes it, it is the value; where it is code (a parse writes buffers, which staging keeps as storage), the code is staged in a
// region of its own and the IR's interpreter runs that region whole, and its value, integers, Booleans and tables of them in the
// value's shape, is the static value spliced where the block stands, so what reads it is staged knowing it. The region's statements
// are dropped. A region the interpreter cannot run, or a value of another kind, is refused. PlantNotationLeftAsCode leaves the
// value as the region computes it, code (TestANotationIsComputedWhileCompiling).
func (e *ev) notation(t Notation, en *env) Val {
	if e.logic != nil {
		e.refuse("a notation's block stands where the program computes a value, not in a claim")
	}
	var v Val
	if PlantNotationLeftAsCode {
		return e.eval(t.X, en)
	}
	r := &region{Region: &ir.Region{T: ir.TYield}}
	gone := len(e.log)
	written := 0 // what the application wrote down, before its value's atoms are lifted for the run
	e.within(r, func() {
		v = e.eval(t.X, en)
		written = len(e.cur.Stmts)
		if !e.cur.closed && !(static(v) && (written == 0 || PlantNotationEffectDropped)) {
			r.Args = e.atoms(atoms(v))
		}
	})
	e.forget(gone)
	// A VALUE STAGING KNEW, WITH NOTHING WRITTEN DOWN, is the value; a region that holds a statement is run even so, since a
	// statement may be an effect, which the run refuses and dropping it would have lost (shout's print)
	if static(v) && (written == 0 || PlantNotationEffectDropped) {
		return v
	}
	outside := []*ir.Region{e.cur.Region}
	for _, o := range e.outer {
		outside = append(outside, o.Region)
	}
	var extra []ir.Stmt
	extra = append(extra, e.hoisted...)
	for _, o := range append([]*region{e.cur}, e.outer...) {
		extra = append(extra, o.pending...)
	}
	vals, err := ir.RunRegion(e.tg, r.Region, int(e.b.Next()), outside, extra)
	if ab, ok := err.(ir.Abandoned); ok {
		e.refuse("the notation at line %d refuses its text: %s", t.First, ab.Why)
	}
	if r.closed { // it ends in `abandon`, whose words the run has said above, or nowhere
		e.refuse("the notation's application ends nowhere: it crashes or does not return, so it has no value (line %d)", t.First)
	}
	if err != nil {
		e.refuse("the notation at line %d is not computed while compiling: %v (ADR 0251)", t.First, err)
	}
	k := 0
	next := func() ir.Static {
		s := vals[k]
		k++
		return s
	}
	return e.staticOf(v, next, t.First)
}

// staticOf is v with each atom the run's value, as a static value of v's shape.
func (e *ev) staticOf(v Val, next func() ir.Static, line int) Val {
	switch x := v.(type) {
	case tup:
		vs := make([]Val, len(x.vs))
		for i, y := range x.vs {
			vs[i] = e.staticOf(y, next, line)
		}
		return tup{vs}
	case rec:
		vs := make([]Val, len(x.vs))
		for i, y := range x.vs {
			vs[i] = e.staticOf(y, next, line)
		}
		return rec{x.labels, vs}
	case tab:
		// A TABLE OF PRODUCTS is a column a leaf of its element's shape (products.md, flattened by currying): one table from the
		// run each, and each element its leaves put back in the shape
		if x.strided {
			e.refuse("the notation at line %d gives a table a host laid out, which a notation's value is not", line)
		}
		cols := make([][]*big.Int, len(x.cols))
		for c := range cols {
			s := next()
			if s.Kind != "table" {
				e.refuse("the notation at line %d gives a table the run did not make", line)
			}
			cols[c] = s.Table
		}
		vs := make([]Val, len(cols[0]))
		for i := range vs {
			leaves := make([]Val, len(cols))
			for c := range cols {
				if i >= len(cols[c]) {
					e.refuse("the notation at line %d gives a table whose columns differ in length", line)
				}
				leaves[c] = integerOf(cols[c][i])
			}
			if len(cols) == 1 {
				vs[i] = leaves[0]
			} else {
				vs[i] = with(x.shape, leaves)
			}
		}
		return graph{vs: vs}
	case mapv, mapLit:
		e.refuse("the notation at line %d gives a map, which a notation's value is not yet (ADR 0251)", line)
	}
	if e.sortOf(v) == "string" {
		e.refuse("the notation at line %d gives a string the run computed, which a notation's value is not yet (ADR 0251)", line)
	}
	s := next()
	switch s.Kind {
	case "int":
		return integerOf(s.Int)
	case "bool":
		return lit{core.Bool(s.Bool)}
	}
	e.refuse("the notation at line %d gives a table where a value is", line)
	return nil
}

// integerOf is n as a value: a literal in int64, its numeral past it (ADR 0156).
func integerOf(n *big.Int) Val {
	if n.IsInt64() {
		return integer(n.Int64())
	}
	return num{new(big.Int).Set(n)}
}

// PlantNotationLeftAsCode leaves a notation's value as the code that computes it.
var PlantNotationLeftAsCode bool

// PlantNotationEffectDropped takes a static value as the notation's whatever its region holds, as first built: a print in it is lost.
var PlantNotationEffectDropped bool

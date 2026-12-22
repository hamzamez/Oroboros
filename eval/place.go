package eval

import (
	"github.com/hamzamez/oroboros/ir"
)

// THE THREE RULES OF A PLACE (ADR 0205, spec/eval.md §7): P1 it does not leave its scope (leave); P2 two lent to one call do not overlap;
// P3 a buffer's version is not read once it is written over. A verdict is of what the program says, whether or not what it says is read.

// writes marks a buffer's version written over.
func (e *ev) writes(c Val, by string) {
	if d, ok := c.(dyn); ok && d.v >= 0 && e.logic == nil {
		if _, had := e.gone[d.v]; !had {
			if e.gone == nil {
				e.gone = map[ir.V]string{}
			}
			e.gone[d.v] = by
			e.log = append(e.log, d.v)
		}
	}
}

// again_ marks what the arms of a choice wrote over, after it.
func (e *ev) again_(vs []ir.V) {
	for _, v := range vs {
		e.writes(dyn{v}, "a store on one path")
	}
}

// stands refuses a version that is written over. A buffer's versions are a chain b₀ → b₁ → …, each store consuming the one
// before it in place, so a read of bᵢ after bᵢ₊₁ exists reads storage that holds bᵢ₊₁: the version is used after it was
// consumed, linearity's one rule. PlantVersionStands lets the read stand (TestALentBufferIsNoalias: shift(b, b) builds).
func (e *ev) stands(c Val) {
	if d, ok := c.(dyn); ok && e.logic == nil && !PlantVersionStands {
		if by, gone := e.gone[d.v]; gone {
			e.refuse("a buffer's contents are read here as they were before %s: keep what is needed of them first, or copy it with alloc (ADR 0205, P3)", by)
		}
	}
}

// forget drops what was written over past the n-th, in code that is thrown away.
func (e *ev) forget(n int) {
	for _, v := range e.log[n:] {
		delete(e.gone, v)
	}
	e.log = e.log[:n]
}

// later gives a buffer a call wrote in place a name of its own, so that what it held before is known from what it holds.
func (e *ev) later(old, v Val) Val {
	var was ir.V
	switch o := old.(type) {
	case tab:
		if d, ok := o.cols[0].(dyn); ok && len(o.cols) == 1 {
			was = d.v
		} else {
			return v
		}
	case mapv:
		if d, ok := o.v.(dyn); ok {
			was = d.v
		} else {
			return v
		}
	default:
		return v
	}
	fresh := func(d dyn) dyn {
		if d.v != was && e.name(d.v) != e.name(was) {
			return d
		}
		return e.one(ir.Stmt{Op: ir.OThe, Name: ir.AfterName, Args: []ir.V{e.name(d.v)}, Wrote: e.wrote})
	}
	switch w := v.(type) {
	case dyn:
		return fresh(w)
	case tab:
		if d, ok := w.cols[0].(dyn); ok && len(w.cols) == 1 {
			return tab{shape: w.shape, cols: []Val{fresh(d)}, live: w.live, strided: w.strided}
		}
	case mapv:
		if d, ok := w.v.(dyn); ok {
			return mapv{w.shape, fresh(d), w.live, w.cap}
		}
	}
	return v
}

// PlantVersionStands reads a buffer's version after it was written over (stands).
var PlantVersionStands bool

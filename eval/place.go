package eval

import (
	"oroboros/ir"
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

// stands refuses a version that is written over.
func (e *ev) stands(c Val) {
	if d, ok := c.(dyn); ok && e.logic == nil {
		if by, gone := e.gone[d.v]; gone {
			e.refuse("a buffer's contents are read here as they were before %s: keep what is needed of them first, or copy it with alloc (ADR 0205, P3)", by)
		}
	}
}

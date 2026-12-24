package eval

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A HOST'S DOUBLE IS NO NUMBER UNTIL IT IS DECODED (numbers.md §6.3): the language's order and equality are ℚ's, and NaN is in no order and not itself, so an operation of the
// language is refused one and says how it is read. PlantHostDoubleANumber.
func (e *ev) noHostDouble(as ...Val) {
	if PlantHostDoubleANumber {
		return
	}
	for _, a := range as {
		if ty, ok := e.hostGiven(a); ok && e.tg.IsHostDouble(ty) {
			e.refuse("%s is the host's %s, which may be NaN or an infinity and is no number until it is read as one: `case num.of_double(%s) { 'some(x) -> …; 'none -> … }`, or the host's own operations",
				e.nameOf(a), core.ShowSet(ty), e.nameOf(a))
		}
	}
}

// PlantHostDoubleANumber lets the language's operations read a host's double, as `==` did (TestAHostsDoubleIsNoNumber).
var PlantHostDoubleANumber bool

// languageOperator are the operations of numbers and the relations, which read no host's double.
var languageOperator = map[string]bool{"+": true, "-": true, "*": true, "/": true, "%": true, "mod": true, core.QuoName: true,
	"=": true, "==": true, "<": true, "<=": true, ">": true, ">=": true}

// asDouble is an integer given where a double is wanted, F64's or the host's: round(F64, n), which is n where |n| ≤ 2⁵³, the rounding's own obligation. A literal at F64 is converted as it is written.
// So is a table's entry, where the table is written at a double's element.
func (e *ev) asDouble(a Val, ty string) Val {
	if el := core.ArrayElem(ty); el == core.F64Name || e.tg.IsHostDouble(el) {
		if g, ok := e.read(a).(graph); ok {
			vs, changed := make([]Val, len(g.vs)), false
			for i, x := range g.vs {
				vs[i] = e.asDouble(x, el)
				changed = changed || e.sortOf(vs[i]) != e.sortOf(x)
			}
			if changed {
				return graph{vs: vs}
			}
		}
		return a
	}
	host := e.tg.IsHostDouble(ty)
	if !host && ty != core.F64Name || e.sortOf(a) != "int" {
		return a
	}
	switch a.(type) {
	case lit, num:
		n, ok := intOf(a)
		if !host || !ok {
			return a
		}
		if f, exact := new(big.Rat).SetInt(n).Float64(); !exact || f != f {
			return a // refused, as at F64
		}
	}
	return e.one(ir.Stmt{Op: ir.ORound, Type: core.F64Name, Name: core.RoundNearest, Args: []ir.V{e.atom(a)},
		Src: core.App(core.Name(core.RoundName), core.Str(core.F64Name), e.said_("", []Val{a}).Kids[1], core.Str(core.RoundNearest))})
}

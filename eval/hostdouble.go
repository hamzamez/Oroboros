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

// noHostObject refuses a host's object at an operation of numbers, in the program's words: `go.as_int64(7) + 1` reached the IR's verifier, `W5: %1 is go.Int64 and flows into big+'s argument 1, which is big` (fixes-2026-12-24).
func (e *ev) noHostObject(op string, as []Val) {
	if PlantHostObjectANumber {
		return
	}
	for i, a := range as {
		if ty, ok := e.hostGiven(a); ok && ty != "" && ty != "string" && core.ArrayElem(ty) == "" && !e.languagesOwn(ty) && !e.tg.Agrees(ty, "int") && !e.tg.Agrees(ty, core.F64Name) {
			e.refuse("in argument %d of %s: %s is the host's %s, and a number is required here: only the host's functions read what the host made", i+1, core.ShowName(op), e.nameOf(a), core.ShowSet(ty))
		}
	}
}

// PlantHostObjectANumber gives a host's object to an operation of numbers, as before (TestAHostsObjectIsNoNumber).
var PlantHostObjectANumber bool

// PlantHostDoubleANumber lets the language's operations read a host's double, as `==` did (TestAHostsDoubleIsNoNumber).
var PlantHostDoubleANumber bool

// languageOperator are the operations of numbers and the relations, which read no host's double.
var languageOperator = map[string]bool{"+": true, "-": true, "*": true, "/": true, "%": true, "mod": true, core.QuoName: true,
	"=": true, "==": true, "<": true, "<=": true, ">": true, ">=": true}

// asDouble is an integer given where a double is wanted, F64's, a narrower format's or the host's: the inclusion of n, which is n where |n| ≤ 2⁵³, its own obligation (ir/include.go). A literal at F64 is converted as it is written, and a format's own numbers are what the
// host is owed beside it (owes).
// So is a table's entry, a record's field in one too: a table is a function, and one of integers given where one of doubles is wanted is that function followed by the inclusion. One written entry
// by entry has it at each, and a rule at its value. A table the program has made already is of integers, and is refused.
func (e *ev) asDouble(a Val, ty string) Val {
	float := func(ty string) bool { return ty == core.F64Name || core.IsF64Set(ty) && !PlantIntegerNoFloat }
	if el := core.ArrayElem(ty); float(el) || e.tg.IsHostDouble(el) || core.IsRecord(el) {
		switch t := e.read(a).(type) {
		case graph:
			vs, changed := make([]Val, len(t.vs)), false
			for i, x := range t.vs {
				if e.owesInclusion(x, el) {
					vs[i], changed = e.included(x, el), true
				} else {
					vs[i] = x
				}
			}
			if changed {
				return graph{vs: vs}
			}
		case rule:
			if PlantRuleNotIncluded || e.logic != nil {
				return a
			}
			owes := false
			func() {
				defer e.mayBeNone(t.n)()
				e.scratch(func() {
					i := e.b.Fresh()
					e.sorts[i] = "int"
					owes = e.owesInclusion(e.ruleAt(t, dyn{i}), el)
				})
			}()
			if owes {
				t.into = el
				return t
			}
		}
		return a
	}
	host := e.tg.IsHostDouble(ty)
	if !host && !float(ty) || e.sortOf(a) != "int" {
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
	return e.one(ir.Stmt{Op: ir.ORound, Type: core.F64Name, Name: ir.RoundIncluded, Args: []ir.V{e.atom(a)},
		Src: core.App(core.Name(core.RoundName), core.Str(core.F64Name), e.said_("", []Val{a}).Kids[1], core.Str(core.RoundNearest))})
}

// included is a table's entry in the element's set: an integer the double it is, and so each such field of a record.
func (e *ev) included(x Val, el string) Val {
	r, ok := e.read(x).(rec)
	if !ok || !core.IsRecord(el) {
		return e.asDouble(x, el)
	}
	vs := append([]Val(nil), r.vs...)
	labels, sets := core.RecordFields(el)
	for i, l := range labels {
		for j, n := range r.labels {
			if n == l {
				vs[j] = e.included(vs[j], sets[i])
			}
		}
	}
	return rec{r.labels, vs}
}

// tablesIncluded is a C struct's record with each table in it, at any depth, as the field's set has its entries; a number there is made its double where the struct is written (leaf).
func (e *ev) tablesIncluded(x Val, ty string) Val {
	r, ok := e.read(x).(rec)
	if !ok {
		return x
	}
	labels, sets := core.RecordFields(ty)
	var vs []Val
	for i, l := range labels {
		for j, n := range r.labels {
			if n != l || !core.IsRecord(sets[i]) && core.ArrayElem(sets[i]) == "" {
				continue
			}
			if vs == nil {
				vs = append(vs, r.vs...)
			}
			if core.IsRecord(sets[i]) {
				vs[j] = e.tablesIncluded(vs[j], sets[i])
			} else {
				vs[j] = e.asDouble(vs[j], sets[i])
			}
		}
	}
	if vs == nil {
		return x
	}
	return rec{r.labels, vs}
}

// owesInclusion is whether an entry is an integer where el says a double, or holds one there.
func (e *ev) owesInclusion(x Val, el string) bool {
	if r, ok := e.read(x).(rec); ok && core.IsRecord(el) {
		labels, sets := core.RecordFields(el)
		for i, l := range labels {
			for j, n := range r.labels {
				if n == l && e.owesInclusion(r.vs[j], sets[i]) {
					return true
				}
			}
		}
		return false
	}
	return e.sortOf(x) == "int" && (el == core.F64Name || core.IsF64Set(el) && !PlantIntegerNoFloat || e.tg.IsHostDouble(el))
}

// PlantRuleNotIncluded gives a host a table by a rule, or of records, with its integers as they are, as before (TestWholeNumbersInATableAreFloatsToC).
var PlantRuleNotIncluded bool

// PlantIntegerNoFloat gives a host its float an integer as it is, as before: the verifier refused what the program wrote, and named no line of it (TestAnIntegerIsADoubleWhereOneIsAsked).
var PlantIntegerNoFloat bool

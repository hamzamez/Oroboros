package eval

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// WHAT KIND OF THING A VALUE IS. A set's claim is first of a kind (an integer, a text, a truth value, a table, a record), which the value
// shows; then of a formula, which the logic decides. A variant's tag is an element of its set (ADR 0196), and a value of a relevant variant
// is used on every path (ADR 0043): both are read here, where a value meets a binder, a test or a join.

// sortOf is a value's kind where it is known, "" where not.
func (e *ev) sortOf(v Val) string {
	switch w := v.(type) {
	case lit:
		switch w.t.Kind {
		case core.KInt:
			return "int"
		case core.KStr:
			return "string"
		case core.KBool:
			return "bool"
		case core.KDec:
			return "num"
		}
	case num:
		return "int"
	case dyn:
		return e.sorts[w.v]
	case tab, rule, graph, seg:
		return "table"
	case length:
		return "int"
	case mapv, mapLit:
		return "map"
	case rec:
		return "record"
	case tup:
		return "tuple"
	case clo, glob: // written, or by its name
		return "function"
	}
	return ""
}

// PlantBigNoKind gives a target's integers of any size, what `decimal` and math/big take, no kind: anything passes for one, and `decimal(())` printed 0 (TestAnIntegerOfAnySizeIsAnInteger).
var PlantBigNoKind bool

// sortIn is the kind a set's elements are of.
func sortIn(ty string) string {
	switch {
	case ty == "int" || strings.HasPrefix(ty, "int "), ty == core.BigType && !PlantBigNoKind:
		return "int"
	case ty == "string" || ty == "bool":
		return ty
	case ty == core.NumType || ty == core.F64Name || strings.HasPrefix(ty, "fixed ") || core.IsF64Set(ty):
		return "num"
	case core.ArrayElem(ty) != "":
		return "table"
	case strings.HasPrefix(ty, "map "):
		return "map"
	case core.IsRecord(ty):
		return "record"
	case core.ProdTypes(ty) != nil:
		return "tuple"
	}
	return ""
}

// kindOf is sortIn, a handle's kind one of its own (ADR 0146).
func (e *ev) kindOf(ty string) string {
	if e.tg.HandleKind(ty) {
		return ty
	}
	// AN ADDRESS IS A KIND OF ITS OWN (ADR 0084 item 3, noaddress-2026-12-01): no value of another set is one, an integer's
	// included. 'some(1234567) at SetFilePointerEx's Option(ptr) reached the IR's verifier (W5). PlantAddressNoKind reads it so.
	if ty == "ptr" && !PlantAddressNoKind {
		return "ptr"
	}
	if _, ok := core.AddressOf(ty); ok { // of a process
		return ty
	}
	return sortIn(ty)
}

// PlantHandlesUnordered has every two kinds of handle apart, an inclusion declared or not (TestAnInterfaceIsItsBase).
var PlantHandlesUnordered bool

// PlantAddressNoKind gives an address no kind, as before: an integer passes for one to the IR (TestAProgramHasNoAddresses).
var PlantAddressNoKind bool

// apartBy is how a value of several is taken apart: a variant's by its cases, a tuple by its names.
func (e *ev) apartBy(t tup) string {
	if len(t.vs) == 0 {
		return ""
	}
	if sum, ok := e.prog.Sums[e.tagOf(t.vs[0])]; ok {
		var arms []string
		for _, c := range sum.Variants {
			arm := "'" + c.Name
			if len(c.Payload) > 0 {
				arm += "(x)"
			}
			arms = append(arms, arm+" -> …")
		}
		return fmt.Sprintf(": take it apart with `case … { %s }`", strings.Join(arms, "; "))
	}
	ns := make([]string, len(t.vs))
	for i := range ns {
		ns[i] = fmt.Sprintf("x%d", i+1)
	}
	return fmt.Sprintf(": take it apart with `(%s) = …`", strings.Join(ns, ", "))
}

// fits refuses a value of another kind than a set's.
func (e *ev) fits(v Val, ty, where string) {
	have, want := e.sortOf(v), e.kindOf(ty)
	if p, ok := v.(place); ok && p.of != nil { // a part of a buffer, b[lo:hi]
		have = "table"
	}
	if have != want && e.tg.AddressWithin(have, want) { // Address is contravariant (spec/processes.md §2)
		e.ended(kind_)
		return
	}
	// ONE KIND OF OBJECT MAY BE ANOTHER, `axiom IShellLinkW ⊆ IUnknown`: an object that has the one's functions has the other's (com-research §4)
	if have != want && e.tg.HandleKind(have) && e.tg.HandleKind(want) && e.tg.Subsumes(have, want) && !PlantHandlesUnordered {
		e.ended(kind_)
		return
	}
	// A FUNCTION IS OF A HOST'S SET WHERE THE HOST CALLS WHAT IS GIVEN THERE, `f ∈ browser.EventListener`, and of no other: `f ∈ browser.Event` was given one and said nothing
	// (claimends-2026-12-25). PlantFunctionAtAnySet.
	if set := e.prog.denotes(ty); have == "function" && want == "" && set != "any" && !PlantFunctionAtAnySet {
		if _, _, ok := e.tg.CallbackDecl(strings.TrimPrefix(set, core.CallbackPrefix)); ok || e.tg.IsEmptyInterface(set) {
			e.ended(kind_)
			return
		}
		if _, host := e.tg.Types[set]; host {
			want = set
		}
	}
	if have == "table" && want == "" { // a set of the host's that is its own name of such a table, the JVM's double_array of Array(F64)
		of := e.elementSort(e.peek(v))
		if of == "num" {
			of = core.F64Name
		}
		if of != "" && e.tg.Agrees("array "+of, ty) {
			e.ended(kind_)
			return
		}
	}
	if have == "" || want == "" || have == want || have == "int" && want == "num" {
		if have != "" && want != "" && want != "tuple" && want != "record" { // whose parts say more (ofSize, ofItsVariant)
			e.ended(kind_)
		}
		return
	}
	if e.tagOf(v) != "" || want == "tuple" && have == "record" {
		return
	}
	show := map[string]string{"int": "Int", "string": "String", "bool": "Bool", "num": "N", "table": "a table", "map": "a map",
		"record": "a record", "tuple": "a tuple", "function": "a function"}
	if show[have] == "" { // a handle's kind
		show[have] = core.ShowSet(have)
	}
	set, more := core.ShowSet(ty), ""
	if ty == core.BigType {
		set = "Int"
	}
	if have == "num" && where == "in argument 1 of decimal" {
		more = ": a number with a fraction has a numeral for each count of places, num.decimal(x, 2)"
	}
	// A VARIANT'S VALUE IS SAID AS ONE: an Option a host call answers, given where its payload is wanted, is held as its tag and its slots, and
	// was called "a tuple of 2"; it is a value of its set, which a `case` takes apart (the book's finding 342). PlantVariantSaidAsTuple.
	if t, ok := e.read(v).(tup); ok && len(t.vs) > 0 && have == "tuple" && !PlantVariantSaidAsTuple {
		if name := e.tagOf(t.vs[0]); name != "" {
			if _, ok := e.prog.Sums[name]; ok {
				panic(refusal{fmt.Sprintf("%s: the argument is a value of %s, a variant, but %s is required here%s",
					where, core.ShowSet(name), set, e.apartBy(t)), true, false, 0, false})
			}
		}
		if !PlantTupleCounted {
			more = e.apartBy(t)
		}
	}
	if n := e.nameOf(v); n == show[have] { // "a map is a map"
		panic(refusal{fmt.Sprintf("%s is %s, but %s is required here%s", where, n, set, more), true, false, 0, false})
	}
	panic(refusal{fmt.Sprintf("%s: %s is %s, but %s is required here%s", where, e.nameOf(v), show[have], set, more), true, false, 0, false})
}

// PlantFunctionAtAnySet asks nothing of a function given where a host's set is claimed, as before (TestAFunctionIsOfNoOtherSet).
var PlantFunctionAtAnySet bool

// sortStmt gives what a statement makes its kind.
func (e *ev) sortStmt(s *ir.Stmt) {
	set := func(k string) {
		if k != "" {
			for _, v := range s.Res {
				e.sorts[v] = k
			}
		}
	}
	switch s.Op {
	case ir.OAdd, ir.OSub, ir.OMul, ir.ONeg:
		for _, a := range s.Args {
			if e.sorts[a] == "num" {
				set("num")
				return
			}
		}
		set("int")
	case ir.ODiv, ir.ORem, ir.OMod, ir.OAnd, ir.OOr, ir.OXor, ir.ONot, ir.OShl, ir.OShr, ir.OPow, ir.OLen:
		set("int")
	case ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe:
		set("bool")
	case ir.OConst:
		set(e.sortOf(lit{s.Lit}))
		if len(s.Res) == 1 {
			if e.konst == nil {
				e.konst = map[ir.V]*core.Term{}
			}
			e.konst[s.Res[0]] = s.Lit
		}
	case ir.ORound, ir.OQuo:
		if s.Op == ir.ORound && sortIn(s.Type) == "int" {
			set("int")
		} else {
			set("num")
		}
	case ir.OThe:
		if k := sortIn(s.Type); k != "" {
			set(k)
		} else if len(s.Args) == 1 {
			set(e.sorts[s.Args[0]])
		}
	}
}

// ---- tags

// tagSets is each variant's set, by its tag's name.
func (p *Program) tagSets() map[string]string {
	if p.tags == nil {
		p.tags = map[string]string{}
		for key, s := range p.Sums {
			path := core.WordsOf(key)
			for _, v := range s.Variants {
				p.tags[path+core.TagSym(v.Name)+"#tag"] = key
			}
		}
	}
	return p.tags
}

// tagged is a tag's number, of its set.
func (e *ev) tagged(name string, v Val) Val {
	set, ok := e.prog.tagSets()[name]
	l, isLit := v.(lit)
	if !ok || !isLit || l.t.Kind != core.KInt {
		return v
	}
	return e.tagIn(set, l)
}

// tagIn is v as a tag of the set, v where it is no small integer.
func (e *ev) tagIn(set string, v Val) Val {
	l, isLit := v.(lit)
	if !isLit || l.t.Kind != core.KInt {
		return v
	}
	t := core.Int(l.t.Int)
	if e.prog.tagOf == nil {
		e.prog.tagOf = map[*core.Term]string{}
	}
	e.prog.tagOf[t] = set
	return lit{t}
}

// tagOf is the variant a value is a tag of, "" where it is of none or not known.
func (e *ev) tagOf(v Val) string {
	switch w := v.(type) {
	case lit:
		return e.prog.tagOf[w.t]
	case dyn:
		return e.tagsOf[w.v]
	}
	return ""
}

// PlantTagsOfTwoSetsShared joins two tags of one number into one, of the first's set (TestAPairOfTwoVariants).
var PlantTagsOfTwoSetsShared bool

// sameTags says two lists of values are tags of the same sets, or of none, one by one.
func (e *ev) sameTags(vs, ws []Val) bool {
	for i, v := range vs {
		if e.tagOf(v) != e.tagOf(ws[i]) {
			return false
		}
	}
	return true
}

// oneSet refuses a test of two variants' tags: two sets, whatever their shapes.
func (e *ev) oneSet(a, b Val) {
	x, y := e.tagOf(a), e.tagOf(b)
	if x != "" && y != "" && x != y {
		// a refusal of sort, which no argument changes, so a definition nothing calls owes it too (Kinds, ADR 0204):
		// `fn get(m ∈ Map(Int, Int), i ∈ Int) (Int) { case m[i] { 'x(n) -> n; 'y -> 7 } }` was accepted uncalled. PlantTagClashUnsorted.
		panic(refusal{fmt.Sprintf("a `case` takes apart a value of one variant, and this one tests a value of %s for a constructor of %s: two variants are two sets, whatever their shapes (ADR 0196)",
			core.ShowName(x), core.ShowName(y)), !PlantTagClashUnsorted, false, 0, false})
	}
}

// onlyTag says two tags are of one set that has one case, so they are one (ADR 0331).
func (e *ev) onlyTag(a, b Val) bool {
	x := e.tagOf(a)
	if x == "" || x != e.tagOf(b) {
		return false
	}
	n := 0
	for _, set := range e.prog.tagSets() {
		if set == x {
			n++
		}
	}
	return n == 1
}

// ---- relevance

// owing marks a relevant variant's value: what it is bound to is used on every path.
func (e *ev) owing(v Val) Val {
	if t, ok := v.(tup); ok && len(t.vs) > 0 {
		if t.rel == nil {
			t.rel = &relevance{}
		}
		return t
	}
	return v
}

func (e *ev) owed(v Val) bool {
	return len(owes(v)) > 0
}

// labels refuses a record whose labels are not its set's (data.md §4.2).
func (e *ev) labels(r rec, ty, where string) {
	ls, _ := core.RecordFields(ty)
	has := func(xs []string, l string) bool {
		for _, x := range xs {
			if x == l {
				return true
			}
		}
		return false
	}
	for _, l := range r.labels {
		if !has(ls, l) {
			e.refuse("a value of %s gives %s, which is not among its labels (data.md §4.2, X3)%s", core.ShowSet(ty), l, where)
		}
	}
	for _, l := range ls {
		if !has(r.labels, l) {
			e.refuse("a value of %s gives no %s (data.md §4.2, X2): a record is total on its labels; a default is `zero(T) with { … }`%s", core.ShowSet(ty), l, where)
		}
	}
}

// shared refuses a table other names have at a parameter the call may write (ADR 0191), and makes one made where it stands the
// call's own.
func (e *ev) shared(name string, p emit.Prim, as []Val, ts []Exp) {
	for i, a := range as {
		if i >= len(ts) || !e.tg.MayWriteGiven(p, i) {
			continue
		}
		switch w := a.(type) {
		case tab:
			if w.live {
				continue
			}
		case rule, graph:
			if _, named := ts[i].(Var); !named {
				// A TABLE MADE WHERE IT STANDS IS THE CALL'S OWN (unwritten-2026-11-29), so it is made for the call: a literal of
				// constants is otherwise static data, the one copy every equal literal reads, and a call that writes it wrote theirs.
				// `silent.fill(utf8_encode("...."), "abcd")` then `utf8_encode("....")[0]` printed 97 on Go (the book's finding 341,
				// wrong-answers.md). PlantWrittenLiteralShared.
				if g, ok := w.(graph); ok && !PlantWrittenLiteralShared {
					as[i] = e.ownTable(g)
				}
				continue
			}
		case mapv, mapLit: // a map as a table (underwrite-2026-12-23): it was handed over, and `len(m)` after answered what the call had left
			if m, ok := w.(mapv); ok && m.live || PlantFrozenMapWritten {
				continue
			}
			if _, named := ts[i].(Var); !named {
				continue // made where it stands, the call's own
			}
			e.refuse("argument %d of %s is a map the call may write: it is not pure, and its declaration does not say it is left as it was (ADR 0191). "+
				"A map is immutable, and every other name of it would see the write: declare it `ensure m' == m` where the host says so, or give it a map of its own, `var m := …`",
				i+1, core.ShowName(name))
		default:
			continue
		}
		e.refuse("argument %d of %s is a table the call may write: it is not pure, and its declaration does not say it is left as it was (ADR 0191). "+
			"A table is immutable, and every other name of it would see the write: %s", i+1, core.ShowName(name),
			fmt.Sprintf("declare it `ensure x' == x` where the host says so, or lend it, `inout`; or give it a buffer, or a copy"))
	}
}

// PlantFrozenMapWritten gives a finished map to a call that may write it, as before (TestAMapACallMayWriteIsNotGivenFinished).
var PlantFrozenMapWritten bool

// ofVariant gives what a constructor makes its tag's set.
func (e *ev) ofVariant(def string, v Val) Val {
	t, ok := v.(tup)
	if !ok || def == "" || len(t.vs) == 0 || e.prog.tagSets()[def+"#tag"] == "" {
		return v
	}
	if e.tagOf(t.vs[0]) == "" {
		t.vs[0] = e.tagged(def+"#tag", t.vs[0])
	}
	t.of = e.prog.tagSets()[def+"#tag"]
	return t
}

// unrun is whether argument j of a call is a function its host may never call: a callback whose count's lower end is 0 (ADR 0143).
func (e *ev) unrun(a App, j int) bool {
	g, ok := a.F.(Glob)
	if !ok || PlantCallbackUseCountedEval {
		return false
	}
	p, ok := e.tg.Prims.Get(g.Name)
	if !ok || j >= len(p.Args) || !ir.CallbackParams(p)[j] {
		return false
	}
	d, _, ok := e.tg.CallbackDecl(strings.TrimPrefix(p.Args[j], core.CallbackPrefix))
	return ok && !d.AtLeastOnce
}

// PlantCallbackUseCountedEval counts a use in a callback a host may never call (TestACallbackDuringACallIsDecidedUnderItsClaim).
var PlantCallbackUseCountedEval bool

// PlantCasePartsOwed owes the parts a case's pattern binds as any binder (TestADecidedTestIsDecidedInItsArm).
var PlantCasePartsOwed bool

// PlantTagClashUnsorted makes a test of two variants' tags a refusal of a value, not of sort, so a definition nothing calls is not
// refused for it (TestAVariantsTagIsNoOthers).
var PlantTagClashUnsorted bool

// PlantEveryPathOneArm counts a use in one arm of a choice as a use on every path (TestTheEvaluatorsRelevanceIsUsages).
var PlantEveryPathOneArm bool

// ownTable is a table of g's elements made here, for one call: never static data, which every equal literal shares.
func (e *ev) ownTable(g graph) tab {
	shape := e.element(g)
	cols := make([]Val, len(atoms(shape)))
	for c := range cols {
		as := make([]ir.V, len(g.vs))
		for i, x := range g.vs {
			as[i] = e.atom(like(shape, x)[c])
		}
		cols[c] = e.one(ir.Stmt{Op: ir.OArray, Args: as})
	}
	return tab{shape: shape, cols: cols}
}

// PlantWrittenLiteralShared gives a call that may write it a literal's static data, as before (TestALiteralACallWritesIsItsOwn).
var PlantWrittenLiteralShared bool

// PlantVariantSaidAsTuple calls a variant's value given where another set is wanted a tuple, as before (TestAVariantGivenForItsPayloadIsSaid).
var PlantVariantSaidAsTuple bool

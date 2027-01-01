package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// fitsWithin asks what fits asks of a value, of what is in it: `m ∈ Map(String, Int)` is no map of integers, and Array(String) no table of them. What a
// literal holds is here, and what a table the program has holds is known once it is typed, so that is claimed of the IR (ir/sorts.go).
func (e *ev) fitsWithin(v Val, ty, where string) {
	if e.logic != nil || ir.PlantInnerKindsUnasked {
		return
	}
	ty = asTable(e.tg.UnfoldType("", ty))
	el := core.ArrayElem(ty)
	k, x, isMap := core.MapTypes(ty)
	isKey := false
	inner := func(v Val, ty, in string) {
		at := "[]"
		if strings.HasPrefix(in, "in row") {
			at = "[v]"
		}
		if strings.HasPrefix(in, "in row") && isKey {
			at = "[k]"
		}
		defer func(was asked) { e.on = was }(e.into(at))
		if PlantInnerSizesUnasked {
			e.fits(v, ty, where+": "+in)
			e.fitsWithin(v, ty, where+": "+in)
			return
		}
		e.ofKind(v, ty, where+": "+in) // its size and its parts too: `array { (1, 2, 3) }` is no Array((Int, Int))
	}
	claims := func(v Val, ty string) {
		if d, ok := v.(dyn); ok && d.v >= 0 {
			e.b.OwesSortFor(d.v, ty, where+": "+e.nameOf(v), e.line, e.ends(kinds_))
		}
	}
	v = e.read(v)
	if w, ok := v.(rule); ok && e.answering && el != "" {
		v = e.table(w) // whose element the typing sees, with the loops and the choices in it
	}
	switch w := v.(type) {
	case absent: // an entry of a table that has none
		e.nothingIn("")
		if el != "" {
			e.nothingIn("[]")
		}
	case graph:
		if el == "" {
			return
		}
		if len(w.vs) == 0 {
			e.nothingIn("[]")
		}
		for i, y := range w.vs {
			inner(y, el, fmt.Sprintf("in the entry at index %d of a table", i))
		}
	case rule:
		// (whose elements are of a variant, a set of no one kind, as any: `Array(Option(Int))` was given `array { 'some("a") : k ∈ 0..n }`)
		// and a set of the host's, whose values are of its own type: C's float, given what a rule rounds to one, was asked of nobody (the raylib session's wall 43)
		says := el != "" && (e.kindOf(el) != "" || e.isVariant(el) && !PlantRuleOfVariantsUnasked || el != "any" && !e.isVariant(el) && core.ArrayElem(el) == "" && !PlantRuleOfHostsUnasked)
		if n, ok := w.n.(lit); ok && el != "" && n.t.Kind == core.KInt && n.t.Int <= 0 && !PlantEmptyRuleUnsaid {
			e.nothingIn("[]") // as a table written with no entries (the raylib session's wall 48)
		} else if ok && says && n.t.Kind == core.KInt && n.t.Int > 0 {
			var y Val
			e.scratch(func() { y = e.ruleElement(w, integer(0).(lit)) })
			inner(y, el, "in the entry at index 0 of a table")
		} else if !ok && says && e.on.no != 0 && !PlantRuleKindUnasked {
			// A RULE IS A TABLE THOUGH NO TABLE IS MADE OF IT, and its entry at an index nobody knows is what each is: one whose length alone was read, or an entry, was of
			// strings where numbers were claimed, or numbers where strings were, and nothing was said (claimends-2026-12-25).
			var y Val
			e.scratch(func() {
				i := e.b.Fresh()
				e.sorts[i] = "int"
				y = e.ruleAt(w, dyn{i})
			})
			inner(y, el, "in an entry of a table")
		}
	case seg:
		e.fitsWithin(w.b, ty, where)
	case tab:
		e.variantsWithin(v, w.shape, el, where)
		cs := core.ProdTypes(el)
		if flat := e.asItLies(w, ty); flat != ty { // each part's end is the one column's
			for _, l := range e.prog.columnsOf(el, "[]") {
				for _, over := range l.over {
					was := e.into(over)
					e.ended(kind_)
					e.on = was
				}
				was := e.into(l.path)
				claims(w.cols[0], flat)
				e.on = was
			}
		} else if leaves := e.prog.columnsOf(el, "[]"); len(leaves) == len(w.cols) && (len(leaves) > 1 || core.IsRecord(el) && !PlantOneFieldIsTheRecord) && !PlantInnerSizesUnasked {
			for i, c := range w.cols {
				for _, over := range leaves[i].over {
					was := e.into(over)
					e.ended(kind_)
					e.on = was
				}
				was := e.into(leaves[i].path)
				switch leaves[i].set {
				case "": // the tag, whose variant is ofItsVariant's
				case core.UnitType:
					e.ended(kind_)
				default:
					claims(c, "array "+leaves[i].set)
				}
				e.on = was
			}
		} else if flat := !slices.ContainsFunc(cs, func(c string) bool {
			_, sum := e.prog.variant(c)
			return sum || core.IsRecord(c) || core.ProdTypes(c) != nil
		}); flat && len(cs) > 1 && !PlantInnerSizesUnasked {
			e.refuse("%s: %s is a table of rows of %d values, but %s is required here, of %d", where, e.nameOf(v), len(w.cols), core.ShowSet(ty), len(cs))
		} else if len(w.cols) == 1 && el != "" {
			claims(w.cols[0], ty)
		}
	case mapv:
		if isMap {
			e.variantsWithin(v, w.shape, x, where)
			claims(w.v, ty)
		}
	case dyn: // of a kind the evaluator knows, and what is in it the typing
		if (isMap || el != "") && !PlantKindLeftUnasked {
			claims(w, ty)
		}
	case mapLit:
		if !isMap {
			return
		}
		if len(w.rows) == 0 {
			e.nothingIn("[k]")
			e.nothingIn("[v]")
		}
		for i, r := range w.rows {
			isKey = true
			inner(r[0], k, fmt.Sprintf("in row %d of a map", i+1))
			isKey = false
			inner(r[1], x, fmt.Sprintf("in row %d of a map", i+1))
		}
	}
}

// variantsWithin asks that the variants a table's or a map's rows hold, which its shape remembers, are those of the set claimed of them: a tag's column is of integers, and a table of one variant's
// values was taken for a table of another's by a header that read its length alone (ADR 0196).
func (e *ev) variantsWithin(v, shape Val, ty, where string) {
	if e.logic != nil || PlantRowsVariantUnasked {
		return
	}
	ty = e.prog.denotes(asTable(ty))
	vr, sum := e.prog.variant(ty)
	switch t := shape.(type) {
	case tup:
		if !sum {
			if t.of != "" && t.of != plainProduct && len(core.ProdTypes(ty)) > 0 {
				e.refuse("%s: %s holds %s, but values of %s are required here", where, e.nameOf(v), e.shapeSaid(t), core.ShowSet(ty))
			}
			if cs := core.ProdTypes(ty); len(cs) == len(t.vs) {
				for i, c := range cs {
					e.variantsWithin(v, t.vs[i], c, where)
				}
			}
			return
		}
		head, _, applied := core.Applied(ty)
		if !applied {
			head = ty
		}
		if t.of != "" && t.of != head {
			e.refuse("%s: %s holds %s, but values of %s are required here", where, e.nameOf(v), e.shapeSaid(t), core.ShowSet(ty))
		}
		for j, s := range vr.slots {
			if j+1 < len(t.vs) && !vr.unit[j] {
				e.variantsWithin(v, t.vs[j+1], s, where)
			}
		}
	case rec:
		ls, ts := core.RecordFields(ty)
		for i, l := range ls {
			if j := slices.Index(t.labels, l); j >= 0 {
				e.variantsWithin(v, t.vs[j], ts[i], where)
			}
		}
	}
}

// PlantRowsVariantUnasked asks nothing of which variant the rows of a table or a map hold (TestATagReadBackIsOfItsSet).
var PlantRowsVariantUnasked bool

// PlantRuleOfHostsUnasked asks nothing of a rule's element where the set is a host's, as before (TestARulesEntriesAreOfTheirKind).
var PlantRuleOfHostsUnasked bool

// rowPart is one of the tables a table of rows is held as: the set of what it holds, "" of a variant's tag, the part of the row it is, and the parts it is the first of.
type rowPart struct {
	set, path string
	over      []string
}

// columnsOf are the columns of rows in el, a pair's parts in turn, a record's by its labels' order and a variant's tag and slots.
func (p *Program) columnsOf(el, path string) (out []rowPart) {
	var over []string
	var in func(ty, path string)
	in = func(ty, path string) {
		ty = p.denotes(asTable(ty))
		if v, ok := p.variant(ty); ok {
			out, over = append(out, rowPart{"", path, append(over, path)}), nil
			for j, s := range v.slots {
				if v.unit[j] {
					s = core.UnitType
				}
				at := path
				if len(v.of[j]) > 0 {
					at += "'" + v.of[j][0].name
				}
				in(s, at)
			}
			return
		}
		if core.IsRecord(ty) {
			over = append(over, path)
			ls, ts := core.RecordFields(ty)
			for i, l := range ls {
				in(ts[i], path+"."+l)
			}
			return
		}
		if cs := core.ProdTypes(ty); len(cs) > 0 {
			over = append(over, path)
			for i, c := range cs {
				in(c, fmt.Sprintf("%s.%d", path, i+1))
			}
			return
		}
		out, over = append(out, rowPart{ty, path, over}), nil
	}
	in(el, path)
	return out
}

// ofSize asks that a product is of as many parts as its set, and a record of its set's labels. The rest of a value's kind is asked part by part, and a part more or less
// was asked by nobody where nothing read it (consargs-2026-12-23).
func (e *ev) ofSize(v Val, ty, where string) {
	if e.logic != nil || PlantInnerSizesUnasked {
		return
	}
	switch w := e.read(v).(type) {
	case tup:
		if _, sum := e.prog.variant(ty); sum || w.variantOf(e) != "" && w.variantOf(e) != plainProduct {
			return
		}
		if cs := core.ProdTypes(ty); cs != nil && len(cs) != len(w.vs) {
			e.refuse("%s: %s is of %d values, but %s is required here, of %d", where, e.nameOf(v), len(w.vs), core.ShowSet(ty), len(cs))
		} else if cs != nil {
			e.ended(kind_)
		}
	case rec:
		if core.IsRecord(ty) {
			e.labels(w, ty, "")
			e.ended(kind_)
		}
	}
}

// PlantRuleOfVariantsUnasked asks nothing of the entries of a rule where the set they are said to be of is a variant's, as before (TestARulesEntriesAreOfTheirKind).
var PlantRuleOfVariantsUnasked bool

func (e *ev) isVariant(ty string) bool {
	_, ok := e.prog.variant(e.prog.denotes(ty))
	return ok
}

// PlantRuleKindUnasked asks nothing of the entries of a table given by a rule whose length is not known, as before (TestARulesEntriesAreOfTheirKind).
var PlantRuleKindUnasked bool

// PlantInnerSizesUnasked asks nothing of how many parts a value in a table, a map or a payload has, as before (TestAProductIsOfItsSetsSize).
var PlantInnerSizesUnasked bool

// ofKind asks that v is of ty's kind, by recursion on the set: a variant's slots each of its payload's, whatever the tag, a product's and a record's
// parts each of its own, and a table's or a map's contents (fitsWithin). It is the part of v ∈ ty that needs no proof, so it is asked where nothing is read.
func (e *ev) ofKind(v Val, ty, where string) {
	if e.logic != nil || ty == "" {
		return
	}
	ty = e.prog.denotes(asTable(ty))
	if ty == core.UnitType { // held as itself or, through a host or a join, as 0
		if k := e.sortOf(v); k != "" && k != "int" && k != "tuple" {
			e.refuse("%s: %s is %s, but () is required here", where, e.nameOf(v), e.setOfVal(v))
		} else if k != "" {
			e.ended(kind_)
		}
		return
	}
	e.ofItsVariant(v, ty, where)
	switch w := e.read(v).(type) {
	case absent:
		e.ended(kinds_)
		e.ended(whole_)
		return
	case tup:
		if vr, ok := e.prog.variant(ty); ok {
			for j, s := range vr.slots {
				if vr.unit[j] {
					s = core.UnitType
				}
				if len(w.vs) == len(vr.slots)+1 && len(vr.of[j]) > 0 {
					was := e.into("'" + vr.of[j][0].name)
					e.ofKind(w.vs[j+1], s, where+", '"+vr.of[j][0].name)
					e.on = was
				}
			}
			return
		}
		if cs := core.ProdTypes(ty); cs != nil && len(cs) == len(w.vs) {
			e.ended(kind_)
			for i, c := range cs {
				was := e.into(fmt.Sprintf(".%d", i+1))
				e.ofKind(w.vs[i], c, fmt.Sprintf("%s.%d", where, i+1))
				e.on = was
			}
			return
		}
		e.ofSize(v, ty, where)
	case rec:
		if ls, ts := core.RecordFields(ty); core.IsRecord(ty) {
			e.ofSize(v, ty, where)
			for i, l := range ls {
				for j, n := range w.labels {
					if n == l {
						was := e.into("." + l)
						e.ofKind(w.vs[j], ts[i], where+"."+l)
						e.on = was
					}
				}
			}
			return
		}
		if _, ok := e.tg.Objects[ty]; ok { // the program's own, by its methods
			e.isObject(w, ty, where+": this is")
			e.ended(kind_)
			return
		}
	}
	e.fits(v, e.tg.UnfoldType("", ty), where)
	e.fitsWithin(v, ty, where)
	if ty != "any" && !ir.PlantHeaderTakesAnyObject { // a parameter whose set is not said claims nothing
		e.hostsOwn(v, ty, where)
	}
	e.kindLeft(v, ty, where)
}

// rowsOneSort asks a literal map's rows that its keys are of one sort, and its values, as a literal table's entries are.
func (e *ev) rowsOneSort(rows [][2]Val) {
	if ir.PlantInnerKindsUnasked {
		return
	}
	ks, xs := make([]Val, len(rows)), make([]Val, len(rows))
	for i, r := range rows {
		ks[i], xs[i] = r[0], r[1]
		e.keyKind(r[0])
	}
	e.ofOneSort(ks, "a map's keys are of one sort, and the key of its row")
	e.ofOneSort(xs, "a map's values are of one sort, and the value of its row")
}

// PlantOneFieldIsTheRecord claims the one column of a table of one-field records at the record's set, as before: under a tag such a table was refused (TestATableOfOneFieldRecords).
var PlantOneFieldIsTheRecord bool

// PlantEmptyRuleUnsaid leaves the claims of the entries of a rule that has none to nobody (TestAnEmptyRuleIsATable).
var PlantEmptyRuleUnsaid bool

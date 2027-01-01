package eval

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A SET A CALL LEAVES OUT IS THE WHOLE SORT OF WHAT STANDS IN IT (ADR 0066 item 2): `push(t, n, x)` is `push(Int, t, n, x)` where t holds integers. The header's sets are matched with the arguments, first
// order: S against a value is the value's sort, Array(S) against a table the sort of its elements, and a record's and a tuple's parts each their own. Two sorts have no common element, so what is found is one,
// and it is read off what the values are and nothing the prover knows: a better compiler finds the same. A caller who claims more writes the set.

// PlantLeftOutFirstWins takes the first sort found and asks nothing of the rest (TestASetLeftOutIsTheSort).
var PlantLeftOutFirstWins bool

// setGap stands where a call's set would, which it leaves out.
type setGap struct{}

// PlantLeftOutUnsaid says nothing of the set a refused call left out (TestASetLeftOutIsTheSort).
var PlantLeftOutUnsaid bool

// setLeftOut is what a refusal of a call says more where the function is at a sort because a call wrote no set: what is false of every number may hold of the few the program has.
// It is said of a condition that names the set: one over `elems(t)` is the same at a smaller one.
func (e *ev) setLeftOut(of, cond string) string {
	s, ok := e.prog.atSort[of]
	words := strings.FieldsFunc(cond, func(r rune) bool { return strings.ContainsRune(" (),:", r) })
	if !ok || PlantLeftOutUnsaid || !slices.Contains(words, core.ShowSet(s)) {
		return ""
	}
	return " (a call that leaves its set out is at the whole sort, " + core.ShowSet(s) + "; a smaller set may be written first)"
}

// gaps is how many arguments a call given n is to have, and the place of each it gives: with a gap for each set, where it leaves them all out.
func (e *ev) gaps(f Val, n int) (int, func(int) int) {
	same := func(i int) int { return i }
	name, takes := e.familyCalled(f)
	if name == "" {
		return n, same
	}
	at := e.prog.familyAt(name)
	if len(at) == 0 || n != takes-len(at) {
		return n, same
	}
	ps := e.p.Sigs[name].Packs
	set := map[int]bool{}
	for _, i := range at { // its place as written, a record of functions before it one argument
		for _, p := range ps {
			if p.At < i {
				i -= len(p.Paths) - 1
			}
		}
		set[i] = true
	}
	var place []int
	for i := 0; i < n+len(at); i++ {
		if !set[i] {
			place = append(place, i)
		}
	}
	return n + len(at), func(i int) int { return place[i] }
}

// withGaps is a call's arguments, with a gap for each set it leaves out.
func (e *ev) withGaps(f Val, given []Val) []Val {
	n, place := e.gaps(f, len(given))
	if n == len(given) {
		return given
	}
	as := gapped(n)
	for i, a := range given {
		as[place(i)] = a
	}
	return as
}

// gapped is n arguments, none given yet.
func gapped(n int) []Val {
	as := make([]Val, n)
	for i := range as {
		as[i] = setGap{}
	}
	return as
}

// PlantLentRecordUnread finds no set of a record that is lent, as before (TestALentRecordSaysItsSets).
var PlantLentRecordUnread bool

// leftOut are the sets of a family's call that wrote none, by their parameters' places.
func (e *ev) leftOut(name string, sig *core.Sig, at []int, as []Val) []Val {
	is := map[string]bool{}
	for _, i := range at {
		is[sig.Params[i].Name] = true
	}
	type found struct{ ty, by string }
	of := map[string]found{}
	var match func(ty string, x sample, by string)
	match = func(ty string, x sample, by string) {
		if !PlantLentRecordUnread { // a record lent is a cell of the record's set
			ty = strings.TrimPrefix(ty, "cell ")
		}
		switch {
		case is[ty]:
			s := e.sortLike(x)
			was, before := of[ty]
			if s == "" || before && PlantLeftOutFirstWins {
				return
			}
			if before && was.ty != s {
				e.refuse("%s is left out of this call, and it is %s by %s and %s by %s: no one set is both", core.ShowName(ty), core.ShowSet(was.ty), core.ShowName(was.by), core.ShowSet(s), core.ShowName(by))
			}
			if !before {
				of[ty] = found{s, by}
			}
		case core.ArrayElem(ty) != "":
			e.elementsSeen(x, func(y sample) { match(core.ArrayElem(ty), y, by) })
		case core.ProdTypes(ty) != nil:
			ps := core.ProdTypes(ty)
			if t, ok := x.v.(tup); ok && len(t.vs) == len(ps) {
				for j, p := range ps {
					match(p, sample{e.read(t.vs[j]), ""}, by)
				}
			} else if qs := core.ProdTypes(x.ty); len(qs) == len(ps) {
				for j, p := range ps {
					match(p, sample{nil, qs[j]}, by)
				}
			}
		case core.IsRecord(ty):
			ls, tys := core.RecordFields(ty)
			given := map[string]sample{}
			if r, ok := x.v.(rec); ok {
				for k, m := range r.labels {
					given[m] = sample{e.read(r.vs[k]), ""}
				}
			}
			ms, qs := core.RecordFields(x.ty)
			for k, m := range ms {
				given[m] = sample{nil, qs[k]}
			}
			for j, l := range ls {
				if y, ok := given[l]; ok {
					match(tys[j], y, by+"."+l)
				}
			}
		}
	}
	out := append([]Val(nil), as...)
	for i, q := range sig.Params {
		if !is[q.Name] && q.Arrow == nil {
			match(q.Type, sample{e.read(as[i]), ""}, q.Name)
		}
	}
	for _, i := range at {
		n := sig.Params[i].Name
		f, ok := of[n]
		if !ok {
			e.refuse("%s's set %s is left out of this call, and nothing given says which it is: write it, %s(%s, …)", core.ShowName(name), core.ShowName(n), core.ShowName(name), core.ShowName(n))
		}
		out[i] = set{f.ty}
	}
	return out
}

// sample is what is known of what a value is: the value, or, of an element of a table that is only declared, its set.
type sample struct {
	v  Val
	ty string
}

func (e *ev) sortLike(x sample) string {
	if x.ty != "" {
		return e.wholeOf(x.ty)
	}
	return e.wholeSort(x.v)
}

// elementsSeen gives see what a table's elements are like: by its declared set where it has one, each of a literal's, and of any other the one shape they have.
func (e *ev) elementsSeen(x sample, see func(sample)) {
	if x.ty != "" {
		if el := core.ArrayElem(x.ty); el != "" {
			see(sample{nil, el})
		}
		return
	}
	switch v := x.v.(type) {
	case seg:
		e.elementsSeen(sample{e.read(v.b), ""}, see)
	case graph:
		for _, y := range v.vs {
			see(sample{e.read(y), ""})
		}
	case tab:
		if el := core.ArrayElem(e.tableTypeOf(v)); e.wholeOf(el) != "" {
			see(sample{nil, el})
			return
		}
		leaves := append([]Val(nil), atoms(v.shape)...)
		for i := range leaves {
			if len(leaves) == len(v.cols) {
				leaves[i] = leafOf{core.ArrayElem(ofZeros(e.leafSort(v.cols[i])))}
			}
		}
		see(sample{with(v.shape, leaves), ""})
	case rule:
		e.scratch(func() {
			k := e.b.Fresh()
			e.sortIs(k, "int")
			see(sample{e.read(e.ruleAt(v, dyn{k})), ""})
		})
	}
}

// wholeOf is the sort of a set's values, "" where that is not one the language writes.
func (e *ev) wholeOf(ty string) string {
	if el := core.ArrayElem(ty); el != "" {
		if s := e.wholeOf(el); s != "" {
			return "array " + s
		}
		return ""
	}
	parts := func(ps []string) []string {
		out := make([]string, len(ps))
		for i, p := range ps {
			if out[i] = e.wholeOf(p); out[i] == "" {
				return nil
			}
		}
		return out
	}
	if ps := core.ProdTypes(ty); ps != nil {
		if ps = parts(ps); ps != nil {
			return "prod(" + strings.Join(ps, ", ") + ")"
		}
		return ""
	}
	if ls, ps := core.RecordFields(ty); ps != nil {
		return recordOf(ls, parts(ps))
	}
	switch s := sortIn(ty); s {
	case "int", "string", "bool":
		return s
	case "":
		if _, ok := e.prog.variant(ty); ok && !strings.Contains(ty, "(") || e.tg.HandleKind(ty) {
			return ty
		}
	}
	return ""
}

// recordOf is a record's set by its labels and theirs, "" where one of theirs is not known.
func recordOf(ls, tys []string) string {
	if tys == nil {
		return ""
	}
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = l + ": " + tys[i]
	}
	return "record{" + strings.Join(parts, "; ") + "}"
}

// wholeSort is the greatest set of a value's kind, "" where it is not known. A number that is no integer is of N or of F64, and which is a representation, so the call writes it.
func (e *ev) wholeSort(v Val) string {
	v = e.read(v)
	if s := e.tagOf(v); s != "" {
		if _, applied := e.prog.variant(s); applied {
			return s
		}
		return ""
	}
	all := func(vs []Val) []string {
		out := make([]string, len(vs))
		for i, x := range vs {
			if out[i] = e.wholeSort(x); out[i] == "" {
				return nil
			}
		}
		return out
	}
	switch w := v.(type) {
	case tup:
		if s := w.variantOf(e); s != plainProduct { // of one with parameters, 'none says nothing of them
			if _, ok := e.prog.variant(s); s != "" && ok {
				return s
			}
			return ""
		}
		if ps := all(w.vs); ps != nil {
			return "prod(" + strings.Join(ps, ", ") + ")"
		}
	case rec:
		return recordOf(w.labels, all(w.vs))
	case leafOf:
		return w.ty
	case dyn:
		return ofZeros(e.leafSort(w))
	default:
		switch s := e.sortOf(v); s {
		case "int", "string", "bool":
			return s
		case "table":
			el, two := "", false
			e.elementsSeen(sample{v, ""}, func(x sample) {
				s := e.sortLike(x)
				el, two = s, two || el != "" && s != el
			})
			if el != "" && !two {
				return "array " + el
			}
		}
	}
	return ""
}

// leafOf stands for a leaf of a table's elements, of the sort ty.
type leafOf struct{ ty string }

// A BUFFER OF ZEROS HOLDS INTEGERS UNTIL A STORE SAYS OTHERWISE. `array { 0 : … }` is made with no fill and 0 is of ℤ and of N, so what it holds was known of nobody before the first store, and a loop's
// invariant asked before its first round, `sort.count(b, m, x) == 0`, had no set to be of (sortany-2026-12-29). zerosSort is its sort till then. PlantZerosOfNoSort says nothing of it.
const zerosSort = "array #zeros"

// PlantKeysOfNoSort says nothing of what a map's keys are, as before (TestASetLeftOutIsTheSort).
var PlantKeysOfNoSort bool

// PlantKeysAreIntegers has every map's keys be integers, as before (TestAMapsWordsAreSorted).
var PlantKeysAreIntegers bool

// mapFrom is the sort a map from k's has here, "" where that is not known: k alone, for what it goes to is its shape's to say.
func mapFrom(k string) string {
	if k != "int" && k != "string" {
		return ""
	}
	return "map " + k
}

// keysOf is the sort of a map's keys, which are integers or texts (ADR 0189): its type's, or that of the first key put in it.
func (e *ev) keysOf(m ir.V) string {
	if PlantKeysAreIntegers {
		return "int"
	}
	if k, _, ok := core.MapTypes(e.b.Declared(m)); ok {
		if s := sortIn(k); s != "" {
			return s
		}
	}
	return strings.TrimPrefix(e.leafSort(dyn{m}), "map ")
}

// PlantColumnOfNoSort says nothing of a table given by a rule or written out in one arm of a choice, as before: `sort.by(all, …)` of what `if`, or a definition's Option, gave had to be given its set
// (TestASetLeftOutIsTheSort).
var PlantColumnOfNoSort bool

// PlantZerosOfNoSort is the fault (TestABufferOfZerosHoldsIntegers).
var PlantZerosOfNoSort bool

// ofZeros is the set left out for s, a buffer of zeros' being Int's.
func ofZeros(s string) string { return strings.ReplaceAll(s, "#zeros", "int") }

// rightSorts refuses a function of the logic given a value of another sort than its header says, where both are known: a call that runs is refused so, and a claim said of a table of texts what is defined of one of
// integers. PlantLogicSortUnasked takes it.
func (e *ev) rightSorts(name string, as []Val) {
	sig := e.p.Sigs[name]
	if sig == nil || len(sig.Params) != len(as) || PlantLogicSortUnasked {
		return
	}
	for i, q := range sig.Params {
		if q.Arrow != nil {
			continue
		}
		if want, got := e.wholeOf(q.Type), e.wholeSort(as[i]); want != "" && got != "" && want != got {
			e.refuse("%s's %s: %s is %s, but %s is required here", core.ShowName(name), core.ShowName(q.Name), e.showVal(as[i]), core.ShowSet(got), core.ShowSet(want))
		}
	}
}

// PlantLentTableIsItsElement takes a table lent to a definition for one element of it, as before: `sort.alike(was, h, n)` in a definition proven by itself had no set to be of, and the library's heap was proven again at
// every call (TestALentTableIsATableInItsOwnProof).
var PlantLentTableIsItsElement bool

// PlantLogicSortUnasked is the fault (TestAFunctionOfTheLogicIsAskedItsSorts).
var PlantLogicSortUnasked bool

// leafSort is the whole sort of a value of the IR, "" where it is not known.
func (e *ev) leafSort(v Val) string {
	switch v := v.(type) {
	case dyn:
		if s := e.wholeSorts[v.v]; s != "" {
			return s
		}
		if ty := e.hostTy[v.v]; e.tg.HandleKind(ty) {
			return ty
		}
		if s := e.sorts[v.v]; s == "int" || s == "string" || s == "bool" {
			return s
		}
		ty := e.b.Declared(v.v)
		if PlantLentTableIsItsElement {
			ty = unbuffer(ty)
		}
		return e.wholeOf(ty) // a lent table's is a table's
	case frozen:
		return e.leafSort(v.c)
	case column: // a table made where its edge leaves: of what its entries are
		if PlantColumnOfNoSort {
			return ""
		}
		el, two := "", false
		e.elementsSeen(sample{v.t, ""}, func(x sample) {
			s := ""
			if x.ty == "" {
				if ls := atoms(x.v); v.i < len(ls) {
					s = e.wholeSort(ls[v.i])
				}
			} else if v.i == 0 && len(core.ProdTypes(x.ty)) == 0 && !core.IsRecord(x.ty) {
				s = e.wholeOf(x.ty)
			}
			el, two = s, two || s == "" || el != "" && s != el
		})
		if el != "" && !two {
			return "array " + el
		}
	case lit, num, length:
		if e.tagOf(v) != "" {
			return ""
		}
		if s := e.sortOf(v); s == "int" || s == "string" || s == "bool" {
			return s
		}
	}
	return ""
}

// sortIs says what sort v is of.
func (e *ev) sortIs(v ir.V, s string) {
	if e.wholeSorts == nil {
		e.wholeSorts = map[ir.V]string{}
	}
	if s == "" {
		delete(e.wholeSorts, v)
		return
	}
	e.wholeSorts[v] = s
}

// sortsKept says that a host's call leaves a table it writes of the sort it was: Go's `sort.Ints` promises how often each value is in it after, of a set left out.
func (e *ev) sortsKept(was, now Val) {
	a, ok := e.read(was).(tab)
	b, is := e.read(now).(tab)
	if !ok || !is || len(a.cols) != len(b.cols) {
		return
	}
	for i := range a.cols {
		if d, ok := b.cols[i].(dyn); ok && e.wholeSorts[d.v] == "" {
			if s := e.leafSort(a.cols[i]); s != "" && s != zerosSort { // what a host wrote into zeros is its declaration's to say
				e.sortIs(d.v, s)
			}
		}
	}
}

// sortedColumn is a literal's column, which holds what its first entry is.
func (e *ev) sortedColumn(g graph, shape Val, c int) Val {
	v := e.column(g, shape, c)
	if d, ok := v.(dyn); ok && len(g.vs) > 0 {
		if s := e.leafSort(like(shape, g.vs[0])[c]); s != "" {
			e.sortIs(d.v, "array "+s)
		}
	}
	return v
}

// sortsMade says the sort of what a statement makes, where the statement says it: a table's by what is stored in it, and an element's by its table.
func (e *ev) sortsMade(s *ir.Stmt) {
	if s.Op == ir.OLoop || s.Op == ir.OIf {
		return // its join said it
	}
	for _, r := range s.Res {
		e.sortIs(r, "")
	}
	if len(s.Res) != 1 || len(s.Args) == 0 && len(s.Sub) == 0 {
		return
	}
	of := func(v ir.V) string { return e.leafSort(dyn{v}) }
	table := func(el string) string {
		if el == "" {
			return ""
		}
		return "array " + el
	}
	out := ""
	switch s.Op {
	case ir.OSet:
		if out = of(s.Args[0]); out == "" || out == zerosSort {
			was := out
			if out = table(of(s.Args[2])); out != was {
				e.sortIs(s.Args[0], out) // a store changes no table's sort: what a loop goes round with is what it stores into
			}
		}
	case ir.OFreeze, ir.ORestrict:
		out = of(s.Args[0])
	case ir.OCopyMap:
		out = of(s.Args[0])
	case ir.OInsert: // what a map is from is said by what is put in it, as a table of zeros' elements are
		if out = of(s.Args[0]); out == "" {
			if out = mapFrom(of(s.Args[1])); out != "" {
				e.sortIs(s.Args[0], out)
			}
		}
	case ir.OMap:
		if len(s.Args) > 0 {
			out = mapFrom(of(s.Args[0]))
		}
	case ir.OThe:
		if s.Type == "" {
			out = of(s.Args[0])
		}
	case ir.OIndex:
		out = core.ArrayElem(of(s.Args[0]))
	case ir.OArray:
		out = table(of(s.Args[0]))
	case ir.OTabulate:
		if r := s.Sub[0]; r.T == ir.TYield && len(r.Args) == 1 {
			out = table(of(r.Args[0]))
		}
	}
	if out != "" {
		e.sortIs(s.Res[0], out)
	}
}

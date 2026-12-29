package eval

import (
	"maps"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// region is a region being written; closed is after a crash, where nothing is.
type region struct {
	*ir.Region
	closed bool
	over   []ir.V // what was written over in it
	many   bool   // it may run more than once
	fn     bool   // a function a host is given: its own top
	kept   bool   // the body of a function the host keeps: it runs at each of its calls, as a loop's body does (slotOK)
	// pending is what constTable made for a read in this region, when it is the outermost one around the read that may run more
	// than once: placed in front of its loop, once
	pending []ir.Stmt
	// what was known of names, and what the places held, where it was entered (ahead)
	ren0   map[ir.V]ir.V
	store0 map[int]Val
	truth0 map[ir.V]bool
}

// exit is where an edge leaves: the region it leaves, its value, and what the places hold there.
type exit struct {
	r     *region
	val   Val
	store map[int]Val
	ren   map[ir.V]ir.V // what the arms around it know of what is there
}

// guard is what a condition says of two values on one side of it: a rel b.
// av and bv are the two as the comparison has them, −1 where the choice's arms do not see them.
type guard struct {
	rel    string
	a, b   Val
	av, bv ir.V
}

// PlantArmLengthUnread drops a guard on a length read in an arm, so `len(s) <= 64 && len(t) <= 1000` says nothing of t after
// the join (TestAConjunctOnALengthReachesTheArm).
var PlantArmLengthUnread bool

// PlantUnitFirstJoined asks no arm's shape when the first is the unit, as the join did (TestTheUnitIsDisjointWhicheverArmIsFirst).
var PlantUnitFirstJoined bool

// says is what a truth value says where it is true and where it is false: facts, each implied by it. Where it is a comparison they are the value itself (is), and otherwise less: of c || y false, y's own may be of values
// no other region has.
type says struct {
	yes, no []guard
	is      bool
}

// PlantFactTakenForItsCondition takes the one fact a condition says where it is false for its negation, as before (TestAChoiceIsTestedByItsWholeCondition).
var PlantFactTakenForItsCondition bool

// asMaps is vs with each map written out held as the map it is, where one is: chosen as it stood it was a value of no kind anyone knew, `len` could read it and `m[3]` was refused as no variant. One of several numbers to a key is left.
func (e *ev) asMaps(vs []Val) ([]Val, bool) {
	if PlantChosenMapPlain || e.asMap {
		return nil, false
	}
	out, any := make([]Val, len(vs)), false
	for i, v := range vs {
		out[i] = v
		m, ok := v.(mapLit)
		if !ok {
			continue
		}
		var of []Val
		for _, r := range m.rows {
			of = append(of, r[1])
		}
		var shape Val
		if len(of) > 0 {
			if len(atoms(e.joinShape(of))) > 1 {
				return nil, false
			}
			shape = dyn{-1}
		}
		out[i], any = mapv{shape, m, false, nil}, true
	}
	return out, any
}

// PlantChosenMapPlain joins a map written out as a plain value (TestAMapWrittenOutIsChosen).
var PlantChosenMapPlain bool

// join is the value that is vs[k] where the k-th edge was taken (spec/eval.md §2): a leaf every edge has, made before mark, is
// itself; another is a φ, its arguments a column of cols.
func (e *ev) join(vs []Val, mark ir.V, cols *[][]Val, res *[]ir.V) Val {
	first := vs[0]
	for _, v := range vs {
		if _, ok := v.(absent); !ok {
			first = v
			break
		}
	}
	all := true
	for _, v := range vs {
		all = all && same(first, v, mark)
	}
	if all {
		if t, ok := first.(tup); ok {
			t.rel = owedBy(vs)
			return t
		}
		return first
	}
	if ms, ok := e.asMaps(vs); ok {
		e.asMap = true
		defer func() { e.asMap = false }()
		return e.join(ms, mark, cols, res)
	}
	// A CHOICE'S VALUE IS OF ONE SORT: two arms giving a String and an Int are no one value (emit/check.go's tails agree). The
	// evaluator joined them as the first's, `v3 = 3` into a Go string. PlantTailSortsUnchecked joins them so again.
	if !PlantTailSortsUnchecked && e.logic == nil && e.shaping == 0 {
		names := map[string]string{"int": "Int", "num": "N", "string": "String", "bool": "Bool"}
		a := e.sortOf(first)
		for _, v := range vs {
			if _, gone := v.(absent); gone || e.tagOf(v) != "" || e.tagOf(first) != "" {
				continue
			}
			b := e.sortOf(v)
			if names[a] != "" && names[b] != "" && a != b && !(a == "int" && b == "num" || a == "num" && b == "int") {
				e.refuse("one arm of a choice gives %s, %s, and another %s, %s: a value is of one sort", e.kindSaid(first), names[a], e.kindSaid(v), names[b])
			}
		}
	}
	if s, ok := e.segments(vs, mark, cols, res); ok {
		return s
	}
	parts := func(n int, part func(v Val, i int) Val) []Val {
		o := make([]Val, n)
		for i := range o {
			xs := make([]Val, len(vs))
			for k, v := range vs {
				if _, ok := v.(absent); ok {
					xs[k] = v
				} else {
					xs[k] = part(v, i)
				}
			}
			o[i] = e.join(xs, mark, cols, res)
		}
		return o
	}
	switch f := first.(type) {
	case tup:
		// EVERY ARM'S SHAPE, BEFORE ITS PARTS: a join is commutative, and the parts of the unit are none, so with () first no other arm was
		// asked: `if n > 0 { () } else { n + 1 }` gave (), its other arm's value dropped, where the arms the other way round are refused
		// (the book's finding 344, a case over a host's Option, whose 'none is first). PlantUnitFirstJoined.
		for _, v := range vs {
			if _, gone := v.(absent); gone || PlantUnitFirstJoined {
				continue
			}
			if w, ok := v.(tup); !ok || len(w.vs) != len(f.vs) {
				if len(f.vs) == 0 {
					e.refuse("one arm of a choice gives the unit () and another %s: 1 = {()} is disjoint from every other set", e.kindSaid(v))
				}
				e.refuseArms(first, v)
			}
		}
		return tup{rel: owedBy(vs), of: e.oneOf(first, vs), vs: parts(len(f.vs), func(v Val, i int) Val {
			w, ok := v.(tup)
			if !ok || len(w.vs) != len(f.vs) {
				e.refuseArms(first, v)
			}
			return w.vs[i]
		})}

	case rec:
		return rec{f.labels, parts(len(f.vs), func(v Val, i int) Val {
			w, ok := v.(rec)
			if !ok || len(w.vs) != len(f.vs) {
				e.refuseArms(first, v)
			}
			for k, l := range f.labels {
				if w.labels[k] != l {
					e.refuse("one arm of a choice gives a record of %s and another of %s (data.md §4.7)", strings.Join(f.labels, ", "), strings.Join(w.labels, ", "))
				}
			}
			return w.vs[i]
		})}
	case tab, graph, rule:
		// what is no table beside a table, first or not (a join is commutative): a list of the host's empty interface's
		// entries, one value each, or two sorts, refused by their reason (besideTable)
		if v, ok := e.besideTable(vs); ok {
			return v
		}
		// a table on every edge: as many columns as an element has atoms
		ts := make([]Val, len(vs))
		var t tab
		live := true
		for k, v := range vs {
			ts[k] = v
			switch w := v.(type) {
			case tab:
				t = w
				live = live && w.live
			case absent:
			default:
				live = false
			}
		}
		if len(t.cols) == 0 {
			t = tab{shape: e.element(first), cols: make([]Val, len(atoms(e.element(first))))}
		}
		return tab{shape: t.shape, live: live, strided: t.strided, cols: parts(len(t.cols), func(v Val, i int) Val {
			switch w := v.(type) {
			case tab:
				if len(w.cols) != len(t.cols) {
					e.refuse("one arm of a choice gives a table of one shape and another of another")
				}
				if w.live && !live {
					return frozen{w.cols[i]}
				}
				return w.cols[i]
			case graph:
				return column{w, i}
			case rule:
				return column{w, i}
			case dyn:
				return w
			}
			e.refuse("one arm of a choice gives a table and another %s", e.kindSaid(v))
			return nil
		})}
	case mapv:
		sh := f.shape
		for _, v := range vs {
			if w, ok := v.(mapv); ok && sh == nil {
				sh = w.shape
			}
		}
		return mapv{sh, parts(1, func(v Val, i int) Val {
			w, ok := v.(mapv)
			if !ok {
				e.refuse("one arm of a choice gives a map and another %s", e.kindSaid(v))
			}
			return w.v
		})[0], f.live, f.cap}
	}
	if s, ok := vs[0].(slot); ok { // static storage, where every arm reads and writes it
		for _, v := range vs[1:] {
			if !same(s, v, 1<<30) {
				e.refuse("a choice gives two places' storage")
			}
		}
		return s
	}
	for _, v := range vs {
		switch v.(type) {
		case dyn, lit, num, absent, frozen, column, mapLit, length:
		case clo, glob:
			e.refuse("which function a choice gives is not known before the program runs, and a function is a value of staging " +
				"(closures-direction.md): apply it in each arm")
		case set:
			e.refuse("which set a choice gives is not known before the program runs, and a set is a static value with no value at " +
				"run time (Law S, ADR 0213): read what is wanted of it in each arm")
		case tab, graph, rule:
			if v, ok := e.besideTable(vs); ok {
				return v
			}
			return e.join(tables(vs), mark, cols, res)
		default:
			// THE UNIT IS NO INTEGER (findings 19, 10): 1 = {()} is the terminal object, disjoint from every other set, so a
			// one-armed `if c { 1 }` is Int ∨ 1, no Int
			if u, ok := v.(tup); ok && len(u.vs) == 0 {
				for _, w := range vs {
					if t, ok := w.(tup); !ok || len(t.vs) != 0 {
						if _, gone := w.(absent); !gone {
							e.refuse("one arm of a choice gives the unit () and another %s: 1 = {()} is disjoint from every other set", e.kindSaid(w))
						}
					}
				}
			}
			// a table's entries joined for their shape are no choice's arms: a product among them is several values where an entry
			// is one, `fmt.Println(1, utf16.EncodeRune(r))` (TestAHostsProductIsSeveralValues)
			if u, ok := v.(tup); ok && len(u.vs) > 1 && e.shaping > 0 {
				e.refuse("%s is several values where one is wanted: an entry of a table is one value%s", e.tupleSaid(u), e.apartBy(u))
			}
			// two kinds, said both: `if b { 'ok(n) } else { 0 }`, whose one arm gives a variant's value (specj-2026-12-12)
			for _, w := range vs {
				if _, gone := w.(absent); !gone && kind(w) != kind(v) {
					a, b := v, w
					if t, ok := a.(tup); !ok || e.tagOf(t.vs[0]) == "" { // the variant first, where one is
						a, b = w, v
					}
					e.refuseArms(a, b)
				}
			}
			e.refuse("a choice gives %s", e.kindSaid(v))
		}
	}
	// one φ for one value, however many names have it: a buffer the loop leaves with as its value and in its place is one. Two tags of one number are not one value, each being of its set:
	// `('melting(24), 'melt(n))` and `('falling, 'quiet)` have 1 and 0 in both halves (the raylib session's wall 6)
	for i, c := range *cols {
		if sames(c, vs, 1<<30) && (e.sameTags(c, vs) || PlantTagsOfTwoSetsShared) {
			return dyn{(*res)[i]}
		}
	}
	*cols = append(*cols, append([]Val(nil), vs...))
	r := e.b.Fresh()
	k, tag := "", ""
	for i, v := range vs {
		if _, none := v.(absent); none {
			continue
		}
		if s := e.sortOf(v); k == "" {
			k = s
		} else if s == "num" {
			k = s
		}
		if t := e.tagOf(v); i == 0 || tag == t {
			tag = t
		} else {
			tag = ""
		}
	}
	if k != "" {
		e.sorts[r] = k
	}
	if tag != "" {
		e.tagsOf[r] = tag
	}
	zeros := 0
	for _, v := range vs {
		if s := e.leafSort(v); s == zerosSort {
			zeros++
		} else if s != "" {
			e.sortIs(r, s)
			zeros = 0
			break
		}
	}
	if zeros == len(vs) {
		e.sortIs(r, zerosSort)
	}
	// A φ OF ONE HOST TYPE IS OF IT: the host's types of its arguments that have one, the rest a constant or an unselected slot's
	// zero, which has none of its own (a host's result built by its error's test, its payload joined across the two arms). Of two that differ it is the
	// greater, where one is among the other: a bytestring in one arm and a String the host answered in another are a bytestring.
	ht, one := "", true
	for _, v := range vs {
		if d, ok := v.(dyn); ok {
			if t, ok := e.hostTy[d.v]; ok {
				switch {
				case ht == "" || !PlantJoinOfTwoTextsForgotten && e.tg.Subsumes(ht, t):
					ht = t
				case ht != t && (PlantJoinOfTwoTextsForgotten || !e.tg.Subsumes(t, ht)):
					one = false
				}
			}
		}
	}
	if one && ht != "" {
		e.hostTy[r] = ht
	}
	*res = append(*res, r)
	return dyn{r}
}

// tables reads an unknown beside a table as one of one column.
func tables(vs []Val) []Val {
	out := make([]Val, len(vs))
	for i, v := range vs {
		out[i] = v
		if w, ok := v.(dyn); ok {
			out[i] = tab{shape: dyn{-1}, cols: []Val{w}}
		}
	}
	return out
}

// PlantJoinOfTwoTextsForgotten joins a String and a bytestring as of no set known, as before: a String was claimed of it unasked, and the verifier refused it (TestNoProgramOfHostCallsReachesTheVerifier).
var PlantJoinOfTwoTextsForgotten bool

// besideTable is what a join of arms one of which is a table makes of an arm that is none (a run-time value aside, a table's
// column): where only a literal's element shape is asked, a variadic's list of the host's empty interface
// (`fmt.Println("ok", b)`, ADR 0046, 0190), entries of one value each, no choice; else two sorts, refused by their reason. A
// String and Array(0..255) are two sorts, Σ* and [0, n) → B, related by UTF-8 only where a program says so (ADR 0187): a
// literal beside a table was read as its bytes where it followed the table and refused where it came first, and read so it
// printed `[]string{"c", v4}` of a []byte, which Go does not compile (evaltests-2026-12-07, a join is commutative).
// PlantTextJoinedAsBytes reads it as its bytes again.
func (e *ev) besideTable(vs []Val) (Val, bool) {
	for _, v := range vs {
		switch w := v.(type) {
		case tab, graph, rule, absent, dyn, seg:
			continue
		case lit:
			if w.t.Kind == core.KStr && PlantTextJoinedAsBytes {
				continue
			}
		}
		// A LIST'S ENTRIES ARE ONE VALUE EACH (ADR 0046, 0190): `fmt.Println(true, strs.Fields(s))`, each entering the host's
		// type as one value (claim.go checks it). PlantMixedEntriesRefused refuses them, as before.
		if e.shaping > 0 && !PlantMixedEntriesRefused && oneAtomEach(vs) {
			return dyn{-1}, true
		}
		if l, ok := v.(lit); ok && l.t.Kind == core.KStr {
			e.refuse("one arm of a choice gives a table and another a string literal: Array and String are two sorts, related " +
				"by UTF-8 only where the program says so (utf8_encode, utf8_decode; ADR 0187)")
		}
		e.refuse("one arm of a choice gives a table and another %s", e.kindSaid(v))
	}
	if PlantTextJoinedAsBytes {
		for i, v := range vs {
			if l, ok := v.(lit); ok && l.t.Kind == core.KStr {
				vs[i] = bytesOf(l.t.Str)
			}
		}
	}
	return nil, false
}

// PlantTextJoinedAsBytes reads a String literal beside a table as its UTF-8 bytes, in either order, as the rule before
// evaltests-2026-12-07 did where the literal came second: `array { "c", t }` of a byte table is accepted (eval's
// TestAStringBesideATableIsTwoSorts).
var PlantTextJoinedAsBytes bool

// frozen is a live buffer's column at a join with a table, column a static table's, each made where its edge leaves.
type frozen struct{ c Val }
type column struct {
	t Val
	i int
}

// length is a table's length at a join, read where its edge leaves.
type length struct{ t Val }

// segments joins arms of which one is a segment (arms-2026-12-23). A choice between two parts of tables is a part of the choice between the tables, its ends
// chosen with it, and a table whole is a part of itself:
//
//	(c ? a[l:h] : b[m:k]) = (c ? a : b)[(c ? l : m) : (c ? h : k)]      a = a[0:len(a)]
//
// so nothing is copied, and where a is b it is one table and two numbers. PlantSegmentsUnjoined refuses it, as before.
func (e *ev) segments(vs []Val, mark ir.V, cols *[][]Val, res *[]ir.V) (Val, bool) {
	part := false
	for _, v := range vs {
		_, ok := v.(seg)
		part = part || ok
	}
	if !part || PlantSegmentsUnjoined {
		return nil, false
	}
	if v, ok := e.besideTable(vs); ok {
		return v, true
	}
	b, lo, hi := make([]Val, len(vs)), make([]Val, len(vs)), make([]Val, len(vs))
	for k, v := range tables(vs) {
		switch w := v.(type) {
		case absent:
			b[k], lo[k], hi[k] = w, w, w
		case seg:
			b[k], lo[k], hi[k] = w.b, w.lo, w.hi
		default:
			b[k], lo[k], hi[k] = w, integer(0), length{w}
		}
	}
	return seg{b: e.join(b, mark, cols, res), lo: e.join(lo, mark, cols, res), hi: e.join(hi, mark, cols, res)}, true
}

// PlantSegmentsUnjoined joins no segment (TestAChoiceOfSegmentsIsASegmentOfTheChoice).
var PlantSegmentsUnjoined bool

// owedBy is what a join of variants' values owes: what one of them does, of the one definition that gave it, or of several.
func owedBy(vs []Val) *relevance {
	var out *relevance
	for _, v := range vs {
		if t, ok := v.(tup); ok && t.rel != nil {
			if out != nil && *out != *t.rel {
				return &relevance{}
			}
			out = t.rel
		}
	}
	return out
}

// merge joins exits: their values and what the places in scope before them hold, each φ's arguments placed where its edge leaves.
func (e *ev) merge(xs []exit, mark ir.V, outer map[int]Val) (Val, map[int]Val, []ir.V) {
	var open []exit
	for _, x := range xs {
		if !x.r.closed {
			open = append(open, x)
		}
	}
	if len(open) == 0 {
		return absent{}, outer, nil
	}
	var cols [][]Val
	var res []ir.V
	vals := make([]Val, len(open))
	for k, x := range open {
		vals[k] = x.val
	}
	for k, v := range vals { // what a conditional gives is one kind of thing
		a, b := e.sortOf(vals[0]), e.sortOf(v)
		scalar := func(s string) bool { return s == "int" || s == "string" || s == "bool" }
		if k > 0 && a != b && scalar(a) && scalar(b) && e.tagOf(v) == "" {
			named := map[string]string{"int": "Int", "string": "String", "bool": "Bool"}
			e.refuse("the branches of a conditional are %s and %s", named[a], named[b])
		}
		if k > 0 && e.shaping == 0 && e.twoSets(vals[0], v) {
			e.refuseArms(vals[0], v)
		}
	}
	var on map[int]bool
	if len(open) == 1 && e.shaping == 0 && holdsFunction(vals[0]) {
		vals[0], on = e.across(vals[0], open[0].store, outer, mark, &cols, &res)
	}
	v := e.join(vals, mark, &cols, &res)
	// THE EMPTY JOIN (ADR 0090): where every other edge crashes, what follows is the open arm's, so a value it knows under a π
	// leaves it through a φ of that one edge, and the decision gives the φ the arm's fact (room's c ≤ ml after its abandon)
	crashed := len(open) == 1 && len(open) < len(xs) && !PlantCrashJoinForgets
	if crashed {
		v = e.refined(v, open[0].ren, &cols, &res)
	}
	st := make(map[int]Val, len(outer))
	for id := 1; id <= e.nloc; id++ {
		if _, ok := outer[id]; !ok {
			continue
		}
		for k, x := range open {
			vals[k] = x.store[id]
		}
		st[id] = e.join(vals, mark, &cols, &res)
		if crashed {
			st[id] = e.refined(st[id], open[0].ren, &cols, &res)
		}
	}
	for id := 1; id <= e.nloc && len(on) > 0; id++ {
		if on[id] {
			st[id] = e.join([]Val{open[0].store[id]}, mark, &cols, &res)
			e.home[id] = e.cur
		}
	}
	ren := e.ren
	defer func() { e.ren = ren }()
	for k, x := range open {
		e.ren = x.ren
		x.r.Args = nil
		for _, c := range cols {
			x.r.Args = append(x.r.Args, e.lift(c[k], x.r))
		}
	}
	return v, st, res
}

// within evaluates f in region r, from the state here, and leaves the state as it was.
//
// It leaves it so also where f does not end, a refusal a caller recovers from (an invariant's conjunct assumed as computation,
// a formula, a claim tried and dropped): the arm's renaming, its πs for the arm's condition, had stayed, and what was staged
// next read a loop's variable by a π of a region that was never kept (a ∀ under `||` in an invariant, a claim's function
// that read past its values). PlantRegionStateLeaks restores it on the normal return alone.
func (e *ev) within(r *region, f func()) {
	sr, ss, sren := e.cur, e.store, e.ren
	no := len(e.outer)
	e.outer = append(e.outer, sr)
	r.ren0, r.store0 = sren, ss
	if r.many {
		r.truth0 = maps.Clone(e.truthOf)
	}
	e.cur, e.store = r, copyStore(ss)
	e.ren = make(map[ir.V]ir.V, len(sren))
	for k, v := range sren {
		e.ren[k] = v
	}
	ended := false
	defer func() {
		if !ended && PlantRegionStateLeaks {
			return
		}
		e.outer = e.outer[:no]
		e.cur, e.store, e.ren = sr, ss, sren
	}()
	n := len(e.log)
	f()
	ended = true
	r.over = append(r.over, e.log[n:]...)
	e.forget(n)
}

// PlantRegionStateLeaks leaves a region's state where its evaluation is abandoned, as before (TestARegionLeftLeavesNoState).
var PlantRegionStateLeaks bool

func copyStore(s map[int]Val) map[int]Val {
	o := make(map[int]Val, len(s))
	for k, v := range s {
		o[k] = v
	}
	return o
}

// assume begins an arm with what its condition says: a π of each value it compares.
func (e *ev) assume(c ir.V, yes bool) {
	s, ok := e.said[c]
	if !ok {
		return
	}
	gs := s.no
	if yes {
		gs = s.yes
	}
	for _, g := range gs {
		e.pi(g.a, g.rel, g.b, g.bv)
		e.pi(g.b, ir.Flip(g.rel), g.a, g.av)
	}
}

func (e *ev) pi(a Val, rel string, b Val, bv ir.V) {
	d, ok := a.(dyn)
	if !ok {
		return
	}
	o := bv
	if w, ok := b.(dyn); ok {
		o = e.name(w.v)
	} else if o < 0 {
		o = e.lift(b, e.outer[len(e.outer)-1]) // a constant is made before the arm
	}
	if t, ok := e.lenOf[d.v]; ok {
		of := e.name(t)
		p := ir.Pi{V: e.b.Fresh(), Of: of, Rel: rel, Other: o, Len: true}
		e.piOf(p.V, of)
		e.cur.Pis = append(e.cur.Pis, p)
		e.ren[of] = p.V
		return
	}
	of := e.name(d.v)
	p := ir.Pi{V: e.b.Fresh(), Of: of, Rel: rel, Other: o}
	e.piOf(p.V, of)
	e.cur.Pis = append(e.cur.Pis, p)
	e.ren[of] = p.V
}

// PlantTailSortsUnchecked joins a choice's values of two sorts as the first's (TestAChoiceIsOfOneSort).
var PlantTailSortsUnchecked bool

// piOf notes a π's value: the identity on it, shown by its name in a message.
func (e *ev) piOf(p, of ir.V) {
	e.sortIs(p, e.leafSort(dyn{of}))
	if e.piSrc == nil {
		e.piSrc = map[ir.V]ir.V{}
	}
	e.piSrc[p] = of
}

// name is v's name here: what the arms around it know of it.
func (e *ev) name(v ir.V) ir.V {
	for i := 0; ; i++ {
		if w, ok := e.ren[v]; ok {
			v = w
			continue
		}
		// A φ READ WHERE ITS CONDITION IS KNOWN IS ITS ARM (L5, the book's finding 310): (c ? a : b) is a where c holds and b
		// where it does not, a and b made before the choice and so in scope here. PlantPhiUnderConditionKept keeps the φ.
		if pa, ok := e.phiArms[v]; ok && i < 64 && !PlantPhiUnderConditionKept {
			if t, known := e.truthOf[pa.c]; known {
				if a := pa.arm[map[bool]int{true: 0, false: 1}[t]]; a >= 0 {
					v = a
					continue
				}
			}
		}
		return v
	}
}

// armsOf is an arm's value with each φ L5 reads as its arm read so, here where the arm's condition is known: the value is
// lifted at the join, where it is not.
func (e *ev) armsOf(v Val) Val {
	out, _ := e.armsOf_(v)
	return out
}

func (e *ev) armsOf_(v Val) (Val, bool) {
	switch w := v.(type) {
	case dyn:
		if _, ok := e.phiArms[w.v]; ok {
			if n := e.name(w.v); n != w.v {
				return dyn{n}, true
			}
		}
	case tup:
		out := make([]Val, len(w.vs))
		changed := false
		for i, x := range w.vs {
			y, ch := e.armsOf_(x)
			out[i], changed = y, changed || ch
		}
		if changed {
			return w.with(out), true
		}
	}
	return v, false
}

// phiArm is a φ of a choice on c, each arm's value where it was made before the choice, −1 where not.
type phiArm struct {
	c   ir.V
	arm [2]ir.V
}

// PlantPhiUnderConditionKept reads a φ as itself where its condition is known.
var PlantPhiUnderConditionKept bool

// ofConstants is a call of constants whose value is one and whose staging writes nothing down: a value, and no code to be shared. The size dial would take its constants for run-time
// values and leave the program to work out what is known (examples/num/ybc7289.oro: 3,462 lines on windows for the 103 of its five answers, f64text-2026-12-23). Tried once for each
// definition it is not so of. PlantConstantCallsAreCode.
func (e *ev) ofConstants(f clo, as []Val) (v Val, ok bool) {
	if !e.prog.general && e.prog.closing == nil || e.logic != nil || e.cur.closed || e.given_ || e.valued || len(as) == 0 && e.prog.closing == nil || e.prog.coded[f.def] || PlantConstantCallsAreCode || !ir.ClosedLoopsRun {
		return nil, false
	}
	made := func(v Val) bool { return firstOrder(v) && static(v) || e.prog.closing != nil && ofTheCompiler(v) }
	if slices.ContainsFunc(as, func(a Val) bool { return !made(a) }) {
		return nil, false
	}
	was, store, stmts, cur, ran, led := *e, copyStore(e.store), len(e.cur.Stmts), e.cur, maps.Clone(e.prog.ran[e.fname]), e.prog.led.at()
	defer func() {
		x := recover()
		if x == nil && ok {
			return
		}
		switch x.(type) {
		case nil, refusal, already, ir.Refused, undecided: // said where it is code
		default:
			panic(x)
		}
		if e.prog.coded == nil {
			e.prog.coded = map[string]bool{}
		}
		e.prog.coded[f.def] = true
		if e.prog.ran != nil { // a loop it ran is proven by its run only where the run is the program
			e.prog.ran[e.fname] = ran
		}
		nloc := e.nloc
		e.forget(len(was.log))
		e.prog.led.back(led)
		*e = was
		e.nloc, e.store = nloc, store
		cur.Stmts, cur.closed = cur.Stmts[:stmts], false
		v, ok = nil, false
	}()
	defer e.quiet()()
	e.valued = true
	v = e.eval(f.lam.Body, &env{as, f.env})
	e.valued = was.valued
	return v, e.cur == cur && !cur.closed && len(cur.Stmts) == stmts && made(v)
}

// firstOrder is of a value with no function in it.
func firstOrder(v Val) bool {
	for _, a := range atoms(v) {
		if isFunction(a) {
			return false
		}
	}
	return true
}

// PlantConstantCallsAreCode shares a call of constants as any other (TestACallOfConstantsIsItsValue).
var PlantConstantCallsAreCode bool

// general is a block's arguments as its code takes them: an integer constant a value, which the decision knows exactly and the code
// does not, so that the calls of one definition at other integers are one code (the size dial's first setting, rewrite-research §3.4).
// A tag stays what it is: the variant a `case` takes apart is static.
func (e *ev) general(def string, as []Val) []Val {
	sig := e.p.Sigs[def]
	if !e.prog.general || e.logic != nil || e.cur.closed || e.given_ || e.valued || sig == nil || len(sig.Params) != len(as) {
		return as
	}
	out := append([]Val(nil), as...)
	for i, a := range as {
		if l, ok := a.(lit); ok && l.t.Kind == core.KInt && e.tagOf(a) == "" && sortIn(e.tg.UnfoldType("", sig.Params[i].Type)) == "int" {
			d := dyn{e.atom(a)}
			e.sorts[d.v] = "int"
			out[i] = d
		}
		if g, ok := a.(graph); ok && literal(g) { // a literal table is constant data, made where it is given
			out[i] = e.table(g)
		}
	}
	return out
}

// literal says a table's elements are constants, or products of them.
func literal(g graph) bool {
	var is func(v Val, inside bool) bool
	is = func(v Val, inside bool) bool {
		switch v := v.(type) {
		case lit: // a number of N is no element a table holds yet (numbers.md §9)
			return v.t.Kind == core.KInt || v.t.Kind == core.KStr || v.t.Kind == core.KBool
		case num: // one of the unsigned word, which int64 does not hold
			return !PlantStaticWordNarrowest && v.n.BitLen() <= 64
		case absent: // a variant's slot its tag does not select (staticInts)
			return inside && !PlantAbsentNotStatic
		case tup:
			for _, x := range v.vs {
				if !is(x, true) {
					return false
				}
			}
			return true
		}
		return false
	}
	for _, v := range g.vs {
		if !is(v, false) {
			return false
		}
	}
	return len(g.vs) > 0
}

// block is a definition's body at a call, between two marks in the region it is in, so that every pass reads it as inlined, which it
// is, and what the call knows is the body's under the call's. After the representations the statements between the marks are a
// function's call, one function for the blocks of one text (ir.Outline: facts per instance, code per shape).
func (e *ev) block(name string, f func() Val) Val { return e.blockOf(name, nil, f) }

// blockOf is block, its first mark carrying the call's arguments as is wanted (factor.go).
func (e *ev) blockOf(name string, as []Val, f func() Val) Val {
	if e.logic != nil || e.cur.closed || !e.prog.blocks || e.given_ || e.valued {
		return f()
	}
	m := ir.BlockMark(name)
	if e.prog.record && as != nil {
		m.Args, m.Type = e.markArgs(name, as)
		m.Node = e.node // the call's application, whose instances a kept function's hull must hold all of (factor.go)
	}
	e.emit(m)
	v := f()
	if !e.cur.closed {
		end := ir.BlockMark("")
		if e.prog.record && as != nil && m.Type != "" {
			end.Args, end.Type = e.markResults(v)
		}
		e.emit(end)
	}
	return v
}

// condition refuses what is no truth value where a choice is made (ADR 0017): an integer or a string chooses nothing, where it
// reached the IR's verifier (W5). PlantConditionAnyKind takes it so again.
func (e *ev) condition(c Val) {
	if s := e.sortOf(c); s != "" && s != "bool" && e.tagOf(c) == "" && !PlantConditionAnyKind {
		e.refuse("in a condition: %s is %s, but Bool is required here", e.nameOf(c), e.setShownOf(c))
	}
}

// branch is the choice of c between a and b, each evaluated from here, and their join.
func (e *ev) branch(c Val, a, b func() Val) Val {
	// A CONDITION IS KNOWN IN ITS ARMS (L1, the book's 5.10): in `if c { A } else { B }`, c is true throughout A and false
	// throughout B, so a choice on c again inside an arm is decided, `if c { if c { x } else { y } } else { z }` is
	// `if c { x } else { z }`, and `p && (q || !p)` is `p && q`. PlantConditionForgotten forgets it.
	if d, ok := c.(dyn); ok && !PlantConditionForgotten {
		if t, known := e.truthOf[e.name(d.v)]; known {
			c = lit{core.Bool(t)}
		}
	}
	if t, ok := truth(c); ok {
		if t {
			return a()
		}
		return b()
	}
	if e.logic != nil {
		return e.logicIf(c, a, b)
	}
	e.condition(c)
	cv := e.atom(c)
	a, b, both := e.arms(a, b)
	if v, ok := e.fuse(cv, a, b, both); ok {
		return v
	}
	mark := e.b.Next()
	var xs []exit
	var subs []*ir.Region
	var over []ir.V
	for i, f := range []func() Val{a, b} {
		r := &region{Region: &ir.Region{T: ir.TYield}}
		subs = append(subs, r.Region)
		e.within(r, func() {
			e.assume(cv, i == 0)
			was, had := e.truthOf[cv]
			if e.truthOf == nil {
				e.truthOf = map[ir.V]bool{}
			}
			e.truthOf[cv] = i == 0
			defer func() {
				if had {
					e.truthOf[cv] = was
				} else {
					delete(e.truthOf, cv)
				}
			}()
			// a condition L4 made as c's negation says c too, its opposite
			if c0, ok := e.negOf[cv]; ok {
				was0, had0 := e.truthOf[c0]
				e.truthOf[c0] = i != 0
				defer func() {
					if had0 {
						e.truthOf[c0] = was0
					} else {
						delete(e.truthOf, c0)
					}
				}()
			}
			v := e.armsOf(f())
			xs = append(xs, exit{r, v, e.store, e.ren})
		})
		if !r.closed {
			over = append(over, r.over...)
		}
		if r.closed {
			r.T = ir.TUnreachable
		}
	}
	both(nil)
	e.again_(over)
	// A CHOICE OF FUNCTIONS IS A VALUE OF STAGING (the book's 5.10): where both arms give a function and do nothing else (no
	// statement, and every place left as the other leaves it, their stores' merge needing no φ), the choice is c ? f : g, applied
	// by applying each arm. PlantChoiceOfFunctionsRefused refuses it at the join, as before.
	if isFunction(xs[0].val) && isFunction(xs[1].val) && !xs[0].r.closed && !xs[1].r.closed && len(subs[0].Stmts) == 0 &&
		len(subs[1].Stmts) == 0 && !PlantChoiceOfFunctionsRefused {
		us := []exit{{xs[0].r, unit(), xs[0].store, xs[0].ren}, {xs[1].r, unit(), xs[1].store, xs[1].ren}}
		if _, st, res := e.merge(us, mark, e.store); len(res) == 0 {
			e.store = st
			return choice{dyn{cv}, xs[0].val, xs[1].val}
		}
	}
	v, st, res := e.merge(xs, mark, e.store)
	e.store = st
	if !xs[0].r.closed && !xs[1].r.closed {
		e.constChoices(v, xs[0].val, xs[1].val, cv, mark)
	}
	// A CHOICE OF TRUE AND FALSE IS ITS CONDITION (L2, the book's 5.10): `if c { true } else { false }` is c, where neither arm
	// does anything else, no statement and no place written (the value's the one φ); `c && true` and `c || false` are D's such
	// choices. PlantChoiceOfTruthKept keeps the choice.
	if t0, ok0 := truth(xs[0].val); ok0 && t0 && !xs[0].r.closed && !xs[1].r.closed && !PlantChoiceOfTruthKept {
		if t1, ok1 := truth(xs[1].val); ok1 && !t1 && onlyConsts(subs[0]) && onlyConsts(subs[1]) && len(res) == 1 {
			if d, ok := v.(dyn); ok && d.v == res[0] {
				return dyn{cv}
			}
		}
	}
	// A CHOICE OF ONE ARM TWICE IS THAT ARM (L3, the book's 5.10): (if c a a) = a, since c is an atom, evaluated already, and
	// exactly one arm runs, effects and all. Two arms are one where their residuals are α-equivalent (sameArms) and they leave
	// no place apart (the value's φ the only one); one arm's statements are then this region's. PlantSameArmsKept keeps both.
	if !xs[0].r.closed && !xs[1].r.closed && len(res) <= 1 && !PlantSameArmsKept {
		if d, ok := v.(dyn); len(res) == 0 || ok && d.v == res[0] {
			if sameArms(subs[0], subs[1], xs[0].val, xs[1].val) {
				for _, s := range subs[0].Stmts {
					e.emit(s)
				}
				return xs[0].val
			}
		}
	}
	if len(res) > 0 || len(subs[0].Stmts) > 0 || len(subs[1].Stmts) > 0 {
		e.emit(ir.Stmt{Op: ir.OIf, Args: []ir.V{cv}, Res: res, Sub: subs})
		if !xs[0].r.closed && !xs[1].r.closed {
			if e.lastIf == nil {
				e.lastIf = map[*region]*lastChoice{}
			}
			e.lastIf[e.cur] = &lastChoice{e.cur, len(e.cur.Stmts) - 1, xs, append([]ir.V(nil), res...), mark, cv, e.nwrites, e.nloc}
		}
	}
	if xs[0].r.closed && xs[1].r.closed {
		e.cur.closed = true
	}
	e.sayJoin(v, cv, xs, mark)
	e.afterOne(cv, xs)
	return v
}

// afterOne is what is known after a choice one of whose arms never comes back, `if n > 9 { abandon("…") } else { () }`: a run that is here took the other, so its condition says here what it says there (k ∘ ⊥ = ⊥, ADR 0090).
// It is an assumption where it stands (holds-2026-12-14), of the comparisons the condition is made of. PlantAfterOneUnknown says nothing.
func (e *ev) afterOne(c ir.V, xs []exit) {
	if xs[0].r.closed == xs[1].r.closed || e.logic != nil || e.cur.closed || PlantAfterOneUnknown {
		return
	}
	if xs[1].r.closed == PlantAfterOneOther { // it is false: said of its negation, as a condition is
		is := func(b bool) *ir.Region {
			return &ir.Region{T: ir.TYield, Args: []ir.V{e.atom(lit{core.Bool(b)})}}
		}
		c = e.atom(e.one(ir.Stmt{Op: ir.OIf, Args: []ir.V{c}, Sub: []*ir.Region{is(false), is(true)}}))
	}
	e.emit(ir.Stmt{Op: ir.OAssume, Args: []ir.V{c}})
}

// PlantAfterOneUnknown says nothing after a choice one of whose arms ends the run, as before, and PlantAfterOneOther says there what the arm that ended it knew (TestWhatIsKnownAfterAnArmThatEnds).
var PlantAfterOneUnknown, PlantAfterOneOther bool

// sayJoin is what a join of truth values says: c && y, where one arm is false, says both where it is true; c || y neither where false.
//
// A guard of an arm says something after the join where its values are in scope there: made before the choice's arms (its
// mark), not before its condition, since what is made between the two is the enclosing region's (ages' age, its cell read after
// Sscan's error is tested, is bounded by the && that follows). PlantJoinGuardsAtCondition bounds them at c again.
func (e *ev) sayJoin(v Val, c ir.V, xs []exit, mark ir.V) {
	if PlantJoinGuardsAtCondition {
		mark = c + 1
	}
	d, ok := v.(dyn)
	if !ok || xs[0].r.closed || xs[1].r.closed {
		return
	}
	// A LENGTH IS ITS TABLE'S (congruence): a value is immutable, so len(t) read in an arm is len(t) read anywhere t is, and a
	// guard on it says something after the join wherever t was made before the arms: its π is the table's (pi, lenOf), so it
	// names nothing of the arm. Its other side is then a constant, lifted before the arm as any constant is; a side that is a
	// value of the arm would be named in a π at a region's head, before anything the region makes (W2), so such a guard says
	// nothing after the join, as before.
	armLength := func(v, other Val, mark ir.V) bool {
		w, ok := v.(dyn)
		if !ok || w.v < mark || PlantArmLengthUnread {
			return false
		}
		if _, dynamic := other.(dyn); dynamic {
			return false
		}
		t, ok := e.lenOf[w.v]
		return ok && t < mark
	}
	outer := func(gs []guard, mark ir.V) []guard {
		var o []guard
		for _, g := range gs {
			old := func(v, other Val) bool { w, ok := v.(dyn); return !ok || w.v < mark || armLength(v, other, mark) }
			if old(g.a, g.b) && old(g.b, g.a) {
				if g.av >= mark {
					g.av = -1
				}
				if g.bv >= mark {
					g.bv = -1
				}
				o = append(o, g)
			}
		}
		return o
	}
	a, aLit := truth(xs[0].val)
	b, bLit := truth(xs[1].val)
	of := func(x Val, yes bool) []guard {
		w, ok := x.(dyn)
		if !ok {
			return nil
		}
		if yes {
			return e.said[w.v].yes
		}
		return e.said[w.v].no
	}
	switch {
	case aLit && bLit && a && !b:
		e.said[d.v] = e.said[c]
	case aLit && bLit && !a && b:
		e.said[d.v] = says{e.said[c].no, e.said[c].yes, e.said[c].is}
	case bLit && !b:
		e.said[d.v] = says{yes: append(append([]guard{}, e.said[c].yes...), outer(of(xs[0].val, true), mark)...)}
	case aLit && a:
		e.said[d.v] = says{no: append(append([]guard{}, e.said[c].no...), outer(of(xs[1].val, false), mark)...)}
	}
}

// refined is v with each leaf an arm renames by a π made a φ of that arm's one edge, its argument the π's name there.
func (e *ev) refined(v Val, ren map[ir.V]ir.V, cols *[][]Val, res *[]ir.V) Val {
	switch w := v.(type) {
	case dyn:
		if r, ok := ren[w.v]; !ok || r == w.v {
			return v
		}
		for i, c := range *cols {
			if len(c) == 1 && same(c[0], w, 1<<30) {
				return dyn{(*res)[i]}
			}
		}
		*cols = append(*cols, []Val{w})
		f := e.b.Fresh()
		if s, ok := e.sorts[w.v]; ok {
			e.sorts[f] = s
		}
		if t, ok := e.tagsOf[w.v]; ok {
			e.tagsOf[f] = t
		}
		e.sortIs(f, e.leafSort(w))
		*res = append(*res, f)
		return dyn{f}
	case tup:
		vs := make([]Val, len(w.vs))
		for i, x := range w.vs {
			vs[i] = e.refined(x, ren, cols, res)
		}
		return w.with(vs)
	case rec:
		vs := make([]Val, len(w.vs))
		for i, x := range w.vs {
			vs[i] = e.refined(x, ren, cols, res)
		}
		return rec{w.labels, vs}
	}
	return v
}

// PlantCrashJoinForgets returns a leaf itself where every other edge crashed, as the evaluator did: K(ℕ*)'s room loses c ≤ ml
// after its abandon (TestACrashLeavesTheOpenArmsFacts).
var PlantCrashJoinForgets bool

// PlantConditionAnyKind takes a value of any kind as a condition, as before (TestAConditionIsATruthValue).
var PlantConditionAnyKind bool

// PlantConditionForgotten and PlantChoiceOfTruthKept undo the laws L1 and L2 of a Boolean choice (TestAChoicesLaws).
var PlantConditionForgotten, PlantChoiceOfTruthKept bool

// onlyConsts says a region does nothing but make constants, the literals a φ's edges need.
func onlyConsts(r *ir.Region) bool {
	for _, s := range r.Stmts {
		if s.Op != ir.OConst {
			return false
		}
	}
	return true
}

// sameArms says two arms' residuals are α-equivalent and give corresponding values: the same statements in order, each value
// of one matched to the other's, a value from outside the arms the same in both. Flat arms only: no π-parameter (a comparison's
// arms rename what they compared) and no nested region.
func sameArms(a, b *ir.Region, va, vb Val) bool {
	if len(a.Pis) > 0 || len(b.Pis) > 0 || len(a.Stmts) != len(b.Stmts) || a.T != ir.TYield || b.T != ir.TYield {
		return false
	}
	corr := map[ir.V]ir.V{}
	same := func(x, y ir.V) bool {
		if w, ok := corr[x]; ok {
			return w == y
		}
		return x == y
	}
	for i := range a.Stmts {
		s, t := &a.Stmts[i], &b.Stmts[i]
		if s.Op != t.Op || s.Name != t.Name || s.Mode != t.Mode || s.Type != t.Type || len(s.Args) != len(t.Args) ||
			len(s.Res) != len(t.Res) || len(s.Sub) > 0 || len(t.Sub) > 0 {
			return false
		}
		// AN ARM'S CLAIM IS ITS OWN: `if c { assert x >= 0; x } else { assert x > 5; x }` leaves x either way and owes another thing in each, and merged into
		// the first it owed the second's of nobody: a false assertion, and a call's `where` that does not hold, were accepted from 2026-12-05 (sieve). PlantArmsClaimsLost.
		if !s.Claim.Same(t.Claim) && !PlantArmsClaimsLost {
			return false
		}
		if (s.Lit == nil) != (t.Lit == nil) || s.Lit != nil && s.Lit.String() != t.Lit.String() {
			return false
		}
		for k := range s.Args {
			if !same(s.Args[k], t.Args[k]) {
				return false
			}
		}
		for k := range s.Res {
			corr[s.Res[k]] = t.Res[k]
		}
	}
	switch x := va.(type) {
	case dyn:
		y, ok := vb.(dyn)
		return ok && same(x.v, y.v)
	case lit:
		y, ok := vb.(lit)
		return ok && x.t.String() == y.t.String()
	}
	return false
}

// PlantArmsClaimsLost merges two arms that owe different things (TestAnArmOwesItsOwnClaim).
var PlantArmsClaimsLost bool

// PlantSameArmsKept keeps a choice of one arm twice (TestAChoicesLaws).
var PlantSameArmsKept bool

// isFunction says a value is a function: a λ, a named one, or a choice of them.
func isFunction(v Val) bool {
	switch v.(type) {
	case clo, glob, choice:
		return true
	}
	return false
}

// PlantChoiceOfFunctionsRefused refuses a choice of functions at the join (TestAChoiceMovesWhereItIsNeeded).
var PlantChoiceOfFunctionsRefused bool

// oneAtomEach says every value is one atom: a scalar, or a table of one column, its storage one host value.
func oneAtomEach(vs []Val) bool {
	for _, v := range vs {
		switch w := v.(type) {
		case dyn, lit, num:
		case tab:
			if len(w.cols) != 1 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// PlantMixedEntriesRefused refuses a list whose entries are a table and a scalar, as before
// (TestEveryOneValueTypeEntersTheEmptyInterface).
var PlantMixedEntriesRefused bool

// constChoice is a φ of `if c { k₀ } else { k₁ }`, its arms integer constants.
type constChoice struct {
	c      ir.V
	k0, k1 *core.Term
}

// constChoices notes each φ of a choice on c whose arms are integer constants: a variant's tag chosen by a run-time `if`.
func (e *ev) constChoices(v, a, b Val, c, mark ir.V) {
	switch w := v.(type) {
	case dyn:
		before := func(x Val) ir.V { // the value x is, made before the choice, or −1
			d, ok := x.(dyn)
			if !ok {
				return -1
			}
			// through the arm's π's, which are its condition's (a nested test's are in its own regions, joined by a φ): a later
			// test of c makes each again
			u := d.v
			for i := 0; i < 64 && u >= mark; i++ {
				src, ok := e.piSrc[u]
				if !ok {
					return -1
				}
				u = src
			}
			if u >= mark {
				return -1
			}
			return u
		}
		if a0, a1 := before(a), before(b); a0 >= 0 || a1 >= 0 {
			if e.phiArms == nil {
				e.phiArms = map[ir.V]phiArm{}
			}
			e.phiArms[w.v] = phiArm{c, [2]ir.V{a0, a1}}
		}
		la, ok0 := a.(lit)
		lb, ok1 := b.(lit)
		// whatever c is, a comparison or a host's test (a partial success's error against nil, chapter 17's `save`)
		if ok0 && ok1 && la.t.Kind == core.KInt && lb.t.Kind == core.KInt && (!PlantChoiceOfPlainTestOnly || e.hasSaid(c)) {
			if e.constPhi == nil {
				e.constPhi = map[ir.V]constChoice{}
			}
			e.constPhi[w.v] = constChoice{c, la.t, lb.t}
		}
	case tup:
		ta, ok0 := a.(tup)
		tb, ok1 := b.(tup)
		if ok0 && ok1 && len(ta.vs) == len(w.vs) && len(tb.vs) == len(w.vs) {
			for i := range w.vs {
				e.constChoices(w.vs[i], ta.vs[i], tb.vs[i], c, mark)
			}
		}
	}
}

// A φ OF CONSTANTS COMPARED WITH A CONSTANT IS ITS CONDITION (L4, the book's finding 310): (c ? k₀ : k₁) == k is c where
// k = k₀ ≠ k₁, ¬c where k = k₁ ≠ k₀, true where both and false where neither. A variant chosen by a run-time `if` and taken
// apart at once was a tag in a variable of its own, tested where the choice had already decided it; a `case` over it now
// branches on the choice's own condition, the tag's φ read by nothing and pruned, as the old compiler's case moved into the
// arms. ¬c is the comparison c was with its relation negated, where c was one; otherwise the law does not apply.
// PlantConstChoiceTested tests the φ as before.
func (e *ev) choiceEq(name string, as []Val) (Val, bool) {
	if PlantConstChoiceTested || len(as) != 2 || emit.CmpOp(name) != "eq" || len(e.constPhi) == 0 {
		return nil, false
	}
	x, ok := e.read(as[0]).(dyn)
	k, okk := e.read(as[1]).(lit)
	if !ok || !okk {
		x, ok = e.read(as[1]).(dyn)
		k, okk = e.read(as[0]).(lit)
	}
	if !ok || !okk || k.t.Kind != core.KInt {
		return nil, false
	}
	same := func(a, b *core.Term) bool { return core.ShowTerm(a) == core.ShowTerm(b) }
	v := e.name(x.v) // what it is here: inside an arm L6 joined, the first choice's φ is that arm's yield
	var cc constChoice
	found := false
	for i := 0; i < 64; i++ {
		// AND WHERE THAT YIELD IS A CONSTANT it is compared as one: past the first arm of a `case` L6 staged in the choice's, the
		// next tag was still tested, `2 == 1` at run time (specj-2026-12-12). PlantArmConstantTested tests it.
		if t, ok := e.konst[v]; ok && !PlantArmConstantTested {
			return boolean(same(k.t, t)), true
		}
		if cc, found = e.constPhi[v]; found {
			break
		}
		src, ok := e.piSrc[v]
		if !ok {
			break
		}
		v = src
	}
	if !found {
		return nil, false
	}
	// where c is known the φ is one of its constants, and the comparison is decided (L5 on constants)
	if t, known := e.truthOf[cc.c]; known && !PlantPhiUnderConditionKept {
		return boolean(same(k.t, map[bool]*core.Term{true: cc.k0, false: cc.k1}[t])), true
	}
	is0, is1 := same(k.t, cc.k0), same(k.t, cc.k1)
	switch {
	case is0 && is1:
		return boolean(true), true
	case !is0 && !is1:
		return boolean(false), true
	case is0:
		return dyn{cc.c}, true
	}
	s, ok := e.said[cc.c]
	if !ok && !PlantNegationOfComparisonOnly {
		// ¬c OF A TEST THAT IS NO COMPARISON (a host's error against nil, chapter 22's `ReadFile`): D's `!c`, the choice
		// c ? false : true, its arms crossed where L6 joins the next choice on it (negOf)
		n := e.branch(dyn{cc.c}, func() Val { return boolean(false) }, func() Val { return boolean(true) })
		if d, ok := n.(dyn); ok {
			if e.negOf == nil {
				e.negOf = map[ir.V]ir.V{}
			}
			e.negOf[d.v] = cc.c
		}
		return n, true
	}
	if !ok || len(s.no) != 1 || !s.is && !PlantFactTakenForItsCondition {
		return nil, false
	}
	g := s.no[0]
	op, ok := map[string]string{"lt": "<", "le": "<=", "gt": ">", "ge": ">=", "eq": "=", "ne": "!="}[g.rel]
	if _, declared := e.tg.Prims.Get(op); !ok || !declared {
		return nil, false
	}
	n := e.prim(op, []Val{g.a, g.b})
	if d, ok := n.(dyn); ok {
		if e.negOf == nil {
			e.negOf = map[ir.V]ir.V{}
		}
		e.negOf[d.v] = cc.c
	}
	return n, true
}

// PlantArmConstantTested tests an arm's constant against a constant, as before (TestACaseOverAChoiceIsDecidedInItsArms).
var PlantArmConstantTested bool

// PlantConstChoiceTested tests a φ of constants against a constant, as before the book's finding 310.
var PlantConstChoiceTested bool

// PlantChoiceOfPlainTestOnly applies L4 only where the choice's condition is a comparison of plain values, as when
// PlantJoinGuardsAtCondition's defect made a host's test cost ages its bound.
var PlantChoiceOfPlainTestOnly bool

func (e *ev) hasSaid(c ir.V) bool { _, ok := e.said[c]; return ok }

// PlantJoinGuardsAtCondition keeps of an arm's guards only those over values made before the choice's condition, as before:
// a value made after the condition and before the choice (ages' age, read from its cell after Sscan's error is tested) lost
// what the arm proved of it (TestACaseOverAChoiceIsDecidedInItsArms).
var PlantJoinGuardsAtCondition bool

// PlantFusedChoiceUnrecorded records no φ of constants made by L6's fusion, as before (TestACaseOverAChoiceIsDecidedInItsArms).
var PlantFusedChoiceUnrecorded bool

// lastChoice is a choice as it was staged: its statement, its arms' exits (each region, value, store and renaming at its end),
// its results, and the state a choice right after it must find unchanged to join it.
type lastChoice struct {
	r       *region
	idx     int
	xs      []exit
	res     []ir.V
	mark    ir.V
	cv      ir.V
	nwrites int
	nloc    int
}

// TWO CHOICES ON ONE CONDITION, ONE RIGHT AFTER THE OTHER, ARE ONE (L6, the book's finding 310): (if c A B); (if c C D) is
// (if c (A; C) (B; D)) where nothing between them is written, made or run, since c has one value throughout. The second's arms
// are staged in the first's, each from where that arm ended, its store and its renaming, the first's results read there as
// that arm's yields; the first's yields are kept beside the second's, for what reads them later. A `case` of a variant whose
// payload an arm computed is so taken apart in the arm that computed it: digit_of's `'just(c - 48)` is `return c - 48`. A
// condition L4 made as c's negation joins with the arms crossed. PlantChoicesApart stages the second choice apart.
// PlantFusedArmStale keeps gone, in a fused choice's arm, a version only the other arm wrote over (TestAFusedArmReadsItsOwnPath).
var PlantFusedArmStale bool

func (e *ev) fuse(cv ir.V, a, b func() Val, both func(undo func())) (Val, bool) {
	L := e.lastIf[e.cur]
	if L == nil || PlantChoicesApart || e.logic != nil || L.r != e.cur || len(e.cur.Stmts) != L.idx+1 ||
		e.cur.Stmts[L.idx].Op != ir.OIf || e.nwrites != L.nwrites || e.nloc != L.nloc {
		return nil, false
	}
	fs := []func() Val{a, b}
	switch {
	case cv == L.cv:
	case e.negOf[cv] == L.cv && e.negOf != nil:
		fs = []func() Val{b, a}
	default:
		return nil, false
	}
	stmt := &e.cur.Stmts[L.idx]
	oldArgs := make([][]ir.V, len(L.xs))
	var undone func() // the first choice as it was, where the second is refused
	if e.asking() {
		var back []func()
		for _, old := range L.xs {
			r, stmts, closed, over, args := old.r, len(old.r.Stmts), old.r.closed, old.r.over, append([]ir.V(nil), old.r.Args...)
			back = append(back, func() { r.Stmts, r.closed, r.over, r.Args = r.Stmts[:stmts], closed, over, args })
		}
		undone = func() {
			for _, f := range back {
				f()
			}
		}
	}
	var xs []exit
	var over []ir.V
	for i, old := range L.xs {
		r := old.r
		oldArgs[i] = append([]ir.V(nil), r.Args...)
		sr, ss, sren := e.cur, e.store, e.ren
		no := len(e.outer)
		ended := false
		restore := func() { // as within's, also where the arm does not end
			if !ended && PlantRegionStateLeaks {
				return
			}
			e.outer = e.outer[:no]
			e.cur, e.store, e.ren = sr, ss, sren
		}
		e.outer = append(e.outer, sr)
		e.cur, e.store = r, copyStore(old.store)
		e.ren = make(map[ir.V]ir.V, len(old.ren)+len(L.res))
		for k, v := range old.ren {
			e.ren[k] = v
		}
		for j, v := range L.res {
			if j < len(r.Args) {
				e.ren[v] = r.Args[j]
			}
		}
		was, had := e.truthOf[L.cv]
		if e.truthOf == nil {
			e.truthOf = map[ir.V]bool{}
		}
		e.truthOf[L.cv] = i == 0
		func() {
			defer func() {
				if had {
					e.truthOf[L.cv] = was
				} else {
					delete(e.truthOf, L.cv)
				}
				restore()
			}()
			// A VERSION ANOTHER ARM WROTE OVER STANDS ON THIS ONE: the first choice's join marked gone what either arm wrote
			// over (again_), since after the join the buffer may be either arm's; but this arm is re-entered here, on its own
			// path, its store its own, and what only the other arm wrote over is live on it. `case h { 'some -> (); 'none ->
			// t[1] := 5 }` then `case h { 'some(v) -> t[2] + v; … }` read t in the 'some arm and was refused as reading it after
			// the store (p3bound-2026-12-11). Lifted while the arm is evaluated, marked again after. PlantFusedArmStale keeps it gone.
			var lifted []ir.V
			if !PlantFusedArmStale {
				own := map[ir.V]bool{}
				for _, v := range r.over {
					own[v] = true
				}
				for j, other := range L.xs {
					if j == i {
						continue
					}
					for _, v := range other.r.over {
						if by, gone := e.gone[v]; gone && by == "a store on one path" && !own[v] {
							delete(e.gone, v)
							lifted = append(lifted, v)
						}
					}
				}
			}
			n := len(e.log)
			v := e.armsOf(fs[i]())
			xs = append(xs, exit{r, v, e.store, e.ren})
			ended = true
			r.over = append(r.over, e.log[n:]...)
			e.forget(n)
			for _, v := range lifted {
				if _, again := e.gone[v]; !again {
					e.gone[v] = "a store on one path"
				}
			}
		}()
		if !r.closed {
			over = append(over, r.over...)
		}
	}
	both(undone)
	e.again_(over)
	v, st, res := e.merge(xs, L.mark, e.store)
	e.store = st
	// the fused choice's φs are c's as the first's were: a constant per arm is L4's (save's tag, the second choice remade by
	// result.err_map's case; PlantFusedChoiceUnrecorded)
	if !xs[0].r.closed && !xs[1].r.closed && !PlantFusedChoiceUnrecorded {
		e.constChoices(v, xs[0].val, xs[1].val, L.cv, L.mark)
	}
	for i, x := range xs {
		if x.r.closed {
			x.r.T, x.r.Args = ir.TUnreachable, nil
			continue
		}
		x.r.Args = append(oldArgs[i], x.r.Args...)
	}
	stmt.Res = append(stmt.Res, res...)
	if xs[0].r.closed && xs[1].r.closed {
		e.cur.closed = true
	}
	e.sayJoin(v, L.cv, xs, L.mark) // the arms are the first choice's, in its order
	e.afterOne(L.cv, xs)
	if !xs[0].r.closed && !xs[1].r.closed {
		e.lastIf[e.cur] = &lastChoice{e.cur, L.idx, xs, append(append([]ir.V(nil), L.res...), res...), L.mark, L.cv, e.nwrites, e.nloc}
	} else {
		delete(e.lastIf, e.cur)
	}
	return v, true
}

// PlantChoicesApart stages a choice on the condition of the one right before it apart from it.
var PlantChoicesApart bool

// PlantNegationOfComparisonOnly writes L4's ¬c only where c is a comparison, as before: a host's test against its second
// constant keeps the tag (TestACaseOverAChoiceIsDecidedInItsArms).
var PlantNegationOfComparisonOnly bool

// oneOf is what every arm's value is of: a variant, or a plain product. A pair chosen by an `if` was of nothing said, and `f(if c { (0, 7) } else { (1, 5) })` passed for an
// Option(Int), its first number read as the tag (plainvalue-2026-12-24). PlantJoinedPairOfNothing.
func (e *ev) oneOf(first Val, vs []Val) string {
	of := ""
	for _, v := range vs {
		t, ok := v.(tup)
		if !ok || PlantJoinedPairOfNothing {
			continue
		}
		s := t.variantOf(e)
		if s != "" && of != "" && s != of && e.logic == nil {
			e.refuseArms(first, v)
		}
		if s != "" {
			of = s
		}
	}
	return of
}

// PlantJoinedPairOfNothing forgets it (TestAPairIsNoOption).
var PlantJoinedPairOfNothing bool

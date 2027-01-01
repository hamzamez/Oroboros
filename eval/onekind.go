package eval

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// TWO VALUES OF NO ONE SET (onekind-2026-12-23). A table's entries, a map's keys and its values, what a `var` holds, a loop's variable over its rounds and
// what two arms give are each values of ONE set, so where two of them lie in no set together the program is refused. The question was asked in each place by
// a list of its own, of the four scalars mostly, and what no list named went through: a pair stored among a map's integers restarted the map's scope at the
// pair's shape, whose integers restarted it at theirs, without end. It is one relation, by recursion on the value:
//
//	two products       are apart where their lengths are, or two parts in one place;
//	two variants       where they are of two sets, or two payloads of one slot;
//	two records        where their labels differ, or two fields of one label;
//	any others         where their kinds are, ℤ within ℚ (numbers.md §1).
//
// What is not known here (what a table holds, a host's value) is apart from nothing: the typing asks it (ir/sorts.go).
func (e *ev) twoSets(a, b Val) bool {
	if e.logic != nil || PlantTwoKindsTogether {
		return false
	}
	a, b = e.read(a), e.read(b)
	switch x := a.(type) {
	case tup:
		if y, ok := b.(tup); ok {
			if s, t := x.variantOf(e), y.variantOf(e); s != "" && t != "" && s != t {
				return true
			}
			return len(x.vs) != len(y.vs) || e.anyTwoSets(x.vs, y.vs)
		}
	case rec:
		if y, ok := b.(rec); ok {
			if len(x.labels) != len(y.labels) {
				return true
			}
			for i, l := range x.labels {
				if y.labels[i] != l {
					return true
				}
			}
			return e.anyTwoSets(x.vs, y.vs)
		}
	}
	return kindsApart(e.oneKind(a), e.oneKind(b))
}

func (e *ev) anyTwoSets(xs, ys []Val) bool {
	for i := range xs {
		if e.twoSets(xs[i], ys[i]) {
			return true
		}
	}
	return false
}

// refuseArms refuses two arms of no one set, by the first part of theirs that differs: a pair whose second is a String beside one whose second is an Int.
func (e *ev) refuseArms(a, b Val) {
	for {
		x, ok := e.read(a).(tup)
		y, too := e.read(b).(tup)
		if !ok || !too || len(x.vs) != len(y.vs) || !e.anyTwoSets(x.vs, y.vs) || x.variantOf(e) != y.variantOf(e) {
			break
		}
		for i := range x.vs {
			if e.twoSets(x.vs[i], y.vs[i]) {
				a, b = x.vs[i], y.vs[i]
				break
			}
		}
	}
	e.refuse("one arm of a choice gives %s and another %s: no set holds both", e.armSaid(a), e.armSaid(b))
}

// oneKind is a value's kind for twoSets, "" where it is not known: a tag is of its variant's set, and a handle's kinds are ordered by their target (ADR 0266).
func (e *ev) oneKind(v Val) string {
	if t := e.tagOf(v); t != "" {
		return "'" + t
	}
	k := e.sortOf(v)
	if e.tg.HandleKind(k) {
		return ""
	}
	if _, known := v.(dyn); known && k == "int" { // a tag that came through a join is an integer of no set said
		return "int?"
	}
	return k
}

// kindsApart is the relation on kinds: two known, ℤ within ℚ, and an integer that may be a tag no tag's opposite.
func kindsApart(x, y string) bool {
	may := func(a, b string) bool {
		return a == "int?" && (b == "int" || b == "num" || strings.HasPrefix(b, "'")) || a == "int" && b == "num"
	}
	return x != "" && y != "" && x != y && !may(x, y) && !may(y, x)
}

// ofItsVariant asks that a value claimed in a variant's set is a value of it, and not of another shaped alike: a pair of integers passed for an Option(Int), its first
// part read as the tag.
func (e *ev) ofItsVariant(v Val, ty, where string) {
	if _, ok := e.prog.variant(ty); !ok || e.logic != nil || PlantTwoKindsTogether {
		return
	}
	head, _, applied := core.Applied(ty)
	if !applied {
		head = ty
	}
	switch w := e.read(v).(type) {
	case absent:
	case tup:
		if s := w.variantOf(e); s != "" && s != head {
			if e.nameOf(v) == e.armSaid(w) { // a value written, whose name is what it is of
				e.refuse("%s is %s, but %s is required here", where, e.armSaid(w), core.ShowSet(ty))
			}
			e.refuse("%s: %s is %s, but %s is required here", where, e.nameOf(v), e.armSaid(w), core.ShowSet(ty))
		} else if s == head {
			e.ended(kind_)
		}
	default:
		if made, given := e.hostGiven(v); given && made != "" && !ir.PlantHeaderTakesAnyObject {
			e.refuse("%s: %s is the host's %s, but %s is required here", where, e.nameOf(v), core.ShowSet(made), core.ShowSet(ty))
		}
		if e.sortOf(v) != "" && e.setOfVal(v) != "" {
			e.refuse("%s: %s is %s, but %s is required here", where, e.nameOf(v), e.setOfVal(v), core.ShowSet(ty))
		}
	}
}

// keyKind asks that a map's key is an integer or a text, the two sets a host's map has keys of (maps.md).
func (e *ev) keyKind(k Val) {
	if e.logic != nil || PlantTwoKindsTogether {
		return
	}
	switch s := strings.TrimSuffix(e.oneKind(e.read(k)), "?"); s {
	case "", "int", "string":
	default:
		if e.nameOf(k) == e.armSaid(k) {
			e.refuse("a map's key is an integer or a string, and this one is of %s: a lookup needs a dictionary whose equality is the key's on every target, built for the "+
				"two alone (maps.md §2, ADR 0189)", e.armSaid(k))
		}
		e.refuse("a map's key is an integer or a string, and %s is %s: a lookup needs a dictionary whose equality is the key's on every target, built for the two alone "+
			"(maps.md §2, ADR 0189)", e.nameOf(k), e.armSaid(k))
	}
}

// variantOf is the set of the variant a tuple is a value of, "" where it is of none or that is not known; plain where it is a product written as one.
func (t tup) variantOf(e *ev) string {
	if t.of != "" {
		return t.of
	}
	if len(t.vs) == 0 {
		return plainProduct
	}
	if s := e.tagOf(t.vs[0]); s != "" {
		return s
	}
	if _, ok := t.vs[0].(dyn); ok { // it may be a tag that came through a join
		return ""
	}
	return plainProduct
}

// shapeOf is a value's shape, which remembers of a variant's what set it is of, its tag forgotten with its leaves.
func (e *ev) shapeOf(v Val) Val {
	switch w := e.addressed(shapeOf(v), v).(type) {
	case tup:
		vs := make([]Val, len(w.vs))
		for i := range vs {
			vs[i] = e.shapeOf(v.(tup).vs[i])
		}
		w = w.with(vs)
		w.of = v.(tup).variantOf(e)
		return w
	default:
		return w
	}
}

const plainProduct = "#product"

// AN ADDRESS'S SET IS PART OF THE SHAPE of what holds one: whom a message may be sent to is known of an address by what set it is of (ADR 0270), and one read back out of a table or a map is
// of the set of those put in it, as a tag is of its variant's. It is a leaf of its own number, as a zero's of madeOf. PlantAddressSetForgotten keeps a bare leaf.
func (e *ev) addressed(shape, v Val) Val {
	if PlantAddressSetForgotten {
		return shape
	}
	var leaves []Val
	for i, a := range atoms(v) {
		if d, ok := a.(dyn); ok {
			if _, ok := core.AddressOf(e.hostTy[d.v]); ok {
				if leaves == nil {
					leaves = append(leaves, atoms(shape)...)
				}
				leaves[i] = dyn{e.addressLeaf(e.hostTy[d.v])}
			}
		}
	}
	if leaves == nil {
		return shape
	}
	return with(shape, leaves)
}

// PlantAddressSetForgotten: an address read back out of a table or a map is of no set (TestAnAddressInATable).
var PlantAddressSetForgotten bool

// firstAddress numbers the leaves of addresses, one a set, from here down.
const firstAddress = ir.V(-100)

func (e *ev) addressLeaf(ty string) ir.V {
	i := slices.Index(e.addressSets, ty)
	if i < 0 {
		i = len(e.addressSets)
		e.addressSets = append(e.addressSets, ty)
	}
	v := firstAddress - ir.V(i)
	e.hostTy[v], e.sorts[v] = ty, e.kindOf(ty)
	return v
}

// saysAddress says shape s has an address's leaf where was had one of no set.
func saysAddress(was, s Val) bool {
	w := atoms(was)
	for i, l := range atoms(s) {
		if isAddress(l) && i < len(w) && !isAddress(w[i]) {
			return true
		}
	}
	return false
}

// isAddress says a leaf is an address's.
func isAddress(v Val) bool { d, ok := v.(dyn); return ok && d.v <= firstAddress }

// ofLeaves gives what is read out of a table or a map of a shape the sets its leaves say.
func (e *ev) ofLeaves(shape Val, vs []Val) []Val {
	for i, l := range atoms(shape) {
		if x, ok := vs[i].(dyn); ok && isAddress(l) {
			d := l.(dyn)
			e.hostTy[x.v], e.sorts[x.v] = e.hostTy[d.v], e.sorts[d.v]
		}
	}
	if !PlantTagReadOfNoSet {
		e.tagLeaves(shape, vs)
	}
	return vs
}

// tagLeaves gives each tag among the leaves vs of a value of this shape the set that the shape says it is of (ADR 0196): a tag read back was of none, and a `case` of another set took it apart.
func (e *ev) tagLeaves(shape Val, vs []Val) {
	if len(vs) == 0 {
		return
	}
	var parts []Val
	switch t := shape.(type) {
	case tup:
		if x, ok := vs[0].(dyn); ok && len(t.vs) > 0 && t.of != "" && t.of != plainProduct && e.tagsOf[x.v] == "" {
			e.tagsOf[x.v] = t.of
		}
		parts = t.vs
	case rec:
		parts = t.vs
	}
	for _, p := range parts {
		n := len(atoms(p))
		if n > len(vs) {
			return
		}
		e.tagLeaves(p, vs[:n])
		vs = vs[n:]
	}
}

// PlantTagReadOfNoSet: a tag read back out of a table or a map is of no set (TestATagReadBackIsOfItsSet).
var PlantTagReadOfNoSet bool

// holdsAddresses asks that an address stored among others is of their set; a table that has none yet is begun again as one of its set.
func (e *ev) holdsAddresses(shape, x Val, where string) {
	leaves, vs := atoms(shape), atoms(x)
	if len(leaves) != len(vs) || PlantAddressSetForgotten {
		return
	}
	for i, a := range vs {
		d, ok := a.(dyn)
		if !ok {
			continue
		}
		at, ok := core.AddressOf(e.hostTy[d.v])
		if !ok {
			continue
		}
		l, _ := leaves[i].(dyn)
		if unfound(l.v) {
			panic(reshape{shape: e.shapeOf(x), was: shape})
		}
		if was, _ := core.AddressOf(e.hostTy[l.v]); isAddress(l) && was != at {
			e.refuse("%s holds %s, and what is stored in it here is %s: it holds values of one set (data.md)", where, core.ShowSet(e.hostTy[l.v]), core.ShowSet(e.hostTy[d.v]))
		}
	}
}

// refines says shape s says all that was says and more: a leaf may turn out to be of several parts, and what has parts keeps them. A scope restarted at a
// shape is restarted at one that refines it, so it is restarted finitely often: each restart opens a leaf, and a shape's leaves are a value's.
func refines(s, was Val) bool {
	switch w := was.(type) {
	case tup:
		t, ok := s.(tup)
		if !ok || len(t.vs) != len(w.vs) {
			return false
		}
		for i := range w.vs {
			if !refines(t.vs[i], w.vs[i]) {
				return false
			}
		}
		return true
	case rec:
		t, ok := s.(rec)
		if !ok || len(t.vs) != len(w.vs) {
			return false
		}
		for i := range w.vs {
			if t.labels[i] != w.labels[i] || !refines(t.vs[i], w.vs[i]) {
				return false
			}
		}
		return true
	}
	return true
}

// stores asks that what is stored is of the kind of what the table or the map holds, by its shape.
func (e *ev) stores(shape, x Val, where string) {
	if shape == nil || e.logic != nil || PlantTwoKindsTogether {
		return
	}
	s := shape
	x = e.read(x)
	e.holdsAddresses(shape, x, where)
	_, parts := s.(tup)
	_, fields := s.(rec)
	u, unit := x.(tup)
	if d, leaf := s.(dyn); !parts && !fields && !(unit && len(u.vs) == 0) && !(leaf && madeLeaf(d.v)) {
		return
	}
	if _, gone := x.(absent); gone {
		return
	}
	if d, ok := s.(dyn); ok && madeLeaf(d.v) && e.twoSets(s, x) {
		for _, m := range madeOf {
			if m.leaf == d.v {
				e.refuse("this table is made of %s, and what is stored in it here is %s: make it of a value of that set", m.said, e.armSaid(x))
			}
		}
	}
	if e.twoSets(s, x) || single(x) && (parts || fields) || unit && len(u.vs) == 0 && !parts && !fields {
		e.refuse("%s holds %s, and what is stored in it here is %s: it holds values of one set (data.md)", where, e.shapeSaid(s), e.armSaid(x))
	}
}

// holdsKind asks that what is written in a `var` is of the kind of what it holds, where that is known.
func (e *ev) holdsKind(p place, x Val) {
	was, ok := e.store[p.l]
	for _, l := range p.path {
		r, is := was.(rec)
		if !is {
			return
		}
		was = e.get(r, l)
	}
	if !ok || !e.twoSets(was, x) {
		return
	}
	name := "a `var`"
	if n := e.placeName[p.l]; n != "" {
		name = core.ShowName(n)
	}
	e.refuse("%s holds %s, and what is written in it here is %s: a `var` holds values of one set", name, e.armSaid(was), e.armSaid(x))
}

// shapeSaid is a shape in a message: a variant by its set, and any other by its parts.
func (e *ev) shapeSaid(s Val) string {
	switch t := s.(type) {
	case tup:
		if t.of != "" && t.of != plainProduct {
			return "values of " + core.ShowSet(t.of)
		}
		if len(t.vs) == 0 {
			return "()"
		}
		var sets []string
		for _, x := range t.vs {
			if s := e.setOfVal(x); s != "" {
				sets = append(sets, s)
			}
		}
		if len(sets) == len(t.vs) {
			return "values of " + strings.Join(sets, " × ")
		}
		return fmt.Sprintf("tuples of %d", len(t.vs))
	case rec:
		return "records of " + strings.Join(t.labels, ", ")
	}
	return "single values"
}

// madeOf is what a buffer made of a zero is known to hold: a shape's leaf is a value never placed, and these three have a kind.
// unfound is the leaf of a shape no store has said yet, and unfoundOf that of the buffer the syntax's node id makes, so that what a store says is said of it and of no other.
func unfound(v ir.V) bool { return v == -1 || v <= -1000 }

func unfoundOf(id int) ir.V { return ir.V(-1000 - id) }

func madeLeaf(v ir.V) bool { return v < -1 && v > -1000 }

// zerosOfPoint is what a buffer made of `0.0` is claimed to be.
const zerosOfPoint = "buffer f64"

var madeOf = map[string]struct {
	leaf             ir.V
	sort, elem, said string
}{
	core.ZerosSet: {-2, "num", core.NumType, "0, a number"},
	"buffer bool": {-3, "bool", "bool", "false, a truth value"},
	zerosOfPoint:  {-4, "num", "f64", "0.0, a number"},
}

// zeroParts is a fresh buffer made of a product of zeros: its elements have those parts, of those kinds, and each column is the host's zeroed memory.
func (e *ev) zeroParts(v Val, parts string) Val {
	w, ok := e.read(v).(tab)
	if !ok {
		return v
	}
	shape, by := tup{of: plainProduct}, map[rune]string{'n': core.ZerosSet, 'b': "buffer bool", 'f': "buffer f64"}
	for _, p := range parts {
		m := madeOf[by[p]]
		e.sorts[m.leaf] = m.sort
		shape.vs = append(shape.vs, dyn{m.leaf})
	}
	if len(w.cols) != len(shape.vs) { // it was made of one column, before anything was said of its elements
		panic(reshape{shape: shape, was: w.shape})
	}
	if !ir.PlantZerosOfAnyKind {
		for i, p := range parts {
			m := madeOf[by[p]]
			if d, ok := w.cols[i].(dyn); ok {
				e.b.OwesElement(d.v, m.elem, m.said, e.line)
			}
		}
	}
	w.shape = shape
	return w
}

// single says a value is one, of no parts.
func single(v Val) bool {
	switch v.(type) {
	case tup, rec, absent:
		return false
	}
	return true
}

// PlantTwoKindsTogether lets values of two sets be one table's, one map's, one `var`'s or one loop's (TestAValueOfTheWrongSetIsRefused).
var PlantTwoKindsTogether bool

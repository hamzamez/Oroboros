package eval

import (
	"math"
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// Val is a value of the compiler (spec/eval.md §1).
type Val interface{}

type (
	// dyn is an unknown, a value of the IR.
	dyn struct{ v ir.V }
	// lit is a constant.
	lit struct{ t *core.Term }
	// num is an integer past the word, exactly (ADR 0156).
	num struct{ n *big.Int }
	// absent is ⊥: a slot no constructor selects, and what follows a crash.
	absent struct{}
	// tup is a product's value, a variant's its tag and its slots. rel is what it owes where it is of a relevant variant, nil where it owes nothing: of the value, so it goes where the value goes,
	// and what makes the same value again keeps it (with).
	tup struct {
		vs  []Val
		rel *relevance
		// part says it is a segment of a loop's state, its table and its two ends (opened, part.go)
		part bool
		// of is, in a table's or a map's shape, the variant its elements are values of (onekind.go), "" where that is not known
		of string
	}
	rec struct {
		labels []string
		vs     []Val
	}
	// rule is a table by a rule, graph one by its values, both static. A rule is the graph {(k, f(k))} in the state it is made in: at
	// is what the places its λ reaches held then (ruleOf), nil where it reaches none.
	rule struct {
		n, f Val
		at   *held
		into string // the set of doubles its entries are included in, where it is given to a host as a table of them (asDouble)
	}
	graph struct{ vs []Val }
	// eitherOf is, in a claim, a choice of two tables of which one is static and so no term of the logic: x where p, y where not. What is said of it is said of
	// both, each under its arm: v ∈ S is (p ⇒ x ∈ S) ∧ (¬p ⇒ y ∈ S), and its length and its entries are choices of theirs.
	eitherOf struct {
		p    *ir.Prop
		x, y Val
	}
	// tab is a table the program has: an element's shape, and a column for each of its atoms. A live one is a buffer's version, and a
	// fresh one a buffer's whose scope has ended and which nothing else holds.
	tab struct {
		shape Val
		cols  []Val
		live  bool
		fresh []ir.V // the columns as they were before their freezing
		// strided is a table a host gave: one column, an element's atoms beside each other in it
		strided bool
		// at is of a strided one the place of each atom in an element, nil where they are in the shape's order
		at []int
		// named is a fresh one a name used again holds: read wherever the name is, so its storage is nobody's to take (heldBy)
		named bool
	}
	// mapv is a map, its value's shape beside it: nil where nothing is in it yet.
	mapv struct {
		shape Val
		v     Val
		live  bool
		cap   Val // what it holds at most, where it is said
	}
	// mapLit is a map given by its rows.
	mapLit struct{ rows [][2]Val }
	// clo is a λ where it is; def is the definition it is, whose header its calls owe.
	saidOf struct {
		at  int
		set string
		phi Val
	}
	clo struct {
		lam Lam
		env *env
		def string
		src *core.Term // a condition's as written, its names and its key (over), for a message
		ns  []string
		key string
		no  int64 // an invariant's number
		// said is the way back from src's `result` and `result#j` to the names the header gives its results (core.Sig.Said)
		said map[string]string
		// dom is the arrow a definition's parameter binds it at, `g ∈ fn(x ∈ 0..9) (Int)`: each argument's set, "" where it
		// says nothing, owed where the λ is applied (id_T ∘ f ∘ id_S), said as domOf's parameter domParam
		dom []string
		// cod is the set the arrow says its answer is in, owed of each answer where it is applied; "" where that is a range, which a sentence of the `where` says of every argument, or says nothing
		cod string
		// says are what the header says of the arguments together beyond their sets, `fn(i ∈ 0..len(a) - 1)`, each with the place and the set of the one it is of (core.AppliedTo)
		says []saidOf
		// given says it is the function a call gave a definition's arrow (element.go, whole)
		given bool
		// into says of each parameter that it is lent, of a function given as a method that writes what it is lent (object.go)
		into []bool
		// methods are, of a function given as a method, the object's own functions, by name: what is said of the object is said by them
		methods map[string]Val
		// domT is, of each argument, the table whose elements it is one of, `c ∈ fn(u ∈ elems(t), …)`, nil where its set is another
		domT            []Val
		domOf, domParam string
	}
	// part is a primitive or a definition applied to some of its arguments.
	glob struct{ name string }
	// place is a location and a path into what it holds.
	// of is the window b[lo:hi] of a buffer it is, if one.
	place struct {
		l    int
		path []string
		of   *window
	}
	// set is a set's canonical spelling.
	set struct{ ty string }
	// seg is a table's segment b[lo:hi], not yet a table.
	seg struct {
		b, lo, hi Val
		name      string // the binder it is bound to, for a message
	}
	// word is a variadic call's list, written as one.
	word struct{ x Val }
	// out is a host's cell for this one call.
	out struct {
		ty string
		no int64 // its claim's number
	}
	// changes marks, in a loop's state, an atom a back edge changes.
	changes struct{}
)

// window is a place's part, lo..hi of what it holds.
type window struct{ lo, hi Val }

// env is an environment: the names each binder around a tree binds.
type env struct {
	vs []Val
	up *env
}

func (e *env) at(d, i int) Val {
	for ; d > 0; d-- {
		e = e.up
	}
	return e.vs[i]
}

// relevance is that a value is used on every path (ADR 0043), and the definition whose result it is, for a message.
type relevance struct{ from string }

// with is t of other components, the same value still: one said to be in its set, read after a join, or left by a scope.
func (t tup) with(vs []Val) tup {
	if PlantRelevanceLeftBehind {
		return tup{vs: vs, part: t.part, of: t.of}
	}
	return tup{vs, t.rel, t.part, t.of}
}

// PlantRelevanceLeftBehind makes a value again without what it owes, as before (TestAFailureInItsSetIsStillOwed).
var PlantRelevanceLeftBehind bool

func unit() Val { return tup{} }

func integer(n int64) Val { return lit{core.Int(n)} }

func boolean(b bool) Val { return lit{core.Bool(b)} }

// truth is a constant truth value's.
func truth(v Val) (bool, bool) {
	l, ok := v.(lit)
	if !ok || l.t.Kind != core.KBool {
		return false, false
	}
	return l.t.IsTrue(), true
}

// atoms are a value's leaves, in order.
func atoms(v Val) []Val {
	var o []Val
	switch v := v.(type) {
	case tup:
		for _, x := range v.vs {
			o = append(o, atoms(x)...)
		}
		return o
	case rec:
		for _, x := range v.vs {
			o = append(o, atoms(x)...)
		}
		return o
	case tab:
		return v.cols
	case mapv:
		return []Val{v.v}
	}
	return []Val{v}
}

// refill is v with vs in the places of its leaves, and what is left of vs.
func refill(v Val, vs []Val) (Val, []Val) {
	each := func(xs []Val) []Val {
		out := make([]Val, len(xs))
		for i, x := range xs {
			out[i], vs = refill(x, vs)
		}
		return out
	}
	switch s := v.(type) {
	case tup:
		return s.with(each(s.vs)), vs
	case rec:
		return rec{s.labels, each(s.vs)}, vs
	case tab:
		return tab{shape: s.shape, cols: append([]Val(nil), vs[:len(s.cols)]...), live: s.live, strided: s.strided}, vs[len(s.cols):]
	case mapv:
		return mapv{s.shape, vs[0], s.live, s.cap}, vs[1:]
	}
	return vs[0], vs[1:]
}

// with is v with vs in the places of its leaves.
func with(v Val, vs []Val) Val { w, _ := refill(v, vs); return w }

// shapeOf is v with its leaves forgotten.
func shapeOf(v Val) Val {
	as := append([]Val(nil), atoms(v)...)
	for i := range as {
		as[i] = dyn{-1}
	}
	return with(v, as)
}

// like is v's leaves where shape's are: one for each of an absent value's.
func like(shape, v Val) []Val {
	if _, ok := v.(absent); ok {
		out := make([]Val, len(atoms(shape)))
		for i := range out {
			out[i] = absent{}
		}
		return out
	}
	var o []Val
	switch s := shape.(type) {
	case tup:
		w, ok := v.(tup)
		if !ok || len(w.vs) != len(s.vs) {
			return []Val{v}
		}
		for i := range s.vs {
			o = append(o, like(s.vs[i], w.vs[i])...)
		}
		return o
	case rec:
		w, ok := v.(rec)
		if !ok || len(w.vs) != len(s.vs) {
			return []Val{v}
		}
		for i := range s.vs {
			o = append(o, like(s.vs[i], w.vs[i])...)
		}
		return o
	case tab:
		if w, ok := v.(tab); ok {
			return w.cols
		}
	case mapv:
		if w, ok := v.(mapv); ok {
			return []Val{w.v}
		}
	}
	return []Val{v}
}

// PlantRecordOfOneWhole stores a record in a buffer of bare values as one, its shape unlearned (TestARecordOfOneFieldIsItsField).
var PlantRecordOfOneWhole bool

// same is whether a and b are one value wherever either is, made before mark.
// sameValue is whether two static values are one, at any mark.
func sameValue(a, b Val) bool { return same(a, b, ir.V(math.MaxInt32)) }

func same(a, b Val, mark ir.V) bool {
	switch a := a.(type) {
	case dyn:
		b, ok := b.(dyn)
		return ok && a.v == b.v && a.v < mark
	case lit:
		b, ok := b.(lit)
		return ok && a.t.Equal(b.t)
	case num:
		b, ok := b.(num)
		return ok && a.n.Cmp(b.n) == 0
	case shifted:
		b, ok := b.(shifted)
		return ok && same(a.b, b.b, mark) && same(a.lo, b.lo, mark)
	case seg:
		b, ok := b.(seg)
		return ok && same(a.b, b.b, mark) && same(a.lo, b.lo, mark) && same(a.hi, b.hi, mark)
	case length:
		b, ok := b.(length)
		return ok && same(a.t, b.t, mark)
	case absent:
		_, ok := b.(absent)
		return ok
	case clo:
		b, ok := b.(clo)
		if !ok || len(a.lam.Params) != len(b.lam.Params) || a.lam.id != b.lam.id {
			return false
		}
		return sameEnv(a.env, b.env, mark)
	case glob:
		b, ok := b.(glob)
		return ok && a == b
	case set:
		b, ok := b.(set)
		return ok && a == b
	case place:
		b, ok := b.(place)
		if !ok || a.l != b.l || len(a.path) != len(b.path) || (a.of == nil) != (b.of == nil) {
			return false
		}
		if a.of != nil && (!same(a.of.lo, b.of.lo, mark) || !same(a.of.hi, b.of.hi, mark)) {
			return false
		}
		for i := range a.path {
			if a.path[i] != b.path[i] {
				return false
			}
		}
		return true
	case slot:
		b, ok := b.(slot)
		return ok && a.name == b.name && len(a.path) == len(b.path)
	case tup:
		b, ok := b.(tup)
		return ok && sames(a.vs, b.vs, mark)
	case rec:
		b, ok := b.(rec)
		return ok && sames(a.vs, b.vs, mark)
	case graph:
		b, ok := b.(graph)
		return ok && sames(a.vs, b.vs, mark)
	case rule:
		b, ok := b.(rule)
		return ok && same(a.n, b.n, mark) && same(a.f, b.f, mark) && sameHeld(a.at, b.at, mark)
	case tab:
		b, ok := b.(tab)
		return ok && sames(a.cols, b.cols, mark)
	case mapv:
		b, ok := b.(mapv)
		return ok && same(a.v, b.v, mark)
	}
	return false
}

func sames(a, b []Val, mark ir.V) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !same(a[i], b[i], mark) {
			return false
		}
	}
	return true
}

func sameEnv(a, b *env, mark ir.V) bool {
	for a != b {
		if a == nil || b == nil || !sames(a.vs, b.vs, mark) {
			return false
		}
		a, b = a.up, b.up
	}
	return true
}

// choice is a choice of two functions on a condition the program computes (the book's 5.10): no value it holds, a value of
// staging whose one elimination, an application, distributes over it.
type choice struct{ c, a, b Val }

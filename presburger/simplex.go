package presburger

import (
	"cmp"
	"github.com/hamzamez/oroboros/tally"
	"math"
	"math/big"
	"math/bits"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// THE QUICK DECISION: the simplex method with bounds that are asserted and retracted (Dutertre and de Moura 2006), under DPLL's search,
// over ℚ, with a bound of an integer form tightened to an integer and a few branches on a value that is none. Unsat is ℤ's: what has no
// rational model, or none on either side of a branch, has no integer one. SAT IS A MODEL'S (quicksat-2026-12-15): where the search ends
// on values that are integers, satisfying every formula it was given, and it read every one whole (no quantifier it leaves to the Omega
// test, no bound past its limit), those values are a model in ℤ, and the formulas are satisfiable. Anything else is the Omega test's to say.

// A rational is two words where they hold it, and a big one where they do not (d = 0): the words' operations are tried, and what passes one is done again exactly (z.go's rule).
type rat struct {
	n, d int64
	r    *big.Rat
}

var zero_ = rat{0, 1, nil}

// ratOf is an integer as a rational.
func ratOf(a Z) rat {
	if n, ok := a.Int64(); ok {
		return rat{n, 1, nil}
	}
	return rat{0, 0, new(big.Rat).SetInt(a.Big())}
}

func (a rat) big() *big.Rat {
	if a.d == 0 {
		return a.r
	}
	return big.NewRat(a.n, a.d)
}

// ofBig is r in two words where they hold it.
func ofBig(r *big.Rat) rat {
	if PlantCoefficientWord {
		panic(errOverflow)
	}
	if r.Num().BitLen() <= 62 && r.Denom().BitLen() <= 62 {
		return rat{r.Num().Int64(), r.Denom().Int64(), nil}
	}
	if r.Num().BitLen()+r.Denom().BitLen() > 2*coefficientsEnd {
		panic(errOverflow)
	}
	return rat{0, 0, r}
}

func (a rat) whole() bool { return a.d == 1 || a.d == 0 && a.r.IsInt() }

func (a rat) sign() int {
	if a.d == 0 {
		return a.r.Sign()
	}
	return Z{n: a.n}.Sign()
}

// mul64 and add64 are the words' product and sum, false where a word does not hold it.
func mul64(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(abs64(a), abs64(b))
	if hi != 0 || lo > 1<<62 {
		return 0, false
	}
	if (a < 0) != (b < 0) {
		return -int64(lo), true
	}
	return int64(lo), true
}

func abs64(a int64) uint64 {
	if a < 0 {
		return uint64(-a)
	}
	return uint64(a)
}

func add64(a, b int64) (int64, bool) {
	c := a + b
	return c, !((a > 0) == (b > 0) && (c > 0) != (a > 0) && a != 0 && b != 0) && c != math.MinInt64
}

func gcd64(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func mk(n, d int64) rat {
	if d < 0 {
		n, d = -n, -d
	}
	if d != 1 {
		if g := gcd64(n, d); g > 1 {
			n, d = n/g, d/g
		}
	}
	return rat{n, d, nil}
}

func (a rat) add(b rat) rat {
	if a.d == 1 && b.d == 1 {
		if n, ok := add64(a.n, b.n); ok {
			return rat{n, 1, nil}
		}
	} else if a.d != 0 && b.d != 0 {
		x, ok1 := mul64(a.n, b.d)
		y, ok2 := mul64(b.n, a.d)
		d, ok3 := mul64(a.d, b.d)
		if n, ok := add64(x, y); ok && ok1 && ok2 && ok3 {
			return mk(n, d)
		}
	}
	return ofBig(new(big.Rat).Add(a.big(), b.big()))
}
func (a rat) neg() rat {
	if a.d == 0 {
		return rat{0, 0, new(big.Rat).Neg(a.r)}
	}
	return rat{-a.n, a.d, nil}
}
func (a rat) sub(b rat) rat { return a.add(b.neg()) }
func (a rat) mul(b rat) rat {
	if a.d != 0 && b.d != 0 {
		n, ok := mul64(a.n, b.n)
		d, ok1 := mul64(a.d, b.d)
		if ok && ok1 {
			return mk(n, d)
		}
	}
	return ofBig(new(big.Rat).Mul(a.big(), b.big()))
}
func (a rat) inv() rat {
	if a.d == 0 {
		return ofBig(new(big.Rat).Inv(a.r))
	}
	return mk(a.d, a.n)
}
func (a rat) less(b rat) bool {
	if a.d == 1 && b.d == 1 {
		return a.n < b.n
	}
	if a.d != 0 && b.d != 0 {
		x, ok := mul64(a.n, b.d)
		y, ok1 := mul64(b.n, a.d)
		if ok && ok1 {
			return x < y
		}
	}
	return a.big().Cmp(b.big()) < 0
}
func (a rat) floor() Z {
	if a.d != 0 {
		return Z{n: floorDiv(a.n, a.d)}
	}
	return zbig(new(big.Int).Div(a.r.Num(), a.r.Denom()))
}

type cell struct {
	c int
	a rat
}

type bnd struct {
	has bool
	v   Z
	dep uint64 // the decisions it is under
}

type simplex struct {
	lo, hi []bnd
	val    []rat
	rowOf  []int // a basic variable's row, −1 where it is not
	basic  []int // a row's variable
	rows   [][]cell
	trail  []undo
	props  []int8
	pdep   []uint64
	ints   int
	steps  int
	work   int // what has been written and read: a pivot's cells, and the formulas a choice reads again
	// clock counts the moves of a bound or a proposition, and moved and said are when each variable's and each proposition's was last, as undone: what a disjunction
	// says is of its variables alone, so one seen since is not read again (unmoved).
	clock       int32
	moved, said []int32
	// scratch is a pivot's merge, copied into the row it rewrites
	scratch []cell
}

type undo struct {
	v    int
	hi   bool
	was  bnd
	prop bool
	at   int32 // when it was moved before
}

func (s *simplex) newVar() int {
	s.lo, s.hi = append(s.lo, bnd{}), append(s.hi, bnd{})
	s.val, s.rowOf = append(s.val, zero_), append(s.rowOf, -1)
	s.moved = append(s.moved, 0)
	return len(s.val) - 1
}

// row makes a variable that is a combination of others, none of them basic.
func (s *simplex) row(cs []cell) int {
	v := s.newVar()
	sort.Slice(cs, func(i, j int) bool { return cs[i].c < cs[j].c })
	s.rowOf[v] = len(s.rows)
	s.basic = append(s.basic, v)
	s.rows = append(s.rows, cs)
	return v
}

func (s *simplex) at(r, c int) (rat, bool) {
	row := s.rows[r]
	i := sort.Search(len(row), func(i int) bool { return row[i].c >= c })
	if i < len(row) && row[i].c == c {
		return row[i].a, true
	}
	return zero_, false
}

// substituted is x with its column c replaced by k·y, x_c := y, merged into buf: the pivot's one step on a row. A row is the
// tableau's alone (row makes it of a fresh slice), so the pivot writes the result into the row's own storage, where
// the sum of x without c and k·y made two slices a row (linforms-2026-12-16's next).
func substituted(buf, x, y []cell, c int, k rat) []cell {
	out := buf[:0]
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		if i < len(x) && x[i].c == c {
			i++
			continue
		}
		switch {
		case j >= len(y) || i < len(x) && x[i].c < y[j].c:
			out = append(out, x[i])
			i++
		case i >= len(x) || y[j].c < x[i].c:
			out = append(out, cell{y[j].c, y[j].a.mul(k)})
			j++
		default:
			if a := x[i].a.add(y[j].a.mul(k)); a.sign() != 0 {
				out = append(out, cell{x[i].c, a})
			}
			i++
			j++
		}
	}
	return out
}

func without(x []cell, c int) []cell {
	out := make([]cell, 0, len(x))
	for _, e := range x {
		if e.c != c {
			out = append(out, e)
		}
	}
	return out
}

// pivot makes the column c basic in row r, and the row's variable a column.
func (s *simplex) pivot(r, c int) {
	b := s.basic[r]
	a, _ := s.at(r, c)
	inv := a.inv()
	// x_b = … + a·x_c  ⇒  x_c = inv·x_b − inv·…
	row := without(s.rows[r], c)
	for i := range row {
		row[i].a = row[i].a.mul(inv).neg()
	}
	i := sort.Search(len(row), func(i int) bool { return row[i].c >= b })
	row = append(row, cell{})
	copy(row[i+1:], row[i:])
	row[i] = cell{b, inv}
	s.rows[r], s.basic[r] = row, c
	s.rowOf[b], s.rowOf[c] = -1, r
	for q := range s.rows {
		if q == r {
			continue
		}
		if k, ok := s.at(q, c); ok {
			s.scratch = substituted(s.scratch, s.rows[q], row, c, k)
			s.work += len(s.scratch)
			s.rows[q] = append(s.rows[q][:0], s.scratch...)
		}
	}
}

// move gives a column's variable a value.
func (s *simplex) move(c int, v rat) {
	d := v.sub(s.val[c])
	for r := range s.rows {
		if a, ok := s.at(r, c); ok {
			s.val[s.basic[r]] = s.val[s.basic[r]].add(a.mul(d))
		}
	}
	s.val[c] = v
}

func (s *simplex) below(v int) bool { return s.lo[v].has && s.val[v].less(ratOf(s.lo[v].v)) }
func (s *simplex) above(v int) bool { return s.hi[v].has && ratOf(s.hi[v].v).less(s.val[v]) }

// check is whether the bounds have a rational model, by Bland's rule, and the decisions of the bounds that say not.
func (s *simplex) check() (bool, uint64) {
	for {
		s.steps++
		if s.steps > 20000 {
			panic(errBudget)
		}
		b := -1
		for _, v := range s.basic {
			if (b < 0 || v < b) && (s.below(v) || s.above(v)) {
				b = v
			}
		}
		if b < 0 {
			return true, 0
		}
		r := s.rowOf[b]
		up := s.below(b)
		target := ratOf(s.hi[b].v)
		if up {
			target = ratOf(s.lo[b].v)
		}
		c := -1
		var k rat
		for _, e := range s.rows[r] {
			grow := (e.a.sign() > 0) == up
			if grow && (!s.hi[e.c].has || s.val[e.c].less(ratOf(s.hi[e.c].v))) ||
				!grow && (!s.lo[e.c].has || ratOf(s.lo[e.c].v).less(s.val[e.c])) {
				c, k = e.c, e.a
				break
			}
		}
		if c < 0 {
			why := s.hi[b].dep
			if up {
				why = s.lo[b].dep
			}
			for _, e := range s.rows[r] {
				if (e.a.sign() > 0) == up {
					why |= s.hi[e.c].dep
				} else {
					why |= s.lo[e.c].dep
				}
			}
			return false, why
		}
		d := target.sub(s.val[b]).mul(k.inv())
		s.move(c, s.val[c].add(d))
		s.pivot(r, c)
	}
}

// assert bounds a variable from one side, and reports a contradiction.
func (s *simplex) assert(v int, hi bool, k Z, dep uint64) (bool, uint64) {
	if hi {
		if s.hi[v].has && s.hi[v].v.Cmp(k) <= 0 {
			return true, 0
		}
		if s.lo[v].has && s.lo[v].v.Cmp(k) > 0 {
			return false, dep | s.lo[v].dep
		}
		s.trail = append(s.trail, undo{v: v, hi: true, was: s.hi[v], at: s.moved[v]})
		s.clock++
		s.moved[v] = s.clock
		s.hi[v] = bnd{true, k, dep}
		if s.rowOf[v] < 0 && s.above(v) {
			s.move(v, ratOf(k))
		}
		return true, 0
	}
	if s.lo[v].has && s.lo[v].v.Cmp(k) >= 0 {
		return true, 0
	}
	if s.hi[v].has && s.hi[v].v.Cmp(k) < 0 {
		return false, dep | s.hi[v].dep
	}
	s.trail = append(s.trail, undo{v: v, was: s.lo[v], at: s.moved[v]})
	s.clock++
	s.moved[v] = s.clock
	s.lo[v] = bnd{true, k, dep}
	if s.rowOf[v] < 0 && s.below(v) {
		s.move(v, ratOf(k))
	}
	return true, 0
}

func (s *simplex) back(to int) {
	for len(s.trail) > to {
		u := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		switch {
		case u.prop:
			s.props[u.v], s.said[u.v] = 0, u.at
		case u.hi:
			s.hi[u.v], s.moved[u.v] = u.was, u.at
		default:
			s.lo[u.v], s.moved[u.v] = u.was, u.at
		}
	}
}

// qf is a formula in negation normal form over bounds: a bound of a variable, a proposition, or a conjunction or a disjunction.
type qf struct {
	k   qkind
	v   int
	hi  bool
	b   Z
	neg bool
	xs  []*qf
	// what a disjunction is of, its variables' forms and its propositions (of)
	read   bool
	vs, ps []int32
}

type qkind uint8

const (
	qBound qkind = iota
	qProp
	qAnd
	qOr
	qSkip // what the quick decision does not read: true
)

var (
	qTrue  = &qf{k: qAnd}
	qFalse = &qf{k: qOr}
)

// Context is the linear forms and the propositions of formulas that are decided many times over: each formula is read once.
type Context struct {
	vars    map[string]int
	forms   map[string]int
	ps      map[string]int
	of      [][]cell // a form's variables; none for a variable
	memo    map[*Formula][2]*qf
	ints    int
	local   []int32 // where a form is in the decision in hand
	used    []int
	most    int                   // how many choices a search may make, 0 for no bound (Within)
	want    bool                  // the values a search ends with are asked for (lazy.go),
	found   *model                // and are these
	known   func() (Result, bool) // where a question that has gone long may have been answered before (Remembering),
	since   time.Time             // and when it began
	left    int                   // the work a question of many searches may still do, where counted is set (Lazily)
	counted bool
	depths  []*[2][]due // each depth of the search its buffers (unsat)
	Long    func()      // called at each step of a search, for who may have a question ended: by a panic of its own, after which the context is not to be used
}

// Remembering is Quick, and once the question has taken long it asks known, one time, whether it has an answer already: that is the answer then, and the search ends. A short question asks nobody, a look costing more than its search.
// An answer is a function of the question and of this package's text (code.go), so what is known changes how long it takes and nothing else.
func (c *Context) Remembering(fs []*Formula, long time.Duration, known func() (Result, bool)) Result {
	c.known, c.since = known, time.Now().Add(long)
	defer func() { c.known = nil }()
	return c.Quick(fs)
}

// errKnown ends a search whose answer is known.
type errKnown struct{ r Result }

// look asks for the answer where the question has gone long.
func (c *Context) look() {
	if c.Long != nil {
		c.Long()
	}
	if c.known == nil || time.Now().Before(c.since) {
		return
	}
	known := c.known
	c.known = nil // once
	if r, ok := known(); ok {
		panic(errKnown{r})
	}
}

// MemoBound is how many formulas a context's conversion memo holds before it starts afresh; 0 holds every one, as before.
var MemoBound = 4096

// NewContext is one with nothing read.
func NewContext() *Context {
	return &Context{vars: map[string]int{}, forms: map[string]int{}, ps: map[string]int{}, memo: map[*Formula][2]*qf{}}
}

type quick struct {
	simplex
	*Context
	limit int64 // a bound past it is not read, 0 for none
	cut   bool
	made  int  // the choices made
	model bool // the search ended on integer values that satisfy everything it read
}

// afford ends a search whose question has done the work it may.
func (q *quick) afford() {
	if q.counted && q.work > q.left {
		panic(errBudget)
	}
}

func (q *Context) variable(x string) int {
	v, ok := q.vars[x]
	if !ok {
		v = len(q.of)
		q.of = append(q.of, nil)
		q.vars[x] = v
	}
	return v
}

// at is a form's variable in this decision, its row made at its first use.
func (q *quick) at_(g int) int {
	for len(q.local) <= g {
		q.local = append(q.local, 0)
	}
	if l := q.local[g]; l > 0 {
		return int(l - 1)
	}
	cs := q.of[g]
	var l int
	if cs == nil {
		l = q.newVar()
	} else {
		row := make([]cell, len(cs))
		for i, c := range cs {
			row[i] = cell{q.at_(c.c), c.a}
		}
		l = q.row(row)
	}
	q.local[g] = int32(l + 1)
	q.used = append(q.used, g)
	return l
}

// place gives every form of a formula its variable, before the search moves any.
func (q *quick) place(f *qf) {
	switch f.k {
	case qBound:
		q.at_(f.v)
	case qAnd, qOr:
		if f.k == qOr {
			f.of()
		}
		for _, x := range f.xs {
			q.place(x)
		}
	}
}

// form is a linear term as a form and the gcd of its coefficients: t = g·v + k; sign says v is of −t.
func (q *Context) form(t Lin) (v int, g Z, neg bool) {
	type kv struct {
		x string
		c Z
	}
	var buf [8]kv
	cs := buf[:0]
	for _, xc := range t.Terms() {
		x, c := xc.X, xc.C
		if !c.Zero() {
			cs = append(cs, kv{x, c})
			g = gcdZ(g, c)
		}
	}
	if len(cs) == 0 {
		return -1, g, false
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].x < cs[j].x })
	neg = cs[0].c.Sign() < 0
	if neg {
		for i := range cs {
			cs[i].c = cs[i].c.Neg()
		}
	}
	if len(cs) == 1 {
		return q.variable(cs[0].x), g, neg
	}
	var key []byte
	row := make([]cell, 0, len(cs))
	for _, e := range cs {
		v := q.variable(e.x)
		key = strconv.AppendInt(key, int64(v), 10)
		key = append(key, ':')
		c := e.c.Over(g)
		if n, ok := c.Int64(); ok {
			key = strconv.AppendInt(key, n, 10)
		} else {
			key = append(key, c.String()...)
		}
		key = append(key, ' ')
		row = append(row, cell{v, ratOf(c)})
	}
	if w, ok := q.forms[string(key)]; ok {
		return w, g, neg
	}
	w := len(q.of)
	q.of = append(q.of, row)
	q.forms[string(key)] = w
	return w, g, neg
}

// ge is t ≥ 0 as a bound: g·v + k ≥ 0 is v ≥ ⌈−k/g⌉, and of −t, v ≤ ⌊k/g⌋.
func (q *Context) ge(t Lin) *qf {
	k := KOf(t)
	v, g, neg := q.form(t)
	if v < 0 {
		if k.Sign() >= 0 {
			return qTrue
		}
		return qFalse
	}
	b := new(big.Int)
	if neg {
		b.Div(k, g.Big()) // floor, g > 0
	} else {
		b.Neg(new(big.Int).Div(k, g.Big()))
	}
	return &qf{k: qBound, v: v, hi: neg, b: ZBig(b)}
}

func plusK(t Lin, k int64) Lin { return t.Add(Const(k), 1) }

// conv is a formula, or its negation, as the search reads it. Every free variable is ∃.
func (q *Context) conv(f *Formula, neg bool) *qf {
	k := 0
	if neg {
		k = 1
	}
	if m := q.memo[f]; m[k] != nil {
		return m[k]
	}
	// A BOUNDED MEMO: conversion is a function of its formula, so a cache cleared changes no answer, only time; keyed by a
	// formula's identity, and each query making its formulas afresh, it otherwise kept every formula a prover ever converted
	// alive, 280 MB of the evaluator's JSON tree (step 5(d)'s item 4)
	if len(q.memo) >= MemoBound && MemoBound > 0 {
		q.memo = map[*Formula][2]*qf{}
	}
	out := q.read(f, neg)
	m := q.memo[f]
	m[k] = out
	q.memo[f] = m
	return out
}

func (q *Context) read(f *Formula, neg bool) *qf {
	switch f.Kind {
	case FGe:
		if neg {
			return q.ge(plusK(f.T.Scale(-1), -1))
		}
		return q.ge(f.T)
	case FEq:
		if neg && PlantDisequalityOpaque {
			return qTrue
		}
		if neg { // ¬(T = 0) is T > 0 ∨ T < 0, as nnf reads it
			return &qf{k: qOr, xs: []*qf{q.ge(plusK(f.T, -1)), q.ge(plusK(f.T.Scale(-1), -1))}}
		}
		if n, ok := q.even(f.T); ok {
			return n
		}
		return &qf{k: qAnd, xs: []*qf{q.ge(f.T), q.ge(f.T.Scale(-1))}}
	case FDiv, FNDiv:
		div := (f.Kind == FDiv) != neg
		all := f.D > 0
		for _, xc := range f.T.Terms() {
			c := xc.C
			all = all && ZOf(f.D).Divides(c)
		}
		if all {
			if (new(big.Int).Mod(KOf(f.T), big.NewInt(f.D)).Sign() == 0) == div {
				return qTrue
			}
			return qFalse
		}
		q.ints++
		k := Var("#" + string(rune('a'+q.ints%26)) + big.NewInt(int64(q.ints)).String())
		t := f.T.Add(k, -f.D)
		if div {
			return &qf{k: qAnd, xs: []*qf{q.ge(t), q.ge(t.Scale(-1))}}
		}
		return &qf{k: qAnd, xs: []*qf{q.ge(plusK(t, -1)), q.ge(plusK(t.Scale(-1), f.D-1))}}
	case FProp, FNProp:
		p, ok := q.ps[f.Name]
		if !ok {
			p = len(q.ps)
			q.ps[f.Name] = p
		}
		return &qf{k: qProp, v: p, neg: (f.Kind == FNProp) != neg}
	case FNot:
		return q.conv(f.Xs[0], !neg)
	case FAnd, FOr:
		k := qAnd
		if (f.Kind == FOr) != neg {
			k = qOr
		}
		out := &qf{k: k}
		for _, x := range f.Xs {
			y := q.conv(x, neg)
			switch {
			case y.k == qSkip && k == qOr:
				return y
			case y.k == qSkip:
			case y.k == k:
				out.xs = append(out.xs, y.xs...)
			case k == qAnd && y.k == qOr && len(y.xs) == 0, k == qOr && y.k == qAnd && len(y.xs) == 0:
				return y
			default:
				out.xs = append(out.xs, y)
			}
		}
		if len(out.xs) == 1 {
			return out.xs[0]
		}
		return out
	}
	// a quantifier: the Omega test's
	if f.Kind == FExists && !neg || f.Kind == FForall && neg {
		q.ints++
		return q.conv(f.Xs[0].rename(f.Var, "#"+big.NewInt(int64(q.ints)).String()), neg)
	}
	return &qf{k: qSkip}
}

// even is an equation no integer solves, where its coefficients' gcd does not divide its constant.
func (q *Context) even(t Lin) (*qf, bool) {
	var g Z
	for _, xc := range t.Terms() {
		c := xc.C
		g = gcdZ(g, c)
	}
	if g.Cmp(zOne) > 0 && new(big.Int).Mod(KOf(t), g.Big()).Sign() != 0 {
		return qFalse, true
	}
	return nil, false
}

// rename is f with a variable another.
func (f *Formula) rename(x, y string) *Formula {
	c := *f
	if k, ok := f.T.Has(x); ok {
		c.T = f.T.Without(x).With(y, k)
	}
	if f.Var == x && (f.Kind == FExists || f.Kind == FForall) {
		return &c
	}
	c.Xs = make([]*Formula, len(f.Xs))
	for i, g := range f.Xs {
		c.Xs[i] = g.rename(x, y)
	}
	return &c
}

// truth is what the bounds say of a formula: 1 it holds, −1 it does not, 0 neither; and where it does not, the decisions that say so.
func (q *quick) far(b Z) bool {
	return q.limit > 0 && (b.Cmp(Z{n: q.limit}) > 0 || b.Cmp(Z{n: -q.limit}) < 0)
}

func (q *quick) truth(f *qf) (int8, uint64) {
	switch f.k {
	case qBound:
		if q.far(f.b) {
			q.cut = true
			return 1, 0
		}
		v := q.at_(f.v)
		if f.hi {
			if q.hi[v].has && q.hi[v].v.Cmp(f.b) <= 0 {
				return 1, 0
			}
			if q.lo[v].has && q.lo[v].v.Cmp(f.b) > 0 {
				return -1, q.lo[v].dep
			}
			return 0, 0
		}
		if q.lo[v].has && q.lo[v].v.Cmp(f.b) >= 0 {
			return 1, 0
		}
		if q.hi[v].has && q.hi[v].v.Cmp(f.b) < 0 {
			return -1, q.hi[v].dep
		}
		return 0, 0
	case qProp:
		p := q.props[f.v]
		if f.neg {
			p = -p
		}
		if p < 0 {
			return p, q.pdep[f.v]
		}
		return p, 0
	case qAnd:
		all := int8(1)
		for _, x := range f.xs {
			switch v, why := q.truth(x); v {
			case -1:
				return -1, why
			case 0:
				all = 0
			}
		}
		return all, 0
	case qOr:
		none := int8(-1)
		var dep uint64
		for _, x := range f.xs {
			switch v, why := q.truth(x); v {
			case 1:
				return 1, 0
			case 0:
				none = 0
			default:
				dep |= why
			}
		}
		return none, dep
	}
	return 1, 0
}

// due is a formula still to hold, and the decisions it holds under; for a disjunction left open, how many of its disjuncts
// are open. A DISJUNCTION IS KEPT WHOLE, its open disjuncts counted and listed only where it is branched on: the search is
// the same, since a disjunct's truth is its bounds' and its propositions' (truth), which nothing between a round and the
// branch moves (the simplex's check pivots values only), and a closed one's reason is in dep already. A reduced copy each
// round was 13 GB of a 125 GB decision's allocation (checkcost-2026-12-16).
type due struct {
	f    *qf
	dep  uint64
	open int
	seen int32 // the first move after its disjuncts were counted, 0 where they were not
}

// unmoved is whether nothing a disjunction is of has moved since: its disjuncts are then as they were counted, each open or closed for the same reason. A round read every
// disjunction there was for each bound that moved, thousands for a few (watching what a clause hangs on, Moskewicz et al. 2001); what is searched, and in what order, is the
// same. PlantMovedUnread.
func (q *quick) unmoved(f *qf, since int32) bool {
	if PlantMovedUnread {
		return true
	}
	for _, g := range f.vs {
		if q.moved[q.local[g]-1] >= since {
			return false
		}
	}
	for _, p := range f.ps {
		if q.said[p] >= since {
			return false
		}
	}
	return true
}

// PlantMovedUnread takes a disjunction counted once as counted for good (TestADisjunctionIsReadWhenItMoves).
var PlantMovedUnread bool

// PlantEveryRoundReadsAll counts every disjunction's disjuncts at every round, as before: the same search, slower (TestADisjunctionIsReadWhenItMoves).
var PlantEveryRoundReadsAll bool

// of notes what a disjunction is of, once for all the decisions that read it.
func (f *qf) of() {
	if f.read {
		return
	}
	f.read = true
	vs, ps := map[int]bool{}, map[int]bool{}
	var walk func(g *qf)
	walk = func(g *qf) {
		switch g.k {
		case qBound:
			if !vs[g.v] {
				vs[g.v], f.vs = true, append(f.vs, int32(g.v))
			}
		case qProp:
			if !ps[g.v] {
				ps[g.v], f.ps = true, append(f.ps, int32(g.v))
			}
		}
		for _, x := range g.xs {
			walk(x)
		}
	}
	walk(f)
}

// unsat is whether the pending formulas have no model with what is asserted, and the decisions that say so: a decision that is none of
// them is not asked the other way (conflict-directed backjumping, Prosser 1993).
//
// pending is the callee's: each caller builds it for the call and reads nothing of it after. A round's work and the
// disjunctions it leaves are two buffers that trade places, the second the next round's work, so a round copies nothing.
// The second is its depth's, and so is what it gives its callee: a depth is entered again when it has been left, and made
// anew they were two thirds of what the search asked the memory for (solvergarbage-2027-01-01).
func (q *quick) unsat(pending []due, depth int) (bool, uint64) {
	for len(q.depths) <= depth {
		q.depths = append(q.depths, &[2][]due{})
	}
	mine := q.depths[depth]
	ors, work, traded := mine[0][:0], pending, false
	for {
		changed := false
		ors = ors[:0]
		q.work += len(work)
		q.afford()
		for i := 0; i < len(work); i++ {
			f, dep := work[i].f, work[i].dep
			switch f.k {
			case qSkip:
			case qBound:
				if q.far(f.b) {
					q.cut = true
					continue
				}
				n := len(q.trail)
				if ok, why := q.assert(q.at_(f.v), f.hi, f.b, dep); !ok {
					return true, why
				}
				changed = changed || len(q.trail) > n
			case qProp:
				want := int8(1)
				if f.neg {
					want = -1
				}
				switch q.props[f.v] {
				case 0:
					q.trail = append(q.trail, undo{v: f.v, prop: true, at: q.said[f.v]})
					q.clock++
					q.props[f.v], q.pdep[f.v], q.said[f.v] = want, dep, q.clock
					changed = true
				case want:
				default:
					return true, dep | q.pdep[f.v]
				}
			case qAnd:
				for _, x := range f.xs {
					work = append(work, due{f: x, dep: dep})
				}
			case qOr:
				if at := work[i].seen; at > 0 && !PlantEveryRoundReadsAll && q.unmoved(f, at) {
					ors = append(ors, work[i])
					continue
				}
				var first *qf
				open, sat := 0, false
				for _, x := range f.xs {
					switch v, why := q.truth(x); v {
					case 1:
						sat = true
					case 0:
						if open == 0 {
							first = x
						}
						open++
					default:
						dep |= why
					}
				}
				switch {
				case sat:
				case open == 0:
					return true, dep
				case open == 1:
					work = append(work, due{f: first, dep: dep})
				default:
					ors = append(ors, due{f, dep, open, q.clock + 1})
				}
			}
		}
		work, ors, traded = ors, work[:0], !traded
		if !changed {
			break
		}
	}
	if traded { // work is this depth's own, which may have grown
		mine[0] = work
	} else {
		mine[0] = ors
	}
	ors = work // the last round's disjunctions
	q.look()
	if ok, why := q.check(); !ok {
		return true, why
	}
	if depth >= q.deepest() {
		panic(errBudget)
	}
	if len(ors) == 0 {
		no, why := q.integers(8, depth)
		if !no && !q.model {
			q.inward(depth)
		}
		return no, why
	}
	// WHAT THE VALUES IN HAND SATISFY NEEDS NO CHOICE: a disjunction is branched on where they break it, the smallest first, and where they break none and
	// are integers they are a model. Every disjunction was chosen in before, so a hundred facts that held already were a hundred decisions and past
	// the budget (preorderlaw-2026-12-12). Unsat is still said of a search that tried every side. PlantEveryChoiceMade.
	best, broken := -1, false
	for i, o := range ors {
		if broken && o.open >= ors[best].open { // it is not the one, whatever the values say of it
			continue
		}
		b := PlantEveryChoiceMade || !q.met(o.f)
		if best < 0 || b && !broken || b == broken && o.open < ors[best].open {
			best, broken = i, b
		}
	}
	if !broken && q.whole() {
		q.values()
		q.model = true
		return false, 0
	}
	if q.made++; q.most > 0 && q.made > q.most {
		panic(errBudget)
	}
	me := bit(depth)
	all := ors[best].dep
	var open []*qf
	for _, x := range ors[best].f.xs {
		if v, _ := q.truth(x); v == 0 {
			open = append(open, x)
		}
	}
	for _, x := range open {
		mark := len(q.trail)
		mine[1] = append(append(append(mine[1][:0], ors[:best]...), ors[best+1:]...), due{f: x, dep: me | ors[best].dep})
		ok, why := q.unsat(mine[1], depth+1)
		q.back(mark)
		if !ok {
			return false, 0
		}
		if why&me == 0 {
			return true, why
		}
		all |= why &^ own(depth)
	}
	return true, all
}

// PlantEveryChoiceMade branches on a disjunction the values satisfy as on any (TestAChoiceTheValuesMeetIsNotMade).
var PlantEveryChoiceMade bool

// met is whether the values in hand satisfy a formula; a proposition nothing has said is false.
func (q *quick) met(f *qf) bool {
	switch f.k {
	case qBound:
		if q.far(f.b) {
			return true
		}
		v, b := q.val[q.at_(f.v)], ratOf(f.b)
		if f.hi {
			return !b.less(v)
		}
		return !v.less(b)
	case qProp:
		return q.props[f.v] > 0 != f.neg
	case qAnd:
		for _, x := range f.xs {
			if !q.met(x) {
				return false
			}
		}
		return true
	case qOr:
		for _, x := range f.xs {
			if q.met(x) {
				return true
			}
		}
		return false
	}
	return true
}

// whole is whether every value is an integer.
func (q *quick) whole() bool {
	for v := range q.val {
		if !q.val[v].whole() {
			return false
		}
	}
	return true
}

// A DECISION IS A BIT of what a conflict rests on, and those past the sixtieth share the last one, never taken out of it: a conflict that rests on one
// of them is said to rest on all, so each is asked the other way where it need not be, and none is passed over that must be.
const ownBits = 60

func bit(depth int) uint64 { return uint64(1) << min(depth, ownBits) }

// own is the decision's bit where it is its alone.
func own(depth int) uint64 {
	if depth >= ownBits {
		return 0
	}
	return bit(depth)
}

// deepest is how many decisions a search may stand on: more where it chooses its facts (lazy.go), each of which may be a choice.
func (q *quick) deepest() int {
	if q.want && !PlantLazyShallow {
		return 240
	}
	return ownBits
}

// PlantLazyShallow gives a search that chooses its facts no more decisions than another (TestASortOwesAnOrderOfItsElements).
var PlantLazyShallow bool

// integers branches on a variable whose value is no integer, a few times.
func (q *quick) integers(n, depth int) (bool, uint64) {
	if n == 0 || depth >= q.deepest() {
		if !q.dive(depth) {
			q.values()
		}
		return false, 0
	}
	for v := range q.val {
		if q.val[v].whole() {
			continue
		}
		f := q.val[v].floor()
		me := bit(depth)
		side := func(hi bool, k Z) (bool, uint64) {
			mark := len(q.trail)
			defer q.back(mark)
			if ok, why := q.assert(v, hi, k, me); !ok {
				return true, why
			}
			if ok, why := q.check(); !ok {
				return true, why
			}
			return q.integers(n-1, depth+1)
		}
		ok, why := side(true, f)
		if !ok || why&me == 0 {
			return ok, why
		}
		ok, more := side(false, f.Add(zOne))
		if !ok || more&me == 0 {
			return ok, more
		}
		return true, (why | more) &^ own(depth)
	}
	q.values()
	q.model = true // every value an integer
	return false, 0
}

// dive looks for a model and never for a refutation: the first value that is no integer is taken to the nearest one, or to the other where that has no model, and nothing is tried again, so it costs a check
// for each such value (a primal heuristic of branch and bound; Achterberg 2007, ch. 9). Without it, eight branches that found neither sent a claim that is false to the Omega test, whose shadows
// of a system that HAS a model are made whole: fifty facts about five products made 622,000 rows a question, and a one-line function was refused after eleven seconds (the raylib session's
// wall 8). What it finds satisfies every bound asserted, being the simplex's, and is whole. PlantNoDive.
func (q *quick) dive(depth int) bool {
	if PlantNoDive {
		return false
	}
	start := len(q.trail)
	defer q.back(start)
	me := bit(depth)
	for v, steps := 0, 0; v < len(q.val); {
		if q.val[v].whole() {
			v++
			continue
		}
		if steps++; steps > diveSteps {
			return false
		}
		f := q.val[v].floor()
		up := q.val[v].sub(ratOf(f)).less(rat{1, 2, nil}) // the nearer first
		took := false
		for _, hi := range []bool{up, !up} {
			k := f
			if !hi {
				k = f.Add(zOne)
			}
			mark := len(q.trail)
			if ok, _ := q.assert(v, hi, k, me); ok {
				if ok, _ := q.check(); ok {
					took = true
					break
				}
			}
			q.back(mark)
		}
		if !took {
			return false
		}
		v = 0 // the others moved with it
	}
	q.values()
	q.model = true
	return true
}

const diveSteps = 64

// inward dives from the inside of the terms out. A QUOTIENT AND ITS REMAINDER ARE FUNCTIONS of what is divided: of every value of that there is one of each, so they refuse none, and a model is chosen at what is divided
// alone. Rounded in any order, a quotient was settled before its dividend, and then no dividend fitted it: a congruence taken twice sent a claim that is false to the Omega test for 35 s a question
// (the raylib session's wall 60). A term's name holds the names it is made of, so the shorter comes first; each is fixed at a whole number, the nearer one, or at the one beside it. PlantNoInward.
func (q *quick) inward(depth int) bool {
	if PlantNoInward || PlantNoDive {
		return false
	}
	type named struct {
		x string
		v int
	}
	var all []named
	for x, g := range q.vars {
		if g < len(q.local) && q.local[g] > 0 {
			all = append(all, named{x, int(q.local[g]) - 1})
		}
	}
	if len(all) > mostInward {
		return false
	}
	slices.SortFunc(all, func(a, b named) int { return cmp.Or(len(a.x)-len(b.x), strings.Compare(a.x, b.x)) })
	start := len(q.trail)
	defer q.back(start)
	me := bit(depth)
	at := func(v int, k Z) bool {
		mark := len(q.trail)
		for _, hi := range []bool{true, false} {
			if ok, _ := q.assert(v, hi, k, me); !ok {
				q.back(mark)
				return false
			}
		}
		if ok, _ := q.check(); !ok {
			q.back(mark)
			return false
		}
		return true
	}
	fits := func() int { // the first that is given no value, -1 where each is
		for i, n := range all {
			f := q.val[n.v].floor()
			near, far := f, f.Add(zOne)
			if !q.val[n.v].sub(ratOf(f)).less(rat{1, 2, nil}) {
				near, far = far, near
			}
			if !at(n.v, near) && !at(n.v, far) {
				return i
			}
		}
		return -1
	}
	// WHAT FITS NOWHERE IS FIXED FIRST THE NEXT TIME: of `256 <= n % 1000` the remainder says what n may be, and not n
	for again := 0; ; again++ {
		i := fits()
		if i < 0 {
			break
		}
		if i == 0 || again == inwardAgain {
			return false
		}
		q.back(start)
		if ok, _ := q.check(); !ok {
			return false
		}
		first := all[i]
		copy(all[1:i+1], all[:i])
		all[0] = first
	}
	if !q.whole() {
		return false
	}
	q.values()
	q.model = true
	return true
}

const (
	mostInward  = 64 // the variables it is tried with
	inwardAgain = 6  // and how often it begins again
)

// PlantNoInward has a model dived for in the order the variables were met, and no other (TestAModelIsFoundFromTheInside).
var PlantNoInward bool

// PlantNoDive leaves what eight branches do not settle to the Omega test (TestAModelIsDivedFor).
var PlantNoDive bool

// values keeps what the search ends with, where it is asked for: what satisfies every formula it was given.
func (q *quick) values() {
	if !q.want || q.found != nil {
		return
	}
	m := &model{ints: map[string]*big.Rat{}, props: map[string]bool{}}
	for x, g := range q.vars {
		if g < len(q.local) && q.local[g] > 0 {
			v := q.val[q.local[g]-1]
			m.ints[x] = new(big.Rat).Set(v.big())
		}
	}
	for p, i := range q.ps {
		if i < len(q.props) && q.props[i] > 0 {
			m.props[p] = true
		}
	}
	q.found = m
}

// Quick decides that a conjunction has no integer model, or that it has one it found, or does not know. What it does not read it takes as true, and then finds no model.
func Quick(fs []*Formula) Result { return NewContext().Quick(fs) }

// Within is Quick with so many choices and no more: what many facts settle at once they settle in few, and what takes more is asked another way (lazy.go).
func (c *Context) Within(fs []*Formula, choices int) Result {
	c.most = choices
	defer func() { c.most = 0 }()
	return c.Quick(fs)
}

// Quick decides it with what the context has read.
func (c *Context) Quick(fs []*Formula) Result {
	r, cut := c.quickly(fs, 1<<44)
	if r != Unsat && cut {
		r, _ = c.quickly(fs, 0)
	}
	return r
}

// quickEnded, when a test sets it, is given each search at its end.
var quickEnded func(q *quick)

func (c *Context) quickly(fs []*Formula, limit int64) (r Result, cut bool) {
	q := &quick{Context: c, limit: limit}
	defer func() {
		c.left -= q.work
		if quickEnded != nil {
			quickEnded(q)
		}
		for _, g := range c.used {
			c.local[g] = 0
		}
		c.used = c.used[:0]
		if e := recover(); e != nil {
			if k, ok := e.(errKnown); ok {
				r, cut = k.r, false // whole, and not to be asked again without a limit
				return
			}
			if e != errOverflow && e != errBudget {
				panic(e)
			}
			r, cut = Unknown, q.cut
			if e == errOverflow {
				QuickOver.Inc()
			} else {
				QuickOut.Inc()
			}
		}
	}()
	QuickN.Inc()
	var all []due
	for _, f := range fs {
		g := c.conv(f, false)
		q.place(g)
		c.look()
		all = append(all, due{f: g})
	}
	q.props, q.pdep, q.said = make([]int8, len(c.ps)), make([]uint64, len(c.ps)), make([]int32, len(c.ps))
	if ok, _ := q.unsat(all, 0); ok {
		return Unsat, q.cut
	}
	if q.model && !q.cut && !PlantQuickModelLoose && !anyUnread(fs) || PlantQuickModelLoose {
		return Sat, q.cut
	}
	return Unknown, q.cut
}

// PlantQuickModelLoose calls Sat wherever the search ends without a refutation, its values integers or not, all read or not (TestQuickAgreesWithOmega).
var PlantQuickModelLoose bool

// anyUnread says the quick decision leaves part of a formula unread: a ∀ asserted, or an ∃ denied, which it takes as true.
func anyUnread(fs []*Formula) bool {
	var unread func(f *Formula, neg bool) bool
	unread = func(f *Formula, neg bool) bool {
		switch f.Kind {
		case FGe, FDiv, FNDiv, FProp, FNProp, FTrue, FFalse:
			return false
		case FEq:
			return neg && PlantDisequalityOpaque
		case FNot:
			return unread(f.Xs[0], !neg)
		case FAnd, FOr:
			for _, x := range f.Xs {
				if unread(x, neg) {
					return true
				}
			}
			return false
		case FExists:
			return neg || unread(f.Xs[0], neg)
		case FForall:
			return !neg || unread(f.Xs[0], neg)
		}
		return true
	}
	for _, f := range fs {
		if unread(f, false) {
			return true
		}
	}
	return false
}

var QuickN, QuickOver, QuickOut tally.N

package presburger

import (
	"math/big"
	"math/bits"
	"sort"
)

// THE QUICK DECISION: the simplex method with bounds that are asserted and retracted (Dutertre and de Moura 2006), under DPLL's search,
// over ℚ, with a bound of an integer form tightened to an integer and a few branches on a value that is none. Unsat is ℤ's: what has no
// rational model, or none on either side of a branch, has no integer one. Anything else is the Omega test's to say.

type rat struct{ n, d int64 }

var zero_ = rat{0, 1}

func mul64(a, b int64) int64 {
	hi, lo := bits.Mul64(abs64(a), abs64(b))
	if hi != 0 || lo > 1<<62 {
		panic(errOverflow)
	}
	if (a < 0) != (b < 0) {
		return -int64(lo)
	}
	return int64(lo)
}

func abs64(a int64) uint64 {
	if a < 0 {
		return uint64(-a)
	}
	return uint64(a)
}

func add64(a, b int64) int64 {
	c := a + b
	if (a > 0) == (b > 0) && (c > 0) != (a > 0) && a != 0 && b != 0 {
		panic(errOverflow)
	}
	return c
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
	return rat{n, d}
}

func (a rat) add(b rat) rat {
	if a.d == 1 && b.d == 1 {
		return rat{add64(a.n, b.n), 1}
	}
	return mk(add64(mul64(a.n, b.d), mul64(b.n, a.d)), mul64(a.d, b.d))
}
func (a rat) neg() rat      { return rat{-a.n, a.d} }
func (a rat) sub(b rat) rat { return a.add(b.neg()) }
func (a rat) mul(b rat) rat {
	if a.d == 1 && b.d == 1 {
		return rat{mul64(a.n, b.n), 1}
	}
	return mk(mul64(a.n, b.n), mul64(a.d, b.d))
}
func (a rat) inv() rat { return mk(a.d, a.n) }
func (a rat) less(b rat) bool {
	if a.d == 1 && b.d == 1 {
		return a.n < b.n
	}
	return mul64(a.n, b.d) < mul64(b.n, a.d)
}
func (a rat) floor() int64 {
	if a.d == 1 {
		return a.n
	}
	q := a.n / a.d
	if a.n%a.d < 0 {
		q--
	}
	return q
}

type cell struct {
	c int
	a rat
}

type bnd struct {
	has bool
	v   int64
}

type simplex struct {
	lo, hi []bnd
	val    []rat
	rowOf  []int // a basic variable's row, −1 where it is not
	basic  []int // a row's variable
	rows   [][]cell
	trail  []undo
	props  []int8
	ints   int
	steps  int
}

type undo struct {
	v    int
	hi   bool
	was  bnd
	prop bool
}

func (s *simplex) newVar() int {
	s.lo, s.hi = append(s.lo, bnd{}), append(s.hi, bnd{})
	s.val, s.rowOf = append(s.val, zero_), append(s.rowOf, -1)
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

// plus is x + k·y, without column skip of y.
func plus(x, y []cell, k rat) []cell {
	out := make([]cell, 0, len(x)+len(y))
	i, j := 0, 0
	for i < len(x) || j < len(y) {
		switch {
		case j >= len(y) || i < len(x) && x[i].c < y[j].c:
			out = append(out, x[i])
			i++
		case i >= len(x) || y[j].c < x[i].c:
			out = append(out, cell{y[j].c, y[j].a.mul(k)})
			j++
		default:
			if a := x[i].a.add(y[j].a.mul(k)); a.n != 0 {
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
			s.rows[q] = plus(without(s.rows[q], c), row, k)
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

func (s *simplex) below(v int) bool { return s.lo[v].has && s.val[v].less(rat{s.lo[v].v, 1}) }
func (s *simplex) above(v int) bool { return s.hi[v].has && (rat{s.hi[v].v, 1}).less(s.val[v]) }

// check is whether the bounds have a rational model, by Bland's rule.
func (s *simplex) check() bool {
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
			return true
		}
		r := s.rowOf[b]
		up := s.below(b)
		target := rat{s.hi[b].v, 1}
		if up {
			target = rat{s.lo[b].v, 1}
		}
		c := -1
		var k rat
		for _, e := range s.rows[r] {
			grow := (e.a.n > 0) == up
			if grow && (!s.hi[e.c].has || s.val[e.c].less(rat{s.hi[e.c].v, 1})) ||
				!grow && (!s.lo[e.c].has || (rat{s.lo[e.c].v, 1}).less(s.val[e.c])) {
				c, k = e.c, e.a
				break
			}
		}
		if c < 0 {
			return false
		}
		d := target.sub(s.val[b]).mul(k.inv())
		s.move(c, s.val[c].add(d))
		s.pivot(r, c)
	}
}

// assert bounds a variable from one side, and reports a contradiction.
func (s *simplex) assert(v int, hi bool, k int64) bool {
	if hi {
		if s.hi[v].has && s.hi[v].v <= k {
			return true
		}
		if s.lo[v].has && s.lo[v].v > k {
			return false
		}
		s.trail = append(s.trail, undo{v: v, hi: true, was: s.hi[v]})
		s.hi[v] = bnd{true, k}
		if s.rowOf[v] < 0 && s.above(v) {
			s.move(v, rat{k, 1})
		}
		return true
	}
	if s.lo[v].has && s.lo[v].v >= k {
		return true
	}
	if s.hi[v].has && s.hi[v].v < k {
		return false
	}
	s.trail = append(s.trail, undo{v: v, was: s.lo[v]})
	s.lo[v] = bnd{true, k}
	if s.rowOf[v] < 0 && s.below(v) {
		s.move(v, rat{k, 1})
	}
	return true
}

func (s *simplex) back(to int) {
	for len(s.trail) > to {
		u := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]
		switch {
		case u.prop:
			s.props[u.v] = 0
		case u.hi:
			s.hi[u.v] = u.was
		default:
			s.lo[u.v] = u.was
		}
	}
}

// qf is a formula in negation normal form over bounds: a bound of a variable, a proposition, or a conjunction or a disjunction.
type qf struct {
	k   qkind
	v   int
	hi  bool
	b   int64
	neg bool
	xs  []*qf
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

type quick struct {
	simplex
	vars  map[string]int
	forms map[string]int
	ps    map[string]int
	over  map[string]bool // a quantifier's variables, which no bound is of
}

func (q *quick) variable(x string) int {
	v, ok := q.vars[x]
	if !ok {
		v = q.newVar()
		q.vars[x] = v
	}
	return v
}

// form is a linear term as a variable and the gcd of its coefficients: t = g·v + k; sign says v is of −t.
func (q *quick) form(t Lin) (v int, g int64, neg bool, ok bool) {
	type kv struct {
		x string
		c int64
	}
	var cs []kv
	for x, c := range t.Coef {
		if c != 0 {
			if c > 1<<40 || c < -(1<<40) {
				return 0, 0, false, false
			}
			cs = append(cs, kv{x, c})
			g = gcd64(g, c)
		}
	}
	if len(cs) == 0 {
		return -1, 0, false, true
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].x < cs[j].x })
	neg = cs[0].c < 0
	if neg {
		for i := range cs {
			cs[i].c = -cs[i].c
		}
	}
	if len(cs) == 1 {
		return q.variable(cs[0].x), g, neg, true
	}
	var key []byte
	row := make([]cell, 0, len(cs))
	for _, e := range cs {
		v := q.variable(e.x)
		key = append(key, e.x...)
		key = append(key, ':')
		key = big.NewInt(e.c/g).Append(key, 10)
		key = append(key, ' ')
		row = append(row, cell{v, rat{e.c / g, 1}})
	}
	if w, ok := q.forms[string(key)]; ok {
		return w, g, neg, true
	}
	w := q.row(row)
	q.forms[string(key)] = w
	return w, g, neg, true
}

// ge is t ≥ 0 as a bound: g·v + k ≥ 0 is v ≥ ⌈−k/g⌉, and of −t, v ≤ ⌊k/g⌋.
func (q *quick) ge(t Lin) *qf {
	k := kOf(t.K)
	v, g, neg, ok := q.form(t)
	if !ok {
		return &qf{k: qSkip}
	}
	if v < 0 {
		if k.Sign() >= 0 {
			return qTrue
		}
		return qFalse
	}
	b := new(big.Int)
	if neg {
		b.Div(k, big.NewInt(g)) // floor, g > 0
	} else {
		b.Neg(new(big.Int).Div(k, big.NewInt(g)))
	}
	if !b.IsInt64() || b.Int64() > 1<<44 || b.Int64() < -(1<<44) {
		return &qf{k: qSkip}
	}
	return &qf{k: qBound, v: v, hi: neg, b: b.Int64()}
}

func plusK(t Lin, k int64) Lin {
	c := t.clone()
	c.K = new(big.Int).Add(kOf(c.K), big.NewInt(k))
	return c
}

// conv is a formula, or its negation, as the search reads it. Every free variable is ∃.
func (q *quick) conv(f *Formula, neg bool) *qf {
	switch f.Kind {
	case FGe:
		if neg {
			return q.ge(plusK(f.T.Scale(-1), -1))
		}
		return q.ge(f.T)
	case FEq:
		if neg {
			return &qf{k: qOr, xs: []*qf{q.ge(plusK(f.T, -1)), q.ge(plusK(f.T.Scale(-1), -1))}}
		}
		if n, ok := q.even(f.T); ok {
			return n
		}
		return &qf{k: qAnd, xs: []*qf{q.ge(f.T), q.ge(f.T.Scale(-1))}}
	case FDiv, FNDiv:
		div := (f.Kind == FDiv) != neg
		all := f.D > 0
		for _, c := range f.T.Coef {
			all = all && c%f.D == 0
		}
		if all {
			if (new(big.Int).Mod(kOf(f.T.K), big.NewInt(f.D)).Sign() == 0) == div {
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
			p = len(q.props)
			q.ps[f.Name] = p
			q.props = append(q.props, 0)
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
func (q *quick) even(t Lin) (*qf, bool) {
	var g int64
	for _, c := range t.Coef {
		g = gcd64(g, c)
	}
	if g > 1 && new(big.Int).Mod(kOf(t.K), big.NewInt(g)).Sign() != 0 {
		return qFalse, true
	}
	return nil, false
}

// rename is f with a variable another.
func (f *Formula) rename(x, y string) *Formula {
	c := *f
	if k, ok := f.T.Coef[x]; ok {
		c.T = f.T.clone()
		delete(c.T.Coef, x)
		c.T.Coef[y] = k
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

// truth is what the bounds say of a formula: 1 it holds, −1 it does not, 0 neither.
func (q *quick) truth(f *qf) int8 {
	switch f.k {
	case qBound:
		if f.hi {
			if q.hi[f.v].has && q.hi[f.v].v <= f.b {
				return 1
			}
			if q.lo[f.v].has && q.lo[f.v].v > f.b {
				return -1
			}
			return 0
		}
		if q.lo[f.v].has && q.lo[f.v].v >= f.b {
			return 1
		}
		if q.hi[f.v].has && q.hi[f.v].v < f.b {
			return -1
		}
		return 0
	case qProp:
		p := q.props[f.v]
		if f.neg {
			return -p
		}
		return p
	case qAnd:
		all := int8(1)
		for _, x := range f.xs {
			switch q.truth(x) {
			case -1:
				return -1
			case 0:
				all = 0
			}
		}
		return all
	case qOr:
		none := int8(-1)
		for _, x := range f.xs {
			switch q.truth(x) {
			case 1:
				return 1
			case 0:
				none = 0
			}
		}
		return none
	}
	return 1
}

// search is whether the pending formulas have no model with what is asserted.
func (q *quick) unsat(pending []*qf, depth int) bool {
	var ors []*qf
	work := append([]*qf(nil), pending...)
	for {
		changed := false
		ors = ors[:0]
		for i := 0; i < len(work); i++ {
			f := work[i]
			switch f.k {
			case qSkip:
			case qBound:
				if !q.assert(f.v, f.hi, f.b) {
					return true
				}
				changed = true
			case qProp:
				want := int8(1)
				if f.neg {
					want = -1
				}
				switch q.props[f.v] {
				case 0:
					q.trail = append(q.trail, undo{v: f.v, prop: true})
					q.props[f.v] = want
					changed = true
				case want:
				default:
					return true
				}
			case qAnd:
				work = append(work, f.xs...)
			case qOr:
				var open []*qf
				sat := false
				for _, x := range f.xs {
					switch q.truth(x) {
					case 1:
						sat = true
					case 0:
						open = append(open, x)
					}
				}
				switch {
				case sat:
				case len(open) == 0:
					return true
				case len(open) == 1:
					work = append(work, open[0])
				case len(open) == len(f.xs):
					ors = append(ors, f)
				default:
					ors = append(ors, &qf{k: qOr, xs: open})
				}
			}
		}
		work = append([]*qf(nil), ors...)
		if !changed {
			break
		}
	}
	if !q.check() {
		return true
	}
	if len(ors) == 0 {
		return q.integers(8)
	}
	if depth > 40 {
		panic(errBudget)
	}
	best := 0
	for i, f := range ors {
		if len(f.xs) < len(ors[best].xs) {
			best = i
		}
	}
	rest := append(append([]*qf(nil), ors[:best]...), ors[best+1:]...)
	for _, x := range ors[best].xs {
		mark := len(q.trail)
		ok := q.unsat(append(append([]*qf(nil), rest...), x), depth+1)
		q.back(mark)
		if !ok {
			return false
		}
	}
	return true
}

// integers branches on a variable whose value is no integer, a few times.
func (q *quick) integers(n int) bool {
	if n == 0 {
		return false
	}
	for v := range q.val {
		if q.val[v].d == 1 {
			continue
		}
		f := q.val[v].floor()
		mark := len(q.trail)
		low := !q.assert(v, true, f) || !q.check() || q.integers(n-1)
		q.back(mark)
		if !low {
			return false
		}
		high := !q.assert(v, false, f+1) || !q.check() || q.integers(n-1)
		q.back(mark)
		return high
	}
	return false
}

// Quick decides that a conjunction has no integer model, or does not know. What it does not read it takes as true.
func Quick(fs []*Formula) (r Result) {
	defer func() {
		if e := recover(); e != nil {
			if e != errOverflow && e != errBudget {
				panic(e)
			}
			r = Unknown
			if e == errOverflow {
				QuickOver++
			} else {
				QuickOut++
			}
		}
	}()
	QuickN++
	q := &quick{vars: map[string]int{}, forms: map[string]int{}, ps: map[string]int{}}
	var all []*qf
	for _, f := range fs {
		all = append(all, q.conv(f, false))
	}
	if q.unsat(all, 0) {
		return Unsat
	}
	return Unknown
}

var QuickN, QuickOver, QuickOut int

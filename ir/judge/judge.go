// Package judge reads an IR_P text and believes nothing that made it (carried-research §3, step 6). The text says each integer's range. Each statement is read once, with the ranges of its operands as the text says them, and of a range that is narrower than what the statement gives, the judge has no reason: it is OWED one.
// A loop's variables are what the text says at its head, asked of what comes in and what goes round, so there is no fixed point to find, which is what makes this small.
//
// It shares the reader of the text with the passes and nothing else: not their arithmetic, their target's rules of ranges or their facts. What it says is justified is so if this file is right.
package judge

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

// rng is a range of ℤ, an end nil where there is none; none is the empty one.
type rng struct {
	lo, hi *big.Int
	none   bool
}

func point(n *big.Int) rng { return rng{lo: n, hi: n} }

func said(ty string) (r rng, isInt bool) {
	if ty == "u64" {
		return rng{lo: new(big.Int), hi: new(big.Int).SetUint64(1<<64 - 1)}, true
	}
	if lo, hi, ok := core.RangeEnds(ty); ok { // an end may be none
		return rng{lo: lo, hi: hi}, true
	}
	return rng{}, ty == "int"
}

func (r rng) all() bool { return !r.none && r.lo == nil && r.hi == nil }

// in is whether every number of r is one of s.
func (r rng) in(s rng) bool {
	if r.none || s.all() {
		return true
	}
	return !s.none && (s.lo == nil || r.lo != nil && r.lo.Cmp(s.lo) >= 0) && (s.hi == nil || r.hi != nil && r.hi.Cmp(s.hi) <= 0)
}

// past is s without an end that r, what a statement gives, keeps to already: the relations are asked of the other alone, and know nothing of r.
func (s rng) past(r rng) rng {
	if s.lo != nil && r.lo != nil && r.lo.Cmp(s.lo) >= 0 {
		s.lo = nil
	}
	if s.hi != nil && r.hi != nil && r.hi.Cmp(s.hi) <= 0 {
		s.hi = nil
	}
	return s
}

// apart is whether no number is in both.
func (r rng) apart(s rng) bool {
	return r.none || s.none || r.lo != nil && s.hi != nil && r.lo.Cmp(s.hi) > 0 || s.lo != nil && r.hi != nil && s.lo.Cmp(r.hi) > 0
}

func (r rng) String() string {
	if r.none {
		return "nothing"
	}
	end := func(n *big.Int) string {
		if n == nil {
			return ""
		}
		return n.String()
	}
	return end(r.lo) + ".." + end(r.hi)
}

func (r rng) finite() bool { return !r.none && r.lo != nil && r.hi != nil }

func neg(a rng) rng {
	out := rng{none: a.none}
	if a.hi != nil {
		out.lo = new(big.Int).Neg(a.hi)
	}
	if a.lo != nil {
		out.hi = new(big.Int).Neg(a.lo)
	}
	return out
}

func add(a, b rng) rng {
	out := rng{none: a.none || b.none}
	if a.lo != nil && b.lo != nil {
		out.lo = new(big.Int).Add(a.lo, b.lo)
	}
	if a.hi != nil && b.hi != nil {
		out.hi = new(big.Int).Add(a.hi, b.hi)
	}
	return out
}

// corners is the least range of f at the ends of two finite ranges, which is f's image's where f is monotone in each operand, up or down.
func corners(a, b rng, f func(x, y *big.Int) *big.Int) rng {
	var out rng
	for _, x := range []*big.Int{a.lo, a.hi} {
		for _, y := range []*big.Int{b.lo, b.hi} {
			n := f(x, y)
			if out.lo == nil || n.Cmp(out.lo) < 0 {
				out.lo = n
			}
			if out.hi == nil || n.Cmp(out.hi) > 0 {
				out.hi = n
			}
		}
	}
	return out
}

var one = big.NewInt(1)

func natural(a rng) bool { return !a.none && a.lo != nil && a.lo.Sign() >= 0 }

func bits(n *big.Int) *big.Int {
	return new(big.Int).Sub(new(big.Int).Lsh(one, uint(n.BitLen())), one)
}

// gives is the range of an operation's result, all of ℤ where the judge has no rule for what it is given.
func gives(op ir.Op, a, b rng) rng {
	if a.none || b.none {
		return rng{none: true}
	}
	switch op {
	case ir.OAdd:
		return add(a, b)
	case ir.OSub:
		return add(a, neg(b))
	case ir.ONeg:
		return neg(a)
	case ir.OMul:
		if a.finite() && b.finite() {
			return corners(a, b, func(x, y *big.Int) *big.Int { return new(big.Int).Mul(x, y) })
		}
		if natural(a) && natural(b) {
			return rng{lo: new(big.Int).Mul(a.lo, b.lo)}
		}
	case ir.ODiv: // toward 0: monotone in a, and in b where b keeps one sign
		if natural(b) && b.lo.Sign() > 0 {
			if a.finite() && b.hi != nil {
				return corners(a, b, func(x, y *big.Int) *big.Int { return new(big.Int).Quo(x, y) })
			}
			if natural(a) {
				return rng{lo: new(big.Int), hi: a.hi}
			}
		}
		if a.finite() { // of any divisor, no further from 0
			m := new(big.Int).Abs(a.lo)
			if h := new(big.Int).Abs(a.hi); h.Cmp(m) > 0 {
				m = h
			}
			return rng{lo: new(big.Int).Neg(m), hi: m}
		}
	case ir.ORem, ir.OMod:
		var out rng
		if natural(b) && b.lo.Sign() > 0 && b.hi != nil {
			top := new(big.Int).Sub(b.hi, one)
			out = rng{lo: new(big.Int).Neg(top), hi: top}
			if op == ir.OMod {
				out.lo = new(big.Int)
			}
		}
		if natural(a) && natural(b) {
			out.lo = new(big.Int)
			if a.hi != nil && (out.hi == nil || a.hi.Cmp(out.hi) < 0) {
				out.hi = a.hi
			}
			if a.hi != nil && b.lo.Cmp(a.hi) > 0 { // it is a
				out.lo = a.lo
			}
		} else if op == ir.ORem && a.hi != nil && a.hi.Sign() <= 0 {
			out.hi = new(big.Int)
			if a.lo != nil && (out.lo == nil || a.lo.Cmp(out.lo) > 0) {
				out.lo = a.lo
			}
		}
		return out
	case ir.OAnd:
		if natural(a) || natural(b) {
			out := rng{lo: new(big.Int)}
			for _, x := range []rng{a, b} {
				if natural(x) && x.hi != nil && (out.hi == nil || x.hi.Cmp(out.hi) < 0) {
					out.hi = x.hi
				}
			}
			return out
		}
	case ir.OOr, ir.OXor:
		if natural(a) && natural(b) && a.hi != nil && b.hi != nil {
			top := bits(a.hi)
			if h := bits(b.hi); h.Cmp(top) > 0 {
				top = h
			}
			if sum := new(big.Int).Add(a.hi, b.hi); sum.Cmp(top) < 0 { // x + y = (x | y) + (x & y), and x ⊕ y is no more than x | y
				top = sum
			}
			out := rng{lo: new(big.Int), hi: top}
			if op == ir.OOr {
				out.lo = a.lo
				if b.lo.Cmp(a.lo) > 0 {
					out.lo = b.lo
				}
			}
			return out
		}
	case ir.ONot:
		return add(neg(a), point(big.NewInt(-1)))
	case ir.OShl, ir.OShr:
		if a.finite() && natural(b) && b.hi != nil && b.hi.IsInt64() && b.hi.Int64() < 4096 {
			return corners(a, b, func(x, y *big.Int) *big.Int {
				if op == ir.OShl {
					return new(big.Int).Lsh(x, uint(y.Int64()))
				}
				return new(big.Int).Rsh(x, uint(y.Int64()))
			})
		}
	}
	return rng{}
}

// under is x where `x rel y` holds.
func under(x rng, rel string, y rng) rng {
	if x.none || y.none {
		return rng{none: true}
	}
	below := func(h *big.Int, strict bool) {
		if h == nil {
			return
		}
		if strict {
			h = new(big.Int).Sub(h, one)
		}
		if x.hi == nil || h.Cmp(x.hi) < 0 {
			x.hi = h
		}
	}
	above := func(l *big.Int, strict bool) {
		if l == nil {
			return
		}
		if strict {
			l = new(big.Int).Add(l, one)
		}
		if x.lo == nil || l.Cmp(x.lo) > 0 {
			x.lo = l
		}
	}
	switch rel {
	case "lt":
		below(y.hi, true)
	case "le":
		below(y.hi, false)
	case "gt":
		above(y.lo, true)
	case "ge":
		above(y.lo, false)
	case "eq":
		below(y.hi, false)
		above(y.lo, false)
	case "ne":
		if y.finite() && y.lo.Cmp(y.hi) == 0 {
			if x.lo != nil && x.lo.Cmp(y.lo) == 0 {
				above(y.lo, true)
			}
			if x.hi != nil && x.hi.Cmp(y.lo) == 0 {
				below(y.lo, true)
			}
		}
	}
	if x.lo != nil && x.hi != nil && x.lo.Cmp(x.hi) > 0 {
		return rng{none: true}
	}
	return x
}

// Owed is a range the text says and no statement gives.
type Owed struct {
	Func, What string
	V          ir.V
	Says, Has  string
}

// Report is what reading a program comes to.
type Report struct {
	Said int // the ranges it says
	By   int // those their own statement gives
	// Related is how many more are so by what the text says of two values and more together
	Related int
	// Assumed is how many assumptions it makes, which are believed
	Assumed int
	Owed    []Owed
	Wrong   []Owed // those that no number of what their statement gives is in
}

type reader struct {
	f    *ir.Func
	host Host
	// where in rel each arm read now begins, the innermost last; and what a question about a flow starts from besides its own value (tally)
	arms []int
	seed []string
	// the program's functions, what each is found to give of its results' lengths, and what is asked when all are read
	prog   map[string]*ir.Func
	backs  map[*ir.Func][]int // what each has handed back (back.go)
	gives  map[*ir.Func][]rng
	after  func(func())
	kept   map[string]rng     // what each cell a kept function holds is given, by its name
	own    map[ir.V]rng       // what a statement gives of an `int` the text says no more of
	mute   map[ir.V]bool      // what the text says a range of that is not asked yet, where what is below is foreseen
	silent bool               // nothing is asked
	now    map[ir.V]rng       // what is assumed of a value, where the reading is
	def    map[ir.V]*ir.Stmt  // what makes a value
	long   map[ir.V]rng       // a table's length, where a statement gives it
	may    map[ir.V]truth     // which of the two a truth value may be, where it is not both
	rel    []relation         // how values are to each other, where the reading is (relate.go)
	each   map[ir.V]rng       // what a table's elements are, where a statement gives them
	where  *from              // where each value is from
	ways   map[*ir.Stmt][]way // how each choice and loop read came to an end
	start  map[*ir.Stmt]int   // where what is known began, of the loops the reading is in
	yield  []func([]ir.V)     // what is asked of what a region yields, the innermost last
	out    *Report
	// done are the operations read in the regions the reading is in, by what each is of, and name a value that is another by another name (alike)
	done []operation
	name map[ir.V]ir.V
}

func (j *reader) at(v ir.V) rng {
	r := rng{}
	if !j.mute[v] {
		r, _ = said(j.f.Types[v])
	}
	if l, ok := j.f.Long[v]; ok && l[1] == ir.NoMost {
		r.lo = big.NewInt(l[0])
	}
	if o, ok := j.own[v]; ok {
		r = both(r, o)
	}
	if n, ok := j.now[v]; ok {
		r = both(r, n)
	}
	return r
}

// both is what is in the one and the other.
func both(a, b rng) rng {
	return under(under(a, "ge", rng{lo: b.lo, none: b.none}), "le", rng{hi: b.hi, none: b.none})
}

var flip = map[string]string{"lt": "gt", "gt": "lt", "le": "ge", "ge": "le", "eq": "eq", "ne": "ne"}

// assume takes truth value v as it is assumed to be, from here to the region's end: a comparison of what its values then are, and a conjunction's two. An assumption is an axiom of the text, a `where` owed at each call or a claim proven before; the judge counts them and proves none.
func (j *reader) assume(v ir.V, undo *[]func()) {
	s := j.def[v]
	if s == nil {
		return
	}
	learn := func(m map[ir.V]rng, x ir.V, r rng) {
		was, had := m[x]
		*undo = append(*undo, func() {
			if delete(m, x); had {
				m[x] = was
			}
		})
		m[x] = r
	}
	if rel, is := rels[j.opOf(s)]; is {
		j.tested(v, true)
		a, b := s.Args[0], s.Args[1]
		_, x := said(j.f.Types[a])
		_, y := said(j.f.Types[b])
		if !x || !y {
			return
		}
		ra, rb := j.at(a), j.at(b)
		for _, o := range []struct {
			v   ir.V
			was rng
			rel string
			by  rng
		}{{a, ra, rel[0], rb}, {b, rb, flip[rel[0]], ra}} {
			r := under(o.was, o.rel, o.by)
			learn(j.now, o.v, r)
			if d := j.def[o.v]; d != nil && d.Op == ir.OLen {
				learn(j.long, d.Args[0], both(j.length(d.Args[0]), r))
			}
		}
		return
	}
	if s.Op == ir.OIf && len(s.Sub) == 2 && len(s.Res) == 1 { // x && y is `if x { y } else { false }`
		if e := s.Sub[1]; e.T == ir.TYield && len(e.Args) == 1 && j.maybe(e.Args[0]) == isFalse {
			j.assume(s.Args[0], undo)
			if t := s.Sub[0]; t.T == ir.TYield && len(t.Args) == 1 {
				j.assume(t.Args[0], undo)
			}
		}
	}
}

// asks asks v's range of what it was given.
func (j *reader) asks(what string, v ir.V, has rng) { j.ask(what, v, v, has, false) }

// ask asks the range the text says of v, of what x is: v itself where one statement makes it, and what it comes from where ways meet.
func (j *reader) ask(what string, v, x ir.V, has rng, meets bool) {
	says, isInt := said(j.f.Types[v])
	if !isInt {
		return
	}
	if !j.silent {
		defer delete(j.mute, v)
	}
	if j.f.Types[v] == "u64" { // the unsigned word holds nothing else, whatever is computed in it
		says = rng{}
	}
	if !meets { // one that is made in one place is also what it is made as; where ways meet, the text not saying, it is any
		j.own[v] = has
	}
	if says.all() {
		return
	}
	j.tally(what, v, says, has, func() bool { return j.given(val(x), says.past(has), v) })
}

// tally counts one range asked: so by what it was given, or by how values are to each other, or owed.
func (j *reader) tally(what string, v ir.V, says, has rng, related func() bool) {
	if j.silent {
		return
	}
	j.out.Said++
	o := Owed{j.f.Name, what, v, says.String(), has.String()}
	// A FLOW NO RUN TAKES SAYS NOTHING AGAINST THE TEXT: a range apart from what is said is wrong only where the relations known there leave the flow a value.
	// Asked after the ranges, `if i <= 0 { 4 } else { 1 }` said 1..1 under a test the ranges did not carry and the relations did, i ≥ 2, and the text was judged
	// to deny itself where the decision was right (random seed 880532552722). PlantApartBeforeRelated.
	apart := has.apart(says) && !has.none
	switch {
	case has.in(says):
		j.out.By++
	case apart && PlantApartBeforeRelated:
		j.out.Wrong = append(j.out.Wrong, o)
	case related():
		j.out.Related++
	case apart && !PlantApartBeforeRelated && func() bool { j.seed = j.tests(); defer func() { j.seed = nil }(); return related() }():
		j.out.Related++ // no run comes to it: the arm's tests, and what they bear on, hold of no values
	case apart:
		j.out.Wrong = append(j.out.Wrong, o)
	default:
		j.out.Owed = append(j.out.Owed, o)
	}
}

// truth is the truth values one may be.
type truth int

const (
	isTrue truth = 1 << iota
	isFalse
)

func (j *reader) maybe(v ir.V) truth {
	if m, ok := j.may[v]; ok {
		return m
	}
	return isTrue | isFalse
}

var rels = map[ir.Op][2]string{ir.OEq: {"eq", "ne"}, ir.ONe: {"ne", "eq"}, ir.OLt: {"lt", "ge"}, ir.OLe: {"le", "gt"}, ir.OGt: {"gt", "le"}, ir.OGe: {"ge", "lt"}}

// comes is whether a run may take the arm r of test c, as it holds or not: not where the ranges of what is compared deny it.
func (j *reader) comes(r *ir.Region, c ir.V, holds bool) bool {
	if m, ok := j.may[c]; ok && (holds && m&isTrue == 0 || !holds && m&isFalse == 0) {
		return false
	}
	for _, p := range r.Pis {
		if _, isInt := said(j.f.Types[p.V]); isInt && !p.Len && under(j.at(p.Of), p.Rel, j.at(p.Other)).none {
			return false
		}
		// and a name under a strict test of itself is no value: no run comes there
		if !p.Len && p.Of == p.Other && !PlantSelfUnrelated && (p.Rel == "lt" || p.Rel == "gt" || p.Rel == "ne") {
			return false
		}
	}
	return true
}

// reflexive are the comparisons a value makes true of itself.
var reflexive = map[ir.Op]bool{ir.OEq: true, ir.OLe: true, ir.OGe: true}

// PlantSelfUnrelated reads a comparison of a value with itself by its ranges alone, as before: x <= x may be false
// (TestTheTextIsAsked).
var PlantSelfUnrelated bool

// length is a table's: what the text says where ways meet, what its statement gives where one makes it, and any there is.
func (j *reader) length(v ir.V) rng {
	if l, ok := j.long[v]; ok {
		return l
	}
	if l, ok := j.f.Long[v]; ok {
		return rng{lo: big.NewInt(l[0]), hi: big.NewInt(l[1])}
	}
	return rng{lo: new(big.Int), hi: big.NewInt(j.host.MaxLen)}
}

// asksLong asks the length the text says of table v of one it comes from.
func (j *reader) asksLong(what string, v, x ir.V, has rng) {
	l, ok := j.f.Long[v]
	if !ok {
		return
	}
	says := rng{lo: big.NewInt(l[0]), hi: big.NewInt(l[1])}
	j.tally(what, v, says, has, func() bool { return j.given(long(x), says.past(has), v) })
}

// elems are what a table's elements may be: what its type says of them, and what made it. ok is whether they are integers.
func (j *reader) elems(v ir.V) (r rng, ok bool) {
	ty := element(j.f.Types[v])
	r, ok = said(ty)
	if !ok {
		return rng{}, false
	}
	r = j.held(ty)
	if e, made := j.each[v]; made {
		r = both(r, e)
	}
	return r, true
}

// fills asks what the text says table v holds, of what is put in it.
func (j *reader) fills(what string, v ir.V, has rng) {
	j.puts(what, v, has, func(rng) bool { return false })
}

// puts is fills, with what else may show that what is put in is as is said.
func (j *reader) puts(what string, v ir.V, has rng, related func(says rng) bool) {
	ty := element(j.f.Types[v])
	says, ok := said(ty)
	if !ok {
		return
	}
	j.each[v] = has
	if !says.all() && ty != "u64" {
		j.tally(what+", what it holds", v, says, has, func() bool { return related(says) })
	}
}

// entries is what the static data xs holds at the indices of at: every entry where at says nothing of them. PlantEntriesAnywhere reads the first alone.
func entries(xs []*big.Int, at rng) rng {
	has := rng{none: true}
	for i, x := range xs {
		if n := big.NewInt(int64(i)); (at.lo == nil || n.Cmp(at.lo) >= 0) && (at.hi == nil || n.Cmp(at.hi) <= 0) || PlantEntriesAnywhere {
			if has = hull(has, point(x)); PlantEntriesAnywhere {
				break
			}
		}
	}
	return has
}

// PlantEntriesAnywhere reads static data at any index as its first entry (TestTheTextIsAsked).
var PlantEntriesAnywhere bool

// flows asks of v what the text says it is, as it comes from x: an integer its range, a table its length and what it holds.
func (j *reader) flows(what string, v, x ir.V) {
	j.ask(what, v, x, j.at(x), true)
	j.asksLong(what+", how long", v, x, j.length(x))
	if e, ok := j.elems(x); ok {
		was, had := j.each[v]
		j.fills(what, v, e)
		if delete(j.each, v); had {
			j.each[v] = was
		}
	}
}

// region reads r, inside loop s.
func (j *reader) region(r *ir.Region, s *ir.Stmt) {
	known := len(j.rel)
	for _, p := range r.Pis {
		j.name[p.V] = p.Of
		if p.Len {
			j.same(long(p.V), long(p.Of))
			j.holds(long(p.Of), p.Rel, val(p.Other))
		} else if j.isInt(p.V) && j.isInt(p.Other) {
			j.same(val(p.V), val(p.Of))
			j.holds(val(p.Of), p.Rel, val(p.Other))
		}
		if _, isInt := said(j.f.Types[p.V]); isInt && !p.Len {
			j.asks("a name under its test", p.V, under(j.at(p.Of), p.Rel, j.at(p.Other)))
		} else if p.Len {
			j.long[p.V] = under(j.length(p.Of), p.Rel, j.at(p.Other))
			if e, ok := j.elems(p.Of); ok {
				j.fills("a name under its test", p.V, e)
			}
		}
	}
	var undo []func()
	did := len(j.done)
	defer func() {
		j.done = j.done[:did]
		j.rel = j.rel[:known]
		for i := len(undo) - 1; i >= 0; i-- {
			undo[i]()
		}
	}()
	for i := 0; i < len(r.Stmts); {
		end, last := i, -1
		for end < len(r.Stmts) && quiet(&r.Stmts[end]) {
			if r.Stmts[end].Op == ir.OAssume {
				last = end
			}
			end++
		}
		if last > i {
			j.foresee(r.Stmts[i:last+1], s, &undo)
		}
		for once := true; once || i < end; once = false {
			j.read(&r.Stmts[i], s, &undo)
			i++
		}
	}
	switch r.T {
	case ir.TYield:
		j.yield[len(j.yield)-1](r.Args)
	case ir.TBranch:
		for k, arm := range []*ir.Region{r.Then, r.Else} {
			if j.comes(arm, r.Cond, k == 0) {
				j.arm(arm, s, r.Cond, k == 0)
			}
		}
	case ir.TContinue:
		for k, x := range r.Args {
			j.flows("a loop's variable, going round", s.Sub[0].Params[k], x)
		}
	case ir.TBreak:
		j.ended(s, j.start[s], r.Args)
		for k, x := range r.Args {
			if k < len(s.Res) {
				j.flows("a loop's result", s.Res[k], x)
			}
		}
	}
}

// read reads a statement of a region, inside loop s.
func (j *reader) read(st, s *ir.Stmt, undo *[]func()) {
	for _, v := range st.Res {
		j.def[v] = st
	}
	if st.Op == ir.OAssume {
		if !j.silent {
			j.out.Assumed++
		}
		j.assume(st.Args[0], undo)
		return
	}
	j.ways[st] = nil
	j.stmt(st, s)
}

// foresee takes what the assumptions among ss say as known from the first of ss on: nothing of them may end a run, so one that comes to the first comes to the last. A length is read before it is said to be one. What the text says of their values is not used for it, since it is what is then asked: each is used once it has been (mute).
func (j *reader) foresee(ss []ir.Stmt, loop *ir.Stmt, undo *[]func()) {
	for i := range ss {
		for _, v := range ss[i].Res {
			j.mute[v] = true
		}
		for _, r := range ss[i].Sub {
			(&ir.Func{Body: r}).Walk(func(q *ir.Region) {
				for _, p := range q.Pis {
					j.mute[p.V] = true
				}
				for k := range q.Stmts {
					for _, v := range q.Stmts[k].Res {
						j.mute[v] = true
					}
				}
			})
		}
	}
	was := j.silent
	j.silent = true
	for i := range ss {
		j.read(&ss[i], loop, undo)
	}
	j.silent = was
}

// arm reads a region a test leads to.
func (j *reader) arm(r *ir.Region, loop *ir.Stmt, c ir.V, holds bool) {
	known := len(j.rel)
	j.arms = append(j.arms, known)
	j.tested(c, holds)
	j.region(r, loop)
	j.arms = j.arms[:len(j.arms)-1]
	j.rel = j.rel[:known]
}

// tests are the names the innermost arm's own tests are of: its condition's, and its names under their tests.
func (j *reader) tests() []string {
	if len(j.arms) == 0 {
		return nil
	}
	var out []string
	for _, r := range j.rel[min(j.arms[len(j.arms)-1], len(j.rel)):] {
		for _, xc := range r.t.Terms() {
			x := xc.X
			out = append(out, x)
		}
		out = append(out, r.of...)
	}
	return out
}

// within reads a region and asks to of each yield that ends it.
func (j *reader) within(to func([]ir.V), read func()) {
	j.yield = append(j.yield, to)
	read()
	j.yield = j.yield[:len(j.yield)-1]
}

func (j *reader) stmt(s, loop *ir.Stmt) {
	arg := func(k int) rng { return j.at(s.Args[k]) }
	switch s.Op {
	case ir.OLoop:
		for k, p := range s.Sub[0].Params {
			j.flows("a loop's variable, coming in", p, s.Args[k])
		}
		j.start[s] = len(j.rel)
		j.rounds(s)
		j.region(s.Sub[0], s)
		j.joined(s)
		return
	case ir.OIf:
		some := make([]truth, len(s.Res))
		for k, r := range s.Sub {
			if !j.comes(r, s.Args[0], k == 0) {
				continue // no run takes it, and what it says is of nothing
			}
			start := len(j.rel)
			j.within(func(xs []ir.V) {
				j.ended(s, start, xs)
				for k, x := range xs {
					if k < len(s.Res) {
						j.flows("a choice's result", s.Res[k], x)
						some[k] |= j.maybe(x)
					}
				}
			}, func() { j.arm(r, loop, s.Args[0], k == 0) })
		}
		for k, v := range s.Res {
			if j.f.Types[v] == "bool" {
				j.may[v] = some[k]
			}
		}
		j.joined(s)
		return
	}
	for _, r := range s.Sub {
		known := len(j.rel)
		var given []string // of a function the host calls, the sets its header gives its parameters
		if s.Op == ir.OFn && j.host.Fn != nil && !PlantHeaderUnread {
			given = j.host.Fn(s.Type)
		}
		for k, v := range r.Params {
			if !j.isInt(v) {
				continue
			}
			has := rng{}
			if k < len(given) {
				has = j.held(given[k])
			}
			if s.Op == ir.OTabulate { // an index of the table it makes
				j.holds(val(v), "ge", presburger.Const(0))
				j.holds(val(v), "lt", val(s.Args[0]))
				has = rng{lo: new(big.Int)}
				if n := arg(0).hi; n != nil {
					has.hi = new(big.Int).Sub(n, one)
				}
			}
			j.ask("a "+s.Op.String()+"'s variable", v, v, has, false)
		}
		made := rng{none: true} // what the table it makes holds
		j.within(func(xs []ir.V) {
			if len(xs) == 1 && j.isInt(xs[0]) {
				made = hull(made, j.at(xs[0]))
			}
		}, func() { j.region(r, loop) })
		if s.Op == ir.OTabulate {
			j.fills(s.Op.String(), s.Res[0], made)
		}
		j.rel = j.rel[:known]
	}
	what := s.Op.String()
	op, word := j.op(s)
	if op != ir.OCall && op.IsArith() || op.IsBit() || op == ir.OThe {
		b := rng{}
		if len(s.Args) > 1 {
			b = arg(1)
		}
		has := arg(0)
		if op != ir.OThe {
			has = gives(op, has, b)
		}
		t, linear := j.term(op, s)
		exact := has.in(word) || linear && j.given(t, word, -1)
		if !exact {
			has = residue(has, word)
		}
		if s.Mode == ir.MTrap {
			has = both(has, j.host.Word())
		}
		if exact {
			j.makes(op, s)
		}
		if s.Op == ir.OCall {
			what += " " + s.Name
		}
		j.asks(what, s.Res[0], has)
		// AN OPERATION SAID TO BE EXACT IS MADE IN A WORD, which holds its result: the one thing a printer takes on trust
		if s.Op != ir.OCall && s.Op != ir.OThe && j.isInt(s.Res[0]) && (s.Mode == ir.MExact || s.Mode == ir.MDouble) {
			in, is := j.host.Word(), j.at(s.Res[0])
			switch {
			case s.Mode == ir.MDouble && natural(is):
				in = rng{lo: new(big.Int), hi: new(big.Int).Sub(new(big.Int).Lsh(one, 128), one)}
			case s.Mode == ir.MDouble:
				in = double
			case j.f.Types[s.Res[0]] == "u64", j.host.Unsigned && natural(is) && !is.in(in):
				in = unsigned
			}
			j.tally(what+", in its word", s.Res[0], in, is, func() bool { return j.given(val(s.Res[0]), in, -1) })
		}
		return
	}
	j.makes(s.Op, s)
	if op.IsCmp() {
		if j.isInt(s.Args[0]) && j.isInt(s.Args[1]) {
			m := truth(0)
			for k, rel := range rels[op] {
				if !under(arg(0), rel, arg(1)).none {
					m |= isTrue << k
				}
			}
			// A VALUE IS ITS OWN EQUAL (reflexivity): x == x, x <= x and x >= x hold and x < x, x > x and x != x do not, whatever
			// x's range, which as a range overlaps itself. `if a <= a { 3 } else { … }` was read as either way, the text's 3..3 judged
			// to deny itself (random seed 491130987745). PlantSelfUnrelated.
			if s.Args[0] == s.Args[1] && !PlantSelfUnrelated {
				m = isFalse
				if reflexive[op] {
					m = isTrue
				}
			}
			j.may[s.Res[0]] = m
		}
		return
	}
	switch s.Op {
	case ir.OConst:
		if s.Lit.Kind == core.KBool {
			j.may[s.Res[0]] = isFalse
			if s.Lit.IsTrue() {
				j.may[s.Res[0]] = isTrue
			}
		} else if s.Lit.Kind == core.KStr {
			j.long[s.Res[0]] = point(big.NewInt(int64(len(s.Lit.Str))))
		} else if n, ok := core.EvalEndpoint(s.Lit); ok {
			j.asks(what, s.Res[0], point(n))
		}
	case ir.ORead: // whether the key is there, and what it is given
		j.asks(what, s.Res[0], rng{lo: new(big.Int), hi: one})
		for _, v := range s.Res[1:] {
			e, _ := said(element(j.f.Types[s.Args[0]]))
			j.asks(what, v, e)
		}
	case ir.OIndex:
		e, _ := j.elems(s.Args[0])
		if d := j.def[s.Args[0]]; d != nil && d.Op == ir.OGlobal { // of static data, the entries the index may name
			if xs, ok := ir.GlobalInts(d); ok {
				e = entries(xs, arg(1))
			}
		}
		j.asks(what, s.Res[0], e)
	case ir.OCellRef, ir.OCellSet: // what is put in a cell is of its type
		x := s.Args[len(s.Args)-1]
		ty := core.CellElem(j.f.Types[s.Args[0]])
		if s.Op == ir.OCellRef {
			ty = core.CellElem(j.f.Types[s.Res[0]])
		}
		if says, isInt := said(ty); isInt && s.Lit == nil && !says.all() && j.isInt(x) {
			j.tally(what, x, says, j.at(x), func() bool { return j.given(val(x), says, -1) })
		}
	case ir.OCellGet: // what a cell holds is of its type, and its part of a struct of the part's
		e := core.CellElem(j.f.Types[s.Args[0]])
		if s.Lit != nil && j.host.Part != nil {
			e = j.host.Part(j.f, s)
		}
		j.asks(what, s.Res[0], j.held(e))
	case ir.OLen:
		j.asks(what, s.Res[0], j.length(s.Args[0]))
	case ir.OTabulate:
		j.long[s.Res[0]] = arg(0)
	case ir.ONew: // each of its cells 0
		j.long[s.Res[0]] = arg(0)
		j.fills(what, s.Res[0], point(new(big.Int)))
	case ir.OZero: // a table's, which is the empty one
		if core.ArrayElem(j.f.Types[s.Res[0]]) != "" {
			j.long[s.Res[0]] = point(new(big.Int))
		}
	case ir.OArray:
		j.long[s.Res[0]] = point(big.NewInt(int64(len(s.Args))))
		has := rng{none: true}
		for _, x := range s.Args {
			has = hull(has, j.at(x))
		}
		j.fills(what, s.Res[0], has)
	case ir.OSet, ir.OFreeze:
		j.long[s.Res[0]] = j.length(s.Args[0])
		if e, ok := j.elems(s.Args[0]); ok {
			was := e
			if s.Op == ir.OSet {
				e = hull(e, arg(2))
			}
			j.puts(what, s.Res[0], e, func(says rng) bool { return s.Op == ir.OSet && was.in(says) && j.given(val(s.Args[2]), says, -1) })
		}
	case ir.ORestrict:
		if len(s.Args) == 3 {
			j.long[s.Res[0]] = both(add(arg(2), neg(arg(1))), rng{lo: new(big.Int)})
		}
		if e, ok := j.elems(s.Args[0]); ok {
			j.fills(what, s.Res[0], e)
		}
	case ir.OGlobal:
		if xs, ok := ir.GlobalInts(s); ok {
			j.long[s.Res[0]] = point(big.NewInt(int64(len(xs))))
			has := rng{none: true}
			for _, x := range xs {
				has = hull(has, point(x))
			}
			j.fills(what, s.Res[0], has)
		}
	case ir.OCall:
		if g := j.prog[s.Name]; g != nil { // the program's own: its parameters are what it says of them where it is called
			for k, p := range g.Params {
				if k < len(s.Args) {
					x := s.Args[k]
					if says, isInt := said(g.Types[p]); isInt && !says.all() {
						j.tally(g.Name+"'s argument", p, says, arg(k), func() bool { return j.given(val(x), says, -1) })
					}
					if l, ok := g.Long[p]; ok && l[1] == ir.NoMost {
						says := rng{lo: big.NewInt(l[0])}
						j.tally(g.Name+"'s argument, and not 0", p, says, arg(k), func() bool { return j.given(val(x), says, -1) })
					} else if ok {
						says := rng{lo: big.NewInt(l[0]), hi: big.NewInt(l[1])}
						j.tally(g.Name+"'s argument, how long", p, says, j.length(x), func() bool { return j.given(long(x), says, -1) })
					}
				}
			}
			for k, v := range s.Res {
				if says, isInt := said(j.f.Types[v]); isInt && !says.all() && j.f.Types[v] != "u64" {
					from, g, k, v := *j, g, k, v
					j.after(func() {
						from.tally("a call's result", v, says, from.gives[g][k], func() bool { return false })
					})
				}
				back := rng{}
				if p := backs(g, j.prog, j.backs)[k]; p >= 0 && p < len(s.Args) {
					back = j.length(s.Args[p])
					defer func() { j.long[v] = both(j.length(v), back) }()
				}
				if _, ok := j.f.Long[v]; ok {
					from, g, k, v := *j, g, k, v
					from.rel = nil
					j.after(func() { from.asksLong("a call's result, how long", v, v, both(from.gives[g][k], back)) })
				}
			}
		}
		if j.prog[s.Name] != nil {
			return
		}
		// A CELL A KEPT FUNCTION HOLDS is written by `n~k~set`, which gives back what it is given, and read by `n~k~get`, which gives what some `set` of it was given: no other statement
		// writes it. So a read is asked when every write of the program is known, as a call's result is. PlantCellFirstWrite.
		if cell, ok := strings.CutSuffix(s.Name, "~set"); ok && strings.Contains(cell, "~slot") && len(s.Args) == 1 && len(s.Res) <= 1 {
			if was, ok := j.kept[cell]; !j.silent && (!ok || !PlantCellFirstWrite) {
				j.kept[cell] = arg(0)
				if ok {
					j.kept[cell] = hull(was, arg(0))
				}
			}
			for _, v := range s.Res {
				j.asks(what, v, arg(0))
			}
			return
		}
		if cell, ok := strings.CutSuffix(s.Name, "~get"); ok && strings.Contains(cell, "~slot") && len(s.Res) == 1 {
			if says, isInt := said(j.f.Types[s.Res[0]]); isInt && !says.all() {
				from, v := *j, s.Res[0]
				j.after(func() {
					has, ok := from.kept[cell]
					if !ok {
						has = rng{} // written by nothing here
					}
					from.tally("a kept cell", v, says, has, func() bool { return false })
				})
			}
			return
		}
		of := j.calls(s.Name)
		for k, v := range s.Res {
			has := rng{}
			if of.IsArg && k == 0 && of.Arg < len(s.Args) {
				has = arg(of.Arg)
			} else if k < len(of.Results) {
				has = j.held(of.Results[k])
			}
			j.asks(what, v, has)
		}
	default:
		for _, v := range s.Res {
			j.asks(what, v, rng{})
		}
	}
}

func element(ty string) string {
	for _, p := range []string{"array ", "buffer ", "segment "} {
		if len(ty) > len(p) && ty[:len(p)] == p {
			return ty[len(p):]
		}
	}
	return ""
}

// hull is the least range over two.
func hull(a, b rng) rng {
	if a.none {
		return b
	}
	if b.none {
		return a
	}
	out := rng{}
	if a.lo != nil && b.lo != nil {
		if out.lo = a.lo; b.lo.Cmp(a.lo) < 0 {
			out.lo = b.lo
		}
	}
	if a.hi != nil && b.hi != nil {
		if out.hi = a.hi; b.hi.Cmp(a.hi) > 0 {
			out.hi = b.hi
		}
	}
	return out
}

// Call is what a target declares of an operation: its results' sets, or that its value is one of its arguments, as a store's is.
type Call struct {
	// As is the language's operation the target says it realizes, as `realize` names it
	As      string
	Results []string
	IsArg   bool
	Arg     int
}

// Host is what a target says of itself.
type Host struct {
	MaxLen   int64    // the longest table it holds
	Lo, Hi   *big.Int // its word
	Unsigned bool     // it has the unsigned word of the same width too
	Wrap     int      // the bits of the residues its operations leave
	Call     func(name string) Call
	Part     func(f *ir.Func, s *ir.Stmt) string // the type of the part of a struct that s reads
	Fn       func(claim string) []string         // the sets of what the host gives a function of the program's, by its type
}

// PlantHeaderUnread gives a function the host calls no set for its parameters, as before (TestAFunctionsParametersAreItsHeaders).
var PlantHeaderUnread bool

// held is what a place of type ty holds: of an integer it says no range of, what fits the host's word.
func (j *reader) held(ty string) rng {
	r, _ := said(ty)
	if ty == "int" {
		r = j.host.Word()
	}
	return r
}

// residue is what is in the window and differs from one of r by a number of windows: all of it where r is of more than one.
func residue(r, window rng) rng {
	if !r.finite() || !window.finite() {
		return window
	}
	size := new(big.Int).Add(new(big.Int).Sub(window.hi, window.lo), one)
	at := func(n *big.Int) *big.Int { return new(big.Int).Div(new(big.Int).Sub(n, window.lo), size) }
	k := at(r.lo)
	if k.Cmp(at(r.hi)) != 0 {
		return window
	}
	by := point(k.Mul(k, size).Neg(k))
	return add(r, by)
}

// Word is the range of the host's word.
func (h Host) Word() rng { return rng{lo: h.Lo, hi: h.Hi} }

// calls is what is said of an operation called: the program's own by its results.
func (j *reader) calls(name string) Call {
	if f := j.prog[name]; f != nil {
		return Call{Results: f.Results}
	}
	return j.host.Call(name)
}

// Read judges a program of IR_P for a host.
func Read(p *ir.Program, host Host) Report {
	var out Report
	prog, gives := map[string]*ir.Func{}, map[*ir.Func][]rng{}
	for _, f := range p.Funcs {
		prog[f.Name] = f
		for range f.Results {
			gives[f] = append(gives[f], rng{none: true})
		}
	}
	kept, handed := map[string]rng{}, map[*ir.Func][]int{}
	var last []func() // what a call's result is said to be, asked when every function is read
	for _, f := range p.Funcs {
		j := &reader{f: f, own: map[ir.V]rng{}, long: map[ir.V]rng{}, each: map[ir.V]rng{}, now: map[ir.V]rng{}, mute: map[ir.V]bool{}, def: map[ir.V]*ir.Stmt{}, name: map[ir.V]ir.V{}, may: map[ir.V]truth{}, ways: map[*ir.Stmt][]way{}, start: map[*ir.Stmt]int{}, out: &out,
			host: host, where: fromOf(f), prog: prog, backs: handed, gives: gives, kept: kept, after: func(f func()) { last = append(last, f) }}
		j.within(func(xs []ir.V) { // what the function gives
			for k, x := range xs {
				if k < len(f.Results) {
					if j.isInt(x) {
						gives[f][k] = hull(gives[f][k], j.at(x))
					} else {
						gives[f][k] = hull(gives[f][k], j.length(x))
					}
					if says, isInt := said(f.Results[k]); isInt && !says.all() {
						j.tally("what the function gives", x, says, j.at(x), func() bool { return j.given(val(x), says, -1) })
					}
				}
			}
		}, func() { j.region(f.Body, nil) })
	}
	for _, ask := range last {
		ask()
	}
	return out
}

func (o Owed) String() string {
	return fmt.Sprintf("%s: %%%d, %s, says %s and has %s", o.Func, o.V, o.What, o.Says, o.Has)
}

// PlantApartBeforeRelated judges a range apart wrong before the relations are asked, as before (TestAFlowNoRunTakesIsNoDenial).
var PlantApartBeforeRelated bool

// PlantCellFirstWrite takes a kept cell for what it is first given (TestAKeptCellIsWhatItIsGiven).
var PlantCellFirstWrite bool

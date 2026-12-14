// Package judge reads an IR_P text and believes nothing that made it (carried-research §3, step 6). The text says each integer's range. Each statement is read once, with the ranges of its operands as the text says them, and of a range that is narrower than what the statement gives, the judge has no reason: it is OWED one.
// A loop's variables are what the text says at its head, asked of what comes in and what goes round, so there is no fixed point to find, which is what makes this small.
//
// It shares the reader of the text with the passes and nothing else: not their arithmetic, their target's rules of ranges or their facts. What it says is justified is so if this file is right.
package judge

import (
	"fmt"
	"math/big"

	"oroboros/core"
	"oroboros/ir"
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
	// Assumed is how many assumptions it makes, which are believed
	Assumed int
	Owed    []Owed
	Wrong   []Owed // those that no number of what their statement gives is in
}

type reader struct {
	f    *ir.Func
	call func(name string) Call
	// the program's functions, what each is found to give of its results' lengths, the regions a function ends in, and what is asked when all are read
	prog  map[string]*ir.Func
	gives map[*ir.Func][]rng
	ends  map[*ir.Region]bool
	after func(func())
	own   map[ir.V]rng      // what a statement gives of an `int` the text says no more of
	now   map[ir.V]rng      // what is assumed of a value, where the reading is
	def   map[ir.V]*ir.Stmt // what makes a value
	long  map[ir.V]rng      // a table's length, where a statement gives it
	may   map[ir.V]truth    // which of the two a truth value may be, where it is not both
	max   *big.Int          // the longest table there is
	out   *Report
}

func (j *reader) at(v ir.V) rng {
	r, _ := said(j.f.Types[v])
	if r.all() {
		if o, ok := j.own[v]; ok {
			r = o
		}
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
	if rel, is := rels[s.Op]; is {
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
func (j *reader) asks(what string, v ir.V, has rng) { j.ask(what, v, has, false) }

func (j *reader) ask(what string, v ir.V, has rng, meets bool) {
	says, isInt := said(j.f.Types[v])
	if !isInt {
		return
	}
	if says.all() { // one that is made in one place is what it is made as; where ways meet, the text not saying, it is any
		if !meets {
			j.own[v] = has
		}
		return
	}
	j.tally(what, v, says, has)
}

func (j *reader) tally(what string, v ir.V, says, has rng) {
	j.out.Said++
	o := Owed{j.f.Name, what, v, says.String(), has.String()}
	switch {
	case has.in(says):
		j.out.By++
	case has.apart(says) && !has.none:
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
	}
	return true
}

// length is a table's: what the text says where ways meet, what its statement gives where one makes it, and any there is.
func (j *reader) length(v ir.V) rng {
	if l, ok := j.long[v]; ok {
		return l
	}
	if l, ok := j.f.Long[v]; ok {
		return rng{lo: big.NewInt(l[0]), hi: big.NewInt(l[1])}
	}
	return rng{lo: new(big.Int), hi: j.max}
}

// asksLong asks the length the text says of table v of one it comes from.
func (j *reader) asksLong(what string, v ir.V, has rng) {
	l, ok := j.f.Long[v]
	if !ok {
		return
	}
	j.tally(what, v, rng{lo: big.NewInt(l[0]), hi: big.NewInt(l[1])}, has)
}

// flows asks of v what the text says it is, as it comes from x: an integer its range, a table its length.
func (j *reader) flows(what string, v, x ir.V) {
	j.ask(what, v, j.at(x), true)
	j.asksLong(what+", how long", v, j.length(x))
}

// region reads r, inside loop s.
func (j *reader) region(r *ir.Region, s *ir.Stmt) {
	for _, p := range r.Pis {
		if _, isInt := said(j.f.Types[p.V]); isInt && !p.Len {
			j.asks("a name under its test", p.V, under(j.at(p.Of), p.Rel, j.at(p.Other)))
		} else if p.Len {
			j.long[p.V] = under(j.length(p.Of), p.Rel, j.at(p.Other))
		}
	}
	var undo []func()
	defer func() {
		for i := len(undo) - 1; i >= 0; i-- {
			undo[i]()
		}
	}()
	for i := range r.Stmts {
		st := &r.Stmts[i]
		for _, v := range st.Res {
			j.def[v] = st
		}
		if st.Op == ir.OAssume {
			j.out.Assumed++
			j.assume(st.Args[0], &undo)
			continue
		}
		j.stmt(st, s)
	}
	switch r.T {
	case ir.TYield:
		if s == nil && j.ends[r] {
			g := j.gives[j.f]
			for k, x := range r.Args {
				if k < len(g) {
					g[k] = hull(g[k], j.length(x))
				}
			}
		}
	case ir.TBranch:
		for k, arm := range []*ir.Region{r.Then, r.Else} {
			if j.comes(arm, r.Cond, k == 0) {
				j.region(arm, s)
			}
		}
	case ir.TContinue:
		for k, x := range r.Args {
			j.flows("a loop's variable, going round", s.Sub[0].Params[k], x)
		}
	case ir.TBreak:
		for k, x := range r.Args {
			if k < len(s.Res) {
				j.flows("a loop's result", s.Res[k], x)
			}
		}
	}
}

func (j *reader) stmt(s, loop *ir.Stmt) {
	arg := func(k int) rng { return j.at(s.Args[k]) }
	switch s.Op {
	case ir.OLoop:
		for k, p := range s.Sub[0].Params {
			j.flows("a loop's variable, coming in", p, s.Args[k])
		}
		j.region(s.Sub[0], s)
		return
	case ir.OIf:
		some := make([]truth, len(s.Res))
		for k, r := range s.Sub {
			if !j.comes(r, s.Args[0], k == 0) {
				continue // no run takes it, and what it says is of nothing
			}
			j.region(r, loop)
			if r.T == ir.TYield {
				for k, x := range r.Args {
					if k < len(s.Res) {
						j.flows("a choice's result", s.Res[k], x)
						some[k] |= j.maybe(x)
					}
				}
			}
		}
		for k, v := range s.Res {
			if j.f.Types[v] == "bool" {
				j.may[v] = some[k]
			}
		}
		return
	}
	for _, r := range s.Sub {
		j.region(r, loop)
	}
	what := s.Op.String()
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
	case ir.OAdd, ir.OSub, ir.OMul, ir.ODiv, ir.ORem, ir.OMod, ir.OAnd, ir.OOr, ir.OXor, ir.OShl, ir.OShr:
		j.asks(what, s.Res[0], gives(s.Op, arg(0), arg(1)))
	case ir.ONeg, ir.ONot:
		j.asks(what, s.Res[0], gives(s.Op, arg(0), rng{}))
	case ir.OIndex:
		e, _ := said(element(j.f.Types[s.Args[0]]))
		j.asks(what, s.Res[0], e)
	case ir.OCellGet: // what a cell holds is of its type
		e, _ := said(core.CellElem(j.f.Types[s.Args[0]]))
		j.asks(what, s.Res[0], e)
	case ir.OLen:
		j.asks(what, s.Res[0], j.length(s.Args[0]))
	case ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe:
		_, x := said(j.f.Types[s.Args[0]])
		_, y := said(j.f.Types[s.Args[1]])
		if x && y {
			m := truth(0)
			for k, rel := range rels[s.Op] {
				if !under(arg(0), rel, arg(1)).none {
					m |= isTrue << k
				}
			}
			j.may[s.Res[0]] = m
		}
	case ir.ONew, ir.OTabulate:
		j.long[s.Res[0]] = arg(0)
	case ir.OArray:
		j.long[s.Res[0]] = point(big.NewInt(int64(len(s.Args))))
	case ir.OSet, ir.OFreeze:
		j.long[s.Res[0]] = j.length(s.Args[0])
	case ir.ORestrict:
		if len(s.Args) == 3 {
			j.long[s.Res[0]] = both(add(arg(2), neg(arg(1))), rng{lo: new(big.Int)})
		}
	case ir.OGlobal:
		if xs, ok := ir.GlobalInts(s); ok {
			j.long[s.Res[0]] = point(big.NewInt(int64(len(xs))))
		}
	case ir.OThe:
		j.asks(what, s.Res[0], arg(0))
	case ir.OCall:
		if g := j.prog[s.Name]; g != nil { // the program's own: its parameters are what it says of them where it is called
			for k, p := range g.Params {
				if k < len(s.Args) {
					to := &reader{f: g, out: j.out}
					if says, isInt := said(g.Types[p]); isInt && !says.all() {
						to.tally("an argument", p, says, arg(k))
					}
					to.asksLong("an argument, how long", p, j.length(s.Args[k]))
				}
			}
			for k, v := range s.Res {
				if _, ok := j.f.Long[v]; ok {
					from, g, k, v := *j, g, k, v
					j.after(func() { from.asksLong("a call's result, how long", v, from.gives[g][k]) })
				}
			}
		}
		of := j.call(s.Name)
		for k, v := range s.Res {
			has := rng{}
			if of.IsArg && k == 0 && of.Arg < len(s.Args) {
				has = arg(of.Arg)
			} else if k < len(of.Results) {
				has, _ = said(of.Results[k])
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
	Results []string
	IsArg   bool
	Arg     int
}

// Read judges a program of IR_P. maxLen is the longest table its target holds, and call what it declares of each host operation.
func Read(p *ir.Program, maxLen int64, call func(name string) Call) Report {
	var out Report
	prog, gives := map[string]*ir.Func{}, map[*ir.Func][]rng{}
	for _, f := range p.Funcs {
		prog[f.Name] = f
		for range f.Results {
			gives[f] = append(gives[f], rng{none: true})
		}
	}
	var last []func() // what a call's result is said to be, asked when every function is read
	for _, f := range p.Funcs {
		ends := map[*ir.Region]bool{}
		var end func(r *ir.Region)
		end = func(r *ir.Region) {
			if r != nil {
				ends[r] = true
				end(r.Then)
				end(r.Else)
			}
		}
		end(f.Body)
		j := &reader{f: f, own: map[ir.V]rng{}, long: map[ir.V]rng{}, now: map[ir.V]rng{}, def: map[ir.V]*ir.Stmt{}, may: map[ir.V]truth{}, max: big.NewInt(maxLen), out: &out,
			prog: prog, gives: gives, ends: ends, after: func(f func()) { last = append(last, f) }, call: func(name string) Call {
				if f := prog[name]; f != nil {
					return Call{Results: f.Results}
				}
				return call(name)
			}}
		j.region(f.Body, nil)
	}
	for _, ask := range last {
		ask()
	}
	return out
}

func (o Owed) String() string {
	return fmt.Sprintf("%s: %%%d, %s, says %s and has %s", o.Func, o.V, o.What, o.Says, o.Has)
}

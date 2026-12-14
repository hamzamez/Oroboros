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
	if lo, hi, ok := core.IntRangeBig(ty); ok {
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
	Said  int // the ranges it says
	By    int // those their own statement gives
	Owed  []Owed
	Wrong []Owed // those that no number of what their statement gives is in
}

type reader struct {
	f    *ir.Func
	call func(name string) Call
	own  map[ir.V]rng   // what a statement gives of an `int` the text says no more of
	long map[ir.V]rng   // a table's length, where a statement gives it
	may  map[ir.V]truth // which of the two a truth value may be, where it is not both
	max  *big.Int       // the longest table there is
	out  *Report
}

func (j *reader) at(v ir.V) rng {
	r, _ := said(j.f.Types[v])
	if r.all() {
		if o, ok := j.own[v]; ok {
			return o
		}
	}
	return r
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

func (j *reader) length(v ir.V) rng {
	if l, ok := j.long[v]; ok {
		return l
	}
	return rng{lo: new(big.Int), hi: j.max}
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
	for i := range r.Stmts {
		j.stmt(&r.Stmts[i], s)
	}
	switch r.T {
	case ir.TBranch:
		for k, arm := range []*ir.Region{r.Then, r.Else} {
			if j.comes(arm, r.Cond, k == 0) {
				j.region(arm, s)
			}
		}
	case ir.TContinue:
		for k, x := range r.Args {
			j.ask("a loop's variable, going round", s.Sub[0].Params[k], j.at(x), true)
		}
	case ir.TBreak:
		for k, x := range r.Args {
			if k < len(s.Res) {
				j.ask("a loop's result", s.Res[k], j.at(x), true)
			}
		}
	}
}

func (j *reader) stmt(s, loop *ir.Stmt) {
	arg := func(k int) rng { return j.at(s.Args[k]) }
	switch s.Op {
	case ir.OLoop:
		for k, p := range s.Sub[0].Params {
			j.ask("a loop's variable, coming in", p, arg(k), true)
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
						j.ask("a choice's result", s.Res[k], j.at(x), true)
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
	case ir.OSet:
		j.long[s.Res[0]] = j.length(s.Args[0])
	case ir.OThe:
		j.asks(what, s.Res[0], arg(0))
	case ir.OCall:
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

// Call is what a target declares of an operation: its results' sets, or that its value is one of its arguments, as a store's is.
type Call struct {
	Results []string
	IsArg   bool
	Arg     int
}

// Read judges a program of IR_P. maxLen is the longest table its target holds, and call what it declares of each host operation.
func Read(p *ir.Program, maxLen int64, call func(name string) Call) Report {
	var out Report
	own := map[string][]string{}
	for _, f := range p.Funcs {
		own[f.Name] = f.Results
	}
	for _, f := range p.Funcs {
		j := &reader{f: f, own: map[ir.V]rng{}, long: map[ir.V]rng{}, may: map[ir.V]truth{}, max: big.NewInt(maxLen), out: &out, call: func(name string) Call {
			if r, ok := own[name]; ok {
				return Call{Results: r}
			}
			return call(name)
		}}
		j.region(f.Body, nil)
	}
	return out
}

func (o Owed) String() string {
	return fmt.Sprintf("%s: %%%d, %s, says %s and has %s", o.Func, o.V, o.What, o.Says, o.Has)
}

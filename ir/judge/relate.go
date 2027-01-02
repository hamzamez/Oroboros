package judge

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

// WHAT TWO VALUES ARE TO EACH OTHER. A range its own statement does not give may be so by what the text says of the values together: a sum of two, one below what is left of the other. Each statement that is linear is an equation of ℤ, each test an inequality where it has come out, and whether a value may be outside what is said of it is then a question of
// linear integers, which the Omega test answers (`presburger`, Pugh 1991). Nothing is guessed and nothing is searched for: what is not in the text's own statements above the place is not used.

// lin is a sum of variables and a number: a value is `v`, a table's length `n` and its value.
type lin = presburger.Lin

func val(v ir.V) lin  { return presburger.Var("v" + strconv.Itoa(int(v))) }
func long(v ir.V) lin { return presburger.Var("n" + strconv.Itoa(int(v))) }
func num(n *big.Int) lin {
	return presburger.ConstBig(n)
}

// relation is one line of what is known: t ≥ 0, or t = 0; or that one of several ways was taken, each with what it says.
type relation struct {
	t    lin
	eq   bool
	ways [][]relation
	of   []string // what a choice of ways is of: the names it is asked for
}

// way is one end of a choice or a loop: what was known there, and what it gave.
type way struct {
	known []relation
	gave  []ir.V
	is    []rng   // each, an integer's range or a table's length
	holds []rng   // what each holds, if a table of integers
	truth []truth // what each, if a truth value, may be
}

// ended keeps how s came to an end, the reading being at the yield or the break: what is known since start, and that s's results are xs.
func (j *reader) ended(s *ir.Stmt, start int, xs []ir.V) {
	w := way{known: append([]relation(nil), j.rel[start:]...), gave: xs}
	for k, x := range xs {
		w.truth = append(w.truth, j.maybe(x))
		e, _ := j.elems(x)
		w.holds = append(w.holds, e)
		if isTable(j.f.Types[x]) {
			w.is = append(w.is, j.length(x))
		} else {
			w.is = append(w.is, j.at(x))
		}
		if k < len(s.Res) {
			if j.isInt(s.Res[k]) && j.isInt(x) {
				w.known = append(w.known, relation{t: val(s.Res[k]).Add(val(x), -1), eq: true})
			} else if isTable(j.f.Types[x]) {
				w.known = append(w.known, relation{t: long(s.Res[k]).Add(long(x), -1), eq: true})
			}
		}
	}
	j.ways[s] = append(j.ways[s], w)
}

func isTable(ty string) bool { return element(ty) != "" }

// joined takes what is known after s: what its one way says, or that one of them was taken.
func (j *reader) joined(s *ir.Stmt) {
	var of []string
	for k, v := range s.Res {
		is := rng{none: true} // the least range over the ways
		for _, w := range j.ways[s] {
			if k < len(w.is) {
				is = hull(is, w.is[k])
			}
		}
		if j.isInt(v) {
			of, j.own[v] = append(of, "v"+strconv.Itoa(int(v))), is
		} else if isTable(j.f.Types[v]) {
			of, j.long[v] = append(of, "n"+strconv.Itoa(int(v))), is
			holds := rng{none: true}
			for _, w := range j.ways[s] {
				if k < len(w.holds) {
					holds = hull(holds, w.holds[k])
				}
			}
			j.each[v] = holds
		}
	}
	var ways [][]relation
	for _, w := range j.ways[s] {
		ways = append(ways, w.known)
	}
	j.rel = append(j.rel, oneOf(ways, of)...)
}

// oneOf is that one of the ways holds. Of none, nothing runs on from here.
func oneOf(ways [][]relation, of []string) []relation {
	switch {
	case len(ways) == 0:
		return []relation{{t: presburger.Const(-1)}}
	case len(ways) == 1:
		return ways[0]
	case len(of) == 0:
		return nil
	}
	return []relation{{ways: ways, of: of}}
}

// when is what is known where truth value c is holds: its comparison's, or, of a choice's result, what is known where the choice gave it.
func (j *reader) when(c ir.V, holds bool) []relation {
	s := j.def[c]
	if s == nil {
		return nil
	}
	if rel, is := rels[j.opOf(s)]; is && j.isInt(s.Args[0]) && j.isInt(s.Args[1]) {
		k := 0
		if !holds {
			k = 1
		}
		return compared(val(s.Args[0]), rel[k], val(s.Args[1]))
	}
	if s.Op != ir.OIf && s.Op != ir.OLoop {
		return nil
	}
	at := -1
	for k, v := range s.Res {
		if v == c {
			at = k
		}
	}
	var ways [][]relation
	names := map[string]bool{}
	for _, w := range j.ways[s] {
		if at >= len(w.gave) || w.truth[at] != 0 && w.truth[at]&map[bool]truth{true: isTrue, false: isFalse}[holds] == 0 {
			continue
		}
		rs := append(append([]relation(nil), w.known...), j.when(w.gave[at], holds)...)
		for _, r := range rs {
			for _, xc := range r.t.Terms() {
				x := xc.X
				names[x] = true
			}
		}
		ways = append(ways, rs)
	}
	var of []string
	for x := range names {
		of = append(of, x)
	}
	return oneOf(ways, of)
}

func (j *reader) same(a, b lin)    { j.rel = append(j.rel, relation{t: a.Add(b, -1), eq: true}) }
func (j *reader) atLeast(a, b lin) { j.rel = append(j.rel, relation{t: a.Add(b, -1)}) }

// compared is `a rel b` as a line.
func compared(a lin, rel string, b lin) []relation {
	up := func(x lin) lin { return x.Add(presburger.Const(1), 1) }
	switch rel {
	case "lt":
		return []relation{{t: b.Add(up(a), -1)}}
	case "le":
		return []relation{{t: b.Add(a, -1)}}
	case "gt":
		return []relation{{t: a.Add(up(b), -1)}}
	case "ge":
		return []relation{{t: a.Add(b, -1)}}
	case "eq":
		return []relation{{t: a.Add(b, -1), eq: true}}
	}
	return nil
}

// holds takes `a rel b` as known from here to the region's end.
func (j *reader) holds(a lin, rel string, b lin) { j.rel = append(j.rel, compared(a, rel, b)...) }

// isInt is whether the text says v is an integer.
func (j *reader) isInt(v ir.V) bool { _, is := said(j.f.Types[v]); return is }

// quiet is whether a run comes past s whatever its values are: nothing of it is done, and nothing of it may not end.
func quiet(s *ir.Stmt) bool {
	switch s.Op {
	case ir.OConst, ir.OLen, ir.OAssume, ir.OGlobal, ir.OThe, ir.OFreeze:
		return true
	case ir.OIndex: // its index is proven one of the table's, or it is one that asks and may end the run
		return s.Mode != ir.MTrap
	case ir.OIf:
		for _, r := range s.Sub {
			if r.T != ir.TYield {
				return false
			}
			for i := range r.Stmts {
				if !quiet(&r.Stmts[i]) {
					return false
				}
			}
		}
		return true
	}
	return s.Op.IsCmp() || (s.Op.IsArith() || s.Op.IsBit()) && s.Mode != ir.MTrap
}

// as are the language's names for what is an operation of the integers, and those of the unsigned word, which are the same on ℤ where what they give is in it.
var as = map[string]ir.Op{"+": ir.OAdd, "-": ir.OSub, "*": ir.OMul, "/": ir.ODiv, "%": ir.ORem, "&": ir.OAnd, "|": ir.OOr, "⊕": ir.OXor, "<<": ir.OShl, ">>": ir.OShr,
	"=": ir.OEq, "!=": ir.ONe, "<": ir.OLt, "<=": ir.OLe, ">": ir.OGt, ">=": ir.OGe,
	"u64+": ir.OAdd, "u64-": ir.OSub, "u64*": ir.OMul, "u64/": ir.ODiv, "u64%": ir.ORem, "u64&": ir.OAnd, "u64|": ir.OOr, "u64^": ir.OXor, "u64<<": ir.OShl, "u64>>": ir.OShr,
	"u64=": ir.OEq, "u64<": ir.OLt, "u64<=": ir.OLe, "u64>": ir.OGt, "u64>=": ir.OGe, "u64-of": ir.OThe, "int-of-u64": ir.OThe}

// double is what the double word holds (ADR 0103).
var double = rng{lo: new(big.Int).Neg(new(big.Int).Lsh(one, 127)), hi: new(big.Int).Sub(new(big.Int).Lsh(one, 127), one)}

var unsigned = rng{lo: new(big.Int), hi: new(big.Int).SetUint64(1<<64 - 1)}

// op is the operation of ℤ that s is, with where its result is the operation's and not a residue or nothing that is known: all of ℤ where the text has it exact.
func (j *reader) op(s *ir.Stmt) (ir.Op, rng) {
	if s.Op != ir.OCall {
		switch s.Mode {
		case ir.MWrap:
			h := new(big.Int).Lsh(one, uint(j.host.Wrap-1))
			return s.Op, rng{lo: new(big.Int).Neg(h), hi: new(big.Int).Sub(h, one)}
		case ir.MWrapPair:
			return s.Op, unsigned
		}
		return s.Op, rng{}
	}
	name := j.calls(s.Name).As
	op, ok := as[name]
	if !ok || len(s.Res) != 1 {
		return ir.OCall, rng{}
	}
	for _, a := range s.Args {
		if !j.isInt(a) {
			return ir.OCall, rng{}
		}
	}
	if strings.HasPrefix(name, "u64") {
		return op, unsigned
	}
	return op, j.host.Word()
}

func (j *reader) opOf(s *ir.Stmt) ir.Op { op, _ := j.op(s); return op }

// term is what op makes of s's operands, where that is linear.
func (j *reader) term(op ir.Op, s *ir.Stmt) (lin, bool) {
	if len(s.Args) == 0 {
		return lin{}, false
	}
	for _, a := range s.Args {
		if !j.isInt(a) {
			return lin{}, false
		}
	}
	arg := func(k int) (lin, rng) { return val(s.Args[k]), j.at(s.Args[k]) }
	a, x := arg(0)
	switch op {
	case ir.OThe:
		return a, true
	case ir.ONeg:
		return a.Scale(-1), true
	}
	if len(s.Args) != 2 {
		return lin{}, false
	}
	b, y := arg(1)
	switch op {
	case ir.OAdd:
		return a.Add(b, 1), true
	case ir.OSub:
		return a.Add(b, -1), true
	case ir.OMul:
		if x.point() {
			a, y = b, x
		}
		if y.point() {
			return a.Times(presburger.ZBig(y.lo)), true
		}
	case ir.OShl:
		if y.point() && y.lo.Sign() >= 0 && y.lo.IsInt64() && y.lo.Int64() < 128 {
			return a.Times(presburger.ZBig(new(big.Int).Lsh(one, uint(y.lo.Int64())))), true
		}
	}
	return lin{}, false
}

func (r rng) point() bool { return r.finite() && r.lo.Cmp(r.hi) == 0 }

// operation is one that was read, what it is and of what, and the value it made.
type operation struct {
	of string
	v  ir.V
}

// PlantLikeOfAnyOperand takes an operation for another's where their first operands are one (TestTheTextIsAsked).
var PlantLikeOfAnyOperand bool

// alike takes s for what an earlier operation made, in a region the reading is in, where it is the same operation of the same values: a pure operation is a function, so two reads of a table at one index are one
// integer, and what a test says of the first is so of the second. Two names are of one value where one is the other under a test or a claim, or both are one number.
func (j *reader) alike(op ir.Op, s *ir.Stmt) {
	if len(s.Sub) > 0 || !(op.IsArith() || op.IsBit() || op == ir.OIndex && s.Op == ir.OIndex) {
		return
	}
	var b strings.Builder
	b.WriteString(s.Op.String() + " " + s.Name + " " + strconv.Itoa(int(s.Mode)))
	for _, a := range s.Args {
		a = j.first(a)
		if d := j.def[a]; d != nil && d.Op == ir.OConst && d.Lit != nil {
			b.WriteString(" =" + d.Lit.String())
		} else {
			b.WriteString(" " + strconv.Itoa(int(a)))
		}
		if PlantLikeOfAnyOperand {
			break
		}
	}
	for i := len(j.done) - 1; i >= 0; i-- {
		if j.done[i].of == b.String() {
			if j.done[i].v == s.Res[0] { // a region foreseen and then read: it is itself
				return
			}
			j.same(val(s.Res[0]), val(j.done[i].v))
			j.name[s.Res[0]] = j.done[i].v
			return
		}
	}
	j.done = append(j.done, operation{b.String(), s.Res[0]})
}

// first is the first name of v's value.
func (j *reader) first(v ir.V) ir.V {
	for {
		w, ok := j.name[v]
		if !ok {
			return v
		}
		v = w
	}
}

// makes takes what a statement makes of its operands, where that is linear, op being what it is on ℤ.
func (j *reader) makes(op ir.Op, s *ir.Stmt) {
	if len(s.Res) != 1 {
		return
	}
	r := s.Res[0]
	if j.isInt(r) {
		j.alike(op, s)
	}
	if s.Op == ir.OThe && s.Name == "" && len(s.Args) == 1 {
		j.name[r] = s.Args[0]
	}
	switch s.Op {
	case ir.OLen:
		j.same(val(r), long(s.Args[0]))
		return
	case ir.ONew, ir.OTabulate:
		j.same(long(r), val(s.Args[0]))
		return
	case ir.OSet, ir.OFreeze:
		j.same(long(r), long(s.Args[0]))
		return
	case ir.ORestrict:
		if len(s.Args) == 3 {
			j.same(long(r), val(s.Args[2]).Add(val(s.Args[1]), -1))
		}
		return
	}
	if !j.isInt(r) {
		return
	}
	for _, a := range s.Args {
		if !j.isInt(a) {
			return
		}
	}
	arg := func(k int) (lin, rng) { return val(s.Args[k]), j.at(s.Args[k]) }
	if t, ok := j.term(op, s); ok {
		j.same(val(r), t)
		return
	}
	switch op {
	case ir.OConst:
		if n, ok := core.EvalEndpoint(s.Lit); ok {
			j.same(val(r), num(n))
		}
	case ir.ODiv, ir.ORem, ir.OMod, ir.OShr:
		a, x := arg(0)
		b, y := arg(1)
		if !natural(x) || !natural(y) || op != ir.OShr && y.lo.Sign() == 0 {
			return
		}
		j.atLeast(a, val(r)) // neither a quotient nor what is left is above the dividend
		if op == ir.ORem || op == ir.OMod {
			j.holds(val(r), "lt", b)
		}
		if !y.point() {
			return
		}
		d := y.lo
		if op == ir.OShr {
			if !d.IsInt64() || d.Int64() > 128 {
				return
			}
			d = new(big.Int).Lsh(one, uint(d.Int64()))
		}
		q, left := val(r), a
		if op == ir.ORem || op == ir.OMod {
			q = presburger.Var("q" + strconv.Itoa(int(r)))
			j.same(a, q.Times(presburger.ZBig(d)).Add(val(r), 1))
			return
		}
		left = a.Plus(q, presburger.ZBig(new(big.Int).Neg(d))) // a - d·q, what is left
		j.atLeast(left, presburger.Const(0))
		j.holds(left, "lt", num(d))
	case ir.OAnd:
		for k := range s.Args {
			if a, x := arg(k); natural(x) {
				j.atLeast(a, val(r))
			}
		}
	}
}

// tested takes c as it came out.
func (j *reader) tested(c ir.V, holds bool) { j.rel = append(j.rel, j.when(c, holds)...) }

// most is how many lines one question may be of, and parts how many ways of choices it may be put in.
const (
	most  = 120
	parts = 48
)

// given is whether the relations leave t no value out of says. What the text says of v itself is what is asked, and is not used.
func (j *reader) given(t lin, says rng, v ir.V) bool {
	for _, side := range []struct {
		end *big.Int
		out func(end *big.Int) lin // ≥ 0 where t is outside
	}{
		{says.lo, func(n *big.Int) lin { return num(new(big.Int).Sub(n, one)).Add(t, -1) }},
		{says.hi, func(n *big.Int) lin { return t.Add(num(new(big.Int).Add(n, one)), -1) }},
	} {
		if side.end == nil {
			continue
		}
		left := parts
		if !j.denied(side.out(side.end), j.rel, v, &left) {
			return false
		}
	}
	return true
}

// denied is whether no values make t ≥ 0 where rel is known, a choice of ways taken apart where it bears on it.
func (j *reader) denied(t lin, rel []relation, v ir.V, left *int) bool {
	if *left--; *left < 0 {
		return false
	}
	near, choice := j.about(t, rel, v)
	if presburger.Satisfiable(append([]presburger.Constraint{{T: t}}, near...)) == presburger.Unsat {
		return true
	}
	if choice < 0 {
		return false
	}
	ways := rel[choice].ways
	without := append(append([]relation(nil), rel[:choice]...), rel[choice+1:]...)
	for _, w := range ways {
		if !j.denied(t, append(without[:len(without):len(without)], w...), v, left) {
			return false
		}
	}
	return true
}

// about is the relations that bear on t, the nearest first, with the ranges the text says of what they are of; and the nearest choice among them, or -1.
func (j *reader) about(t lin, rel []relation, asked ir.V) (out []presburger.Constraint, choice int) {
	choice = -1
	seen, used := map[string]bool{}, make([]bool, len(rel))
	var todo []string
	meet := func(l lin) {
		for _, xc := range l.Terms() {
			x := xc.X
			if !seen[x] {
				seen[x] = true
				todo = append(todo, x)
			}
		}
	}
	meet(t)
	for _, x := range j.seed {
		if !seen[x] {
			seen[x] = true
			todo = append(todo, x)
		}
	}
	for len(todo) > 0 && len(out) < most {
		x := todo[0]
		todo = todo[1:]
		n, _ := strconv.Atoi(x[1:])
		r := rng{}
		switch {
		case x[0] == 'q':
			r.lo = new(big.Int)
		case ir.V(n) == asked: // a length is none below 0, whatever is said of it
			if x[0] == 'n' {
				r.lo = new(big.Int)
			}
		case x[0] == 'n':
			r = j.length(ir.V(n))
		default:
			r = j.at(ir.V(n))
		}
		if r.lo != nil {
			l := presburger.Var(x).Add(num(r.lo), -1)
			out = append(out, presburger.Constraint{T: l})
		}
		if r.hi != nil {
			l := num(r.hi).Add(presburger.Var(x), -1)
			out = append(out, presburger.Constraint{T: l})
		}
		for i := len(rel) - 1; i >= 0; i-- {
			if used[i] {
				continue
			}
			if rel[i].ways != nil {
				for _, y := range rel[i].of {
					if y == x && choice < 0 {
						choice = i
					}
				}
				continue
			}
			if _, has := rel[i].t.Has(x); has {
				used[i] = true
				out = append(out, presburger.Constraint{T: rel[i].t, Eq: rel[i].eq})
				meet(rel[i].t)
			}
		}
	}
	return out, choice
}

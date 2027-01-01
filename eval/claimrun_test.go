package eval_test

import (
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// WHAT IS PROVEN IS TRUE: every function is run on values of its sets, and every claim the prover proved is evaluated where the run
// reaches it. The run is over ℤ, the claim's quantifiers by enumeration, and neither knows the prover.

type rtab struct {
	els []any
	of  []*rtab // the tables of the answer it was made up in, of a function of the program's
}

type stuck struct{ why string }

type falseClaim struct{ what string }

// rcell is a cell's region, its leaves; rfn a function given to a host.
type rcell struct{ leaves []any }

type rfn struct {
	body  *ir.Region
	env   renv
	state []any // what is threaded through its calls: a buffer lent to the call
}

type runner struct {
	deep  int             // the specs being computed
	said  map[ir.V]string // what the caller reads each answer of a program's function as (host)
	kept  bool            // a kept definition's value was made up, or a host's that promises something of it: a theorem may rest on what the made-up value breaks
	tg    *emit.Target
	rnd   *rand.Rand
	f     *ir.Func
	steps int
	seen  int
	pures map[string][]any // what a pure host's function answered, by its arguments
	laid  map[string]int   // how long the tables are that a kept function holds, each as it was laid down
}

type renv map[ir.V]any

func (r *runner) stop(why string) { panic(stuck{why}) }

func (r *runner) tick() {
	if r.steps++; r.steps > 60000 {
		r.stop("steps")
	}
}

func num(r *runner, v any) *big.Int {
	n, ok := v.(*big.Int)
	if !ok {
		r.stop(fmt.Sprintf("a number is %T", v))
	}
	return n
}

func (r *runner) at(v any, i *big.Int) any {
	t, ok := v.(*rtab)
	if !ok {
		r.stop(fmt.Sprintf("a table is %T", v))
	}
	if i.Sign() < 0 || !i.IsInt64() || i.Int64() >= int64(len(t.els)) {
		for _, u := range t.of {
			if i.Sign() >= 0 && i.IsInt64() && i.Int64() < int64(len(u.els)) {
				r.stop("a table's columns made up apart")
			}
		}
		panic(falseClaim{fmt.Sprintf("an index %v of a table of %d", i, len(t.els))})
	}
	return t.els[i.Int64()]
}

// region runs r and gives how it ends and with what.
func (r *runner) region(q *ir.Region, e renv) (ir.Term, []any) {
	for {
		for _, p := range q.Pis {
			e[p.V] = e[p.Of]
		}
		for i := range q.Stmts {
			r.stmt(&q.Stmts[i], e)
		}
		if q.T == ir.TBranch {
			if e[q.Cond].(bool) {
				q = q.Then
			} else {
				q = q.Else
			}
			continue
		}
		var out []any
		for _, a := range q.Args {
			out = append(out, e[a])
		}
		return q.T, out
	}
}

func (r *runner) stmt(s *ir.Stmt, e renv) {
	r.tick()
	arg := func(k int) any { return e[s.Args[k]] }
	n := func(k int) *big.Int { return num(r, arg(k)) }
	set := func(v any) { e[s.Res[0]] = v }
	z := new(big.Int)
	switch s.Op {
	case ir.OConst:
		switch s.Lit.Kind {
		case core.KInt:
			set(big.NewInt(s.Lit.Int))
		case core.KBool:
			set(s.Lit.IsTrue())
		case core.KStr:
			set(s.Lit.Str)
		default:
			if b, ok := core.EvalEndpoint(s.Lit); ok {
				set(b)
			} else {
				r.stop("a literal")
			}
		}
	case ir.OAdd:
		set(z.Add(n(0), n(1)))
	case ir.OSub:
		set(z.Sub(n(0), n(1)))
	case ir.OMul:
		set(z.Mul(n(0), n(1)))
	case ir.ONeg:
		set(z.Neg(n(0)))
	case ir.ODiv, ir.ORem, ir.OMod:
		if n(1).Sign() == 0 {
			panic(falseClaim{"a division by 0"})
		}
		switch s.Op {
		case ir.ODiv:
			set(z.Quo(n(0), n(1)))
		case ir.ORem:
			set(z.Rem(n(0), n(1)))
		default:
			set(z.Mod(n(0), new(big.Int).Abs(n(1))))
		}
	case ir.OAnd:
		set(z.And(n(0), n(1)))
	case ir.OOr:
		set(z.Or(n(0), n(1)))
	case ir.OXor:
		set(z.Xor(n(0), n(1)))
	case ir.ONot:
		set(z.Not(n(0)))
	case ir.OShl, ir.OShr:
		if !n(1).IsInt64() || n(1).Sign() < 0 || n(1).Int64() > 4096 {
			r.stop("a shift")
		}
		if s.Op == ir.OShl {
			set(z.Lsh(n(0), uint(n(1).Int64())))
		} else {
			set(z.Rsh(n(0), uint(n(1).Int64())))
		}
	case ir.OEq, ir.ONe, ir.OLt, ir.OLe, ir.OGt, ir.OGe:
		set(r.compare(ir.Rel(s.Op), arg(0), arg(1)))
	case ir.OThe, ir.OFreeze:
		if s.Name == ir.AfterName { // what a host wrote over it is anything, that the host's word is true of
			set(r.any(arg(0)))
			return
		}
		set(arg(0))
	case ir.OCellRef:
		c := &rcell{}
		for k := range s.Args {
			c.leaves = append(c.leaves, arg(k))
		}
		set(c)
	case ir.OCellFresh:
		ty := s.Type
		if _, rec, ok := r.tg.CStruct(ty); ok {
			ty = rec
		}
		c := &rcell{}
		for _, t := range leafTypes(ty) {
			v, ok := value(r.rnd, t)
			if !ok {
				v = token{}
			}
			c.leaves = append(c.leaves, v)
		}
		set(c)
	case ir.OCellGet:
		c, ok := arg(0).(*rcell)
		k := 0
		if s.Lit != nil {
			k = int(s.Lit.Int)
		}
		if !ok || k >= len(c.leaves) {
			r.stop("a cell")
		}
		set(c.leaves[k])
	case ir.OCellSet:
		c, ok := arg(0).(*rcell)
		if !ok {
			r.stop("a cell")
		}
		k := 0
		if s.Lit != nil {
			k = int(s.Lit.Int)
		}
		if k >= len(c.leaves) {
			r.stop("a cell")
		}
		c.leaves[k] = arg(1)
	case ir.OFn:
		f := &rfn{body: s.Sub[0], env: e}
		for k := range s.Args {
			f.state = append(f.state, arg(k))
		}
		set(f)
	case ir.OZero:
		if strings.HasPrefix(r.f.Types[s.Res[0]], "int") {
			set(new(big.Int))
		} else {
			set(&rtab{})
		}
	case ir.OLen:
		switch t := arg(0).(type) {
		case *rtab:
			set(big.NewInt(int64(len(t.els))))
		default:
			r.stop("a length")
		}
	case ir.OArray:
		t := &rtab{}
		for k := range s.Args {
			t.els = append(t.els, arg(k))
		}
		set(t)
	case ir.ONew:
		if n(0).Sign() < 0 || !n(0).IsInt64() || n(0).Int64() > 5000 {
			r.stop("a size")
		}
		t := &rtab{els: make([]any, n(0).Int64())}
		for k := range t.els {
			if strings.HasSuffix(r.f.Types[s.Res[0]], "bool") {
				t.els[k] = false
			} else {
				t.els[k] = new(big.Int)
			}
		}
		set(t)
	case ir.OIndex:
		set(r.at(arg(0), n(1)))
	case ir.OSet:
		t, ok := arg(0).(*rtab)
		if !ok {
			r.stop("a store")
		}
		r.at(t, n(1))
		c := &rtab{els: append([]any(nil), t.els...)}
		c.els[n(1).Int64()] = arg(2)
		r.steps += len(c.els) / 20
		set(c)
	case ir.OTabulate:
		if n(0).Sign() < 0 || !n(0).IsInt64() || n(0).Int64() > 5000 {
			r.stop("a size")
		}
		t := &rtab{}
		for k := int64(0); k < n(0).Int64(); k++ {
			e[s.Sub[0].Params[0]] = big.NewInt(k)
			_, v := r.region(s.Sub[0], e)
			if len(v) != 1 {
				r.stop("a rule")
			}
			t.els = append(t.els, v[0])
		}
		set(t)
	case ir.OIf:
		sub := s.Sub[1]
		if arg(0).(bool) {
			sub = s.Sub[0]
		}
		t, v := r.region(sub, e)
		if t != ir.TYield {
			r.stop("a crash")
		}
		for k := range s.Res {
			e[s.Res[k]] = v[k]
		}
	case ir.OLoop:
		vs := make([]any, len(s.Args))
		for k := range vs {
			vs[k] = arg(k)
		}
		for {
			r.tick()
			for k, p := range s.Sub[0].Params {
				e[p] = vs[k]
			}
			t, v := r.region(s.Sub[0], e)
			if t == ir.TContinue {
				vs = v
				continue
			}
			if t != ir.TBreak {
				r.stop("a crash")
			}
			for k := range s.Res {
				e[s.Res[k]] = v[k]
			}
			return
		}
	case ir.OAssume:
		if b, ok := arg(0).(bool); ok && !b {
			r.stop("an assumption")
		}
	case ir.ORequire:
		if s.Claim == nil {
			return
		}
		ok := r.prop(s.Claim.P, s.Args, e, nil)
		if s.Claim.Assumed && (!s.Claim.Theorem || r.kept) { // a theorem is a claim of every run, and a caller's or a host's word is not, nor one of a value this
			// model made up for a kept definition's or a promising host's
			if !ok {
				r.stop("an assumption")
			}
			return
		}
		r.seen++
		if !ok {
			var vs []string
			for _, a := range s.Args {
				vs = append(vs, fmt.Sprintf("%%%d=%v", a, show(e[a])))
			}
			panic(falseClaim{s.Claim.Of + ": " + s.Claim.What + " where " + strings.Join(vs, " ")})
		}
	case ir.OCall:
		r.call(s, e)
	default:
		r.stop("an operation, " + s.Op.String())
	}
}

func (r *runner) call(s *ir.Stmt, e renv) {
	arg := func(k int) any { return e[s.Args[k]] }
	switch s.Name {
	case core.ConcatName:
		e[s.Res[0]] = arg(0).(string) + arg(1).(string)
	case "string-of":
		n := num(r, arg(0))
		if !n.IsInt64() || n.Int64() < 0 || n.Int64() > 0x10FFFF {
			panic(falseClaim{"string_of"})
		}
		e[s.Res[0]] = string(rune(n.Int64()))
	case "decimal":
		e[s.Res[0]] = num(r, arg(0)).String()
	case "utf8-encode":
		w, ok := arg(0).(string)
		if !ok {
			r.host(s, e)
			return
		}
		t := &rtab{}
		for _, b := range []byte(w) {
			t.els = append(t.els, big.NewInt(int64(b)))
		}
		e[s.Res[0]] = t
	default:
		if strings.Contains(s.Name, "Println") || strings.Contains(s.Name, "print") {
			for _, v := range s.Res {
				e[v] = big.NewInt(0)
			}
			return
		}
		// A TABLE A KEPT FUNCTION HOLDS has one length, the one it was laid down with, and entries nobody here knows: the host may have run the function since
		if place, ok := strings.CutSuffix(s.Name, "~set"); ok && strings.Contains(place, "~slot") {
			if t, ok := arg(0).(*rtab); ok {
				if r.laid == nil {
					r.laid = map[string]int{}
				}
				r.laid[place] = len(t.els)
			}
		}
		if place, ok := strings.CutSuffix(s.Name, "~get"); ok && len(s.Res) == 1 {
			if n, ok := r.laid[place]; ok {
				t := &rtab{}
				for len(t.els) < n {
					x, ok := value(r.rnd, core.ArrayElem(r.f.Types[s.Res[0]]))
					if !ok {
						r.stop("an entry of a table that a kept function holds")
					}
					t.els = append(t.els, x)
				}
				e[s.Res[0]] = t
				return
			}
		}
		// A PURE FUNCTION OF VALUES IS A FUNCTION: asked twice of the same, it answers the same, which a proof rests on (congruence) and so a run keeps
		key, plain := s.Name, r.tg.Prims.At(s.Name).Pure
		for _, a := range s.Args {
			switch x := e[a].(type) {
			case string, bool, *big.Int:
				key += "\x00" + fmt.Sprintf("%T %v", x, x)
			case *rtab:
				key += "\x00" + show(x)
			default: // an object may have changed between
				plain = false
			}
		}
		if vs, ok := r.pures[key]; ok && plain && len(vs) == len(s.Res) {
			for j, v := range s.Res {
				e[v] = vs[j]
			}
			return
		}
		r.host(s, e)
		if plain {
			if r.pures == nil {
				r.pures = map[string][]any{}
			}
			var vs []any
			for _, v := range s.Res {
				vs = append(vs, e[v])
			}
			r.pures[key] = vs
		}
	}
}

func show(v any) string {
	if t, ok := v.(*rtab); ok {
		var xs []string
		for _, x := range t.els {
			xs = append(xs, show(x))
		}
		return "[" + strings.Join(xs, " ") + "]"
	}
	return fmt.Sprint(v)
}

// plantAnswerOfAnySet answers for a function of the program with any value of its type (TestAnAnswerIsOfItsConstructor).
var plantAnswerOfAnySet bool

// token is a host's value, whose kind has no values of a program's.
type token struct{ n int }

func leafTypes(ty string) []string {
	if !core.IsRecord(ty) {
		return []string{ty}
	}
	var out []string
	for _, l := range core.LeavesOf(ty) {
		out = append(out, l.Type)
	}
	return out
}

// host is a call: it answers anything of its sets, writes anything in what it is lent, and calls what it is given a few times. What its
// declaration says of what it did is assumed where the program is, and a run it is false in is no run.
func (r *runner) host(s *ir.Stmt, e renv) {
	if r.tg.IsBottom(s.Name) {
		r.stop("the program's end")
	}
	_, known := r.tg.Prims.Get(s.Name)
	if !known {
		r.kept = true // a definition kept as a function of its own, which this model answers for with any value
	}
	// A FUNCTION'S ANSWER THAT IS A SUM holds its constructor and each one's payload, and the set of a payload is said where the constructor is it: a day in 1..31 of a date read, and -1 where none was. The caller reads it as of
	// that set (`the`), which its function owes where it answers, and the model, which knows no constructor from another, answers inside it: with any answer of the type `who` was told a date was found, of day -1.
	if !known && r.said == nil && !plantAnswerOfAnySet {
		r.said = map[ir.V]string{}
		r.f.Walk(func(g *ir.Region) {
			for i := range g.Stmts {
				if t := &g.Stmts[i]; t.Op == ir.OThe && len(t.Args) > 0 && strings.HasPrefix(t.Type, "int ") {
					r.said[t.Args[0]] = t.Type
				}
			}
		})
	}
	// A HOST'S PROMISE IS NOT KEPT BY A MADE-UP ANSWER, and a definition proven once is copied without the promises its body met (modular-research §6), so
	// its theorem, false of this answer, says nothing of the proof: order.compare_strings over Go's strings.Compare (sharedproof-2026-12-23).
	raw := strings.TrimPrefix(s.Name, "#host:") // the host's own call inside a declaration's body, a promise the declaration's (emit.HostName)
	if r.tg.Prims.At(s.Name).Ensures != nil || raw != s.Name && (r.tg.Prims.At(raw).Ensures != nil || r.tg.Prims.At(strings.Replace(raw, ":", ".", 1)).Ensures != nil) {
		r.kept = true
	}
	var lent []any
	for _, a := range s.Args {
		switch x := e[a].(type) {
		case *rcell:
			for k, v := range x.leaves {
				x.leaves[k] = r.any(v)
			}
		case *rfn:
			state := x.state
			for n := r.rnd.Intn(4); n > 0; n-- {
				ps := x.body.Params
				for _, p := range ps[:len(ps)-len(state)] {
					v, ok := value(r.rnd, r.f.Types[p])
					if !ok {
						v = token{r.rnd.Intn(3)}
					}
					x.env[p] = v
				}
				for k, p := range ps[len(ps)-len(state):] {
					x.env[p] = state[k]
				}
				t, v := r.region(x.body, x.env)
				if t != ir.TYield || len(v) < len(state) {
					r.stop("a callback's end")
				}
				state = v[:len(state)]
			}
			lent = append(lent, state...)
		}
	}
	p := r.tg.Prims.At(s.Name)
	for j, v := range s.Res {
		ty := r.f.Types[v]
		if t := r.said[v]; t != "" && !known {
			ty = t
		}
		x, ok := value(r.rnd, ty)
		if !ok {
			x = token{r.rnd.Intn(3)}
		}
		in := p.InPlace
		if len(in) == 0 && (strings.HasPrefix(ty, "buffer") || strings.HasPrefix(ty, "array")) { // the buffers it is lent, in order
			for i, a := range p.Args {
				if strings.HasPrefix(a, "buffer") || strings.HasSuffix(a, " linear") {
					in = append(in, emit.InPlace{Result: len(in), Arg: i})
				}
			}
		}
		for _, ip := range in {
			if ip.Result == j && ip.Arg < len(s.Args) {
				x = r.any(e[s.Args[ip.Arg]])
			}
		}
		if j < len(lent) && len(p.InPlace) == 0 {
			x = lent[j] // what the calls left in the buffer they were lent
		}
		e[v] = x
	}
	if !known && !plantColumnsApart {
		r.columns(s, e)
	}
}

// A TABLE OF RECORDS IS ONE TABLE FOR EACH FIELD, of one length, and the model, which has the caller's text alone, does not know the tables of a function's answer that are one table's from two of the program's own. Made up apart,
// one had an entry at a place where the next had none, which no run gives (ls on Windows, whose `files.list` is compiled once). So half the time they are made of one length; and an index inside one and past another says nothing
// of the proof. What this cannot see is a proof that takes the length of one table of an answer for the length of another that is its own.
func (r *runner) columns(s *ir.Stmt, e renv) {
	var ts []*rtab
	for _, v := range s.Res {
		if t, ok := e[v].(*rtab); ok {
			ts = append(ts, t)
		}
	}
	if len(ts) < 2 {
		return
	}
	least := len(ts[0].els)
	for _, t := range ts {
		least, t.of = min(least, len(t.els)), ts
	}
	if r.rnd.Intn(2) == 0 {
		for _, t := range ts {
			t.els = t.els[:least:least]
		}
	}
}

// plantColumnsApart makes them up apart, as before (TestTheTablesOfAnAnswerMayBeOne).
var plantColumnsApart bool

// any is a value of the same kind and shape, a bit of it as it was.
func (r *runner) any(v any) any {
	switch x := v.(type) {
	case *big.Int:
		if r.rnd.Intn(3) == 0 {
			return x
		}
		return big.NewInt(int64(r.rnd.Intn(12)))
	case bool:
		return r.rnd.Intn(2) == 0
	case *rtab:
		t := &rtab{}
		still := r.rnd.Intn(4) == 0
		for _, y := range x.els {
			switch z := y.(type) {
			case *big.Int:
				if still {
					t.els = append(t.els, z)
				} else {
					t.els = append(t.els, big.NewInt(int64([]int{0, 1, 2, 65, 200, 255}[r.rnd.Intn(6)])))
				}
			default:
				t.els = append(t.els, y)
			}
		}
		return t
	}
	return v
}

func (r *runner) compare(rel string, a, b any) bool {
	switch x := a.(type) {
	case *big.Int:
		c := x.Cmp(num(r, b))
		return map[string]bool{"eq": c == 0, "ne": c != 0, "lt": c < 0, "le": c <= 0, "gt": c > 0, "ge": c >= 0}[rel]
	case bool:
		y, ok := b.(bool)
		if !ok {
			r.stop("a comparison")
		}
		return (x == y) == (rel == "eq")
	case string:
		y, ok := b.(string)
		if !ok {
			r.stop("a comparison")
		}
		return (x == y) == (rel == "eq")
	case token:
		y, ok := b.(token)
		if !ok {
			r.stop("a comparison")
		}
		return (x == y) == (rel == "eq")
	case *rtab:
		y, ok := b.(*rtab)
		if !ok {
			r.stop("a comparison")
		}
		same := len(x.els) == len(y.els)
		for k := 0; same && k < len(x.els); k++ {
			same = r.compare("eq", x.els[k], y.els[k])
		}
		return same == (rel == "eq")
	}
	r.stop(fmt.Sprintf("a comparison of %T", a))
	return false
}

func (r *runner) prop(p *ir.Prop, args []ir.V, e renv, env map[string]any) bool {
	r.tick()
	switch p.K {
	case ir.PTrue:
		return true
	case ir.PFalse:
		return false
	case ir.PCmp:
		return r.compare(p.Rel, r.term(p.L, args, e, env), r.term(p.R, args, e, env))
	case ir.PBool:
		b, ok := r.term(p.L, args, e, env).(bool)
		if !ok {
			r.stop("a truth value")
		}
		return b
	case ir.PAnd:
		for _, s := range p.Subs {
			if !r.prop(s, args, e, env) {
				return false
			}
		}
		return true
	case ir.POr:
		for _, s := range p.Subs {
			if r.prop(s, args, e, env) {
				return true
			}
		}
		return false
	case ir.PNot:
		return !r.prop(p.Subs[0], args, e, env)
	case ir.PForall, ir.PExists:
		// the domain is a range: its elements are found by walking from 0 both ways as far as the tables reach
		past := false // the domain goes on where the walk stops
		for k := int64(-6); k <= 60; k++ {
			in := map[string]any{p.X: big.NewInt(k)}
			for x, v := range env {
				in[x] = v
			}
			if !r.prop(p.Subs[0], args, e, in) {
				continue
			}
			past = past || k == -6 || k == 60
			if b := r.prop(p.Subs[1], args, e, in); b != (p.K == ir.PForall) {
				return b
			}
		}
		if past && p.K == ir.PExists { // 2000 == 4 * k has a k, and not among these
			r.stop("a witness past the model")
		}
		return p.K == ir.PForall
	}
	r.stop("a formula")
	return false
}

func (r *runner) term(x *ir.Expr, args []ir.V, e renv, env map[string]any) any {
	n := func(y *ir.Expr) *big.Int { return num(r, r.term(y, args, e, env)) }
	z := new(big.Int)
	switch x.K {
	case ir.EConst:
		return x.N
	case ir.EArg:
		return e[args[x.I]]
	case ir.EVar:
		return env[x.X]
	case ir.EAdd:
		return z.Add(n(x.L), n(x.R))
	case ir.ESub:
		return z.Sub(n(x.L), n(x.R))
	case ir.EMul:
		return z.Mul(n(x.L), n(x.R))
	case ir.EDiv, ir.ERem, ir.EMod:
		d := n(x.R)
		if d.Sign() == 0 {
			r.stop("a division in a formula")
		}
		switch x.K {
		case ir.EDiv:
			return z.Quo(n(x.L), d)
		case ir.ERem:
			return z.Rem(n(x.L), d)
		}
		return z.Mod(n(x.L), new(big.Int).Abs(d))
	case ir.ELen:
		t, ok := r.term(x.L, args, e, env).(*rtab)
		if !ok {
			r.stop("a length in a formula")
		}
		return big.NewInt(int64(len(t.els)))
	case ir.EAt:
		t, ok := r.term(x.L, args, e, env).(*rtab)
		i := n(x.R)
		if !ok || i.Sign() < 0 || !i.IsInt64() || i.Int64() >= int64(len(t.els)) {
			r.stop("a read in a formula")
		}
		return t.els[i.Int64()]
	case ir.ESym: // a spec is computed, by its recursion (ADR 0230)
		if x.Spec == nil {
			r.stop("a term")
		}
		r.tick()
		if r.deep++; r.deep > 4000 { // past its set it has no base
			r.stop("a spec past its set")
		}
		in := map[string]any{}
		for i, a := range x.Args {
			in[x.Spec.Params[i]] = r.term(a, args, e, env)
		}
		if x.Spec.In != nil && !r.prop(x.Spec.In, args, e, in) { // past its sets it is any function, this one 0
			r.deep--
			return big.NewInt(0)
		}
		v := r.term(x.Spec.Body, args, e, in)
		r.deep--
		return v
	case ir.EIte:
		if r.prop(x.Cond, args, e, env) {
			return r.term(x.L, args, e, env)
		}
		return r.term(x.R, args, e, env)
	}
	r.stop("a term")
	return nil
}

// value is a value of a set, a small one most often.
func value(r *rand.Rand, ty string) (any, bool) {
	if el := core.ArrayElem(ty); el != "" {
		t := &rtab{}
		for k := r.Intn(9); k > 0; k-- {
			v, ok := value(r, el)
			if !ok {
				return nil, false
			}
			t.els = append(t.els, v)
		}
		return t, true
	}
	if ty == "bool" {
		return r.Intn(2) == 0, true
	}
	if ty == "string" {
		return []string{"", "a", "héé", "x\x00"}[r.Intn(4)], true
	}
	if ty != "int" && !strings.HasPrefix(ty, "int ") {
		return nil, false
	}
	lo, hi, ok := core.RangeEnds(ty)
	if !ok {
		lo, hi = nil, nil
	}
	n := big.NewInt(int64(r.Intn(40) - 12))
	switch r.Intn(6) {
	case 0:
		if lo != nil {
			n = new(big.Int).Add(lo, big.NewInt(int64(r.Intn(3))))
		}
	case 1:
		if hi != nil {
			n = new(big.Int).Sub(hi, big.NewInt(int64(r.Intn(3))))
		}
	}
	if lo != nil && n.Cmp(lo) < 0 {
		n = lo
	}
	if hi != nil && n.Cmp(hi) > 0 {
		n = hi
	}
	return new(big.Int).Set(n), true
}

func runOnce(tg *emit.Target, f *ir.Func, r *rand.Rand) (seen int, end string, bad string) {
	e := renv{}
	var shown []string
	for _, p := range f.Params {
		v, ok := value(r, f.Types[p])
		if cs := f.Columns(p); ok && len(cs) > 0 { // each column's is of its set, and not of the table's one
			t := &rtab{}
			for k := r.Intn(5); k > 0; k-- {
				for _, c := range cs {
					x, some := value(r, c)
					ok = ok && some
					t.els = append(t.els, x)
				}
			}
			v = t
		}
		if !ok {
			v = token{r.Intn(3)}
		}
		e[p] = v
		shown = append(shown, fmt.Sprint(v))
	}
	x := &runner{f: f, tg: tg, rnd: r}
	defer func() {
		seen = x.seen
		switch p := recover().(type) {
		case nil:
		case stuck:
			end = p.why
		case falseClaim:
			bad = fmt.Sprintf("%s at %s", p.what, strings.Join(shown, ", "))
		default: // a value this model does not have
			end = fmt.Sprint("the model: ", p)
		}
	}()
	x.region(f.Body, e)
	return
}

func TestWhatIsProvenIsTrue(t *testing.T) {
	dir := os.Getenv("ORO_RUN")
	if dir == "" {
		t.Skip("ORO_RUN")
	}
	target := os.Getenv("ORO_TARGET")
	if target == "" {
		target = "go"
	}
	var fs []string
	for _, g := range strings.Split(dir, ";") {
		m, _ := filepath.Glob(g)
		fs = append(fs, m...)
	}
	r := rand.New(rand.NewSource(7))
	claims, runs := 0, 0
	ends := map[string]int{}
	for _, src := range fs {
		src := src
		ir.ProveHook = func(tg *emit.Target, f *ir.Func) {
			for k := 0; k < 300; k++ {
				n, end, bad := runOnce(tg, f, r)
				claims += n
				if n > 0 {
					runs++
				}
				if end != "" {
					ends[end]++
				}
				if bad != "" {
					t.Errorf("%s: %s: proven, and false: %s", src, f.Name, bad)
					if w := os.Getenv("ORO_FALSE"); w != "" {
						os.WriteFile(w, []byte(ir.Print(&ir.Program{Target: tg.Name, Stage: ir.StageA, Funcs: []*ir.Func{f}})), 0o644)
					}
					break
				}
				if n == 0 && end != "" && k > 30 {
					break
				}
			}
		}
		guard(func() error { return compileNoting(target, src, true, func(string) {}) })
	}
	ir.ProveHook = nil
	t.Logf("%d programs, %d runs, %d claims held", len(fs), runs, claims)
	for e, n := range ends {
		if n > 40 {
			t.Log(n, e)
		}
	}
}

// An answer of a program's function is of the set its caller reads it as: `read` finds a day or none, and a run that is told of a day has one of 1..31.
func TestAnAnswerIsOfItsConstructor(t *testing.T) {
	const text = `(ir 1 (target go) (stage A) (ops)
  (func main (params (%0 string)) (results int)
    (region
      (val (%1 (int 0 1)) (%2 (int -1 31)) (call gen-read %0))
      (val (%3 int) (the (int 1 31) %2))
      (do (require (claim (of "day") (what "a day") (cmp ge (arg 0) (const "1"))) %3))
      (yield %3))))
`
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	p, err := ir.Read(text)
	if err != nil {
		t.Fatal(err)
	}
	bad := func() (seen int, bad string) {
		r := rand.New(rand.NewSource(7))
		for k := 0; k < 200 && bad == ""; k++ {
			var n int
			n, _, bad = runOnce(tg, p.Funcs[0], r)
			seen += n
		}
		return
	}
	if n, b := bad(); n < 200 || b != "" {
		t.Errorf("%d claims seen, %q; want 200, and none false", n, b)
	}
	plantAnswerOfAnySet = true
	defer func() { plantAnswerOfAnySet = false }()
	if _, b := bad(); b == "" {
		t.Error("plantAnswerOfAnySet: no claim is false of an answer of any set, so this test cannot see it")
	}
}

// The columns of a table a function of the program answers are of one length: an index inside the first is no false claim where the model made the second shorter, and one past both is.
func TestTheTablesOfAnAnswerMayBeOne(t *testing.T) {
	const text = `(ir 1 (target go) (stage A) (ops)
  (func main (params (%0 int)) (results int)
    (region
      (val (%1 (array (int 0 9))) (%2 (array (int 0 9))) (call gen-pairs %0))
      (val (%3 int) (len %1))
      (val (%4 int) (const LESS))
      (val (%5 int) (sub exact %3 %4))
      (val (%6 int) (const 0))
      (val (%7 bool) (ge %5 %6))
      (branch %7
        (region
          (val (%8 int) (index %2 %5))
          (yield %8))
        (region
          (yield %6))))))
`
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	bad := func(less string) (ends int, bad string) {
		p, err := ir.Read(strings.ReplaceAll(text, "LESS", less))
		if err != nil {
			t.Fatal(err)
		}
		r := rand.New(rand.NewSource(7))
		for k := 0; k < 200 && bad == ""; k++ {
			var end string
			if _, end, bad = runOnce(tg, p.Funcs[0], r); end == "" && bad == "" {
				ends++
			}
		}
		return
	}
	if n, b := bad("1"); n < 100 || b != "" {
		t.Errorf("the last entry: %d runs to the end, %q; want 100 or more, and none false", n, b)
	}
	if _, b := bad("0"); !strings.Contains(b, "an index") {
		t.Errorf("the entry after the last: %q; want an index past its table", b)
	}
	plantColumnsApart = true
	defer func() { plantColumnsApart = false }()
	if _, b := bad("1"); !strings.Contains(b, "an index") {
		t.Errorf("plantColumnsApart: %q; want an index past its table, or this test cannot see it", b)
	}
}

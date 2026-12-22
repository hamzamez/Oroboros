package eval

import (
	"errors"
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A CLAIM NOT PROVEN IS RUN, UNDER -checked, WHERE IT CAN BE (ADR 0145 L6, ADR 0232). A formula over a program's values whose every quantifier ranges over finitely many
// integers is a computation, and its answer at its point is the claim's truth there. So a claim the procedures leave open is computed where it is stated
// and stops the program with its sentence where it is false; after it, it is a fact. It is Lemma C's, of formulas: every claim is proven, run or
// refused. What is proven is not run, what is false is refused, and what ranges over all the integers, or speaks of a function of the logic, is
// refused as without the flag.
//
// WHICH ARE OPEN IS KNOWN ONLY ONCE THE PROGRAM IS STAGED AND ASKED, so it is staged again knowing them (Compile's and Run's loop): a claim is named by
// what it says and where among those that say the same.

// openRounds is how many times a program is staged again for claims found open: a claim run is a fact for those after it, so each round leaves fewer.
const openRounds = 8

// PlantOpenRefused refuses a claim not proven under -checked too, as before (TestAnOpenClaimIsRun).
var PlantOpenRefused bool

// PlantOpenBelieved takes a claim found open for true, and runs nothing (TestAnOpenClaimIsRun).
var PlantOpenBelieved bool

// PlantCheckStagedOver stages a program that runs claims a second time, believing them (TestAnOpenClaimIsRun).
var PlantCheckStagedOver bool

// ran compiles with one, knowing which claims to run, until no more are found open.
func ran(checked bool, note func(string), one func(map[string]bool) error) error {
	run := map[string]bool{}
	for n := 0; ; n++ {
		err := one(run)
		var o *ir.OpenClaims
		if !checked || PlantOpenRefused || !errors.As(err, &o) {
			if err == nil && len(run) > 0 && note != nil { // said, as an operation's trap is
				note(fmt.Sprintf("-checked: %d claim(s) are checks, not proofs", len(run)))
			}
			return err
		}
		more := false
		for _, k := range o.Keys {
			more = more || !run[k]
			run[k] = true
		}
		if !more || n >= openRounds {
			return err
		}
	}
}

// keyOf names a claim under -checked: what it says, and which of those that say it.
func (e *ev) keyOf(p *ir.Prop, of, say string) string {
	if !e.prog.checked || e.byCode != nil || e.given_ && !e.owesBody {
		return ""
	}
	if e.saidClaim == nil {
		e.saidClaim = map[string]int{}
	}
	k := e.entryOf + "|" + of + "|" + say + "|" + p.Show(func(i int) string { return fmt.Sprint(i) })
	e.saidClaim[k]++
	return fmt.Sprintf("%s#%d", k, e.saidClaim[k])
}

// runsClaim computes the claim named k where it is stated, if it was found open: false where it was not, and it is owed. A claim that is no computation is refused.
func (e *ev) runsClaim(k string, p *ir.Prop, args []ir.V, of, what, say, false_ string) bool {
	if k == "" || !e.prog.run[k] {
		return false
	}
	said := say
	if said == "" {
		said = fmt.Sprintf("%s requires %s", core.ShowName(of), what)
	}
	if why := runnable(p, map[string]bool{}); why != "" {
		e.refuse("%s, and -checked cannot run it: %s", said, why)
	}
	if !PlantOpenBelieved {
		c := e.holdsHere(p, args, map[string]Val{})
		ends := false_ // what it says where it is false
		if ends == "" {
			ends = "false here: " + said
		}
		e.branch(c, unit, func() Val { return e.prim("abandon", []Val{lit{core.Str(ends)}}) })
	}
	e.emit(ir.Stmt{Op: ir.ORequire, Args: args, Claim: &ir.Claim{P: p, Of: of, What: what, Assumed: true}})
	return true
}

// runnable is why a formula is no computation, "" where it is one.
func runnable(p *ir.Prop, vars map[string]bool) string {
	if q := elementSought(p); q != nil {
		return runnable(q, vars)
	}
	switch p.K {
	case ir.PTrue, ir.PFalse:
		return ""
	case ir.PCmp:
		if why := termRunnable(p.L, vars); why != "" {
			return why
		}
		return termRunnable(p.R, vars)
	case ir.PBool:
		return termRunnable(p.L, vars)
	case ir.PAnd, ir.POr, ir.PNot:
		for _, q := range p.Subs {
			if why := runnable(q, vars); why != "" {
				return why
			}
		}
		return ""
	case ir.PForall, ir.PExists:
		lo, hi, rest := rangeOf(p)
		if lo == nil || hi == nil {
			return "it is of every integer, or of a set without end"
		}
		in := map[string]bool{p.X: true}
		for v := range vars {
			in[v] = true
		}
		for _, x := range []*ir.Expr{lo, hi} {
			if why := termRunnable(x, vars); why != "" {
				return why
			}
		}
		for _, q := range append(rest, p.Subs[1]) {
			if why := runnable(q, in); why != "" {
				return why
			}
		}
		return ""
	}
	return "a claim of this form is of the logic alone"
}

func termRunnable(x *ir.Expr, vars map[string]bool) string {
	if x == nil {
		return ""
	}
	switch x.K {
	case ir.EConst, ir.EArg, ir.EVar:
		return ""
	case ir.EAdd, ir.ESub, ir.EMul, ir.EDiv, ir.ERem, ir.EMod, ir.EAt:
		if why := termRunnable(x.L, vars); why != "" {
			return why
		}
		return termRunnable(x.R, vars)
	case ir.ELen:
		return termRunnable(x.L, vars)
	case ir.EIte:
		if why := runnable(x.Cond, vars); why != "" {
			return why
		}
		if why := termRunnable(x.L, vars); why != "" {
			return why
		}
		return termRunnable(x.R, vars)
	}
	return "it speaks of " + core.ShowName(x.X) + ", a function of the logic"
}

// elementSought is x ∈ elems(t) as it is computed, ∃ k ∈ 0..len(t) - 1 : t[k] = x; nil where p is another claim.
func elementSought(p *ir.Prop) *ir.Prop {
	if p.K != ir.PCmp || p.Rel != "eq" || p.L.K != ir.ESym || p.L.X != core.ElemsName || len(p.L.Args) != 2 && len(p.L.Args) != 4 {
		return nil
	}
	t, x, k := p.L.Args[0], p.L.Args[len(p.L.Args)-1], &ir.Expr{K: ir.EVar, X: "#sought"}
	lo, hi := ir.Const(0), &ir.Expr{K: ir.ELen, L: t}
	if len(p.L.Args) == 4 { // of a segment's, t[lo:hi]
		lo, hi = p.L.Args[1], p.L.Args[2]
	}
	return &ir.Prop{K: ir.PExists, X: k.X, Subs: []*ir.Prop{
		ir.All(ir.Cmp("le", lo, k), ir.Cmp("lt", k, hi)),
		ir.Cmp("eq", &ir.Expr{K: ir.EAt, L: t, R: k}, x)}}
}

// rangeOf is the range a quantifier's variable is in, lo..hi, and what else its set says of it; nil where an end is not said.
func rangeOf(p *ir.Prop) (lo, hi *ir.Expr, rest []*ir.Prop) {
	var of func(d *ir.Prop)
	of = func(d *ir.Prop) {
		if d.K == ir.PAnd {
			for _, q := range d.Subs {
				of(q)
			}
			return
		}
		if d.K == ir.PTrue {
			return
		}
		if d.K == ir.PCmp {
			l, r, rel := d.L, d.R, d.Rel
			if r.K == ir.EVar && r.X == p.X && !l.Mentions(p.X) { // the variable on the left
				l, r, rel = r, l, map[string]string{"lt": "gt", "le": "ge", "gt": "lt", "ge": "le"}[rel]
			}
			if l.K == ir.EVar && l.X == p.X && !r.Mentions(p.X) {
				switch {
				case rel == "ge" && lo == nil:
					lo = r
					return
				case rel == "gt" && lo == nil:
					lo = ir.Binary(ir.EAdd, r, ir.Const(1))
					return
				case rel == "le" && hi == nil:
					hi = r
					return
				case rel == "lt" && hi == nil:
					hi = ir.Binary(ir.ESub, r, ir.Const(1))
					return
				}
			}
		}
		rest = append(rest, d)
	}
	of(p.Subs[0])
	return lo, hi, rest
}

// holdsHere is a formula's truth, computed: a quantifier a loop over its range that ends at the first instance that decides it.
func (e *ev) holdsHere(p *ir.Prop, args []ir.V, env_ map[string]Val) Val {
	if q := elementSought(p); q != nil {
		return e.holdsHere(q, args, env_)
	}
	tf := func(b bool) func() Val { return func() Val { return lit{core.Bool(b)} } }
	switch p.K {
	case ir.PTrue, ir.PFalse:
		return lit{core.Bool(p.K == ir.PTrue)}
	case ir.PCmp:
		op := map[string]string{"eq": "=", "ne": "!=", "lt": "<", "le": "<=", "gt": ">", "ge": ">="}[p.Rel]
		l, r := e.termHere(p.L, args, env_), e.termHere(p.R, args, env_)
		if op == "!=" {
			return e.branch(e.prim("=", []Val{l, r}), tf(false), tf(true))
		}
		return e.prim(op, []Val{l, r})
	case ir.PBool:
		return e.termHere(p.L, args, env_)
	case ir.PNot:
		return e.branch(e.holdsHere(p.Subs[0], args, env_), tf(false), tf(true))
	case ir.PAnd, ir.POr:
		all := p.K == ir.PAnd
		if len(p.Subs) == 0 {
			return lit{core.Bool(all)}
		}
		rest := func() Val { return e.holdsHere(&ir.Prop{K: p.K, Subs: p.Subs[1:]}, args, env_) }
		if len(p.Subs) == 1 {
			return e.holdsHere(p.Subs[0], args, env_)
		}
		if all {
			return e.branch(e.holdsHere(p.Subs[0], args, env_), rest, tf(false))
		}
		return e.branch(e.holdsHere(p.Subs[0], args, env_), tf(true), rest)
	case ir.PForall, ir.PExists:
		lo, hi, rest := rangeOf(p)
		all := p.K == ir.PForall
		from, to := e.termHere(lo, args, env_), e.termHere(hi, args, env_)
		k := Var{D: 0, I: 0}
		do := func(f func(k Val) Val) Exp {
			return Native{F: func(e *ev, en *env) Val { return f(e.read(en.at(k.D, k.I))) }}
		}
		body := func(x Val) Val { // the instance at x: φ, or x outside what its set says besides
			in := map[string]Val{p.X: x}
			for v, w := range env_ {
				if v != p.X {
					in[v] = w
				}
			}
			at := func() Val { return e.holdsHere(p.Subs[1], args, in) }
			if len(rest) == 0 {
				return at()
			}
			return e.branch(e.holdsHere(&ir.Prop{K: ir.PAnd, Subs: rest}, args, in), at, tf(all))
		}
		back := jump{back: true}
		next := Again{jump: back, Args: []Exp{do(func(k Val) Val { return e.prim("+", []Val{k, integer(1)}) })}}
		one := func(b bool) Exp { return Lit{T: core.Bool(b)} }
		step := If{jump: back, C: do(body), A: next, B: one(false)}
		if !all {
			step = If{jump: back, C: do(body), A: one(true), B: next}
		}
		return e.eval(Loop{Params: []string{"#k"}, Inits: []Exp{Native{F: func(*ev, *env) Val { return from }}},
			Body: If{jump: back, C: do(func(k Val) Val { return e.prim(">", []Val{k, to}) }), A: one(all), B: step}}, nil)
	}
	e.refuse("a claim of this form is not run")
	return nil
}

var runOps = map[ir.ExprKind]string{ir.EAdd: "+", ir.ESub: "-", ir.EMul: "*", ir.EDiv: "/", ir.ERem: "%", ir.EMod: "mod"}

// termHere is a term's value, computed.
func (e *ev) termHere(x *ir.Expr, args []ir.V, env_ map[string]Val) Val {
	switch x.K {
	case ir.EConst:
		return num{x.N}
	case ir.EArg:
		return dyn{args[x.I]}
	case ir.EVar:
		return env_[x.X]
	case ir.ELen:
		return e.length(e.tableHere(x.L, args, env_))
	case ir.EAt:
		return e.apply(e.tableHere(x.L, args, env_), []Val{e.termHere(x.R, args, env_)})
	case ir.EIte:
		return e.branch(e.holdsHere(x.Cond, args, env_), func() Val { return e.termHere(x.L, args, env_) }, func() Val { return e.termHere(x.R, args, env_) })
	}
	return e.prim(runOps[x.K], []Val{e.termHere(x.L, args, env_), e.termHere(x.R, args, env_)})
}

func (e *ev) tableHere(x *ir.Expr, args []ir.V, env_ map[string]Val) Val {
	v := e.termHere(x, args, env_)
	if d, ok := v.(dyn); ok {
		return tab{shape: dyn{-1}, cols: []Val{d}}
	}
	return v
}

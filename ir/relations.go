package ir

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/tally"
)

// WHAT A FUNCTION ANSWERS AGAINST WHAT IT IS GIVEN (modular-research §4 item 2). A body staged once answers a set to its callers, and a set is of one value: `iota(n)` was a table of 0 to 32,768 entries where it has n, `word_end(t, i)` a number from 1 to 65,535 where it is
// past i, and every index through one of them was sought again by the prover of its caller, in every loop there. The relation is the abstraction of the function's graph in the octagons' form (Miné 2006), summed up at its call (Sharir and Pnueli 1981, the functional
// approach): of an answer r, a number or how long a table is, and of a term t of what is given, a number or how long a table is, r ≤ t, r ≥ t, r < t, r > t; r ≤ t where another term is below t, which is how a scan from i ends at len(t); and each element of a table answered below t.
//
// Each is asked of the body as a question is, so what is false costs one attempt and no invariants of what it does not rest on, and only what is proven is said.

// PlantRelationsUnasked says every relation there is of a body, proven or not (TestARelationUnprovenIsFound).
var PlantRelationsUnasked bool

// PlantConstantRelated asks an answer against a constant too, as at first (TestAConstantIsNoRelation).
var PlantConstantRelated bool

// relatedMost bounds the terms and the answers taken.
const relatedMost = 5

// PlantRelatedByTheirSets relates an answer and what is given whose sets relate them, as before (TestWhatTheSetsSayIsNoRelation).
var PlantRelatedByTheirSets bool

// Relations are the formulas true of every run of f, over its parameters and then its answers, whose sets are answers where they are known.
//
// WHAT THE TWO SETS SAY IS NO RELATION: r ∈ {0} and x ∈ 20..60 have 0 < 20 <= x by themselves. A body that answers nothing answers 0, and was told to its callers as less than each number it was given: 27 facts a frame of a game, by which a
// claim about a table that no such body is given was past what the prover tries, and every body was opened for it.
func Relations(tg *emit.Target, f *Func, answers []string) []*Prop {
	set := func(ty string) iv {
		if s, ok := saidIV(ty); ok {
			return s
		}
		return ivTop
	}
	apart := func(r, t iv) bool {
		return !r.phi && !t.nlo && r.hi.le(t.lo) || !r.nlo && !t.phi && t.hi.le(r.lo) || !r.nlo && !r.phi && r.lo == r.hi
	}
	arg := func(i int) *Expr { return &Expr{K: EArg, I: i} }
	number := func(ty string, i int) *Expr {
		switch {
		case KindOf(ty) == "int":
			return arg(i)
		case strings.HasPrefix(ty, "array "):
			return &Expr{K: ELen, L: arg(i)}
		}
		return nil
	}
	var given []*Expr
	for i, v := range f.Params {
		// a number every call gives alike is a constant, and r ≤ c is an end of the set r is answered in, not a relation
		if s, ok := saidIV(f.Types[v]); ok && !s.nlo && !s.phi && s.lo == s.hi && !PlantConstantRelated {
			continue
		}
		if t := number(f.Types[v], i); t != nil && len(given) < relatedMost {
			given = append(given, t)
		}
	}
	// A TABLE IT IS LENT IS AS LONG AS IT HANDS IT BACK, and who calls may read that one alone, the other being written over: `at <= len(t)` of the place a value was put at was never learned, and the body was opened for it
	for i, v := range f.Params {
		if strings.HasPrefix(f.Types[v], "buffer ") && strings.HasPrefix(KindOf(f.Types[v]), "array ") && i < len(f.Results) && len(given) < relatedMost && !PlantLentUnrelated {
			given = append(given, &Expr{K: ELen, L: arg(len(f.Params) + i)})
		}
	}
	if len(given) == 0 {
		return nil
	}
	// ask is which of cs hold wherever under does, and with run alone, which no run says no to
	ask := func(under *Prop, cs []*Prop, run bool) (held []bool) {
		if held = make([]bool, len(cs)); PlantRelationsUnasked {
			for i := range held {
				held[i] = true
			}
			return held
		}
		g := f.Clone()
		g.facts = nil
		g.Walk(func(r *Region) { // the body's own claims are asked elsewhere
			out := r.Stmts[:0:0]
			for _, s := range r.Stmts {
				if s.Op != ORequire || s.Claim == nil || s.Claim.Assumed {
					out = append(out, s)
				}
			}
			r.Stmts = out
		})
		at := map[*Claim]int{}
		var put func(r *Region)
		put = func(r *Region) {
			switch r.T {
			case TBranch:
				put(r.Then)
				put(r.Else)
			case TYield:
				for i, p := range cs {
					c := &Claim{P: p, Of: "a relation", What: "a relation", Asked: true}
					at[c] = i
					r.Stmts = append(r.Stmts, Stmt{Op: ORequire, Claim: c, Args: append(append([]V{}, g.Params...), r.Args...)})
				}
			}
		}
		put(g.Body)
		if under != nil {
			g.Body.Stmts = append(comparison(g, under, append(slices.Clone(g.Params), g.Params...)), g.Body.Stmts...) // where nothing is answered yet, a table handed back is the one it was lent
		}
		for i := range held {
			held[i] = true
		}
		if run || !PlantFalseRelationsProven {
			no := counters(tg, g)
			for c := range no {
				held[at[c]] = false
			}
			for i := 0; ; i++ {
				if i == len(held) || run {
					return held
				}
				if held[i] {
					break
				}
			}
			g.Walk(func(r *Region) {
				r.Stmts = slices.DeleteFunc(r.Stmts, func(s Stmt) bool {
					i, one := at[s.Claim]
					return one && !held[i]
				})
			})
		}
		for _, h := range held {
			if h {
				RelationsAsked.Inc()
			}
		}
		Decide(tg, g, false)
		_, open := proveWith(tg, g, nil, true, nil)
		for _, s := range open {
			held[at[s.Claim]] = false
		}
		return held
	}
	byArg := map[*Expr]iv{}
	for _, t := range given {
		if byArg[t] = (iv{phi: true}); t.K == EArg { // a length is 0 or more
			byArg[t] = set(f.Types[f.Params[t.I]])
		}
	}
	type pair struct{ r, t *Expr }
	var of []pair
	var cs []*Prop
	for j, ty := range f.Results {
		if j >= relatedMost {
			break
		}
		if r := number(ty, len(f.Params)+j); r != nil {
			s := ivTop
			if j < len(answers) && r.K == EArg {
				s = set(answers[j])
			}
			for _, t := range given {
				if apart(s, byArg[t]) && !PlantRelatedByTheirSets {
					continue
				}
				of = append(of, pair{r, t})
				cs = append(cs, Cmp("ge", r, t), Cmp("le", r, t))
			}
		}
	}
	n := len(cs)
	for j, ty := range f.Results {
		if j < relatedMost && KindOf(ty) == "array int" {
			a := arg(len(f.Params) + j)
			k := &Expr{K: EVar, X: "k"}
			for _, t := range given {
				cs = append(cs, &Prop{K: PForall, X: "k", Subs: []*Prop{All(Cmp("ge", k, Const(0)), Cmp("lt", k, &Expr{K: ELen, L: a})), Cmp("lt", &Expr{K: EAt, L: a, R: k}, t)}})
			}
		}
	}
	if len(cs) == 0 {
		return nil
	}
	held := ask(nil, cs, false)
	var out, more []*Prop
	for i := n; i < len(cs); i++ {
		if held[i] {
			out = append(out, cs[i])
		}
	}
	upTo := map[pair]bool{} // r ≤ t is so
	for i, p := range of {
		upTo[p] = held[2*i+1]
	}
	type below struct { // where q < t, r ≤ t
		q *Expr
		p pair
	}
	var weak []below
	var said []*Prop
	for i, p := range of {
		if !held[2*i] && !upTo[p] {
			for _, q := range given {
				if q != p.t && !upTo[pair{p.r, q}] { // r ≤ q and q < t say it
					weak = append(weak, below{q, p})
					said = append(said, Implies(Cmp("lt", q, p.t), Cmp("le", p.r, p.t)))
				}
			}
		}
	}
	may := map[below]bool{}
	if len(said) > 0 {
		for i, ok := range ask(nil, said, true) {
			may[weak[i]] = ok
		}
	}
	for i, p := range of {
		ge, le := held[2*i], held[2*i+1]
		switch {
		case ge && le:
			out = append(out, Cmp("eq", p.r, p.t))
		case ge:
			more = append(more, Cmp("gt", p.r, p.t))
		case le:
			more = append(more, Cmp("lt", p.r, p.t))
		default:
			for _, q := range given {
				if may[below{q, p}] {
					if under, end := Cmp("lt", q, p.t), Cmp("le", p.r, p.t); ask(under, []*Prop{end}, false)[0] { // known from the start, so that a loop's bound rests on it
						out = append(out, Implies(under, end))
					}
				}
			}
		}
	}
	weaker := map[*Prop]*Prop{} // what is known where the sharper is not so
	for _, p := range more {
		if p.K == PCmp && (p.Rel == "gt" || p.Rel == "lt") {
			weaker[p] = Cmp(map[string]string{"gt": "ge", "lt": "le"}[p.Rel], p.L, p.R)
		}
	}
	if len(more) > 0 {
		for i, ok := range ask(nil, more, false) {
			if p := more[i]; ok {
				out = append(out, p)
			} else if weaker[p] != nil {
				out = append(out, weaker[p])
			}
		}
	}
	return out
}

// Relate says after each call in f what its callee answers against what it is given: a comparison to be read by the intervals and the prover, and what is no comparison a formula of the prover's.
func Relate(f *Func, of func(name string) []*Prop) {
	f.Walk(func(r *Region) {
		var out []Stmt
		said := false
		for _, s := range r.Stmts {
			out = append(out, s)
			if s.Op != OCall {
				continue
			}
			args := append(append([]V{}, s.Args...), s.Res...)
			for _, p := range of(s.Name) {
				said = true
				if p.K != PCmp {
					out = append(out, Stmt{Op: ORequire, Args: args, Line: s.Line, Src: s.Src, Claim: &Claim{P: p, Of: s.Name, What: "what it answers", Assumed: true, Theorem: true}})
					continue
				}
				out = append(out, comparison(f, p, args)...)
			}
		}
		if said {
			r.Stmts = out
			f.facts = nil
		}
	})
}

// comparison are the statements that say p, a comparison of numbers and lengths, of args.
func comparison(f *Func, p *Prop, args []V) (out []Stmt) {
	value := func(e *Expr) V {
		if e.K == EArg {
			return args[e.I]
		}
		n := f.fresh("int")
		out = append(out, Stmt{Op: OLen, Args: []V{args[e.L.I]}, Res: []V{n}})
		return n
	}
	a, b := value(p.L), value(p.R)
	c := f.fresh("bool")
	return append(out, Stmt{Op: map[string]Op{"ge": OGe, "le": OLe, "gt": OGt, "lt": OLt, "eq": OEq}[p.Rel], Args: []V{a, b}, Res: []V{c}}, Stmt{Op: OAssume, Args: []V{c}})
}

// RelationsAsked counts what the prover was asked, for a test.
var RelationsAsked tally.N

// PlantLentUnrelated relates nothing that is answered to the length of a table that is lent, as before (TestAnAnswerIsRelatedToALentTable).
var PlantLentUnrelated bool

// PlantFalseRelationsProven gives the prover what a run says no to (TestAFalseRelationIsRunAway).
var PlantFalseRelationsProven bool

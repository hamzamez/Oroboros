package ir

import (
	"math/big"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/presburger"
)

// A CLAIM IS RUN BEFORE ITS PROOF IS SOUGHT (runfalse-2026-12-29). What does not follow from what is known at its point is asked of the invariants that may be found, of the nearest loops and then of all, and that search ends where there is nothing more to
// try: a right claim is proven on the way, and a false one pays it whole. One wrong line in a calendar was refused after 161 s, where the right one is proven in one. A false claim has values it is false at, and to run the function there is
// cheap (QuickCheck, Claessen and Hughes 2000; the same before a proof, Berghofer and Nipkow 2004). So the second judge's run (hostrun.go) is asked: it draws what the function is given, keeps what the header promises, makes up a host that says no
// more than its declarations, and asks the claim where it stands.
//
// IT ONLY EVER SAYS NO. What a run cannot say, a promise it cannot check or a formula it cannot read, it says nothing of, and from there on asks nothing; so a claim said false is false of a run that everything known allows, and no search could have proven it.

// PlantClaimsUnrun seeks a claim's proof without a run of it, as before (TestAFalseClaimIsRunFirst).
var PlantClaimsUnrun bool

// PlantUnsaidBelieved takes a promise the run cannot check as kept (TestARunSaysNothingOfWhatItCannotCheck).
var PlantUnsaidBelieved bool

const (
	falseSteps  = 60000 // the statements of all the runs of a function
	falseRuns   = 4000
	falseLonger = 20                     // times that in a search that goes on: a day that is wrong one year in 400 is met then
	falseAfter  = 300 * time.Millisecond // of a search, after which it goes on
	falseWide   = 1024                   // the values a ∀ is asked at
	falseIdle   = 60                     // after so many runs that ask nothing, nothing is asked
)

// ranFalse is where a claim is false: the values, and which part of it, -1 where it has none.
type ranFalse struct {
	at   string
	part int
}

// runs are the runs of a function's claims, a short one and a longer, each made once and when it is time: the short one where a claim does not follow from what is known at its point, before anything is sought, and the longer before the search of all
// there is. AND A PROOF THAT GOES ON asks for them on its way, once it has cost about as much, a single question of arithmetic too: what is false then ends it.
//
// WHEN THEY ARE ASKED IS THE CLOCK'S, AND NOTHING ELSE IS: a run is drawn from the function alone, and is asked of every claim that a proof is owed, whatever has been proven by then, since a claim proven is false in none. So the refusal and its values
// are the same whenever that is.
type runs struct {
	x           *prover
	claims      []*Stmt
	short, long map[*Claim]ranFalse
	asked       int       // 0 of neither, 1 of the short one, 2 of both
	at          time.Time // from when a proof that goes on asks for them
	one         bool      // one that is false refuses the program, whatever the others are
	now         *Claim    // what is being proven
}

func newRuns(x *prover) *runs {
	u := &runs{x: x, at: time.Now().Add(falseAfter), one: x.f.Every == nil && !x.f.Unsaid}
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed && !s.Claim.Asked && !s.Claim.Unsought && s.Claim.Memory == 0 {
				u.claims = append(u.claims, s)
			}
		}
	})
	if len(u.claims) == 0 || PlantClaimsUnrun {
		return nil
	}
	x.ctx.Long = u.look
	return u
}

// found are the claims a run is false at: of the short one, and where it finds none, of the longer. One that refuses the program ends its proof.
func (u *runs) found(longer bool) map[*Claim]ranFalse {
	if u.asked == 0 {
		u.asked = 1
		u.short = u.x.foundFalse(u.claims, 1)
	}
	if longer && u.asked == 1 && len(u.short) == 0 {
		u.long = u.x.foundFalse(u.claims, falseLonger)
	}
	if longer {
		u.asked = 2
	}
	no := u.short
	if len(no) == 0 {
		no = u.long
	}
	if u.x.Stats.no = no; len(no) > 0 && u.one {
		panic(ranOut{})
	}
	return no
}

// look asks for them where the proof has gone on, and ends that of a claim that is false.
func (u *runs) look() {
	if u == nil || u.asked == 2 || time.Now().Before(u.at) {
		return
	}
	u.at = time.Now().Add(time.Hour) // once, and not from within
	if _, ran := u.found(true)[u.now]; ran {
		panic(ranOut{})
	}
}

// falseFirst are the claims of a proof that was ended: those a run is false at, and then every other, which nothing is said of.
func (u *runs) falseFirst() []*Stmt {
	u.x.Stats.of = u.x
	var out []*Stmt
	for _, first := range []bool{true, false} {
		u.x.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != ORequire || s.Claim == nil || s.Claim.Assumed {
					continue
				}
				u.x.claimAt[s] = step{r, i}
				if no, ran := u.x.Stats.no[s.Claim]; ran == first {
					if ran {
						s.Claim.Known, s.Claim.Instance = "", no.at
					}
					out = append(out, s)
				}
			}
		})
	}
	return out
}

// proveRun is prove of s's claim, which ends where a run is false at it.
func (x *prover) proveRun(r *Region, at int, s *Stmt) (how int) {
	if x.runs == nil || x.runs.one {
		return x.prove(r, at, s.Claim.P, s.Args)
	}
	if _, ran := x.Stats.no[s.Claim]; ran {
		return 0
	}
	x.runs.now = s.Claim
	defer func() { x.runs.now = nil }()
	x.ranOut(func() { how = x.prove(r, at, s.Claim.P, s.Args) })
	return how
}

// foundFalse are the claims of asks that a run of f is false at, longer the times the usual work it may take.
func (x *prover) foundFalse(asks []*Stmt, longer int) map[*Claim]ranFalse {
	if PlantClaimsUnrun || len(asks) == 0 {
		return nil
	}
	left := map[*Claim]bool{}
	for _, s := range asks {
		if s.Claim.Memory == 0 && !s.Claim.Asked {
			left[s.Claim] = true
		}
	}
	near := []*big.Int{big.NewInt(3)}
	constantsOf(x.f.Body, func(n int64) {
		if len(near) < 64 {
			near = append(near, big.NewInt(n))
		}
	})
	out := map[*Claim]ranFalse{}
	laws := map[string]bool{}
	law := func(p *Prop) bool {
		key := p.Show(func(int) string { return "?" })
		is, asked := laws[key]
		if !asked {
			is = lawHolds(x.tg, p)
			laws[key] = is
		}
		return is
	}
	steps, idle := falseSteps*longer, 0
	for seed := uint64(longer); seed <= uint64(falseRuns*longer) && steps > 0 && len(left) > 0 && idle < falseIdle; seed++ {
		r := newRun(x.tg, x.f, seed, near)
		r.asks, r.left, r.law = left, min(hostSteps, steps), law
		if len(x.f.Params) == 0 {
			r.left = steps // it has little to draw, and is one run
		}
		was := r.left
		runSaid(r)
		steps -= was - max(r.left, 0) + 20
		if idle++; r.decided > 0 {
			idle = 0
		}
		if r.no != nil {
			out[r.no.Claim] = ranFalse{x.valuesOf(r, r.no), r.part}
			delete(left, r.no.Claim)
			if len(x.f.Params) == 0 {
				break
			}
		}
	}
	return out
}

// ranOut is the panic of a search for the proof of what a run is false at.
type ranOut struct{}

// ranOut is whether a proof ended for that. The invariants it was seeking are no more than sought, and are let go of.
func (x *prover) ranOut(search func()) (out bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, out = e.(ranOut); !out {
				panic(e)
			}
			x.inv, x.tabs, x.joins, x.by, x.rests, x.restLoops, x.final = map[*Stmt][]*cand{}, nil, nil, nil, nil, nil, false
			x.searching = false
			x.ctx = presburger.NewContext() // the question it was in is unfinished
		}
	}()
	search()
	return false
}

// runSaid runs r's function until a claim is false, or the run ends or can say nothing.
func runSaid(r *hostRun) {
	defer func() {
		if e := recover(); e != nil {
			switch e.(type) {
			case hostEnd, hostNone, hostStop:
			default: // what the run does not know how to do says nothing of the program
				r.no = nil
			}
		}
	}()
	r.start()
	r.region(r.f.Body)
}

// asksOf asks the claim of s where it is one that is asked, and ends the run where it is false.
func (r *hostRun) asksOf(s *Stmt) {
	if r.guess || !r.asks[s.Claim] {
		return
	}
	h, said := (&hostAsk{r: r, s: s}).prop(s.Claim.P, nil)
	if said {
		r.decided++
	}
	if said && !h {
		r.no, r.part = s, -1
		if s.Claim.P.K == PAnd {
			r.part = slices.IndexFunc(s.Claim.P.Subs, func(p *Prop) bool {
				h, said := (&hostAsk{r: r, s: s}).prop(p, nil)
				return said && !h
			})
		}
		panic(hostEnd{})
	}
}

// wide is a number between lo and hi, near an end or anywhere: the judge's own numbers are all small or an end, and of a day of the calendar that is wrong once in 400 years they say nothing.
func wide(lo, hi *big.Int, c *rand.Rand) *big.Int {
	if lo == nil {
		lo = new(big.Int).Neg(new(big.Int).Lsh(bigOne, 66))
	}
	if hi == nil {
		hi = new(big.Int).Lsh(bigOne, 66)
	}
	span := new(big.Int).Sub(hi, lo)
	if span.Sign() <= 0 {
		return lo
	}
	if k := c.Intn(2 * span.BitLen()); k < span.BitLen() {
		if part := new(big.Int).Lsh(bigOne, uint(k)); part.Cmp(span) < 0 {
			span = part
		}
	}
	n := new(big.Int).Rand(c, span.Add(span, bigOne))
	if c.Intn(4) == 0 {
		return n.Sub(hi, n)
	}
	return n.Add(lo, n)
}

// endsOf are the least and the greatest value of the variable x that d leaves, each nil where no part of d says one.
func (q *hostAsk) endsOf(d *Prop, x string, at *hostBound) (lo, hi *big.Int) {
	switch d.K {
	case PAnd:
		for _, p := range d.Subs {
			l, h := q.endsOf(p, x, at)
			if l != nil && (lo == nil || l.Cmp(lo) > 0) {
				lo = l
			}
			if h != nil && (hi == nil || h.Cmp(hi) < 0) {
				hi = h
			}
		}
	case PCmp:
		is := func(e *Expr) bool { return e != nil && e.K == EVar && e.X == x }
		rel, other := d.Rel, d.R
		if is(d.R) {
			other = d.L
			rel = map[string]string{"lt": "gt", "le": "ge", "gt": "lt", "ge": "le", "eq": "eq"}[rel]
		} else if !is(d.L) {
			return nil, nil
		}
		n := q.number(other, at) // of the names around, and not of x
		if n == nil {
			return nil, nil
		}
		switch rel {
		case "lt":
			return nil, new(big.Int).Sub(n, bigOne)
		case "le":
			return nil, n
		case "gt":
			return new(big.Int).Add(n, bigOne), nil
		case "ge":
			return n, nil
		case "eq":
			return n, n
		}
	}
	return lo, hi
}

// overAll decides p, a ∀ or an ∃, over every value its domain has, where that is few.
func (q *hostAsk) overAll(p *Prop, at *hostBound) (holds, said bool) {
	lo, hi := q.endsOf(p.Subs[0], p.X, at)
	if lo == nil || hi == nil || new(big.Int).Sub(hi, lo).Cmp(big.NewInt(falseWide)) > 0 {
		if at == nil && p.K == PForall && q.r.law != nil { // a law of a function that is given: proven of the one that this run is given, or not known
			if of, closed := q.r.ofGiven(p); closed && q.r.law(of) {
				return true, true
			}
		}
		return false, false
	}
	all := true
	for n := new(big.Int).Set(lo); n.Cmp(hi) <= 0; n = new(big.Int).Add(n, bigOne) {
		q.r.step()
		there := &hostBound{x: p.X, n: n, next: at}
		d, ok := q.prop(p.Subs[0], there)
		if ok && !d {
			continue
		}
		h, ok2 := q.prop(p.Subs[1], there)
		if ok && ok2 && h == (p.K == PExists) {
			return h, true
		}
		all = all && ok && ok2
	}
	return p.K == PForall, all
}

// A FUNCTION THE PROGRAM IS GIVEN is one of these in a run, by its arguments: with laws of its own, `order.Preorder`, nothing drawn point by point would keep them. Whether this one does is proven, of the formula with it written out.
var givenFns = map[int][]*Expr{
	1: {evar(0), Const(0), Binary(ESub, Const(0), evar(0)), Binary(EAdd, evar(0), Const(1))},
	2: {Binary(ESub, evar(0), evar(1)), Binary(ESub, evar(1), evar(0)), Const(0), Binary(EAdd, evar(0), evar(1))},
}

func evar(k int) *Expr { return &Expr{K: EVar, X: strconv.Itoa(k)} }

// givenFn is the function that name is in this run, nil where it is none the program is given, of integers to an integer.
func (r *hostRun) givenFn(name string, n int) *Expr {
	fs := givenFns[n]
	if !strings.HasPrefix(name, "#arrow:") || len(fs) == 0 {
		return nil
	}
	p, ok := r.tg.Prims.Get(name)
	if !ok || !p.Pure || len(p.Args) != n || !r.ofIntegers(p.Result) {
		return nil
	}
	for _, t := range p.Args {
		if !r.ofIntegers(t) {
			return nil
		}
	}
	return fs[r.rnd(name, 0).Intn(len(fs))]
}

func (r *hostRun) ofIntegers(ty string) bool {
	_, _, ok := core.RangeEnds(r.tg.UnfoldType("", ty))
	return ok || ty == "int"
}

// givenAt is what that function answers of its arguments: where that is outside the set it answers in, it is not what the program was given, and the run is none.
func (r *hostRun) givenAt(name string, arg func(int) *big.Int, n int) *big.Int {
	var at *hostBound
	for k := 0; k < n; k++ {
		at = &hostBound{x: strconv.Itoa(k), n: arg(k), next: at}
	}
	y := (&hostAsk{r: r}).number(r.givenFn(name, n), at)
	p, _ := r.tg.Prims.Get(name)
	if lo, hi, _ := core.RangeEnds(r.tg.UnfoldType("", p.Result)); y == nil || lo != nil && y.Cmp(lo) < 0 || hi != nil && y.Cmp(hi) > 0 {
		r.none("the function given answers outside its set")
	}
	return y
}

// ofGiven is p with the functions given written out, and whether nothing of the run is left in it.
func (r *hostRun) ofGiven(p *Prop) (*Prop, bool) {
	closed := true
	var expr func(e *Expr) *Expr
	var prop func(p *Prop) *Prop
	expr = func(e *Expr) *Expr {
		if e == nil {
			return nil
		}
		g := *e
		g.L, g.R, g.Cond, g.Args = expr(e.L), expr(e.R), prop(e.Cond), nil
		m := map[string]*Expr{}
		for k, a := range e.Args {
			g.Args = append(g.Args, expr(a))
			m[strconv.Itoa(k)] = g.Args[k]
		}
		if e.K == ESym {
			if f := r.givenFn(e.X, len(e.Args)); f != nil {
				return f.at(m)
			}
			closed = false
		}
		closed = closed && e.K != EArg
		return &g
	}
	prop = func(p *Prop) *Prop {
		if p == nil {
			return nil
		}
		g := *p
		g.L, g.R, g.Subs = expr(p.L), expr(p.R), nil
		for _, s := range p.Subs {
			g.Subs = append(g.Subs, prop(s))
		}
		return &g
	}
	return prop(p), closed
}

// lawHolds is whether a closed formula is proven.
func lawHolds(tg *emit.Target, p *Prop) (yes bool) {
	f := &Func{Name: "#law", Body: &Region{T: TYield, Stmts: []Stmt{{Op: ORequire, Claim: &Claim{P: p, Of: "a law"}}}}}
	fits(func() {
		x := newProver(tg, f)
		x.asked = true
		yes = x.prove(f.Body, 0, p, nil) > 0
	})
	return yes
}

// known is an application of a function the run can compute: one of the logic, by its definition, or one that is given. is is false where it is neither.
func (q *hostAsk) known(e *Expr, at *hostBound) (x hval, ok, is bool) {
	spec := e.Spec
	for _, s := range q.r.specs { // in its own body it stands by its name
		if spec == nil && s.Name == e.X {
			spec = s
		}
	}
	if spec == nil {
		if q.r.givenFn(e.X, len(e.Args)) == nil {
			return x, false, false
		}
		as := make([]*big.Int, len(e.Args))
		for k, a := range e.Args {
			if as[k] = q.number(a, at); as[k] == nil {
				return x, false, true
			}
		}
		return hval{i: q.r.givenAt(e.X, func(k int) *big.Int { return as[k] }, len(as))}, true, true
	}
	if len(spec.Params) != len(e.Args) || spec.Body == nil || len(q.r.specs) > 400 {
		return x, false, true
	}
	var env *hostBound
	key := spec.Name
	for k, a := range e.Args {
		v, ok := q.expr(a, at)
		if !ok {
			return x, false, true
		}
		env = &hostBound{x: spec.Params[k], n: v.i, next: env, is: &v}
		if key != "" && v.i != nil && !v.tab {
			key += " " + v.i.String()
		} else {
			key = ""
		}
	}
	if y := q.r.knew[key]; y != nil {
		return hval{i: y}, true, true
	}
	q.r.step()
	q.r.specs = append(q.r.specs, spec)
	defer func() { q.r.specs = q.r.specs[:len(q.r.specs)-1] }()
	if spec.In != nil { // past its sets nothing is said of it
		if in, said := q.prop(spec.In, env); !in || !said {
			return x, false, true
		}
	}
	x, ok = q.expr(spec.Body, env)
	if ok && key != "" && x.i != nil {
		if q.r.knew == nil {
			q.r.knew = map[string]*big.Int{}
		}
		q.r.knew[key] = x.i
	}
	return x, ok, true
}

// valuesOf are the values s's claim is false at, in the program's names: what the function was given, and what the claim is of.
func (x *prover) valuesOf(r *hostRun, s *Stmt) string {
	var out []string
	var seen []string
	for _, v := range slices.Concat(x.f.Params, s.Args) {
		n := x.sourceName(v)
		if n == "" || strings.Contains(n, " ") || slices.Contains(seen, n) || len(out) == knownMax {
			continue
		}
		if t := valueText(r.env[v], x.f.Types[v]); t != "" {
			seen = append(seen, n)
			out = append(out, n+" = "+t)
		}
	}
	return strings.Join(out, ", ")
}

// valueText is a value as the program writes it, "" of one that is no number, truth or table of numbers.
func valueText(v hval, ty string) string {
	switch {
	case v.obj != nil || v.cell != nil:
		return ""
	case v.tab:
		var es []string
		for _, e := range v.arr {
			t := valueText(e, "int")
			if t == "" || e.tab {
				return ""
			}
			es = append(es, t)
		}
		return strings.TrimSuffix("array { "+strings.Join(es, ", ")+" }", ",  }")
	case ty == "bool":
		return strconv.FormatBool(v.b)
	case v.i != nil && v.text == nil && (v.key == "" || isInt(ty)):
		return v.i.String()
	}
	return ""
}

// newRun is a run of f that has not begun.
func newRun(tg *emit.Target, f *Func, seed uint64, near []*big.Int) *hostRun {
	return &hostRun{tg: tg, f: f, seed: seed, env: make([]hval, len(f.Types)), left: hostSteps, world: &hostGroup{world: true}, state: map[State]int32{}, said: map[string]hval{}, slots: map[string]hval{}, fns: map[V]*Stmt{},
		keeps: KeptFns(tg, f), pool: append([]*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(7)}, near...), open: map[V]bool{}}
}

// start gives the function what it is given.
func (r *hostRun) start() {
	for k, p := range r.f.Params {
		r.env[p] = r.thing(p, "p"+strconv.Itoa(k), r.world)
	}
	r.answer(r.f.Params, "entry", r.f.Body, 0)
}

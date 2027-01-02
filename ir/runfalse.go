package ir

import (
	"fmt"
	"math/big"
	"math/rand"
	"os"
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

// PlantSymbolsMadeUp answers a function in a claim with a value made up, as a run of the judge's own does (the same test).
var PlantSymbolsMadeUp bool

const (
	falseSteps   = 300000 // the statements of all the runs of a function's claims: a day that is wrong one year in 400 is met then
	falseJudge   = 30000  // and those the judge asks for (falseJudged)
	falseSlice   = 6000   // and of those made at once
	falseShare   = 5      // what a proof takes for each part that the runs take beside it
	falseWide    = 1024   // the values a ∀ is asked at
	falseIdle    = 60     // after so many runs that ask nothing, nothing is asked
	falseSeen    = 48     // the values nearest a claim that are asked of the prover
	falseEntries = 8      // of a table, those whose values are asked of the prover
	falseUnmet   = 8      // and after so many whose values are none the prover allows, that claim is left to it
)

// ranFalse is where a claim is false: the values, and which part of it, -1 where it has none.
type ranFalse struct {
	at   string
	part int
	sure bool // nothing in the run was drawn: it is what the program does
}

// runs are the runs of a function's claims, made a slice at a time: one before anything is sought, and the others WHILE A PROOF GOES ON, a fifth of its time, within a single question of arithmetic too. What is false then ends it. So who is right pays
// little for them; and all are made before a claim is refused.
//
// WHEN A SLICE IS MADE IS THE CLOCK'S, AND NOTHING ELSE IS: the runs are drawn from the function alone, one after another, and asked of every claim that a proof is owed, whatever has been proven by then, since a claim proven is false in none. So the
// refusal and its values are the same whenever they are made.
type runs struct {
	x     *prover
	left  map[*Claim]bool // the claims not found false
	unmet map[*Claim]int  // how many runs were false at one with values that cannot be
	asker *prover         // the one that is asked whether they can
	no    map[*Claim]ranFalse
	near  []*big.Int
	laws  map[string]bool // whether a closed law is proven
	seed  uint64          // of the last run
	steps int             // what the runs may still take
	idle  int             // how many said nothing of any claim since one did
	one   bool            // one that is false refuses the program, whatever the others are
	now   *Claim          // what is being proven
	began time.Time
	spent time.Duration // by the runs, since then
	busy  bool
}

func newRuns(x *prover) *runs {
	u := &runs{x: x, left: map[*Claim]bool{}, unmet: map[*Claim]int{}, no: map[*Claim]ranFalse{}, near: []*big.Int{big.NewInt(3)}, laws: map[string]bool{}, steps: falseSteps, one: x.f.Every == nil && !x.f.Unsaid, began: time.Now()}
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed && !s.Claim.Asked && !s.Claim.Unsought && s.Claim.Memory == 0 {
				u.left[s.Claim] = true
			}
		}
	})
	if len(u.left) == 0 || PlantClaimsUnrun || faultElsewhere() {
		return nil
	}
	constantsOf(x.f.Body, func(n int64) {
		if len(u.near) < 64 {
			u.near = append(u.near, big.NewInt(n))
		}
	})
	return u
}

// faultElsewhere is whether a rule other than those of the runs is planted with its fault. No run is made then: what such a rule wrongly proves is false, and a run that says so first
// would hide that nothing else does.
func faultElsewhere() bool {
	on := core.ActivePlants()
	if on == "" {
		return false
	}
	for _, p := range strings.Split(on, ",") {
		if !ofTheRuns[p] {
			return true
		}
	}
	return false
}

var ofTheRuns = map[string]bool{
	"ir.PlantConstantsGuessed": true, "ir.PlantUnsaidBelieved": true, "ir.PlantSymbolsMadeUp": true, "ir.PlantSettledOutside": true, "ir.PlantUnmetRefuses": true,
	"ir.PlantProvenElsewhereUnread": true, "ir.PlantBrokenLawUnsaid": true, "ir.PlantNameOfTwo": true, "eval.PlantDefinitionUnnamed": true,
	"ir.PlantFirstFalseSaid": true, "eval.PlantUntoldExplained": true, "ir.PlantTextsSaidAsNumbers": true, // what a refusal costs, and nothing is proven by them
}

// done is whether no run is left to make.
func (u *runs) done() bool {
	return u.steps <= 0 || len(u.left) == 0 || u.idle >= falseIdle || len(u.no) > 0 && (u.one || len(u.x.f.Params) == 0)
}

// slice makes the runs that come next, of so many statements in all.
func (u *runs) slice(steps int) {
	from := time.Now()
	u.busy = true
	for steps > 0 && !u.done() {
		u.seed++
		r := newRun(u.x.tg, u.x.f, u.seed, u.near)
		r.asks, r.law, r.left = u.left, u.law, hostSteps
		if len(u.x.f.Params) == 0 { // it has little to draw, and is one run mostly: each goes twice as far as the last
			r.left <<= min(u.seed-1, 5)
		}
		was := r.left
		runSaid(r)
		took := was - max(r.left, 0) + 20
		steps, u.steps = steps-took, u.steps-took
		if u.idle++; r.decided > 0 {
			u.idle = 0
		}
		if r.no != nil && !u.meets(r) {
			if u.unmet[r.no.Claim]++; u.unmet[r.no.Claim] >= falseUnmet {
				delete(u.left, r.no.Claim)
			}
		} else if r.no != nil {
			u.no[r.no.Claim] = ranFalse{u.x.valuesOf(r, r.no), r.part, !r.drew}
			delete(u.left, r.no.Claim)
		}
	}
	u.busy = false
	u.spent += time.Since(from)
}

// PlantUnmetRefuses refuses a claim that a run is false at, whatever is known there of the run's values (TestARunSaysNothingOfWhatItCannotCheck).
var PlantUnmetRefuses bool

// meets is whether the values of r, where it is false, are ones that what is known there allows.
//
// A RUN KNOWS A PROGRAM BY WHAT ITS STATEMENTS SAY, AND THE PROVER BY MORE: that the entries of a table a host wrote are in the set it is declared to write, that what 'some holds is
// in its set where the tag is 'some's. Each such fact told to the run by itself would leave the next one out. So the two are asked to agree: the numbers of the run that are seen
// from this point are given to it, and where no more follows than that this cannot be, it is no value of the program's.
func (u *runs) meets(r *hostRun) (yes bool) {
	if PlantUnmetRefuses {
		return true
	}
	if u.asker == nil {
		u.asker = newProver(u.x.tg, u.x.f)
		u.asker.asked = true
		u.asker.claimSteps()
	}
	y, s := u.asker, r.no
	at, ok := y.claimAt[s]
	if !ok {
		return false
	}
	var args []V
	var not *Prop
	y.within(func() {
		seen := visible(u.x.f, s)
		args = slices.Clone(s.Args) // which the claim speaks of by their places
		for _, a := range seen[max(0, len(seen)-falseSeen):] {
			if !slices.Contains(args, a) {
				args = append(args, a)
			}
		}
		var are []*Prop
		is := func(e *Expr, v hval, ty string) {
			if n := r.numberOf(v, ty); n != nil {
				are = append(are, Cmp("eq", e, &Expr{K: EConst, N: n}))
			}
		}
		for k, a := range args {
			e, v, ty := &Expr{K: EArg, I: k}, r.env[a], r.f.Types[a]
			if is(e, v, ty); !v.tab {
				continue
			}
			are = append(are, Cmp("eq", &Expr{K: ELen, L: e}, Const(int64(len(v.arr)))))
			for i := 0; i < min(len(v.arr), falseEntries); i++ {
				is(Binary(EAt, e, Const(int64(i))), v.arr[i], elemType(ty))
			}
		}
		not = Neg(&Prop{K: PAnd, Subs: are})
		yes = len(are) == 0 || y.prove(at.r, at.at, not, args) == 0
	})
	if !yes {
		return false
	}
	y.within(func() { // nor may the claim follow from them: the run would have computed it otherwise than the prover reads it
		yes = y.prove(at.r, at.at, &Prop{K: POr, Subs: []*Prop{not, s.Claim.P}}, args) == 0
	})
	return yes
}

// visible are the values that may be spoken of at s, in the order they are made.
func visible(f *Func, s *Stmt) (out []V) {
	var in func(b *Region, seen []V) bool
	in = func(b *Region, seen []V) bool {
		for ; b != nil; b = b.Else {
			seen = append(seen[:len(seen):len(seen)], b.Params...)
			for _, pi := range b.Pis {
				seen = append(seen, pi.V)
			}
			for i := range b.Stmts {
				q := &b.Stmts[i]
				if q == s {
					out = seen
					return true
				}
				for _, c := range q.Sub {
					if in(c, seen) {
						return true
					}
				}
				seen = append(seen, q.Res...)
			}
			if b.T != TBranch {
				break
			}
			if in(b.Then, seen) {
				return true
			}
		}
		return false
	}
	in(f.Body, f.Params)
	return out
}

// elemType is the type of an entry of a table of type ty.
func elemType(ty string) string {
	if e := core.ArrayElem(ty); e != "" {
		return e
	}
	return strings.TrimPrefix(ty, "buffer ")
}

// numberOf is the number that v is, nil where it is none.
func (r *hostRun) numberOf(v hval, ty string) *big.Int {
	if v.tab || v.obj != nil || v.cell != nil || v.text != nil || r.tg.ValueType(ty) == "f64" || !r.ofIntegers(ty) && !isInt(ty) {
		return nil
	}
	return v.i
}

// law is whether a closed formula is proven.
func (u *runs) law(p *Prop) bool {
	key := p.Show(func(int) string { return "?" })
	is, asked := u.laws[key]
	if !asked {
		is = lawHolds(u.x.tg, p)
		u.laws[key] = is
	}
	return is
}

// PlantBrokenLawUnsaid asks a ∀ over more values than are tried of none, so that a law the function given breaks is not known to be, and what rests on it is refused in its place (TestAFalseClaimIsRunFirst).
var PlantBrokenLawUnsaid bool

// everFalse is whether no run finds claim c to hold, of those that say.
func (u *runs) everFalse(c *Claim) bool {
	u.steps = falseSlice
	for u.steps > 0 {
		u.seed++
		r := newRun(u.x.tg, u.x.f, u.seed, u.near)
		r.asks, r.law, r.left = map[*Claim]bool{c: true}, u.law, hostSteps
		was := r.left
		runSaid(r)
		if u.steps -= was - max(r.left, 0) + 20; r.held > 0 {
			return false
		}
	}
	return true
}

// found are the claims a run is false at, after a slice of so many statements more. One that refuses the program ends its proof.
func (u *runs) found(steps int) map[*Claim]ranFalse {
	u.slice(steps)
	if u.x.Stats.no, u.x.Stats.runs = u.no, u; len(u.no) > 0 && u.one {
		panic(ranOut{})
	}
	return u.no
}

// look makes a slice where the proof has gone on for long enough, and ends that of a claim that is false.
func (u *runs) look() {
	if u == nil || u.busy || u.done() || time.Since(u.began) < falseShare*u.spent+10*time.Millisecond {
		return
	}
	if _, ran := u.found(falseSlice)[u.now]; ran {
		panic(ranOut{})
	}
}

// falseJudged asks, where the second judge is asked of (hostrun.go), that no run is false at a claim that is proven: the one or the other is wrong then, and a right program would be refused where the clock had the run come first. So what the proof
// left of the runs is made once it is done, and a claim that a run ended is proven whole.
//
// A tenth of the runs is made, the first, of few numbers and small, where the claims called false that this was made to find were; and all of them where ORO_FALSE is "whole", which a night's check says: made in every compile of the corpus they took as long as
// the compiles did.
//
// NOTHING ELSE IS PROVEN TWICE: every claim was, to have both, and the sweep of the corpus took as long again.
func falseJudged(tg *emit.Target, f *Func, st *ProveStats, open []*Stmt) error {
	if !HostsOn || len(f.spared) > 0 {
		return nil
	}
	u := st.runs
	if u == nil {
		if u = newRuns(newProver(tg, f)); u == nil {
			return nil
		}
	}
	for _, s := range open {
		delete(u.left, s.Claim)
	}
	if made := falseSteps - u.steps; os.Getenv("ORO_FALSE") != "whole" {
		u.slice(falseJudge - made)
	} else {
		u.slice(u.steps)
	}
	for s := range f.owing() {
		if no, ran := u.no[s.Claim]; ran {
			if slices.Contains(open, s) {
				if _, left := proveWith(tg, f, s, false, nil); len(left) > 0 {
					continue
				}
			}
			return hostsFound(f.Name, "false", int(u.seed), &Judged{fmt.Errorf("%s: %s is proven, and a run is false at %s", f.at(s), s.Claim.P.Show(func(i int) string { return fmt.Sprintf("%%%d", s.Args[i]) }), no.at)})
		}
	}
	return hostsFound(f.Name, "false", int(u.seed), nil)
}

// owing are the statements of f's claims, in the order of its text.
func (f *Func) owing() func(func(*Stmt) bool) {
	return func(yield func(*Stmt) bool) {
		more := true
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; more && s.Op == ORequire && s.Claim != nil {
					more = yield(s)
				}
			}
		})
	}
}

// falseFirst are the claims of a proof that was ended: those a run is false at, and then every other, which nothing is said of.
func (u *runs) falseFirst() []*Stmt {
	u.x.Stats.of = u.x
	u.x.claimSteps()
	var out []*Stmt
	for _, first := range []bool{true, false} {
		u.x.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != ORequire || s.Claim == nil || s.Claim.Assumed {
					continue
				}
				if _, ran := u.x.Stats.no[s.Claim]; ran == first {
					out = append(out, s)
				}
			}
		})
	}
	return out
}

// claimSteps says where each claim stands.
func (x *prover) claimSteps() {
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil {
				x.claimAt[s] = step{r, i}
			}
		}
	})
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

// quickSource is a source of numbers that is one word (Steele, Lea and Flood 2014, SplitMix).
type quickSource struct{ at uint64 }

func (s *quickSource) Seed(n int64) { s.at = uint64(n) }
func (s *quickSource) Int63() int64 { return int64(s.Uint64() >> 1) }
func (s *quickSource) Uint64() uint64 {
	s.at += 0x9e3779b97f4a7c15
	z := s.at
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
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
		if r.decided++; h {
			r.held++
		}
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

// some are values between lo and hi, of a domain with too many to try each.
func (q *hostAsk) some(lo, hi *big.Int) (out []*big.Int) {
	if PlantBrokenLawUnsaid {
		return nil
	}
	c := q.r.rnd("some", 0)
	from := []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(-1), big.NewInt(7), lo, hi, wide(lo, hi, c), wide(lo, hi, c)}
	for _, n := range from {
		if n != nil && (lo == nil || lo.Cmp(n) <= 0) && (hi == nil || n.Cmp(hi) <= 0) {
			out = append(out, n)
		}
	}
	return out
}

// overAll decides p, a ∀ or an ∃, over every value its domain has, where that is few.
func (q *hostAsk) overAll(p *Prop, at *hostBound) (holds, said bool) {
	lo, hi := q.endsOf(p.Subs[0], p.X, at)
	if lo == nil || hi == nil || new(big.Int).Sub(hi, lo).Cmp(big.NewInt(falseWide)) > 0 {
		for _, n := range q.some(lo, hi) { // one that breaks it is enough
			q.r.step()
			there := &hostBound{x: p.X, n: n, next: at}
			if d, ok := q.prop(p.Subs[0], there); !ok || !d {
				continue
			}
			if h, ok := q.prop(p.Subs[1], there); ok && h == (p.K == PExists) {
				return h, true
			}
		}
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
	if e.Spec == nil && len(e.Args) == 2 && bitwise(e.X) && !PlantSymbolsMadeUp {
		a, b := q.number(e.Args[0], at), q.number(e.Args[1], at)
		if a == nil || b == nil {
			return x, false, true
		}
		return hval{i: map[Op]func(z, x, y *big.Int) *big.Int{OAnd: (*big.Int).And, OOr: (*big.Int).Or, OXor: (*big.Int).Xor}[LanguageOp[e.X]](new(big.Int), a, b)}, true, true
	}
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

// valuesOf are the values s's claim is false at, in the program's names: what the function was given, what the claim is of, and which round of a loop that is computed from.
func (x *prover) valuesOf(r *hostRun, s *Stmt) string {
	var given, out []string
	var seen []string
	now := len(x.f.Params) + len(s.Args)
	after := strings.Contains(s.Claim.Say, NotKept) && !PlantMomentsMixed
	for k, v := range slices.Concat(x.f.Params, s.Args, x.roundsOf(s)) {
		n := x.sourceName(v)
		if after && k == now { // what the claim reads is what `again` was given, and these were before it
			given, out = out, nil
		}
		if n == "" || strings.Contains(n, " ") || slices.Contains(seen, n) || len(out) == knownMax {
			continue
		}
		if e := elemOf(x.f.Types[v]); r.env[v].tab && e != "bool" && !isInt(e) && !PlantTextsSaidAsNumbers { // a text here is a number that tells it from another, and none a program writes
			seen = append(seen, n)
			out = append(out, fmt.Sprintf("len(%s) = %d", n, len(r.env[v].arr)))
		} else if t := valueText(r.env[v], x.f.Types[v]); t != "" {
			seen = append(seen, n)
			out = append(out, n+" = "+t)
		}
	}
	if given != nil && len(out) > 0 {
		out[0] = "after the round where " + out[0]
	}
	return strings.Join(append(given, out...), ", ")
}

// NotKept is what is said of a loop's invariant that an `again` breaks.
const NotKept = "it is not kept by every `again`"

// PlantMomentsMixed says what `again` was given and what the round before it began with as the values of one moment: `s = 21, i = 6` of a sum that is 15 when i is 6 (TestAFalseInvariantIsRefusedWhereItIsWritten).
var PlantMomentsMixed bool

// roundsOf are the variables of loops that what s's claim is of is computed from.
func (x *prover) roundsOf(s *Stmt) (out []V) {
	if PlantRoundUnsaid {
		return nil
	}
	of := map[V]bool{}
	x.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if q := &r.Stmts[i]; q.Op == OLoop {
				for _, v := range q.Sub[0].Params {
					of[v] = true
				}
			}
		}
	})
	seen := map[V]bool{}
	for from := slices.Clone(s.Args); len(from) > 0; from = from[1:] {
		v := x.rootOf(from[0])
		if seen[v] {
			continue
		}
		seen[v] = true
		if of[v] {
			out = append(out, v)
		} else if d := x.def[v]; d != nil {
			from = append(from, d.Args...)
		}
	}
	return out
}

// PlantTextsSaidAsNumbers writes a table of texts by the numbers that stand for them, as before (TestAFalseClaimIsRunFirst; the book's finding 405).
var PlantTextsSaidAsNumbers bool

// PlantRoundUnsaid says the values a claim is of and not which round it was (TestAFalseClaimIsRunFirst).
var PlantRoundUnsaid bool

// valueText is a value as the program writes it, "" of one that is no number, truth or table of numbers.
func valueText(v hval, ty string) string {
	switch {
	case v.obj != nil || v.cell != nil:
		return ""
	case v.tab:
		var es []string
		of := elemOf(ty)
		if PlantTextsSaidAsNumbers {
			of = "int"
		}
		for _, e := range v.arr {
			t := valueText(e, of)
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

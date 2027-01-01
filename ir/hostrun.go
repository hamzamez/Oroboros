package ir

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/big"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A RUN AGAINST A HOST THAT PROMISES NO MORE THAN ITS DECLARATIONS SAY (middle-research §8 item 3): the second judge of the order of things, which stays when the old rules go. The function is run, its host made up.
// An object holds when it last changed, and by what; a call changes what its declaration does not say it leaves, and answers anything that its `ensure` allows, the same to the same question while nothing asked of has
// changed. A value that shows a part of an object, as a table a host answers does, holds of what, and when it was made.
//
// THE RUN STOPS at three things, and each is a wrong program or a wrong compiler: a statement that reads a value whose object has changed since; one whose named state (states.go) is older than what is there; and a claim
// said proven and false here. What it reads of the names is when each state was made. It shares with the rules it judges the declarations' own words (emit/signature.go) and none of their reasoning: no closure over names,
// no fixed point, no question of what may reach what but by what was given to what.
//
// What it does not model it answers with a guess, and from there on it believes no claim is false. A run whose host can find no answer its promises allow is no run.

// PlantConstantsGuessed makes up what a table of constants holds, as before (TestAFalseClaimIsRunFirst).
var PlantConstantsGuessed bool

// hostRuns is how many hosts a function is run against where ORO_RUN gives no number, and hostSteps the statements of a run.
const (
	hostRuns  = 24
	hostSteps = 6000
	hostLong  = 1 << 14 // the longest table
)

// hostStop is what a run found; hostNone is a run that says nothing.
type hostStop struct{ why string }
type hostNone struct{}

// hostEnd is a run whose host did not come back, as `exit` does not.
type hostEnd struct{}

type hostObj struct {
	changed int32
	times   int // how often, which with how it was made is what it is called
	by      *Stmt
	of      *hostGroup
}

// hostGroup is the objects of which one may reach another; world is what others may reach.
type hostGroup struct {
	in    []*hostObj
	world bool
	holds []*hostObj // the tables of numbers or texts one of them keeps
}

type hostLie struct {
	of *hostObj
	at int32
}

// hval is a value of the run: a number, a truth, a table, a thing of the host's.
type hval struct {
	i    *big.Int
	b    bool
	tab  bool
	arr  []hval
	obj  *hostObj // the thing itself
	mem  *hostObj // a table's own storage, once an object keeps it
	lies []hostLie
	cell *hval
	key  string  // what it is, for a host to answer the same of the same
	text *string // a text the program writes
	of   []hval  // the texts it joins
}

type hostRun struct {
	tg    *emit.Target
	f     *Func
	seed  uint64
	env   []hval
	tick  int32
	left  int
	world *hostGroup
	state map[State]int32
	said  map[string]hval
	names []string // of said, in order
	slots map[string]hval
	fns   map[V]*Stmt
	keeps map[V]bool // the functions the host keeps
	kept  []*Stmt
	pool  []*big.Int // the numbers its host draws near
	drawn bool       // the pool is given, and no run adds to it
	guess bool
	calls int
	open  map[V]bool // what a call answers, not chosen yet
	told  []string   // what is seen outside, in order
	inFn  int
	// claims has claims judged: once they are proven, and before they are gone
	claims bool
	into   bool            // a call of the program's own is run, and nothing of its answer made up
	base   int32           // when the function the run is in began
	after  *Func           // the body whose call was last, while what is known of its answer is said
	given  bool            // that function was called in the run, and what it takes as known is of what it was given
	false_ map[*Claim]bool // questions this run says no to, where they are asked of it (counters)
	at     *Stmt           // where the run is
	// asks are claims asked before they are proven, decided how many of them the run could say, and no the one it is false at (runfalse.go)
	asks    map[*Claim]bool
	decided int
	no      *Stmt
	part    int
	drew    bool                // something was made up
	held    int                 // of those it said, how many held
	law     func(p *Prop) bool  // whether a closed law is proven
	specs   []*Spec             // the functions of the logic being computed
	knew    map[string]*big.Int // what they were of integers
}

// HostsOn has every function run against made-up hosts as it is compiled; ORO_RUN sets it, and as "judge:FILE" has what each run found written there and nothing refused.
var HostsOn = os.Getenv("ORO_RUN") != ""

// hosts is how many: ORO_RUN's number, or ORO_HOSTS's beside a judge's file.
var hosts = func() uint64 {
	for _, e := range []string{"ORO_RUN", "ORO_HOSTS"} {
		if n, err := strconv.ParseUint(os.Getenv(e), 10, 16); err == nil && n > 1 {
			return n
		}
	}
	return hostRuns
}()

// PlantHostWordUnread judges claims after a promise of the host's that has no reading here, as if it had made none (TestAHostSaysNoMore).
var PlantHostWordUnread bool

// PlantHostKind makes the host one that changes nothing it is given (TestAHostSaysNoMore).
var PlantHostKind bool

// hostJudged runs f against made-up hosts where that is asked, and is what one of them found.
func hostJudged(tg *emit.Target, f *Func, when string) error {
	if !HostsOn || len(f.spared) > 0 { // or asked of a program with a call left out, to say what a refusal rests on (ended.go)
		return nil
	}
	var err error
	ran := 0
	for seed := uint64(1); seed <= hosts && err == nil; seed++ {
		_, r, e := runInto(tg, f, seed, when == "proven", when != "moved")
		if err = e; r {
			ran++
		}
	}
	return hostsFound(f.Name, when, ran, err)
}

// hostsFound is err, or nothing where what the runs found is written down.
func hostsFound(name, when string, ran int, err error) error {
	log, ok := strings.CutPrefix(os.Getenv("ORO_RUN"), "judge:")
	if !ok {
		return err
	}
	w, e := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if e != nil {
		return e
	}
	defer w.Close()
	fmt.Fprintf(w, "%s\t%s\t%t\t%s\t%d\t%v\n", when, core.ActivePlants(), err != nil, name, ran, err)
	return nil
}

// counters are the questions of f that a run of it says no to. A question is asked of the prover to know whether it is so of every run, and one that is not is what takes it longest, for it seeks to the end: `gcd(a, b) <= a` took seconds, and
// gcd(0, 7) is 7. So a run may only take a question away (Ernst et al. 2001, and the guess and the check of Sharma et al. 2013), and what is left is proven as before.
func counters(tg *emit.Target, f *Func) map[*Claim]bool {
	no := map[*Claim]bool{}
	for seed, runs, steps := uint64(1), 0, 0; runs < counterRuns && steps < counterSteps; seed++ {
		n, left := len(no), 0
		func() {
			defer func() { recover() }() // a run that cannot go on says nothing
			r, _, _ := runAsking(tg, f, seed, false, nil, no)
			left = max(r.left, 0)
		}()
		// a program that builds its tables for all the statements a run has comes no nearer to the question the next time: a second of graph/hills' compile (runends-2027-01-01)
		if runs, steps = runs+1, steps+hostSteps-left; len(no) > n {
			runs, steps = 0, 0
		}
	}
	return no
}

const (
	counterRuns  = 12            // after how many runs that say nothing new the rest is left to the prover
	counterSteps = 2 * hostSteps // and after how many statements of them
)

// JUDGED IS WHAT A RUN FOUND: a fault of the compiler's and none of the program's. So it ends the compile, where a claim that does not follow has the body it is of opened at its calls (eval/bodies.go). Until 2026-12-28 a run's stop opened
// them too, and said nothing: in the check, where the runs are, 62 programs were compiled otherwise than for who uses them, and what the runs would have found of those bodies nobody was told (judgeopens-2026-12-28).
type Judged struct{ err error }

func (j *Judged) Error() string { return j.err.Error() }
func (j *Judged) Unwrap() error { return j.err }

// KeepWritten keeps f, a body whose claims are about to be asked, for the runs of who calls it.
func KeepWritten(tg *emit.Target, f *Func) {
	if !HostsOn {
		return
	}
	g := f.Clone()
	calleeMu.Lock()
	defer calleeMu.Unlock()
	reg := regOf(tg)
	if reg.written == nil {
		reg.written = map[string]*Func{}
	}
	reg.written[g.Name] = g
}

// PlantBodyAnswerMade has the run make up what a function of the program answers, as before (TestARunGoesIntoABody).
var PlantBodyAnswerMade bool

// callee is the body that s calls, where the run goes into one.
func (r *hostRun) callee(s *Stmt) *Func {
	if !r.into || PlantBodyAnswerMade {
		return nil
	}
	calleeMu.Lock()
	g := regOf(r.tg).written[s.Name]
	calleeMu.Unlock()
	if g == nil || len(g.Params) != len(s.Args) || len(g.Results) != len(s.Res) {
		return nil
	}
	return g
}

// enter runs g, a body of the program, given what s gives it. What g takes as known of that was found true of every call of it, so it is asked here and not drawn.
func (r *hostRun) enter(s *Stmt, g *Func) {
	env := make([]hval, len(g.Types))
	for k, p := range g.Params {
		env[p] = r.env[s.Args[k]]
	}
	was := *r
	r.f, r.env, r.state, r.fns, r.keeps, r.kept, r.open, r.base, r.given, r.calls, r.after = g, env, map[State]int32{}, map[V]*Stmt{}, KeptFns(r.tg, g), nil, map[V]bool{}, r.tick, true, 0, nil
	out := r.region(g.Body).args
	r.f, r.env, r.state, r.fns, r.keeps, r.kept, r.open, r.base, r.given, r.calls, r.at = was.f, was.env, was.state, was.fns, was.keeps, was.kept, was.open, was.base, was.given, was.calls+1, s
	for k, v := range s.Res {
		r.env[v] = out[k]
	}
	r.after = g
}

// runAgainst runs f once: whether the run came to its end, and what it found.
func runAgainst(tg *emit.Target, f *Func, seed uint64, claims bool, pool []*big.Int) (r *hostRun, ran bool, err error) {
	return runAsked(tg, f, seed, claims, pool, nil, false)
}

func runInto(tg *emit.Target, f *Func, seed uint64, claims, into bool) (r *hostRun, ran bool, err error) {
	return runAsked(tg, f, seed, claims, nil, nil, into)
}

func runAsking(tg *emit.Target, f *Func, seed uint64, claims bool, pool []*big.Int, no map[*Claim]bool) (r *hostRun, ran bool, err error) {
	return runAsked(tg, f, seed, claims, pool, no, false)
}

func runAsked(tg *emit.Target, f *Func, seed uint64, claims bool, pool []*big.Int, no map[*Claim]bool, into bool) (r *hostRun, ran bool, err error) {
	r = newRun(tg, f, seed, pool)
	r.false_, r.claims, r.into, r.drawn = no, claims, into, pool != nil
	defer func() {
		switch x := recover().(type) {
		case nil:
		case hostEnd:
			ran = true
		case hostNone:
			ran = false
		case hostStop:
			ran, err = true, &Judged{fmt.Errorf("a run against a host: %s", x.why)}
		default:
			panic(fmt.Sprintf("%v at %s: %s", x, f.at(r.at), fmt.Sprint(r.at.Op, r.at.Name, r.at.Args, r.at.Res)))
		}
	}()
	r.start()
	for _, v := range r.region(f.Body).args {
		r.told = append(r.told, "answers "+r.is(v))
	}
	return r, true, nil
}

// hostTold is what was told outside in a run, whether to its end, and whether it was a run at all. What it guessed is the same in another of the same statements.
type hostTold struct {
	said      []string
	whole, ok bool
}

// hostTolds are those of each host, and the numbers they drew near: the same for what is left of the body, which may have lost one.
type hostTolds struct {
	of   []hostTold
	near []*big.Int
}

// Told is what running a body tells the outside, against each of the hosts, in order: what taking a statement out may not change, nor moving one.
func (b *Builder) Told(params []V, body *Region) *hostTolds {
	if !HostsOn {
		return nil
	}
	near := []*big.Int{big.NewInt(3)}
	constantsOf(body, func(n int64) { near = append(near, big.NewInt(n)) })
	return &hostTolds{b.told(params, body, near), near}
}

func constantsOf(r *Region, yield func(int64)) {
	r.walkStmts(func(s *Stmt) {
		if s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt {
			yield(s.Lit.Int)
		}
		for _, b := range s.Sub {
			constantsOf(b, yield)
		}
	})
}

func (b *Builder) told(params []V, body *Region, near []*big.Int) (out []hostTold) {
	f := &Func{Params: params, Types: make([]string, b.l.nv), Body: cloneRegion(body), makes: b.sorts}
	typeFunc(b.tg, f, b.decl, b.declared())
	for seed := uint64(1); seed <= hosts; seed++ {
		r, ran, err := runAgainst(b.tg, f, seed, false, near)
		out = append(out, hostTold{r.told, r.left >= 0, ran && err == nil})
	}
	return out
}

// ToldStill asks that what is left of the body tells what it told.
func (b *Builder) ToldStill(name string, was *hostTolds, params []V, body *Region) error {
	if was == nil {
		return nil
	}
	var err error
	ran := 0
	for k, is := range b.told(params, body, was.near) {
		old := was.of[k]
		if !old.ok || !is.ok {
			continue
		}
		ran++
		n := min(len(old.said), len(is.said))
		if old.whole && is.whole {
			n = max(len(old.said), len(is.said))
		}
		for i := 0; i < n && err == nil; i++ {
			a, z := "nothing", "nothing"
			if i < len(old.said) {
				a = old.said[i]
			}
			if i < len(is.said) {
				z = is.said[i]
			}
			if a != z {
				err = &Judged{fmt.Errorf("a run against a host: %s told it %s, and with statements taken out %s", name, a, z)}
			}
		}
	}
	return hostsFound(name, "pruned", ran, err)
}

func (r *hostRun) stop(s *Stmt, format string, args ...any) {
	panic(hostStop{fmt.Sprintf("%s: (%s %s) %s", r.f.at(s), s.Op, s.Name, fmt.Sprintf(format, args...))})
}

// rnd is the host's choice at a question, the same for the same.
func (r *hostRun) rnd(key string, try int) *rand.Rand {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d %s %d", r.seed, key, try)
	return rand.New(&quickSource{h.Sum64()}) // thousands of runs, and a source of the library's own is 600 words to begin
}

// ---- objects

func (r *hostRun) object(g *hostGroup) *hostObj {
	if g == nil {
		g = &hostGroup{}
	}
	o := &hostObj{of: g}
	g.in = append(g.in, o)
	return o
}

func (r *hostRun) join(a, b *hostGroup) *hostGroup {
	if a == nil || b == nil || a == b {
		if a == nil {
			return b
		}
		return a
	}
	if b.world {
		a, b = b, a
	}
	for _, o := range b.in {
		o.of = a
	}
	a.in, a.holds = append(a.in, b.in...), append(a.holds, b.holds...)
	b.in, b.holds = nil, nil
	return a
}

func (r *hostRun) changes(g *hostGroup, s *Stmt) {
	for _, o := range g.in {
		o.changed, o.by, o.times = r.tick, s, o.times+1
	}
}

// things are the groups of the host's things in v.
func (v *hval) things(out []*hostGroup) []*hostGroup {
	if v.obj != nil {
		out = append(out, v.obj.of)
	}
	for k := range v.arr {
		out = v.arr[k].things(out)
	}
	if v.cell != nil {
		out = v.cell.things(out)
	}
	return out
}

// lying are what v shows a part of, and when.
func (v *hval) lying(out []hostLie) []hostLie {
	out = append(out, v.lies...)
	for k := range v.arr {
		out = v.arr[k].lying(out)
	}
	return out
}

func (r *hostRun) object1(ty string) bool { return r.tg.Object(ty) && !strings.HasPrefix(ty, "array ") }

// thing is a value of v's type, of which nothing is known.
func (r *hostRun) thing(v V, key string, g *hostGroup) hval {
	return r.make(r.f.Types[v], key, g, r.rnd(key, 0))
}

func (r *hostRun) make(ty, key string, g *hostGroup, c *rand.Rand) hval {
	r.drew = true
	key = brief(key)
	x := hval{key: key}
	fs := r.fields(ty)
	switch {
	case ty == "bool":
		x.b = c.Intn(2) == 0
	case core.IsCell(ty):
		y := r.make(core.CellElem(ty), key+"*", g, c)
		x.cell, x.obj = &y, r.object(g)
	case strings.HasPrefix(ty, "array "), strings.HasPrefix(ty, "buffer "):
		x.tab = true
		e := core.ArrayElem(ty)
		if e == "" {
			e = strings.TrimPrefix(ty, "buffer ")
		}
		x.arr = r.entries(c.Intn(4), e, key, g, c)
	case len(fs) > 0:
		name, _, _ := r.tg.CStruct(ty)
		lay, err := r.tg.Layout(name)
		for k, l := range fs {
			y := r.make(core.CLeafType(l.Type), key+"."+l.PathOf(), g, c)
			if err == nil && k < len(lay.Leaves) && lay.Leaves[k].Inline > 0 && !PlantInlineOfAnyLength {
				y.arr = r.entries(int(lay.Leaves[k].Inline)*max(1, len(lay.Leaves[k].Rows)), core.ArrayElem(l.Type), y.key, g, c)
			}
			x.arr = append(x.arr, y)
		}
	case r.object1(ty):
		x.obj = r.object(g)
	default:
		if lo, hi, ok := core.RangeEnds(r.tg.UnfoldType("", ty)); ok {
			x.i = r.number(lo, hi, c)
		} else if ty == core.U64Type && !PlantAnyWordIsSigned {
			x.i = r.number(new(big.Int), new(big.Int).SetUint64(math.MaxUint64), c)
		} else if ty == "int" || ty == core.U64Type || ty == core.BigType {
			x.i = r.number(nil, nil, c)
		} else {
			x.i = big.NewInt(int64(c.Intn(3))) // a text, a double, an error: which one
		}
	}
	return x
}

// entries are the n of a table made up.
func (r *hostRun) entries(n int, elem, key string, g *hostGroup, c *rand.Rand) (out []hval) {
	for k := n; k > 0; k-- {
		out = append(out, r.make(elem, key+"."+strconv.Itoa(k), g, c))
	}
	return out
}

// PlantInlineOfAnyLength makes a struct's own table, `CHAR szDevice[32]`, of a few entries as any other, as before (TestAStructsTableIsAsLongAsDeclared).
var PlantInlineOfAnyLength bool

// fields are the parts of a C struct, WHICH IS THE PRODUCT OF THEM: the thing one names is no part of a number beside it. One value stood for a whole struct, and every field read of it was that, so a VARIANT's
// second word, a number, was read as a thing the call that gives its first had changed (laws-2026-12-28). PlantStructIsOneThing.
func (r *hostRun) fields(ty string) []core.Leaf {
	_, rec, ok := r.tg.CStruct(ty)
	if !ok || PlantStructIsOneThing {
		return nil
	}
	ls := slices.Clone(core.LeavesOf(rec))
	for i, t := range r.tg.StoredLeaves(rec) {
		ls[i].Type = t
	}
	return ls
}

// PlantStructIsOneThing has a run hold one thing for a struct, as before (TestAStructsNumberIsNoThing).
var PlantStructIsOneThing bool

// PlantAnyWordIsSigned draws a number of the unsigned word below 0 too, as before (TestARunGoesIntoABody).
var PlantAnyWordIsSigned bool

func (r *hostRun) number(lo, hi *big.Int, c *rand.Rand) *big.Int {
	if r.asks != nil && c.Intn(2) == 0 {
		return wide(lo, hi, c)
	}
	in := func(n *big.Int) bool { return (lo == nil || lo.Cmp(n) <= 0) && (hi == nil || n.Cmp(hi) <= 0) }
	for k := 0; k < 4; k++ {
		n := new(big.Int).Add(r.pool[c.Intn(len(r.pool))], big.NewInt(int64(c.Intn(3)-1)))
		if in(n) {
			return n
		}
	}
	switch {
	case lo != nil && (hi == nil || c.Intn(2) == 0):
		return lo
	case hi != nil:
		return hi
	}
	return new(big.Int)
}

// brief is a key, or the hash of a long one: the key of what is made of a value has that value's in it, and in a loop it would double each round.
func brief(key string) string {
	if len(key) <= 96 {
		return key
	}
	h := fnv.New128a()
	h.Write([]byte(key))
	return fmt.Sprintf("%.24s…%x", key, h.Sum(nil))
}

// is says what v is, and of an object how it is: a pure call of the same is answered the same. Two objects that one pure call gave are two, and alike until either is changed.
func (r *hostRun) is(v hval) string { return r.named(v, false) }

// named is v's word, of a thing which one it is, and how often it has changed but where that is no part of the question (still).
func (r *hostRun) named(v hval, still bool) string {
	switch {
	case v.cell != nil:
		return "&" + r.named(*v.cell, still)
	case v.obj != nil:
		if v.obj.changed == 0 || still {
			return v.key
		}
		return fmt.Sprintf("%s~%d", v.key, v.obj.times)
	case v.tab:
		var out strings.Builder
		out.WriteString("[")
		for _, e := range v.arr {
			out.WriteString(r.named(e, still) + " ")
		}
		return brief(out.String() + v.key + "]")
	case v.text != nil && !PlantTextsAlike:
		return brief(strconv.Quote(*v.text))
	case v.i != nil:
		return v.i.String()
	}
	return strconv.FormatBool(v.b)
}

// ---- the walk

type hostExit struct {
	t    Term
	args []hval
}

// step ends a run that is long enough.
func (r *hostRun) step() {
	if r.left--; r.left < 0 {
		panic(hostEnd{})
	}
}

func (r *hostRun) region(b *Region) hostExit {
	for {
		r.step()
		for _, pi := range b.Pis {
			r.env[pi.V] = r.env[pi.Of]
		}
		for i := range b.Stmts {
			r.step()
			r.stmt(b, i)
			for _, v := range b.Stmts[i].Res { // and what it made, by its words
				if x := r.env[v].i; x != nil && !PlantNumbersCostNothing {
					r.left -= x.BitLen() / 64
				}
			}
		}
		if b.T != TBranch {
			out := hostExit{t: b.T}
			for _, a := range b.Args {
				out.args = append(out.args, r.env[a])
			}
			return out
		}
		if r.env[b.Cond].b {
			b = b.Then
		} else {
			b = b.Else
		}
	}
}

func (r *hostRun) reach(ks []State) {
	for _, k := range ks {
		r.state[k] = r.tick
	}
}

// reads asks that each operand of s is as it was when it was made.
func (r *hostRun) reads(s *Stmt) {
	if s.Op == OLen || s.Op == OThe {
		return
	}
	at, named := r.base, len(s.At) > 0
	for _, k := range s.At {
		at = max(at, r.state[k])
	}
	for k, a := range s.Args {
		if core.IsBuffer(r.f.Types[a]) || (s.Op == ORequire || s.Op == OAssume) && s.Claim != nil && !readsContent(s.Claim.P, k) {
			continue // one name at a time (W7); a length is the table's own
		}
		v := &r.env[a]
		for _, l := range v.lying(nil) {
			if l.of.changed > l.at {
				r.stop(s, "reads %%%d, a part of what (%s %s) at %s has changed since", a, l.of.by.Op, l.of.by.Name, core.Where(l.of.by.Line, r.f.Name))
			}
		}
		if o := v.obj; named && o != nil && o.changed > at {
			r.stop(s, "is said to read %%%d as it was before (%s %s) at %s", a, o.by.Op, o.by.Name, core.Where(o.by.Line, r.f.Name))
		}
	}
}

// readsContent is whether p speaks of operand k by more than its length.
func readsContent(p *Prop, k int) bool {
	var expr func(e *Expr) bool
	var prop func(p *Prop) bool
	expr = func(e *Expr) bool {
		if e == nil || e.K == ELen && e.L != nil && e.L.K == EArg {
			return false
		}
		for _, a := range e.Args {
			if expr(a) {
				return true
			}
		}
		return e.K == EArg && e.I == k || expr(e.L) || expr(e.R) || prop(e.Cond)
	}
	prop = func(p *Prop) bool {
		if p == nil {
			return false
		}
		for _, q := range p.Subs {
			if prop(q) {
				return true
			}
		}
		return expr(p.L) || expr(p.R)
	}
	return prop(p)
}

func (r *hostRun) stmt(b *Region, i int) {
	s := &b.Stmts[i]
	r.at = s
	r.reads(s)
	switch s.Op {
	case OLen, OConst, OLt, OLe, OGt, OGe, OEq, OAssume, ORequire:
	default:
		r.after = nil
	}
	a := func(k int) hval { return r.env[s.Args[k]] }
	defer func() { r.reach(s.To) }()
	switch s.Op {
	case OCall:
		if g := r.callee(s); g != nil {
			r.enter(s, g)
			return
		}
		x, ok := r.ofText(s.Name, s.Args)
		if !ok && len(s.Args) == 1 {
			x, ok = r.ofJoined(s.Name, a(0), true, 0)
		}
		if ok {
			r.env[s.Res[0]] = x
			r.answer(nil, s.Name, b, i+1)
			return
		}
		if r.asks != nil && r.givenFn(s.Name, len(s.Args)) != nil {
			r.env[s.Res[0]] = hval{i: r.givenAt(s.Name, func(k int) *big.Int { return a(k).i }, len(s.Args))}
			r.answer(nil, s.Name, b, i+1)
			return
		}
		key := r.call(s)
		if key == "" && s.Name == encodes && !PlantTextsAlike { // a value, though it is a table
			key = s.Name + " " + r.is(a(0))
		}
		if x, ok := r.said[key]; ok && key != "" { // asked before, of the same
			x.arr = slices.Clone(x.arr)
			r.env[s.Res[0]] = x
			r.answer(nil, key, b, i+1)
			return
		}
		chosen := s.Res
		if p, ok := r.tg.Prims.Get(s.Name); ok && p.LendN > 0 {
			chosen = chosen[p.LendN:]
		}
		r.answer(chosen, s.Name+" "+strconv.Itoa(len(r.told)), b, i+1)
		if s.Name == core.ConcatName && !PlantJoinedTextUnread {
			x := r.env[s.Res[0]]
			for k := range s.Args {
				x.of = append(x.of, a(k))
			}
			r.env[s.Res[0]] = x
		}
		if key != "" {
			r.says(key, r.env[s.Res[0]])
		}
	case OFn:
		r.fns[s.Res[0]] = s
		r.env[s.Res[0]] = hval{key: "fn" + strconv.Itoa(int(s.Res[0]))}
	case OIf:
		arm := s.Sub[1]
		if a(0).b {
			arm = s.Sub[0]
		}
		ex := r.region(arm)
		for k, v := range s.Res {
			r.env[v] = ex.args[k]
		}
	case OLoop:
		body := s.Sub[0]
		cur := make([]hval, len(s.Args))
		for k := range s.Args {
			cur[k] = a(k)
		}
		for {
			r.reach(s.In)
			for k, p := range body.Params {
				r.env[p] = cur[k]
			}
			ex := r.region(body)
			if ex.t == TBreak {
				for k, v := range s.Res {
					r.env[v] = ex.args[k]
				}
				return
			}
			cur = ex.args
		}
	case OTabulate:
		n, out := a(0).i, hval{tab: true}
		if n == nil || n.Sign() < 0 {
			r.none("a table's length")
		}
		n = r.long(n)
		for k := int64(0); k < n.Int64(); k++ {
			if k > 64 { // the rest is as one of them
				r.guess = true
				out.arr = append(out.arr, out.arr[k&31])
				continue
			}
			r.reach(s.In)
			r.env[s.Sub[0].Params[0]] = hval{i: big.NewInt(k)}
			out.arr = append(out.arr, r.region(s.Sub[0]).args...)
		}
		r.env[s.Res[0]] = out
	case ORequire, OAssume:
		r.claim(s)
	case OCellFresh, OCellRef:
		y := hval{i: new(big.Int)}
		ty := core.CellElem(r.f.Types[s.Res[0]])
		if n := len(r.fields(ty)); n > 0 && len(s.Args) == n {
			y = hval{}
			for k := range s.Args {
				y.arr = append(y.arr, a(k))
			}
		} else if len(s.Args) > 0 {
			y = a(0)
		} else if n > 0 {
			y = r.make(ty, "", nil, r.rnd("cell", 0))
			for k := range y.arr { // its numbers are 0
				if y.arr[k].i != nil {
					y.arr[k].i = new(big.Int)
				}
			}
		} else if r.tg.HasMemory(ty) {
			y = r.make(ty, "", nil, r.rnd("cell", 0))
		}
		o := r.object(nil)
		for _, g := range y.things(nil) {
			r.join(g, o.of)
		}
		r.env[s.Res[0]] = hval{cell: &y, obj: o}
	case OCellGet:
		x := *a(0).cell
		if k := fieldOf(s); !x.tab && k < len(x.arr) {
			x = x.arr[k]
		}
		r.env[s.Res[0]] = x
	case OCellSet:
		c := a(0)
		if k := fieldOf(s); !c.cell.tab && k < len(c.cell.arr) {
			c.cell.arr = slices.Clone(c.cell.arr) // what was read of it whole keeps its own
			c.cell.arr[k] = a(1)
		} else {
			*c.cell = a(1)
		}
		r.tick++
		c.obj.changed, c.obj.by, c.obj.times = r.tick, s, c.obj.times+1
		for _, g := range c.cell.things(nil) {
			r.join(g, c.obj.of)
		}
	default:
		r.compute(s, a)
	}
}

const encodes = "utf8-encode"

// fieldOf is the field of a struct that s reads or writes, by its place.
func fieldOf(s *Stmt) int {
	if s.Lit == nil {
		return 0
	}
	return int(s.Lit.Int)
}

// PlantTextsAlike has every text the program writes be the same, of bytes made up, as before (TestARunGoesIntoABody).
var PlantTextsAlike bool

// ofText is what the operation answers of a text the program writes, which is known.
func (r *hostRun) ofText(name string, args []V) (hval, bool) {
	if len(args) != 1 {
		return hval{}, false
	}
	return textWord(name, r.env[args[0]])
}

// ofJoined is whether a joined text holds no zero: where none of those it joins does (ADR 0091's homomorphism). Answered of the whole by itself, a program that had asked it of s was found wrong of `s ++ "\n"`.
// make has one that was not asked be answered as a host's word is.
func (r *hostRun) ofJoined(name string, x hval, made bool, try int) (hval, bool) {
	if name != "nulfree" || len(x.of) == 0 {
		return hval{}, false
	}
	all := hval{b: true}
	for _, p := range x.of {
		y, ok := textWord(name, p)
		if !ok && len(p.of) > 0 {
			y, ok = r.ofJoined(name, p, made, try)
		} else if !ok {
			key := name + " " + r.is(p)
			if y, ok = r.said[key]; !ok && made {
				y, ok = r.make("bool", key, nil, r.rnd(key, try)), true
				r.says(key, y)
			}
		}
		if !ok {
			return hval{}, false
		}
		all.b = all.b && y.b
	}
	return all, true
}

// PlantJoinedTextUnread answers of a joined text as of any (TestARunKnowsAJoinedText).
var PlantJoinedTextUnread bool

func textWord(name string, x hval) (hval, bool) {
	if x.text == nil || PlantTextsAlike {
		return hval{}, false
	}
	switch name {
	case encodes:
		out := hval{tab: true, key: name + " " + x.key}
		for _, b := range []byte(*x.text) {
			out.arr = append(out.arr, hval{i: big.NewInt(int64(b))})
		}
		return out, true
	case "nulfree":
		return hval{b: !strings.Contains(*x.text, "\x00")}, true
	}
	return hval{}, false
}

// compute is a statement of the language's own: what is known of it is done, and the rest is a guess.
func (r *hostRun) compute(s *Stmt, a func(int) hval) {
	if len(s.Res) == 0 {
		return
	}
	one := func(x hval) { r.env[s.Res[0]] = x }
	n := func(x *big.Int) { one(hval{i: x}) }
	truth := func(b bool) { one(hval{b: b}) }
	number := func(k int) *big.Int {
		if x := a(k); !x.tab && x.obj == nil {
			return x.i
		}
		return nil
	}
	two := len(s.Args) == 2 && number(0) != nil && number(1) != nil && r.exact(s)
	switch {
	case s.Op == OConst:
		switch s.Lit.Kind {
		case core.KBool:
			truth(s.Lit.Int == 1)
			return
		case core.KInt:
			x := big.NewInt(s.Lit.Int)
			r.near(x)
			n(x)
			return
		case core.KStr:
			one(hval{i: new(big.Int), key: strconv.Quote(s.Lit.Str), text: &s.Lit.Str})
			return
		}
	case s.Op == OAdd && two:
		n(new(big.Int).Add(number(0), number(1)))
		return
	case s.Op == OSub && two:
		n(new(big.Int).Sub(number(0), number(1)))
		return
	case s.Op == OMul && two:
		n(new(big.Int).Mul(number(0), number(1)))
		return
	case s.Op == ODiv && two && number(1).Sign() != 0:
		n(new(big.Int).Quo(number(0), number(1)))
		return
	case s.Op == ORem && two && number(1).Sign() != 0:
		n(new(big.Int).Rem(number(0), number(1)))
		return
	case s.Op == OMod && two && number(1).Sign() > 0:
		n(new(big.Int).Mod(number(0), number(1)))
		return
	case s.Op >= OEq && s.Op <= OGe && two:
		c := number(0).Cmp(number(1))
		truth([]bool{c == 0, c != 0, c < 0, c <= 0, c > 0, c >= 0}[s.Op-OEq])
		return
	case (s.Op == OEq || s.Op == ONe) && len(s.Args) == 2 && r.f.Types[s.Args[0]] == "bool":
		truth((a(0).b == a(1).b) == (s.Op == OEq))
		return
	case (s.Op == OAnd || s.Op == OOr || s.Op == OXor) && two && !PlantHostRunBitsGuessed: // ADR 0082's, of ℤ as two's complements without end
		n(map[Op]func(z, x, y *big.Int) *big.Int{OAnd: (*big.Int).And, OOr: (*big.Int).Or, OXor: (*big.Int).Xor}[s.Op](new(big.Int), number(0), number(1)))
		return
	case (s.Op == OShl || s.Op == OShr) && two && number(1).IsInt64() && number(1).Int64() >= 0 && number(1).Int64() < 1<<12 && !PlantHostRunBitsGuessed:
		if k := uint(number(1).Int64()); s.Op == OShl {
			n(new(big.Int).Lsh(number(0), k))
		} else {
			n(new(big.Int).Rsh(number(0), k))
		}
		return
	case s.Op == ONot && r.f.Types[s.Args[0]] == "bool":
		truth(!a(0).b)
		return
	case (s.Op == OAnd || s.Op == OOr) && len(s.Args) == 2 && r.f.Types[s.Args[0]] == "bool":
		truth(a(0).b && a(1).b || s.Op == OOr && (a(0).b || a(1).b))
		return
	case s.Op == OThe, s.Op == OFreeze:
		one(a(0))
		return
	case s.Op == OLen && a(0).tab:
		n(big.NewInt(int64(len(a(0).arr))))
		return
	case s.Op == OArray:
		x := hval{tab: true}
		for k := range s.Args {
			x.arr = append(x.arr, a(k))
		}
		one(x)
		return
	case s.Op == OGlobal && !PlantConstantsGuessed: // a table of constants is its literal
		if xs, ok := GlobalInts(s); ok && len(xs) <= hostLong {
			x := hval{tab: true, arr: make([]hval, len(xs))}
			for k, c := range xs {
				x.arr[k].i = c
			}
			one(x)
			return
		}
	case s.Op == ONew && number(0) != nil:
		if c := r.long(number(0)); c.Sign() >= 0 {
			x := hval{tab: true, arr: make([]hval, c.Int64())}
			for k := range x.arr {
				x.arr[k].i = new(big.Int)
			}
			one(x)
			return
		}
		r.none("a table of no length, or too long")
	case s.Op == OIndex && a(0).tab, s.Op == OSet && len(s.Args) == 3 && a(0).tab:
		t, k := a(0), number(1)
		if k == nil || !k.IsInt64() || k.Int64() < 0 || k.Int64() >= int64(len(t.arr)) {
			if !r.guess && r.claims {
				r.stop(s, "an index %s of a table of %d", k, len(t.arr))
			}
			r.guess = true
			if s.Op == OSet {
				one(t)
				return
			}
			one(r.thing(s.Res[0], r.asked(s, a), nil))
			return
		}
		if s.Op == OIndex {
			x := t.arr[k.Int64()]
			if x.tab { // an entry of a view is a part of it
				x.lies = append(x.lies[:len(x.lies):len(x.lies)], t.lies...)
			}
			one(x)
			return
		}
		t.arr = append([]hval(nil), t.arr...)
		t.arr[k.Int64()] = a(2)
		one(t)
		return
	case s.Op == ORestrict && a(0).tab && number(1) != nil:
		t := a(0)
		if k := number(1); k.IsInt64() && k.Int64() >= 0 && k.Int64() < int64(len(t.arr)) {
			t.arr = t.arr[:k.Int64()]
		}
		one(t)
		return
	}
	// a guess, a part of all it was made of
	r.guess = true
	var lies []hostLie
	var g *hostGroup
	for k := range s.Args {
		x := a(k)
		lies = x.lying(lies)
		for _, h := range x.things(nil) {
			g = r.join(g, h)
		}
	}
	key := r.asked(s, a)
	for j, v := range s.Res {
		x := r.thing(v, fmt.Sprintf("%s.%d", key, j), g)
		if r.tg.HasMemory(r.f.Types[v]) {
			x.lies = lies
		}
		r.env[v] = x
	}
}

// asked is what a statement of the language's own computes: the same of the same, whatever else is run.
func (r *hostRun) asked(s *Stmt, a func(int) hval) string {
	key := fmt.Sprintf("%s %s %s", s.Op, s.Name, s.Type)
	if s.Lit != nil {
		key += " " + s.Lit.String()
	}
	for k := range s.Args {
		key += " " + r.is(a(k))
	}
	return key
}

// long is a table's length, and of one past the longest the run holds a part.
func (r *hostRun) long(n *big.Int) *big.Int {
	if n.Cmp(big.NewInt(hostLong)) <= 0 {
		return n
	}
	r.guess = true
	return big.NewInt(64)
}

// exact is an operation whose answer is ℤ's.
func (r *hostRun) exact(s *Stmt) bool {
	for _, a := range s.Args {
		if t := r.f.Types[a]; r.tg.ValueType(t) == "f64" || r.tg.ValueType(t) == "string" || t == "string" {
			return false
		}
	}
	return s.Mode != MWrap
}

// call does what a call does to what it is given, its answers left to be chosen. Of a pure one of one answer it says the question.
func (r *hostRun) call(s *Stmt) (asked string) {
	r.calls++
	if _, _, op, slot := slotLeafOf(s.Name); slot {
		switch op {
		case "get":
			x, ok := r.slots[s.Name]
			if !ok {
				x = r.thing(s.Res[0], s.Name, r.world)
				r.slots[s.Name] = x
			}
			r.env[s.Res[0]] = x
		case "at": // an entry, of which nothing is promised but its set
			r.env[s.Res[0]] = r.thing(s.Res[0], s.Name, r.world)
		case "set":
			r.slots[s.Name[:len(s.Name)-len("set")]+"get"] = r.env[s.Args[0]]
		}
		return ""
	}
	p, ok := r.tg.Prims.Get(s.Name)
	if !ok { // an operation a pass made
		r.compute(&Stmt{Op: OCopyMap, Args: s.Args, Res: s.Res, Line: s.Line}, func(k int) hval { return r.env[s.Args[k]] })
		return ""
	}
	key, given := s.Name, []*hostGroup(nil)
	var lies []hostLie
	var by *hostGroup // what may keep what it is given
	for i, a := range s.Args {
		v := r.env[a]
		key += " " + r.is(v)
		gs := v.things(nil)
		given = append(given, gs...)
		if v.tab {
			lies = v.lying(lies)
		}
		for _, g := range gs {
			if p.Left(i) != emit.LeftBack && !p.Pure {
				if by != nil {
					g = r.join(by, g)
				}
				if by = g; !(i == 0 && len(p.Names) > 0 && p.Names[0] == "self") {
					by = r.join(r.world, g)
				}
			}
		}
	}
	fns := []*Stmt(nil)
	for _, a := range s.Args {
		if fn := r.fns[a]; fn != nil {
			if r.keeps[a] {
				r.kept = append(r.kept, fn)
			} else {
				fns = append(fns, fn)
			}
		}
	}
	// a call the compiler put in since the states were named, the allocator's, touches nothing the program has
	ours := r.f.born != nil && len(s.To) == 0 && !p.Pure
	change := func() {
		if r.tick++; ours {
			return
		}
		for i, a := range s.Args {
			v := r.env[a]
			cell := i < len(p.Args) && core.IsCell(p.Args[i])
			if !p.Writes(i) || p.Pure && !cell || PlantHostKind || p.LendN > 0 && i >= p.LendArg {
				continue
			}
			for _, g := range v.things(nil) {
				r.changes(g, s)
			}
			switch {
			case v.cell != nil && cell:
				*v.cell = r.make(core.CellElem(r.f.Types[a]), fmt.Sprintf("%s.%d", key, len(r.told)), v.obj.of, r.rnd(key, len(r.told)))
				if r.tg.HasMemory(core.CellElem(r.f.Types[a])) {
					for _, t := range v.obj.of.holds {
						t.changed, t.by = r.tick, s
					}
				}
			case core.IsBuffer(r.f.Types[a]) && v.tab:
				c := r.rnd(key, len(r.told))
				w := hval{tab: true, arr: make([]hval, len(v.arr))}
				e := strings.TrimPrefix(r.f.Types[a], "buffer ")
				if i < len(p.Args) { // the set it is lent at, which may be less than what it holds
					if x := flatOf(r.tg, r.tg.UnfoldType("", p.Args[i])); strings.HasPrefix(x, "buffer ") {
						e = strings.TrimPrefix(x, "buffer ")
					} else if x = core.ArrayElem(x); x != "" {
						e = x
					}
				}
				for k := range w.arr {
					w.arr[k] = r.make(e, key, nil, c)
				}
				r.env[a] = w
			}
		}
		if !p.Pure && !PlantHostKind {
			r.changes(r.world, s)
		}
	}
	change()
	if !p.Pure {
		r.told = append(r.told, key)
		if len(r.kept) > 0 && r.inFn == 0 { // the host runs what it kept
			fns = append(fns, r.kept[r.rnd(key, len(r.told)).Intn(len(r.kept))])
		}
	}
	c := r.rnd(key, -len(r.told))
	for _, fn := range fns {
		for k := c.Intn(3); k > 0; k-- {
			r.apply(fn, s, p, c, key)
			change()
		}
	}
	if s.Name == "abandon" || p.Result == core.EmptyType {
		panic(hostEnd{})
	}
	if !p.Pure {
		key = fmt.Sprintf("%s!%d", key, len(r.told)) // an answer of its own
	}
	for j, v := range s.Res {
		if j < p.LendN {
			r.env[v] = r.env[s.Args[p.LendArg+j]]
			continue
		}
		if p.Kind == "stmt" && core.IsBuffer(r.f.Types[v]) && p.Value < len(s.Args) && core.IsBuffer(r.f.Types[s.Args[p.Value]]) && !PlantStatementsTableIsNew {
			r.env[v] = r.env[s.Args[p.Value]] // what a statement over a table answers is the table (emit/inplace.go)
			continue
		}
		g := (*hostGroup)(nil)
		if ty := r.f.Types[v]; !p.Gives(j) && (r.tg.HasMemory(ty) || r.tg.Object(ty)) {
			for _, h := range given {
				g = r.join(g, h)
			}
			if g == nil {
				g = r.world
			}
		}
		x := r.thing(v, fmt.Sprintf("%s#%d", key, j), g)
		if x.tab && r.tg.Window(p, j) {
			own := false
			for _, a := range s.Args {
				if w := r.env[a]; w.obj != nil {
					x.lies, own = append(x.lies, hostLie{w.obj, r.tick}), true
				}
			}
			x.lies = append(x.lies, lies...)
			if !own && len(lies) == 0 {
				x.lies = append(x.lies, hostLie{r.witness(), r.tick})
			}
		} else if x.tab && !p.Gives(j) {
			x.lies = append(x.lies, lies...)
		}
		r.env[v] = x
	}
	// what it is given it may keep from here on, or what it answers does
	for _, v := range s.Res {
		if o := r.env[v].obj; by == nil && o != nil {
			by = o.of
		}
	}
	for i, a := range s.Args {
		v := r.env[a]
		// what an answer holds is read by the host until that ends, and never written (ADR 0292)
		if by == nil || !v.tab || !p.HostCall() || p.Left(i) != emit.LeftAnyone || len(v.things(nil)) > 0 || core.IsBuffer(r.f.Types[a]) {
			continue
		}
		o := v.mem
		if o == nil {
			o = &hostObj{}
		}
		by.holds = append(by.holds, o)
		r.holds(v, o)
	}
	if p.Pure && len(s.Res) == 1 && !r.tg.HasMemory(r.f.Types[s.Res[0]]) && !r.tg.Object(r.f.Types[s.Res[0]]) {
		return key
	}
	return ""
}

// witness is a thing of the world's, which every call that is not pure changes.
func (r *hostRun) witness() *hostObj {
	if len(r.world.in) == 0 {
		r.object(r.world)
	}
	return r.world.in[0]
}

// holds says every name of the table v is of the storage o.
func (r *hostRun) holds(v hval, o *hostObj) {
	if len(v.arr) == 0 {
		return
	}
	for k := range r.env {
		if w := &r.env[k]; w.tab && len(w.arr) == len(v.arr) && &w.arr[0] == &v.arr[0] && w.mem == nil {
			w.mem = o
			w.lies = append(w.lies[:len(w.lies):len(w.lies)], hostLie{o, r.tick})
		}
	}
}

// apply is the host's one run of a function it was given.
func (r *hostRun) apply(fn, by *Stmt, p emit.Prim, c *rand.Rand, key string) {
	r.inFn++
	defer func() { r.inFn-- }()
	r.reach(fn.In)
	for _, b := range fn.Sub {
		n := 0
		if _, c, ok := r.tg.CallbackDecl(strings.Trim(strings.TrimPrefix(fn.Type, core.CallbackPrefix), `"`)); ok && c.Lent {
			n = p.LendN
		}
		own := len(b.Params) - n // the last are the buffers the call lends it, and its first answers what it leaves in them
		for k, v := range b.Params {
			if k >= own {
				r.env[v] = r.env[by.Args[p.LendArg+k-own]]
				continue
			}
			r.env[v] = r.thing(v, fmt.Sprintf("%s arg %d %d", key, k, c.Intn(1000)), r.world)
		}
		r.answer(b.Params[:own], fmt.Sprintf("%s args %d", key, c.Intn(1000)), b, 0)
		ex := r.region(b)
		for k := 0; k < n; k++ {
			r.env[by.Args[p.LendArg+k]] = ex.args[k]
		}
	}
}

// ---- what the host answers, and what is claimed

// PlantStatementsTableIsNew answers a table of any length where a statement was given one to write, as before (TestTheHostsRunTakesItsPromises).
var PlantStatementsTableIsNew bool

// answer chooses vs, and what else is asked of the host at once, so that what is assumed right after holds.
func (r *hostRun) answer(vs []V, key string, b *Region, at int) {
	end := at
	for end < len(b.Stmts) && r.believed(&b.Stmts[end]) {
		end++
	}
	var all []*Stmt
	if at > 0 {
		if s := &b.Stmts[at-1]; s.Op == OCall {
			if q := r.promise(s); q != nil {
				all = append(all, q)
			}
		}
	}
	for k := at; k < end; k++ {
		all = append(all, &b.Stmts[k])
	}
	if len(all) == 0 {
		return
	}
	was := map[V]hval{}
	for _, v := range vs {
		was[v] = r.env[v]
	}
	mark, guess := len(r.names), r.guess
	for try := 0; try < 60; try++ {
		for _, n := range r.names[mark:] {
			delete(r.said, n)
		}
		r.names = r.names[:mark]
		clear(r.open)
		if r.asks != nil {
			r.guess = guess
			r.left -= len(all) // a draw is work as a statement is
		}
		for _, v := range vs {
			r.env[v] = was[v]
			if x := was[v]; x.obj == nil && x.cell == nil {
				r.open[v] = true
				if try > 0 {
					y := r.make(r.f.Types[v], x.key, nil, r.rnd(key+x.key, try))
					y.lies = x.lies
					r.env[v] = y
				}
			}
		}
		ok := true
		for k := 0; k < len(all) && ok; k++ {
			ok = r.assumed(all[k], try)
		}
		if ok {
			clear(r.open)
			return
		}
	}
	r.guess = guess
	r.none("no answer keeps what is promised")
}

// couldBe is whether s holds by some answer of what it alone has asked, the names from mark on: a symbol of a value that the compiler read, and no run has.
func (r *hostRun) couldBe(s *Stmt, mark int) bool {
	for try := 1; try < 20; try++ {
		for _, n := range r.names[mark:] {
			delete(r.said, n)
		}
		if r.names = r.names[:mark]; r.assumed(s, try) {
			return true
		}
	}
	return false
}

// assumed is whether what s says holds, or can be made to by what is not chosen yet.
func (r *hostRun) assumed(s *Stmt, try int) bool {
	c := s.Claim
	if c == nil {
		return len(s.Args) == 0 || r.f.Types[s.Args[0]] != "bool" || r.env[s.Args[0]].b
	}
	q := &hostAsk{r: r, s: s, try: try}
	q.settle(c.P)
	h, said := q.prop(c.P, nil)
	if r.asks != nil && !said && !PlantUnsaidBelieved {
		r.guess = true
	}
	return h || !said
}

// believed is what is taken as known where it stands on the host's word, or a caller's. What is proven of a function elsewhere stands on its own, but for what a host's declaration
// ensures, which is said so too within a function proven whole.
func (r *hostRun) believed(s *Stmt) bool {
	if s.Op == OAssume {
		return true
	}
	if s.Op != ORequire || s.Claim == nil || !s.Claim.Assumed {
		return false
	}
	if !s.Claim.Theorem || r.asks != nil && !PlantProvenElsewhereUnread { // of the answer of a function that is not run, it is what the answer is drawn by
		return true
	}
	// by the name it was declared under: `#raw:go/os/File:ReadAt` was cut before its first letter, and the host's word taken for the program's proof (PlantRawCallsWordProven)
	name := s.Claim.Of
	if d, raw := emit.DeclaredName(name); raw && !PlantRawCallsWordProven {
		name = d
	}
	of, _, _ := strings.Cut(name, "#")
	_, host := r.tg.Prims.Get(of)
	if !host && of != "" {
		_, host = r.tg.Prims.Get(emit.RawName(of)) // a declaration taken apart is a definition over its raw call
	}
	return host && !PlantHostsWordProven
}

// PlantRawCallsWordProven asks of a run what a raw call's declaration promises, as before (TestARunGoesIntoABody).
var PlantRawCallsWordProven bool

// PlantProvenElsewhereUnread has a run of claims draw what a function of the program answers whatever is proven of it (TestARunSaysNothingOfWhatItCannotCheck).
var PlantProvenElsewhereUnread bool

// PlantHostsWordProven asks every one of its own, as before (TestARunGoesIntoABody).
var PlantHostsWordProven bool

// PlantKnownOfAnswerUnasked ends a run where what is known of a body's answer is false, as where a host does not keep its word (TestARunGoesIntoABody).
var PlantKnownOfAnswerUnasked bool

func (r *hostRun) claim(s *Stmt) {
	c, mark := s.Claim, len(r.names)
	if r.believed(s) {
		if !r.assumed(s, 0) && !r.guess {
			if r.after != nil && (r.given || len(r.f.Params) == 0) && r.claims && !PlantKnownOfAnswerUnasked && !r.couldBe(s, mark) {
				r.stop(s, "is taken as known of what %s answers, and is false", r.after.Name)
			}
			if r.given && r.calls == 0 && r.claims && !r.couldBe(s, mark) {
				r.stop(s, "is taken as known of what %s is given, and is false", r.f.Name)
			}
			r.none("what is taken as known is not so of what was answered")
		}
		return
	}
	if r.asks != nil {
		r.asksOf(s)
		return
	}
	if r.false_ != nil && c != nil && c.Asked && !r.guess {
		if h, said := (&hostAsk{r: r, s: s}).prop(c.P, nil); said && !h {
			r.false_[c] = true
		}
		return
	}
	if r.guess || !r.claims {
		return
	}
	if r.calls == 0 && len(r.f.Params) > 0 && !r.given { // what a caller owes
		if !r.assumed(s, 0) {
			r.none("a caller does not give this")
		}
		return
	}
	if c == nil {
		if len(s.Args) > 0 && r.f.Types[s.Args[0]] == "bool" && !r.env[s.Args[0]].b {
			r.stop(s, "is false")
		}
		return
	}
	if c.Asked {
		return
	}
	if h, said := (&hostAsk{r: r, s: s}).prop(c.P, nil); said && !h {
		r.stop(s, "%s%s is false", c.What, c.Say)
	}
}

// hostAsk is a formula asked of the run at a statement.
type hostAsk struct {
	r   *hostRun
	s   *Stmt
	try int
}

type hostBound struct {
	x    string
	n    *big.Int
	next *hostBound
	is   *hval // where it is a parameter of a function of the logic, and may be a table
}

// PlantSettledOutside gives it whatever the equation says, in its set or not: of `n == d * q + r` a natural number was a negative one (TestARunSaysNothingOfWhatItCannotCheck).
var PlantSettledOutside bool

// within is whether n is in the set a value of type ty is drawn from.
func (r *hostRun) within(ty string, n *big.Int) bool {
	ty = r.tg.UnfoldType("", ty)
	lo, hi, _ := core.RangeEnds(ty)
	if ty == core.U64Type {
		lo, hi = new(big.Int), new(big.Int).SetUint64(math.MaxUint64)
	}
	return PlantSettledOutside || (lo == nil || n.Cmp(lo) >= 0) && (hi == nil || n.Cmp(hi) <= 0)
}

func (r *hostRun) answers(prim string) string {
	p, _ := r.tg.Prims.Get(prim)
	return p.Result
}

// settle gives what is open the value an equation says, where that is in its set.
func (q *hostAsk) settle(p *Prop) {
	switch {
	case p == nil:
	case p.K == PAnd:
		for _, s := range p.Subs {
			q.settle(s)
		}
	case p.K == PCmp && p.Rel == "eq":
		for _, e := range [2][2]*Expr{{p.L, p.R}, {p.R, p.L}} {
			if e[0].K == EArg && q.r.open[q.s.Args[e[0].I]] {
				if y, ok := q.expr(e[1], nil); ok && y.i != nil && q.r.within(q.r.f.Types[q.s.Args[e[0].I]], y.i) {
					v := q.s.Args[e[0].I]
					q.r.env[v] = hval{i: y.i, key: q.r.env[v].key}
					delete(q.r.open, v)
					return
				}
			}
			if l := e[0].L; e[0].K == ELen && l != nil && l.K == EArg && q.r.open[q.s.Args[l.I]] {
				v := q.s.Args[l.I]
				if n := q.number(e[1], nil); n != nil && n.IsInt64() && n.Int64() >= 0 && n.Int64() <= 64 && q.r.env[v].tab {
					q.r.sized(v, int(n.Int64()))
				}
			}
			if e[0].K == ESym && e[0].Spec == nil {
				if key, ok := q.symbol(e[0], nil); ok {
					if _, is := q.r.said[key]; !is {
						if y, ok := q.expr(e[1], nil); ok && (y.i == nil || q.r.within(q.r.answers(e[0].X), y.i)) {
							q.r.says(key, y)
							return
						}
					}
				}
			}
		}
	}
}

// sized makes the table v of n entries.
func (r *hostRun) sized(v V, n int) {
	x := r.env[v]
	x.arr = append([]hval(nil), x.arr[:min(n, len(x.arr))]...)
	c, e := r.rnd(x.key, n), core.ArrayElem(r.f.Types[v])
	for len(x.arr) < n {
		x.arr = append(x.arr, r.make(e, x.key, nil, c))
	}
	r.env[v] = x
}

func (r *hostRun) says(key string, x hval) {
	r.said[key] = x
	r.names = append(r.names, key)
	if x.i != nil {
		r.near(x.i)
	}
}

func (r *hostRun) near(x *big.Int) {
	if !r.drawn {
		r.pool = append(r.pool, x)
	}
}

// PlantSymbolChanges has a call change what a declaration's own symbol says of a thing, as before (TestARunGoesIntoABody).
var PlantSymbolChanges bool

// symbol is the question a host's function at its operands is.
func (q *hostAsk) symbol(e *Expr, at *hostBound) (string, bool) {
	key := e.X
	h, ok := q.r.tg.Prims.Get(e.X)
	still := ok && h.Spec && !PlantSymbolChanges // of what never changes, as the prover reads it
	for _, a := range e.Args {
		x, ok := q.expr(a, at)
		if !ok {
			return "", false
		}
		key += " " + q.r.named(x, still)
	}
	return key, true
}

func (q *hostAsk) number(e *Expr, at *hostBound) *big.Int {
	if x, ok := q.expr(e, at); ok && !x.tab && x.obj == nil {
		return x.i
	}
	return nil
}

func (q *hostAsk) expr(e *Expr, at *hostBound) (hval, bool) {
	if e == nil {
		return hval{}, false
	}
	switch e.K {
	case EConst:
		return hval{i: e.N}, true
	case EArg:
		return q.r.env[q.s.Args[e.I]], true
	case EVar:
		for ; at != nil; at = at.next {
			if at.x == e.X {
				if at.is != nil {
					return *at.is, true
				}
				return hval{i: at.n}, true
			}
		}
	case ELen:
		if t, ok := q.expr(e.L, at); ok && t.tab {
			return hval{i: big.NewInt(int64(len(t.arr)))}, true
		}
	case EAt:
		t, ok := q.expr(e.L, at)
		if k := q.number(e.R, at); ok && t.tab && k != nil && k.IsInt64() && k.Int64() >= 0 && k.Int64() < int64(len(t.arr)) {
			return t.arr[k.Int64()], true
		}
	case EIte:
		if c, ok := q.prop(e.Cond, at); ok && c {
			return q.expr(e.L, at)
		} else if ok {
			return q.expr(e.R, at)
		}
	case ESym:
		if q.r.asks != nil {
			if x, ok, is := q.known(e, at); is {
				return x, ok
			}
		}
		p, ok := q.r.tg.Prims.Get(e.X)
		if e.Spec != nil || !ok {
			return hval{}, false
		}
		if len(e.Args) == 1 {
			if x, ok := q.expr(e.Args[0], at); ok {
				if y, ok := textWord(e.X, x); ok {
					return y, true
				}
				if len(x.of) > 0 && e.X == "nulfree" {
					return q.r.ofJoined(e.X, x, q.r.asks == nil || PlantSymbolsMadeUp, q.try)
				}
			}
		}
		key, ok := q.symbol(e, at)
		if !ok {
			return hval{}, false
		}
		x, ok := q.r.said[key]
		if !ok && q.r.asks != nil && !PlantSymbolsMadeUp { // what the run has not asked of it nobody knows here, and the prover may
			return hval{}, false
		}
		if !ok {
			x = q.r.make(p.Result, key, nil, q.r.rnd(key, q.try))
			q.r.says(key, x)
		}
		return x, true
	case EAdd, ESub, EMul, EDiv, ERem, EMod:
		a, b := q.number(e.L, at), q.number(e.R, at)
		if a == nil || b == nil {
			return hval{}, false
		}
		z := new(big.Int)
		switch {
		case e.K == EAdd:
			return hval{i: z.Add(a, b)}, true
		case e.K == ESub:
			return hval{i: z.Sub(a, b)}, true
		case e.K == EMul:
			return hval{i: z.Mul(a, b)}, true
		case b.Sign() == 0:
		case e.K == EDiv:
			return hval{i: z.Quo(a, b)}, true
		case e.K == ERem:
			return hval{i: z.Rem(a, b)}, true
		case b.Sign() > 0:
			return hval{i: z.Mod(a, b)}, true
		}
	}
	return hval{}, false
}

func (q *hostAsk) prop(p *Prop, at *hostBound) (holds, said bool) {
	switch p.K {
	case PTrue:
		return true, true
	case PFalse:
		return false, true
	case PBool:
		x, ok := q.expr(p.L, at)
		return x.b || x.i != nil && x.i.Sign() != 0, ok
	case PCmp:
		a, b := q.number(p.L, at), q.number(p.R, at)
		if a == nil || b == nil {
			return false, false
		}
		c := a.Cmp(b)
		return map[string]bool{"lt": c < 0, "le": c <= 0, "gt": c > 0, "ge": c >= 0, "eq": c == 0, "ne": c != 0}[p.Rel], true
	case PAnd, POr:
		all := true
		for _, s := range p.Subs {
			h, ok := q.prop(s, at)
			if ok && h == (p.K == POr) {
				return h, true
			}
			all = all && ok
		}
		return p.K == PAnd, all
	case PNot:
		h, ok := q.prop(p.Subs[0], at)
		return !h, ok
	case PForall, PExists:
		if q.r.asks != nil {
			return q.overAll(p, at)
		}
		// over the first numbers, which is all a table of the run has: an instance found answers, and none does not
		for k := int64(-1); k < 8; k++ {
			there := &hostBound{x: p.X, n: big.NewInt(k), next: at}
			if d, ok := q.prop(p.Subs[0], there); !ok || !d {
				continue
			}
			if h, ok := q.prop(p.Subs[1], there); ok && h == (p.K == PExists) {
				return h, true
			}
		}
	}
	return false, false
}

// asAsked is f with the claims it has now, for a question once they are decided and gone; nothing where no run is asked.
func (f *Func) asAsked() func(ask func(*Func) error) error {
	if !HostsOn {
		return func(func(*Func) error) error { return nil }
	}
	g := f.Clone()
	return func(ask func(*Func) error) error { return ask(g) }
}

// promise is what the declaration of the call s ensures, as a claim of its operands and then its results; nil where it says nothing the run can ask.
func (r *hostRun) promise(s *Stmt) *Stmt {
	p, ok := r.tg.Prims.Get(s.Name)
	if !ok || p.Ensures == nil {
		return nil
	}
	args := append(append([]V(nil), s.Args...), s.Res...)
	name := map[string]int{}
	for i, n := range p.Names {
		if i < len(s.Args) {
			name[n], name[n+"'"] = i, i
		}
	}
	next, is := len(s.Args), map[int]int{}
	for _, ip := range p.InPlace {
		is[ip.Result] = ip.Arg
	}
	for j := 0; j < max(1, len(p.Results)); j++ {
		if a, in := is[j]; in {
			name[fmt.Sprintf("%s#%d", core.ResultName, j)] = a
			continue
		}
		if next < len(args) {
			name[fmt.Sprintf("%s#%d", core.ResultName, j)] = next
			if len(p.Results) <= 1 {
				name[core.ResultName] = next
			}
			next++
		}
	}
	c := &promised{r: r, name: name}
	q, ok := c.prop(p.Ensures, nil)
	if !ok {
		c.unread(p.Ensures)
		return nil
	}
	return &Stmt{Op: OAssume, Args: args, Line: s.Line, Claim: &Claim{P: q, What: "what " + s.Name + " ensures", Assumed: true}}
}

// promised reads an `ensure` as a formula, and says of what it has no reading that it has none: a conjunct unread is not asked.
type promised struct {
	r    *hostRun
	name map[string]int
}

// unread is of a conjunct with no reading here: what the host answers may not keep it, so no claim after it is judged.
func (c *promised) unread(t *core.Term) {
	if op, _ := appOf(t); op == "if" {
		return // its own were
	}
	if os.Getenv("ORO_NONE") != "" {
		fmt.Fprintln(os.Stderr, "UNREAD", t)
	}
	c.r.guess = c.r.guess || !PlantHostWordUnread
}

func appOf(t *core.Term) (string, []*core.Term) {
	if t.Kind == core.KApp && t.Op().Kind == core.KName {
		return t.Op().Name, t.Args()
	}
	return "", nil
}

func (c *promised) prop(t *core.Term, in []string) (*Prop, bool) {
	op, as := appOf(t)
	switch {
	case t.Kind == core.KBool:
		if t.IsTrue() {
			return True, true
		}
		return False, true
	case op == "if" && len(as) == 3 && as[2].Kind == core.KBool && !as[2].IsTrue():
		p, a := c.prop(as[0], in)
		q, b := c.prop(as[1], in)
		switch {
		case a && b:
			return &Prop{K: PAnd, Subs: []*Prop{p, q}}, true
		case a:
			c.unread(as[1])
			return p, true
		}
		if c.unread(as[0]); b {
			return q, true
		}
		return nil, false // said of each by itself
	case op == "if" && len(as) == 3:
		p, a := c.prop(as[0], in)
		q, b := c.prop(as[1], in)
		r, d := c.prop(as[2], in)
		if !a || !b || !d {
			return nil, false
		}
		return &Prop{K: PAnd, Subs: []*Prop{{K: POr, Subs: []*Prop{{K: PNot, Subs: []*Prop{p}}, q}}, {K: POr, Subs: []*Prop{p, r}}}}, true
	case op == "not" && len(as) == 1:
		p, ok := c.prop(as[0], in)
		return &Prop{K: PNot, Subs: []*Prop{p}}, ok
	case op == "#forall" && len(as) == 2 && as[1].Kind == core.KFn && len(as[1].Params) == 1:
		d, ends := appOf(as[0])
		if d != ".." || len(ends) != 2 {
			return nil, false
		}
		x := as[1].Params[0]
		lo, a := c.expr(ends[0], in)
		hi, b := c.expr(ends[1], in)
		q, ok := c.prop(as[1].OpenWith([]*core.Term{core.Name(x)}), append(in, x))
		if !a || !b || !ok {
			return nil, false
		}
		v := &Expr{K: EVar, X: x}
		return &Prop{K: PForall, X: x, Subs: []*Prop{{K: PAnd, Subs: []*Prop{Cmp("le", lo, v), Cmp("le", v, hi)}}, q}}, true
	case emit.CmpOp(op) != "" && len(as) == 2:
		a, ok := c.expr(as[0], in)
		b, is := c.expr(as[1], in)
		return Cmp(emit.CmpOp(op), a, b), ok && is
	}
	e, ok := c.expr(t, in)
	return &Prop{K: PBool, L: e}, ok
}

func (c *promised) expr(t *core.Term, in []string) (*Expr, bool) {
	switch t.Kind {
	case core.KInt:
		return Const(t.Int), true
	case core.KName:
		for _, x := range in {
			if x == t.Name {
				return &Expr{K: EVar, X: x}, true
			}
		}
		i, ok := c.name[t.Name]
		return &Expr{K: EArg, I: i}, ok
	}
	op, as := appOf(t)
	if op == "" {
		return nil, false
	}
	var xs []*Expr
	for _, a := range as {
		x, ok := c.expr(a, in)
		if !ok {
			return nil, false
		}
		xs = append(xs, x)
	}
	k, two := map[string]ExprKind{"+": EAdd, "-": ESub, "*": EMul}[op]
	i, isTable := c.name[op]
	switch {
	case op == "len" && len(xs) == 1:
		return &Expr{K: ELen, L: xs[0]}, true
	case two && len(xs) == 2:
		return Binary(k, xs[0], xs[1]), true
	case isTable && len(xs) == 1:
		return Binary(EAt, &Expr{K: EArg, I: i}, xs[0]), true
	}
	if p, ok := c.r.tg.Prims.Get(op); ok && p.Pure && len(p.Results) <= 1 {
		return &Expr{K: ESym, X: op, Args: xs}, true
	}
	return nil, false
}

func (r *hostRun) none(why string) {
	if os.Getenv("ORO_NONE") != "" {
		fmt.Fprintln(os.Stderr, "NONE", why, r.f.at(r.at), r.at.Op, r.at.Name)
	}
	panic(hostNone{})
}

// PlantHostRunBitsGuessed has a run guess what an operation on bits is, as before (TestAFalseRelationIsRunAway).
var PlantHostRunBitsGuessed bool

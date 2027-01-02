package ir

import (
	"errors"
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/internal/randclaim"
	"github.com/hamzamez/oroboros/internal/randguard"
	"github.com/hamzamez/oroboros/presburger"
)

// FACTS ARE RUN, NOT ONLY CLAIMS (carried-research §5, step 0). A proof of a claim takes formulas as known at the claim's point. Each is true at every run that comes there, or the proof is of nothing: five were
// false in one day, and each was found by a claim that happened to lean on it. Here a program is run by the interpreter on random inputs inside its sets, and at each claim what its proof took as known is computed with the
// run's own numbers, and the claim too. A formula says true, false, or not known (Kleene's three values: a symbol no run gives a number to); one that is false is a false fact. What is said of a spec is not known here, no run
// computing one, so a spec's equation past its sets is the search's to find (cmd/gen, TestTheSearchFindsAFalseClaim).

type fact3 int

const (
	unsaid fact3 = iota
	isTrue
	isFalse
)

// evalAt is a prover's names at a point of a run.
type evalAt struct {
	x   *prover
	env []cval
	div map[string]division
	in  map[string]bool // names in hand, for one that is of itself
}

func (e *evalAt) lin(l presburger.Lin) *big.Int {
	out := new(big.Int).Set(presburger.KOf(l))
	for _, xc := range l.Terms() {
		n, c := xc.X, xc.C
		v := e.name(n)
		if v == nil {
			return nil
		}
		out.Add(out, new(big.Int).Mul(c.Big(), v))
	}
	return out
}

func (e *evalAt) name(n string) *big.Int {
	if e.in[n] {
		return nil
	}
	e.in[n] = true
	defer delete(e.in, n)
	of := func(v V) *cval {
		if v < 0 || int(v) >= len(e.env) {
			return nil
		}
		return &e.env[v]
	}
	if r := e.x.reads[n]; r != nil {
		i, t := e.lin(r.i), of(r.t)
		if i == nil || t == nil || !t.tab || t.none || !i.IsInt64() || i.Int64() < 0 || i.Int64() >= int64(len(t.arr)) {
			return nil
		}
		return t.arr[i.Int64()]
	}
	if d, ok := e.div[n]; ok {
		a := e.lin(d.a)
		if a == nil {
			return nil
		}
		q, m := new(big.Int), new(big.Int)
		if d.kind == "f" {
			q.DivMod(a, d.k.Big(), m)
		} else {
			q.QuoRem(a, d.k.Big(), m)
		}
		if n == d.q {
			return q
		}
		return m
	}
	if s, ok := e.x.syms[n]; ok && len(s.as) == 2 {
		a, b := e.lin(s.as[0]), e.lin(s.as[1])
		if a == nil || b == nil {
			return nil
		}
		switch {
		case s.f == "#mul":
			return new(big.Int).Mul(a, b)
		case s.f == "#div" && b.Sign() != 0:
			return new(big.Int).Quo(a, b)
		case s.f == "#rem" && b.Sign() != 0:
			return new(big.Int).Rem(a, b)
		case s.f == "#mod" && b.Sign() > 0:
			return new(big.Int).Mod(a, b)
		}
		return nil
	}
	if k, err := strconv.Atoi(strings.TrimLeft(n, "vn")); err == nil && len(n) > 1 {
		c := of(V(k))
		switch {
		case c == nil:
		case n[0] == 'v':
			return c.i
		case n[0] == 'n' && c.tab && !c.none:
			return big.NewInt(int64(len(c.arr)))
		}
	}
	return nil
}

func (e *evalAt) formula(f *presburger.Formula) fact3 {
	said := func(b bool) fact3 {
		if b {
			return isTrue
		}
		return isFalse
	}
	switch f.Kind {
	case presburger.FTrue, presburger.FFalse:
		return said(f.Kind == presburger.FTrue)
	case presburger.FGe, presburger.FEq:
		v := e.lin(f.T)
		if v == nil {
			return unsaid
		}
		return said(v.Sign() == 0 || f.Kind == presburger.FGe && v.Sign() > 0)
	case presburger.FNot:
		switch e.formula(f.Xs[0]) {
		case isTrue:
			return isFalse
		case isFalse:
			return isTrue
		}
	case presburger.FAnd, presburger.FOr:
		ends := isFalse
		if f.Kind == presburger.FOr {
			ends = isTrue
		}
		out := isTrue + isFalse - ends
		for _, g := range f.Xs {
			switch e.formula(g) {
			case ends:
				return ends
			case unsaid:
				out = unsaid
			}
		}
		return out
	}
	return unsaid
}

// factRuns is what running a function's facts came to.
type factRuns struct {
	runs, points, said, silent int
	inside                     int // runs whose every value was asked of its interval fact
	bad                        []string
	ends                       map[string]int // how runs that did not end did not
}

// runFacts compiles the program at path and runs each function it decides, n times on random inputs, asking each claim's facts.
func runFacts(t *testing.T, path, target string, n int, seed int64) (out factRuns, _ error) {
	t.Helper()
	type used struct {
		x     *prover
		known []*presburger.Formula
	}
	at := map[*Stmt][]used{}
	out.ends = map[string]int{}
	FactsUsed = func(x *prover, p step, known []*presburger.Formula) {
		if p.at < len(p.r.Stmts) {
			s := &p.r.Stmts[p.at]
			at[s] = append(at[s], used{x, append([]*presburger.Formula(nil), known...)})
		}
	}
	rnd := rand.New(rand.NewSource(seed))
	was := ProveHook
	ProveHook = func(tg *emit.Target, f *Func) {
		// THE INTERVALS' FACTS ARE ASKED AS THE PROVER'S ARE (holds-2026-12-14): a value outside its own is a wrong answer with no claim in it, an operation taken for one that fits
		facts := analyse(tg, f)
		for k, by := 0, time.Now().Add(4*time.Second); k < n && (k == 0 || len(f.Params) > 0) && time.Now().Before(by); k++ {
			args, ok := randomArgs(rnd, f)
			if !ok {
				out.ends[f.Name+": a parameter of a kind not made"]++
				return
			}
			off, e := runFactsOnce(f, facts, args, func(s *Stmt, env []cval) {
				// and the claim itself, by its own words and not the prover's: two values under one name are an equation no formula states
				if propAt(s.Claim.P, s.Args, env, nil) == isFalse && len(out.bad) < 20 {
					out.bad = append(out.bad, fmt.Sprintf("%s: with %s the claim %q is false, and proven", f.Name, argsText(args), s.Claim.What))
				}
				for _, u := range at[s] {
					ev := &evalAt{x: u.x, env: env, div: map[string]division{}, in: map[string]bool{}}
					for _, d := range u.x.divs {
						ev.div[d.q], ev.div[d.r] = d, d
					}
					out.points++
					for _, g := range u.known {
						switch ev.formula(g) {
						case unsaid:
							out.silent++
						case isTrue:
							out.said++
						default:
							if len(out.bad) < 20 {
								out.bad = append(out.bad, fmt.Sprintf("%s: at the claim %q, with %s: %s", f.Name, s.Claim.What, argsText(args), g))
							}
						}
					}
				}
			})
			if e == nil {
				out.runs++
				out.inside++
				if off != nil && len(out.bad) < 20 {
					out.bad = append(out.bad, fmt.Sprintf("%s: with %s the value %v", f.Name, argsText(args), off))
				}
			} else {
				out.ends[f.Name+": "+e.Error()]++
				// A PARTIAL OPERATION'S CLAIM IS ITS DOMAIN: run outside it, the claim was false, or was never made
				if o := (outsideDomain{}); errors.As(e, &o) && len(out.bad) < 20 {
					out.bad = append(out.bad, fmt.Sprintf("%s: with %s it comes to %v, and no claim stopped it", f.Name, argsText(args), e))
				}
			}
		}
		at = map[*Stmt][]used{}
	}
	defer func() { FactsUsed, ProveHook = nil, was }()
	return out, CompileWhole(path, target)
}

// CompileWhole is the compiler, set by the external test that links it (evallink_test.go).
var CompileWhole func(path, target string) error

var errOutside = errors.New("outside the function's `where`")

// runFactsOnce runs f, asking see at each statement that owes a claim; a run that breaks what f assumes is none.
func runFactsOnce(f *Func, facts []fact, args []cval, see func(s *Stmt, env []cval)) (off, err error) {
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, versions: true, facts: facts}
	for i, p := range f.Params {
		in.bind(p, args[i])
	}
	// WHAT A BODY IS TOLD OF ITS PARAMETERS' LENGTHS is so of every call of it (KnowLens), and not of the arguments made here: a run that breaks it is none. It is a comparison of such a length, and whatever else is assumed is to be so
	ofTheCallers := func(b V) bool { _, _, ok := toldOf(f, b); return ok }
	in.after = func(s *Stmt, env []cval) {
		if s.Op == OAssume && s.Claim == nil && len(s.Args) == 1 && !env[s.Args[0]].b && env[s.Args[0]].i == nil {
			if ofTheCallers(s.Args[0]) {
				panic(errOutside)
			}
			panic(fmt.Errorf("what is assumed is false"))
		}
		if s.Op != ORequire || s.Claim == nil {
			return
		}
		if s.Claim.Assumed {
			if v := propAt(s.Claim.P, s.Args, env, nil); v != isTrue {
				panic(errOutside)
			}
			return
		}
		see(s, env)
	}
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
				return
			}
			err = fmt.Errorf("%v", r)
		}
	}()
	in.region(f.Body)
	return in.off, nil
}

// toldOf reads what the assumption of b says to f of the length of one of its parameters, where it says such a thing.
func toldOf(f *Func, b V) (param V, at *Stmt, ok bool) {
	def := map[V]*Stmt{}
	for i := range f.Body.Stmts { // it is said at the head
		for _, v := range f.Body.Stmts[i].Res {
			def[v] = &f.Body.Stmts[i]
		}
	}
	c := def[b]
	if c == nil || c.Op != OGe && c.Op != OLe {
		return 0, nil, false
	}
	n := def[c.Args[0]]
	if n == nil || n.Op != OLen || !slices.Contains(f.Params, n.Args[0]) {
		return 0, nil, false
	}
	return n.Args[0], c, true
}

// toldLens are the lengths f is told its parameters have: a table drawn is of one of them, or a function whose callers all give sixteen would never be run.
func toldLens(f *Func) map[V][2]int {
	out, lit := map[V][2]int{}, map[V]int64{}
	for i := range f.Body.Stmts {
		s := &f.Body.Stmts[i]
		if s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KInt {
			lit[s.Res[0]] = s.Lit.Int
		}
		if s.Op != OAssume || s.Claim != nil || len(s.Args) != 1 {
			continue
		}
		p, c, ok := toldOf(f, s.Args[0])
		if !ok {
			continue
		}
		l, was := out[p]
		if !was {
			l = [2]int{0, 1 << 30}
		}
		if n := int(lit[c.Args[1]]); c.Op == OGe {
			l[0] = max(l[0], n)
		} else {
			l[1] = min(l[1], n)
		}
		out[p] = l
	}
	return out
}

// propAt is a formula's truth at a run. A quantifier's variable is tried over the indices of what a run holds, where its domain is inside them.
func propAt(p *Prop, args []V, env []cval, at map[string]int64) fact3 {
	var tab func(e *Expr) []*big.Int
	var val func(e *Expr) *big.Int
	tab = func(e *Expr) []*big.Int {
		if e != nil && e.K == EArg && env[args[e.I]].tab {
			return env[args[e.I]].arr
		}
		return nil
	}
	val = func(e *Expr) *big.Int {
		if e == nil {
			return nil
		}
		switch e.K {
		case EConst:
			return e.N
		case EArg:
			return env[args[e.I]].i
		case EVar:
			if k, ok := at[e.X]; ok {
				return big.NewInt(k)
			}
			return nil
		case ELen:
			if e.L.K == EArg && env[args[e.L.I]].tab && !env[args[e.L.I]].none {
				return big.NewInt(int64(len(tab(e.L))))
			}
			return nil
		case EAt:
			i := val(e.R)
			if t := tab(e.L); i != nil && i.IsInt64() && i.Int64() >= 0 && i.Int64() < int64(len(t)) {
				return t[i.Int64()]
			}
			return nil
		case EAdd, ESub, EMul, EDiv, ERem, EMod:
			a, b, z := val(e.L), val(e.R), new(big.Int)
			switch {
			case a == nil || b == nil:
			case e.K == EAdd:
				return z.Add(a, b)
			case e.K == ESub:
				return z.Sub(a, b)
			case e.K == EMul:
				return z.Mul(a, b)
			case b.Sign() == 0:
			case e.K == EDiv:
				return z.Quo(a, b)
			case e.K == ERem:
				return z.Rem(a, b)
			case b.Sign() > 0:
				return z.Mod(a, b)
			}
		}
		return nil
	}
	not := func(f fact3) fact3 {
		if f == unsaid {
			return f
		}
		return isTrue + isFalse - f
	}
	switch p.K {
	case PTrue:
		return isTrue
	case PFalse:
		return isFalse
	case PBool:
		if p.L.K == EArg {
			if env[args[p.L.I]].b {
				return isTrue
			}
			return isFalse
		}
	case PCmp:
		a, b := val(p.L), val(p.R)
		if a == nil || b == nil {
			return unsaid
		}
		c := a.Cmp(b)
		if map[string]bool{"lt": c < 0, "le": c <= 0, "gt": c > 0, "ge": c >= 0, "eq": c == 0, "ne": c != 0}[p.Rel] {
			return isTrue
		}
		return isFalse
	case PAnd, POr:
		ends := isFalse
		if p.K == POr {
			ends = isTrue
		}
		out := not(ends)
		for _, q := range p.Subs {
			switch propAt(q, args, env, at) {
			case ends:
				return ends
			case unsaid:
				out = unsaid
			}
		}
		return out
	case PNot:
		return not(propAt(p.Subs[0], args, env, at))
	case PForall, PExists:
		ends := isFalse
		if p.K == PExists {
			ends = isTrue
		}
		out := not(ends)
		for k := int64(-1); k <= 40; k++ {
			in := map[string]int64{p.X: k}
			for x, v := range at {
				if x != p.X {
					in[x] = v
				}
			}
			switch d := propAt(p.Subs[0], args, env, in); {
			case d == isFalse:
				continue
			case d == unsaid || k == -1 || k == 40: // not a set of indices
				return unsaid
			}
			switch propAt(p.Subs[1], args, env, in) {
			case ends:
				return ends
			case unsaid:
				out = unsaid
			}
		}
		return out
	}
	return unsaid
}

// randomArgs are inputs inside f's parameters' sets, near their ends and small as often as anywhere.
func randomArgs(r *rand.Rand, f *Func) ([]cval, bool) {
	num := func(ty string) (*big.Int, bool) {
		lo, hi := big.NewInt(-1<<62), big.NewInt(1<<62)
		if w := strings.Fields(ty); len(w) == 3 {
			if l, ok := new(big.Int).SetString(w[1], 10); ok {
				lo = l
			}
			if h, ok := new(big.Int).SetString(w[2], 10); ok {
				hi = h
			}
		}
		span := new(big.Int).Add(new(big.Int).Sub(hi, lo), big.NewInt(1))
		if span.Sign() <= 0 {
			return nil, false
		}
		small := new(big.Int).SetInt64(r.Int63n(12))
		if small.Cmp(span) >= 0 {
			small.Mod(small, span)
		}
		switch r.Intn(4) {
		case 0:
			return new(big.Int).Add(lo, small), true
		case 1:
			return new(big.Int).Sub(hi, small), true
		case 2: // about zero, where it is inside
			if x := big.NewInt(r.Int63n(24) - 8); x.Cmp(lo) >= 0 && x.Cmp(hi) <= 0 {
				return x, true
			}
		}
		return new(big.Int).Add(lo, new(big.Int).Rand(r, span)), true
	}
	told := toldLens(f)
	var out []cval
	for _, p := range f.Params {
		ty := f.Types[p]
		switch {
		case ty == "int" || strings.HasPrefix(ty, "int "):
			x, ok := num(ty)
			if !ok {
				return nil, false
			}
			out = append(out, cval{i: x})
		case ty == "bool":
			out = append(out, cval{b: r.Intn(2) == 0})
		case ty == "array int" || strings.HasPrefix(ty, "array int "):
			t := cval{tab: true}
			k := r.Intn(7)
			if l, ok := told[p]; ok && l[0] <= 2000 {
				k = l[0] + r.Intn(min(l[1]-l[0], 6)+1)
			}
			for ; k > 0; k-- {
				x, ok := num(strings.TrimPrefix(ty, "array "))
				if !ok {
					return nil, false
				}
				t.arr = append(t.arr, x)
			}
			if r.Intn(2) == 0 {
				sort.Slice(t.arr, func(i, j int) bool { return t.arr[i].Cmp(t.arr[j]) < 0 })
			}
			out = append(out, t)
		default:
			return nil, false
		}
	}
	return out, true
}

func argsText(args []cval) string {
	var out []string
	for _, a := range args {
		switch {
		case a.tab:
			out = append(out, fmt.Sprint(a.arr))
		case a.i != nil:
			out = append(out, a.i.String())
		default:
			out = append(out, fmt.Sprint(a.b))
		}
	}
	return strings.Join(out, ", ")
}

func TestWhatAProofTakesAsKnownIsSo(t *testing.T) {
	n := 60
	if v, _ := strconv.Atoi(os.Getenv("ORO_FACTS")); v > 0 {
		n = v
	}
	var files []string
	for _, g := range []string{"../examples/logic/*.oro", "../examples/table/*.oro", "../examples/int/*.oro", "../gauntlet/differential/cases/*.oro"} {
		fs, _ := filepath.Glob(g)
		files = append(files, fs...)
	}
	if os.Getenv("ORO_FACTS") == "" {
		files = sampleOf(t, files)
	}
	total := factRuns{}
	for _, f := range files {
		o, err := runFacts(t, f, "go", n, planted.Seed(t))
		if os.Getenv("ORO_FACTS") != "" {
			t.Logf("%-50s runs %5d points %6d said %7d silent %7d  %.80v", filepath.Base(f), o.runs, o.points, o.said, o.silent, err)
		}
		if os.Getenv("ORO_FACTS") != "" && o.said == 0 {
			t.Logf("   %.300v", o.ends)
		}
		for _, b := range o.bad {
			t.Errorf("%s: a proof took what is false as known\n  %s", f, b)
		}
		total.runs, total.points, total.said, total.silent = total.runs+o.runs, total.points+o.points, total.said+o.said, total.silent+o.silent
	}
	if total.said < 1000 {
		t.Errorf("%d facts were run: the test sees nothing", total.said)
	}
	t.Logf("runs %d, points %d, facts true %d, not said %d", total.runs, total.points, total.said, total.silent)
}

// Running the facts finds the false ones: each fault is one that was accepted, in a program whose claim leans on it, and by a run and not by knowing the claim false.
func TestRunningTheFactsFindsAFalseOne(t *testing.T) {
	const made = "export fn f(a ∈ Array(0..9), k ∈ 0..9) (Int) where len(a) >= 2 && len(a) <= 50 {\n    n = len(a)\n    t0 = { var w := array { 7 : i ∈ 0..n - 1 }; w }\n" +
		"    x = loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, t0[i] mod 3) }\n    t2 = { var w := array { (x mod 4) : i ∈ 0..n - 1 }; w[1] := 5; w }\n    assert t2[1] == t0[1]\n    n\n}"
	rule := func(r, claim string) string {
		return "export fn f(a ∈ Array(0..999), k ∈ 0..999, n ∈ 2..9) (Int) where len(a) == n {\n    h = alloc(array { " + r + " : i ∈ 0..n - 1 })\n    assert " + claim + "\n    len(h)\n}"
	}
	for _, c := range []struct {
		what string
		p    *bool
		src  string
	}{
		{"an invariant of what is made after its loop", &PlantHeadedOfLater, made},
		{"a choice's range said of every index", &PlantChoiceBoundsEverywhere, rule("if k > 2000 { (if k == 6 { i } else { 0 + i }) } else { 3 - n }", "h[0] < h[1]")},
		{"an assumption of an arm's loop everywhere", &PlantAssumptionStays,
			"export fn f(p ∈ 0..9999) (Int) {\n    y = if p / 2 >= 500 { 1 } else { loop i = 0 invariant p / 2 < 500 { i >= 3 -> i; else -> again(i + 1) } }\n    assert y >= 0\n    p * p + y\n}"},
		{"two elements of a rule are one", &PlantPlacelessIsConstant, rule("if a[i] > 5 { 1 } else { 0 }", "h[0] == h[1]")},
	} {
		f := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(f, []byte(c.src), 0o644); err != nil {
			t.Fatal(err)
		}
		*c.p, PlantLaterKnown = true, c.p == &PlantHeadedOfLater // two rules over one hole (known-2026-12-14)
		o, err := runFacts(t, f, "go", 300, 1)
		*c.p, PlantLaterKnown = false, false
		t.Logf("%s: %v, %d facts, %d false: %.200v", c.what, err, o.said, len(o.bad), o.bad)
		if len(o.bad) == 0 {
			t.Errorf("%s: running the facts finds none false (%d said, %d not): %v", c.what, o.said, o.silent, err)
		}
	}
}

// EVERY VALUE IS INSIDE WHAT IS KNOWN OF IT, in programs drawn at random whose arms' loops assume what their arm showed (holds-2026-12-14): a false claim has to lean on a false fact to find it, and a run does not.
func TestEveryValueIsInsideItsFact(t *testing.T) {
	n, from := 40, planted.Seed(t)
	if v, _ := strconv.Atoi(os.Getenv("ORO_FACTS")); v > 0 {
		n = v
	}
	ran := func(from int64, n int) (runs int, bad []string) {
		for s := from; s < from+int64(n); s++ {
			f, src := filepath.Join(t.TempDir(), "p.oro"), randclaim.Ran(s)
			if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			o, err := runFacts(t, f, "go", 40, s)
			if err != nil {
				continue // an invariant that its arm's condition does not show the prover
			}
			runs += o.runs
			for _, b := range o.bad {
				bad = append(bad, fmt.Sprintf("seed %d: %s\n%s", s, b, src))
			}
		}
		return
	}
	runs, bad := ran(from, n)
	if runs < 10*n {
		t.Errorf("%d programs had %d runs: the test sees nothing", n, runs)
	}
	for i, b := range bad {
		if i < 5 {
			t.Error(b)
		}
	}
	t.Logf("%d programs, %d runs", n, runs)
	if planted.Due(t) {
		PlantAssumptionStays = true
		_, bad = ran(1, 120)
		PlantAssumptionStays = false
		t.Logf("what an arm's loop assumes left everywhere: %d values outside their facts in 120 programs", len(bad))
		if len(bad) == 0 {
			t.Error("an assumption known everywhere is not found by running 120 programs")
		}
	}
}

// A PARTIAL OPERATION NO ONE ASKED ABOUT is found by running it: an index whose claim the evaluator did not make was an accepted program.
func TestRunningFindsAnOperationNotAsked(t *testing.T) {
	f := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(f, []byte("export fn f(a ∈ Array(0..9), i ∈ 0..9, k ∈ 1..9) (Int) where len(a) >= 1 { assert i + k >= 1; a[i] }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runFacts(t, f, "go", 1, 1); err == nil {
		t.Fatal("an index past its table is accepted")
	}
	DomainsUnowed(true)
	o, err := runFacts(t, f, "go", 200, 1)
	DomainsUnowed(false)
	if err != nil || len(o.bad) == 0 {
		t.Errorf("with the index's claim not made, its run is to say so: %v, %v", err, o.bad)
	}
}

// DomainsUnowed plants the evaluator's fault, set by the external test that links it.
var DomainsUnowed func(on bool)

// WHAT A FIT WAS PROVEN BY IS RUN TOO, and the fit (ir/fit.go). Each step of K(ℕ*) is run on random numerals: an operation proven to be in a word is in it, and each thing its proof took as known is so.
func TestWhatALibrarysFitTakesIsSo(t *testing.T) {
	type used struct {
		x     *prover
		known []*presburger.Formula
	}
	rnd := rand.New(rand.NewSource(planted.Seed(t)))
	for _, tg := range numeralTargets(t) {
		base := new(big.Int).Add(digitMax(tg).big(), big.NewInt(1))
		digit := func() *big.Int {
			switch rnd.Intn(4) {
			case 0:
				return big.NewInt(int64(rnd.Intn(3)))
			case 1:
				return new(big.Int).Sub(base, big.NewInt(int64(rnd.Intn(3)+1)))
			}
			return new(big.Int).Rand(rnd, base)
		}
		numeral := func() cval { // its digits, a normal top one, what is past it 0, and the header 2m + s
			m, spare := rnd.Intn(5), rnd.Intn(3)
			c := cval{tab: true}
			for k := 0; k < m; k++ {
				c.arr = append(c.arr, digit())
			}
			if m > 0 && c.arr[m-1].Sign() == 0 {
				c.arr[m-1] = big.NewInt(1)
			}
			for k := 0; k < spare; k++ {
				c.arr = append(c.arr, new(big.Int))
			}
			h := int64(2 * m)
			if m > 0 && rnd.Intn(2) == 0 {
				h++
			}
			c.arr = append(c.arr, big.NewInt(h))
			return c
		}
		for _, fn := range sampleOf(t, emit.NatSteps()) {
			at := map[V][]used{}
			FactsUsed = func(x *prover, p step, known []*presburger.Formula) {
				for i := p.at - 1; i >= 0; i-- { // the operation the question stands after
					if s := &p.r.Stmts[i]; s.Op != ORequire {
						if len(s.Res) == 1 {
							at[s.Res[0]] = append(at[s.Res[0]], used{x, append([]*presburger.Formula(nil), known...)})
						}
						return
					}
				}
			}
			said, runs, bad := 0, 0, map[string]bool{}
			FitsAsked = func(tg *emit.Target, f *Func) {
				a := &intervals{tg: tg}
				for k := 0; k < 60; k++ {
					var args []cval
					for _, p := range f.Params {
						switch ty := f.Types[p]; {
						case isTable(ty):
							args = append(args, numeral())
						default:
							w := a.rangeOf(ty)
							lo, hi := big.NewInt(-1<<63), big.NewInt(1<<62)
							if !w.nlo {
								lo = w.lo.big()
							}
							if !w.phi {
								hi = w.hi.big()
							}
							if rnd.Intn(2) == 0 && hi.Cmp(big.NewInt(200)) > 0 {
								hi = big.NewInt(200)
							}
							args = append(args, cval{i: new(big.Int).Add(lo, new(big.Int).Rand(rnd, new(big.Int).Add(new(big.Int).Sub(hi, lo), big.NewInt(1))))})
							if lo.Sign() < 0 && rnd.Intn(2) == 0 {
								args[len(args)-1] = cval{i: big.NewInt(int64(rnd.Intn(200)))}
							}
						}
					}
					in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, versions: true}
					for i, p := range f.Params {
						in.bind(p, args[i])
					}
					in.after = func(s *Stmt, env []cval) {
						if len(s.Res) != 1 || !s.Lemma && !s.Digit {
							return
						}
						v := env[s.Res[0]].i
						if w := a.rangeOf(s.Type); s.Lemma && v != nil && (v.Cmp(w.lo.big()) < 0 || v.Cmp(w.hi.big()) > 0) && len(bad) < 6 {
							bad[fmt.Sprintf("%s %s is %v, and was proven in %s", s.Op, termText(s), v, s.Type)] = true
						}
						for _, u := range at[s.Res[0]] {
							ev := &evalAt{x: u.x, env: env, div: map[string]division{}, in: map[string]bool{}}
							for _, d := range u.x.divs {
								ev.div[d.q], ev.div[d.r] = d, d
							}
							for _, g := range u.known {
								switch ev.formula(g) {
								case isTrue:
									said++
								case isFalse:
									if len(bad) < 6 {
										bad[fmt.Sprintf("at %s %s, with %s, it is not so that %s", s.Op, termText(s), argsText(args), g)] = true
									}
								}
							}
						}
					}
					func() {
						defer func() { _ = recover() }()
						in.region(f.Body)
						runs++
					}()
				}
				at = map[V][]used{}
			}
			_, err := buildNatCallee(tg, fn, "nat."+fn)
			FactsUsed, FitsAsked = nil, nil
			t.Logf("%s %s: %d runs, %d facts true (%.60v)", tg.Name, fn, runs, said, err)
			for b := range bad {
				t.Errorf("%s, %s: %.700s", tg.Name, fn, b)
			}
		}
	}
}

func termText(s *Stmt) string {
	if s.Src != nil {
		return s.Src.String()
	}
	return ""
}

// A FACT IS OF A VALUE, WHATEVER IS REWRITTEN AROUND IT (quotfact-2026-12-22). The passes between the decision and the rung rewrite what the decision proved: a number becomes its residue, a / −k is −(a / k), an arm nothing enters is zeros. A statement carries what is known of its value, and one that comes to
// compute another carries a falsehood with it, twice found by what a program printed. So each value of a run is asked of its fact there too, where the rung reads it.
func TestAFactIsSoWhereTheRungReadsIt(t *testing.T) {
	n := planted.Sample(24)
	if v, _ := strconv.Atoi(os.Getenv("ORO_FACTS")); v > 0 {
		n = v
	}
	asked := func(src string) (runs int, bad []string) {
		// a run ends at its first print, the host's: so the round a run starts at is a parameter, and each round is one's first
		was := src
		src = strings.Replace(src, "run(q ∈ 0..3) () { loop k = 0", "run(q ∈ 0..3, j ∈ 0..7) () { loop k = j", 1)
		if src == was {
			t.Fatal("the program has no round to start at")
		}
		src = strings.Replace(src, "{ run(2) }", "{ run(2, 0) }", 1)
		for _, target := range []string{"go", "windows", "browser"} {
			tg, err := emit.LoadTargetLayers(target, []string{"../targets"}, []string{"../lib"})
			if err != nil {
				t.Fatal(err)
			}
			f := filepath.Join(t.TempDir(), "p.oro")
			if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			RhoTrace = func(stage string, f *Func) {
				if stage != "rung" || len(f.facts) != f.NV() || len(f.Params) != 2 {
					return
				}
				for k := int64(0); k < 16; k++ {
					q, j := k/8*2+k%2, k%8
					in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, versions: true, facts: f.facts, tg: tg}
					in.host = func(name string, args []cval) ([]cval, bool) {
						if name == "decimal" { // what is left after it is the host's
							return []cval{{text: true}}, true
						}
						return nil, false
					}
					in.bind(f.Params[0], cval{i: big.NewInt(q)})
					in.bind(f.Params[1], cval{i: big.NewInt(j)})
					func() {
						defer func() { _ = recover() }() // a host's call ends the run, asked as far as it came
						in.region(f.Body)
					}()
					runs++
					if in.off != nil {
						bad = append(bad, fmt.Sprintf("%s: with q = %d, from round %d, the value %v", target, q, j, in.off))
						return
					}
				}
			}
			_ = CompileWhole(f, target) // one refused is asked as far as it came
			RhoTrace = nil
		}
		return
	}
	const quotient = `use io
fn f(n ∈ Int, m ∈ Int) () { io.print_int(if m == 2^64 { v = m / (0 - 5); if v == 2^53 { n } else { 0 + n } } else { 0 }) }
export fn run(q ∈ 0..3) () { loop k = 0 { k > 2 -> (); else -> { n = case { k == 0 -> 2^63 + 1; k == 1 -> 7; else -> 0 - 2^63 - 1 }; m = case { k == 1 -> 2^64; else -> 0 }; f(n, m); again(k + 1) } } }
`
	from, runs := planted.Seed(t)%1e9, 0
	if v, err := strconv.ParseInt(os.Getenv("ORO_FACTS_FROM"), 10, 64); err == nil {
		from = v
	}
	for k := int64(-1); k < int64(n); k++ {
		src := quotient
		if k >= 0 {
			src, _ = randguard.Program(from + k)
		}
		r, bad := asked(src)
		runs += r
		for _, b := range bad {
			t.Errorf("seed %d: %s\n%s", from+k, b, src)
		}
	}
	if runs < 6*n {
		t.Errorf("%d programs had %d runs: the test sees nothing", n, runs)
	}
	t.Logf("%d programs, %d runs, from seed %d", n, runs, from)
	if planted.Due(t) {
		PlantQuotientKeepsTheFact = true
		_, bad := asked(quotient)
		PlantQuotientKeepsTheFact = false
		if len(bad) == 0 {
			t.Error("with a quotient's fact on another's, a run finds none false")
		}
	}
}

// A WRAPPING OPERATION IS AT THE TARGET'S WIDTH, 32 bits on JavaScript, where the interpreter that is the analyses' oracle, and runs a compile's closed loops, reduced at 2⁶⁴ on every target. The search above said a true fact false by it, seed 194595926 (quotfact-2026-12-22).
func TestAWrapIsTheTargetsWidth(t *testing.T) {
	planted.Beside(t)
	sum := func(target string) string {
		tg, err := emit.LoadTargetLayers(target, []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		f := &Func{Name: "f", Params: []V{0, 1}, Types: []string{"int", "int", "int"}, Body: &Region{T: TYield, Args: []V{2}, Stmts: []Stmt{{Op: OAdd, Mode: MWrap, Args: []V{0, 1}, Res: []V{2}}}}}
		in := &interp{f: f, env: make([]cval, f.NV()), quiet: true, budget: 10, tg: tg}
		in.bind(0, cval{i: big.NewInt(1<<31 - 1)})
		in.bind(1, cval{i: big.NewInt(1)})
		return in.region(f.Body).args[0].i.String()
	}
	if js, g := sum("browser"), sum("go"); js != "-2147483648" || g != "2147483648" {
		t.Errorf("2^31 - 1 and 1 are %s on the browser and %s on Go", js, g)
	}
	if planted.Due(t) {
		PlantWrapOfOneWidth = true
		js := sum("browser")
		PlantWrapOfOneWidth = false
		if js == "-2147483648" {
			t.Error("with one width for every target the browser's sum still wraps at 2^32")
		}
	}
}

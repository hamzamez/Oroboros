package ir

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/presburger"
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
	for n, c := range l.Coef {
		v := e.name(n)
		if v == nil {
			return nil
		}
		out.Add(out, new(big.Int).Mul(presburger.BigOf(c), v))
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
		if i == nil || t == nil || !t.tab || !i.IsInt64() || i.Int64() < 0 || i.Int64() >= int64(len(t.arr)) {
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
			q.DivMod(a, presburger.BigOf(d.k), m)
		} else {
			q.QuoRem(a, presburger.BigOf(d.k), m)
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
		case n[0] == 'n' && c.tab:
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
		for k := 0; k < n && (k == 0 || len(f.Params) > 0); k++ {
			args, ok := randomArgs(rnd, f)
			if !ok {
				out.ends[f.Name+": a parameter of a kind not made"]++
				return
			}
			e := runFactsOnce(f, args, func(s *Stmt, env []cval) {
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
			} else {
				out.ends[f.Name+": "+e.Error()]++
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
func runFactsOnce(f *Func, args []cval, see func(s *Stmt, env []cval)) (err error) {
	in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, versions: true}
	for i, p := range f.Params {
		in.bind(p, args[i])
	}
	in.after = func(s *Stmt, env []cval) {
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
	return nil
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
			if e.L.K == EArg && env[args[e.L.I]].tab {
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
			for k := r.Intn(7); k > 0; k-- {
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
		o, err := runFacts(t, f, "go", n, rand.Int63())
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
		{"two elements of a rule are one", &PlantPlacelessIsConstant, rule("if a[i] > 5 { 1 } else { 0 }", "h[0] == h[1]")},
	} {
		f := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(f, []byte(c.src), 0o644); err != nil {
			t.Fatal(err)
		}
		*c.p = true
		o, err := runFacts(t, f, "go", 300, 1)
		*c.p = false
		t.Logf("%s: %v, %d facts, %d false: %.200v", c.what, err, o.said, len(o.bad), o.bad)
		if len(o.bad) == 0 {
			t.Errorf("%s: running the facts finds none false (%d said, %d not): %v", c.what, o.said, o.silent, err)
		}
	}
}

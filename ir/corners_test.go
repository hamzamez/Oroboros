package ir

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// THE RULES OF THE ANALYSIS AT THEIR CORNERS (ADR 0294 step 2, middle-research §7). A rule f♯ of the interval domain has one law, x ∈ X, y ∈ Y ⇒ f(x, y) ∈ f♯(X, Y), and a rule that claims to be exact a second,
// that each finite end of f♯(X, Y) is some f(x, y). A rule that is piecewise monotone can be wrong only where a piece ends, so both are asked at the ends that matter to a target: 0, ±1, and each side of ±2ᵏ for the k of
// a word, half a word, a double's 53 bits, two words, what an end's three machine words hold (190), and past it. TestIntervalSoundnessExhaustive and its neighbours ask small intervals and the word's; none had an end past
// 2¹²⁶ or a count past 130, and a shift of a number of 256 bits was wrong there (wrong-answers.md, 2026-12-25).

func bigPow(k uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), k) }

// cornerEnds are 0, ±1 and both sides of ±2ᵏ, in order.
func cornerEnds(ks ...uint) []*big.Int {
	seen := map[string]bool{}
	var out []*big.Int
	add := func(x *big.Int) {
		if !seen[x.String()] {
			seen[x.String()] = true
			out = append(out, x)
		}
	}
	for _, x := range []int64{0, 1, -1} {
		add(big.NewInt(x))
	}
	for _, k := range ks {
		for _, e := range []int64{-1, 0, 1} {
			x := new(big.Int).Add(bigPow(k), big.NewInt(e))
			add(x)
			add(new(big.Int).Neg(x))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Cmp(out[j]) < 0 })
	return out
}

func spanIV(lo, hi *big.Int) iv { return joinIV(pointIV(lo), pointIV(hi)) }

// cornerIVs are the intervals those ends make: each alone, from one to the next, from 0 and from its own negation, and on to an absent end on either side; ⊤; and ⊥, which no value is in.
func cornerIVs(ends []*big.Int) []iv {
	seen := map[iv]bool{}
	var out []iv
	add := func(x iv) {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	add(ivTop)
	add(ivBot)
	for i, e := range ends {
		add(pointIV(e))
		if i+1 < len(ends) {
			add(spanIV(e, ends[i+1]))
		}
		add(spanIV(big.NewInt(0), e))
		add(spanIV(e, new(big.Int).Neg(e)))
		p := pointIV(e)
		add(iv{lo: p.lo, phi: true})
		add(iv{hi: p.hi, nlo: true}.norm())
	}
	return out
}

// cornersOf are the members of x where a rule of it may be wrong: its ends and one inside each, 0 and ±1, and on a side with no end one far past every other.
func cornersOf(x iv) []*big.Int {
	if x.bot {
		return nil
	}
	var out []*big.Int
	add := func(v *big.Int) {
		if member(v, x) {
			for _, w := range out {
				if w.Cmp(v) == 0 {
					return
				}
			}
			out = append(out, v)
		}
	}
	one := big.NewInt(1)
	if !x.nlo {
		add(x.lo.big())
		add(new(big.Int).Add(x.lo.big(), one))
	} else {
		add(new(big.Int).Neg(bigPow(601)))
	}
	if !x.phi {
		add(x.hi.big())
		add(new(big.Int).Sub(x.hi.big(), one))
	} else {
		add(bigPow(601))
	}
	for _, v := range []int64{0, 1, -1} {
		add(big.NewInt(v))
	}
	return out
}

// cornerRule is a rule with what it is of: exact says when it claims each end of what it gives, for operands with every end there.
type cornerRule struct {
	name  string
	abs   func(x, y iv) iv
	con   func(x, y *big.Int) (*big.Int, bool)
	exact func(x, y iv) bool
	ys    []iv // the second operand's intervals, where they are not the first's
}

func always(iv, iv) bool { return true }

var cornerCounts = cornerIVs(append([]*big.Int{big.NewInt(31), big.NewInt(32), big.NewInt(33), big.NewInt(63), big.NewInt(64), big.NewInt(65), big.NewInt(124), big.NewInt(125),
	big.NewInt(199), big.NewInt(200), big.NewInt(201), big.NewInt(254), big.NewInt(255), big.NewInt(256), big.NewInt(257), bigPow(32), bigPow(63)}, cornerEnds()...))

func cornerRules() []cornerRule {
	unary := func(name string, abs func(iv) iv, con func(x *big.Int) (*big.Int, bool), exact bool) cornerRule {
		return cornerRule{name, func(x, _ iv) iv { return abs(x) }, func(x, _ *big.Int) (*big.Int, bool) { return con(x) }, func(_, _ iv) bool { return exact }, []iv{exactIV(0)}}
	}
	bin := func(rows []binRow, name string) binRow {
		for _, r := range rows {
			if r.name == name {
				return r
			}
		}
		panic(name)
	}
	u := func(x *big.Int) *big.Int { return residueU(x) }
	inU := func(x *big.Int) bool { return x.Sign() >= 0 && x.BitLen() <= 64 }
	shift := func(f func(z, x *big.Int, k uint) *big.Int) func(x, k *big.Int) (*big.Int, bool) {
		return func(x, k *big.Int) (*big.Int, bool) {
			if k.Sign() < 0 {
				return nil, false
			}
			n := uint(4000) // past every end a corner has, so a shift down has only the sign left; one up is not asked there
			if k.IsInt64() && k.Int64() < 4000 {
				n = uint(k.Int64())
			}
			return f(new(big.Int), x, n), true
		}
	}
	up := shift((*big.Int).Lsh)
	add, sub, mul := bin(binRows, "add"), bin(binRows, "sub"), bin(binRows, "mul")
	div, rem, and, or, xor, mod := bin(binRows, "div"), bin(binRows, "rem"), bin(bitRows, "and"), bin(bitRows, "or"), bin(bitRows, "xor"), bin(bitRows, "mod")
	out := []cornerRule{
		{"add", addIV, add.con, always, nil}, {"sub", subIV, sub.con, always, nil}, {"mul", mulIV, mul.con, always, nil},
		{"div", divIV, div.con, always, nil}, {"rem", remIV, rem.con, nil, nil}, {"mod", modZ, mod.con, nil, nil},
		{"and", andZ, and.con, nil, nil}, {"or", orZ, or.con, nil, nil}, {"xor", xorZ, xor.con, nil, nil}, {"the mask", andIV, and.con, nil, nil},
		{"shr", shrZ, shift((*big.Int).Rsh), always, cornerCounts},
		{"shl", shlZ, func(x, k *big.Int) (*big.Int, bool) {
			if k.Cmp(big.NewInt(4000)) >= 0 {
				return x, x.Sign() == 0 // 2^(2³²) is not made; 0 shifted is 0
			}
			return up(x, k)
		}, func(_, k iv) bool { return !k.nlo && k.lo.sign() >= 0 && k.hi.le(ei(124)) }, cornerCounts},
		{"the shift", shrIV, func(x, k *big.Int) (*big.Int, bool) {
			if x.Sign() < 0 || !k.IsInt64() || k.Int64() < 0 || k.Int64() > 62 {
				return nil, false
			}
			return new(big.Int).Rsh(x, uint(k.Int64())), true
		}, nil, cornerCounts},
		{"pow", powIV, func(x, n *big.Int) (*big.Int, bool) {
			if n.Sign() < 0 || !n.IsInt64() || n.Int64() > 300 && x.CmpAbs(big.NewInt(1)) > 0 {
				return nil, false
			}
			if n.Int64() > 300 {
				n = big.NewInt(300 + n.Int64()%2)
			}
			return new(big.Int).Exp(x, n, nil), true
		}, nil, cornerCounts},
		unary("neg", negIV, func(x *big.Int) (*big.Int, bool) { return new(big.Int).Neg(x), true }, true),
		unary("not", notZ, func(x *big.Int) (*big.Int, bool) { return new(big.Int).Not(x), true }, true),
		unary("the square", sqIV, func(x *big.Int) (*big.Int, bool) { return new(big.Int).Mul(x, x), true }, true),
		unary("u64-of", u64Of, func(x *big.Int) (*big.Int, bool) { return u(x), true }, false),
		unary("int-of-u64", intOfU64, func(x *big.Int) (*big.Int, bool) { return residueS(x), inU(x) }, false),
		{"meet", meetIV, func(x, y *big.Int) (*big.Int, bool) { return x, x.Cmp(y) == 0 }, nil, nil},
	}
	for _, op := range []string{"u64+", "u64-", "u64*", "u64/", "u64%"} {
		f := map[string]func(z, x, y *big.Int) *big.Int{"u64+": (*big.Int).Add, "u64-": (*big.Int).Sub, "u64*": (*big.Int).Mul, "u64/": (*big.Int).Quo, "u64%": (*big.Int).Rem}[op]
		out = append(out, cornerRule{op, func(x, y iv) iv { return u64Arith(op, x, y) }, func(x, y *big.Int) (*big.Int, bool) {
			if !inU(x) || !inU(y) || y.Sign() == 0 && (op == "u64/" || op == "u64%") {
				return nil, false
			}
			return u(f(new(big.Int), x, y)), true
		}, nil, nil})
	}
	for rel, holds := range cornerRels {
		out = append(out, cornerRule{"x " + rel + " y", func(x, y iv) iv { return narrowIV(x, rel, y) },
			func(x, y *big.Int) (*big.Int, bool) { return x, holds(x.Cmp(y)) }, nil, nil})
	}
	for name, f := range map[string]func(x, y iv) iv{"join": joinIV, "widening": widenIV} {
		out = append(out, cornerRule{name, f, func(x, y *big.Int) (*big.Int, bool) { return x, true }, nil, nil},
			cornerRule{name + ", its second", f, func(x, y *big.Int) (*big.Int, bool) { return y, true }, nil, nil})
	}
	return out
}

var cornerRels = map[string]func(c int) bool{"lt": func(c int) bool { return c < 0 }, "le": func(c int) bool { return c <= 0 }, "gt": func(c int) bool { return c > 0 },
	"ge": func(c int) bool { return c >= 0 }, "eq": func(c int) bool { return c == 0 }, "ne": func(c int) bool { return c != 0 }}

// atItsCorners asks both laws of a rule, and says the first few that fail.
func atItsCorners(r cornerRule, ivs []iv, few int) (wrong []string, asked int) {
	ys := r.ys
	if ys == nil {
		ys = ivs
	}
	members := func(xs []iv) [][]*big.Int {
		out := make([][]*big.Int, len(xs))
		for i, x := range xs {
			out[i] = cornersOf(x)
		}
		return out
	}
	mx, my := members(ivs), members(ys)
	say := func(f string, as ...any) bool {
		wrong = append(wrong, r.name+": "+fmt.Sprintf(f, as...))
		return len(wrong) >= few
	}
	for i, x := range ivs {
		for j, y := range ys {
			out := r.abs(x, y)
			var lo, hi *big.Int
			if !out.nlo && !out.bot {
				lo = out.lo.big()
			}
			if !out.phi && !out.bot {
				hi = out.hi.big()
			}
			var least, most *big.Int
			for _, a := range mx[i] {
				for _, b := range my[j] {
					c, ok := r.con(a, b)
					if !ok {
						continue
					}
					asked++
					if out.bot || lo != nil && c.Cmp(lo) < 0 || hi != nil && c.Cmp(hi) > 0 {
						if say("at %s of %s and %s of %s it is %s, and is said to be in %s", a, show(x), b, show(y), c, show(out)) {
							return
						}
					}
					if least == nil || c.Cmp(least) < 0 {
						least = c
					}
					if most == nil || c.Cmp(most) > 0 {
						most = c
					}
				}
			}
			if least != nil && (out != out.norm() || out.finite() && out.hi.lt(out.lo)) { // where no member is in the domain an obligation refuses the program, and nothing is asked
				if say("%s and %s give %+v, which is no interval", show(x), show(y), out) {
					return
				}
			}
			if r.exact == nil || least == nil || !x.finite() || !y.finite() || !r.exact(x, y) {
				// a rule that is not exact says something still, of operands with every end
				if least != nil && x.finite() && y.finite() && !out.finite() && r.name != "the shift" && r.name != "shl" && r.name != "pow" && r.name != "widening" && r.name != "widening, its second" {
					if r.name == "the mask" && x.lo.sign() < 0 && y.lo.sign() < 0 {
						continue
					}
					if say("%s and %s have their ends and it is said to be in %s", show(x), show(y), show(out)) {
						return
					}
				}
				continue
			}
			if lo == nil || hi == nil || least.Cmp(lo) != 0 || most.Cmp(hi) != 0 {
				if say("on %s and %s it goes from %s to %s, and is said to be in %s", show(x), show(y), least, most, show(out)) {
					return
				}
			}
		}
	}
	return
}

func TestARuleHoldsAtItsCorners(t *testing.T) {
	planted.Beside(t)
	ivs := cornerIVs(cornerEnds(63, 64, 128, 190, 256))
	every := func(only string, few int) (wrong []string, asked int) {
		var wg sync.WaitGroup
		var mu sync.Mutex
		for _, r := range cornerRules() {
			if only != "" && r.name != only {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				w, n := atItsCorners(r, ivs, few)
				mu.Lock()
				defer mu.Unlock()
				wrong, asked = append(wrong, w...), asked+n
				if n == 0 {
					wrong = append(wrong, r.name+": no corner is in its domain")
				}
			}()
		}
		wg.Wait()
		sort.Strings(wrong)
		return
	}
	wrong, asked := every("", 3)
	for _, w := range wrong {
		t.Error(w)
	}
	t.Logf("%d rules, %d intervals, %d corners asked", len(cornerRules()), len(ivs), asked)
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		rule string
		p    *bool
	}{{"shr", &PlantShiftCappedAt200}, {"add", &PlantEndsSaturate}, {"mul", &PlantEndsSaturate}} {
		*c.p = true
		wrong, _ := every(c.rule, 1)
		*c.p = false
		if len(wrong) == 0 {
			t.Errorf("with its fault planted %s holds at every corner still, so the test cannot fail", c.rule)
		} else {
			t.Log("planted, ", wrong[0])
		}
	}
}

// AND AN OPERATION OF THE IR, as the analysis comes to it: the statement's own rule, what relates it to what it was computed from, and what a guard on it says of its operands. One function for each operation and pair of
// intervals: r = x ∘ y, then the differences of r with x and with y, which the relational reading takes apart again; run by the interpreter over ℤ at the corners, every value in its fact.
//
// EVERY ROW A TARGET DECLARES IS ASKED: a name of a target's realizations that takes integers and gives one is in cornerCalls with what it means, or the test says which is not.

// cornerCall is a call's meaning over ℤ, and where it is chosen: the words pass writes u64+ only where ℤ's sum is in U.
type cornerCall struct {
	n   int
	val func(x, y *big.Int) *big.Int
	at  func(x, y *big.Int) bool
}

func cornerCalls() map[string]cornerCall {
	inU := func(x *big.Int) bool { return x.Sign() >= 0 && x.BitLen() <= 64 }
	inS := func(x *big.Int) bool { return x.IsInt64() }
	two := func(f func(z, x, y *big.Int) *big.Int) func(x, y *big.Int) *big.Int {
		return func(x, y *big.Int) *big.Int { return f(new(big.Int), x, y) }
	}
	id := func(x, _ *big.Int) *big.Int { return x }
	any2 := func(_, _ *big.Int) bool { return true }
	notZero := func(_, y *big.Int) bool { return y.Sign() != 0 }
	count := func(_, k *big.Int) bool { return k.Sign() >= 0 && k.BitLen() <= 10 }
	shl := func(x, k *big.Int) *big.Int { return new(big.Int).Lsh(x, uint(k.Int64())) }
	shr := func(x, k *big.Int) *big.Int { return new(big.Int).Rsh(x, uint(k.Int64())) }
	out := map[string]cornerCall{
		"u64-of": {1, func(x, _ *big.Int) *big.Int { return residueU(x) }, any2}, "int-of-u64": {1, func(x, _ *big.Int) *big.Int { return residueS(x) }, func(x, _ *big.Int) bool { return inU(x) }},
		"big-of": {1, id, func(x, _ *big.Int) bool { return inS(x) }}, "big-of-u64": {1, id, func(x, _ *big.Int) bool { return inU(x) }},
		"big-word": {1, id, func(x, _ *big.Int) bool { return inS(x) }}, "big-unsigned": {1, id, func(x, _ *big.Int) bool { return inU(x) }},
		"big+": {2, two((*big.Int).Add), any2}, "big-": {2, two((*big.Int).Sub), any2}, "big*": {2, two((*big.Int).Mul), any2},
		"big/": {2, two((*big.Int).Quo), notZero}, "big%": {2, two((*big.Int).Rem), notZero}, "big-mod": {2, two((*big.Int).Mod), func(_, y *big.Int) bool { return y.Sign() > 0 }},
		"big%-small": {2, two((*big.Int).Rem), func(_, y *big.Int) bool { return y.Sign() != 0 && inS(y) }},
		"big&":       {2, two((*big.Int).And), any2}, "big|": {2, two((*big.Int).Or), any2}, "big⊕": {2, two((*big.Int).Xor), any2},
		"big~": {1, func(x, _ *big.Int) *big.Int { return new(big.Int).Not(x) }, any2}, "big<<": {2, shl, count}, "big>>": {2, shr, count},
	}
	for op, f := range map[string]func(x, y *big.Int) *big.Int{"u64+": two((*big.Int).Add), "u64-": two((*big.Int).Sub), "u64*": two((*big.Int).Mul), "u64/": two((*big.Int).Quo), "u64%": two((*big.Int).Rem),
		"u64&": two((*big.Int).And), "u64|": two((*big.Int).Or), "u64^": two((*big.Int).Xor), "u64<<": shl, "u64>>": shr} {
		out[op] = cornerCall{2, f, func(x, y *big.Int) bool {
			switch {
			case !inU(x) || !inU(y), y.Sign() == 0 && (op == "u64/" || op == "u64%"), strings.Contains(op, "<<") && !count(x, y), strings.Contains(op, ">>") && !count(x, y):
				return false
			}
			return inU(f(x, y))
		}}
	}
	return out
}

// notCorners are the realized names over integers whose rule is not of a value: each with why it is asked elsewhere.
var notCorners = map[string]string{
	"big+!": "big+ into its first argument (TestAReceiverIsWrittenOnce and the rung's run)", "big-!": "big- so", "big*!": "big* so", "big/!": "big/ so", "big%!": "big% so", "big-of!": "big-of so",
	"big-fit": "a guard, x or a crash", "big-fit-signed": "a guard, x or a crash", "trap-if": "a guard",
	"pair-hi": "a pair's digit, which has no rule: ⊤ by its type", "pair-lo": "a pair's digit, which has no rule: ⊤ by its type",
	"pair-bigint": "of two digits, which has no rule",
}

// integerRows are the realized names of a target that take integers and give an integer, but for the language's own operators, which are the IR's operations.
func integerRows(tg *emit.Target) []string {
	integer := func(ty string) bool {
		k := tg.ValueType(ty)
		return k == "int" || k == "big" || k == "u64"
	}
	var out []string
	for n := range tg.Realized {
		p, ok := tg.Prims.Get(n)
		if !ok || len(p.Args) == 0 || !integer(p.Result) || !(strings.HasPrefix(n, "u64") || strings.HasPrefix(n, "big") || len(n) > 1 && strings.Contains(n, "-")) {
			continue
		}
		all := true
		for _, a := range p.Args {
			all = all && integer(a)
		}
		if all {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// cornerFunc is r = x ∘ y with what is computed from it after: made by hand, since a program's own is rewritten before a pass writes the calls.
func cornerFunc(x, y iv, s Stmt) *Func {
	f := &Func{Name: "corner", Params: []V{0, 1}, Types: []string{ivType(x), ivType(y)}}
	fresh := func(ty string) V { f.Types = append(f.Types, ty); return V(len(f.Types) - 1) }
	if s.Op.IsCmp() { // a guard, and on each side of it the two names it gives, their differences, sum and product
		c := fresh("bool")
		s.Res = []V{c}
		arm := func(rel, back string) *Region {
			a, b := fresh(f.Types[0]), fresh(f.Types[1])
			g := &Region{Pis: []Pi{{V: a, Of: 0, Other: 1, Rel: rel}, {V: b, Of: 1, Other: 0, Rel: back}}, T: TYield, Args: []V{a}}
			for _, op := range []Op{OSub, OAdd, OMul} {
				g.Stmts = append(g.Stmts, Stmt{Op: op, Args: []V{a, b}, Res: []V{fresh("int")}}, Stmt{Op: op, Args: []V{b, a}, Res: []V{fresh("int")}})
			}
			return g
		}
		flip := map[string]string{"lt": "gt", "gt": "lt", "le": "ge", "ge": "le", "eq": "eq", "ne": "ne"}
		not := map[string]string{"lt": "ge", "ge": "lt", "gt": "le", "le": "gt", "eq": "ne", "ne": "eq"}
		rel := map[Op]string{OEq: "eq", ONe: "ne", OLt: "lt", OLe: "le", OGt: "gt", OGe: "ge"}[s.Op]
		f.Body, f.Results = &Region{Stmts: []Stmt{s}, T: TBranch, Cond: c, Then: arm(rel, flip[rel]), Else: arm(not[rel], flip[not[rel]])}, []string{"int"}
		return f
	}
	r := fresh("int")
	s.Res, s.Args = []V{r}, s.Args[:len(s.Args):len(s.Args)]
	body := &Region{Stmts: []Stmt{s}, T: TYield, Args: []V{r}}
	then := func(op Op, a, b V) {
		body.Stmts = append(body.Stmts, Stmt{Op: op, Args: []V{a, b}, Res: []V{fresh("int")}})
	}
	then(OSub, r, 0)
	then(OSub, 0, r)
	then(OAdd, r, 0)
	if len(s.Args) > 1 {
		then(OSub, r, 1)
		then(OAdd, r, 1)
	}
	f.Body, f.Results = body, []string{"int"}
	return f
}

// ivType is the set of x as a type's text.
func ivType(x iv) string {
	lo, hi := "-inf", "+inf"
	if !x.nlo {
		lo = x.lo.String()
	}
	if !x.phi {
		hi = x.hi.String()
	}
	if x.nlo && x.phi {
		return "int"
	}
	return "int " + lo + " " + hi
}

// runCorners runs f at each pair of corners that at allows, and gives the first value outside its fact.
func runCorners(tg *emit.Target, f *Func, x, y iv, at func(a, b *big.Int) bool, calls map[string]cornerCall) (wrong string, asked int) {
	facts := analyse(tg, f)
	for _, a := range cornersOf(x) {
		for _, b := range cornersOf(y) {
			if !at(a, b) {
				continue
			}
			asked++
			in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, tg: tg, versions: true, facts: facts}
			in.host = func(name string, args []cval) ([]cval, bool) {
				c, ok := calls[name]
				if !ok {
					return nil, false
				}
				b := new(big.Int)
				if c.n == 2 {
					b = args[1].i
				}
				return []cval{{i: c.val(args[0].i, b)}}, true
			}
			in.bind(0, cval{i: a})
			in.bind(1, cval{i: b})
			in.region(f.Body)
			if in.off != nil {
				return fmt.Sprintf("x = %s of %s, y = %s of %s: %v", a, show(x), b, show(y), in.off), asked
			}
		}
	}
	return "", asked
}

func TestAnOperationHoldsAtItsCorners(t *testing.T) {
	planted.Beside(t)
	var tgs []*emit.Target
	for _, name := range []string{"go", "java", "browser", "windows"} {
		tg, err := emit.LoadTargetLayers(name, []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		tgs = append(tgs, tg)
	}
	calls := cornerCalls()
	named := map[string]bool{}
	for _, tg := range tgs {
		for _, n := range integerRows(tg) {
			named[n] = true
			if _, ok := calls[n]; !ok && notCorners[n] == "" {
				t.Errorf("%s: the row %s takes integers and gives one, and no corner of it is asked: say what it means in cornerCalls", tg.Name, n)
			}
			if _, ok := calls[n]; ok && notCorners[n] != "" {
				t.Errorf("%s is asked, and is said not to be", n)
			}
		}
	}
	for n := range notCorners {
		if !named[n] {
			t.Errorf("%s is said to be asked elsewhere, and no target has it", n)
		}
	}
	any2 := func(_, _ *big.Int) bool { return true }
	type row struct {
		name string
		s    Stmt
		at   func(a, b *big.Int) bool
	}
	var rows []row
	for op := OAdd; op < OPow; op++ { // a power is its products by then (pow.go), and its rule is asked above
		at, args := any2, []V{0, 1}
		switch op {
		case ODiv, ORem:
			at = func(_, b *big.Int) bool { return b.Sign() != 0 }
		case OMod:
			at = func(_, b *big.Int) bool { return b.Sign() > 0 }
		case OShl, OShr:
			at = func(_, b *big.Int) bool { return b.Sign() >= 0 && b.Cmp(big.NewInt(300)) <= 0 }
		case ONeg, ONot:
			args = args[:1]
		}
		rows = append(rows, row{op.String(), Stmt{Op: op, Args: args}, at})
		if op != ODiv && op != ORem && op != OMod && op != OShr {
			rows = append(rows, row{op.String() + " wrap", Stmt{Op: op, Args: args, Mode: MWrap}, at})
		}
	}
	for op := OEq; op <= OGe; op++ {
		rows = append(rows, row{"a guard, " + op.String(), Stmt{Op: op, Args: []V{0, 1}}, any2})
	}
	rows = append(rows, row{"y ≤ x", Stmt{Op: OThe, Type: "int", Args: []V{0, 1, 0}}, func(a, b *big.Int) bool { return b.Cmp(a) <= 0 }},
		row{"x ≤ y", Stmt{Op: OThe, Type: "int", Args: []V{0, 0, 1}}, func(a, b *big.Int) bool { return a.Cmp(b) <= 0 }})
	rows = append(rows, row{"x · x", Stmt{Op: OMul, Args: []V{0, 0}}, any2}, row{"x − x", Stmt{Op: OSub, Args: []V{0, 0}}, any2})
	var names []string
	for n := range calls {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c := calls[n]
		rows = append(rows, row{n, Stmt{Op: OCall, Name: n, Args: []V{0, 1}[:c.n]}, c.at})
	}
	ivs := cornerIVs(cornerEnds(32, 63, 64, 128))
	small := cornerIVs([]*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(-1), bigPow(63), new(big.Int).Sub(bigPow(63), big.NewInt(1)), new(big.Int).Sub(bigPow(64), big.NewInt(1)), bigPow(64), bigPow(128), big.NewInt(200), big.NewInt(255), bigPow(255), bigPow(256)})
	ask := func(only string, few int) (wrong []string, asked int) {
		var wg sync.WaitGroup
		var mu sync.Mutex
		if only != "" && !slices.ContainsFunc(rows, func(r row) bool { return r.name == only }) {
			t.Errorf("no operation is named %s", only)
		}
		for _, r := range rows {
			if only != "" && r.name != only {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				xs, ys, total := small, small, 0
				if len(r.s.Args) == 1 {
					xs, ys = ivs, []iv{exactIV(0)}
				}
				var mine []string
				for _, x := range xs {
					for _, y := range ys {
						for _, tg := range []*emit.Target{tgs[0], tgs[2]} { // windows' and Java's word is Go's, and the browser's matters to a residue
							if tg == tgs[2] && r.s.Mode != MWrap && r.s.Op != OCall || x.bot || y.bot || len(mine) >= few {
								continue
							}
							w, n := runCorners(tg, cornerFunc(x, y, r.s), x, y, r.at, calls)
							total += n
							if w != "" {
								mine = append(mine, r.name+" on "+tg.Name+": "+w)
							}
						}
					}
				}
				mu.Lock()
				defer mu.Unlock()
				wrong, asked = append(wrong, mine...), asked+total
				if total == 0 {
					wrong = append(wrong, r.name+": no corner is in its domain")
				}
			}()
		}
		wg.Wait()
		sort.Strings(wrong)
		return
	}
	wrong, asked := ask("", 2)
	for _, w := range wrong {
		t.Error(w)
	}
	t.Logf("%d operations, %d runs", len(rows), asked)
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		row string
		p   *bool
	}{{"u64-of", &PlantResidueReadThrough}, {"int-of-u64", &PlantResidueReadThrough}, {OShr.String(), &PlantShiftCappedAt200}, {"x ≤ y", &PlantUnboundedEndZero}} {
		*c.p = true
		wrong, _ := ask(c.row, 1)
		*c.p = false
		if len(wrong) == 0 {
			t.Errorf("with its fault planted %s holds at every corner still, so the test cannot fail", c.row)
		} else {
			t.Log("planted, ", wrong[0])
		}
	}
}

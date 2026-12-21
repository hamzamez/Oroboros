package build

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/ir"
)

// RANDOM GUARDS OVER THE INTEGERS, WITH AN ORACLE (guards-2026-12-13): nested tests of two integers of any size against the ends of the words and around them, with arithmetic in the
// arms, each compared with the same tree computed on math/big. The first forty found a wrong answer on the browser, `m / 2^32` at a word below 2^31, and refused more than half.
type gexpr func(env []*big.Int) *big.Int

type ggen struct{ r *rand.Rand }

var gends = []string{"0", "1", "-1", "2", "9", "10", "2147483648", "4294967296", "9007199254740992", "4611686018427387904", "9223372036854775807", "9223372036854775808",
	"-9223372036854775808", "-9223372036854775809", "18446744073709551615", "18446744073709551616", "1267650600228229401496703205376", "-1237940039285380274899124224", "7", "-7"}

func (g *ggen) end(n int) *big.Int {
	x, _ := new(big.Int).SetString(gends[g.r.Intn(n)], 10)
	return x
}

func glit(x *big.Int) string {
	if x.Sign() < 0 {
		return "(0 - " + new(big.Int).Neg(x).String() + ")"
	}
	return x.String()
}

// expr is a term over the first n names, its text and its meaning.
func (g *ggen) expr(names []string, deep int) (string, gexpr) {
	if deep == 0 || g.r.Intn(9) < 2 {
		if g.r.Intn(4) > 0 {
			i := g.r.Intn(len(names))
			return names[i], func(env []*big.Int) *big.Int { return env[i] }
		}
		c := g.end(8)
		return glit(c), func([]*big.Int) *big.Int { return c }
	}
	a, fa := g.expr(names, deep-1)
	if k := g.r.Intn(7); k > 4 {
		c := big.NewInt([]int64{3, 7, 10, 1 << 32, -5, 1 << 40}[g.r.Intn(6)])
		if k == 5 {
			return fmt.Sprintf("(%s / %s)", a, glit(c)), func(env []*big.Int) *big.Int { return new(big.Int).Quo(fa(env), c) }
		}
		return fmt.Sprintf("(%s %% %s)", a, glit(c)), func(env []*big.Int) *big.Int { return new(big.Int).Rem(fa(env), c) }
	}
	b, fb := g.expr(names, deep-1)
	switch g.r.Intn(3) {
	case 0:
		return "(" + a + " + " + b + ")", func(env []*big.Int) *big.Int { return new(big.Int).Add(fa(env), fb(env)) }
	case 1:
		return "(" + a + " - " + b + ")", func(env []*big.Int) *big.Int { return new(big.Int).Sub(fa(env), fb(env)) }
	}
	return "(" + a + " * " + b + ")", func(env []*big.Int) *big.Int { return new(big.Int).Mul(fa(env), fb(env)) }
}

func (g *ggen) body(names []string, deep int) (string, gexpr) {
	if deep == 0 {
		return g.expr(names, 2)
	}
	i := g.r.Intn(len(names))
	lo, hi := g.end(len(gends)), g.end(len(gends))
	if lo.Cmp(hi) > 0 {
		lo, hi = hi, lo
	}
	var test string
	var holds func(x *big.Int) bool
	switch g.r.Intn(4) {
	case 0:
		test, holds = fmt.Sprintf("%s >= %s && %s < %s", names[i], glit(lo), names[i], glit(hi)), func(x *big.Int) bool { return x.Cmp(lo) >= 0 && x.Cmp(hi) < 0 }
	case 1:
		test, holds = fmt.Sprintf("%s <= %s", names[i], glit(hi)), func(x *big.Int) bool { return x.Cmp(hi) <= 0 }
	case 2:
		test, holds = fmt.Sprintf("%s > %s", names[i], glit(lo)), func(x *big.Int) bool { return x.Cmp(lo) > 0 }
	default:
		test, holds = fmt.Sprintf("%s == %s", names[i], glit(hi)), func(x *big.Int) bool { return x.Cmp(hi) == 0 }
	}
	v := fmt.Sprintf("v%d", len(names))
	e, fe := g.expr(names, 2)
	a, fa := g.body(append(append([]string{}, names...), v), deep-1)
	b, fb := g.body(names, deep-1)
	return fmt.Sprintf("if %s { %s = %s; %s } else { %s }", test, v, e, a, b), func(env []*big.Int) *big.Int {
		if holds(env[i]) {
			return fa(append(append([]*big.Int{}, env...), fe(env)))
		}
		return fb(env)
	}
}

// guardProgram is a program that prints the tree at eight pairs, each made by a loop of a run-time count, and what it prints.
func guardProgram(seed int64) (string, string) {
	g := &ggen{rand.New(rand.NewSource(seed))}
	body, f := g.body([]string{"n", "m"}, 3)
	var ns, ms, want []string
	for k := 0; k < 8; k++ {
		n, m := new(big.Int).Add(g.end(len(gends)), big.NewInt(int64(g.r.Intn(3)-1))), g.end(len(gends))
		ns, ms = append(ns, fmt.Sprintf("k == %d -> %s", k, glit(n))), append(ms, fmt.Sprintf("k == %d -> %s", k, glit(m)))
		want = append(want, f([]*big.Int{n, m}).String())
	}
	return "use io\n" +
		"fn f(n ∈ Int, m ∈ Int) () { ignore(io.print_int(" + body + ")) }\n" +
		"fn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }\n" +
		"export fn run(q ∈ 0..3) () { loop k = 0 { k > 7 -> (); else -> { n = case { " + strings.Join(ns, "; ") + "; else -> 0 }; m = case { " + strings.Join(ms, "; ") +
		"; else -> 0 }; f(mk(q, n), mk(q, m)); again(k + 1) } } }\n" +
		"export fn main() () { run(2) }\n", strings.Join(want, " ")
}

func TestRandomGuards(t *testing.T) {
	seed := time.Now().UnixNano() % 1e9
	targets := []string{"go", "browser", "go", "browser", "go", "browser", "go", "browser", "windows"}
	if planted.Sample(len(targets)) < len(targets) { // a plain run's sample: one of each target
		targets = []string{"go", "browser", "windows"}
	}
	for k, target := range targets {
		src, want := guardProgram(seed + int64(k))
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("seed %d on %s: %v\n%s\ngot  %s\nwant %s", seed+int64(k), target, err, src, got, want)
		}
	}
	// the generator reaches the rule most of them rest on; each other has a program of its own (cmd/gen's TestGuardsOverTheIntegers)
	if !planted.Due(t) {
		return
	}
	ir.PlantPastTheWordTested = true
	failed := 0
	for k := int64(1); k <= 12; k++ {
		src, want := guardProgram(k)
		if got, err := runOn(t, src, []string{"go", "browser"}[k%2]); err != nil || got != want {
			failed++
		}
	}
	ir.PlantPastTheWordTested = false
	if failed == 0 {
		t.Error("a test past the words left a test: none of twelve fixed programs fails")
	}
}

// A CHAIN OF CONVERSIONS STARTS AT THE VARIABLE IT PASSES (ir/golang): (n - m) + m, its difference a word and the sum the unsigned word's, copied the difference's expression past the
// variable that held it, and Go refuses a variable nothing reads. One of 1,400 random programs.
func TestAConversionChainStartsAtItsVariable(t *testing.T) {
	const src = `use io
fn f(n ∈ Int, q ∈ 0..2, k ∈ 0..1) () {
    m = loop i = 0, x = if k == 0 { 2^63 } else { -1 } { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) }
    ignore(io.print_int(if n == 2^63 - 1 { if m < 2^62 { 1 } else { (n - m) + m } } else { 2 }))
}
export fn run(q ∈ 0..2, k ∈ 0..1) () { f(2^63 - 1, q, k); f(2^63, q, k) }
export fn main() () { run(2, 0); run(1, 1) }
`
	if got, err := runOn(t, src, "go"); err != nil || strings.Join(strings.Fields(got), " ") != "9223372036854775807 2 1 2" {
		t.Errorf("%q, %v", got, err)
	}
}

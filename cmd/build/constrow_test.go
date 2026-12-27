package build

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT IS THE LITERAL OF THE LEAST ROW THAT HOLDS IT AND ITS USES (ADR 0252). Each function compares, adds or joins a value of
// two words with a constant past int64, at the constant's own neighbours; main asks each at every pair of edges, and the answers
// are math/big's. `word` is the guard windows refused (W6: the numeral made once in the test and once before the branch), `far`
// the one that took x to ℤ, `both` a constant with one use in two words and one in ℤ.
// What each is written as, and the planted faults, are cmd/gen's TestAConstantIsItsRowsLiteral.
const constRowFns = "fn word(a ∈ 0..2^64-1, b ∈ 0..2^64-1) (Int) { x = a * b; if x > 5 && x < 2^63 { x / 2^32 } else { 0 - 1 } }\n" +
	"fn far(a ∈ 0..2^63-1, c ∈ -2^62..2^62) (Int) { x = ((2^31 + c) + (c * a)) - (7 + c); if x > 2^62 && x < 2^125 { x / 2^62 } else { 1 } }\n" +
	"fn below(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (Int) { x = a * b; if x < -2^100 { 1 } else { if x == 2^126 { 2 } else { 3 } } }\n" +
	"fn sum(a ∈ 0..2^63-1, b ∈ 0..2^62) (Int) { (a * b + 2^100 + 2^64 - 1) / 2^62 }\n"

func constRowProgram() (string, string) {
	const src = "use io\n\n" + constRowFns +
		"fn both(a ∈ 0..2^63-1, b ∈ 0..2^62) (Int) { x = a * b; k = 2^100; if x < k { k } else { 0 } }\n\n" +
		"export fn main() {\n" +
		"    t = array { 0, 1, 2, 2147483648, 4294967296, 4611686018427387903, 4611686018427387904, 9223372036854775807 }\n" +
		"    s = array { 0, 1, -1, 3, 4294967296, -4611686018427387904, 4611686018427387903, 4611686018427387904 }\n" +
		"    loop i = 0 {\n" +
		"        i < 64 -> {\n" +
		"            a = t[i / 8]\n" +
		"            c = s[i % 8]\n" +
		"            n = if c < 0 { 0 } else { c }\n" +
		"            io.print_int(word(a, n))\n" +
		"            io.print_int(far(a, c))\n" +
		"            io.print_int(below(a, c))\n" +
		"            io.print_int(sum(a, n))\n" +
		"            io.print_int(both(a, n))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	n := func(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }
	p := func(k uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), k) }
	var want []string
	say := func(v *big.Int) { want = append(want, v.String()) }
	one := func(v int64) { want = append(want, fmt.Sprint(v)) }
	for _, as := range []string{"0", "1", "2", "2147483648", "4294967296", "4611686018427387903", "4611686018427387904", "9223372036854775807"} {
		for _, cs := range []string{"0", "1", "-1", "3", "4294967296", "-4611686018427387904", "4611686018427387903", "4611686018427387904"} {
			a, c := n(as), n(cs)
			m := c
			if m.Sign() < 0 {
				m = new(big.Int)
			}
			x := new(big.Int).Mul(a, m)
			if x.Cmp(big.NewInt(5)) > 0 && x.Cmp(p(63)) < 0 {
				say(new(big.Int).Quo(x, p(32)))
			} else {
				one(-1)
			}
			y := new(big.Int).Mul(c, a)
			y.Add(y, new(big.Int).Sub(p(31), big.NewInt(7)))
			if y.Cmp(p(62)) > 0 && y.Cmp(p(125)) < 0 {
				say(new(big.Int).Quo(y, p(62)))
			} else {
				one(1)
			}
			z := new(big.Int).Mul(a, c)
			switch {
			case z.Cmp(new(big.Int).Neg(p(100))) < 0:
				one(1)
			case z.Cmp(p(126)) == 0:
				one(2)
			default:
				one(3)
			}
			w := new(big.Int).Add(x, p(100))
			w.Add(w, p(64))
			say(w.Quo(w.Sub(w, big.NewInt(1)), p(62)))
			if x.Cmp(p(100)) < 0 {
				say(p(100))
			} else {
				one(0)
			}
		}
	}
	return src, strings.Join(want, " ")
}

func TestAConstantOfTwoWordsAnswers(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	src, want := constRowProgram()
	for _, target := range []string{"go", "windows", "js", "java"} {
		got, err := runOnMayFail(t, src, target)
		if err != nil || got != want {
			t.Errorf("%s: want the integers' answers; %v\n got %s\nwant %s", target, err, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantFoldedArmExpanded = true
	defer func() { golang.PlantFoldedArmExpanded = false }()
	if got, err := runOnMayFail(t, src, "go"); err == nil && got == want {
		t.Error("with a folded value spelled from its definition Go should refuse a constant past its word, so the test can fail")
	}
}

// A GUARD'S FACT BOUNDS A DIVISION OF TWO WORDS (ir/expanddouble.go, quotient). n is held in two words for what it may be, and n / 3 stands where a guard
// has put n in [2³¹ + 1, 2³¹ + 2]: the choice read that, and the division's bounds n's own, so the function was chosen for two words and refused. A random
// guard's, seed 866618106, since ADR 0252. The second arm divides what is negative there.
func TestAGuardsFactBoundsADivision(t *testing.T) {
	planted.Beside(t)
	// z is 0, which no compile knows: known, each round is computed while compiling, and there is no division (ADR 0217)
	const src = "use io\nuse time\n\nfn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }\n" +
		"fn f(n ∈ Int) (Int) { if n > 2147483640 { n / 3 } else { if n > -2147483640 { n / 7 } else { if n % 5 < 0 { -1 } else { 1 } } } }\n" +
		"export fn main() {\n    z = if time.unix() < 0 { 1 } else { 0 }\n    t = array { z, 1 - z, 2 - z, 3 - z, 2 - z }\n    loop k = 0 {\n        k > 3 - z -> ()\n" +
		"        else -> { io.print_int(f(mk(t[k], case { k == 2 -> -2^90; k == 3 -> 2147483647; k == 1 -> -700; else -> 14 }))); again(k + 1) }\n    }\n}\n"
	const want = "2 -100 -1 715827882"
	for _, tg := range []string{"go", "js", "java", "windows"} {
		if got, err := runOn(t, src, tg); err != nil || got != want {
			t.Errorf("%s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	// and a quotient the prover puts in a word, its dividend's box giving a high digit past the divisor
	const fits = "use io\nuse time\n\nfn mk(q ∈ 0..3, a ∈ Int) (Int) { loop i = 0, x = a { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }\n" +
		"fn f(n ∈ Int, m ∈ Int) (Int) { if m >= -2^63 - 1 { (m * n - (n + m)) / 3 } else { 0 } }\n" +
		"export fn main() {\n    z = if time.unix() < 0 { 1 } else { 0 }\n    t = array { z, 1 - z, 2 - z, 3 - z }\n    loop k = 0 {\n        k > 3 - z -> ()\n" +
		"        else -> {\n            n = case { k == 2 -> 8; else -> 0 }\n            m = case { k == 3 -> 2^64 - 1; k == 1 -> -1; else -> 5 }\n" +
		"            io.print_int(f(mk(t[k], n), mk(t[k], m)))\n            again(k + 1)\n        }\n    }\n}\n"
	for _, tg := range []string{"go", "js", "windows"} {
		if got, err := runOn(t, fits, tg); err != nil || got != "-1 0 9 -6148914691236517205" {
			t.Errorf("%s: want -1 0 9 -6148914691236517205, got %q, %v", tg, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantQuotientOfTheBox = true
	defer func() { ir.PlantQuotientOfTheBox = false }()
	// of the first alone: the second's dividend has a box of its own that fits since a claim's bound is carried over the joins
	if _, err := runOn(t, src, "go"); err == nil || !strings.Contains(err.Error(), "its theory's kernel") {
		t.Errorf("with a quotient bounded by its dividend's box: want the function refused, got %v, of\n%s", err, src)
	}
}

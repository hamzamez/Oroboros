package main

import (
	"fmt"
	"math/big"
	"strings"
	"testing"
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
		"            ignore(io.print_int(word(a, n)))\n" +
		"            ignore(io.print_int(far(a, c)))\n" +
		"            ignore(io.print_int(below(a, c)))\n" +
		"            ignore(io.print_int(sum(a, n)))\n" +
		"            ignore(io.print_int(both(a, n)))\n" +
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
}

package ir

import (
	"math/big"
	"testing"
)

// THE POWER'S INTERVAL RULE IS SOUND AND ITS DEFINITION IS ℤ'S (ADR 0185).
// powIV holds xⁿ for every x and n of each box, the extremes at k ∈ {c, c + 1,
// d − 1, d}; and square-and-multiply, run in the interpreter, is xⁿ at every
// sample, 0⁰ = 1 and the negative bases of both parities included, capped (n
// in the word) or not.
func TestAPowerIsAMonoidHomomorphism(t *testing.T) {
	t.Parallel()
	boxes := [][4]int64{{-3, 3, 0, 5}, {-10, -2, 1, 7}, {0, 1, 0, 40}, {-1, 1, 3, 9}, {2, 9, 4, 4}, {-5, 0, 0, 1}, {-7, 7, 60, 63}}
	for _, b := range boxes {
		got := powIV(rangeIV(b[0], b[1]), rangeIV(b[2], b[3]))
		lo, hi := (*big.Int)(nil), (*big.Int)(nil)
		for x := b[0]; x <= b[1]; x++ {
			for n := b[2]; n <= b[3]; n++ {
				v := new(big.Int).Exp(big.NewInt(x), big.NewInt(n), nil)
				if !member(v, got) {
					t.Errorf("x ∈ [%d, %d], n ∈ [%d, %d]: %d^%d = %s outside powIV's %s", b[0], b[1], b[2], b[3], x, n, v, show(got))
				}
				if lo == nil || v.Cmp(lo) < 0 {
					lo = v
				}
				if hi == nil || v.Cmp(hi) > 0 {
					hi = v
				}
			}
		}
		// and exact: the rule's ends are attained
		if got.lo.big().Cmp(lo) != 0 || got.hi.big().Cmp(hi) != 0 {
			t.Errorf("x ∈ [%d, %d], n ∈ [%d, %d]: powIV is %s, the image [%s, %s]", b[0], b[1], b[2], b[3], show(got), lo, hi)
		}
	}
	for _, capped := range []bool{true, false} {
		term := powTerm("", capped)
		for _, x := range []int64{0, 1, -1, 2, -2, 3, -3, 10, -10, 1 << 31} {
			for _, n := range []int64{0, 1, 2, 3, 7, 8, 13, 31, 62, 63, 100} {
				want := new(big.Int).Exp(big.NewInt(x), big.NewInt(n), nil)
				seen, err := runFunc(term, []cval{intv(x), intv(n)})
				if err != nil {
					t.Fatalf("%d^%d: %v", x, n, err)
				}
				got := seen[term.Body.Args[0]]
				if got == nil || len(got.ints) == 0 || got.ints[len(got.ints)-1].Cmp(want) != 0 {
					t.Errorf("capped %v: %d^%d is %s, the term gave %v", capped, x, n, want, got)
				}
			}
		}
	}
}

// THE LEMMA BOUNDS EVERY PRODUCT (pow.go): x ∈ 0..10, n ∈ 0..5 has xⁿ in the
// word, so each product of its square-and-multiply is in [−10⁵, 10⁵] and a
// word, though the intervals alone grow r to x^(2ⁱ⁺¹ − 1). THE PLANTED FAULT:
// no bound carried, and the products leave the word for ℤ.
func TestThePowersLemmaBoundsItsProducts(t *testing.T) {
	src := "export fn f(x ∈ 0..10, n ∈ 0..5) (Int) { x ^ n }\n"
	bigOps := func(f *Func) int {
		c := 0
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OCall && len(s.Name) > 3 && s.Name[:3] == "big" {
					c++
				}
			}
		})
		return c
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		f, err := entryOn(t, target, src)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if n := bigOps(f); n != 0 {
			t.Errorf("%s: xⁿ in the word, its products words: %d bignum operations", target, n)
		}
	}
	PlantPowLemmaUnread = true
	f, err := entryOn(t, "go", src)
	PlantPowLemmaUnread = false
	if err == nil && bigOps(f) == 0 {
		t.Error("no bound carried: the products should leave the word for ℤ")
	}
}

// A POWER'S CLAIM ABOVE THE WORD IS DECIDED (ADR 0179, 0185): n^41 for n ∈ −10..10 is in −10⁴¹..10⁴¹, and n^k for
// k ∈ 0..41 in its hull, so the export's claim −2^340..2^340 is proven. The compiler that ships decides the claim on the
// power as one operation, by its interval rule, before the expansion (DecideExpanded after decideClaims), so the lemma's
// bound as a loop threshold, PlantLemmaNoThreshold's site, decides no verdict on this path (viagen-2026-12-06; the census).
func TestAPowersClaimAboveTheWordIsDecided(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"export fn calc(n ∈ -10..10) (-2^340..2^340) { n ^ 41 }\n",
		"export fn calc(n ∈ -10..10, k ∈ 0..41) (-2^340..2^340) { n ^ k }\n",
	} {
		for _, target := range []string{"go", "js", "java"} {
			if _, err := entryOn(t, target, src); err != nil {
				t.Errorf("%s: %s: %v", target, src, err)
			}
		}
	}
	// and refused where the hull leaves the claim: 10^42 past 2^139
	if _, err := entryOn(t, "go", "export fn calc(n ∈ -10..10, k ∈ 0..42) (-2^139..2^139) { n ^ k }\n"); err == nil {
		t.Error("n^k for k up to 42 under -2^139..2^139: want the claim refused")
	}
}

// A POWER'S END PAST THE CAP IS ∞, decided exactly (reducerdel-2026-12-06 §4c): bits·k compared in int64 wrapped for an exponent past
// 2⁶³ / bits, 63·2⁶² under the cap, and `x ^ y` with both in 0..2^62 computed 2⁶² raised to 2⁶² for ever. The bound's end is ∞,
// and the product that wrapped is the exact one here.
func TestAPowersEndPastTheCapIsInfinite(t *testing.T) {
	t.Parallel()
	k := new(big.Int).Lsh(big.NewInt(1), 62)
	if got := powBits(63, k); got.Cmp(big.NewInt(endCap)) <= 0 || got.Sign() <= 0 {
		t.Errorf("63·2⁶² = %v, which is past the cap", got)
	}
	if got := powBits(4, k); got.Cmp(big.NewInt(endCap)) <= 0 {
		t.Errorf("4·2⁶² = %v, which wraps to 0 in int64 and is past the cap", got)
	}
	x := iv{lo: ei(0), hi: ep{}}
	x.hi, _ = fromBig(k)
	if p := pointPowIV(x, k); !p.phi {
		t.Errorf("[0, 2⁶²]^(2⁶²) = %+v, want its upper end ∞", p)
	}
}

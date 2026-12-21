package ir

import (
	"fmt"
	"math/big"
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// THE 2-BY-1 DIVISION BY AN INVARIANT IS ITS RECIPROCAL'S PRODUCT (emit/double.oro's divqr and remqr; Möller and Granlund 2011,
// Theorem 1): each instance at its constant d, decided under its digits' sets on Go and the JVM, run by the IR's interpreter over
// ℤ, answers ⌊x / d⌋ and x mod d for every natural x whose high digit is below d: the edges (x = 0, x = d·B − 1, the high digit's
// and the low digit's ends) and random ones, for small divisors, odd and even, a large prime, and divisors near 2^62, whose
// normalizing shift is 1. The fault drops the first correction, r > q0, which a random dividend meets often (the second, r >= n, is
// rare by the theorem's own count, and no dividend here met it).
func TestTheDivisionByAnInvariantIsItsReciprocal(t *testing.T) {
	B := new(big.Int).Lsh(big.NewInt(1), 64)
	r := rand.New(rand.NewSource(7))
	divisors := []int64{3, 5, 6, 7, 10, 12, 1000, 1000000007, 4611686018427387903, 4611686018427387901, 3074457345618258603}
	check := func(tg *emit.Target, plant bool) (wrong int) {
		for _, d := range divisors {
			D := big.NewInt(d)
			fq, err := doubleCallee(tg, fmt.Sprintf("divqr~%d", d))
			if err != nil {
				t.Fatalf("%s: divqr~%d: %v", tg.Name, d, err)
			}
			fr, err := doubleCallee(tg, fmt.Sprintf("remqr~%d", d))
			if err != nil {
				t.Fatalf("%s: remqr~%d: %v", tg.Name, d, err)
			}
			var xs []*big.Int
			top := new(big.Int).Sub(new(big.Int).Mul(D, B), big.NewInt(1)) // d·B − 1, the largest dividend
			for _, x := range []*big.Int{big.NewInt(0), big.NewInt(1), new(big.Int).Sub(B, big.NewInt(1)), B, top,
				new(big.Int).Sub(top, D), new(big.Int).Mul(D, D)} {
				if x.Cmp(top) <= 0 {
					xs = append(xs, x)
				}
			}
			for i := 0; i < 400; i++ {
				xs = append(xs, new(big.Int).Rand(r, new(big.Int).Add(top, big.NewInt(1))))
			}
			for _, x := range xs {
				h, l := new(big.Int).QuoRem(x, B, new(big.Int))
				q, m := new(big.Int).QuoRem(x, D, new(big.Int))
				oq, err := runResults(fq, []cval{{i: h}, {i: l}})
				if err != nil {
					t.Fatalf("%s: divqr~%d(%v): %v", tg.Name, d, x, err)
				}
				om, err := runResults(fr, []cval{{i: h}, {i: l}})
				if err != nil {
					t.Fatalf("%s: remqr~%d(%v): %v", tg.Name, d, x, err)
				}
				if len(oq) != 1 || oq[0].i.Cmp(q) != 0 || len(om) != 1 || om[0].i.Cmp(m) != 0 {
					if !plant {
						t.Fatalf("%s: %v by %d is %v rem %v, want %v rem %v", tg.Name, x, d, oq, om, q, m)
					}
					wrong++
				}
			}
		}
		return wrong
	}
	for _, target := range []string{"go", "java"} {
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", target))
		if err != nil {
			t.Fatal(err)
		}
		check(tg, false)
	}
	// the planted fault, on a target of its own (an instance is cached by its target)
	emit.PlantRecipOneCorrection = true
	defer func() { emit.PlantRecipOneCorrection = false }()
	tg, err := emit.LoadTarget(filepath.Join("..", "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	if n := check(tg, true); n == 0 {
		t.Error("PlantRecipOneCorrection: every quotient right still, so this test cannot see the fault")
	} else {
		t.Logf("PlantRecipOneCorrection: %d answers wrong", n)
	}
}

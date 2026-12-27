package build

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// EXACT NUMBERS: next/exact's determinant and solution held on random matrices to elimination over math/big's fractions, which shares nothing with Bareiss' but the answer; and residue.factors' product.

const exactProgram = `use next/exact
use next/matrix
use io
` + wording + `
// numbers of a few digits, a third of them 0, and in every fourth matrix of up to 47 bits; every third matrix has a row that is the sum of two others, or twice another
fn drawn(k ∈ Nat, rows ∈ 1..7, cols ∈ 1..8, s0 ∈ 1..2147483646) {
    var t := array { 0 : _ ∈ 0..rows * cols - 1 }
    s = loop i = 0, s = s0 invariant 0 <= i {
        i >= rows * cols -> s
        else -> { (x, s1) = word(s); t[i] := if x % 3 == 0 { 0 } else if k % 4 == 3 { x / 2 - 2^40 } else { x % 199 - 99 }; again(i + 1, s1) }
    }
    if k % 3 == 2 && rows >= 3 { loop j = 0 invariant 0 <= j { j >= cols -> (); else -> { t[(rows - 1) * cols + j] := t[j] + t[cols + j]; again(j + 1) } } } else { () }
    (t, s)
}
export fn main() {
    ignore(loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 40 -> s0
        else -> {
            n = 1 + k % 7
            (t, s1) = drawn(k, n, n, s0)
            (b, s2) = drawn(0, n, 1, s1)
            a = record { rows : n, cols : n, t : t }
            io.print_line(decimal(exact.determinant(a)))
            (d, y) = exact.solve(a, b)
            if d == 0 { io.print_line("none") } else { row_of(y) }
            again(k + 1, s2)
        }
    })
}
`

func TestADeterminantAndASolutionAreMathBigs(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	drawn := func(k, rows, cols int) []*big.Int {
		m := make([]*big.Int, rows*cols)
		for i := range m {
			switch x := d.word(); {
			case x%3 == 0:
				m[i] = new(big.Int)
			case k%4 == 3:
				m[i] = big.NewInt(x/2 - 1<<40)
			default:
				m[i] = big.NewInt(x%199 - 99)
			}
		}
		if k%3 == 2 && rows >= 3 {
			for j := range cols {
				m[(rows-1)*cols+j] = new(big.Int).Add(m[j], m[cols+j])
			}
		}
		return m
	}
	var w strings.Builder
	singular, exchanged := 0, 0
	for k := range 40 {
		n := 1 + k%7
		a, b := drawn(k, n, n), drawn(0, n, 1)
		det, x, moved := byFractions(a, b, n)
		fmt.Fprintln(&w, det)
		if moved {
			exchanged++
		}
		if det.Sign() == 0 {
			singular++
			fmt.Fprintln(&w, "none")
			continue
		}
		for _, v := range x {
			v.Mul(v, new(big.Rat).SetInt(det))
			if !v.IsInt() {
				t.Fatalf("Cramer's rule gives a whole number, and here %s", v)
			}
			fmt.Fprint(&w, " ", v.Num())
		}
		fmt.Fprintln(&w)
	}
	if singular < 5 || singular > 30 || exchanged < 3 {
		t.Fatalf("%d matrices of 40 have the determinant 0 and %d change rows: this tries too little", singular, exchanged)
	}
	relateHolds(t, strings.Replace(exactProgram, "SEED", fmt.Sprint(seed), 1), w.String(), "exact.oro",
		[2]string{"again(k + 1, p, if up == k { s } else { -s })", "again(k + 1, p, s)"},                         // two rows changed places, and the sign is as it was
		[2]string{"again(k + 1, p, if up == k { s } else { -s })", "again(k + 1, 1, if up == k { s } else { -s })"}, // divided by 1 and not by the number before
		[2]string{"(p * m[i * cols + j] - x * m[k * cols + j]) / c", "(p * m[i * cols + j] - x * m[k * cols + j]) / p"})
}

// byFractions is Gauss' elimination over the fractions: a's determinant, the x of a · x = b, and whether two rows changed places.
func byFractions(a, b []*big.Int, n int) (*big.Int, []*big.Rat, bool) {
	m := make([][]*big.Rat, n)
	for i := range m {
		for j := range n {
			m[i] = append(m[i], new(big.Rat).SetInt(a[i*n+j]))
		}
		m[i] = append(m[i], new(big.Rat).SetInt(b[i]))
	}
	det, moved := big.NewRat(1, 1), false
	for k := range n {
		up := k
		for up < n && m[up][k].Sign() == 0 {
			up++
		}
		if up == n {
			return new(big.Int), nil, moved
		}
		if up != k {
			m[up], m[k] = m[k], m[up]
			det.Neg(det)
			moved = true
		}
		det.Mul(det, m[k][k])
		for i := range n {
			if i == k {
				continue
			}
			q := new(big.Rat).Quo(m[i][k], m[k][k])
			for j := range n + 1 {
				m[i][j] = new(big.Rat).Sub(m[i][j], new(big.Rat).Mul(q, m[k][j]))
			}
		}
	}
	x := make([]*big.Rat, n)
	for i := range x {
		x[i] = new(big.Rat).Quo(m[i][n], m[i][i])
	}
	return new(big.Int).Set(det.Num()), x, moved
}

// TestWhatExactNumbersClaimIsProven changes a claim or what it rests on, one at a time, and reads the refusal; and a solution that a wrong division gives is not answered.
func TestWhatExactNumbersClaimIsProven(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	const (
		solve = `use next/exact
use next/matrix
use io
export fn main() {
    (d, y) = exact.solve(matrix.of(3, 3, fn(i, j) { (i + 2) * (j + 3) mod 7 + i }), array { 1, 2, 3 })
    io.print_line(decimal(d) ++ " " ++ decimal(y[0]))
}
`
		parts = `use next/residue
use io
export fn main() { loop n = 60 { n > 61 -> (); else -> { (t, m) = residue.factors(n); io.print_line(decimal(m)); again(n + 1) } } }
`
	)
	if got := relateRun(t, "../../lib", parts, "go"); got != "4\n1\n" {
		t.Fatalf("60 is a product of four primes and 61 of one: %q", got)
	}
	if got := relateRun(t, "../../lib", solve, "go"); strings.HasPrefix(got, "refused: ") {
		t.Fatalf("the library as it is: %s", got)
	}
	for _, f := range []struct{ use, file, from, to, says string }{
		{solve, "exact.oro", "        row(t, y, n, i) == d * b[i] -> again(i + 1)\n", "        i >= 0 -> again(i + 1)\n", "refused: "},
		{solve, "exact.oro", "again(j + 1, s + t[i * n + j] * y[j])", "again(j + 1, s + t[i * n + j])", "refused: "},
		{solve, "exact.oro", "else if holds(t, b, s * c, y, n) { (s * c, y) }", "else if holds(t, b, s * c, y, n) { (c + s, y) }", "refused: "},
		{solve, "exact.oro", "- x * m[k * cols + j]) / c", "- x * m[k * cols + j]) / p", "a division left something"},
		{parts, "residue.oro", "        i >= m -> left == 1\n", "        i >= m -> true\n", "refused: "},
		{parts, "residue.oro", "        int.rest(left, t[i]) != 0 -> false\n", "", "refused: "},
		{parts, "residue.oro", "t[m] := d; again(m + 1, left / d)", "t[m] := d; again(m + 1, left / d / 2 + 1)", "the product of what was found is another number"},
	} {
		got := relateRun(t, changedLibrary(t, f.file, f.from, f.to), f.use, "go")
		if !strings.Contains(got, f.says) || f.says == "refused: " && !strings.Contains(got, "does not") {
			t.Errorf("%s with %q for %q: %.300s", f.file, f.to, f.from, got)
		}
		t.Logf("%q: %.200s", f.to, got)
	}
}

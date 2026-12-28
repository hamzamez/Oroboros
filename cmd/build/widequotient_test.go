package build

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A QUOTIENT OF TWO WORDS BY A CONSTANT IS TWO WORDS (ir/double.go, kept; ir/expanddouble.go, keptQuotient; targets/theory/double.oro, equo and esgn; widequotient-2026-12-28). A product of two words over 3 passes a word, and the
// quotient and the product were both held as integers of any size for it: 17,390 lines on Windows where there are 20. Each function divides by one constant, small, large, or a power of two, a dividend that may be negative or fills
// both words, and prints every part of the quotient: its low bits, its high ones, its order, and a second quotient of it. The answers are math/big's.
func TestAQuotientOfTwoWordsIsTwoWords(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	big63 := new(big.Int).Lsh(big.NewInt(1), 63)
	top := func(k uint) *big.Int { return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), k), big.NewInt(1)) }
	draw := func(lo, hi *big.Int) *big.Int { // an end of the range, a number beside zero, or any
		switch r.Intn(6) {
		case 0:
			return lo
		case 1:
			return hi
		case 2:
			return big.NewInt(int64(r.Intn(3)))
		}
		n := new(big.Int).Sub(hi, lo)
		return n.Add(n.Rand(r, n.Add(n, big.NewInt(1))), lo)
	}
	divisors := []int64{3, 7, 8, 1 << 40, 10, 1000000007, 1<<62 - 1, 1 << 62, 1 + r.Int63n(1<<61), 2 + r.Int63n(1000)}
	var defs, calls strings.Builder
	var want []string
	for i, d := range divisors {
		alo, ahi, blo, bhi := new(big.Int).Neg(big63), top(63), big.NewInt(0), top(62)
		sets := "a ∈ -2^63..2^63-1, b ∈ 0..2^62-1"
		if i%2 == 0 {
			alo, ahi, bhi, sets = big.NewInt(0), top(64), top(64), "a ∈ 0..2^64-1, b ∈ 0..2^64-1"
		}
		e := 2 + r.Int63n(1<<40)
		fmt.Fprintf(&defs, `fn f%d(%s) () {
    q = a * b / %d
    io.print_int(q mod 2^30)
    io.print(" ")
    io.print_int((q >> 30) mod 2^40)
    io.print(" ")
    io.print_int((q >> 70) mod 2^50)
    io.print(if q < 0 { "-" } else { if q > 2^64 { "+" } else { "=" } })
    io.print_int(((q / %d) >> 20) mod 2^45)
    io.print(" ")
}
`, i, sets, d, e)
		for range 3 {
			a, b := draw(alo, ahi), draw(blo, bhi)
			fmt.Fprintf(&calls, "    f%d(if z { 1 } else { %s }, if z { 1 } else { %s })\n", i, a, b)
			q := new(big.Int).Mul(a, b)
			q.Quo(q, big.NewInt(d))
			part := func(x *big.Int, from, n uint) string {
				return new(big.Int).And(new(big.Int).Rsh(x, from), top(n)).String()
			}
			sign := "="
			if q.Sign() < 0 {
				sign = "-"
			} else if q.Cmp(new(big.Int).Lsh(big.NewInt(1), 64)) > 0 {
				sign = "+"
			}
			want = append(want, part(q, 0, 30), part(q, 30, 40), part(q, 70, 50), sign+part(new(big.Int).Quo(q, big.NewInt(e)), 20, 45))
		}
	}
	src := "use io\nuse time\n" + defs.String() + "export fn main() () {\n    z = time.unix() < 0\n" + calls.String() + "}\n"
	for _, target := range []string{"go", "java", "windows", "windows32"} {
		answersOn(t, src, strings.Join(want, " "), target)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantWideSignDropped = true
	notWithout(t, src, strings.Join(want, " "), "go")
	ir.PlantWideSignDropped = false
}

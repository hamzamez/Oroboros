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

// ofTwoWords runs the definitions defs and main's calls on each target, its answers the want: with the sign dropped they are not.
func ofTwoWords(t *testing.T, defs, calls string, want []string, targets ...string) {
	src := "use io\nuse time\n" + defs + "export fn main() () {\n    z = time.unix() < 0\n" + calls + "}\n"
	for _, target := range targets {
		answersOn(t, src, strings.Join(want, " "), target)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantWideSignDropped = true
	notWithout(t, src, strings.Join(want, " "), "go")
	ir.PlantWideSignDropped = false
}

// top is 2^k − 1, and drawn an end of [lo, hi], a number beside zero, or any of it.
func top(k uint) *big.Int { return new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), k), big.NewInt(1)) }

func drawn(r *rand.Rand, lo, hi *big.Int) *big.Int {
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

// A QUOTIENT OF TWO WORDS BY A CONSTANT IS TWO WORDS (ir/double.go, kept; ir/expanddouble.go, keptQuotient; targets/theory/double.oro, equo and esgn; widequotient-2026-12-28). A product of two words over 3 passes a word, and the
// quotient and the product were both held as integers of any size for it: 17,390 lines on Windows where there are 20. Each function divides by one constant, small, large, or a power of two, a dividend that may be negative or fills
// both words, and prints every part of the quotient: its low bits, its high ones, its order, and a second quotient of it. The same by a word known only while running, where the
// quotient was two words or the dividend's high digit not proven below the divisor: `a * b % n` was 8,329 lines on Windows. The answers are math/big's.
func TestAQuotientOfTwoWordsIsTwoWords(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	least := new(big.Int).Lsh(big.NewInt(-1), 63)
	draw := func(lo, hi *big.Int) *big.Int { return drawn(r, lo, hi) }
	divisors := []int64{3, 7, 8, 1<<62 - 1, 2 + r.Int63n(1<<61)}
	var defs, calls strings.Builder
	var want []string
	for i, d := range divisors {
		alo, ahi, blo, bhi := least, top(63), big.NewInt(0), top(62)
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
		for n := range 2 {
			a, b := draw(alo, ahi), draw(blo, bhi)
			if n == 0 { // the widest there is, negative where it may be: the fault below is seen whatever is drawn
				a, b = alo, bhi
				if a.Sign() == 0 {
					a = ahi
				}
			}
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
	ofTwoWords(t, defs.String(), calls.String(), want, "go", "java", "windows", "windows32")
}

// The same by a word of the run.
func TestTwoWordsAreDividedByAnyWord(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	least := new(big.Int).Lsh(big.NewInt(-1), 63)
	draw := func(lo, hi *big.Int) *big.Int { return drawn(r, lo, hi) }
	var defs, calls strings.Builder
	var want []string
	// by a word of the run: the quotient in two words, the truncated remainder and the Euclidean one, and the remainder where the quotient is proven one digit
	for i, signed := range []bool{false, true} {
		sets, alo, ahi, wtop := "a ∈ 0..2^64-1, b ∈ 0..2^64-1, w ∈ 1..2^64-1", big.NewInt(0), top(64), top(64)
		if signed {
			sets, alo, ahi, wtop = "a ∈ -2^63..2^63-1, b ∈ 0..2^63-1, w ∈ 1..2^63-1", least, top(63), top(63)
		}
		fmt.Fprintf(&defs, `fn g%d(%s) () {
    q = a * b / w
    io.print_int(q mod 2^40)
    io.print(" ")
    io.print_int((q >> 40) mod 2^40)
    io.print(" ")
    io.print_int((q >> 80) mod 2^40)
    io.print(" ")
    r = a * b %% w
    io.print_int(r / 2)
    io.print(" ")
    io.print_int(r %% 1000)
    io.print(" ")
    io.print_int(((a * b) mod w) / 2)
    io.print(" ")
    io.print_int(if 0 <= a && a < w { a * b %% w / 2 } else { 0 })
    io.print(" ")
}
`, i, sets)
		for n := range 5 {
			a, b, w := draw(alo, ahi), draw(big.NewInt(0), ahi), draw(big.NewInt(1), wtop)
			if w.Sign() == 0 || n%3 == 0 {
				w = big.NewInt(1 + r.Int63n(50))
			}
			if n == 0 && signed {
				a, b = alo, ahi
			}
			fmt.Fprintf(&calls, "    g%d(if z { 1 } else { %s }, if z { 1 } else { %s }, if z { 1 } else { %s })\n", i, a, b, w)
			x := new(big.Int).Mul(a, b)
			q, rem := new(big.Int).QuoRem(x, w, new(big.Int))
			half := func(v *big.Int) string { return new(big.Int).Quo(v, big.NewInt(2)).String() }
			digit := "0"
			if a.Sign() >= 0 && a.Cmp(w) < 0 {
				digit = half(rem)
			}
			for _, from := range []uint{0, 40, 80} {
				want = append(want, new(big.Int).And(new(big.Int).Rsh(q, from), top(40)).String())
			}
			want = append(want, half(rem), new(big.Int).Rem(rem, big.NewInt(1000)).String(), half(new(big.Int).Mod(x, w)), digit)
		}
	}
	ofTwoWords(t, defs.String(), calls.String(), want, "go", "java", "windows") // i686 has no division of two words by one of 64 bits: numerals, tested on their own
}

// The same is asked of the text: on Go no integer of any size is left, and one 2-by-1 division where the quotient is one digit.
func TestAProductByAWordIsDividedInTwoWords(t *testing.T) {
	planted.Beside(t)
	const src = "export fn run(a ∈ 0..2^63-1, b ∈ 0..2^63-1, n ∈ 1..2^63-1) (Int) { if a < n { a * b % n } else { a * b / n mod 2^40 } }\n"
	if s := emittedFor(t, src, "go", ""); strings.Contains(s, "big.") || strings.Count(s, "bits.Div64") != 2 {
		t.Fatalf("want two divisions of two words, one in each arm, and no integer of any size:\n%s", s)
	}
	if !planted.Due(t) {
		return
	}
	s := emittedFor(t, src, "go", "ir.PlantQuotientInAWord")
	if !strings.Contains(s, "big.") {
		t.Errorf("with a quotient in a word or nowhere, the second arm should be an integer of any size:\n%s", s)
	}
}

// A RESIDUE BY AN UNSIGNED WORD IS U's WHATEVER THE DIVIDEND'S WORD (ir/words.go): `a mod w` for a small a and a w past 2^63 was refused on every target, the rule reading the dividend alone.
func TestAResidueByAnUnsignedWord(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
fn f(a ∈ 0..100, w ∈ 1..2^64-1) () {
    io.print_int((a mod w) + (w mod (a + 1)))
    io.print(" ")
}
export fn main() () {
    z = time.unix() < 0
    f(if z { 1 } else { 100 }, if z { 1 } else { 18446744073709551615 })
    f(if z { 1 } else { 100 }, if z { 1 } else { 7 })
}
`
	const want = "178 9" // 100 + (2^64 - 1) mod 101, and 100 mod 7 + 7 mod 101
	answersOn(t, src, want, "go", "java", "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	ir.PlantModByItsDividend = true
	notWithout(t, src, want, "go")
	ir.PlantModByItsDividend = false
}

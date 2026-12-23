package build

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// TOTALS SAYS WHAT A LIST CAN ADD UP TO (examples/num/totals.oro): against every one of the 2ⁿ sums, each made, on random lists of a fresh seed.
func TestTotalsAreTheSums(t *testing.T) {
	t.Parallel()
	totals := golibEncoding(t, "../../examples/num/totals.oro")
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for n := range 11 {
		var in []string
		made, sum := map[int]bool{0: true}, 0
		for range n {
			w := r.Intn([]int{5, 90, 1000}[n%3])
			in, sum = append(in, fmt.Sprint(w)), sum+w
			next := map[int]bool{}
			for m := range made {
				next[m], next[m+w] = true, true
			}
			made = next
		}
		gap, half := 0, 0
		for made[gap] {
			gap++
		}
		for m := range made {
			if 2*m <= sum && m > half {
				half = m
			}
		}
		want := fmt.Sprintf("%d totals of 0 to %d\nthe first that cannot be made is %d\nthe most even parts are %d and %d\n", len(made), sum, gap, half, sum-half)
		if got := totals(strings.Join(in, "\n")); got != want {
			t.Errorf("of %v:\n%swant\n%s", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"3 x":          "totals: not a number: x\nexit status 1\n",
		"3 -1":         "totals: below 0, or a sum past 2^30: -1\nexit status 1\n",
		"1 1073741824": "totals: below 0, or a sum past 2^30: 1073741824\nexit status 1\n",
	} {
		if got := totals(in); got != want {
			t.Errorf("of %s:\n%swant\n%s", in, got, want)
		}
	}
}

// AN INTEGER'S DIGITS, AND A NUMBER READ FROM BYTES, are Go's (targets/go/math/big.oro): the digits against Bits, and the text, the JSON and the gob against the methods, their
// errors' words among them. A table written after SetBitsOf took it is no part of the number.
func TestTheDigitsOfAnInteger(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-tools/digits.oro")("")
	var o strings.Builder
	x := new(big.Int).Exp(big.NewInt(3), big.NewInt(201), nil)
	for _, w := range x.Bits() {
		fmt.Fprint(&o, uint64(w), " ")
	}
	fmt.Fprintln(&o, len(x.Bits()))
	fmt.Fprintln(&o, 0, x)
	fmt.Fprintln(&o, 0)
	fmt.Fprintln(&o, new(big.Int).SetBits([]big.Word{5, 1<<64 - 1, 0, 0}))
	read := func(z fmt.Stringer, err error) {
		if err != nil {
			fmt.Fprintln(&o, err)
		} else {
			fmt.Fprintln(&o, z)
		}
	}
	z, q := new(big.Int), new(big.Rat)
	read(z, z.UnmarshalText([]byte("-0x1f")))
	read(z, z.UnmarshalText([]byte("12three")))
	z = new(big.Int)
	read(z, z.UnmarshalJSON([]byte("null")))
	read(z, z.UnmarshalJSON([]byte("123456789012345678901234567890")))
	b, _ := x.GobEncode()
	read(z, z.GobDecode(b))
	read(z, z.GobDecode([]byte("x")))
	read(q, q.UnmarshalText([]byte("-6/8")))
	read(q, q.UnmarshalText([]byte("6/zero")))
	b, _ = big.NewRat(22, 7).GobEncode()
	read(q, q.GobDecode(b))
	read(q, q.GobDecode([]byte("xyz")))
	sameLines(t, got, o.String())
}

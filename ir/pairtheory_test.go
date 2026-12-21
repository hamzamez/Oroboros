package ir

import (
	"fmt"
	"math/big"
	"math/rand"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// THE PAIR IS ITS THEORY (iota-research §5 item 3): JavaScript's U, two digits of 32 bits (ADR 0151), is the double word's theory
// (emit/double.oro) at its parameter width = 32, ℤ/2⁶⁴ over ℤ/2³², each operation an instance decided once under its digits' set
// and run here against ℤ by the IR's interpreter. Its kernel's product is the schoolbook product by half digits, since two digits'
// product passes the browser's word; a shift by a count known at run time is vshl or vshru, at every count. PlantPairKernelHost takes the host's product, as at width 64, and the decision refuses it.
func TestThePairIsItsTheory(t *testing.T) {
	B := new(big.Int).Lsh(big.NewInt(1), 32)
	M := new(big.Int).Lsh(big.NewInt(1), 64)
	digits := func(x *big.Int) (h, l *big.Int) {
		x = new(big.Int).Mod(x, M)
		return new(big.Int).QuoRem(x, B, new(big.Int))
	}
	load := func() *emit.Target {
		tg, err := emit.LoadTarget(filepath.Join("..", "targets", "browser"))
		if err != nil {
			t.Fatal(err)
		}
		if emit.DigitWidth(tg) != 32 {
			t.Fatalf("the browser's digit is %d bits, where its U is a pair of 32", emit.DigitWidth(tg))
		}
		return tg
	}
	// the planted fault first, on a target of its own (an instance is cached by its target)
	emit.PlantPairKernelHost = true
	if _, err := doubleCallee(load(), "mul"); err == nil {
		t.Error("PlantPairKernelHost: the product of two digits by the host's multiply was decided, so this test cannot see the kernel")
	}
	emit.PlantPairKernelHost = false
	tg := load()
	r := rand.New(rand.NewSource(1))
	var vals []*big.Int
	for _, s := range []string{"0", "1", "4294967295", "4294967296", "9223372036854775807", "9223372036854775808",
		"18446744073709551615", "65535", "65536", "281474976710655"} {
		v, _ := new(big.Int).SetString(s, 10)
		vals = append(vals, v)
	}
	for i := 0; i < 20; i++ {
		vals = append(vals, new(big.Int).Rand(r, M))
	}
	run := func(fn string, args ...*big.Int) []*big.Int {
		f, err := doubleCallee(tg, fn)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		var in []cval
		for _, a := range args {
			in = append(in, cval{i: a})
		}
		out, err := runResults(f, in)
		if err != nil {
			t.Fatalf("%s%v: %v", fn, args, err)
		}
		var res []*big.Int
		for _, o := range out {
			res = append(res, o.i)
		}
		return res
	}
	same := func(what string, got []*big.Int, want *big.Int) {
		t.Helper()
		wh, wl := digits(want)
		if len(got) != 2 || got[0] == nil || got[1] == nil || got[0].Cmp(wh) != 0 || got[1].Cmp(wl) != 0 {
			t.Errorf("%s: got %v, want (%v, %v)", what, got, wh, wl)
		}
	}
	mod := func(x *big.Int) *big.Int { return new(big.Int).Mod(x, M) }
	ones := new(big.Int).Sub(M, big.NewInt(1))
	for i, x := range vals {
		xh, xl := digits(x)
		same(fmt.Sprintf("neg(%v)", x), run("neg", xh, xl), mod(new(big.Int).Neg(x)))
		same(fmt.Sprintf("enot(%v)", x), run("enot", xh, xl), new(big.Int).Xor(x, ones))
		for _, k := range []int64{1, 16, 31, 32, 33, 63} {
			p := new(big.Int).Lsh(big.NewInt(1), uint(k))
			same(fmt.Sprintf("eshl~%d(%v)", k, x), run(fmt.Sprintf("eshl~%d", k), xh, xl), mod(new(big.Int).Mul(x, p)))
			same(fmt.Sprintf("eshru~%d(%v)", k, x), run(fmt.Sprintf("eshru~%d", k), xh, xl), new(big.Int).Quo(x, p))
			same(fmt.Sprintf("erem~%d(%v)", k, x), run(fmt.Sprintf("erem~%d", k), xh, xl), new(big.Int).Mod(x, p))
		}
		// a count known at run time (the book's finding 323), each from 0 to 63, k = 0 the identity apart
		for k := int64(0); k < 64; k++ {
			p := new(big.Int).Lsh(big.NewInt(1), uint(k))
			same(fmt.Sprintf("vshl(%v, %d)", x, k), run("vshl", xh, xl, big.NewInt(k)), mod(new(big.Int).Mul(x, p)))
			same(fmt.Sprintf("vshru(%v, %d)", x, k), run("vshru", xh, xl, big.NewInt(k)), new(big.Int).Quo(x, p))
		}
		for _, y := range vals[max(0, i-3) : i+1] {
			yh, yl := digits(y)
			same(fmt.Sprintf("add(%v, %v)", x, y), run("add", xh, xl, yh, yl), mod(new(big.Int).Add(x, y)))
			same(fmt.Sprintf("sub(%v, %v)", x, y), run("sub", xh, xl, yh, yl), mod(new(big.Int).Sub(x, y)))
			same(fmt.Sprintf("mul(%v, %v)", x, y), run("mul", xh, xl, yh, yl), mod(new(big.Int).Mul(x, y)))
			same(fmt.Sprintf("eand(%v, %v)", x, y), run("eand", xh, xl, yh, yl), new(big.Int).And(x, y))
			same(fmt.Sprintf("eor(%v, %v)", x, y), run("eor", xh, xl, yh, yl), new(big.Int).Or(x, y))
			same(fmt.Sprintf("exor(%v, %v)", x, y), run("exor", xh, xl, yh, yl), new(big.Int).Xor(x, y))
			// the order, lexicographic on the digits
			c := x.Cmp(y)
			for fn, want := range map[string]bool{"ltu": c < 0, "leu": c <= 0, "eq": c == 0, "ne": c != 0} {
				f, err := doubleCallee(tg, fn)
				if err != nil {
					t.Fatalf("%s: %v", fn, err)
				}
				out, err := runResults(f, []cval{{i: xh}, {i: xl}, {i: yh}, {i: yl}})
				if err != nil || len(out) != 1 || out[0].b != want {
					t.Errorf("%s(%v, %v): got %v (%v), want %v", fn, x, y, out, err, want)
				}
			}
		}
	}
}

package build

import (
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SHIFT OF TWO WORDS BY A COUNT OF THE RUN (targets/theory/double.oro's vshru and vshrs; constrow-2026-12-19): `(a * b) >> k`, k
// known at run time, was chosen for the double word and refused where Go and the JVM print it, "(shr double) is not the kernel's".
// Found by an IPv6 address shifted by 120 − 8k once its constants were E's (ADR 0252). Every count, at values whose digits are all
// ones, all zeros but one, and of both signs, against math/big; `kept` a result of two words, `read` one proven in a word.
func TestAShiftOfTwoWordsByACountOfTheRun(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	as := []string{"9223372036854775807", "-9223372036854775808", "-1", "1", "81985529216486895", "0"}
	const src = "use io\n\n" +
		"fn kept(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1, k ∈ 0..127) (0..999) { ((a * b) >> k) mod 1000 }\n" +
		"fn nat(a ∈ 0..2^64-1, b ∈ 0..2^64-1, k ∈ 0..127) (0..999) { ((a * b) >> k) % 1000 }\n" +
		"fn read(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1, k ∈ 64..127) (Int) { (a * b) >> k }\n\n" +
		"export fn main() {\n" +
		"    t = array { 9223372036854775807, -9223372036854775808, -1, 1, 81985529216486895, 0 }\n" +
		"    loop i = 0 {\n" +
		"        i < 2304 -> {\n" +
		"            a = t[i / 128 / 6]\n" +
		"            b = t[i / 128 % 6]\n" +
		"            k = i % 128\n" +
		"            ignore(io.print_int(kept(a, b, k)))\n" +
		"            u = if a < 0 { 0 - (a + 1) } else { a }\n" +
		"            v = if b < 0 { 0 - (b + 1) } else { b }\n" +
		"            ignore(io.print_int(nat(u * 2 + 1, v * 2 + 1, k)))\n" +
		"            ignore(io.print_int(if k >= 64 { read(a, b, k) } else { 0 }))\n" +
		"            again(i + 1)\n" +
		"        }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	n := func(s string) *big.Int { v, _ := new(big.Int).SetString(s, 10); return v }
	th := big.NewInt(1000)
	var want []string
	for i := 0; i < 2304; i++ {
		a, b, k := n(as[i/128/6]), n(as[i/128%6]), uint(i%128)
		x := new(big.Int).Mul(a, b)
		s := new(big.Int).Rsh(x, k)
		odd := func(v *big.Int) *big.Int {
			if v.Sign() < 0 {
				v = new(big.Int).Not(v)
			}
			return new(big.Int).Add(new(big.Int).Lsh(v, 1), big.NewInt(1))
		}
		y := new(big.Int).Rsh(new(big.Int).Mul(odd(a), odd(b)), k)
		want = append(want, new(big.Int).Mod(s, th).String(), y.Mod(y, th).String())
		if k >= 64 {
			want = append(want, s.String())
		} else {
			want = append(want, "0")
		}
	}
	w := strings.Join(want, " ")
	for _, target := range []string{"go", "java", "js", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != w {
			t.Errorf("%s: want ℤ's shifts (%d numbers), got %d: %v\n%.300s\n%.300s", target, len(want), len(strings.Fields(got)), err, got, w)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantRunShiftUnbuilt = true
	_, err := runOnMayFail(t, src, "go")
	ir.PlantRunShiftUnbuilt = false
	if err == nil || !strings.Contains(err.Error(), "kernel") {
		t.Errorf("left to the printer the shift should be refused on Go, so the witness can fail: %v", err)
	}
}

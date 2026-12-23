package build

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN ORDER ACROSS THE WORDS (ADR 0254, ir/words.go's orderAcross). u of the unsigned word against k of the signed one, which may be negative: no word
// holds both, and it was refused on every host with a 64-bit word. Each of the six relations, either way round, at the corners of both words, the
// answers math/big's. A negative k's residue is 2⁶⁴ + k, above every u there is but the largest, so a sign unread answers wrongly (PlantOrderSignUnread).
func TestAnOrderAcrossTheWords(t *testing.T) {
	planted.Beside(t)
	us := []string{"0", "1", "9223372036854775807", "9223372036854775808", "18446744073709551615"}
	ks := []string{"-9223372036854775808", "-1", "0", "1", "9223372036854775807"}
	src := "use io\n\nfn bits(u ∈ 0..2^64-1, k ∈ -2^63..2^63-1) (0..4095) {\n" +
		"    (if u < k { 1 } else { 0 }) + (if u <= k { 2 } else { 0 }) + (if u > k { 4 } else { 0 }) + (if u >= k { 8 } else { 0 }) +\n" +
		"        (if u == k { 16 } else { 0 }) + (if u != k { 32 } else { 0 }) + (if k < u { 64 } else { 0 }) + (if k <= u { 128 } else { 0 }) +\n" +
		"        (if k > u { 256 } else { 0 }) + (if k >= u { 512 } else { 0 }) + (if k == u { 1024 } else { 0 }) + (if k != u { 2048 } else { 0 })\n}\n\n" +
		"export fn main() {\n    us = array { " + strings.Join(us, ", ") + " }\n    ks = array { " + strings.Join(ks, ", ") + " }\n" +
		"    loop i = 0 {\n        i < 25 -> { ignore(io.print_line(decimal(bits(us[i / 5], ks[i % 5])))); again(i + 1) }\n        else -> ()\n    }\n}\n"
	var want []string
	for _, u := range us {
		for _, k := range ks {
			x, _ := new(big.Int).SetString(u, 10)
			y, _ := new(big.Int).SetString(k, 10)
			c, n := x.Cmp(y), 0
			for i, b := range []bool{c < 0, c <= 0, c > 0, c >= 0, c == 0, c != 0, c > 0, c >= 0, c < 0, c <= 0, c == 0, c != 0} {
				if b {
					n |= 1 << i
				}
			}
			want = append(want, fmt.Sprint(n))
		}
	}
	all := strings.Join(want, " ")
	for _, tg := range []string{"go", "windows", "java", "js"} {
		if got, err := runOn(t, src, tg); err != nil || got != all {
			t.Errorf("%s: want %s\ngot  %s, %v", tg, all, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOrderSignUnread = true
	got, err := runOn(t, src, "go")
	ir.PlantOrderSignUnread = false
	if err != nil || got == all {
		t.Errorf("with the sign of k unread: want a wrong answer, got %q, %v", got, err)
	}
	ir.PlantOrderOfTwoWords = true
	defer func() { ir.PlantOrderOfTwoWords = false }()
	if _, err := runOn(t, src, "go"); err == nil || !strings.Contains(err.Error(), "no realization holds both") {
		t.Errorf("as before ADR 0254: want it refused, got %v", err)
	}
}

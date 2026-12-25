package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A READ IN AN ARM OUTLIVES ITS PLACE: `x = if i < n { t[i] } else { 0 }; t[i] := y; use(x)`. The store ends what it writes over, so x is made its own before it, a copy of a number above the word and a share of a text. Asked
// of the writes in the arm alone, it was not, and windows answered 809071683 and 395793227 for these two. What a loop carries past two stores is asked beside them. Each is Go's answer.
func TestAReadInAnArmOutlivesItsPlace(t *testing.T) {
	planted.Beside(t)
	cases := []struct{ what, says, src string }{
		{"a number", "220849316", `use io
use int
use os
export fn main() () {
  a = len(os.Args()) mod 2
  r = loop q = 0, s = 0 { q >= 200 -> s; else -> {
    var b := array { 2^150 + k * 2^70 + q * a : k ∈ 0..7 }
    i = (q * 3 + a) mod 9
    j = (q * 5) mod 8
    x = if i < 8 { b[i] } else { 0 }
    b[j] := 2^140 + q
    if i < 8 { b[i] := 2^145 + 7 * q } else { () }
    y = b[(i + 1) mod 8]
    again(q + 1, (s * 31 + x % 1000003 + y % 1000033) mod 1000000007) } }
  ignore(io.print_line(int.decimal(r)))
}
`},
		{"a text", "308210052", `use io
use int
use os
fn h(s ∈ String) (0..100000) { b = utf8_encode(s); loop i = 0, h = 0 { i >= len(b) || i >= 100 -> h; else -> again(i + 1, (h * 31 + b[i]) mod 99991) } }
export fn main() () {
  a = len(os.Args()) mod 2
  r = loop q = 0, s = 0 { q >= 200 -> s; else -> {
    var b := array { decimal(k * 1000 + q + a) ++ "!" : k ∈ 0..7 }
    i = (q * 3 + a) mod 9
    j = (q * 5) mod 8
    x = if i < 8 { b[i] } else { "" }
    b[j] := decimal(q) ++ "?"
    if i < 8 { b[i] := decimal(q * 7) ++ "+" } else { () }
    y = b[(i + 1) mod 8]
    again(q + 1, (s * 31 + h(x) + h(y) * 3) mod 1000000007) } }
  ignore(io.print_line(int.decimal(r)))
}
`},
		{"a number a loop carries", "9617969", `use io
use int
use os
export fn main() () {
  a = len(os.Args()) mod 2
  var b := array { 2^150 + k * 2^70 + a : k ∈ 0..7 }
  r = loop q = 0, s = 0, last = 0 { q >= 300 -> s; else -> {
    b[(q * 5 + a) mod 8] := 2^140 + q * 2^65
    b[(q * 3) mod 8] := 2^141 + q * 2^64
    m = (s * 31 + last % 1000003) mod 1000000007
    again(q + 1, m, b[(q * 7 + 5) mod 8]) } }
  ignore(io.print_line(int.decimal(r)))
}
`},
		{"a text a loop carries", "660099134", `use io
use int
use os
fn h(s ∈ String) (0..100000) { b = utf8_encode(s); loop i = 0, h = 0 { i >= len(b) || i >= 100 -> h; else -> again(i + 1, (h * 31 + b[i]) mod 99991) } }
export fn main() () {
  a = len(os.Args()) mod 2
  var b := array { decimal(k * 1000 + a) ++ "!" : k ∈ 0..7 }
  r = loop q = 0, s = 0, last = "" { q >= 300 -> s; else -> {
    b[(q * 5 + a) mod 8] := decimal(q) ++ "?"
    b[(q * 3) mod 8] := decimal(q * 7) ++ "+"
    m = (s * 31 + h(last)) mod 1000000007
    again(q + 1, m, b[(q * 7 + 5) mod 8]) } }
  ignore(io.print_line(int.decimal(r)))
}
`},
	}
	for _, c := range cases {
		if got, err := runOnMayFail(t, c.src, "windows"); err != nil || strings.TrimSpace(got) != c.says {
			t.Errorf("%s: %.200q, %v, want %s", c.what, got, err, c.says)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases[:2] {
		ir.PlantReadByItsArm = true
		got, err := runOnMayFail(t, c.src, "windows")
		ir.PlantReadByItsArm = false
		if err == nil && strings.TrimSpace(got) == c.says {
			t.Errorf("%s: PlantReadByItsArm: windows says %q", c.what, got)
		}
	}
}

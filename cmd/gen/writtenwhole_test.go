package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE WRITTEN WHOLE HOLDS WHAT WAS STORED (ir/fill.go's writtenWhole, fillwithin-2026-12-29). The zeros a buffer is made with are what is known of its entries until a loop has written every one; a row of two parts is filled by
// such a loop, so `array { (num(i), num(j)) : … }` was said to hold a 0 that no entry is.
func TestATableWrittenWholeHoldsWhatWasStored(t *testing.T) {
	planted.Beside(t)
	const num = "fn num(i ∈ Nat) (1..9) { if 1 <= i && i <= 9 { i } else { abandon(\"x\") } }\n"
	const rows = num + "export fn f(i ∈ 0..99, j ∈ 0..99) (1..9) { t = array { (num(i + k), num(j + k)) : k ∈ 0..4 }; m = i % 5; (a, b) = t[m]; a }\n"
	filled := func(loop string) string {
		return num + "export fn f(i ∈ 0..99, j ∈ 0..99) (1..9) {\n    var a := array { 0 : _ ∈ 0..4 }\n    " + loop + "\n    a[i % 5]\n}\n"
	}
	const zero = "its result is [0, 9]"
	logicAsk(t, []logicCase{
		{"a row of two parts", rows, ""},
		{"a table of records", num + "set P = record { a ∈ 1..9, b ∈ 1..9 }\nexport fn f(i ∈ 0..99) (1..9) { t = array { record { a : num(i + k), b : num(k + 1) } : k ∈ 0..4 }; t[i % 5].a }\n", ""},
		{"filled by hand", filled("loop k = 0 { k > 4 -> (); else -> { a[k] := num(j + k); again(k + 1) } }"), ""},
		{"a table that is a copy of another, whose entries are known", `fn need(d ∈ 1..) (Int) { d }
fn lp(n ∈ Int) (r ∈ 1..) { loop x = n, y = 1 invariant y >= 1 { x <= 0 -> y; else -> again(x - 1, y + y) } }
export fn f(n ∈ 1..9, k ∈ 0..8) (Int) where k < n {
  s = array { lp(i) : i ∈ 0..n - 1 }
  var t := array { s[i] : i ∈ 0..n - 1 }
  loop i = 0 { i >= n -> (); else -> { t[i] := need(t[i]) + 1; again(i + 1) } }
  need(t[k])
}
`, ""},
		{"filled from its end, whose start is no `n - 1` once folded: not seen, a cost", filled("loop k = 4 { k < 0 -> (); else -> { a[k] := num(j + k); again(k - 1) } }"), zero},
		{"one entry short", filled("loop k = 0 { k > 3 -> (); else -> { a[k] := num(j + k); again(k + 1) } }"), zero},
		{"the first entry left", filled("loop k = 1 { k > 4 -> (); else -> { a[k] := num(j + k); again(k + 1) } }"), zero},
		{"left before the end", filled("loop k = 0 { k > 4 -> (); k == j -> (); else -> { a[k] := num(j + k); again(k + 1) } }"), zero},
		{"written on one way only", filled("loop k = 0 { k > 4 -> (); k == j -> again(k + 1); else -> { a[k] := num(j + k); again(k + 1) } }"), zero},
		{"a zero stored on one way", filled("loop k = 0 { k > 4 -> (); k == j -> { a[k] := 0; again(k + 1) }; else -> { a[k] := num(j + k); again(k + 1) } }"), zero},
		{"a zero stored after", filled("loop k = 0 { k > 4 -> (); else -> { a[k] := num(j + k); again(k + 1) } }\n    a[j % 5] := 0"), zero},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantZerosStayWritten, "a row of two parts, the zeros left", rows, zero)
	logicPlanted(t, &ir.PlantFillGtShort, "one entry short, taken for whole", filled("loop k = 0 { k > 3 -> (); else -> { a[k] := num(j + k); again(k + 1) } }"), "")
}

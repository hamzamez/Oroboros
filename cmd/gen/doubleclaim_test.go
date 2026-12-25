package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A DOUBLE IN A CLAIM IS NO INTEGER (ir/dgrid.go): F64 lies in 2⁻¹⁰⁷⁴ℤ, so a claim of doubles is one of integers there, and not at ℤ, where from x < 1 a proof had x ≤ 0.
// Each false claim stands beside the true one of its shape. THE PLANTED FAULT: PlantDoubleReadAsInteger, a double read as an integer, which proves the false ones.
func TestADoubleInAClaim(t *testing.T) {
	planted.Beside(t)
	one := func(where, claim string) string {
		return "export fn f(x ∈ F64, y ∈ F64, n ∈ 0..9) (F64) where " + where + " { assert " + claim + "; x }"
	}
	table := func(where, claim string) string {
		return "export fn f(t ∈ Array(F64)) (F64) where len(t) == 2 && (" + where + ") { assert " + claim + "; t[0] }"
	}
	const no = "does not follow"
	below := one("x < 1", "x <= 0")
	count := "fn c(t ∈ Array(F64), n ∈ Nat) (Int) { if n == 0 { 0 } else { if t[n - 1] < 1 { c(t, n - 1) + 1 } else { c(t, n - 1) } } }\n"
	logicAsk(t, []logicCase{
		{"below 1 is not at most 0", below, no},
		{"below 1 is below 1.5", one("x < 1", "x < 1.5"), ""},
		{"below a half is below three quarters", one("x < 0.5", "x < 0.75"), ""},
		{"below a half is not below a quarter", one("x < 0.5", "x < 0.25"), no},
		{"below another", one("x < y", "x <= y"), ""},
		{"below another is not 1 below", one("x < y", "x <= y - 1"), no},
		{"below an integer", one("x < n", "x < 9"), ""},
		{"below an integer is not 1 below", one("x < n", "x <= n - 1"), no},
		{"a sum", one("x < 1", "x + 1 < 2"), ""},
		{"itself", one("x < 1", "x == x"), ""},
		{"what is known of two does not contradict", one("0 < x && x < 1", "1 == 2"), "false"},
		{"an entry", table("t[0] < 1", "t[0] < 2"), ""},
		{"an entry, not at most 0", table("t[0] < 1", "t[0] <= 0"), no},
		{"every entry", table("∀ i ∈ 0..1 : t[i] < 1", "t[1] < 1.5"), ""},
		{"every entry, not at most 0", table("∀ i ∈ 0..1 : t[i] < 1", "t[1] <= 0"), no},
		{"a Boolean function's", "fn p(x ∈ F64) (Bool) { x < 1 }\nexport fn f(x ∈ F64) (F64) where p(x) { assert x <= 0; x }", no},
		{"a result's", "export fn f(x ∈ F64) (r ∈ F64) where x < 1 ensure r <= 0 { x }", "does not establish"},
		{"a function of the logic given doubles", count + "export fn f(t ∈ Array(F64)) (Int) where len(t) == 1 && t[0] < 1 { assert t[0] <= 0 || c(t, 1) == 7; 1 }", no},
		{"a guard gives a where", "fn half(x ∈ F64) (F64) where 0 <= x && x <= 1 { round(F64, x ÷ 2) }\nexport fn f(y ∈ F64) (F64) { if 0 <= y && y <= 1 { half(y) } else { y } }", ""},
		{"a constant gives a where", "fn half(x ∈ F64) (F64) where 0 <= x && x <= 1 { round(F64, x ÷ 2) }\nexport fn f() (F64) { half(round(F64, 0.5)) }", ""},
		{"a guard that gives none", "fn half(x ∈ F64) (F64) where 1 <= x { x }\nexport fn f(y ∈ F64) (F64) { if 0 < y { half(y) } else { y } }", "half requires"},
		{"a host's double is not itself", "use go/math\nexport fn f(x ∈ F64) (go.float64) { y = math.Sqrt(x); assert y == y; y }", no}, // NaN
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantDoubleReadAsInteger, "a double read as an integer", below, "")
}

// A HOST'S DOUBLE IS NO NUMBER UNTIL IT IS DECODED (numbers.md §6.3): NaN is in no order and not itself, so each operation of the language is refused one, and an F64 may not be had of it but by num.of_double.
// A number goes the other way as it is, an integer rounded. THE PLANTED FAULT: PlantHostDoubleANumber, a host's double read as a number.
func TestAHostsDoubleIsNoNumber(t *testing.T) {
	planted.Beside(t)
	of := func(body, r string) string {
		return "use go/math\nuse num\nexport fn f(x ∈ F64, n ∈ 0..9) (" + r + ") { y = math.Sqrt(x); " + body + " }"
	}
	const no, held, late = "no number until", "is required here", "by an arm of a choice, a loop's round or a table's entry"
	equal, sum := of("y == y", "Bool"), of("round(F64, y + 1)", "F64")
	logicAsk(t, []logicCase{
		{"itself", equal, no},
		{"a number", of("y == x", "Bool"), no},
		{"not a number", of("x != y", "Bool"), no},
		{"an integer", of("y == 1", "Bool"), no},
		{"in order", of("y < 1", "Bool"), no},
		{"a sum rounded", sum, no},
		{"a quotient rounded", of("round(F64, 1 ÷ y)", "F64"), no},
		{"rounded itself", of("round(F64, y)", "F64"), no},
		{"an entry of a table", of("array { y, x }[n % 2] == x", "Bool"), late},
		{"two tables", of("array { y, x } == array { x, x }", "Bool"), no},
		{"answered as a number", of("y", "F64"), held},
		{"one arm of two", of("if n < 3 { x } else { y }", "F64"), held},
		{"a loop's rounds", of("loop a = x, i = 0 { i < n && a < 3 -> again(math.Sqrt(a), i + 1); else -> i }", "Int"), late},
		{"after a loop's rounds", of("loop a = x, i = 0 { i < n -> again(math.Sqrt(a), i + 1); else -> if a == x { 1 } else { 2 } }", "Int"), late},
		{"one arm of two, in order", of("if (if n < 3 { x } else { y }) < 1 { 1 } else { 2 }", "Int"), no},
		{"an entry beside a number", of("t = array { x, y }; if t[n % 2] < 1 { 1 } else { 2 }", "Int"), late},
		{"an entry that is the number", of("t = array { x, y }; if t[0] < 1 { 1 } else { 2 }", "Int"), ""},
		{"integers in a table of them", "use go\nuse go/sort\nexport fn f(n ∈ 0..9) (Bool) { sort.Float64sAreSorted(array { 1, n, 3 }) }", ""},
		{"kept beside a number", of("t = array { x, y, 1.5, 2 }; t[n % 4]", "go.float64"), ""},
		{"answered as the host's", of("y", "go.float64"), ""},
		{"a number where the host's is wanted", of("math.Max(x, 1)", "go.float64"), ""},
		{"an integer, rounded", of("math.Max(y, n)", "go.float64"), ""},
		{"decoded", of("case num.of_double(y) { 'some(r) -> if r < 2 { r } else { round(F64, 1 ÷ 2) }; 'none -> x }", "F64"), ""},
		{"compared by the host", "use go\n" + of("go.`f<`(y, 1.0)", "Bool"), ""},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantHostDoubleANumber, "a host's double read as a number", equal, "states none")
}

// A TABLE'S ELEMENT HOLDS ITS ENTRIES (ir/typing.go's joinFlows): the join of what it is made of and of what is stored, a read of it of that set. It was the first entry's, so a host's string was read
// from a table as a String, and NaN as a number (hostdouble-2026-12-24, a wrong answer). THE PLANTED FAULT is that, PlantElementFirst.
func TestATablesElementHoldsItsEntries(t *testing.T) {
	planted.Beside(t)
	of := func(r, body string) string {
		return "use go\nexport fn f(s ∈ String, h ∈ go.bytestring, n ∈ 0..3) (" + r + ") { " + body + " }"
	}
	const is, answered = "body yields go.bytestring", "is go.bytestring, but String is required here"
	first := of("String", "array { s, h }[n % 2]")
	stored := "var t := array { \"\" : i ∈ 0..3 }; t[n] := h; "
	logicAsk(t, []logicCase{
		{"its second entry", first, answered},
		{"its first", of("String", "array { h, s }[n % 2]"), answered},
		{"what is stored", of("String", stored+"t[0]"), answered},
		{"what is stored in one of two columns", of("String", "var t := array { (0, \"\") : i ∈ 0..3 }; t[n] := (1, h); (a, b) = t[0]; b"), answered},
		{"a table in a table", of("String", "array { array { s, h }[(n + i) % 2] : i ∈ 0..3 }[n]"), answered},
		{"a map's value", of("String", "t = map { 1: s, 2: h }; case t[n] { 'some(v) -> v; 'none -> s }"), is},
		{"a map's, stored", of("String", "var t := map(4); t[1] := s; t[2] := h; case t[n] { 'some(v) -> v; 'none -> s }"), is},
		{"stored in the caller's table of Strings", "use go\nexport fn f(t ∈ Array(String) inout, h ∈ go.bytestring) () where len(t) > 0 { t[0] := h }", "yields Array(go.bytestring)"},
		{"the host's of either", of("go.bytestring", "array { s, h }[n % 2]"), ""},
		{"the host's, stored", of("go.bytestring", stored+"t[0]"), ""},
		{"Strings alone", of("String", "array { s, \"a\" }[n % 2]"), ""},
		{"a String stored in the caller's table of the host's", "use go\nexport fn f(t ∈ Array(go.bytestring) inout, s ∈ String) () where len(t) > 0 { t[0] := s }", ""},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantElementFirst, "a table of its first entry's set", first, "W5: %1 is go.bytestring") // the verifier's, which asks each entry of its element since
}

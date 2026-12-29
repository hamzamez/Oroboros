package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/java"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// What a review of the compiler found (reviewed-2026-12-25): five answers that were wrong, each now refused or right, and each with the fault it was.

// AN END WITH NO BOUND BOUNDS NOTHING: n − 1 of an n in Nat has no greatest, and it was read as 0.
func TestAnEndWithNoBoundBoundsNothing(t *testing.T) {
	const src = "export fn f(n ∈ Nat, m ∈ Nat) (0..0) where m < n { at ∈ 0..n - 1 = m; at }"
	logicAsk(t, []logicCase{{"an end with no bound", src, "does not establish"},
		{"and a true claim of it", "export fn f(n ∈ 1..100, m ∈ Nat) (0..99) where m < n { at ∈ 0..n - 1 = m; at }", ""}})
	logicPlanted(t, &ir.PlantUnboundedEndZero, "the end read as 0", src, "")
}

// A SHIFT OF A LONG NUMBER KEEPS ITS ENDS: x of 256 bits by 255 is 1, and was said to be 2⁵⁵ at least.
func TestAShiftOfALongNumberKeepsItsEnds(t *testing.T) {
	const src = "export fn g(x ∈ 2^255..2^256-1) (2^55..2^56) { x >> 255 }"
	logicAsk(t, []logicCase{{"a shift by 255", src, "does not establish"},
		{"what it is", "export fn g(x ∈ 2^255..2^256-1) (1..1) { x >> 255 }", ""}})
	logicPlanted(t, &ir.PlantShiftCappedAt200, "the count read as 200", src, "")
}

// A FALSE CLAIM IS REFUSED WHEREVER IT IS ASKED: b's, first asked within a definition that nothing calls and that comes before it in the alphabet.
func TestAFalseClaimIsRefusedWhereverItIsAsked(t *testing.T) {
	const b = "fn b(n ∈ 0..9) (0..5) { n }\nexport fn main() { }"
	const src = "fn a(n ∈ 0..9) (0..9) { b(n) }\n" + b
	const want = "b, line "
	logicAsk(t, []logicCase{{"asked within another", src, want}, {"asked within a later one", strings.Replace(src, "fn a(", "fn c(", 1), want}, {"asked alone", b, want}})
	logicPlantedTwo(t, &eval.PlantNestedClaimSwallowed, &eval.PlantFalseClaimForgotten, "taken for a body that cannot be staged, and forgotten", src, "")
}

// A DEFINITION IS NAMED BY A NAME, and a bracket nobody closes is said.
func TestADefinitionIsNamedByAName(t *testing.T) {
	const five = "fn 5() (Int) { 7 }\nexport fn main() { }"
	logicAsk(t, []logicCase{{"a number", five, "where a definition's name was expected"},
		{"a text", "fn \"s\"() (Int) { 8 }\nexport fn main() { }", "where a definition's name was expected"},
		{"a bracket left open", "export fn main() {\n    var b := array { 0, 0 }\n    b[1 := 2\n}", `"]" was expected`},
		{"at the file's end", "export fn main() {\n    var b := array { 0, 0 }\n    b[1", `"]" was expected`}})
	logicPlanted(t, &core.PlantAnyTokenNames, "any token taken for one", five, "")
}

// A FLAG IS OF THE ENDS THEMSELVES: 2⁶² and 2⁶² + 1 are one double, and a − b of them wraps.
func TestAFlagIsOfTheEndsThemselves(t *testing.T) {
	const src = "export fn d(a ∈ 2^62..2^62+5, b ∈ 0..2^62+1) (Int) { a - b }"
	sub := func(src, want string) {
		t.Helper()
		if out, err := genWin(t, src); err != nil || !strings.Contains(out, want) {
			t.Errorf("want %q (%v):\n%s", want, err, out)
		}
	}
	sub(src, "= sub nsw i64")
	sub("export fn d(a ∈ 2^62..2^62+5, b ∈ 0..2^62) (Int) { a - b }", "= sub nuw nsw i64")
	logicFault(t, &llvm.PlantNuwByDoubles, func() { sub(src, "= sub nuw nsw i64") })
}

// A SHIFT HAS ITS OPERAND'S WIDTH, whatever its count is held in: Java's 1000 >> 32L is 1000.
func TestAShiftHasItsOperandsWidth(t *testing.T) {
	const src = "export fn f(x ∈ 0..1000, k ∈ 0..2^40) (Int) { x >> k }"
	says := func(wide bool) {
		t.Helper()
		out, err := surfaceGen(t, "java", map[string]string{"p.oro": src})
		if err != nil || !strings.Contains(out, ">>") || strings.Contains(out, "((long) v0) >>") != wide {
			t.Errorf("want it shifted as a long: %v (%v):\n%s", wide, err, out)
		}
	}
	says(true)
	logicFault(t, &java.PlantShiftByItsCount, func() { says(false) })
}

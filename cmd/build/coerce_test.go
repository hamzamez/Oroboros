package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// uintProgram calls math/bits' `uint` forms and Div32, whose results Go types
// apart from the carriers the program holds them in: `uint` for U's `uint64`,
// `uint32` for the word's `int`. The operands are read from a table, so nothing
// folds; each divisor is a literal, a `where hi < y` over a table's element
// being the logic's, which does not see its elements (powers-2026-11-27).
const uintProgram = "use go\nuse go/fmt\nuse go/math/bits as b\n\nexport fn main() {\n" +
	"    xs = array { 18446744073709551615, 2 }\n    ys = array { 4294967295 }\n" +
	"    { (s, c) = b.Add(xs[0], xs[1], 0); fmt.Println(s); fmt.Println(c) }\n" +
	"    { (d, w) = b.Sub(xs[1], xs[0], 1); fmt.Println(d); fmt.Println(w) }\n" +
	"    { (h, l) = b.Mul(xs[0], xs[0]); fmt.Println(h / 2); fmt.Println(l) }\n" +
	"    { (q, r) = b.Div(1, xs[1], 7); fmt.Println(q); fmt.Println(r) }\n" +
	"    { (q, r) = b.Div32(3, ys[0], 4294967295); fmt.Println(q); fmt.Println(r) }\n}\n"

// The answers, computed as the integers they are: (2⁶⁴ − 1) + 2 = 2⁶⁴ + 1, so
// the sum's word is 1 and its carry 1; 2 − (2⁶⁴ − 1) − 1 = 2 − 2⁶⁴, word 2 and
// borrow 1; (2⁶⁴ − 1)² = (2⁶⁴ − 2)·2⁶⁴ + 1, its high word halved in U; (1·2⁶⁴ + 2) = 7·2635249153387078802 + 4;
// (3·2³² + 2³² − 1) = (2³² − 1)·4 + 3.
const uintWant = "1 1 2 1 9223372036854775807 1 2635249153387078802 4 4 3"

// A HOST INTEGER TYPE IS A REPRESENTATION (ADR 0083, coercions-2026-11-27): the
// declaration fixes the host's type H at the call, ρ chooses the carrier, and
// each component of a result is received in H and converted to the carrier
// after the call, the identity on the integers both hold: `uint` to `uint64`,
// `uint32` to `int`. The closures each declaration wrapped its call in are
// gone. THE PLANTED FAULT: a U component received in the host's own type, and
// Go refuses `uint` where the program holds `uint64`.
func TestAHostIntegerTypeIsARepresentation(t *testing.T) {
	out, err := runOn(t, uintProgram, "go")
	if err != nil || out != uintWant {
		t.Errorf("printed %q, %v; want %s", out, err, uintWant)
	}
	golang.PlantUintUnconverted = true
	_, err = runOn(t, uintProgram, "go")
	golang.PlantUintUnconverted = false
	if err == nil {
		t.Error("a `uint` component unconverted: Go should refuse it where the program holds `uint64`")
	}
}

// uTableProgram holds 2⁶⁴ − 1 in a literal table and in a buffer, read at
// an index the program computes, each element printed by Go's `fmt`, which
// takes U as it is, so no reader demands ℤ and the elements stay in U.
const uTableProgram = "use go\nuse go/fmt\n\nexport fn main() {\n" +
	"    xs = array { 18446744073709551615, 2 }\n    i = len(xs) - 2\n" +
	"    fmt.Println(xs[i])\n    fmt.Println(xs[i + 1])\n" +
	"    var t := array { 0, 0 }\n    t[i + 1] := i + 7\n    k = t[i + 1] * 3\n" +
	"    t[i] := 18446744073709551613\n    fmt.Println(t[i])\n    fmt.Println(k)\n}\n"

const uTableWant = "18446744073709551615 2 18446744073709551613 21"

// A WORD OF CONSTANTS IS THE CALL'S ARGUMENTS, as any word written at a variadic call is (spec/variadic.md §4), one past the signed word a uint64: Go's `any` holds
// an untyped constant as an int, and refused `[]any{18446744073709551615}`. PlantStaticWord.
func TestAWordOfConstantsIsTheCallsArguments(t *testing.T) {
	const src = "use go\nuse go/fmt\n\nexport fn main() {\n    fmt.Println(18446744073709551615, 2)\n    xs = array { 1, 2 }\n    fmt.Println(xs...)\n}\n"
	if code := emittedFor(t, src, "go", ""); !strings.Contains(code, "fmt.Println(uint64(18446744073709551615), 2)") || !strings.Contains(code, "fmt.Println(1, 2)") {
		t.Errorf("the constants are not the call's own arguments:\n%s", code)
	}
	if out, err := runOn(t, src, "go"); err != nil || out != "18446744073709551615 2 1 2" {
		t.Errorf("printed %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantStaticWord = true
	defer func() { golang.PlantStaticWord = false }()
	if _, err := runOn(t, src, "go"); err == nil {
		t.Error("with PlantStaticWord Go should refuse the constant, so the witness can fail")
	}
}

// A TABLE CLASS WHOSE HULL LIES IN U PAST S IS HELD IN U (Theorem D′'s third
// item, ADR 0083 item 5): ρ_T of the hull is U as a scalar's ρ is, Go's
// `[]uint64`, and each end of the table converts by carrier where the words
// pass, reading each version's own facts, left a word: `uint64(x)` for i + 7,
// stored before the buffer holds anything past S, and `int(t[i])` for the
// read k is computed from, both in S ∩ U, where r_U and r_S agree. The
// table had been `[]int` holding `uint64` values, which Go refused. THE PLANTED
// FAULTS: the class left at the word's element, and the conversions dropped;
// Go refuses each.
func TestATableOfUIsHeldInU(t *testing.T) {
	out, err := runOn(t, uTableProgram, "go")
	if err != nil || out != uTableWant {
		t.Errorf("printed %q, %v; want %s", out, err, uTableWant)
	}
	for i, plant := range []*bool{&ir.PlantUClassWord} { // golang.PlantUElemUnconverted, the old compiler's, went at 5(e1)
		*plant = true
		_, err = runOn(t, uTableProgram, "go")
		*plant = false
		if err == nil {
			t.Errorf("a table of U at the word's element or unconverted (%d): Go should refuse it", i)
		}
	}
}

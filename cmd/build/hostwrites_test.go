package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE THE HOST FILLS IS OF THE HOST'S SET, whatever numbers the program stored in it first, and at every version of it (ADR 0322 item 3, hostwrites-2026-12-31): the host's thirds are
// −¼ 0 ¼ ½, and the tenth NaN. One that something else types, a parameter or a function's answer, is of numbers to its owner, and the call is refused; and none that was written is read as numbers.
func TestATableTheHostFillsIsTheHosts(t *testing.T) {
	planted.Beside(t)
	const halves = "var a := array { 0.5 : _ ∈ 0..3 }\nheld.thirds(a, 4)\nshow(a[3])\nshow(a[k mod 4])"
	const each = "var a := array { 0.5, 1.5, 2.5 }\nheld.thirds(a, 2)\nshow(a[0])\nshow(a[2])"
	const stored = "var a := blank(4)\na[3] := 2.5\nheld.thirds(a, 3)\nshow(a[0])\nshow(a[3])"
	const looped = "var a := array { 0.5 : _ ∈ 0..3 }\nloop i = 0 { i < 2 -> { a[k mod 4] := 1.5; held.thirds(a, 4); again(i + 1) }; else -> () }\nshow(a[k mod 4])"
	for _, target := range []string{"windows", "windows32"} {
		for _, c := range [][2]string{{halves, "0.5\n0"}, {each, "-0.25\n2.5"}, {stored, "-0.25\n2.5"}, {looped, "0"}} {
			if got := ctableRun(t, target, "", c[0]); got != c[1] {
				t.Errorf("%s: %s\nwant %q, got\n%s", target, c[0], c[1], got)
			}
		}
	}
	const ofNumbers = "the table given there is of numbers"
	for _, c := range []struct{ body, why string }{
		{"var a := array { 0.5 : _ ∈ 0..3 }\nheld.thirds(a, 4)\nshow(round(F64, a[3] + 1))", "a is Array(N), but Array(llvm.float) is required here"},
		{"var a := array { 0.5 : _ ∈ 0..3 }\nheld.thirds(a, 4)\nshow(weight(a))", "is Array(llvm.float), but Array(float(2, 24, -126, 127)) is required here"},
	} {
		if got := ctableRun(t, "windows", "", c.body); !strings.HasPrefix(got, "refused") || !strings.Contains(got, c.why) {
			t.Errorf("%s\nwant a refusal saying %q, got\n%s", c.body, c.why, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHostWriteUnjoined = true
	if got := ctableRun(t, "windows", "", halves); !strings.Contains(got, ofNumbers) {
		t.Errorf("PlantHostWriteUnjoined: want the refusal as before, got\n%s", got)
	}
	ir.PlantHostWriteUnjoined = false
}

// A TABLE GIVEN TO WHO FILLS IT IS OF WHAT ITS HEADER SAYS: its owner reads it so after, and here in a body of its own, where the owner is not seen. Refused at the call; and a body whose header
// says the host's set is taken.
func TestATableGivenToBeFilledIsOfItsHeadersSet(t *testing.T) {
	defer func(was int) { eval.CloseFrom = was }(eval.CloseFrom)
	eval.CloseFrom = 0
	of := func(set string) string {
		return ctableWith(t, "fn over(t ∈ Array("+set+") inout, n ∈ 0..100) () where n <= len(t) {\nloop i = 0 { i < n -> { t[i] := 0.5; again(i + 1) }; else -> () }\nloop j = 0 { j < 2 -> { held.thirds(t, n); again(j + 1) }; else -> () } }\n",
			"var a := array { 1.5 : _ ∈ 0..3 }\nover(a, 4)\nvar b := array { 2.5 : _ ∈ 0..9 }\nover(b, k)\nshow(a[3])\nshow(b[0])\nshow(b[9])")
	}
	if got := of("llvm.float"); got != "0.5\n-0.25\n2.5" {
		t.Errorf("of the host's set: want 0.5, -0.25 and 2.5, got\n%s", got)
	}
	if got := of("num.F32"); !strings.HasPrefix(got, "refused") {
		t.Errorf("of numbers: want a refusal, got\n%s", got)
	}
}

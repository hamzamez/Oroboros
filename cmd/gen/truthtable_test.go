package gen

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A TABLE OF TRUTH VALUES IS READ AS ONE OF NUMBERS IS (truthtable-2026-12-22): its characteristic function, 0 and 1. A ∀ is asked at its reads, two equal indices give one
// value, and what a store, a rule or a list puts in it is what a read finds. Each false claim beside a true one is refused. Planted: PlantTruthReadOpaque.
func TestATableOfTruthValuesIsRead(t *testing.T) {
	src := func(body string) string {
		return "export fn f(a ∈ Array(Bool), i ∈ 0..7, j ∈ 0..7) (Int) where len(a) == 8 {\n" + body + "    if a[0] { 1 } else { 0 }\n}\n"
	}
	const under, rule, not = "    b = array { k < 3 : k ∈ 0..7 }\n", "    var b := array { a[k] && k < 3 : k ∈ 0..7 }\n", "    b = array { !a[k] : k ∈ 0..7 }\n"
	const stored = "    var b := array { a[k] : k ∈ 0..7 }\n    b[i] := j < 4\n"
	const listed = "    b = array { true, false, a[2] }\n"
	const marked = "    var b := array { true : k ∈ 0..7 }\n    loop k = 0 invariant (∀ m ∈ 0..k-1 : !b[m]) { k < 8 -> { b[k] := false; again(k + 1) }; else -> () }\n"
	const no = "`assert`"
	logicAsk(t, []logicCase{
		{"two equal indices", src("    if i == j { assert a[i] == a[j]; () } else { () }\n"), ""},
		{"two indices", src("    assert a[i] == a[j]\n"), no},
		{"a rule", src(under + "    assert b[2] && !b[3] && b[i] == (i < 3)\n"), ""},
		{"another rule", src(under + "    assert b[i] == (i < 4)\n"), no},
		{"a buffer's rule", src(rule + "    assert b[i] == (a[i] && i < 3)\n"), ""},
		{"a buffer's rule, a part of it", src(rule + "    assert b[i] == a[i]\n"), no},
		{"a complement", src(not + "    assert b[i] == !a[i]\n"), ""},
		{"a complement, wrong", src(not + "    assert b[i] == a[i]\n"), no},
		{"a store", src(stored + "    assert (i == j && j < 4) ⇒ b[j]\n    assert i != j ⇒ b[j] == a[j]\n"), ""},
		{"a store, forgotten", src(stored + "    assert b[j] == a[j]\n"), no},
		{"a list", src(listed + "    assert b[0] && !b[1] && b[2] == a[2]\n"), ""},
		{"a list, wrong", src(listed + "    assert b[2]\n"), no},
		{"a loop that clears", src(marked + "    assert !b[i]\n"), ""},
		{"a loop that clears, wrong", src(marked + "    assert b[i]\n"), no},
	})
	logicPlanted(t, &ir.PlantTruthReadOpaque, "with a read its text, a store at one index says nothing at an equal one", src(stored+"    assert (i == j && j < 4) ⇒ b[j]\n"), no)
	logicPlanted(t, &ir.PlantTruthReadOpaque, "with a read its text, no invariant of a mark is kept", src(marked+"    assert !b[i]\n"), no)
}

// THE SIEVE OVER TRUTH VALUES is proven as the one over 0 and 1 is, which was so written because this one was not. Its two mistakes are refused.
func TestTheSieveOfTruthValuesIsProven(t *testing.T) {
	b, err := os.ReadFile("../../examples/logic/eratosthenes.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, r := range [][2]string{
		{"(t ∈ Array(0..1))", "(t ∈ Array(Bool))"}, {"array { 1 : _ ∈", "array { true : _ ∈"}, {"t[m] := 0", "t[m] := false"}, {"if t[i] == 1 {", "if t[i] {"},
		{"c + u[i]", "c + (if u[i] { 1 } else { 0 })"}, {"t[p] == 0 -> { assert already", "!t[p] -> { assert bit(p, p - 1); assert already"},
	} {
		if strings.Count(src, r[0]) != 1 {
			t.Fatalf("%q is in the program %d times", r[0], strings.Count(src, r[0]))
		}
		src = strings.Replace(src, r[0], r[1], 1)
	}
	src = regexp.MustCompile(`t\[i\] == clean\((i, [^)]*)\)`).ReplaceAllString(src, "(t[i] ⇔ clean($1) == 1)")
	logicAsk(t, []logicCase{
		{"the sieve", src, ""},
		{"starting past the square", strings.Replace(src, "loop m = p * p\n", "loop m = p * p + p\n", 1), "does not hold on entry"},
		{"the first multiple left", strings.Replace(src, "t[m] := false", "t[m] := true", 1), "not kept by every `again`"},
	})
	logicPlanted(t, &ir.PlantTruthReadOpaque, "with a read its text, no invariant holds", src, "does not hold on entry")
}

package main

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
)

// A RESULT `Array(Int)` IS ρ OF ITS ELEMENTS (ADR 0189 item 3), its faults: the result fixed
// at the word, refused (finding 119); a pair a table's element, refused by JavaScript's
// pass; and a table of the host's words still refuses a sum past them.
func TestAResultTablesFaults(t *testing.T) {
	prefix := func(result string) string {
		return `export fn prefix_sums(t ∈ Array(0..255)) (Array(` + result + `)) {
    var s := array { 0 : _ ∈ 0..len(t)-1 }
    loop i = 0, acc = 0 {
        i < len(t) -> { s[i] := acc + t[i]; again(i + 1, acc + t[i]) }
        else -> s
    }
}
`
	}
	gen := func(target, result string) (string, error) {
		return surfaceGen(t, target, map[string]string{"p.oro": prefix(result)})
	}
	for target, want := range map[string]string{"go": "[]*big.Int", "browser": ".fill(0n)", "java": "long[]"} {
		if out, err := gen(target, "Int"); err != nil || !strings.Contains(out, want) {
			t.Errorf("%s: want %s, got %v\n%s", target, want, err, out)
		}
	}
	if _, err := gen("go", "0..2^40"); err == nil {
		t.Error("a table declared in 0..2^40 is the words': a sum past them should be refused")
	}
	// a boundary fixes its class: the export says []int, so the product, whose quotient
	// is claimed and proven a word, has nowhere to be held; with the boundary fixing
	// nothing the table is []*big.Int
	const words = `use go
export fn top(a ∈ go.Word, b ∈ go.Word, c ∈ go.Word) (Array(go.Word)) {
    var s := array { 0 : _ ∈ 0..1 }
    s[0] := a * b * c / 2^128
    s
}
`
	top := func() (string, error) { return surfaceGen(t, "go", map[string]string{"p.oro": words}) }
	_, err := top()
	const unproven = "cannot be proven to stay inside the word of target go"
	// the old says it at the operation, the evaluator at the result's sort: the table it makes is ℤ's
	if !says(err, unproven+"|its header declares result Array(go.Word), and the body yields Array(Int)") {
		t.Errorf("an export's table of words is the words', and what flows into it stays one: %v", err)
	}
	defer oldPath()() // the old rung's boundary, which the evaluator's sort comes before: its faults go at step 5(e1)
	ir.PlantBoundaryClassFree = true
	out, ferr := top()
	ir.PlantBoundaryClassFree = false
	if ferr != nil || !strings.Contains(out, "[]*big.Int") {
		t.Errorf("a boundary fixing nothing: the export should answer []*big.Int: %v", ferr)
	}
	ir.PlantTableResultFixed = true
	_, err = gen("go", "Int")
	ir.PlantTableResultFixed = false
	if err == nil {
		t.Error("the result fixed at the word: prefix_sums should be refused")
	}
	ir.PlantPairInTable = true
	_, err = gen("browser", "Int")
	ir.PlantPairInTable = false
	if err == nil {
		t.Error("a pair a table's element: JavaScript should refuse prefix_sums")
	}
}

// A PARAMETER `Array(Int)` AT AN ENTRY POINT IS THE HOST'S INTEGERS OF ANY SIZE, position by
// position (ADR 0189 item 3, as `Int` is, ADR 0147), read and compared as they are, handed to
// a definition of any table of integers, and reversed without a copy of one; windows, whose
// callers are C's, refuses it by name, and takes one whose elements are words. The fault
// reads it as the host's words.
func TestAParameterTableIsTheHostsIntegers(t *testing.T) {
	const src = `fn at(t ∈ Array(Int), i ∈ 0..len(t)-1) (Int) { t[i] }
export fn third(t ∈ Array(Int)) (Int) where len(t) >= 3 { at(t, 2) }
export fn find(t ∈ Array(Int), x ∈ Int) (Int) {
    loop i = 0 { i >= len(t) -> -1; t[i] == x -> i; else -> again(i + 1) }
}
export fn reversed(t ∈ Array(Int)) (Array(Int)) { array { t[len(t) - 1 - i] : i ∈ 0..len(t)-1 } }
`
	gen := func(target, src string) (string, error) {
		return surfaceGen(t, target, map[string]string{"p.oro": src})
	}
	for target, want := range map[string][]string{
		"go":      {"[]*big.Int) *big.Int", "[]*big.Int) []*big.Int", "v1 *big.Int) int"},
		"java":    {"java.math.BigInteger[] v0"},
		"browser": {"=== "},
	} {
		out, err := gen(target, src)
		if err != nil {
			t.Errorf("%s: %v", target, err)
		}
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("%s: want %q in\n%s", target, w, out)
			}
		}
	}
	if _, err := gen("windows", src); err == nil || !strings.Contains(err.Error(), "is a table of any integers") {
		t.Errorf("windows: want it refused by name, got %v", err)
	}
	const words = "export fn third(t ∈ Array(-2^63..2^63-1)) (Int) where len(t) >= 3 { t[2] }\n"
	if _, err := gen("windows", words); err != nil {
		t.Errorf("windows: a table of words: %v", err)
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantEntryTableIsWords = true
	out, err := gen("go", src)
	emit.PlantEntryTableIsWords = false
	if err != nil || strings.Contains(out, "v0 []*big.Int") {
		t.Errorf("the fault should take the host's words: %v", err)
	}
}

// A CLAIM HOLDS OF A TABLE OF ANY INTEGERS (ADR 0072, 0189): half's result is claimed of every
// table its parameter's set admits, one held past the word among them, so ±2⁶² is refused.
// Decided with the elements words, the fault, it is accepted, and half of 10³⁰ answers past
// it. A table of words says so.
func TestAClaimHoldsOfATableOfAnyIntegers(t *testing.T) {
	const body = `(-2^62..2^62) where len(t) >= 1 { t[0] / 2 }
export fn big() (Int) {
    var t := array { 0 : _ ∈ 0..1 }
    t[0] := 10^30
    half(t)
}
`
	gen := func(head string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": head + body})
		return err
	}
	const any = "fn half(t ∈ Array(Int)) "
	if err := gen(any); err == nil || !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("half of any integer is not in ±2^62: %v", err)
	}
	plant := &ir.PlantClaimOverWords // each path's own fault: the old's header, the evaluator's unknown
	if useEval {
		plant = &eval.PlantTableOfIntWords
	}
	*plant = true
	err := gen(any)
	*plant = false
	if err != nil {
		t.Errorf("the elements words: the false claim should be accepted: %v", err)
	}
	if err := gen("fn half(t ∈ Array(-2^63..2^63-1)) "); err == nil || strings.Contains(err.Error(), "does not establish") {
		t.Errorf("a table of words: the claim holds and the call is refused, 10^30 being no word: %v", err)
	}
}

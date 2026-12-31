package gen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/plan"
	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/presburger"
)

// GUARDS OVER THE INTEGERS (guards-2026-12-13): each a correct program one target refused, reduced from a random one (cmd/build's TestRandomGuards), with the fault that refuses it
// again. A test against a constant no word holds is its answer (ir/decidedguards.go); a join of an unsigned word and a negative one is held where both are; a name a test put in the
// word is one, whatever holds its source; a remainder by −k is by k.
func TestGuardsOverTheIntegers(t *testing.T) {
	ask := func(src, target string) error {
		dir := t.TempDir()
		path := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", path, target, filepath.Join(dir, "p.out"), "p", "../../lib", false, "")
	}
	for _, c := range []struct {
		what, target, src string
		plant             *bool
		with              []*bool // what knows it too, off with it
	}{
		{"a remainder against a constant past the words, in an arm of a value past them", "browser",
			"export fn f(m ∈ Int) (Int) { if m == 2^64 { v = m % 10; if v == 18446744073709551615 { 10 } else { 1 } } else { 1 } }", nil, nil},
		{"the same in the second of two tests", "go",
			"export fn f(n ∈ Int, m ∈ Int) (Int) { v = m % 3; if v > m && v < 18446744073709551615 { m } else { n } }", &ir.PlantPiFault, []*bool{&ir.PlantPastTheWordTested}},
		{"a choice of an unsigned word and a negative one, in the double word", "go",
			"export fn f(k ∈ 0..9) (Int) { x = if k == 0 { 9223372036854775809 } else { -5 }; x * 3 }", &ir.PlantDoubleJoinsWords, nil},
		{"a choice of a constant past the word and a negative one", "browser",
			"export fn f(k ∈ 0..9, q ∈ 0..3) (Int) { x = if k == 0 { -5 } else { 9007199254740993 }; loop i = 0, x = x { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) } }",
			&ir.PlantTwoWordsUnjoined, nil},
		{"a numeral's remainder by a negative constant", "windows",
			"export fn f(q ∈ 1..300) (Int) { x = loop i = 1, x = 1 { i > q -> x; else -> again(i + 1, x * -3) }; if x % -5 == 3 { 1 } else { 0 } }", &ir.PlantDividedByNegative, []*bool{&ir.PlantOnePassByAnyWord, &ir.PlantFitUnasked}},
		{"an unsigned word's remainder by a negative constant", "go",
			"export fn f(x ∈ 0..2^64-1) (Int) { x % -5 + x / -7 }", &ir.PlantDividedByNegative, []*bool{&ir.PlantFitUnasked}},
		{"a constant divisor, beside a product the prover's arithmetic does not hold", "go",
			"export fn f(n ∈ Int, m ∈ Int) (Int) { v = n / 1099511627776; if v == n { w = 2^63 * (n - m); m + w * w } else { n } }", &ir.PlantOverflowEndsTheProof, []*bool{&presburger.PlantCoefficientWord, &eval.PlantPlainClaimOwed}},
		{"a product where nothing arrives", "go",
			"export fn f(m ∈ 0..9, n ∈ Int) (Int) { v = 0 * n; if v > 2147483648 { n - 2^62 * m * 8 } else { 5 } }", &ir.PlantDeadComputed, []*bool{&ir.PlantResultStaysExact, &ir.PlantDeadPastTheRung}},
		{"a remainder known by a relation", "go",
			"export fn f(m ∈ Int) (Int) { v = (m - m) % 4294967296; if m > 2 { w = 1 - 2147483648 * v; w * 4 } else { m } }", &ir.PlantRemainderUnsaid, []*bool{&ir.PlantResultStaysExact}},
		{"a value the tests around it put in the signed word, held in the unsigned one", "go",
			"export fn f(n ∈ Int, m ∈ 2^32..2^63-1) (Int) { v = 7 * m; if v < 9007199254740992 { n * (m + m) } else { n + v } }", &ir.PlantWidenedFromOneWord, []*bool{&ir.PlantSquareForgotten}},
	} {
		if err := ask(c.src, c.target); err != nil {
			t.Errorf("%s, on %s: %v", c.what, c.target, err)
		}
		if c.plant == nil || !planted.Due(t) {
			continue
		}
		for _, p := range append(c.with, c.plant) {
			*p = true
		}
		err := ask(c.src, c.target)
		for _, p := range append(c.with, c.plant) {
			*p = false
		}
		if err == nil {
			t.Errorf("%s, on %s: accepted with the rule off", c.what, c.target)
		}
	}
	// a closed operation of the double word is its digits, and a program of those alone imports nothing for them
	const closed = "export fn f(n ∈ Int, m ∈ Int) (Int) { if n > 2 { v = n; if n <= 2^63 - 1 { (v - v) * (n * n) } else { m } } else { m } }\n"
	unused := func(out string) bool { return strings.Contains(out, `"math/bits"`) && !strings.Contains(out, "bits.") }
	if out, err := genGo(t, closed); err != nil || unused(out) {
		t.Errorf("math/bits imported and not used: %v\n%s", err, out)
	}
	// and a conversion's chain starts at a variable it passes, or the variable is read by nothing (cmd/build's TestAConversionChainStartsAtItsVariable runs it)
	const chain = "use io\nexport fn f(n ∈ Int, q ∈ 0..2, k ∈ 0..1) () { m = loop i = 0, x = if k == 0 { 2^63 } else { -1 } { i >= q -> x; else -> again(i + 1, x * 3 - x * 2) }; " +
		"io.print_int(if n == 2^63 - 1 { if m < 2^62 { 1 } else { (n - m) + m } } else { 1 }) }\n"
	unread := func(out string) (n int) {
		for _, m := range regexp.MustCompile(`(?m)^\s*(v\d+) := `).FindAllStringSubmatch(out, -1) {
			if len(regexp.MustCompile(`\b`+m[1]+`\b`).FindAllString(out, -1)) == 1 {
				n++
			}
		}
		return n
	}
	if out, err := genGo(t, chain); err != nil || unread(out) != 0 {
		t.Errorf("a variable nothing reads: %v\n%s", err, out)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantImportUnnamed, ir.PlantFitUnasked, ir.PlantRingUnread, ir.PlantNameIsAValue = true, true, true, true // with no double word chosen there is nothing to import for
	out, err := genGo(t, closed)
	golang.PlantImportUnnamed, ir.PlantFitUnasked, ir.PlantRingUnread, ir.PlantNameIsAValue = false, false, false, false
	if err != nil || !unused(out) {
		t.Errorf("with an import the text does not name kept, want it unused: %v\n%s", err, out)
	}
	golang.PlantChainPastAVariable, golang.PlantUnreadLeft, plan.PlantUnreadReads = true, true, true
	out, err = genGo(t, chain)
	golang.PlantChainPastAVariable, golang.PlantUnreadLeft, plan.PlantUnreadReads = false, false, false
	if err != nil || unread(out) == 0 {
		t.Errorf("with the chain past the variable, want one unread: %v", err)
	}
}

// A RESULT DECLARED IN THE UNSIGNED WORD IS GIVEN ONE, though no value of the function is one (ir/words.go, asked; pastrung-2026-12-28 §7): a quotient, always below 2^41, answered in 0..2^63 was written as Go's int out of a function of a uint64, which Go refuses, and of a square in two words
// it was no program of the IR.
func TestAWordAnsweredAsTheUnsignedOne(t *testing.T) {
	planted.Beside(t)
	const one = "export fn f(n ∈ 0..2^40) (0..2^63) { n / 7 }"
	const is = "return uint64((v0 / 7))"
	if got, err := genGo(t, one); err != nil || !strings.Contains(got, is) {
		t.Errorf("%v\n%s", err, got)
	}
	const two = "export fn f(n ∈ 0..2^40) (0..3^40) { n * n / 2^40 }"
	if _, err := genGo(t, two); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOnlyValuesAsk = true
	got, err := genGo(t, one)
	_, err2 := genGo(t, two)
	ir.PlantOnlyValuesAsk = false
	if err == nil && strings.Contains(got, is) {
		t.Errorf("with nothing asked of the declarations:\n%s", got)
	}
	if err2 == nil || !strings.Contains(err2.Error(), "W5") {
		t.Errorf("with nothing asked of the declarations, a square's quotient: %v", err2)
	}
}

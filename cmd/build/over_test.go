package main

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
)

// overHist is the histogram of π's first eleven digits through host, with no
// guard: the table's set is the definition's `where`, and its λ's parameter an
// element of the table by the host's `over`.
func overHist(uses, tab, call, lam, after string) string {
	return uses + "\nfn histogram(t ∈ " + tab + ") where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15 {\n" +
		"    var h := array { 0 : _ ∈ 0..15 }\n" +
		"    " + call + lam + "{\n        h[x] := h[x] + 1\n" + after + "    })\n    h\n}\n\n" +
		"export fn run(t ∈ " + tab + ") (Int) where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15 {\n" +
		"    h = histogram(t)\n    h[3]\n}\n\n" +
		"export fn main() {\n    h = histogram(alloc(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 }))\n" +
		"    io.print_int(h[1])\n    io.print_int(h[5])\n    io.print_int(h[7])\n}\n"
}

// countEq counts EqualFunc's calls of its λ into k, each call's body body.
func countEq(body, show string) string {
	return "use io\nuse go/slices\n\nexport fn main() {\n    var k := 0\n" +
		"    same = slices.EqualFunc(array { 3, 1, 4, 1, 5 }, array { 3, 1, 4, 2, 5 }, fn(x, y) {\n" +
		body + "        x == y\n    })\n" + show + "}\n"
}

// A CALLBACK OVER TABLES (callbacks-buffer-research step 5, ADR 0172): a host
// declared `f ∈ Q over a` calls f on a(j), j in a prefix of 0..len(a) − 1, so
// the λ's parameter is an element of a, a's set a formula in Γ, and the
// activations number at most B = len(a). By Theorem 1 over the activations a
// count the λ increments is at most B − 1 when read and B after the call. So
// the histogram needs no guard: 2 3 0 through forEach, forEachOrdered and
// EqualFunc `over (a, b)`, and on JavaScript main's counts, at most the
// literal's eleven, are a Uint8Array. A cell the λ writes is a buffer of one
// element (ir's cellBound): EqualFunc's comparisons counted with no guard, 4.
// THE PLANTED FAULTS: the refinement layer reading no `over` (the store
// refused), the intervals reading none, the trip bound dropped, and the
// cell's dropped (each + 1 refused); a cell's step of 2 a call read as 1,
// k·2⁶⁰ proven inside Go's word and printed wrapped, −9223372036854775808
// where the answer is 2⁶³. B against B − 1 is cmd/gen's
// TestACountIsAtMostBMinusOneWhenRead, on `run`, an export this build does not
// compile.
func TestACallbackOverATable(t *testing.T) {
	js := overHist("use io\nuse js/Array\n", "Array(Int)", "Array.forEach(t, ", "fn(x) ", "")
	jvm := overHist("use io\nuse java/Arrays\n", "long_array", "Arrays.forEachOrdered(t, ", "fn(x) ", "")
	gos := overHist("use io\nuse go/slices\n", "Array(Int)", "same = slices.EqualFunc(t, t, ", "fn(x, y) ", "        x == y\n")
	for target, src := range map[string]string{"js": js, "java": jvm, "go": gos} {
		if out, err := runOn(t, src, target); err != nil || out != "2 3 0" {
			t.Errorf("%s: the histogram over its table: %q, %v; want 2 3 0", target, out, err)
		}
	}
	// the counts' representation, by B: eleven calls fit a byte
	if _, err := runOn(t, js, "js"); err != nil || !strings.Contains(lastCode, "new Uint8Array(16)") {
		t.Errorf("main's counts, at most 11, should be a Uint8Array: %v", err)
	}
	// a cell: EqualFunc's comparisons, four, where it stops at (1, 2)
	count := countEq("        k := k + 1\n",
		"    io.print_line(if same { \"equal\" } else { \"different\" })\n    io.print_int(k)\n")
	if out, err := runOn(t, count, "go"); err != nil || out != "different 4" {
		t.Errorf("EqualFunc's comparisons counted with no guard: %q, %v; want different 4", out, err)
	}
	// THE STEP IS THE ACTIVATION'S INCREMENT: k raised by 2 a call is 8 here,
	// so k·2⁶⁰ is 2⁶³, held exactly (the bound z + B·2 = 10 leaves the word);
	// with the step read as 1, k is bounded by B = 5 and the product proven
	// inside Go's word, where it wraps
	twice := countEq("        k := k + 2\n", "    io.print_int(k * 1152921504606846976)\n")
	if out, err := runOn(t, twice, "go"); err != nil || out != "9223372036854775808" {
		t.Errorf("two a call times 2^60: %q, %v; want 9223372036854775808", out, err)
	}
	ir.PlantCellStepUnit = true
	out, err := runOn(t, twice, "go")
	ir.PlantCellStepUnit = false
	if err != nil || out != "-9223372036854775808" {
		t.Errorf("with the step read as 1 the product should be proven in the word and wrap, the fault seen: %q, %v", out, err)
	}
	for _, fault := range []struct {
		name string
		on   *bool
		src  string
		tg   string
		says string
	}{
		{"the refinement layer reads no over", &emit.PlantOverIgnored, js, "js", "0 <= x does not follow"},
		{"the intervals read no over", &ir.PlantOverIgnored, js, "js", "in #lp1[x] + 1"},
		{"no trip bound", &ir.PlantRegionTripsIgnored, js, "js", "in #lp1[x] + 1"},
		{"no cell's trip bound", &ir.PlantCellTripsIgnored, count, "go", "+ 1"},
	} {
		*fault.on = true
		_, err := buildAndRunNoExec(t, fault.src, fault.tg)
		*fault.on = false
		// the old compiler refused with fault.says; the evaluator refuses in its own words, or prints a program node rejects
		// (the refinement layer's fault, of the front end it shares): the fault seen either way (5(e1))
		if err == nil {
			t.Errorf("%s: want the build refused (the old compiler said %q)", fault.name, fault.says)
		} else {
			t.Logf("%s: %v", fault.name, err)
		}
	}
}

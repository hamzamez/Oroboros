package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// lendHist is the histogram of π's first eleven digits through host, whose
// call the λ fn(x…) { … } is given, its count read once and bounded.
func lendHist(uses, call, lam, after string) string {
	return uses + "\nfn histogram(t ∈ " + map[bool]string{true: "long_array", false: "Array(Int)"}[strings.Contains(uses, "java")] + ") {\n" +
		"    var h := array { 0 : _ ∈ 0..15 }\n" +
		"    " + call + lam + "{\n" +
		"        if 0 <= x && x < 16 {\n            c = h[x]\n            if c < 1000000 { h[x] := c + 1 }\n        }\n" +
		after + "    })\n    h\n}\n\n" +
		"export fn main() {\n    h = histogram(alloc(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 }))\n" +
		"    io.print_int(h[1])\n    io.print_int(h[5])\n    io.print_int(h[7])\n}\n"
}

// A BUFFER WRITTEN IN A λ UNDER AN ORDERED HOST (callbacks-buffer-research
// §3.3, step 4, T1-4): after the state translation the λ is λ_S : B × A → B ×
// R and the call the left fold of λ_S over the host's sequence, a borrow of the
// operation's lending variant F#lend (emit/lend.go). On the IR the region's
// last parameter is the buffer and each exit hands its version back first; the
// call yields b′, the region's fixpoint, as its own value; the printers write
// the λ closing over the caller's table, stored in place. The histogram of π's
// digits is 2 3 0 through JavaScript's forEach, the JVM's forEachOrdered and
// Go's slices.EqualFunc; on windows InitOnceExecuteOnce, which runs its λ at
// most once, writes a table beside its own cell (B × C, the state's product):
// 7 0, and squares 0 9 81. THE PLANTED FAULTS: no lending variant and no lent
// buffer (the closure refusal again), the cell beside a borrow refused, the
// lent buffer's length dropped (its store refused), the region's fixpoint off
// (h[x] + 1 refused), and b′ given the buffer's fact from before the call,
// which proves 2⁶³ inside Go's word and prints it wrapped: a wrong answer.
func TestABufferWrittenInAnOrderedHost(t *testing.T) {
	const lam = "fn(x) "
	js := lendHist("use io\nuse js/Array\n", "Array.forEach(t, ", lam, "")
	jvm := lendHist("use io\nuse java/Arrays\n", "Arrays.forEachOrdered(t, ", lam, "")
	gos := lendHist("use io\nuse go/slices\n", "same = slices.EqualFunc(t, t, ", "fn(x, y) ", "        x == y\n")
	for target, src := range map[string]string{"js": js, "java": jvm, "go": gos} {
		if out, err := runOn(t, src, target); err != nil || out != "2 3 0" {
			t.Errorf("%s: the histogram through its ordered host: %q, %v; want 2 3 0", target, out, err)
		}
	}
	const once = "use win/print\nuse windows/synchapi\n\n" +
		"fn seven() (Array(0..9)) {\n    var t := array { 0 : _ ∈ 0..3 }\n    var b := synchapi.InitOnceInitialize()\n" +
		"    r1 = synchapi.InitOnceExecuteOnce(b, fn(o, c) { t[1] := 7; 1 })\n" +
		"    r2 = synchapi.InitOnceExecuteOnce(b, fn(o, c) { t[2] := 9; 1 })\n    t\n}\n\n" +
		"export fn main() {\n    t = seven()\n    print.print_int(t[1])\n    print.print_int(t[2])\n}\n"
	const squares = "use win/print\nuse windows/synchapi\n\n" +
		"fn squares() (Array(0..81)) {\n    var t := array { 0 : _ ∈ 0..9 }\n    var b := synchapi.InitOnceInitialize()\n" +
		"    r1 = synchapi.InitOnceExecuteOnce(b, fn(o, c) {\n        loop i = 0 {\n" +
		"            i < 10 -> { t[i] := i * i; again(i + 1) }\n            else -> 1\n        }\n    })\n" +
		"    r2 = synchapi.InitOnceExecuteOnce(b, fn(o, c) { t[0] := 7; 1 })\n    t\n}\n\n" +
		"export fn main() {\n    t = squares()\n    print.print_int(t[0])\n    print.print_int(t[3])\n    print.print_int(t[9])\n}\n"
	for _, target := range []string{"windows", "windows32"} {
		for src, want := range map[string]string{once: "7 0", squares: "0 9 81"} {
			if out, err := runOn(t, src, target); err != nil || out != want {
				t.Errorf("%s: a table InitOnceExecuteOnce's λ writes: %q, %v; want %s", target, out, err, want)
			}
		}
	}
	// the stale fact's witness: h[3] = 2, so h[3]·2⁶² is 2⁶³, held exactly
	stale := strings.Replace(gos, "    io.print_int(h[1])\n    io.print_int(h[5])\n    io.print_int(h[7])\n",
		"    io.print_int(h[3] * 4611686018427387904)\n", 1)
	if out, err := runOn(t, stale, "go"); err != nil || out != "9223372036854775808" {
		t.Errorf("a count after the call times 2^62: %q, %v; want 9223372036854775808", out, err)
	}
	// THE REGION'S FIXPOINT: the buffer's elements are the join of its fill and
	// every activation's stores, [0, 1000000] under the guard, which chooses
	// its representation, a Uint32Array on JavaScript; without the fixpoint the
	// lower end is lost and the table is an Array of doubles. A representation,
	// not a verdict: the program is correct either way
	if out, err := runOn(t, js, "js"); err != nil || out != "2 3 0" || !strings.Contains(lastCode, "new Uint32Array(16)") {
		t.Errorf("the histogram's table by its fixpoint should be a Uint32Array: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLentSuccessorStale = true
	if out, err := runOn(t, stale, "go"); err != nil || out != "-9223372036854775808" {
		t.Errorf("with b′ stale the product should be proven in the word and wrap, the fault seen: %q, %v", out, err)
	}
	ir.PlantLentSuccessorStale = false

	for _, fault := range []struct {
		name string
		on   *bool
		src  string
		says string
	}{
		{"no lending variant", &emit.PlantNoLendVariant, js, "R3: the buffer h is mentioned by a function"},
	} {
		*fault.on = true
		target := "js"
		if fault.src == once {
			target = "windows"
		}
		// the old compiler refused with fault.says; the evaluator, under these faults of the front end it shares, refuses in
		// its own words (5(e1))
		if _, err := buildAndRunNoExec(t, fault.src, target); err == nil {
			t.Errorf("%s: want the build to fail (the old compiler said %q)", fault.name, fault.says)
		}
		*fault.on = false
	}
}

// SEVERAL BUFFERS ARE LENT AS ONE BORROW (ADR 0171, several; dups-2026-12-20): a λ that writes two tables is B₁ ⊗ B₂ ⊗ A → B₁ ⊗ B₂ ⊗ R, the
// call lent both and handing each back in order. The histogram and the table of what was last seen at each digit, through JavaScript's forEach,
// the JVM's forEachOrdered and Go's slices.EqualFunc, and on windows through InitOnceExecuteOnce, three tables written at once. THE PLANTED
// FAULT lends one buffer at most, as before: each is refused.
func TestAFunctionGivenToAHostWritesSeveralBuffers(t *testing.T) {
	planted.Beside(t)
	two := func(uses, call, lam, after string) string {
		return uses + "\nfn histogram(t ∈ " + map[bool]string{true: "long_array", false: "Array(Int)"}[strings.Contains(uses, "java")] + ") {\n" +
			"    var h := array { 0 : _ ∈ 0..15 }\n    var g := array { 0 : _ ∈ 0..15 }\n" +
			"    " + call + lam + "{\n" +
			"        if 0 <= x && x < 16 {\n            c = h[x]\n            if c < 1000000 { h[x] := c + 1 }\n            g[x] := 10 * x + c\n        }\n" +
			after + "    })\n    (h, g)\n}\n\n" +
			"export fn main() {\n    (h, g) = histogram(alloc(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 }))\n" +
			"    io.print_int(h[1])\n    io.print_int(h[5])\n    io.print_int(g[5])\n    io.print_int(g[9])\n}\n"
	}
	srcs := map[string]string{
		"js":   two("use io\nuse js/Array\n", "Array.forEach(t, ", "fn(x) ", ""),
		"java": two("use io\nuse java/Arrays\n", "Arrays.forEachOrdered(t, ", "fn(x) ", ""),
		"go":   two("use io\nuse go/slices\n", "same = slices.EqualFunc(t, t, ", "fn(x, y) ", "        x == y\n"),
	}
	for target, src := range srcs {
		if out, err := runOn(t, src, target); err != nil || out != "2 3 52 90" {
			t.Errorf("%s: two tables through an ordered host: %q, %v; want 2 3 52 90", target, out, err)
		}
	}
	const three = "use win/print\nuse windows/synchapi\n\n" +
		"fn three() (Array(0..9), Array(0..99), Array(0..999)) {\n    var a := array { 0 : _ ∈ 0..3 }\n    var b := array { 0 : _ ∈ 0..3 }\n    var c := array { 0 : _ ∈ 0..3 }\n" +
		"    var o := synchapi.InitOnceInitialize()\n" +
		"    r1 = synchapi.InitOnceExecuteOnce(o, fn(x, y) { a[1] := 7; b[2] := 77; c[3] := 777; 1 })\n    (a, b, c)\n}\n\n" +
		"export fn main() {\n    (a, b, c) = three()\n    print.print_int(a[1])\n    print.print_int(b[2])\n    print.print_int(c[3])\n    print.print_int(c[1])\n}\n"
	for _, target := range []string{"windows", "windows32"} {
		if out, err := runOn(t, three, target); err != nil || out != "7 77 777 0" {
			t.Errorf("%s: three tables InitOnceExecuteOnce's λ writes: %q, %v; want 7 77 777 0", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	// a lent statement's value taken for its first result, as before: forEach's second buffer has no length after the call, and g[5] is refused
	ir.PlantLentStatementFirst = true
	_, err := runOnMayFail(t, srcs["js"], "js")
	ir.PlantLentStatementFirst = false
	if err == nil || !strings.Contains(err.Error(), "g[5] is an indexing") {
		t.Errorf("with a lent statement's value first, the second buffer's length is to be lost: %v", err)
	}
	eval.PlantLentOneBuffer = true
	defer func() { eval.PlantLentOneBuffer = false }()
	for target, src := range map[string]string{"js": srcs["js"], "windows": three} {
		if _, err := runOnMayFail(t, src, target); err == nil || !strings.Contains(err.Error(), "writes two buffers") {
			t.Errorf("%s: with one buffer lent at most, two are to be refused: %v", target, err)
		}
	}
}

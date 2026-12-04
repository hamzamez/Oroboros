package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A COMPONENT IN A DEFINITION'S `ensure` (the book's finding 150). A definition with
// several results is f : A → B₁ × … × Bₙ, and a claim that names one is of its
// projection: decided at each value the body gives, a tuple, with πⱼ of it. It had
// named the last result the whole tuple and left the others free, so a true claim was
// refused as `a <= (0, n)`. The buffers a definition lends come first in the tuple, and
// a sum among the results is its tag and its slots, so the places are counted from the
// results. The fault is the old reading.
func TestAnEnsureNamesAComponent(t *testing.T) {
	prog := func(claim string) string {
		return "use io\nfn f(n ∈ 0..10) (a ∈ 0..10, b ∈ 0..10) ensure " + claim + " { (0, n) }\n" +
			"export fn main() {\n    (x, y) = f(7)\n    io.print_int(x * 10 + y)\n}\n"
	}
	lent := func(claim string) string {
		return "use io\nfn f(b ∈ Array(0..255) linear, n ∈ 0..10) (a ∈ 0..10, c ∈ 0..10) where n < len(b) ensure " + claim +
			" {\n    b[n] := 1\n    (0, n)\n}\nexport fn main() {\n    var b := array { 0 : _ ∈ 0..15 }\n    (x, y) = f(b, 7)\n" +
			"    io.print_int(x * 100 + y * 10 + b[7])\n}\n"
	}
	sum := func(claim string) string {
		return "use io\nuse result\nfn f(n ∈ 0..10) (o ∈ Option(Int), a ∈ 0..10, b ∈ 0..10) ensure " + claim +
			" { ('some(n), 0, n) }\nexport fn main() {\n    (o, x, y) = f(7)\n    case o { 'some(v) -> io.print_int(x * 100 + y * 10 + v); 'none -> io.print_int(0) }\n}\n"
	}
	loop := func(claim string) string {
		return `use io
fn g(b ∈ Array(0..255), n ∈ 0..16) (count ∈ 0..16, k ∈ 0..16) where n <= len(b) ensure ` + claim + ` {
    loop i = 0, from = 0, c = 0 {
        i >= n -> (c, from)
        b[i] == 10 -> again(i + 1, i + 1, c + 1)
        else -> again(i + 1, from, c)
    }
}
export fn main() {
    (p, q) = g(array { 1, 10, 3, 10, 5 }, 5)
    io.print_int(p * 10 + q)
}
`
	}
	for _, c := range []struct{ src, want string }{
		{prog("a <= b && b <= n"), "7"},
		{lent("a <= c && c <= n"), "71"},
		{sum("a <= b"), "77"},
		{loop("k <= n && count <= n"), "24"},
	} {
		for _, target := range []string{"go", "js", "java", "windows"} {
			if got, err := runOn(t, c.src, target); err != nil || got != c.want {
				t.Errorf("%s: %q, %v; want %s\n%s", target, got, err, c.want, c.src)
			}
		}
	}
	for _, src := range []string{prog("b <= a"), prog("b < n"), lent("c <= a"), sum("b <= a"), loop("k < count")} {
		for _, target := range []string{"go", "windows"} {
			if _, err := runOnMayFail(t, src, target); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
				t.Errorf("%s: a false claim on a component: want it refused, got %v\n%s", target, err, src)
			}
		}
	}
	if _, err := runOnMayFail(t, sum("o == o"), "go"); err == nil || !strings.Contains(err.Error(), "names a result that is a variant") {
		t.Errorf("a claim on a sum among the results: want it refused, got %v", err)
	}
	core.PlantComponentIsTheResult = true
	_, err := runOnMayFail(t, prog("a <= b"), "go")
	core.PlantComponentIsTheResult = false
	if err == nil {
		t.Errorf("a component read as the whole result: want the true claim refused, the fault seen")
	}
}

// A STATED INVARIANT TAKES NOTHING AWAY (the book's finding 151). A loop's invariant is
// a mark, the identity on the loop's value, so a name bound to the loop has the loop's
// summary: k <= n of an exit `i >= n -> i` with i <= n. Read as no loop, the true
// invariant refused what the program without it proves; the fault.
func TestAStatedInvariantTakesNothingAway(t *testing.T) {
	src := func(inv string) string {
		return "use io\nfn f(n ∈ 0..16) (Int) {\n    k = loop i = 0, from = 0 " + inv + "{ i >= n -> i; else -> again(i + 1, i) }\n" +
			"    assert k <= n\n    n - k\n}\nexport fn main() { io.print_int(f(5)) }\n"
	}
	for _, inv := range []string{"", "invariant from <= i "} {
		for _, target := range []string{"go", "js", "java", "windows"} {
			if got, err := runOn(t, src(inv), target); err != nil || got != "0" {
				t.Errorf("%s: %q: %q, %v; want 0", target, inv, got, err)
			}
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantInvariantHidesLoop = true
	_, err := runOnMayFail(t, src("invariant from <= i "), "go")
	emit.PlantInvariantHidesLoop = false
	if err == nil || !strings.Contains(err.Error(), "k <= ") {
		t.Errorf("the mark read as no loop: want the assertion refused, the fault seen, got %v", err)
	}
}

// EACH COMPONENT OF A LOOP'S TUPLE HAS ITS FACTS: a tuple from a loop is taken apart
// by its projections, each a loop that differs in its exits alone, so each finds the
// producer's head facts. They are keyed by the facts the loop was walked under, and a
// later component looked under those and the earlier ones' added, found nothing, and
// `k <= n` of the second was refused. The fault is that lookup.
func TestEachComponentOfALoopsTupleHasItsFacts(t *testing.T) {
	const src = `use io
fn f(n ∈ 0..16) (Int) {
    (c, k) = loop i = 0, from = 0, c = 0 {
        i >= n -> (c, from)
        i % 3 == 1 -> again(i + 1, i, c + 1)
        else -> again(i + 1, from, c)
    }
    assert k <= n && c <= n
    n - k
}
export fn main() { io.print_int(f(5)) }
`
	for _, target := range []string{"go", "js", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != "1" {
			t.Errorf("%s: %q, %v; want 1", target, got, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantSecondComponentForgotten = true
	_, err := runOnMayFail(t, src, "go")
	emit.PlantSecondComponentForgotten = false
	if err == nil || !strings.Contains(err.Error(), "k <= ") {
		t.Errorf("the second component's facts forgotten: want the assertion refused, the fault seen, got %v", err)
	}
}

// A CLAIM IS A FACT BESIDE ℤ (the book's finding 152). A binder's claim inside the word
// is proven or the program is refused, so every pass may read it; the pipeline erased
// it where the program held anything exactly, and print_int, whose renderer is ℤ's,
// made every program that prints one. tail-win.oro printing where each line begins
// had its position in the buffer held as a numeral, and was refused at ReadFile,
// the fault.
func TestAClaimIsAFactBesideZ(t *testing.T) {
	b, err := os.ReadFile("../../examples/native/tail-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(string(b), "if i - from > 4 { ignore(fileapi.WriteFile(out, b[from:i + 1])) } else { () }",
		"ignore(print.print_int(from))", 1)
	if src == string(b) {
		t.Fatal("the program changed: the test prints nothing")
	}
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOn(t, src, target); err != nil || got != "0 4 0 12 0 0 11 0 4" {
			t.Errorf("%s: %q, %v; want 0 4 0 12 0 0 11 0 4", target, got, err)
		}
	}
	// each compiler's fault while both exist: the old erases the claim at term level, the evaluator's rung at IR level
	emit.PlantClaimErasedBesideZ, ir.PlantClaimErasedAtTheRung = true, true
	_, err = runOnMayFail(t, src, "windows")
	emit.PlantClaimErasedBesideZ, ir.PlantClaimErasedAtTheRung = false, false
	if !says(err, "is held in arbitrary precision|cannot be proven to stay inside the word") {
		t.Errorf("the claim erased: want the program refused, the fault seen, got %v", err)
	}
}

// A COMPONENT'S SET IS DECIDED BY THE LOGIC where the intervals forget how it is related
// to the parameters, as a result that is one value is: n - n / 2 is in 0..500 for n in
// 0..1000, and the intervals say [-500, 1000]. The fault decides it by the intervals.
func TestAComponentsSetIsDecidedByTheLogic(t *testing.T) {
	src := func(top string) string {
		return `use io
fn split(n ∈ 0..1000) (a ∈ 0..500, b ∈ 0..` + top + `) ensure a <= b && a + b == n { (n / 2, n - n / 2) }
export fn main() {
    (a, b) = split(7)
    io.print_int(a * 10 + b)
}
`
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		if got, err := runOn(t, src("500"), target); err != nil || got != "34" {
			t.Errorf("%s: %q, %v; want 34", target, got, err)
		}
	}
	const says = "does not establish that component 2 of its result is in"
	if _, err := runOnMayFail(t, src("499"), "go"); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("a set one too small: want it refused, got %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	ir.PlantComponentSetByIntervals = true
	_, err := runOnMayFail(t, src("500"), "go")
	ir.PlantComponentSetByIntervals = false
	if err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("by the intervals alone: want the true set refused, the fault seen, got %v", err)
	}
}

// A FORMULA READS A NAME A CONDITIONAL DEFINES: x ≐ (c ? a : b) is a hypothesis, 𝒪's let
// clause, so a minimum and a maximum are related under the ⇒ a definition's claim is
// decided with, as they are without it. The fault leaves the name unconstrained.
func TestAClaimReadsAConditionalsName(t *testing.T) {
	src := func(claim string) string {
		return `use io
fn mm(a ∈ 0..10, b ∈ 0..10) (lo ∈ 0..10, hi ∈ 0..10) ensure ` + claim + ` {
    lo = if a < b { a } else { b }
    hi = if a > b { a } else { b }
    (lo, hi)
}
export fn main() {
    (x, y) = mm(3, 2)
    io.print_int(x * 10 + y)
}
`
	}
	for _, claim := range []string{"lo <= hi", "lo <= a && a <= hi", "lo + hi == a + b"} {
		for _, target := range []string{"go", "windows"} {
			if got, err := runOn(t, src(claim), target); err != nil || got != "23" {
				t.Errorf("%s: %s: %q, %v; want 23", target, claim, got, err)
			}
		}
	}
	for _, claim := range []string{"lo < hi", "hi <= lo", "lo + hi == a"} {
		if _, err := runOnMayFail(t, src(claim), "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
			t.Errorf("%s: want the false claim refused, got %v", claim, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantConditionalLetsUnread = true
	_, err := runOnMayFail(t, src("lo <= hi"), "go")
	emit.PlantConditionalLetsUnread = false
	if err == nil {
		t.Errorf("the conditional's name unconstrained: want the true claim refused, the fault seen")
	}
}

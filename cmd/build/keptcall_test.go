package main

import (
	"testing"

	"oroboros/ir"
)

// A KEPT CALL IS NO OPERATION OF THE TARGET'S (ADR 0160). A program's
// definition is a fresh symbol (a definitional extension, ADR 0021), so its
// `lt` is not the target's `lt`. The refinement layer recognizes operations by
// name, and a definition windows keeps as a function (ADR 0113) stays in the
// residual under its own: `fn lt(a, b) { a > b }` was read as `a < b`, and a
// table read it guards compiled and read t[6] … t[9] of a five-element table.
// Each kept call reaches the refinement layer as an opaque atom, so the read is
// refused as it is when lt is inlined, on Go and on windows alike;
// PlantKeptCallByName hands it the call under its name again, and the program
// compiles.
func TestAKeptCallIsNoOperationOfTheTarget(t *testing.T) {
	if testing.Short() {
		t.Skip("builds windows programs")
	}
	src := "use io\n\n" +
		"fn lt(a ∈ 0..100, b ∈ 0..100) (Bool) { a > b }\n\n" +
		"export fn main() {\n" +
		"    t = array { 1, 2, 3, 4, 5 }\n" +
		"    loop i = 0 {\n" +
		"        i < 10 -> { if lt(i, 5) { io.print_int(t[i]) } else { io.print_int(0) }; again(i + 1) }\n" +
		"        else -> ()\n" +
		"    }\n" +
		"}\n"
	const want = "t[i] is an indexing, and i < len(t) does not follow"
	// the old's words, or the evaluator's, which finds it false: under lt(i, 5), i > 5
	if _, err := runOnMayFail(t, src, "go"); !says(err, want+"|[i] is an indexing, and i < 5 is false here") {
		t.Fatalf("inlined, the read past the table must be refused: %v", err)
	}
	old := ir.KeepThreshold
	ir.KeepThreshold = 1
	defer func() { ir.KeepThreshold = old }()
	if got, err := runOnMayFail(t, src, "windows"); !says(err, want+"|[i] is an indexing, and i < 5 is false here") {
		t.Errorf("with lt kept, the read past the table must be refused as it is inlined: got %q, %v", got, err)
	}
	defer oldPath()() // the old compiler's keeping (ADR 0113), whose fault this is: it goes at step 5(e1)
	ir.PlantKeptCallByName = true
	got, err := runOnMayFail(t, src, "windows")
	ir.PlantKeptCallByName = false
	if err != nil {
		t.Errorf("with the kept call read by its name, lt is taken for <, and the program compiles: the witness cannot fail: %v", err)
	}
	_ = got
}

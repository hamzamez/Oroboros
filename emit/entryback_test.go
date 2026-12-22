package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// AN ENTRY'S LENT BUFFER IS HANDED BACK IN ITS SET (ADR 0140, 0189 item 3; emitstaged-2026-12-06, found moving uniqueness_test's
// rule 1). An export that writes its `w ∈ Array(V) linear` hands it back, primed in its header or not:
//   - with `()` and a table of bytes, the buffer handed back took the word's type by inference, one class fixed as bytes and as
//     words, and the program was refused (Theorem D′); its result is declared as its parameter is now (eval/entry.go);
//   - over `Array(Int)`, a table of ℤ, with nothing else in the function above the word, no rung ran: Go was handed `v0[0] = 1`
//     into a []*big.Int with no import of math/big under `()`, and the primed result was one class fixed as ℤ's and as the
//     word's (D′); a boundary's table held in ℤ asks for the rung now (ir/builder.go's holdsWide).
//
// PLANTED: eval.PlantEntryBackUndeclared (the bytes refused again), ir.PlantBoundaryTableUnasked (no rung: the store left the
// word's, or the class fixed two ways).
func TestAnEntrysLentBufferIsHandedBackInItsSet(t *testing.T) {
	const bytesUnit = "export fn f(w ∈ Array(0..255) linear) () where 4 < len(w) { w[0] := 1 }"
	const zPrimed = "export fn f(w ∈ Array(Int) linear) (w' ∈ Array(Int) linear) where 4 < len(w) { w[0] := 1 }"
	for _, src := range []string{
		bytesUnit,
		"export fn f(w ∈ Array(0..255) linear) (Int) where 4 < len(w) { w[0] := 1; 7 }",
		"export fn f(w ∈ Array(0..255) linear) (w' ∈ Array(0..255) linear) where 4 < len(w) { w[0] := 1 }",
		"export fn f(w ∈ Array(Int) linear) () where 4 < len(w) { w[0] := 1 }",
		zPrimed,
	} {
		code, err := compiledCode(t, "go", src)
		if err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		goBuilds(t, map[string]string{"f": code})
	}
	eval.PlantEntryBackUndeclared = true
	if _, err := compiledCode(t, "go", bytesUnit); err == nil || !strings.Contains(err.Error(), "one table is held in two ways") {
		t.Errorf("with what is handed back undeclared the bytes should be one class fixed two ways again, so the test sees the rule: %v", err)
	}
	eval.PlantEntryBackUndeclared = false
	ir.PlantBoundaryTableUnasked = true
	defer func() { ir.PlantBoundaryTableUnasked = false }()
	if code, err := compiledCode(t, "go", zPrimed); err == nil && !strings.Contains(code, "v0[0] = 1") || err != nil && !strings.Contains(err.Error(), "one table is held in two ways") {
		t.Errorf("with a boundary's ℤ table asking nothing, no rung: want the store left the word's or a refusal, so the test sees the rule:\n%s", code)
	}
}

package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A CONSTANT IS OF ITS LITERAL'S KIND (ir/verify.go's W5), the IR's own guard behind the evaluator's rule that a loop's variable
// is of one sort (loop.go's loopSort): with that rule planted away, `loop i = 0 { …; else -> again("x") }` stages a string
// constant that unification types `int`, `(val (%9 int) (const "x"))`, which Go was handed as `v3 = "x"`; the verifier refuses it
// now, so a printer is never the first to see it (emitstaged-2026-12-06). PLANTED: ir.PlantConstKindUnchecked lets it through.
func TestAConstantIsOfItsLiteralsKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte("export fn f(n ∈ 0..10) (Int) { loop i = 0 { i >= n -> i; else -> again(\"x\") } }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// and with the rule that asks a literal of its place's kind before the verifier does (ir/operand.go)
	eval.PlantLoopSortsUnchecked, ir.PlantLiteralLeftToTheVerifier = true, true
	defer func() { eval.PlantLoopSortsUnchecked, ir.PlantLiteralLeftToTheVerifier = false, false }()
	if err := compileNoting("go", path, false, nil); err == nil || !strings.Contains(err.Error(), "holds the string literal") {
		t.Errorf("a string constant typed int must be refused by the verifier, got %v", err)
	}
	ir.PlantConstKindUnchecked = true
	defer func() { ir.PlantConstKindUnchecked = false }()
	if err := compileNoting("go", path, false, nil); err != nil && strings.Contains(err.Error(), "holds the string literal") {
		t.Errorf("with the kind unchecked the verifier should pass it, so the test can see the rule: %v", err)
	}
}

package gen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// THE DOUBLE WORD IS PREDICTED ONCE (rowsonce-2026-12-03, move 5d): at the rung's input its selection is one solution, read by
// D_A (an operation past both words the double word does not hold is demanded exactly) and by the rung (an ascription demands ℤ
// only of a value the double word does not hold). Each reader predicted it again on its own clone; the program is the book's
// `square(n) / 2^40`, where both read it, and the fault predicts at each reader again, with the same text.
func TestTheDoubleWordIsPredictedOnce(t *testing.T) {
	src := filepath.Join("..", "..", "docs", "book", "code", "integers", "down.oro")
	gen := func() (string, int) {
		out := filepath.Join(t.TempDir(), "o")
		ir.RhoPredictions.Zero()
		if err := run("../../targets", src, "go", out, "", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b), ir.RhoPredictions.Get()
	}
	// one function compiles through ir.Complete, the evaluator deciding `scaled`'s claim apart (eval/define.go): one prediction
	// (the old pipeline compiled two, the definition under its own sets and its entry, until 5(e1))
	text, n := gen()
	ir.PlantPredictedTwice = true
	twice, m := gen()
	ir.PlantPredictedTwice = false
	t.Logf("predictions: %d once, %d with the fault", n, m)
	if n != 1 {
		t.Errorf("%d predictions for one function", n)
	}
	if text != twice {
		t.Errorf("predicting again changed the text: the readers read two solutions")
	}
	if m <= n {
		t.Errorf("PlantPredictedTwice: %d predictions, not more than %d, so this test cannot see the fault", m, n)
	}
}

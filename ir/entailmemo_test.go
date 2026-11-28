package ir

import (
	"path/filepath"
	"testing"
	"time"

	"oroboros/emit"
)

// AN ENTAILMENT IS A FUNCTION OF ITS QUESTION (emit/entailmemo.go): the corpus
// (the gauntlet's native programs on Go and windows, and K(ℕ*)'s render and
// arithmetic on windows) compiled with every hit decided afresh as well, and no
// recorded answer differs from its recomputation. Planted: the key without the
// equations, so two fact sets differing in an equation share an answer, which
// the recomputation must catch.
func TestTheEntailmentMemoChangesNoAnswer(t *testing.T) {
	run := func() (hits, mismatches int, took time.Duration) {
		emit.ResetEntailMemo()
		t0 := time.Now()
		srcs, _ := filepath.Glob(filepath.Join("..", "examples", "native", "*.oro"))
		for _, src := range srcs {
			for _, target := range []string{"go", "windows"} {
				_, _, _ = compilePath(src, target, Options{})
			}
		}
		for _, tg := range numeralTargets(t) {
			if tg.Name != "windows" {
				continue
			}
			for _, fn := range []string{"add", "mul", "sub", "render"} {
				if _, err := buildNatCallee(tg, fn, natPrefix+fn); err != nil {
					t.Fatal(err)
				}
			}
		}
		hits, mismatches = emit.EntailMemoStats()
		return hits, mismatches, time.Since(t0)
	}
	emit.PlantEntailMemoChecked = true
	defer func() { emit.PlantEntailMemoChecked = false }()
	hits, mism, _ := run()
	if mism != 0 {
		t.Errorf("%d answers from the table differ from their recomputation", mism)
	}
	if hits < 1000 {
		t.Fatalf("%d hits: the corpus cannot see the table", hits)
	}
	t.Logf("%d questions answered by the table, every one equal to its recomputation", hits)
	emit.PlantEntailKeyNoEq = true
	_, mism, _ = run()
	emit.PlantEntailKeyNoEq = false
	if mism == 0 {
		t.Error("with the equations out of the key, some answer should differ, so the witness can fail")
	}
	t.Logf("with the equations out of the key: %d answers differ", mism)
}

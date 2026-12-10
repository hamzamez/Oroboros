package ir

import (
	"fmt"
	"testing"
)

// A REFUSAL NAMES A STATEMENT IT WAS GIVEN NO TERM FOR BY ITS OPERATION (the book's finding 40: a double compared with a
// rounded decimal crashed the compiler in its own message). No compile of the corpus reaches a statement without its term
// (readers-2026-12-10), so the witness is the function itself. Planted: PlantSrcUnguarded shows the absent term.
func TestASrcOfAnAbsentTermIsItsOperation(t *testing.T) {
	show := func(s Stmt) (out string, err error) {
		defer func() {
			if p := recover(); p != nil {
				err = fmt.Errorf("%v", p)
			}
		}()
		return srcOf(s), nil
	}
	if got, err := show(Stmt{Op: OLt}); err != nil || got != "a comparison by <" {
		t.Errorf("srcOf of a comparison with no term: %q, %v", got, err)
	}
	PlantSrcUnguarded = true
	got, err := show(Stmt{Op: OLt})
	PlantSrcUnguarded = false
	if err == nil && got == "a comparison by <" {
		t.Error("PlantSrcUnguarded: the operation is still named, so this test cannot see the guard")
	}
}

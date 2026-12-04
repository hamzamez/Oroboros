package main

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A WINDOW MESSAGE'S ANSWER IS ANY WORD, and no program knows more of it: an assertion below 5 and a read of a table at it are refused. Each
// was accepted, the word's end added to a table's length and wrapped (emit/linear.go, combMatch).
func TestAMessagesAnswerIsAnyWord(t *testing.T) {
	src := func(use string) string {
		return `use win/print
use windows/winuser
use llvm as x
export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "x", 0, 0, 0, 30, 20, 'none, 'none, 'none, 'none) {
        'some(e) -> {
            k = winuser.GetTextLength(e)
            t = alloc(array { 0 : _ ∈ 0..31 })
            ignore(print.print_int(len(t)))
            ` + use + `
        }
        'none -> ()
    }
}
`
	}
	for _, use := range []string{"assert k < 5\n            ignore(print.print_int(k))", "ignore(print.print_int(if k >= 0 { t[k] } else { 0 }))", "ignore(print.print_int(t[k]))"} {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src(use)})
		if err == nil || !strings.Contains(err.Error(), "does not follow") {
			t.Errorf("%s: want it refused, got %v", use, err)
		}
	}
	emit.ResetEntailMemo()
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantCombinationWraps = true
	defer func() { emit.PlantCombinationWraps = false; emit.ResetEntailMemo() }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src("ignore(print.print_int(if k >= 0 { t[k] } else { 0 }))")}); err != nil {
		t.Errorf("with the sums wrapped the read past the table's end is refused too (%v): the case cannot fail", err)
	}
}

package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BODY GIVEN A NUMBER PAST THE WORD (the raylib session's wall 37, wideparam-2026-12-29). An export's `Nat` is the host's integer of any size, and a definition it hands it to, compiled apart, compared it by the word's `==`: no Go,
// and in the browser false of every BigInt. Such a body is opened at its calls, and where it is not the verifier refuses it.
func TestABodyGivenANumberPastTheWord(t *testing.T) { // it sets eval.CloseFrom, so it stands beside no other
	const src = `fn component(j ∈ Nat) (String) { case { j == 0 -> ".x"; j == 1 -> ".y"; j == 2 -> ".z"; j == 3 -> ".w"; j == 4 -> ".s"; j == 5 -> ".t"; else -> abandon("six") } }
export fn name(j ∈ Nat) (String) { component(j) ++ component(j + 1) ++ component(j + 2) }
`
	was := eval.CloseFrom
	eval.CloseFrom = 1
	defer func() { eval.CloseFrom = was }()
	wordly := func(target string) bool {
		code, err := surfaceGen(t, target, map[string]string{"p.oro": src})
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		return strings.Contains(code, "v0 == 0") || strings.Contains(code, "v0 === 0")
	}
	for _, target := range []string{"go", "browser", "java"} {
		if wordly(target) {
			t.Errorf("%s: a number of any size is compared by the word's operation", target)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantGivenWideUnasked = true
	defer func() { ir.PlantGivenWideUnasked = false }()
	for _, target := range []string{"go", "browser"} {
		if wordly(target) {
			t.Errorf("%s: with the rung unasked the verifier should have refused the body", target)
		}
	}
	ir.PlantWordsOpOnAnInteger = true
	defer func() { ir.PlantWordsOpOnAnInteger = false }()
	for _, target := range []string{"go", "browser"} {
		if !wordly(target) {
			t.Errorf("%s: with neither rule the word's operation should be written, so the test reaches them", target)
		}
	}
}

package emit_test

import (
	"strings"
	"testing"
)

// A RANGE RESULT IS RECEIVED INTO THE LANGUAGE'S INTEGER (target-files.md §3,
// "A result RANGE"). A host call gives back its own width — `utf8.DecodeRune`
// a `rune` — and until gostd-utf8-2026-09-13 the Go emitter bound it as that
// width, so `r, n := utf8.DecodeRuneInString(s)` followed by `r + n` was
// `int32 + int`, which Go refuses. Printing `r` alone compiled, which is why a
// program that only printed results could not have found it. Printed by the
// compiler that ships, and judged by Go's own compiler (goBuilds).

func TestSeveralRangeResultsAreReceivedAsInt(t *testing.T) {
	got, err := compiledCode(t, "go", "use go\nuse go/unicode/utf8\n"+
		"export fn f(s ∈ go.bytestring) (Int) { (r, n) = utf8.DecodeRuneInString(s); r + n }\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "int(") {
		t.Errorf("the rune result was not received as int; `r + n` is int32 + int in Go:\n%s", got)
	}
	goBuilds(t, map[string]string{"f": got})
}

func TestASingleRangeResultIsReceivedAsInt(t *testing.T) {
	got, err := compiledCode(t, "go", "use go/math/bits\nexport fn f(x ∈ 0..255) (Int) { bits.Reverse8(x) + 1 }\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "int(bits.Reverse8(") {
		t.Errorf("a uint8 result was not received as int:\n%s", got)
	}
	goBuilds(t, map[string]string{"f": got})
	// THE CONTROL: a result declared in the host's integer is that integer
	// already. The compiler that ships receives every host integer the same
	// way, `int(…)`, the identity here, which Go compiles to nothing (the old
	// emitter printed it bare, and its control said so); what is asked is
	// that Go accepts it.
	got, err = compiledCode(t, "go", "use go\nuse go/unicode/utf8\n"+
		"export fn g(s ∈ go.bytestring) (Int) { utf8.RuneCountInString(s) - 1 }\n")
	if err != nil {
		t.Fatal(err)
	}
	goBuilds(t, map[string]string{"g": got})
}

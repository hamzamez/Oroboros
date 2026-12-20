package emit_test

import (
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

// A LOOP WHOSE VALUE IS DISCARDED STILL DECLARES ITS RESULT. `seq` is a β-redex
// with an unused binder (effects.md §5), and the Go emitter skipped the `_ = v`
// it writes for a discarded value whenever that value was a bare name — right
// for a parameter or a literal, wrong for the temporary a loop's result lands
// in, which Go refuses as declared and not used. No program had put a loop
// before another statement until unicode/utf8.oro (gostd-utf8-2026-09-13).
func TestADiscardedLoopResultIsRead(t *testing.T) {
	// an export states its sets (ADR 0206); compiled by the compiler that ships (staged_ir_test.go)
	src := `use go/fmt
export fn f(n ∈ 0..1000) (Int) {
    loop j = 0 { j >= n -> fmt.Println(j); else -> again(j + 1) }
    7
}`
	emit.Imports = map[string]bool{}
	units, err := compileUnits(t, "go", src)
	if err != nil {
		t.Fatal(err)
	}
	code := units[0].Code
	// Go itself is the judge of "declared and not used", which is what the
	// term backend got wrong; its IR printer declares only what is read (L7).
	goBuilds(t, map[string]string{"f": code})
}

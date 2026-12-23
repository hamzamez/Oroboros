package emit_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A READ OF THE ENVIRONMENT STAYS BEFORE A WRITE OF IT (lib/os/go.oro). The
// portable `os.Getenv` and Go's own `go/os.Setenv` may be loaded together, and
// Getenv reads what Setenv writes. Declared pure, the read bound before the
// store was substituted after it, so a program meaning the old value got the
// new one: the at-map reordering (gotarget-2026-09-30 §13) at a library name.
func TestAnEnvironmentReadStaysBeforeASetenv(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	f, err := stagedOn(t, tg, `use os
use go/os as gos
fn t(k) {
    x = os.Getenv(k)
    ignore(gos.Setenv(k, "v"))
    x
}`, "t") // staged by the evaluator (staged_ir_test.go)
	if err != nil {
		t.Fatal(err)
	}
	out := ir.Print(&ir.Program{Target: "go", Stage: ir.StageA, Funcs: []*ir.Func{f}})
	read, store := strings.Index(out, "Getenv"), strings.Index(out, "Setenv")
	if read < 0 || store < 0 || read > store {
		t.Errorf("the read must stay before the store:\n%s", out)
	}
}

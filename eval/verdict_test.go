package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A VERDICT IS KEPT (verdicts-2027-01-01): that a definition's header is proven of its body is read by a later compile, and by no compile of another text: its own edited, or what it calls edited, is proven again. What its body asserts is no part of it, and is
// refused in the second compile as in the first. PLANTED: none kept; one kept by the name alone; one read and the ledger not told.
func TestAVerdictIsKept(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	p := filepath.Join(t.TempDir(), "p.oro")
	compile := func(src string) (read int, err error) {
		t.Helper()
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		was := eval.VerdictsRead.Get()
		_, err = compileWith("go", p, "", "a", false, nil)
		return eval.VerdictsRead.Get() - was, err
	}
	fresh := func() { t.Setenv("ORO_CACHE_DIR", t.TempDir()) }
	refused := func(err error, why string) bool { return err != nil && strings.Contains(err.Error(), why) }

	src := func(step, more string) string {
		return `use io
use os
fn step(x ∈ Int) { ` + step + ` }
fn f(x ∈ 0..9, k ∈ 0..3) (r ∈ 0..10) ensure r >= x { if k == 2 { ` + more + `9 } else { step(x) } }
export fn main() { n = len(os.Args()) % 4; io.print_int(f(n, n)) }
`
	}
	const good, past = "x + 1", "x + 2"

	fresh()
	if n, err := compile(src(good, "")); err != nil || n != 0 {
		t.Errorf("the first compile read %d verdicts: %v", n, err)
	}
	if n, err := compile(src(good, "")); err != nil || n == 0 {
		t.Errorf("the second compile read %d verdicts: %v", n, err)
	}
	if _, err := compile(src(past, "")); !refused(err, "does not establish") {
		t.Errorf("what f calls was edited, and f's claim is false: %v", err)
	}
	for _, at := range []string{"first", "second"} {
		if _, err := compile(src(good, "assert x <= 1; ")); !refused(err, "assert") {
			t.Errorf("the %s compile of a body whose assertion is false: %v", at, err)
		}
	}

	fresh()
	eval.PlantVerdictForgotten = true
	compile(src(good, ""))
	if n, _ := compile(src(good, "")); n != 0 {
		t.Errorf("PlantVerdictForgotten: %d are read", n)
	}
	eval.PlantVerdictForgotten = false

	fresh()
	eval.PlantVerdictKeyedByName = true
	compile(src(good, ""))
	if _, err := compile(src(past, "")); refused(err, "does not establish") {
		t.Errorf("PlantVerdictKeyedByName: the claim is proven again, and refused: %v", err)
	}
	eval.PlantVerdictKeyedByName = false

	fresh()
	eval.PlantVerdictUntold, eval.ToldUnderPlants = true, true
	defer func() { eval.PlantVerdictUntold, eval.ToldUnderPlants = false, false }()
	compile(src(good, "")) // kept under the fault, whose compiler is another
	if _, err := compile(src(good, "")); !refused(err, "asked of nobody") {
		t.Errorf("PlantVerdictUntold: %v", err)
	}
}

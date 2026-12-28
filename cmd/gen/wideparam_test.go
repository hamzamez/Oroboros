package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A WINDOWS EXPORT'S INTEGERS ARE C'S (finding 113, ADR 0147 item 4, assessment-2026-12-03 §5 item 1). An entry point of a
// target with no integer of any size at its boundary is called from C, whose integers are int64_t and uint64_t, so a parameter
// whose set (its range met with its `where`'s constant bounds) lies in neither is refused, by that reason, naming the parameter.
// The three programs that met it were refused by the passes' internals ("a lt of [-inf, +inf] …", "the body yields
// Array(Int)", "… is not a table"); a set inside S, inside U, or bounded by its `where` compiles. The fault lets the parameter
// through to the passes, which refuse it as before, without the reason.
func TestAWindowsExportsIntegersAreCs(t *testing.T) {
	dir := t.TempDir()
	gen := func(src, target string) error {
		f := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", f, target, filepath.Join(dir, "o.ll"), "", "../../lib", false, "")
	}
	refused := []struct{ src, param string }{
		{"export fn meet(p ∈ Nat) (Nat) {\n  p / 2^50 + 1\n}\n", "p ∈ Nat"},
		{"export fn meet(p ∈ 0..2^100) (Nat) {\n  p\n}\n", "p ∈ 0..2^100"},
		{"export fn meet(p ∈ 0..2^100, x ∈ 0..2^62) (Nat) {\n  y = p / 2^50\n  v = x * x\n  w = v + y\n  w / 2^62\n}\n", "p ∈ 0..2^100"},
		{"export fn meet(p ∈ -2^63..2^63) (Int) {\n  p / 3\n}\n", "p ∈ -2^63..2^63"},
		{"export fn meet(p ∈ -1..2^64-1) (Int) {\n  p / 3\n}\n", "p ∈ -1..2^64-1"},
		{"export fn meet(t ∈ Array(0..2^100)) (Nat) {\n  len(t)\n}\n", "t ∈ Array(0..2^100)"},
	}
	accepted := []string{
		"export fn meet(p ∈ 0..2^64-1) (0..2^64-1) {\n  p / 3\n}\n",
		"export fn meet(p ∈ Nat) (0..100) where p <= 100 {\n  p\n}\n",
		"export fn meet(p ∈ -2^63..2^63-1) (Int) {\n  p / 3\n}\n",
	}
	for _, target := range []string{"windows", "windows32"} {
		for _, c := range refused {
			err := gen(c.src, target)
			if err == nil || !strings.Contains(err.Error(), "in no integer type of C") || !strings.Contains(err.Error(), c.param) {
				t.Errorf("%s: %q: want the refusal naming %s by its reason, got %v", target, c.src, c.param, err)
			}
		}
		for _, src := range accepted {
			if err := gen(src, target); err != nil {
				t.Errorf("%s: %q: %v", target, src, err)
			}
		}
	}
	// on Go the parameter is the host's integer of any size: no refusal
	if err := gen(refused[1].src, "go"); err != nil {
		t.Errorf("go: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEntryIntegersUnchecked = true
	defer func() { ir.PlantEntryIntegersUnchecked = false }()
	for _, c := range refused[:4] {
		if err := gen(c.src, "windows"); err != nil && strings.Contains(err.Error(), "in no integer type of C") {
			t.Errorf("PlantEntryIntegersUnchecked: %q still refused by its reason, so this test cannot see the fault", c.src)
		}
	}
}

package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF TABLES IS EQUAL ROW BY ROW (eval/call.go, rowsEqual; ADR 0186, the book's finding 319): `==` of two tables of tables an export is given reached the IR's `eq`, a target's
// equality being of a table of words, and IR_P did not verify (W5). Its rows' type is known from the parameter's, at every depth. The Go is called on Go's slices.
func TestATableOfTablesIsEqualRowByRow(t *testing.T) {
	t.Parallel()
	const src = "export fn same(a ∈ Array(Array(0..9)), b ∈ Array(Array(0..9))) (Bool) { a == b }\n" +
		"export fn same3(a ∈ Array(Array(Array(0..9))), b ∈ Array(Array(Array(0..9)))) (Bool) { a == b }\n"
	dir := t.TempDir()
	in := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	gen := func(target, out string, env ...string) error {
		c := exec.Command("go", append(append([]string{"run", "-tags", "tree", "./cmd/oro", "gen", "-root=.", "-name=", "-target=" + target, "-o", out}, map[string][]string{"go": {"-package=gauntlet"}}[target]...), in)...)
		c.Dir = "../.."
		c.Env = append(append(os.Environ(), planted.ReadsBy(t)), env...)
		if b, err := c.CombinedOutput(); err != nil {
			return &genErr{string(b)}
		}
		return nil
	}
	for _, target := range []string{"windows", "browser"} {
		if err := gen(target, filepath.Join(dir, "p."+target)); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	mod := filepath.Join(dir, "m")
	_ = os.MkdirAll(filepath.Join(mod, "gauntlet"), 0o755)
	if err := gen("go", filepath.Join(mod, "gauntlet", "p.go")); err != nil {
		t.Fatalf("go: %v", err)
	}
	_ = os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module m\n\ngo 1.22\n"), 0o644)
	_ = os.WriteFile(filepath.Join(mod, "main.go"), []byte(`package main

import (
	"fmt"
	"m/gauntlet"
)

func main() {
	x := [][]byte{{1, 2}, {3}}
	y := [][]byte{{1, 2}, {3}}
	z := [][]byte{{1, 2}, {4}}
	w := [][]byte{{1, 2}}
	b := func(v bool) int { if v { return 1 }; return 0 }
	fmt.Print(b(gauntlet.GenSame(x, y)), b(gauntlet.GenSame(x, z)), b(gauntlet.GenSame(x, w)))
	fmt.Print(b(gauntlet.GenSame3([][][]byte{x, z}, [][][]byte{y, z})), b(gauntlet.GenSame3([][][]byte{x, z}, [][][]byte{y, y})))
}
`), 0o644)
	c := exec.Command("go", "run", ".")
	c.Dir = mod
	out, err := c.CombinedOutput()
	if got := strings.ReplaceAll(strings.TrimSpace(string(out)), " ", ""); err != nil || got != "10010" {
		t.Errorf("on Go: %v, %q, want 10010", err, got)
	}
	err = gen("go", filepath.Join(dir, "planted.go"), "ORO_PLANTS=eval.PlantRowsEqualAsWords") // gen reads its faults from its environment (core.PlantsFromEnv)
	if err == nil || !strings.Contains(err.Error(), "but a number is required here") {
		t.Errorf("with rows equal as words, want a table refused where a word is taken, got %v", err)
	}
}

type genErr struct{ out string }

func (e *genErr) Error() string { return e.out }

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// fitProgram claims f's result in 0..2^200, whose one set by bit length (ADR
// 0029) is [0, 2^201); f(xs[i]) = 2^201 − 5 + xs[i] is inside it for 3 and
// outside for 7. Under the old rule, the claim checked at run time
// (ir.PlantClaimAtRunTime), the claim is a fit; the argument is read from a
// table, so nothing folds, and every set of the program is bounded, so the
// one set is finite (a print's `Int` would make it ℤ).
func fitProgram(i int) string {
	return fmt.Sprintf("fn f(n ∈ 0..10) (0..2^200) { 2^201 - 5 + n }\n\n"+
		"export fn main() (0..2^200) {\n    xs = array { 3, 7 }\n    f(xs[%d])\n}\n", i)
}

// runFit builds src for target and runs it, saying whether it stopped.
func runFit(t *testing.T, src, target string) (stopped bool, err error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art := filepath.Join(dir, map[string]string{"go": "p.exe", "js": "p.mjs", "java": "classes"}[target])
	if err := run("../../targets", path, target, art, "../../lib", false, false, ""); err != nil {
		return false, err
	}
	switch target {
	case "js":
		return program("node", art).Run() != nil, nil
	case "java":
		return program("java", "-cp", art, "Main").Run() != nil, nil
	}
	return program(art).Run() != nil, nil
}

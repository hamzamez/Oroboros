package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"oroboros/ir"
)

// A STATEMENT'S VALUE IS ITS ARGUMENT (ir.md), so the rung holds both in one row (finding 241). A `main` whose last statement
// prints a value of ℤ returns that value; the rung gave the statement's value a row of its own, the word, and the JVM's printer
// returned a BigInteger from a `long` function, which javac refused. The claim is that the program builds, so javac judges it.
func TestAStatementsValueIsItsArgumentsRow(t *testing.T) {
	javac, err := exec.LookPath("javac")
	if err != nil {
		t.Skip("no javac")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(src, []byte("use java/System as sys\n\nfn sq(n ∈ Nat) (Nat) { n * n }\n\n"+
		"export fn main() {\n    sys.out_println(sq(1099511627776) / 1099511627776)\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	builds := func() error {
		out := filepath.Join(dir, "Main.java")
		if err := run("../../targets", src, "java", out, "Main", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(javac, "-encoding", "UTF-8", "-d", filepath.Join(dir, "classes"), out)
		b, err := c.CombinedOutput()
		if err != nil {
			t.Logf("%s", b)
		}
		return err
	}
	ir.PlantStmtValueApart = true
	planted := builds()
	ir.PlantStmtValueApart = false
	if planted == nil {
		t.Fatal("PlantStmtValueApart: the program builds, so this test cannot see the fault")
	}
	if err := builds(); err != nil {
		t.Errorf("a main printing a value of ℤ last does not build on the JVM: %v", err)
	}
}

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/ir"
	"oroboros/ir/java"
)

// THE JVM BY THE THEORY, ITS PRINTER'S LAWS GO'S (ir/java/laws.go, jvmlaws-2026-12-03). The double word on the JVM is the
// theory's, as on Go, and the printer writes it by the Go printer's laws: a closed value is its literal (2⁶⁴ − 1 was its Horner
// spine, computed at run time), an operation with its identity element its other operand (the low digit's read-back by all
// ones), a copy a rename. C2 inlines by bytecode size, and each of those spent it. Each fault puts its form back, and the
// printer's own double word comes back with its Knuth division where the theory is not taken.
func TestTheJVMPrintersLawsAreGos(t *testing.T) {
	gen := func() string {
		out := filepath.Join(t.TempDir(), "Gen.java")
		if err := run("../../targets", filepath.Join("..", "..", "gauntlet", "differential", "cases", "double-word.oro"), "java", out, "dw", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	text := gen()
	if strings.Contains(text, "oroDivlu(") {
		t.Errorf("the JVM's quotients by a constant are Knuth's still, not the theory's reciprocal")
	}
	for _, c := range []struct {
		name string
		on   *bool
		form string
	}{
		{"PlantJavaNoFold", &java.PlantJavaNoFold, "1000000000000000L"},
		{"PlantJavaNoIdentity", &java.PlantJavaNoIdentity, "& (-1))"},
		{"PlantCopyBound", &java.PlantCopyBound, "sl = "},
		{"PlantJavaByPrinter", &ir.PlantJavaByPrinter, "oroDivlu("},
	} {
		if strings.Contains(text, c.form) {
			t.Errorf("the JVM printer prints %q, which %s puts back", c.form, c.name)
		}
		*c.on = true
		got := gen()
		*c.on = false
		if !strings.Contains(got, c.form) {
			t.Errorf("%s: %q is not printed, so this test cannot see the fault", c.name, c.form)
		}
	}
}

package main

import (
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A STATEMENT'S VALUE IS ITS ARGUMENT (ir.md, finding 241), so the rung holds both in one row. A definition whose result is
// `out_println(sq(n))`, a value of ℤ, answers that value, and its caller divides it: in one row it is ℤ, and the program
// compiles. Planted: ir.PlantStmtValueApart gives the statement's value a row of its own, the word, and the caller's
// division is refused as unproven inside the word (owedsweep-2026-12-10: TestAStatementsValueIsItsArgumentsRow's main
// answers (), so it no longer saw the rule).
func TestAStatementsValueInZIsItsArgumentsRow(t *testing.T) {
	const src = "use java/System as sys\n\nfn sq(n ∈ Nat) (Nat) { n * n }\n\nfn show(n ∈ 1..2^41) (Nat) { sys.out_println(sq(n)) }\n\n" +
		"export fn main(k ∈ 1..2) {\n    x = show(1099511627776 * k)\n    sys.out_println(x / 1099511627776)\n}\n"
	if _, err := surfaceGen(t, "java", map[string]string{"p.oro": src}); err != nil {
		t.Fatalf("a statement's value in ℤ, divided by its caller: want it compiled, got %v", err)
	}
	ir.PlantStmtValueApart = true
	_, err := surfaceGen(t, "java", map[string]string{"p.oro": src})
	ir.PlantStmtValueApart = false
	if err == nil {
		t.Errorf("ir.PlantStmtValueApart: still compiled, so this test cannot see the statement's value in its argument's row")
	}
}

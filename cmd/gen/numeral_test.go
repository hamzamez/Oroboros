package main

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN EXPORT'S NUMERAL IS A NUMERAL'S TABLE (the harness, plan item 7). On
// windows a natural held exactly is K(ℕ*), and examples/big's fib returns
// one. Its result was declared `array int` while every instance it calls has
// a numeral's table, so Theorem D′'s class held two fixed representations and
// W5 refused a sound program: none of the windows files the emission step
// compared held K(ℕ*)'s text. Declared a numeral and proven by its stores,
// fib emits, `nat.add` and its full adder in the file. THE PLANTED FAULT
// declares the result `array int` again: W5's refusal comes back.
func TestAnExportsNumeralIsANumeralsTable(t *testing.T) {
	src, err := os.ReadFile("../../examples/big/fib.oro")
	if err != nil {
		t.Fatal(err)
	}
	code, err := surfaceGen(t, "windows", map[string]string{"p.oro": string(src)})
	if err != nil {
		t.Fatalf("fib on windows: %v", err)
	}
	// fib's loop hands its dead numeral to add's token variant (ADR 0125)
	for _, want := range []string{`ptr @"nat.add~tok"(`, "@llvm.x86.addcarry.64"} {
		if !strings.Contains(code, want) {
			t.Errorf("fib's file holds no %q: K(ℕ*)'s text is not in it", want)
		}
	}
	ir.PlantNumeralResultInt = true
	defer func() { ir.PlantNumeralResultInt = false }()
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": string(src)}); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("with the result declared array int: %v; want W5's refusal", err)
	}
}

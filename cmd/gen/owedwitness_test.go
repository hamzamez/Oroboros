package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/ir"
)

// WITNESSES FOR FAULTS WHOSE TESTS WERE LOST (owedsweep-2026-12-10): each program is accepted, and refused under its fault.

// A TRY WITH SEVERAL BINDS IS NESTED IN ORDER (ADR 0057): `try p = e, q = f { b }` is `try p = e { try q = f { b } }`, so f
// may read what p binds. Planted: core.PlantTryCommaReversed nests them last-first, and f meets a before it is bound.
func TestTryWithSeveralBindsIsNested(t *testing.T) {
	const src = "use io\nuse result\n\nfn half(n ∈ 0..100) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }\n\n" +
		"fn quarter(n ∈ 0..100) {\n    try result.'ok(a) = half(n), result.'ok(b) = half(a) {\n        result.'ok(b)\n    }\n}\n\n" +
		"export fn main(n ∈ 0..100) {\n    case quarter(n) {\n        result.'ok(q) -> io.print_int(q)\n        result.'err(e) -> io.print_int(0 - e)\n    }\n}\n"
	if _, err := onGo(t, src); err != nil {
		t.Fatal(err)
	}
	core.PlantTryCommaReversed = true
	_, err := onGo(t, src)
	core.PlantTryCommaReversed = false
	if !says(err, "a is not bound") {
		t.Errorf("core.PlantTryCommaReversed: want the second bind to meet a unbound, got %v", err)
	}
}

// WHAT FOLLOWS A STATEMENT THAT NEVER COMPLETES IS UNREACHABLE, ⊥ the join of no exits (the book's finding 128). Staging drops
// what follows a call into ∅, and W3 a loop with no exit; a loop whose one exit its facts make infeasible, `else -> i` with
// i >= 0 throughout, is known never to yield by the intervals alone. Planted: ir.PlantNeverIsTop gives its result ⊤, and
// k · 10¹² leaves the word: held in ℤ on Go (math/big), refused on windows.
func TestALoopWhoseExitsAreInfeasibleNeverYields(t *testing.T) {
	const src = "use io\n\nexport fn main(n ∈ 0..9) {\n    k = loop i = n {\n        i >= 0 && i < 1000 -> again(i + 1)\n" +
		"        i >= 1000 -> abandon(\"past\")\n        else -> i\n    }\n    io.print_int(k * 1000000000000)\n}\n"
	code, err := onGo(t, src)
	if err != nil || strings.Contains(code, "math/big") {
		t.Fatalf("the product after a loop that never yields should be in the word: %v\n%s", err, code)
	}
	ir.PlantNeverIsTop, ir.PlantFitUnasked = true, true
	code, err = onGo(t, src)
	ir.PlantNeverIsTop, ir.PlantFitUnasked = false, false
	if err == nil && !strings.Contains(code, "math/big") {
		t.Error("ir.PlantNeverIsTop: the product is still in the word, so this test cannot see the rule")
	}
}

// AN ARROW'S CODOMAIN IS A CLAIM, EVERY END PAST THE WORD INCLUDED (ADR 0178, 0179): `g ∈ fn(x ∈ 0..9) (0..2^80) pure` owes
// ∀ x ∈ 0..9 : g(x) <= 2⁸⁰ at the call, and a λ answering 5·2⁷⁸ at 5 breaks it. Planted: core.PlantResultEndsDropped reads the
// range as a premise, its end past int64 dropped, and the call is accepted. (A result's set was read by the same function until
// the evaluator alone decided it, owedsweep-2026-12-10.)
func TestAnArrowsCodomainPastTheWordIsOwed(t *testing.T) {
	const src = "use io\n\nfn apply(g ∈ fn(x ∈ 0..9) (0..2^80) pure, n ∈ 0..9) (Int) { g(n) }\n\n" +
		"export fn main(n ∈ 0..9) {\n    io.print_line(decimal(apply(fn(x) { x * 2^78 }, n)))\n}\n"
	if _, err := onGo(t, src); !says(err, "apply requires g(5) <= 1208925819614629174706176, which is false") {
		t.Fatalf("a λ past its arrow's codomain: want it refused, got %v", err)
	}
	core.PlantResultEndsDropped = true
	_, err := onGo(t, src)
	core.PlantResultEndsDropped = false
	if err != nil {
		t.Errorf("core.PlantResultEndsDropped: still refused, so this test cannot see the end past the word: %v", err)
	}
}

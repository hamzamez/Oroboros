package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A TWIN IN ANOTHER ARM IS PROVEN BY ITSELF (ir/prove.go, computedBefore; golibtar-2026-12-12). Two tables of one term are one value, and the
// prover reads both through one of them. It was the first made, wherever that was: the same table given to a host in two arms of two `if`s had its
// second claim refused, what is known of the first being known in the other arm alone. A table computed on the way still stands for its twin.
func TestATwinInAnotherArmIsProven(t *testing.T) {
	const rule = "array { (7 * j + 3) % 251 : j ∈ 0..999 }"
	const head = "use go/bytes\nexport fn f(g ∈ Array(0..255), p ∈ Bool, q ∈ Bool) (Bool) {\n"
	arm := func(c string) string { return "if " + c + " { bytes.Equal(g, " + rule + ") } else { false }" }
	const want = "argument 2 of `go/bytes`.Equal is in Array(0..255), which is not proven here"
	gen := func(body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": head + body + "\n}\n"})
		return err
	}
	siblings := "    a = " + arm("p") + "\n    b = " + arm("q") + "\n    a && b"
	if err := gen(siblings); err != nil {
		t.Errorf("one table in two arms: %v", err)
	}
	if err := gen("    if p { bytes.Equal(g, " + rule + ") } else { bytes.Equal(g, " + rule + ") }"); err != nil {
		t.Errorf("one table in the two arms of one `if`: %v", err)
	}
	// the twin computed on the way: what is asserted of one's element is the other's
	if err := gen("    u = alloc(" + rule + ")\n    v = alloc(" + rule + ")\n    assert u[5] == v[5]\n    len(u) == len(v)"); err != nil {
		t.Errorf("two tables of one term, one after the other: %v", err)
	}
	// and a false claim is refused in either arm
	if err := gen(strings.Replace(siblings, "% 251 : j ∈ 0..999 }) } else { false }\n    a", "% 257 : j ∈ 0..999 }) } else { false }\n    a", 1)); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a table that leaves the bytes: want it refused, got %v", err)
	}
	const choice = "array { loop q = 0, s = j % 100 { q >= 3 -> s; else -> again(q + 1, (s * 7 + q) % 251) } : j ∈ 0..999 }"
	if err := gen(strings.ReplaceAll(siblings, rule, choice)); err != nil {
		t.Errorf("one table with a loop in its rule, in two arms: %v", err)
	}
	ir.PlantTwinOfAnotherArm = true
	defer func() { ir.PlantTwinOfAnotherArm = false }()
	// (by a rule with a loop in it: one with a remainder or a choice is known at every index by itself, stablesort-2026-12-13, rules-2026-12-13)
	chosen := strings.ReplaceAll(siblings, rule, choice)
	if err := gen(chosen); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("with the first twin standing for both, want the second arm's claim refused, got %v", err)
	}
}

// A HOST'S FUNCTION IN A CLAIM HAS ITS SET (ir/prove.go, codomain; golibtar-2026-12-12): its symbol's value is in the set it is declared into,
// as a call's is, and no tighter one.
func TestAHostsFunctionInAClaimHasItsSet(t *testing.T) {
	gen := func(claim string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": "use go/strings\nexport fn f(s ∈ String) (Int) {\n    assert " + claim + "\n    1\n}\n"})
		return err
	}
	const set = `strings.Index(s, "a") >= -1`
	if err := gen(set); err != nil {
		t.Errorf("the declared set: %v", err)
	}
	if err := gen(`strings.Index(s, "a") >= 0`); err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("more than the declared set: want it refused, got %v", err)
	}
	ir.PlantSymbolNoCodomain = true
	defer func() { ir.PlantSymbolNoCodomain = false }()
	if err := gen(set); err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("with the symbol's set unread, want the assertion refused, got %v", err)
	}
}

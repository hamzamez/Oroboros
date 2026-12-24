package core

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// TREE USAGE ON THE SHAPES RELEVANCE TURNS ON (abstract.md §8.1). Each case is
// a definition's body and whether its parameter r is used on every path that
// ends normally. The corpus agreement test holds the tree to the reducer on
// definitions' parameters, which are bound outside every loop in their body;
// these reach what that cannot: a value bound inside an iteration, the arms of
// `try` and `expect`, a pattern that shadows, a hand-off to `_`.
func TestTreeUsageOnTheShapesRelevanceTurnsOn(t *testing.T) {
	for _, c := range []struct {
		body string
		used bool
	}{
		{`r`, true},
		{`0`, false},
		{`if c { r } else { r }`, true},
		{`if c { r } else { 0 }`, false},
		{`if r { 1 } else { 2 }`, true},
		{`if c { abandon("x") } else { r }`, true},
		{`{ abandon("x"); 0 }`, true},
		{`{ x = r; f(x) }`, true},
		{`{ x = r; 0 }`, false},
		{`{ r; 0 }`, true},
		{`{ _ = r; 0 }`, false},
		{`{ (a, b) = r; a }`, true},
		{`drop(r)`, false},
		{`keep(r)`, true},
		{`drop(keep(r))`, true},
		{`case c { ok(r) -> r; err(e) -> 0 }`, false},
		{`case c { ok(r) -> r; err(e) -> r }`, false}, // the first arm's r is the payload
		{`case r { ok(v) -> v; err(e) -> e }`, true},
		{`{ try ok(v) = g(c) { r } }`, false},
		{`{ try ok(v) = r { v } }`, true},
		{`{ expect ok(v) = g(c) else "why"; r }`, true},
		{`c && r`, false},
		{`r || c`, true},
		{`case { c -> r; else -> r }`, true},
		{`case { c -> r; else -> 0 }`, false},
		// bound outside a loop: the jump goes round, and the exits decide
		{`loop i = 0 { i >= 3 -> r; else -> again(i + 1) }`, true},
		{`loop i = 0 { i >= 3 -> 0; else -> again(i + 1) }`, false},
		{`loop i = r { i >= 3 -> 0; else -> again(i + 1) }`, true},
		{`loop r = 0 { r >= 3 -> 0; else -> again(r + 1) }`, false},
		{`loop s = c { s == 0 -> r; else -> again(1) }`, true}, // the only arm that ends uses r
		{`loop s = c { s == 0 -> r; else -> 7 }`, false},
		{`{ var b := array { 0 : _ ∈ 0..r-1 }; f(b) }`, true},
		// one that names itself (ADR 0289): what its other paths do
		{`if c { r } else { h(r, c) }`, true},
		{`if c { 7 } else { h(r, c) }`, false},
		{`if c { keep(r) } else { again2(r, c) }`, true},
		{`h(r, c)`, true}, // which ends on no path
	} {
		src := "fn drop(x) { 0 }\nfn keep(x) { x }\nfn again2(x, c) { h(x, c) }\nfn h(r, c) { " + c.body + " }"
		decls, err := ReadProgram(src, "", ".", ".")
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		defs := map[string]*Lam{}
		for _, d := range decls {
			if d, ok := d.(*DefDecl); ok {
				defs[d.Name] = d.Value.(*Lam)
			}
		}
		u := &UsageEnv{Defs: defs}
		if got := u.ParamUsage("h", 0).Relevant(); got != c.used {
			t.Errorf("%s: r used on every path %v, want %v (%+v)", c.body, got, c.used, u.ParamUsage("h", 0))
		}
	}
	// A value bound inside an iteration ends at the jump: dropping it there is
	// dropping it (abstract2-2026-10-11).
	inner := func(clause string) Usage {
		decls, err := ReadProgram("fn h(n) { loop i = n { i >= 3 -> 0; else -> "+clause+" } }", "", ".", ".")
		if err != nil {
			t.Fatal(err)
		}
		loop := decls[0].(*DefDecl).Value.(*Lam).Body.(*Loop)
		return (&UsageEnv{}).Of("r", loop.Arms[1].Body.(*TLet).Body, false)
	}
	if inner(`{ r = w(i); again(i + 1) }`).Relevant() {
		t.Error("a value bound in an iteration and dropped at the jump counted as used")
	}
	if !inner(`{ r = w(i); again(r + 1) }`).Relevant() {
		t.Error("a value bound in an iteration and passed to the jump counted as unused")
	}
}

// A TAG IS NO DEFINITION'S CALL (usage.go's apply): `'keep(r)` constructs, and is strict in r, whatever the definition `keep` does
// with its parameter; and a definition whose body applies the tag of its own spelling is walked once. Read as the definition, h's r
// took drop's usage, unused, and call's parameter asked for itself without end. PlantTagReadAsDefinition reads it so.
func TestATagIsNoDefinitionsCall(t *testing.T) {
	usage := func(src, def string) Usage {
		decls, err := ReadProgram(src, "", ".", ".")
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		defs := map[string]*Lam{}
		for _, d := range decls {
			if d, ok := d.(*DefDecl); ok {
				defs[d.Name] = d.Value.(*Lam)
			}
		}
		return (&UsageEnv{Defs: defs}).ParamUsage(def, 0)
	}
	const shadow = "set S = 'drop(Int) ∪ 'no\nfn drop(x) { 0 }\nfn h(r) { 'drop(r) }"
	if !usage(shadow, "h").Relevant() {
		t.Error("'drop(r) constructs a value of r: want r used, not the definition drop's usage")
	}
	const self = "set S = 'call(Int) ∪ 'no\nfn call(r) { 'call(r) }"
	if !usage(self, "call").Relevant() {
		t.Error("call's body constructs 'call(r): want r used")
	}
	if !planted.Due(t) {
		return
	}
	PlantTagReadAsDefinition = true
	defer func() { PlantTagReadAsDefinition = false }()
	if usage(shadow, "h").Relevant() {
		t.Error("with a tag read as the definition of its spelling, r should take drop's usage, unused, so the witness can fail")
	}
}

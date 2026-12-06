package main

import (
	"testing"

	"oroboros/core"
)

// A CLAIM IS READ MODULO ITS FOLDING, AND A RULE AT A HOST'S ARGUMENT IS ITS
// EXTENSION (the words audit's second pass, item 5; ADR 0115 extended).
//
// A literal handed to a definition whose `where` claims its elements, and on to
// a host: β puts the literal where the parameter stood and δ folds len(a) − 1
// to 10, so the claim reaches the recognizer as ∀ k ∈ 0..10 : φ. It is the same
// formula, the literal having eleven entries, and the λ's x is bounded by it:
// 2 3 0 with no `alloc`, where the literal lost its elements' set before.
//
// A rule handed to a host, `forEach(array { k * k : k ∈ 0..9 }, …)`: the host's
// parameter fixes the representation as an export's result does, so the rule's
// only meaning there is its extension: 285, the squares' sum.
//
// THE PLANTED FAULT: the claim read only unfolded, and the literal's histogram
// is refused (*0 <= x does not follow*).
func TestARuleAtAHostsArgumentIsItsExtension(t *testing.T) {
	const hist = "use io\nuse js/Array\n\n" +
		"fn histogram(t ∈ Array(Int)) where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15 {\n" +
		"    var h := array { 0 : _ ∈ 0..15 }\n    Array.forEach(t, fn(x) { h[x] := h[x] + 1 })\n    h\n}\n\n" +
		"export fn main() {\n    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })\n" +
		"    io.print_int(h[1])\n    io.print_int(h[5])\n    io.print_int(h[7])\n}\n"
	const rule = "use io\nuse js/Array\n\nexport fn main() {\n    var s := 0\n" +
		"    Array.forEach(array { k * k : k ∈ 0..9 }, fn(x) { s := s + x })\n    io.print_int(s)\n}\n"
	for _, c := range []struct{ src, want string }{{hist, "2 3 0"}, {rule, "285"}} {
		if out, err := runOn(t, c.src, "js"); err != nil || out != c.want {
			t.Errorf("%q: %q, %v; want %s", c.src[:40], out, err, c.want)
		}
	}
	for _, f := range []struct {
		name string
		on   *bool
		src  string
		says string
	}{
		{"the claim read only unfolded", &core.PlantElementsUnfolded, hist, "0 <= x does not follow"},
		// the rule left at the host's argument (emit.PlantRuleAtHostArg) was the old compiler's: the evaluator's reify of a
		// rule is its extension (eval's lift), with no other value to leave there (reducerdel-2026-12-06 §4b)
	} {
		*f.on = true
		_, err := buildAndRunNoExec(t, f.src, "js")
		*f.on = false
		// the old compiler refused with f.says; the evaluator, under these faults of the front end it shares, prints a
		// program node rejects: the fault seen either way (5(e1))
		if err == nil {
			t.Errorf("%s: want the build to fail (the old compiler said %q), got %v", f.name, f.says, err)
		}
	}
}

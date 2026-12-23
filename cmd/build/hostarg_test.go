package build

import (
	"testing"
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
// The fold is staging's, len(a) of a literal a static value evaluated before
// the claim is read. What bounds the λ's x is a decision, x ∈ elems(a) assumed
// as ∃ j : x = a(j) and the `where`'s ∀ instantiated at a(j): its fault is
// eval.PlantElemsUnassumed, witnessed in eval/callback_test.go. The old
// reducer's here, core.PlantElementsUnfolded, was read by nothing since its
// deletion (witnesses-2026-12-10).
func TestARuleAtAHostsArgumentIsItsExtension(t *testing.T) {
	t.Parallel()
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
}

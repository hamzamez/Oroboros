package main

import (
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN INSERT ADDS AT MOST ONE KEY: dom(m[k ↦ v]) = dom(m) ∪ {k}, so len(m) <= len(m′) <= len(m) + 1 (maps.md §6), stated once,
// by the prover's rule for the IR's insert (ir/prove.go). The target's `insert` stated it too until readers-2026-12-10, and
// with that copy's fault on nothing changed: two statements of one law, one decided. One insert's map has at most one key,
// and a loop's invariant len(m) <= i is kept by each insert. Planted: ir.PlantInsertUnbounded drops the upper end, and both
// are refused.
func TestAnInsertAddsAtMostOneKey(t *testing.T) {
	const one = "use io\n\nexport fn main(k ∈ 0..9) {\n    var m := map(4)\n    m[k] := 1\n    assert len(m) <= 1\n    io.print_int(len(m))\n}\n"
	const loop = "use io\n\nexport fn main(n ∈ 0..100) {\n    var m := map(128)\n    loop i = 0 invariant len(m) <= i {\n" +
		"        i >= n -> ()\n        else -> { m[i * 3] := i; again(i + 1) }\n    }\n    assert len(m) <= n\n    io.print_int(len(m))\n}\n"
	for _, c := range []struct{ name, src, says string }{
		{"one insert", one, "an `assert` does not follow at its point: len(m) <= 1"},
		{"a loop of them", loop, "it is not kept by every `again`, len(m) <= i"},
	} {
		if _, err := onGo(t, c.src); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		ir.PlantInsertUnbounded = true
		_, err := onGo(t, c.src)
		ir.PlantInsertUnbounded = false
		if !says(err, c.says) {
			t.Errorf("ir.PlantInsertUnbounded, %s: want it refused, %q; got %v", c.name, c.says, err)
		}
	}
}

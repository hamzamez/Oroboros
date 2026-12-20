package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A ROUND MAKES NO INTEGER (ir/bigpool.go, ADR 0238): what it computes on the way is written into objects that go round with the loop. That each is written only when nothing reads it is cmd/build's
// TestALoopsIntegersGoRound, on random programs run.
func TestARoundMakesNoInteger(t *testing.T) {
	const src = "export fn f(n ∈ 0..50) (Int) { loop i = 0, q = 1, r = 0, t = 1 { i >= n -> q + r + t; else -> { e = 4 * q + r - t; again(i + 1, q * 3 + r, e * e, t * 2 + e) } } }"
	made := func() int {
		out, err := genGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		i := strings.Index(out, "for ")
		if i < 0 {
			t.Fatalf("no loop:\n%s", out)
		}
		return strings.Count(out[i:], "new(big.Int)")
	}
	with := made()
	ir.PlantNoPool = true
	without := made()
	ir.PlantNoPool = false
	if with > 1 || without < 4 { // the answer's own sum is after the loop
		t.Errorf("want a round that makes no integer, and several without its objects going round: %d and %d", with, without)
	}
}

package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"testing"
)

// A COPY BUYS ITS SOURCE (contract.go's worthIt; leakjoin-2026-12-16). x6 = if (k + i) < i { b2 } else { x5 }, with b2 a loop's
// variable that the loop's next round also takes: b2 is given twice on a path, so no one owns it unless the join takes a copy.
// Weighed by the join's class alone, a class of copies, the copy bought nothing and was not made, and every value of b2 was lost,
// its first one even where the loop never runs (TestTheStorageOfALoopsIntegers' seed 696650123371). Weighed by what it makes owned,
// the source's class with the join's, it is made, and the run with storage gives every cell back. THE PLANTED FAULT weighs by the
// join's class alone again, and a cell is lost.
func TestACopyBuysItsSource(t *testing.T) {
	const src = "fn g(n ∈ 0..12, k ∈ 1..9) (Int) {\n" +
		"    last = loop i = 0, b2 = 3 {\n" +
		"        i >= n -> b2\n" +
		"        else -> {\n" +
		"            x5 = b2 + 16\n" +
		"            x6 = if (k + i) < i { b2 } else { x5 }\n" +
		"            if x5 % 2 == 0 { again(i + 1, b2) } else { again(i + 1, x6 % 10^300) }\n" +
		"        }\n" +
		"    }\n" +
		"    last\n" +
		"}\n" +
		"export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }\n"
	at := [][2]int64{{0, 3}, {1, 1}, {2, 9}, {5, 2}}
	var points [][]cval
	for _, p := range at {
		points = append(points, ints(p[0], p[1]))
	}
	// b2 is odd and b2 + 16 is, so every round takes the second arm: b2 = 3 + 16n
	want := []string{"3", "19", "35", "83"}
	run := func() ownedRuns {
		o, err := ownedOf(t, program(t, src), points, func(k int) string { return want[k] })
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	if o := run(); len(o.leaks) > 0 || len(o.faults) > 0 || len(o.wrong) > 0 || o.runs == 0 {
		t.Errorf("want every cell given back once, and the answers: leaks %v, faults %v, wrong %v, %d runs", o.leaks, o.faults, o.wrong, o.runs)
	}
	if !planted.Due(t) {
		return
	}
	PlantCopyWeighedByItsJoin = true
	o := run()
	PlantCopyWeighedByItsJoin = false
	if len(o.leaks) == 0 {
		t.Error("with a join's copy weighed by the join alone: want b2's cells lost, the test sees nothing")
	}
}

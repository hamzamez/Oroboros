package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"math/big"
	"testing"
)

// A RUN WITH STORAGE REACHES ITS HOST'S CALLS (heaprun_test.go's model; hostcalls-2026-12-17): a C host function is
// nondeterministic within its declared set, so a run that takes any element of it is one the program can make, and each table
// the call is given is read there, alive or a fault. A program that prints a number of any size each turn then runs to its end,
// every text it renders given back. Unmodelled, the run ends at its first print. THE PLANTED FAULT releases no text made at
// run time (PlantStringEscapes), and the run, reaching its end, finds them lost.
func TestARunWithStorageReachesItsHostsCalls(t *testing.T) {
	const src = "use io\n\n" +
		"export fn f(n ∈ 1..30) (0..999999) {\n" +
		"    x = loop i = 0, x = 1 {\n" +
		"        i >= n -> x\n" +
		"        else -> { ignore(io.print_line(decimal(x))); again(i + 1, x * 1000003 + i) }\n" +
		"    }\n" +
		"    x mod 1000000\n" +
		"}\n"
	ns := []int64{1, 4, 17, 30}
	var points [][]cval
	for _, n := range ns {
		points = append(points, ints(n))
	}
	want := func(k int) string {
		x := big.NewInt(1)
		for i := int64(0); i < ns[k]; i++ {
			x.Mul(x, big.NewInt(1000003)).Add(x, big.NewInt(i))
		}
		return x.Mod(x, big.NewInt(1000000)).String()
	}
	p := program(t, src)
	o, err := ownedOf(t, p, points, want)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.leaks) > 0 || len(o.faults) > 0 || len(o.wrong) > 0 || o.runs != len(ns) {
		t.Errorf("want every run to its end through its prints, every cell given back: leaks %v, faults %v, wrong %v, %d runs of %d, ended %v",
			o.leaks, o.faults, o.wrong, o.runs, len(ns), o.ended)
	}
	hostCallsUnmodelled = true
	o, err = ownedOf(t, p, points, want)
	hostCallsUnmodelled = false
	if err != nil || o.runs != 0 {
		t.Errorf("with the host's calls unmodelled: want every run ended at its first print, %d ran to the end (%v)", o.runs, err)
	}
	if !planted.Due(t) {
		return
	}
	PlantStringEscapes = true
	o, err = ownedOf(t, p, points, want)
	PlantStringEscapes = false
	if err != nil || len(o.leaks) == 0 {
		t.Errorf("with no text released: want the rendered texts lost, the test sees nothing: %v, %v", err, o.ended)
	}
}

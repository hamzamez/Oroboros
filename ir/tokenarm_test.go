package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"testing"
)

// A TOKEN IS TAKEN WHERE ITS ARM IS WRITTEN (reuse.go; tokenarm-2026-12-16). This loop, found by TestTheStorageOfALoopsIntegers
// at seed 597402347302 and reduced, lost a `nat.sqr`'s cell at (2, 9): the allocation of a continuing arm with no release of its
// own was rewritten through a pointer the arm's own null token's append had moved, so it took no token, and the token R1d passed
// into the next round was neither taken nor given back. W12, which reads the text, saw nothing meant. Taken again where it is
// rewritten, every cell is given back. THE PLANTED FAULT rewrites through the old pointer, and a cell is lost.
func TestATokenIsTakenWhereItsArmIsWritten(t *testing.T) {
	const src = "fn g(n ∈ 0..12, k ∈ 1..9) (Int) {\n" +
		"    loop i = 0, b1 = k * 10^30, b2 = 2, b3 = 3 {\n" +
		"        i >= n -> ((b3 / (b1 * b1 + 1)) + (i - 1))\n" +
		"        else -> {\n" +
		"            if ((b1 + k)) % 2 == 0 {\n" +
		"                x4 = (i * (b2 * i))\n" +
		"                again(i + 1, b1, ((i + (i + b3)) % 10^300), ((b3 / (x4 * x4 + 1)) % 10^300))\n" +
		"            } else {\n" +
		"                x5 = loop j7 = 0, y6 = (b1 * b3) { j7 >= 3 -> y6; else -> again(j7 + 1, (b2 % 10^300)) }\n" +
		"                if (i) % 2 == 0 {\n" +
		"                    x8 = 0\n" +
		"                    x11 = if (b2 % (x8 * x8 + 3)) < (b2 * x8) { b2 } else { (b3 / (6 * 6 + 1)) }\n" +
		"                    x12 = (x11 * (x5 / (b1 * b1 + 1)))\n" +
		"                    again(i + 1, (((b2 + i) / ((x12 * x12) * (x12 * x12) + 1)) % 10^300), b2, b3)\n" +
		"                } else {\n" +
		"                    again(i + 1, (((1 + 5) + (b3 - i)) % 10^300), (((b1 + i) + b2) % 10^300), i)\n" +
		"                }\n" +
		"            }\n" +
		"        }\n" +
		"    }\n" +
		"}\n" +
		"export fn f(n ∈ 0..12, k ∈ 1..9) (0..999999) { g(n, k) mod 1000000 }\n"
	at := [][2]int64{{0, 3}, {1, 1}, {2, 9}, {5, 2}, {12, 4}}
	var points [][]cval
	for _, p := range at {
		points = append(points, ints(p[0], p[1]))
	}
	run := func() ownedRuns {
		o, err := ownedOf(t, program(t, src), points, nil)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	if o := run(); len(o.leaks) > 0 || len(o.faults) > 0 || o.runs == 0 {
		t.Errorf("want every cell given back once: leaks %v, faults %v, %d runs", o.leaks, o.faults, o.runs)
	}
	if !planted.Due(t) {
		return
	}
	// the loop shows it where its square takes no token, as no operation with more than one allocation did before ADR 0255; since, hundreds of random loops show it nowhere
	PlantTokenOneAllocation = true
	PlantTokenTakenBeforeAppend = true
	o := run()
	PlantTokenTakenBeforeAppend = false
	PlantTokenOneAllocation = false
	if len(o.leaks) == 0 {
		t.Error("with the allocation rewritten through the pointer taken before the appends: want a cell lost, the test sees nothing")
	}
}

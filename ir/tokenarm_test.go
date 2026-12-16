package ir

import "testing"

// A TOKEN AT A TERMINAL ARM ALONE (reuse.go; tokentree-2026-12-16, reversed). Handed to an allocation at any node of a round's
// terminator tree, R1d's back-edge token was linear by W12, and this loop, found by TestTheStorageOfALoopsIntegers at seed
// 597402347302 and reduced, still lost a cell of a `nat.sqr` at (2, 9). A token reaching only the arm it is consumed in gives
// every cell back; the program stays here so that a rule that reaches further meets it first.
func TestATokenAtATerminalArmAlone(t *testing.T) {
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
	o, err := ownedOf(t, program(t, src), points, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.leaks) > 0 || len(o.faults) > 0 || o.runs == 0 {
		t.Errorf("want every cell given back once: leaks %v, faults %v, %d runs", o.leaks, o.faults, o.runs)
	}
}

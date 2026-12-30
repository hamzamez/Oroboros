package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// powBig prints three powers past the word, held in ℤ (Int results), the
// bases read from a table so nothing folds.
const powBig = "use io\n\nfn p(x ∈ -10..10, n ∈ 0..200) (Int) { x ^ n }\n\n" +
	"export fn main() {\n    xs = array { 3, -7, 10 }\n    io.print_int(p(xs[0], 100))\n" +
	"    io.print_int(p(xs[1], 51))\n    io.print_int(p(xs[2], 19))\n}\n"

const powBigWant = "515377520732011331036461129765621272702107522001 " +
	"-12589255298531885026341962383987545444758743 10000000000000000000"

// A POWER PAST THE WORD IS HELD IN ℤ (ADR 0185): its products bounded by the
// lemma at their exact size, never at the word's. THE PLANTED FAULT: the bound
// spelled by factType, which clips it to the word, and 3^100 is computed in
// words and wraps, the wrong answer the build first gave (powers-2026-11-27).
// And under -checked, a power whose product leaves the word traps (the
// lemma's contrapositive: the power leaves it too) where its value is stored
// in a table, a word by storage.
func TestAPowerPastTheWordIsHeldInZ(t *testing.T) {
	for _, target := range []string{"go", "js", "java", "windows"} {
		out, err := runOn(t, powBig, target)
		if err != nil || out != powBigWant {
			t.Errorf("%s: %q, %v; want %s", target, out, err, powBigWant)
		}
	}
	checked := "use io\n\nfn p(x ∈ -10..10, n ∈ 0..30) {\n" +
		"    t = { var t := array { 0 }; t[0] := x ^ n; t }\n    t[0]\n}\n\n" +
		// the operands read at a loop's counter, the dynamic level: read at literal indices the evaluator folds 10^19 exactly
		// (ADR 0009, 0156), and no power runs to trap
		"export fn main() {\n    xs = array { 3, 10 }\n    loop k = 0 {\n        k < 1 -> { io.print_int(p(xs[k], 30)); io.print_int(p(xs[k + 1], 19)); again(k + 1) }\n" +
		"        else -> ()\n    }\n}\n"
	wordTables(t)
	for _, target := range []string{"go", "js", "java", "windows"} {
		out, trapped, err := runChecked(t, checked, target)
		if err != nil {
			t.Errorf("%s under -checked: refused: %v", target, err)
			continue
		}
		if !trapped || !strings.HasPrefix(out, "205891132094649") {
			t.Errorf("%s under -checked: printed %q, trapped %v; want 3^30, then the trap at 10^19", target, out, trapped)
		}
	}
	if !planted.Due(t) {
		return
	}
	// what traps is in the word after, and what its loop was proven to be before is too wide and still holds (ir/heads.go)
	ir.PlantHeadsUnderChecked = true
	defer func() { ir.PlantHeadsUnderChecked = false }()
	// the operands at an index only the run gives: a call of constants is its value, and computed so nothing was divided at all (from 2f870c3f this fault went unseen)
	// and what they give is divided by LLVM's own division, which is of words: the numerals' did it unseen until they were written otherwise (64315b43), and the fault hid from every search but the night's
	atRun := "use io\nuse os\nuse llvm\n\nfn p(x ∈ -10..10, n ∈ 0..30) {\n    t = { var t := array { 0 }; t[0] := x ^ n; t }\n    t[0]\n}\n\n" +
		"export fn main() {\n    xs = array { 3, 10 }\n    k = if len(os.Args()) > 5 { 1 } else { 0 }\n    io.print_int(llvm.sdiv(p(xs[k], 30), 10))\n    io.print_int(llvm.sdiv(p(xs[1 - k], 19), 10))\n}\n"
	ir.PlantHeadsUnderChecked = false
	if out, trapped, err := runChecked(t, atRun, "windows"); err != nil || !trapped || !strings.HasPrefix(out, "20589113209464") || strings.HasPrefix(out, "205891132094649") {
		t.Errorf("windows under -checked, the operands known at the run: printed %q, trapped %v, %v; want a tenth of 3^30, then the trap at 10^19", out, trapped, err)
	}
	ir.PlantHeadsUnderChecked = true
	if _, _, err := runChecked(t, atRun, "windows"); err == nil || !strings.Contains(err.Error(), "llvm.sdiv [0, 100000000000000000000000000000]") {
		t.Error("with a loop's invariant carried past a trap, the division of its digits is to be refused: ", err)
	}
}

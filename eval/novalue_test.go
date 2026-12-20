package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
	"github.com/hamzamez/Oroboros/planted"
)

// WHAT IS NEVER RUN VERIFIES (ir/final.go; novalue-2026-12-20): a value the analysis proves no run makes is in every set, and its type says one. Left any integer, it flowed into an allocator's size, a u64, and the verifier
// refused a correct program on windows: the store of a numeral into a buffer whose size class was decided one way. Found by random loops over integers, at seed 21000070, and reduced.
func TestWhatIsNeverRunVerifies(t *testing.T) {
	const src = `use io
fn g(n ∈ 0..12, k ∈ 1..9) (Int) {
    var p := array { 0 : _ ∈ 0..12 }
    last = loop i = 0, b1 = k * 10^30, b2 = 4 {
        i >= n -> (b1 - 1)
        else -> {
            x3 = i
            p[i] := ((b2 + i) % 10^300)
            x4 = p[i / 2]
            again(i + 1, 5, (((x3 + b2) * 1) % 10^300))
        }
    }
    last + p[3] - 7 * p[7]
}
export fn main() () { ignore(io.print_int(g(0, 3))); ignore(io.print_int(g(2, 9))); ignore(io.print_int(g(5, 2) mod 1000000)) }
`
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := compile("windows", path, "", "a", false); err != nil {
		t.Errorf("a correct program is refused: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNoValueUntyped, ir.PlantRingUnread, ir.PlantLoopOfTwoWordsPassedOver = true, true, true // nor is it held in a word, being asked by nothing (ir/demand.go), nor its loop's words chosen (ir/words.go)
	_, err := compile("windows", path, "", "a", false)
	ir.PlantNoValueUntyped, ir.PlantRingUnread, ir.PlantLoopOfTwoWordsPassedOver = false, false, false
	if err == nil || !strings.Contains(err.Error(), "does not verify") {
		t.Errorf("with a value no run makes left any integer, want the verifier's refusal, got %v", err)
	}
}

// A LOOP THAT ANSWERS A WORD, of a variable held exactly (ir/big.go, recvOf; goeson-2026-12-20): `x <= 0 -> x` of a natural answers 0, so the loop's result is a word, and it kept the type of an integer of any size it was staged with. A
// correct program was refused by the verifier.
func TestALoopThatAnswersAWord(t *testing.T) {
	const src = "export fn f(v ∈ 0..2^200) (Nat) { (loop x = v { x <= 5 -> x; else -> again(x / 2) }) * v }\n"
	p := filepath.Join(t.TempDir(), "w.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "js"} {
		if _, err := compile(target, p, "", "gen", false); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantWordKeepsStagedRow = true
	defer func() { ir.PlantWordKeepsStagedRow = false }()
	if _, err := compile("go", p, "", "gen", false); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("with the staged row kept: want it refused by W5, got %v", err)
	}
}

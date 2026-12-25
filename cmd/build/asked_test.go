package build

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS HELD AS ITS RESIDUE ANSWERS AS THE INTEGER (ADR 0257), compiled and run: random functions, their integers of any size in between, on Go, windows and the JVM, whose words are rings, and on the browser's engine, where this is not done and an integer past the word is exact. Each at the same points;
// the answers are one, and no function is refused, each being correct.
func TestWhatIsAskedIsAnswered(t *testing.T) {
	planted.Beside(t)
	seed, rounds := planted.Seed(t)%(1<<40), 1
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		seed = v
	}
	if v, err := strconv.Atoi(os.Getenv("ORO_SEEDS")); err == nil {
		rounds = v
	}
	program := func(seed int64, n int) string {
		r := rand.New(rand.NewSource(seed))
		var fs, calls strings.Builder
		for k := 0; k < n; k++ {
			set, body := planted.Asked(r, "50") // within JavaScript's word: a value with no bound may not pass a set declared above it there (ADR 0152 item 2)
			fmt.Fprintf(&fs, "fn f%d(a ∈ %s, b ∈ 0..2^50, m ∈ 0..6) (0..2^41) { %s }\n", k, set, body)
			of := map[string]string{"0..2^50": "a", "-2^50..2^50": "0 - a", "0..1000": "a mod 1001"}[set]
			fmt.Fprintf(&calls, "ignore(io.print_int(f%d(%s, b, q))); ", k, of)
		}
		return "use io\n" + fs.String() + "export fn main() () { loop q = 0 { q >= 5 -> (); else -> { a = (q * 281474976710655 + 12345 * q) mod 2^50; b = (2^50 - 1 - q * 225179981368524) mod 2^50; " + calls.String() + "again(q + 1) } } }\n"
	}
	for k := int64(0); k < int64(rounds); k++ {
		src := program(seed+k, 30)
		want, err := runOnMayFail(t, src, "js")
		if err != nil { // one in some hundred functions it refuses, an integer past its word it finds no row for (not-built.md)
			t.Logf("seed %d, on the browser's engine: %.300s", seed+k, err)
			want = ""
		}
		for _, target := range []string{"go", "windows", "java"} {
			got, err := runOnMayFail(t, src, target)
			if err != nil {
				t.Errorf("seed %d, %s refuses a correct program: %.600s\n%s", seed+k, target, err, src)
				continue
			}
			if want == "" {
				want = got // then the three are asked of each other
			}
			g, w := strings.Fields(got), strings.Fields(want)
			for i := range w {
				if i >= len(g) || g[i] != w[i] {
					t.Errorf("seed %d, %s: f%d at q = %d answers %v, want %s\n%s", seed+k, target, i%30, i/30, g[min(i, len(g)-1)], w[i], strings.Split(src, "\n")[1+i%30])
					break
				}
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	// what is read back of two words by their low digits (ir/expanddouble.go): the ring's operations alone, as before, and Go refuses this one
	const or = "use io\nfn f(a ∈ 0..2^50, b ∈ 0..2^50) (0..2^32-1) { x = loop s = a * b, i = 0 { i >= 3 -> s; else -> again(a * a - i, i + 1) }; ((x >> 70) mod 2^20) + ((x | a) mod 2^30) }\n" +
		"export fn main() () { loop q = 0 { q >= 2 -> (); else -> { ignore(io.print_int(f(2^49 + q, 2^48 + 3 * q))); again(q + 1) } } }\n"
	want, err := runOnMayFail(t, or, "js")
	if got, err2 := runOnMayFail(t, or, "go"); err != nil || err2 != nil || got != want {
		t.Errorf("a bit operation of two words: %q %v, want %q %v", got, err2, want, err)
	}
	ir.PlantReadBackRingOnly = true
	_, err = runOnMayFail(t, or, "go")
	ir.PlantReadBackRingOnly = false
	if err == nil {
		t.Error("with the ring's operations alone read back, a bit operation of two words is to be refused")
	}
	// and two wrong answers JavaScript gave, an integer past its word rounded before its low bits were taken: one held exactly, read by an operation modulo 2^32, and a pair of digits put back into a word
	const low = "use io\nfn g(a ∈ 0..2^50, b ∈ 0..2^50) (0..2^32-1) { x = 12345 + b; (b * ((x * b) mod 2^64)) mod 2^32 }\n" +
		"export fn main() () { loop q = 0 { q >= 3 -> (); else -> { ignore(io.print_int(g(q, 2^50 - 1 - q * 225179981368524))); again(q + 1) } } }\n"
	// nor is what was proven of an integer said of its residue: b | 2^40 is no 32 bits' at least 2^40, and the live value was taken for dead
	const said = "use io\nfn h(a ∈ -2^50..2^50, b ∈ 0..2^50, m ∈ 0..6) (Int) { x = if ((a ⊕ 255) mod 4) < 2 { (a * a) >> 2 } else { 1103515245 * a + (b | (2^40 + 1)) }; y = loop s = a << 17, i = 0 { i >= m -> s; else -> again(s * b, i + 1) }; (x & 4095) + (y >> 40) mod 2 }\n" +
		"export fn main() () { loop q = 0 { q >= 3 -> (); else -> { ignore(io.print_int(h(0 - q * 281474976710655, 2^50 - 1 - q * 225179981368524, q))); again(q + 1) } } }\n"
	for _, c := range []struct {
		src   string
		plant *bool
	}{{or, &ir.PlantWrapMadeExact}, {low, &ir.PlantLowDigitRebuilt}, {said, &ir.PlantFusedKeepsItsLemma}} {
		want, err := runOnMayFail(t, c.src, "go")
		if got, err2 := runOnMayFail(t, c.src, "js"); err != nil || err2 != nil || got != want {
			t.Errorf("low bits on the browser's engine: %q %v, want %q %v", got, err2, want, err)
		}
		*c.plant = true
		got, err := runOnMayFail(t, c.src, "js")
		*c.plant = false
		if err == nil && got == want {
			t.Errorf("with its fault the browser's engine is to answer wrong, or refuse:\n%s", c.src)
		}
	}
}

// AN ERASED ASCRIPTION KEEPS ITS RANGE (seed 387707296774 of the test above, residuerelate-2026-12-21): x4's loop variable is held in
// the double word, typed 0..2⁶⁷, and its back edge is (a·s) & (a·i), computed as residues and ascribed its proven range, inside the
// word. Erasing the ascription renamed the value to the residue, typed as the whole word, and windows' IR_P did not verify (W5).
func TestAnErasedAscriptionKeepsItsRange(t *testing.T) {
	planted.Beside(t)
	src := "use io\nfn f6(a ∈ 0..2^50, b ∈ 0..2^50, m ∈ 0..6) (0..2^41) { x2 = loop s = 0, i = 0 { i >= m -> s; else -> again((b ⊕ i) mod 2^70, i + 1) }; " +
		"x4 = loop s = (x2 << 17), i = 0 { i >= m -> s; else -> again((a * s) & (a * i), i + 1) }; (x4 >> 8) mod 2^16 }\n" +
		"export fn main() () { loop q = 0 { q >= 5 -> (); else -> { a = (q * 281474976710655 + 12345 * q) mod 2^50; b = (2^50 - 1 - q * 225179981368524) mod 2^50; ignore(io.print_int(f6(a, b, q))); again(q + 1) } } }\n"
	want, err := runOnMayFail(t, src, "go")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := runOnMayFail(t, src, "windows"); err != nil || got != want {
		t.Errorf("windows answers %q (%v), go %q", got, err, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantErasedAscriptionForgets = true
	defer func() { ir.PlantErasedAscriptionForgets = false }()
	if _, err := runOnMayFail(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("with the ascription's range forgotten, windows still compiles it (%v): the test cannot see the fault", err)
	}
}

package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// Δ AT A TABLE OF ℤ (ADR 0186, 0189; the book's findings 187 and 189). A host's equality of two tables is
// the diagonal where its elements' is their carrier's, a word; past the word the elements are integers of
// any size, which Go's slices.Equal compares as pointers. Two equal tables were different.
func TestTheDiagonalOfATableOfZ(t *testing.T) {
	const src = `use io
fn cube(n ∈ Int) (Int) { n * n * n }
fn say(b) { io.print_line(if b { "same" } else { "different" }) }
export fn main() {
    a = alloc(array { cube(9000000000000 + k) : k ∈ 0..2 })
    b = alloc(array { cube(9000000000000 + k) : k ∈ 0..2 })
    c = alloc(array { cube(9000000000000 + 2 * k) : k ∈ 0..2 })
    d = alloc(array { k : k ∈ 0..2 })
    say(a == b)
    say(a == c)
    say(a == d)
    say(d == alloc(array { k : k ∈ 0..2 }))
}
`
	const want = "same different different same"
	for _, target := range []string{"go", "java", "browser", "windows"} {
		if target == "browser" {
			target = "browser" // its printer's output, run in Node as the engine (ADR 0223)
		}
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	// the host's equality left at the table held in ℤ: the program runs, and equal tables are not
	plain := strings.Replace(src, "    say(a == d)\n", "", 1)
	ir.PlantDiagonalOfReferences = true
	got, err := runOn(t, plain, "go")
	ir.PlantDiagonalOfReferences = false
	if err != nil || got != "different different same" {
		t.Errorf("with Go's equality of references at a table held in ℤ: %q, %v: the case cannot fail", got, err)
	}
	ir.PlantDiagonalIsAWords = true
	_, err = runOnMayFail(t, src, "go")
	ir.PlantDiagonalIsAWords = false
	if err == nil || !strings.Contains(err.Error(), "WIDER than the word") {
		t.Errorf("with the diagonal a word's: %v, want it refused past the word: the case cannot fail", err)
	}
}

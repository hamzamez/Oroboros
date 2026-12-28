package build

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM'S DEFINITION IS A FRESH SYMBOL, WHATEVER ITS SPELLING (ADR 0161). Each
// name below is a representation operator on some target, and `decimal` is the
// rendering lib/io calls: the program's own does not reach into the library.
const ownNames = `use io

fn big_of(x ∈ 0..1000) (0..2000) {
    loop s = x, i = 0 {
        i < 3 -> again(s + 1, i + 1)
        else -> s
    }
}
fn big_mod(a, m) { a + m }
fn big_word(x) { x * 2 }
fn trap_if(x) { x - 1 }
fn decimal(x) { x + 100 }

export fn main() {
    io.print_int(big_of(5))
    io.print_int(big_of(6))
    io.print_int(big_mod(7, 3))
    io.print_int(big_word(21))
    io.print_int(trap_if(9))
    io.print_int(decimal(1))
}
`

func TestADefinitionIsNotTheTargetsRealization(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const want = "8 9 10 42 8 101"
	for _, target := range []string{"go", "windows"} {
		if got, err := runOnMayFail(t, ownNames, target); err != nil || got != want {
			t.Errorf("%s: want %q, got %q, %v", target, want, got, err)
		}
	}
	for _, target := range []string{"js", "java"} {
		if got, err := runOn(t, ownNames, target); err != nil || got != want {
			t.Errorf("%s: want %q, got %q, %v", target, want, got, err)
		}
	}
	const captured = "use io\n\nfn big_of(x) { x + 1 }\n\nexport fn main() { io.print_line(decimal(big_of(5))) }\n"
	if got, err := runOnMayFail(t, captured, "go"); err != nil || got != "6" {
		t.Errorf("want 6, got %q, %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantRealizationCaptures = true
	got, err := runOnMayFail(t, captured, "go")
	emit.PlantRealizationCaptures = false
	if err != nil || got != "5" {
		t.Errorf("with the fault planted the target's inclusion should capture big_of and print 5: %q, %v", got, err)
	}
}

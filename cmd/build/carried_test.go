package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A TABLE A LOOP CARRIES LEAVES THE WORD, AND SO DOES A ROW OF A TABLE OF TABLES (ir/ztable.go, classesOf; ADR 0189, the book's finding 320): Pascal's
// triangle to row 69, whose middle is past the word, two ways. A row carried by a loop from a literal was in the class of the literal's static data, held
// in the word, and a row read out of a buffer of rows was in a class apart from the rows stored; each was refused at its first sum, by its range. The
// faults: the static data fixing its class, and the rows apart.
func TestATableALoopCarriesLeavesTheWord(t *testing.T) {
	const src = `
use io
use int

// rows of Pascal's triangle in a buffer of rows, each made from the one above
fn nested(n ∈ 2..100) {
    var t := array { array { 1 } : _ ∈ 0..n - 1 }
    loop i = 1 {
        i >= n -> ()
        else -> {
            up = t[i - 1]
            fn at(j ∈ Int) (Int) { if j < 0 || j >= len(up) { 0 } else { up[j] } }
            t[i] := array { at(j - 1) + at(j) : j ∈ 0..i }
            again(i + 1)
        }
    }
    last = t[n - 1]
    io.print_line(if len(last) > n / 2 { int.decimal(last[n / 2]) } else { "short" })
}

// one row carried by a loop, from a literal
fn carried(n ∈ 2..100) {
    var b := array { 0 : _ ∈ 0..0 }
    b[0] := 1
    r = loop i = 1, up = array { 1 } {
        i >= n -> up
        else -> {
            fn at(j ∈ Int) (Int) { if j < 0 || j >= len(up) { 0 } else { up[j] } }
            again(i + 1, array { at(j - 1) + at(j) : j ∈ 0..i } )
        }
    }
    io.print_line(if len(r) > n / 2 { int.decimal(r[n / 2]) } else { "short" })
}

export fn main() {
    nested(70)
    carried(70)
}
`
	const want = "56093138908331422716 56093138908331422716"
	for _, target := range []string{"go", "browser", "java", "windows", "windows32"} {
		if out, err := runOn(t, src, target); err != nil || strings.Join(strings.Fields(out), " ") != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	for _, plant := range []*bool{&ir.PlantGlobalTableFixes, &ir.PlantRowClassesApart} {
		*plant = true
		_, err := runOn(t, src, "go")
		*plant = false
		if err == nil || !strings.Contains(err.Error(), "only a value in the signed word widens") {
			t.Errorf("with the fault, want the sum refused by its range, got %v", err)
		}
	}
}

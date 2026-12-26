package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

const guardedText = `use io
use os
use int
fn one(s ∈ String) (r ∈ Bool) { ONE }
fn at(name ∈ String) (String) where one(name) { name ++ "!" }
export fn main() {
    v = os.Args()
    a = if len(v) > 1 { v[1] } else { "" }
    b = int.decimal(len(v)) ++ a
    if GUARD { ignore(io.print_line(at(a) ++ at(b))) } else { () }
}
`

func guarded(t *testing.T, target, one, guard string) error {
	_, err := surfaceGen(t, target, map[string]string{"p.oro": strings.NewReplacer("ONE", one, "GUARD", guard).Replace(guardedText)})
	return err
}

// A GUARD ON A TEXT IS KNOWN UNDER IT, ON EVERY TARGET. Where the target writes an equality of texts out as their bytes', as windows does, the guard was two lengths and a loop, and `s != "."` did not follow under `if s != "."`.
func TestAGuardOnATextIsKnown(t *testing.T) {
	const other = `s != "."`
	for _, target := range []string{"go", "windows"} {
		if err := guarded(t, target, other, "one(a) && one(b)"); err != nil {
			t.Errorf("%s: %v", target, err)
		}
		if err := guarded(t, target, other, "one(a) || one(b)"); err == nil {
			t.Errorf("%s: one of the two asked, and the other not: want it refused", target)
		}
	}
	planting(t, []*bool{&ir.PlantDiagonalUnsaid}, func() {
		if err := guarded(t, "windows", other, "one(a) && one(b)"); err == nil {
			t.Error("with the equation unsaid the claim still follows: this test sees nothing")
		}
	})
}

// A LENGTH ASKED IN THE ARM OF AN `&&` IS KNOWN AFTER IT. `len(utf8_encode(b)) > 0` is asked in one(b), where one(a) holds; under the guard the claim makes b's bytes again, and they were another table, of a length of its own.
func TestALengthAskedInAnAndIsKnown(t *testing.T) {
	const some = "len(utf8_encode(s)) > 0"
	for _, target := range []string{"go", "windows"} {
		if err := guarded(t, target, some, "one(a) && one(b)"); err != nil {
			t.Errorf("%s: %v", target, err)
		}
		if err := guarded(t, target, some, "one(b) || one(a)"); err == nil {
			t.Errorf("%s: a is asked only where b is empty: want it refused", target)
		}
	}
	planting(t, []*bool{&ir.PlantTwinsLengthApart}, func() {
		if err := guarded(t, "go", some, "one(a) && one(b)"); err == nil {
			t.Error("with each its own length the claim still follows: this test sees nothing")
		}
	})
}

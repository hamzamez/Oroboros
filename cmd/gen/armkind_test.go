package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A KIND IS ASKED IN A LOOP'S ARM as anywhere: an operation in an arm that ends a turn is one the program runs. The walk stopped at the arms, and `m[i] := 2` in a map of texts was written into Go, which does not compile
// (ctables-2026-12-31).
func TestAKindIsAskedInALoopsArm(t *testing.T) {
	planted.Beside(t)
	const src = `use io
export fn main() {
    var m := map(8)
    m["x"] := 1
    loop i = 0 {
        i >= 3 -> ()
        else -> { m[i] := 2; again(i + 1) }
    }
    io.print_int(len(m))
}`
	const why = "a key is Int, and every key of this map is in String"
	for _, target := range []string{"go", "windows", "browser"} {
		if _, err := surfaceGen(t, target, map[string]string{"p.oro": src}); !strings.Contains(errText(err), why) {
			t.Errorf("%s: want a refusal saying %q, got %s", target, why, errText(err))
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantArmsKindsUnasked = true
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); strings.Contains(errText(err), why) {
		t.Errorf("PlantArmsKindsUnasked: nothing goes into the arm, and it says %s", errText(err))
	}
	ir.PlantArmsKindsUnasked = false
}

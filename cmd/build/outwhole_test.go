package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A HOST WRITES IN `out S` IS OF THE CELL'S TYPE, NOT OF S (outwhole-2026-12-23): json.Unmarshal of 85 into `out digit`, 0..5, was believed a digit, and 85 went where
// 0..5 is asked. S less than what the cell holds is refused, for a scalar and for a table's elements; and what is read keeps the cell's type, a byte a byte and go.Ints a host's
// value. THE PLANTED FAULTS: PlantOutsSetBelieved, PlantOutsTableUntyped.
func TestAnOutCellIsOfAWholeType(t *testing.T) {
	planted.Beside(t)
	prog := func(set, text, read string) string {
		return "use go\nuse go/encoding/json\nuse go/fmt\nset digit = 0..5\nset even = set { x ∈ Int : x % 2 == 0 }\nset long = 0..2^64-1\nfn five(n ∈ 0..5) (r ∈ 0..5) ensure r <= 5 { n }\n" +
			"export fn main() {\n    (n, s) = json.Unmarshal(go.bytes_of_string(\"" + text + "\"), out " + set + ")\n    ignore(s)\n    ignore(fmt.Println(" + read + "))\n}\n"
	}
	digit := prog("digit", "85", "five(n)")
	for what, c := range map[string][2]string{
		"a scalar":           {digit, "is given a cell and not the set: it writes there any of Int"},
		"a table's elements": {prog("Array(-1..5)", "[1,9]", "len(n)"), "any of -128..127"},
		"a set by a formula": {prog("even", "85", "n"), "separation"},
	} {
		if _, err := runOn(t, c[0], "go"); err == nil || !strings.Contains(err.Error(), c[1]) {
			t.Errorf("%s: want a refusal saying %q, got %v", what, c[1], err)
		}
	}
	bytes := prog("Array(0..255)", "\\\"AQkC\\\"", "if len(n) > 1 { n[1] } else { 0 }")
	for what, c := range map[string][2]string{
		"asked with an if":  {prog("Int", "85", "if n >= 0 && n <= 5 { five(n) } else { 0 - 1 }"), "-1"},
		"the unsigned word": {prog("long", "85", "n"), "85"},
		"a byte of a table": {bytes, "9"},
		"a host's table":    {prog("go.Ints", "[1,2]", "n"), "[1 2]"},
	} {
		if out, err := runOn(t, c[0], "go"); err != nil || out != c[1] {
			t.Errorf("%s: want %s, got %q, %v", what, c[1], out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantOutsSetBelieved = true
	out, err := runOn(t, digit, "go")
	eval.PlantOutsSetBelieved = false
	if err != nil || out != "85" {
		t.Errorf("with the set believed want the wrong answer 85, got %q, %v", out, err)
	}
	eval.PlantOutsTableUntyped, ir.PlantCellTableFree = true, true // a cell's table is of the cell's type by that rule too
	_, err = runOn(t, bytes, "go")
	eval.PlantOutsTableUntyped, ir.PlantCellTableFree = false, false
	if err == nil {
		t.Error("with the table untyped the program builds, so this test cannot see the cell's type")
	}
}

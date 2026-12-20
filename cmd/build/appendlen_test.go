package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
)

// AN APPEND'S LENGTH IS ITS CLAIM (golibcipher-2026-12-09's census): a host expression handing a lent buffer back,
// `strconv.AppendInt(dst, …) (dst' ∈ Array(0..255) linear) ensure len(dst') > len(dst)`, answers a new table, longer, whose
// length is what its declaration claims. Two rules were wrong. The claims' prover gave every call's buffer result its
// argument's length, true of a write in place and false of an append; and the evaluator bound no `result` for an
// expression's handed-back buffer, so every append's claim was dropped (21 declarations in the corpus). Together, after an
// append to an empty buffer `assert len(b) == 0` was PROVEN and the program printed 2, a false claim accepted, and `b[0]`
// was refused. Now the assertion is refused as false and the read is proven. Compiled in this process, so the planted
// faults reach it: the length kept (the bug that shipped) accepts the false assertion; the result unbound refuses the read.
func TestAnAppendsLengthIsItsClaim(t *testing.T) {
	const falseAssert = "use go/strconv\nuse go/fmt\n\nexport fn main() {\n    var b := utf8_encode(\"\")\n    strconv.AppendInt(b, 42, 10)\n" +
		"    assert len(b) == 0\n    fmt.Println(len(b))\n}\n"
	const read = "use go/strconv\nuse go/fmt\n\nexport fn main() {\n    var b := utf8_encode(\"\")\n    strconv.AppendInt(b, 42, 10)\n" +
		"    fmt.Println(b[0], len(b))\n}\n"
	// a relation of two lengths neither of which is known, which the logic holds and the intervals cannot: b[0] is proven by them too, since
	// they read a result's declared length (golibmlkem-2026-12-12), so it no longer shows what the logic lost
	const grew = "use go/strconv\nuse go/bytes\nuse go/fmt\n\nexport fn main() {\n    var b := bytes.ToUpper(utf8_encode(\"abc\"))\n    n = len(b)\n" +
		"    strconv.AppendInt(b, 42, 10)\n    assert len(b) > n\n    fmt.Println(len(b))\n}\n"
	if out, err := runOn(t, grew, "go"); err != nil || out != "5" {
		t.Errorf("an append makes its buffer longer: want 5, got %q, %v", out, err)
	}
	if out, err := runOn(t, falseAssert, "go"); err == nil || !strings.Contains(err.Error(), "an `assert` is false: len(b) == 0") {
		t.Errorf("after an append to an empty buffer, len(b) == 0 should be refused as false, got %q, %v", out, err)
	}
	if out, err := runOn(t, read, "go"); err != nil || out != "52 2" {
		t.Errorf("b[0] after the append should follow from its claim and print 52 2, got %q, %v", out, err)
	}
	ir.PlantCallKeepsLength = true
	out, err := runOn(t, falseAssert, "go")
	ir.PlantCallKeepsLength = false
	if err != nil || out != "2" {
		t.Errorf("with every call keeping its argument's length the false assertion is accepted, as it shipped, printing 2: %q, %v", out, err)
	}
	eval.PlantAppendResultUnbound = true
	_, err = runOn(t, grew, "go")
	eval.PlantAppendResultUnbound = false
	if err == nil || !strings.Contains(err.Error(), "does not follow") {
		t.Errorf("with the append's result unbound its claim is dropped, and len(b) > n should not follow: %v", err)
	}
}

package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A RESULT'S LENGTH BOUNDS ITS SIZE (ir/interval.go, componentEnsures; golibmlkem-2026-12-12): `ensure len(r) == 32` is a fact of r's length as
// `ensure r <= n` is of its value, for one result and for a component of several, so a size made of it is a word. A result of which no length
// is said keeps none.
func TestAResultsLengthBoundsItsSize(t *testing.T) {
	const size = "len(alloc(array { j % 256 : j ∈ 0..len(d)+31 }))"
	gen := func(uses, body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": uses + "use go/bytes\nexport fn f(x ∈ Array(0..255)) (Int) {\n    " + body + "\n}\n"})
		return err
	}
	const digest, one = "use go/crypto/sha256\n", "d = sha256.Sum256(x)\n    " + size
	const kem = "use go/crypto/mlkem\nuse go/crypto/mlkem/EncapsulationKey768 as ek\nuse go/crypto/mlkem/DecapsulationKey768 as dk\nuse result\n"
	const pair = "case mlkem.NewDecapsulationKey768(x) {\n        result.'ok(k) -> { (s, d) = ek.Encapsulate(dk.EncapsulationKey(k)); " + size + " }\n        result.'err(e) -> 0\n    }"
	if err := gen(digest, one); err != nil {
		t.Errorf("a digest's length: %v", err)
	}
	if err := gen(kem, pair); err != nil {
		t.Errorf("a component's length: %v", err)
	}
	if err := gen("", "d = bytes.ToUpper(x)\n    "+size); err == nil || !strings.Contains(err.Error(), "a size is") {
		t.Errorf("a result of which no length is said: want its size refused, got %v", err)
	}
	ir.PlantResultsLengthNoFact, ir.PlantSizeWithoutClaims = true, true // a size is asked with its claims too, and the length is one
	defer func() { ir.PlantResultsLengthNoFact, ir.PlantSizeWithoutClaims = false, false }()
	if err := gen(digest, one); err == nil || !strings.Contains(err.Error(), "a size is") {
		t.Errorf("with the length no fact, want the size refused, got %v", err)
	}
}

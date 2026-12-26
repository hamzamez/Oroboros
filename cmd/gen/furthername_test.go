package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FURTHER NAME TAKEN DOWN IS NAMED BY NO OTHER. In the arm of `q >= 0 && q <= b`, q past the word, q has two names, one of each condition, and b's is compared with the second. Both of q's are written as words at
// the arm's head, below its names, and b's still said the second: "used in a π outside its scope", and a right program was refused (containers-2026-12-26 §6).
func TestAFurtherNameTakenDownIsNamedByNoOther(t *testing.T) {
	const src = `export fn f(a ∈ 0..1000, b ∈ 0..1000) (Int) {
    q = loop i = 0, q = 1 { i < 100 -> again(i + 1, q * 7 + a); else -> q }
    if q >= 0 && q <= b { b - q } else { 0 }
}
`
	if !planted.Due(t) {
		return
	}
	for _, target := range []string{"go", "windows", "browser"} {
		if _, err := surfaceGen(t, target, map[string]string{"p.oro": src}); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	ir.PlantFurtherNameIsStillAPi = true
	defer func() { ir.PlantFurtherNameIsStillAPi = false }()
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "outside its scope") {
		t.Errorf("with the fault: %v", err)
	}
}

package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const constPairs = `ts = array { 40, 0, 60, 1, 100, 2, 110, 4 }
fn small(x, n ∈ Int) (Int) where x <= n + 4 { x mod 5 }
fn large(x, n ∈ Int) (Int) where x <= n + 60 { x mod 5 }
`

// WHAT STANDS AT PLACES OF ONE RESIDUE (ir/constcolumn.go): a table of pairs read at 2k + 1 holds what its second members are, 4 at the most, and at 2k what its first are, 110. THE PLANTED
// FAULTS say of either what is so of the whole table, and the first is refused; and what is so of the places beside, and the second is proven, which is false.
func TestAConstantsPlaceIsOfItsResidue(t *testing.T) {
	planted.Beside(t)
	const second = constPairs + "export fn f(c ∈ 0..1, k ∈ 0..3, n ∈ 0..9) (Int) { if c == 0 { small(ts[2 * k + 1], n) } else { 1 + small(ts[2 * k + 1], n) } }\n"
	const first = constPairs + "export fn f(k ∈ 0..3, n ∈ 0..9) (Int) { large(ts[2 * k], n) }\n"
	ask := func(src string) string {
		if _, err := genGo(t, src); err != nil {
			return err.Error()
		}
		return ""
	}
	if s := ask(second); s != "" {
		t.Errorf("a second member: %s", s)
	}
	const refused = "large requires x <= n + 60, which does not follow here"
	if s := ask(first); !strings.Contains(s, refused) {
		t.Errorf("a first member, 110 among them: %q, want %q", s, refused)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantConstantsOfAnyPlace = true
	s := ask(second)
	ir.PlantConstantsOfAnyPlace = false
	if !strings.Contains(s, "small requires x <= n + 4, which does not follow here") {
		t.Errorf("PlantConstantsOfAnyPlace: %q, want it refused", s)
	}
	ir.PlantConstantsBeside = true
	s = ask(first)
	ir.PlantConstantsBeside = false
	if s != "" {
		t.Errorf("PlantConstantsBeside: %s, want the false claim proven", s)
	}
}

// WHAT CONSTANTS HOLD IS KNOWN EVERYWHERE. A table written out is made where it is read, and one of those stands for all; what it holds was known where that one was made, so of a table read in two
// arms of a choice the second read knew nothing (TestAGrammarWritesAProgramsTree's grammar was refused so). THE PLANTED FAULT has it as it was.
func TestAConstantIsKnownEverywhere(t *testing.T) {
	planted.Beside(t)
	const src = constPairs + "export fn f(c ∈ 0..1, k ∈ 0..3, n ∈ 0..9) (Int) { if c == 0 { small(ts[2 * k + 1], n) } else { 1 + small(ts[2 * k + 1], n) } }\n"
	if _, err := genGo(t, src); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantConstantsKnownWhereMade = true
	defer func() { ir.PlantConstantsKnownWhereMade = false }()
	if _, err := genGo(t, src); err == nil || !strings.Contains(err.Error(), "which does not follow here") {
		t.Errorf("PlantConstantsKnownWhereMade: %v, want it refused", err)
	}
}

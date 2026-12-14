package ir

import (
	"testing"

	"oroboros/emit"
)

// WHAT READS A TERM OF THE RING READS NOTHING ELSE THAT IS NOT A RESIDUE (ring.go): p − q·2⁶³ is proven in the word, and p, past it and read by a quotient, is an integer held in two words or more. The product is no residue's then.
func TestTheRingsReaderReadsResidues(t *testing.T) {
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	taken := func() int {
		// a, b : words; p = a·b, q = p / k, m = q·k, r = p − m
		f := &Func{Name: "f", Params: []V{0, 1, 2}, Types: make([]string, 7), Body: &Region{T: TYield, Args: []V{6}, Stmts: []Stmt{
			{Op: OMul, Args: []V{0, 1}, Res: []V{3}}, {Op: ODiv, Args: []V{3, 2}, Res: []V{4}}, {Op: OMul, Args: []V{4, 2}, Res: []V{5}}, {Op: OSub, Args: []V{3, 5}, Res: []V{6}}}}}
		word, past := fact{v: iv{hi: ei(tg.Word.Hi)}}, fact{v: iv{phi: true}}
		f.facts = []fact{word, word, word, past, word, past, word}
		for i := range f.Types {
			f.Types[i] = "int"
		}
		return SelectRing(tg, f)
	}
	if n := taken(); n != 0 {
		t.Errorf("%d operations of it taken", n)
	}
	PlantRingOperandUnasked = true
	n := taken()
	PlantRingOperandUnasked = false
	if n == 0 {
		t.Error("with the other operand unasked the product is to be taken")
	}
}

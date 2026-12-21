package emit

import "github.com/hamzamez/oroboros/core"

// ResultLength is n where the declaration states its result in Arrayₙ(V) = {t ∈ Array(V) : len(t) = n}, the tables of the
// one length n: a conjunct `len(result) = n` of its ensure, n a constant (fixedtable-research.md). It is a fact of the set the
// declaration claims, whatever the host's type: Go's `[n]E` and a slice of length n are two representations of Arrayₙ, and
// `v[:]` converts either to the table (the slicing of an array, the identity on a slice), so a printer reading it need not
// know which the host gives.
func (p Prim) ResultLength() (int64, bool) {
	if p.Ensures == nil || PlantResultLengthUnread {
		return 0, false
	}
	for _, c := range conjunctsOf(p.Ensures) {
		if c.Kind != core.KApp || len(c.Kids) != 3 || c.Kids[0].Kind != core.KName ||
			(c.Kids[0].Name != "=" && c.Kids[0].Name != "==") {
			continue
		}
		for _, s := range [2][2]*core.Term{{c.Kids[1], c.Kids[2]}, {c.Kids[2], c.Kids[1]}} {
			l, n := s[0], s[1]
			if n.Kind == core.KInt && n.Tag == nil && n.Int >= 0 && isLenOfResult(l) {
				return n.Int, true
			}
		}
	}
	return 0, false
}

// PlantResultLengthUnread reads no declaration's result length, so an array a call answers is printed unsliced and Go refuses
// it (cmd/build's TestAnArrayResultIsSlicedByItsSet).
var PlantResultLengthUnread bool

func isLenOfResult(t *core.Term) bool {
	return t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "len" &&
		t.Kids[1].Kind == core.KName && t.Kids[1].Name == core.ResultName
}

// conjunctsOf splits a conjunction, `if a b false` being a ∧ b.
func conjunctsOf(t *core.Term) []*core.Term {
	if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "if" &&
		t.Kids[3].Kind == core.KBool && !t.Kids[3].IsTrue() {
		return append(conjunctsOf(t.Kids[1]), conjunctsOf(t.Kids[2])...)
	}
	return []*core.Term{t}
}

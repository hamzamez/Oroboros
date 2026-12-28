package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/presburger"
)

// WHAT STANDS AT PLACES OF ONE RESIDUE in a table of constants: an index a·x + … + r whose every variable has a multiple of m reaches only the entries at places ≡ r mod m, and what is read
// there is among those (constcolumn-2026-12-28). A list of pairs written flat, read at 2k + 1, has its second members' bounds, and not the bounds of both; the entries themselves, a case for
// each, are asked where that is not enough, and three readings of one table were 20³ cases.
func (x *prover) amongConstants(t V, i presburger.Lin) (iv, bool) {
	d := x.def[t]
	m, r := stride(i)
	if m == 0 || d == nil || PlantConstantsOfAnyPlace {
		return iv{}, false
	}
	if PlantConstantsBeside {
		r = (r + 1) % m
	}
	at := func(int) (*big.Int, bool) { return nil, false }
	n := 0
	switch d.Op {
	case OGlobal:
		xs, ok := GlobalInts(d)
		if !ok {
			return iv{}, false
		}
		n, at = len(xs), func(k int) (*big.Int, bool) { return xs[k], true }
	case OArray:
		n, at = len(d.Args), func(k int) (*big.Int, bool) {
			if s := x.def[d.Args[k]]; s != nil && s.Op == OConst {
				return ConstValue(s.Lit)
			}
			return nil, false
		}
	}
	among, any := ivBot, false
	for k := int(r); k < n; k += int(m) {
		v, ok := at(k)
		if !ok {
			return iv{}, false
		}
		among, any = joinIV(among, pointIV(v)), true
	}
	return among, any
}

// PlantConstantsOfAnyPlace says of such a reading what is so of the whole table, as before; PlantConstantsBeside says what stands at the places beside (TestAConstantsPlaceIsOfItsResidue).
var PlantConstantsOfAnyPlace, PlantConstantsBeside bool

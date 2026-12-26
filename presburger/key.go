package presburger

import (
	"encoding/binary"
	"math/big"
)

// Key appends f's text for a machine, one for each formula: a former by its number, a name and a number by their lengths first, so no two formulas share one, whatever their names hold. String is a reader's, in which a
// variable may be named as a sum is written.
func (f *Formula) Key(b []byte) []byte {
	name := func(s string) {
		b = binary.AppendUvarint(b, uint64(len(s)))
		b = append(b, s...)
	}
	number := func(z *big.Int) {
		b = append(b, byte(z.Sign()+1))
		name(string(z.Bytes()))
	}
	b = append(b, byte(f.Kind))
	b = binary.AppendVarint(b, f.D)
	name(f.Name)
	name(f.Var)
	number(KOf(f.T))
	ts := f.T.Terms()
	b = binary.AppendUvarint(b, uint64(len(ts)))
	for _, xc := range ts {
		name(xc.X)
		number(xc.C.Big())
	}
	b = binary.AppendUvarint(b, uint64(len(f.Xs)))
	for _, x := range f.Xs {
		b = x.Key(b)
	}
	return b
}

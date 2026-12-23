package ir

import (
	"math/big"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// The value of what spine writes, by its own statements.
func spined(c *big.Int) *big.Int {
	f, pre := &Func{}, []Stmt(nil)
	last := spine(f, c, MExact, &pre)
	at := map[V]*big.Int{}
	value := func(s Stmt) *big.Int {
		switch s.Op {
		case OMul:
			return new(big.Int).Mul(at[s.Args[0]], at[s.Args[1]])
		case OAdd:
			return new(big.Int).Add(at[s.Args[0]], at[s.Args[1]])
		}
		return big.NewInt(s.Lit.Int)
	}
	for _, s := range pre {
		at[s.Res[0]] = value(s)
	}
	return value(last)
}

// A constant the passes write is the integer it was, at every size and either sign: its higher digits past 10^15 are digits in their turn.
func TestAConstantHasAllItsDigits(t *testing.T) {
	planted.Beside(t)
	fails := func() (n int) {
		r := rand.New(rand.NewSource(1))
		for bits := uint(1); bits <= 420; bits++ {
			c := new(big.Int).Rand(r, new(big.Int).Lsh(big.NewInt(1), bits))
			for _, c := range []*big.Int{c, new(big.Int).Neg(c), new(big.Int).Lsh(big.NewInt(1), bits)} {
				if got := spined(c); got.Cmp(c) != 0 {
					if n++; !PlantConstantInTwoDigits {
						t.Errorf("%s is written as %s", c, got)
					}
				}
			}
		}
		return n
	}
	fails()
	if !planted.Due(t) {
		return
	}
	PlantConstantInTwoDigits = true
	n := fails()
	PlantConstantInTwoDigits = false
	if n == 0 {
		t.Error("with the higher digit cut to a word every constant is right, so the test cannot fail")
	}
}

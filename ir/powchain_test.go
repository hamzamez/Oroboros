package ir

import (
	"math/big"
	"testing"
)

// THE CHAIN OF A KNOWN POWER GIVES THE POWER: its products followed for each exponent it is made of, over ℤ.
func TestAChainIsThePower(t *testing.T) {
	for k := int64(0); k <= longestChain; k++ {
		c := powChain("", k)
		for _, x := range []int64{-3, -1, 0, 1, 2, 7} {
			at := map[V]*big.Int{0: big.NewInt(x), 1: big.NewInt(k)}
			for _, s := range c.Body.Stmts {
				if s.Op == OMul {
					at[s.Res[0]] = new(big.Int).Mul(at[s.Args[0]], at[s.Args[1]])
				} else {
					at[s.Res[0]] = big.NewInt(s.Lit.Int)
				}
			}
			if want := new(big.Int).Exp(big.NewInt(x), big.NewInt(k), nil); at[c.Body.Args[0]].Cmp(want) != 0 {
				t.Errorf("%d ^ %d is %v by the chain, want %v", x, k, at[c.Body.Args[0]], want)
			}
		}
	}
}

package ir

import (
	"math/big"
	"math/rand"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE ORDER OF THE ENDS IS ℤ's (cmpPast): ends in E, past it on either side, one digit longer, one unit apart, and equal.
func TestTheOrderOfEndsIsTheIntegers(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var vs []*big.Int
	for _, b := range []uint{0, 63, 64, 189, 190, 191, 200, 201, 664, 665, 4423} {
		p := new(big.Int).Lsh(big.NewInt(1), b)
		for _, d := range []int64{-1, 0, 1} {
			v := new(big.Int).Add(p, big.NewInt(d))
			vs = append(vs, v, new(big.Int).Neg(v))
		}
		v := new(big.Int).Rand(r, p)
		vs = append(vs, v, new(big.Int).Neg(v))
	}
	// held by its bytes (pastE): a first byte that is a sign's, bytes of 0 between, before and after
	for _, first := range []int64{'-', '+', 1, 255} {
		for _, rest := range []int64{0, 1, '-', 1 << 40} {
			v := new(big.Int).Lsh(big.NewInt(first), 256)
			v.Add(v, big.NewInt(rest))
			vs = append(vs, v, new(big.Int).Neg(v))
		}
	}
	past := 0
	keys := map[string][2]string{}
	for _, x := range vs {
		for _, y := range vs {
			a, ok1 := fromBig(x)
			b, ok2 := fromBig(y)
			if !ok1 || !ok2 {
				t.Fatalf("%s or %s is no end", x, y)
			}
			if a.x != "" || b.x != "" {
				past++
			}
			if a.big().Cmp(x) != 0 || (a == b) != (x.Cmp(y) == 0) {
				t.Errorf("%s is held as %s, and is == %s: %v", x, a, y, a == b)
			}
			k, of := string(putEP(putEP(nil, a), b)), [2]string{x.String(), y.String()}
			if was, ok := keys[k]; ok && was != of {
				t.Errorf("%v and %v have one key", was, of)
			}
			keys[k] = of
			if got := a.cmp(b); got != x.Cmp(y) {
				t.Errorf("%s against %s: %d, want %d", x, y, got, x.Cmp(y))
			}
		}
	}
	if past < 1000 {
		t.Errorf("%d pairs past E: the test compares too few", past)
	}
}

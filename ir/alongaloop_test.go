package ir

import (
	"math/big"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE CLOSED FORM IS THE RECURRENCE'S (afterEdges): every small first value, factor, addend and number of edges, and where the product has as many bits as an end may.
func TestAProductAlongALoopIsItsClosedForm(t *testing.T) {
	planted.Beside(t)
	byEdge := func(z, u, g *big.Int, b int64) (*big.Int, bool) {
		m := new(big.Int).Set(z)
		for range b {
			if next := new(big.Int).Add(new(big.Int).Mul(m, u), g); next.Cmp(m) > 0 {
				m = next
			}
			if m.BitLen() >= endCap {
				return nil, false
			}
		}
		return m, true
	}
	wrong := func() string {
		for z := int64(0); z < 5; z++ {
			for u := int64(0); u < 7; u++ {
				for g := int64(0); g < 5; g++ {
					for b := int64(0); b < 9; b++ {
						z, u, g := big.NewInt(z), big.NewInt(u), big.NewInt(g)
						want, _ := byEdge(z, u, g, b)
						if got, ok := afterEdges(z, u, g, b); !ok || got.Cmp(want) != 0 {
							return z.String() + ", " + u.String() + ", " + g.String()
						}
					}
				}
			}
		}
		return ""
	}
	if w := wrong(); w != "" {
		t.Errorf("another number than the recurrence gives, of %s", w)
	}
	// where the cap stands: u of 2^k in b edges has kb + 1 bits
	wide := new(big.Int).Lsh(big.NewInt(1), 1<<13)
	for _, b := range []int64{126, 127, 128, 129} {
		for _, z := range []int64{0, 1} {
			for _, g := range []int64{0, 1} {
				want, there := byEdge(big.NewInt(z), wide, big.NewInt(g), b)
				got, ok := afterEdges(big.NewInt(z), wide, big.NewInt(g), b)
				if ok != there || ok && got.Cmp(want) != 0 {
					t.Errorf("z = %d, g = %d, %d edges of 2^8192: within the cap %v, want %v", z, g, b, ok, there)
				}
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantAddendOfTheLastEdge = true
	w := wrong()
	PlantAddendOfTheLastEdge = false
	if w == "" {
		t.Error("with one addend counted no number is another: the test sees nothing")
	}
}

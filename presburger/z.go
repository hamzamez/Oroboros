package presburger

import (
	"math"
	"math/big"
	"math/bits"
	"strconv"
)

// Z IS AN INTEGER (zcoef-2026-12-14): a word where it fits in one, else a big one. The procedures decide arithmetic over ℤ, and a coefficient was a word of the machine's, past which a question was "unknown": a step of long
// division, r·2⁶⁴ + d, could not be written down, so nothing that divides a numeral was ever proven by them. A word's operations are the machine's, checked, and what passes one is exact.
type Z struct {
	n int64
	b *big.Int // where the integer is no word; never written in place
}

var zOne = Z{n: 1}

// ZOf is n, ZBig b.
func ZOf(n int64) Z {
	if n == math.MinInt64 { // its negation is no word
		return Z{b: big.NewInt(n)}
	}
	return Z{n: n}
}

func ZBig(b *big.Int) Z {
	if b.IsInt64() && b.Int64() != math.MinInt64 {
		return Z{n: b.Int64()}
	}
	return Z{b: new(big.Int).Set(b)}
}

func (a Z) Big() *big.Int {
	if a.b != nil {
		return a.b
	}
	return big.NewInt(a.n)
}

// Int64 is a where it is a word.
func (a Z) Int64() (int64, bool) { return a.n, a.b == nil }

func (a Z) Sign() int {
	switch {
	case a.b != nil:
		return a.b.Sign()
	case a.n > 0:
		return 1
	case a.n < 0:
		return -1
	}
	return 0
}

// coefficientsEnd is the bits of the largest coefficient computed: a term past it is an overflow, "unknown" and never an answer.
const coefficientsEnd = 1 << 12

// CoefficientsEnd is coefficientsEnd, for a caller that leaves out a lemma it could not write (ir/prove.go's envelope).
const CoefficientsEnd = coefficientsEnd

func zbig(b *big.Int) Z {
	if PlantCoefficientWord {
		panic(errOverflow)
	}
	if b.BitLen() > coefficientsEnd {
		panic(errOverflow)
	}
	if b.IsInt64() && b.Int64() != math.MinInt64 {
		return Z{n: b.Int64()}
	}
	return Z{b: b}
}

// PlantCoefficientWord ends a question at a coefficient past the machine's word, as before (TestACoefficientIsAnInteger).
var PlantCoefficientWord bool

func (a Z) Add(b Z) Z {
	if a.b == nil && b.b == nil {
		if c := a.n + b.n; (c > a.n) == (b.n > 0) && c != math.MinInt64 {
			return Z{n: c}
		}
	}
	return zbig(new(big.Int).Add(a.Big(), b.Big()))
}

func (a Z) Neg() Z {
	if a.b == nil {
		return Z{n: -a.n}
	}
	return Z{b: new(big.Int).Neg(a.b)}
}

func (a Z) Sub(b Z) Z { return a.Add(b.Neg()) }

func (a Z) Mul(b Z) Z {
	if a.b == nil && b.b == nil {
		if hi, lo := bits.Mul64(abs64(a.n), abs64(b.n)); hi == 0 && lo <= math.MaxInt64 {
			if (a.n < 0) != (b.n < 0) {
				return Z{n: -int64(lo)}
			}
			return Z{n: int64(lo)}
		}
	}
	return zbig(new(big.Int).Mul(a.Big(), b.Big()))
}

func (a Z) Abs() Z {
	if a.Sign() < 0 {
		return a.Neg()
	}
	return a
}

func (a Z) Cmp(b Z) int {
	if a.b == nil && b.b == nil {
		switch {
		case a.n < b.n:
			return -1
		case a.n > b.n:
			return 1
		}
		return 0
	}
	return a.Big().Cmp(b.Big())
}

// Is1 says a is 1.
func (a Z) Is1() bool { return a.b == nil && a.n == 1 }

func (a Z) Zero() bool { return a.b == nil && a.n == 0 }

// gcdZ is the greatest common divisor, of the absolute values.
func gcdZ(a, b Z) Z {
	if a.b == nil && b.b == nil {
		return Z{n: gcd64(a.n, b.n)}
	}
	return zbig(new(big.Int).GCD(nil, nil, a.Abs().Big(), b.Abs().Big()))
}

// Over is a / b where b divides a, floorBy ⌊a / b⌋ for b > 0.
func (a Z) Over(b Z) Z {
	if a.b == nil && b.b == nil {
		return Z{n: a.n / b.n}
	}
	return zbig(new(big.Int).Quo(a.Big(), b.Big()))
}

func (a Z) floorBy(b Z) Z {
	if a.b == nil && b.b == nil {
		return Z{n: floorDiv(a.n, b.n)}
	}
	return zbig(new(big.Int).Div(a.Big(), b.Big()))
}

// Divides says a divides b, a > 0.
func (a Z) Divides(b Z) bool {
	if a.b == nil && b.b == nil {
		return b.n%a.n == 0
	}
	return new(big.Int).Rem(b.Big(), a.Big()).Sign() == 0
}

func (a Z) String() string {
	if a.b == nil {
		return strconv.FormatInt(a.n, 10)
	}
	return a.b.String()
}

// Gcd is the greatest common divisor of their absolute values.
func Gcd(a, b Z) Z { return gcdZ(a, b) }

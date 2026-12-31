package ir

import (
	"cmp"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strings"
)

// AN INTERVAL'S FINITE END: an integer of E = (−2¹⁹⁰, 2¹⁹⁰).
//
// The domain is intervals over ℤ̄ = ℤ ∪ {±∞} whose finite ends lie in E; an end
// a computation takes outside E is replaced by the infinity on its side, which
// is sound (γ only grows) and is the only approximation the representation
// makes. What legality needs of E:
//   - U = [0, 2⁶⁴) exact, or `(/ x 10)` on a u64 is [0, +∞] and nothing about
//     it is provable;
//   - "bounded, but not by this word", a product of two words, told apart
//     from unbounded;
//   - since ADR 0105, a step of base-2⁶⁴ digits, u·v + w + k ≤ 2¹²⁸ − 1,
//     exact, which the double word holds unsigned. E was (−2¹²⁶, 2¹²⁶) until
//     then, which held a product of two signed words and no more.
//
// ep is h·2¹²⁸ + m·2⁶⁴ + l in 192-bit two's complement. Two bits of headroom
// (|v| < 2¹⁹⁰ in a 192-bit word) mean the sum of two ends and the negation of
// one never overflow the REPRESENTATION, so each operation only decides
// whether its result is still an end.
//
// AND PAST E THE END IS EXACT (ADR 0179): an integer of any size, its sign and its
// digits in base 2⁸ in x, the three words zero. A claim above the word is decided on these facts,
// so an end past 2¹⁹⁰ replaced by ∞ left a true claim refused: `sq`'s
// c·(c + n), c ≈ 2⁹⁷, is about 2¹⁹³, and 3¹⁰⁰ << 77 about 2²³⁶. The digits are
// a string so that an end is a value Go compares with ==, as a loop's
// fixpoint test does (iv.norm). Only an end past 2^(2²⁰) is still replaced by
// ∞ (sound, γ grows), so a chain of squarings in a loop's first rounds, before
// its widening, cannot fill memory.
type ep struct {
	h    int64
	m, l uint64
	x    string // the exact value where |v| ≥ 2¹⁹⁰, its sign and the bytes of |v|, the greatest first (pastE); "" otherwise
}

// endCap is 2^(2²⁰) in bits: an end at least that large is ∞.
const endCap = 1 << 20

// powBits is bits·k exact, the bit length a power of a base of `bits` bits to k reaches within one per factor, compared with
// endCap by its caller: in int64 the product wraps for k past 2⁶³ / bits, and 63·2⁶² wrapped under the cap, so
// big.Int.Exp(2⁶², 2⁶²) ran without end on `x ^ y` with both in 0..2^62 (reducerdel-2026-12-06 §4c).
func powBits(bits int, k *big.Int) *big.Int {
	return new(big.Int).Mul(big.NewInt(int64(bits)), k)
}

// ei is an int64 as an end.
func ei(v int64) ep {
	if v < 0 {
		return ep{h: -1, m: math.MaxUint64, l: uint64(v)}
	}
	return ep{h: 0, m: 0, l: uint64(v)}
}

var (
	two63  = ep{h: 0, m: 0, l: 1 << 63}
	u64Max = ep{h: 0, m: 0, l: math.MaxUint64}                      // 2⁶⁴ − 1
	two64  = ep{h: 0, m: 1, l: 0}                                   // 2⁶⁴
	eMax   = ep{h: 1<<62 - 1, m: math.MaxUint64, l: math.MaxUint64} // 2¹⁹⁰ − 1, the greatest 192-bit end
	u128   = ep{h: 0, m: math.MaxUint64, l: math.MaxUint64}         // 2¹²⁸ − 1, the double word's top, read unsigned
	s128   = ep{h: 0, m: math.MaxInt64, l: math.MaxUint64}          // 2¹²⁷ − 1, its top read signed
)

// ok reports whether a 192-bit value is an end: |v| < 2¹⁹⁰; an exact end is.
func (a ep) ok() bool {
	if a.x != "" {
		return true
	}
	return a.h < 1<<62 && (a.h > -(1<<62) || a.h == -(1<<62) && (a.m|a.l) != 0)
}

// i64 is the end as an int64, when it is one.
func (a ep) i64() (int64, bool) {
	if a.x != "" {
		return 0, false
	}
	if (a.h == 0 && a.m == 0 && a.l <= math.MaxInt64) || (a.h == -1 && a.m == math.MaxUint64 && a.l > math.MaxInt64) {
		return int64(a.l), true
	}
	return 0, false
}

func (a ep) sign() int {
	if a.x != "" {
		if a.x[0] == '-' {
			return -1
		}
		return 1
	}
	switch {
	case a.h < 0:
		return -1
	case a.h == 0 && a.m == 0 && a.l == 0:
		return 0
	}
	return 1
}

func (a ep) cmp(b ep) int {
	if a.x != "" || b.x != "" {
		return cmpPast(a.x, b.x)
	}
	switch {
	case a.h < b.h:
		return -1
	case a.h > b.h:
		return 1
	case a.m < b.m:
		return -1
	case a.m > b.m:
		return 1
	case a.l < b.l:
		return -1
	case a.l > b.l:
		return 1
	}
	return 0
}

// pastE is an integer past E as an end holds it. ITS BYTES AND NOT ITS DECIMAL DIGITS (argstack-2026-12-31): the two are as good to compare, and the digits of a loop's bound F^B, made
// anew at each of its rounds, were a sixth of a program's compile.
func pastE(v *big.Int) string {
	if v.Sign() < 0 {
		return "-" + string(v.Bytes())
	}
	return "+" + string(v.Bytes())
}

// cmpPast orders two ends one of which at least is past E, held as pastE makes them, "" where an end is in E: such an end is past every
// one in E on its own side of 0, and two of them are ordered by their signs, their lengths and then their digits. Made integers of
// math/big to be compared, they were a tenth of a compile over 2^4423 (rulevalue-2026-12-19).
func cmpPast(x, y string) int {
	neg := func(s string) bool { return s != "" && s[0] == '-' }
	switch {
	case x == y:
		return 0
	case y == "":
		if neg(x) {
			return -1
		}
		return 1
	case x == "":
		return -cmpPast(y, x)
	case neg(x) != neg(y):
		if neg(x) {
			return -1
		}
		return 1
	case neg(x): // of one sign, which is not looked for again: a byte may be one
		x, y = y, x
	}
	if len(x) != len(y) {
		return cmp.Compare(len(x), len(y))
	}
	return strings.Compare(x, y)
}

func (a ep) lt(b ep) bool { return a.cmp(b) < 0 }
func (a ep) le(b ep) bool { return a.cmp(b) <= 0 }

func minE(a, b ep) ep {
	if a.lt(b) {
		return a
	}
	return b
}

func maxE(a, b ep) ep {
	if b.lt(a) {
		return a
	}
	return b
}

// add is exact in the representation; ok says whether the sum is an end.
func (a ep) add(b ep) (ep, bool) {
	if a.x != "" || b.x != "" {
		return fromBig(new(big.Int).Add(a.big(), b.big()))
	}
	l, c := bits.Add64(a.l, b.l, 0)
	m, c2 := bits.Add64(a.m, b.m, c)
	out := ep{h: a.h + b.h + int64(c2), m: m, l: l}
	if !out.ok() {
		// past E: the exact sum, two ends' sum being exact in 192 bits
		return fromBig(new(big.Int).Add(a.big(), b.big()))
	}
	return out, true
}

// neg is total on E, which is symmetric, and on an exact end.
func (a ep) neg() ep {
	if a.x != "" {
		out, _ := fromBig(new(big.Int).Neg(a.big()))
		return out
	}
	l, b := bits.Sub64(0, a.l, 0)
	m, b2 := bits.Sub64(0, a.m, b)
	return ep{h: -a.h - int64(b2), m: m, l: l}
}

func (a ep) sub(b ep) (ep, bool) { return a.add(b.neg()) }

func (a ep) abs() ep {
	if a.sign() < 0 {
		return a.neg()
	}
	return a
}

func (a ep) mul(b ep) (ep, bool) {
	x, okx := a.i64()
	y, oky := b.i64()
	if okx && oky {
		// |x|·|y| ≤ 2¹²⁶, so the unsigned 128-bit product is exact, and an
		// end; the sign is applied after.
		ux, uy := uint64(x), uint64(y)
		if x < 0 {
			ux = uint64(-x) // 2⁶³ for MinInt64, which is its magnitude
		}
		if y < 0 {
			uy = uint64(-y)
		}
		hi, lo := bits.Mul64(ux, uy)
		out := ep{h: 0, m: hi, l: lo}
		if (x < 0) != (y < 0) {
			out = out.neg()
		}
		return out, true
	}
	return fromBig(new(big.Int).Mul(a.big(), b.big()))
}

// quo truncates toward zero (integers.md §3); b ≠ 0. |a/b| ≤ |a|, so the
// quotient is always an end.
func (a ep) quo(b ep) ep {
	x, okx := a.i64()
	y, oky := b.i64()
	if okx && oky && !(x == math.MinInt64 && y == -1) {
		return ei(x / y)
	}
	out, _ := fromBig(new(big.Int).Quo(a.big(), b.big()))
	return out
}

func (a ep) big() *big.Int {
	if a.x != "" {
		v := new(big.Int).SetBytes([]byte(a.x[1:]))
		if a.x[0] == '-' {
			v.Neg(v)
		}
		return v
	}
	if v, ok := a.i64(); ok {
		return big.NewInt(v)
	}
	mag := a.abs()
	out := new(big.Int).SetUint64(uint64(mag.h))
	out.Lsh(out, 64)
	out.Or(out, new(big.Int).SetUint64(mag.m))
	out.Lsh(out, 64)
	out.Or(out, new(big.Int).SetUint64(mag.l))
	if a.h < 0 {
		out.Neg(out)
	}
	return out
}

var bigSat = new(big.Int).Lsh(big.NewInt(1), 190)

// fromBig is an integer as an end: in the three words inside E, exact past it,
// and none only past 2^(2²⁰) or, under PlantEndsSaturate, past E as before.
func fromBig(v *big.Int) (ep, bool) {
	if v.IsInt64() {
		return ei(v.Int64()), true
	}
	if v.CmpAbs(bigSat) >= 0 {
		if PlantEndsSaturate || v.BitLen() >= endCap {
			return ep{}, false
		}
		return ep{x: pastE(v)}, true
	}
	mag := new(big.Int).Abs(v)
	mask := new(big.Int).SetUint64(math.MaxUint64)
	lo := new(big.Int).And(mag, mask).Uint64()
	mid := new(big.Int).And(new(big.Int).Rsh(mag, 64), mask).Uint64()
	hi := new(big.Int).Rsh(mag, 128).Uint64()
	out := ep{h: int64(hi), m: mid, l: lo}
	if v.Sign() < 0 {
		out = out.neg()
	}
	return out, true
}

// PlantEndsSaturate replaces an end past 2¹⁹⁰ by ∞, as ADR 0105 did: `sq`'s
// c·(c + n) ≈ 2¹⁹³ is then unbounded above, and its claim 0..2^400 refused
// (TestAClaimAboveTheWordIsDecided).
var PlantEndsSaturate bool

func (a ep) String() string { return a.big().String() }

// Format prints the integer for every verb, so `%d` in a type string prints
// the number and not the struct.
func (a ep) Format(f fmt.State, verb rune) { fmt.Fprint(f, a.String()) }

// floorDivE and ceilDivE are ⌊a/b⌋ and ⌈a/b⌉ for b ≠ 0; each is an end when a
// is, since its magnitude is at most |a|, or |a| + 1 ≤ 2¹⁹⁰ − 1 when |b| = 1
// cannot round.
func floorDivE(a, b ep) ep {
	if x, ok := a.i64(); ok {
		if y, ok := b.i64(); ok && !(x == math.MinInt64 && y == -1) {
			q := x / y
			if x%y != 0 && (x < 0) != (y < 0) {
				q--
			}
			return ei(q)
		}
	}
	out, _ := fromBig(floorBig(a.big(), b.big()))
	return out
}

func ceilDivE(a, b ep) ep {
	return floorDivE(a.neg(), b).neg()
}

// floorBig is ⌊a/b⌋ in math/big.
func floorBig(a, b *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(a, b, new(big.Int))
	if r.Sign() != 0 && (r.Sign() < 0) != (b.Sign() < 0) {
		q.Sub(q, big.NewInt(1))
	}
	return q
}

// isqrtE is ⌊√n⌋ for n ≥ 0.
func isqrtE(n ep) ep {
	if x, ok := n.i64(); ok {
		return ei(isqrt(x))
	}
	out, _ := fromBig(new(big.Int).Sqrt(n.big()))
	return out
}

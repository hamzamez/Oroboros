package eval

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
)

// EVERY SET OF NUMBERS IS A PART OF ℚ (ADR 0188), so S ⊆ T is asked of any two of them alike: ℤ and its ranges are the grid of step 1, D(k, lo..hi) that of step 10⁻ᵏ, and a binary format's numbers have the
// step of the place they stand at. 0..9 ⊆ D(1, 0..10) was answered no, integers and numbers with a point being taken for two kinds of value (setcase-2026-12-29).

// PlantIntsNoNumbers takes them so again (TestASetOfNumbersIsInAnother).
var PlantIntsNoNumbers bool

// numset is a set of numbers: ℚ, the grid of the multiples of 1/d, or a format's, between two ends that are elements of it, nil where there is none.
type numset struct {
	all    bool
	d      *big.Int
	g      core.Grid
	lo, hi *big.Rat
}

func numsetOf(ty string) (s numset, ok bool) {
	rat := func(n *big.Int) *big.Rat {
		if n == nil {
			return nil
		}
		return new(big.Rat).SetInt(n)
	}
	if ty == core.NumType {
		return numset{all: true}, true
	}
	if lo, hi, is := endsOf(ty); is {
		return numset{d: big.NewInt(1), lo: rat(lo), hi: rat(hi)}, true
	}
	if d, lo, hi, is := core.GridRange(ty); is {
		return numset{d: d, lo: rat(lo), hi: rat(hi)}, true
	}
	if !core.IsF64Set(ty) {
		return s, false
	}
	s.g, _ = core.FloatGrid(ty)
	if lo, hi, is := core.F64Range(ty); is {
		s.lo, s.hi = lo.Rat(), hi.Rat()
	} else {
		s.hi = s.g.Max()
		s.lo = new(big.Rat).Neg(s.hi)
	}
	return s, true
}

// has is whether x is in s.
func (s numset) has(x *big.Rat) bool {
	switch {
	case s.all:
		return true
	case s.lo != nil && x.Cmp(s.lo) < 0 || s.hi != nil && x.Cmp(s.hi) > 0:
		return false
	case s.d != nil:
		return new(big.Rat).Mul(x, new(big.Rat).SetInt(s.d)).IsInt()
	}
	return s.g.Contains(x)
}

// in is whether s ⊆ t, s not empty; known is false of two formats where neither the formats nor a few of s's numbers say. Each end of s is one of its elements, so both must be in t. Between them:
//   - of a grid's multiples of 1/d two stand side by side, so 1/d, their difference, is a multiple of t's step where t is a grid, which is enough. Where t is a format of p digits, one of the two has an odd
//     numerator, so 1/d is a power of two no less than the format's least number, and no numerator is past 2ᵖ, after which every other one is missing;
//   - a format's numbers are all multiples of its step at the one nearest 0, and the next one stands that step from it.
func (s numset) in(t numset) (is, known bool) {
	if t.all || s.all {
		return t.all, true
	}
	if s.lo == nil && t.lo != nil || s.hi == nil && t.hi != nil || s.lo != nil && !t.has(s.lo) || s.hi != nil && !t.has(s.hi) {
		return false, true
	}
	if s.lo != nil && s.hi != nil && s.lo.Cmp(s.hi) == 0 {
		return true, true
	}
	if s.d != nil {
		if t.d != nil {
			return new(big.Int).Mod(t.d, s.d).Sign() == 0, true
		}
		most := new(big.Rat).Abs(s.lo) // a format has ends, so s has both
		if h := new(big.Rat).Abs(s.hi); h.Cmp(most) > 0 {
			most = h
		}
		whole := new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(t.g.P)))
		return t.g.Contains(new(big.Rat).SetFrac(big.NewInt(1), s.d)) && most.Mul(most, new(big.Rat).SetInt(s.d)).Cmp(whole) <= 0, true
	}
	near, toward := s.lo, 1 // the one nearest 0, and which way the next one is
	if s.lo.Sign() <= 0 {
		if near = s.hi; s.hi.Sign() >= 0 {
			near = new(big.Rat)
		}
		if s.hi.Sign() <= 0 {
			toward = -1
		}
	}
	step := s.g.Spacing(near)
	if t.d != nil {
		return new(big.Rat).Mul(step, new(big.Rat).SetInt(t.d)).IsInt(), true
	}
	if !t.has(new(big.Rat).Add(near, new(big.Rat).Mul(step, big.NewRat(int64(toward), 1)))) {
		return false, true
	}
	return true, s.g.P <= t.g.P && s.g.Emin-s.g.P >= t.g.Emin-t.g.P
}

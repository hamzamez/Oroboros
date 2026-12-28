package ir

import "math/big"

// A LAW OF BITS IS A LAW OF ONE BIT. An integer is the set of the places its two's complement holds a 1 at, a finite set or, of a negative one, all but finitely many; `&`, `|` and `⊕` are what is done of
// sets, place by place, so ℤ is a Boolean algebra, a part of {0,1}^ℕ. Two of its terms are one for every value of their variables iff they are in {0,1} (Birkhoff 1935: an identity of the algebra of
// two elements is one of all), and a constant is one of its bits at each place. So ∀ a, b, c ∈ 0..2^64-1 : (a | b) | c == a | (b | c) is eight cases, where it had 2^192 and was undecided.
//
// A RANGE [0, 2ᵏ) IS A CUBE, every choice of its k bits an element of it, and so are [−2ᵏ, 2ᵏ), whose bits from k on are its sign, ℕ and ℤ. Of these the answer is complete: where the terms differ at a
// place, the values that have those bits there are in the cubes and are a counterexample. Another range lies in a cube: what holds of the cube holds of it, and what does not is not known here.

// bitCube is the least cube a quantifier's variable lies in: its bits from k on are 0, or its sign where it may be negative; k < 0 where it has no end. whole says it is the variable's whole range.
type bitCube struct {
	k      int
	signed bool
	whole  bool
}

// PlantOneBitNoSign leaves out the place past every end and constant, a sign's: `a & 255 == a` of every integer (TestALawOfBitsIsOfOneBit).
var PlantOneBitNoSign bool

// PlantOneBitAnyRange takes what is false of a range's cube for false of the range (TestALawOfBitsIsOfOneBit).
var PlantOneBitAnyRange bool

// OfOneBit decides a closed ∀ of equalities of bitwise terms: known is false where p says anything else.
func OfOneBit(p *Prop) (holds, known bool) { return oneBit(p, map[string]bitCube{}, true) }

func oneBit(p *Prop, at map[string]bitCube, whole bool) (holds, known bool) {
	switch p.K {
	case PTrue:
		return true, true
	case PAnd:
		holds, known = true, true
		for _, q := range p.Subs {
			h, k := oneBit(q, at, whole)
			if k && !h {
				return false, true
			}
			known = known && k
		}
		return known, known
	case PForall:
		if _, had := at[p.X]; had {
			return false, false
		}
		c := cubeOf(p.Subs[0], p.X)
		at[p.X] = c
		defer delete(at, p.X)
		return oneBit(p.Subs[1], at, whole && c.whole)
	case PCmp:
		switch whole = whole || PlantOneBitAnyRange; p.Rel {
		case "eq":
			return sameBits(p.L, p.R, at, whole)
		case "le":
			return bitsBelow(p.L, p.R, 0, at, whole)
		case "lt":
			return bitsBelow(p.L, p.R, 1, at, whole)
		case "ge":
			return bitsBelow(p.R, p.L, 0, at, whole)
		case "gt":
			return bitsBelow(p.R, p.L, 1, at, whole)
		}
	}
	return false, false
}

// sameBits is l == r for every value of the cubes: at each place, for each choice of the variables' bits there.
func sameBits(l, r *Expr, at map[string]bitCube, whole bool) (holds, known bool) {
	place := map[string]int{}
	top, ok := bitTop(l, at, place)
	t, ok2 := bitTop(r, at, place)
	if !ok || !ok2 {
		return false, false
	}
	for x := range place {
		top = max(top, at[x].k)
	}
	top = max(top, t)
	if n := len(place); n > 16 || (top+1)<<n > 1<<20 {
		return false, false
	}
	if PlantOneBitNoSign {
		top--
	}
	for j := 0; j <= top; j++ { // the last is every place past the ends and the constants
	next:
		for b := uint(0); b < 1<<len(place); b++ {
			for x, i := range place {
				if c := at[x]; b>>i&1 == 1 && !c.signed && c.k >= 0 && j >= c.k {
					continue next // no element has a 1 there
				}
			}
			if bitAtPlace(l, j, b, place) != bitAtPlace(r, j, b, place) {
				return false, whole
			}
		}
	}
	return true, true
}

// PlantOneBitEndless takes a term of numbers with no end for one of the places below its constants (TestALawOfBitsIsOfOneBit).
var PlantOneBitEndless bool

// bitsBelow is l + by <= r for every value of the cubes, by the least and the greatest of each: a term's bits at two places are of different bits of its variables, so its greatest value has at each place the
// greatest bit it can have there. Where one side is a number and no variable has a sign, that value is had, and the answer is complete.
func bitsBelow(l, r *Expr, by int64, at map[string]bitCube, whole bool) (holds, known bool) {
	_, high, had, ok := bitEnds(l, at)
	low, _, had2, ok2 := bitEnds(r, at)
	if !ok || !ok2 || high == nil || low == nil {
		return false, false
	}
	if new(big.Int).Add(high, big.NewInt(by)).Cmp(low) <= 0 {
		return true, true
	}
	return false, whole && had && had2 && (l.K == EConst || r.K == EConst)
}

// bitEnds are the least and the greatest value of a bitwise term over the cubes, nil where it has none that is known; had says they are values of it.
func bitEnds(e *Expr, at map[string]bitCube) (low, high *big.Int, had, ok bool) {
	place := map[string]int{}
	top, ok := bitTop(e, at, place)
	if !ok {
		return nil, nil, false, false
	}
	endless := false
	had = true
	for x := range place {
		c := at[x]
		top = max(top, c.k)
		endless = endless || c.k < 0 && !PlantOneBitEndless
		had = had && !c.signed && c.k >= 0
	}
	if len(place) > 16 || (top+1)<<len(place) > 1<<20 {
		return nil, nil, false, false
	}
	column := func(j int, sign bool) (least, most uint) {
		least = 1
	next:
		for b := uint(0); b < 1<<len(place); b++ {
			for x, i := range place {
				if c := at[x]; b>>i&1 == 1 && !c.signed && (sign || c.k >= 0 && j >= c.k) {
					continue next
				}
			}
			v := bitAtPlace(e, j, b, place)
			least, most = min(least, v), max(most, v)
		}
		return least, most
	}
	low, high = new(big.Int), new(big.Int)
	for j := 0; j < top; j++ {
		least, most := column(j, false)
		low.SetBit(low, j, least)
		high.SetBit(high, j, most)
	}
	sign := new(big.Int).Lsh(big.NewInt(1), uint(top))
	always, may := column(top, true)
	if _, most := column(top, false); always == 1 {
		high.Sub(high, sign)
	} else if most == 1 && endless { // a place past the constants may hold a 1, however far
		high = nil
	}
	if may == 1 { // it may be negative
		if low.Sub(low, sign); endless {
			low = nil
		}
	}
	return low, high, had, true
}

// bitTop is the first place from which every constant of e is its sign, and gives each of e's variables a number; ok is false where e is no bitwise term of the cubes' variables.
func bitTop(e *Expr, at map[string]bitCube, place map[string]int) (int, bool) {
	switch {
	case e == nil:
	case e.K == EConst:
		return e.N.BitLen(), true
	case e.K == EVar:
		if _, ok := at[e.X]; ok {
			if _, had := place[e.X]; !had {
				place[e.X] = len(place)
			}
			return 0, true
		}
	case e.K == ESym && e.Spec == nil && len(e.Args) == 2 && bitwise(e.X):
		a, ok := bitTop(e.Args[0], at, place)
		b, ok2 := bitTop(e.Args[1], at, place)
		return max(a, b), ok && ok2
	case e.K == EMod && e.R.K == EConst && powerOfTwo(e.R.N): // x mod 2ᵏ is x & (2ᵏ − 1)
		a, ok := bitTop(e.L, at, place)
		return max(a, e.R.N.BitLen()), ok
	}
	return 0, false
}

func bitAtPlace(e *Expr, j int, b uint, place map[string]int) uint {
	switch e.K {
	case EConst:
		return e.N.Bit(j)
	case EVar:
		return b >> place[e.X] & 1
	case EMod:
		if j >= e.R.N.BitLen()-1 {
			return 0
		}
		return bitAtPlace(e.L, j, b, place)
	}
	x, y := bitAtPlace(e.Args[0], j, b, place), bitAtPlace(e.Args[1], j, b, place)
	switch LanguageOp[e.X] {
	case OAnd:
		return x & y
	case OOr:
		return x | y
	}
	return x ^ y
}

// bitwise is whether the logic's symbol of that name is done place by place.
func bitwise(name string) bool {
	o, ok := LanguageOp[name]
	return ok && (o == OAnd || o == OOr || o == OXor)
}

func powerOfTwo(n *big.Int) bool {
	return n.Sign() > 0 && int(n.TrailingZeroBits()) == n.BitLen()-1
}

// cubeOf is the least cube of what a quantifier's domain says of its variable. What it says beside two ends only leaves less.
func cubeOf(d *Prop, x string) bitCube {
	var lo, hi *big.Int
	all := true
	ps := []*Prop{d}
	if d.K == PAnd {
		ps = d.Subs
	}
	for _, p := range ps {
		is := func(e *Expr) bool { return e != nil && e.K == EVar && e.X == x }
		n := func(e *Expr) bool { return e != nil && e.K == EConst }
		switch {
		case p.K == PTrue:
		case p.K == PCmp && p.Rel == "le" && n(p.L) && is(p.R):
			if lo == nil || p.L.N.Cmp(lo) > 0 {
				lo = p.L.N
			}
		case p.K == PCmp && p.Rel == "le" && is(p.L) && n(p.R):
			if hi == nil || p.R.N.Cmp(hi) < 0 {
				hi = p.R.N
			}
		default:
			all = false
		}
	}
	one := big.NewInt(1)
	c := bitCube{k: -1, signed: lo == nil || lo.Sign() < 0}
	width := func(n *big.Int) int { // how many bits below its sign
		if n.Sign() < 0 {
			return new(big.Int).Not(n).BitLen()
		}
		return n.BitLen()
	}
	switch {
	case lo == nil && hi == nil:
		c.whole = all
	case hi == nil:
		c.whole = all && lo.Sign() == 0
	case lo == nil:
	default:
		if hi.Cmp(lo) < 0 { // empty: true of all its elements, and false of none
			break
		}
		c.k = max(width(lo), width(hi))
		if !c.signed {
			c.k = width(hi)
		}
		end := new(big.Int).Lsh(one, uint(c.k))
		c.whole = all && new(big.Int).Add(hi, one).Cmp(end) == 0 && (lo.Sign() == 0 || new(big.Int).Neg(lo).Cmp(end) == 0)
	}
	return c
}

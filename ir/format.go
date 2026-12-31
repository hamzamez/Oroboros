package ir

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"

	"github.com/hamzamez/oroboros/core"
)

// WHAT FORMAT A DOUBLE LIES IN (ADR 0291). For p ≥ 0 and q ∈ ℤ let Φ(p, q) = {m·2^e : |m| < 2ᵖ, e ≥ q}. A binary format is one between two bounds,
//
//	float(2, p, emin, emax) = Φ(p, emin − p + 1) ∩ [−MAX, MAX]
//
// and Φ(p, q) ⊆ Φ(p′, q′) where p ≤ p′ and q ≥ q′. So the Φ's are a lattice under inclusion, the product of two chains, and x's format is a fact beside its interval: the join of two is (max p, min q), a constant's is its own
// odd part's length and 2-adic valuation, and an element of ℤ is in Φ(_, 0).
//
// REDUCED BY THE INTERVAL: x = m·2^e with e ≥ q is k·2^q, k an integer, so |x| ≤ 2^(q+n) gives |k| ≤ 2ⁿ, and x ∈ Φ(n, q), 2ⁿ·2^q being 1·2^(q+n). An integer of at most 2²⁴ is so a `float`.
type format struct {
	known bool // false: any element of F64, and of ℝ in a term
	p, q  int
}

// noQ is the valuation of 0, in every format.
const noQ = math.MaxInt32

func formatOf(g core.Grid) format {
	if g == core.GridF64 {
		return format{}
	}
	return format{true, g.P, g.Emin - g.P + 1}
}

// formatOfRat is a constant's, and nothing of one that is no sum of powers of two.
func formatOfRat(q *big.Rat) format {
	if q.Sign() == 0 {
		return format{true, 0, noQ}
	}
	d := q.Denom()
	if d.TrailingZeroBits() != uint(d.BitLen()-1) {
		return format{}
	}
	n := new(big.Int).Abs(q.Num())
	z := int(n.TrailingZeroBits())
	return format{true, n.BitLen() - z, z - (d.BitLen() - 1)}
}

func (a format) join(b format) format {
	if !a.known || !b.known {
		return format{}
	}
	return format{true, max(a.p, b.p), min(a.q, b.q)}
}

// meet is one that holds of x where both do: the smaller of the two where they are ordered.
func (a format) meet(b format) format {
	if !a.known || b.known && b.within(a) {
		return b
	}
	return a
}

func (a format) within(b format) bool {
	return !b.known || a.known && (a.p <= b.p && a.q >= b.q || PlantFormatUnasked)
}

// PlantFormatUnasked takes any two formats for ordered: a double of 50 bits is given where a `float` is asked (TestAFormatIsAsked).
var PlantFormatUnasked bool

// reduced is a's format with what the interval says of it.
func (a rv) reduced() format {
	if !a.g.known || a.empty() || a.g.q == noQ {
		return a.g
	}
	m := a.mag()
	if m == 0 {
		return format{true, 0, noQ}
	}
	if math.IsInf(m, 0) {
		return a.g
	}
	_, e := math.Frexp(m) // m ≤ 2^e
	if fr, _ := math.Frexp(m); fr == 0.5 {
		e-- // m = 2^(e−1)
	}
	if n := e - a.g.q; n >= 0 && n < a.g.p {
		return format{true, n, a.g.q}
	}
	return a.g
}

// intFormat is an integer's, of any size: its interval reduces it.
var intFormat = format{true, bits.UintSize * 32, 0}

// maxOf is a format's own interval, [−MAX, MAX].
func maxOf(g core.Grid) rv {
	m, _ := g.Max().Float64()
	return rv{lo: -m, hi: m, g: formatOf(g)}
}

// roundedOnto is where r(t) lies, t in a: r is monotone, so between the ends rounded, and in the format.
func (a rv) roundedOnto(g core.Grid) rv {
	if g == core.GridF64 {
		return a.meet(rvF64)
	}
	if a.empty() {
		return a
	}
	m := maxOf(g)
	b := rv{lo: math.Max(a.lo, m.lo), hi: math.Min(a.hi, m.hi)}
	if b.empty() {
		return m
	}
	end := func(x float64) float64 {
		f, _ := g.Round(new(big.Rat).SetFloat64(x), core.RoundNearest).Float64()
		return f
	}
	return rv{lo: end(b.lo), hi: end(b.hi), g: m.g}
}

// showMax is where a rounding to the nearest leaves a format, half a unit past its greatest element 2^(emax+1) − 2^(emax−p+1).
func showMax(g core.Grid) string {
	return fmt.Sprintf("2^%d - 2^%d", g.Emax+1, g.Emax-g.P)
}

// innocuous says that of a and b in g, r_g(r_F64(a ∘ b)) = r_g(a ∘ b) for ∘ ∈ {+, −, ·, ÷} (Figueroa 1995). THEOREM. It holds where 53 ≥ 2p + 2 and no such a ∘ b leaves F64's normal numbers but where it is exact:
//
//   - a product has 2p ≤ 53 digits and a last place of 2·(emin − p + 1) or more, so F64 holds it: one rounding;
//   - a sum is a multiple of 2^(emin−p+1), exact where it is subnormal in g, and elsewhere Figueroa's;
//   - a quotient that lies on no midpoint m of g, m of p + 1 digits or fewer, has |a − m·b| ≥ one unit of m·b's last place, so |a/b − m| ≥ 2^−(2p+1)·m > 2⁻⁵³·m: r_F64 does not carry it onto m, nor past it.
//
// PlantDoubleRounding drops it with the operands' obligation (TestARoundingOntoAFloatIsOne).
func innocuous(g core.Grid) bool {
	last := g.Emin - g.P + 1
	return core.GridF64.P >= 2*g.P+2 && 2*last >= core.GridF64.Emin-core.GridF64.P+1 && last-(g.Emax+1) >= core.GridF64.Emin && g.Emax+1-last <= core.GridF64.Emax && 2*g.Emax+2 <= core.GridF64.Emax
}

var PlantDoubleRounding bool

// mostScale is the power of two an operand may be scaled by: 2^±64 and what it makes of F32's numbers are far inside F64's exponents.
const mostScale = 64

// innocuousScaled is innocuous where operands are numbers of g by powers of two, x·2^k with |k| ≤ mostScale, which F64 holds exactly: they have p digits still, and are on g's grid no more. THEOREM. The two roundings are one of
// a product and of a quotient whatever is scaled, whose proofs above are of digits alone; and of a sum of which ONE operand is scaled, where 52 ≥ 2p + 2.
//
// Let z = a + y with a in g and y scaled, m a midpoint of g, z ≠ m, and 2^e ≤ |m| < 2^(e+1). F64 has m, so r_F64 is wrong only where |z − m| ≤ 2^(e−52), and then
//
//   - where |y| ≤ |m|/4, |a| > |m|/2, and a ≠ m, since m is a midpoint: |a − m| is a unit of one of them, 2^(e−p) or more, so |y| > 2^(e−p−1), and the last place of y is 2^(e−2p) or more;
//   - else, where y = m, z − m = a, a multiple of g's last place, and m is subnormal in g: |a| ≥ 2^(e−p);
//   - else |y − m| ≥ 2^(e−p−1), so |a| > 2^(e−p−2), and the last place of a is 2^(e−2p−1) or more.
//
// Each time z − m is a multiple of 2^(e−2p−1), and is not 0. WITH BOTH SCALED IT IS FALSE: a may be m, 2^−150, and y be 2^−210, which F64 loses beside it, and g then rounds a tie that there was not. PlantBothScaled.
func innocuousScaled(g core.Grid, op string, scaled int) bool {
	last := g.Emin - g.P + 1
	if !innocuous(g) || 2*(last-mostScale) < core.GridF64.Emin-core.GridF64.P+1 || last-(g.Emax+1)-2*mostScale < core.GridF64.Emin || 2*(g.Emax+1+mostScale) > core.GridF64.Emax ||
		g.Emax+1-last+2*mostScale > core.GridF64.Emax {
		return false
	}
	return op == "*" || op == "÷" || (scaled == 1 || PlantBothScaled) && core.GridF64.P-1 >= 2*g.P+2
}

// PlantBothScaled takes a sum of two scaled operands for one rounding (TestAScaledOperandIsExact).
var PlantBothScaled bool

// scaled is t with each operand that is a number by a power of two, `x * 0.5` or `x ÷ 2`, made that double, which is exact where the number is of the format g (raylib's wall 51, `round(F32, 640 - x * 0.5)`). nil where an operand
// is another term.
func (d *doubles) scaled(r *Region, t *pterm, g core.Grid, what string, src *core.Term) *pterm {
	out, n := &pterm{op: t.op, v: t.v, kids: append([]*pterm(nil), t.kids...)}, 0
	for i, k := range t.kids {
		if k.op == "" {
			continue
		}
		x := d.byPowerOfTwo(k)
		if x == nil {
			return nil
		}
		y := d.fresh(core.F64Name)
		if !d.realize(r, k, y, core.GridF64, what, src) {
			return nil
		}
		d.within = append(d.within, inSet{v: x.v, in: maxOf(g), what: what, of: true, line: d.line})
		out.kids[i] = &pterm{v: y, exact: true}
		n++
	}
	if n > 0 && !innocuousScaled(g, t.op, n) {
		return nil
	}
	return out
}

// byPowerOfTwo is x where t is x·2^k or x ÷ 2^k, |k| ≤ mostScale, x a double.
func (d *doubles) byPowerOfTwo(t *pterm) *pterm {
	if t.op != "*" && t.op != "÷" {
		return nil
	}
	for i, k := range t.kids {
		x := t.kids[1-i]
		q, ok := d.constOf(k)
		if !ok || x.op != "" || !d.isDouble(x.v) || t.op == "÷" && i == 0 {
			continue
		}
		n, m := new(big.Int).Abs(q.Num()), q.Denom()
		one := func(v *big.Int) bool {
			return v.Sign() > 0 && int(v.TrailingZeroBits()) == v.BitLen()-1 && v.BitLen() <= mostScale+1
		}
		if one(n) && one(m) {
			return x
		}
	}
	return nil
}

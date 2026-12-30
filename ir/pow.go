package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE POWER (ADR 0185): xⁿ for x ∈ ℤ and n ∈ ℕ, the monoid homomorphism
// n ↦ xⁿ of (ℕ, +, 0) into (ℤ, ·, 1), so x^(m + n) = x^m · x^n and x⁰ = 1, 0⁰
// included. It is one operation of the IR for the decision, which bounds it by
// powIV, and is then expanded by its definition, square-and-multiply over n's
// digits base 2 (ExpandPow).

// powIV is the image of x ∈ [lo, hi], n ∈ [c, d] ⊆ ℕ under xⁿ, hulled. For a
// fixed k, x ↦ xᵏ is monotone for odd k, and for even k monotone on each side
// of 0 (pointPowIV, exact). For a fixed x, |x|ᵏ is monotone in k when |x| ≥ 1
// and xᵏ ∈ {0, 1} when x = 0, so over k ∈ [c, d] the extremes of xᵏ lie at
// k ∈ {c, c + 1, d − 1, d}, the two least and the two greatest of each parity.
// An end past 2^(2²⁰) bits is ∞ on its side, as every end of the domain is.
func powIV(x, n iv) iv {
	if x.bot || n.bot {
		return ivBot
	}
	c := new(big.Int)
	if !n.nlo && n.lo.sign() > 0 {
		c = n.lo.big()
	}
	inUnit := !x.nlo && !x.phi && !x.lo.lt(ei(-1)) && !ei(1).lt(x.hi)
	if n.phi || !x.finite() {
		// an unbounded exponent or base: within [−1, 1] if the base is, its sign
		// otherwise only where the base cannot be negative
		switch {
		case inUnit && !x.lo.lt(ei(0)):
			return rangeIV(0, 1)
		case inUnit:
			return rangeIV(-1, 1)
		case !x.nlo && x.lo.sign() >= 0:
			return iv{lo: ei(0), phi: true}
		}
		return ivTop
	}
	d := n.hi.big()
	if d.Sign() < 0 {
		return ivBot // no n ≥ 0: the `where` refuses the call
	}
	out, first := iv{}, true
	for _, k := range []*big.Int{c, new(big.Int).Add(c, big.NewInt(1)), new(big.Int).Sub(d, big.NewInt(1)), d} {
		if k.Cmp(c) < 0 || k.Cmp(d) > 0 {
			continue
		}
		p := pointPowIV(x, k)
		if first {
			out, first = p, false
		} else {
			out = joinIV(out, p)
		}
	}
	return out
}

// pointPowIV is the image of [lo, hi] under x ↦ xᵏ, exact: monotone for odd
// k, for even k the square's shape (sqIV's), m^k to M^k with m the least |x|.
func pointPowIV(x iv, k *big.Int) iv {
	if k.Sign() == 0 {
		return exactIV(1)
	}
	pow := func(e ep) (ep, bool) {
		b := e.big()
		if b.CmpAbs(big.NewInt(1)) > 0 && (!k.IsInt64() || powBits(b.BitLen(), k).Cmp(big.NewInt(endCap)) > 0) {
			return ep{}, false
		}
		if !k.IsInt64() {
			// |b| ≤ 1
			v := new(big.Int).Set(b)
			if b.Sign() < 0 && k.Bit(0) == 0 {
				v.Neg(v)
			}
			return fromBig(v)
		}
		return fromBig(new(big.Int).Exp(b, k, nil))
	}
	end := func(e ep, side int) iv {
		v, ok := pow(e)
		if !ok {
			if side < 0 {
				return iv{nlo: true, hi: eMax.neg()}
			}
			return iv{lo: eMax, phi: true}
		}
		return rangeE(v, v)
	}
	if k.Bit(0) == 1 {
		lo, hi := end(x.lo, x.lo.sign()), end(x.hi, x.hi.sign())
		return joinIV(lo, hi)
	}
	m := ei(0)
	switch {
	case x.lo.sign() > 0:
		m = x.lo
	case x.hi.sign() < 0:
		m = x.hi.neg()
	}
	return joinIV(end(m, 1), joinIV(end(x.lo.abs(), 1), end(x.hi.abs(), 1)))
}

// ExpandPow replaces each power by its definition, after the decision has
// read it as one operation, by square-and-multiply on n's digits base 2:
//
//	loop i = 0, e = n, r = 1, b = x {
//	    e == 0 || i >= 63 -> r
//	    else -> again(i + 1, e / 2, if e % 2 == 1 { r·b } else { r }, if e / 2 > 0 { b·b } else { b })
//	}
//
// THE LEMMA. Every product is x^k for some k ≤ n: b holds x^(2ⁱ), squared only
// while digits remain, so 2ⁱ ≤ n; r holds x^(n mod 2ⁱ). For |x| ≥ 1, |x|ᵏ is
// monotone in k, so |x^k| ≤ |xⁿ|; for |x| ≤ 1 every power is in [−1, 1]. So
// each product lies in [−M, M], M = max(1, |xⁿ|), and where the decision
// proved xⁿ in the word, M is read off the site's fact and each product is in
// the word by the lemma, which the intervals cannot see (r's box grows to
// x^(2ⁱ⁺¹ − 1)): the products carry it (Stmt.Lemma). Where xⁿ is not proven,
// no bound is carried: under -checked a product leaving the word means |xⁿ|
// does too (the lemma's contrapositive), so its trap is the power's; outside,
// the products are held in ℤ by the rung, as any product past the word is.
// n < 2⁶³ (an exponent in the word, which the decision asks), so 63 digits
// end the loop, which i makes plain to size-change termination.
func ExpandPow(tg *emit.Target, f *Func) int {
	var fs []fact
	analysed := false
	count := 0
	ren := map[V]V{}
	var region func(r *Region)
	region = func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				region(sub)
			}
			if s.Op != OPow || len(s.Args) != 2 || len(s.Res) != 1 {
				out = append(out, *s)
				continue
			}
			if !analysed {
				fs = analyse(tg, f)
				analysed = true
			}
			count++
			site := fs[s.Res[0]].v
			// THE LEMMA HOLDS AT ANY SIZE: every product is in [−M, M], M =
			// max(1, |xⁿ|), read off the site's fact itself, wherever it is
			// finite: in the word the products are words, past it they are
			// held exactly with their size bounded (K(ℕ*)'s numerals on windows,
			// whose lengths the widening alone leaves unbounded). The bound is
			// spelled exactly: factType's spelling clips to the word, and taken
			// so, 3^100 was computed in words and wrapped (powers-2026-11-27)
			// Not where xⁿ lies in U past S: a bound there would hold the
			// products in the unsigned word, where the decision traps the power
			// under -checked or holds it in ℤ, and a signed sink then refuses
			// what it would have trapped
			wLo, wHi := ei(tg.Word.Lo), ei(tg.Word.Hi)
			inS := site.within(wLo, wHi)
			inUOnly := !inS && (tg.Word.Unsigned || tg.Word.Pair) && site.within(ei(0), u64Max)
			bound := ""
			if site.finite() && !inUOnly && !PlantPowLemmaUnread {
				m := maxE(maxE(site.lo.abs(), site.hi.abs()), ei(1))
				bound = "int " + m.neg().big().String() + " " + m.big().String()
				if PlantPowBoundClipped {
					bound = factType(tg, rangeE(m.neg(), m))
				}
			}
			// the 63-digit cap only where n < 2⁶³ is proven; past it the loop
			// ends on e = 0 alone, correct for every n (x = −1's parity)
			ne := fs[s.Args[1]].v
			capped := !ne.phi && ne.hi.lt(two63)
			t := V(len(f.Types))
			f.Types = append(f.Types, f.Types[s.Res[0]])
			def := powTerm(bound, capped)
			if k := ne.lo; !ne.nlo && !ne.phi && !ne.lo.lt(ne.hi) && inS && k.within64() && !PlantKnownPowerLooped {
				def = powChain(bound, k.big().Int64())
			}
			out = inlineInto(f, out, def, s.Args, []V{t}, ren)
			// PROVEN, counted where it stood, as the decision counted `^`, the
			// site's fact ascribed (the definition is a homomorphism, RealizeOps)
			// and kept through the rung's erasure, which would lose the count.
			// UNPROVEN, no ascription: factType clips to the word, and a value
			// held in ℤ would be asserted a word (and computed in one); its
			// products are counted as what they are
			if bound != "" && inS {
				out = append(out, Stmt{Op: OThe, Type: factType(tg, site), Args: []V{t}, Res: s.Res, Src: s.Src,
					Mode: s.Mode, Realized: true})
			} else {
				ren[s.Res[0]] = t
			}
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	if count == 0 {
		return 0
	}
	f.rename(ren)
	Canonicalize(f)
	f.facts = nil
	return count
}

// DecideExpanded is the first decision of a lowered function, and the power
// by its definition after it (ADR 0185): decided as one operation, expanded
// before any representation is chosen, so its products are ordinary ones to
// the double word, the words and the rung; decided again. Every path that
// decides a function first takes it: an entry, a program function, a
// definition checked alone and a claim decided at its definition.
func DecideExpanded(tg *emit.Target, f *Func, checked bool) *Legality {
	leg := Decide(tg, f, checked)
	if ExpandPow(tg, f) > 0 {
		leg = Decide(tg, f, checked)
	}
	return leg
}

// powTerm is the definition as a function of (x, n), every statement a
// term's; bound, where not "", is the lemma's set of every product.
func powTerm(bound string, capped bool) *Func {
	c := &Func{Name: "pow"}
	nv := func(ty string) V {
		v := V(len(c.Types))
		c.Types = append(c.Types, ty)
		return v
	}
	x, n := nv("int"), nv("int")
	c.Params = []V{x, n}
	k := func(r *Region, v int64) V {
		o := nv("int")
		r.Stmts = append(r.Stmts, Stmt{Op: OConst, Lit: core.Int(v), Res: []V{o}, FromTerm: true})
		return o
	}
	op := func(r *Region, o Op, ty string, args ...V) V {
		res := nv(ty)
		s := Stmt{Op: o, Args: args, Res: []V{res}, FromTerm: true}
		if o == ODiv || o == ORem {
			s.Mode = MExact
		}
		if o == OMul && bound != "" {
			s.Lemma, s.Type = true, bound
		}
		r.Stmts = append(r.Stmts, s)
		return res
	}
	// the loop's body over (i, e, r, b)
	i, e, rr, b := nv("int"), nv("int"), nv("int"), nv("int")
	body := &Region{Params: []V{i, e, rr, b}}
	zero := k(body, 0)
	done := op(body, OEq, "bool", e, zero)
	stop := &Region{T: TBreak, Args: []V{rr}}
	step := &Region{}
	// i ≥ 63 ends it too where n < 2⁶³, so never with e > 0; otherwise
	// nothing does but e = 0
	sixty3 := k(step, 63)
	past := op(step, OGe, "bool", i, sixty3)
	if !capped {
		past = op(step, OLt, "bool", i, zero)
	}
	stop2 := &Region{T: TBreak, Args: []V{rr}}
	go1 := &Region{}
	two, one := k(go1, 2), k(go1, 1)
	bit := op(go1, ORem, "int", e, two)
	odd := op(go1, OEq, "bool", bit, one)
	rMul := &Region{}
	prod := op(rMul, OMul, "int", rr, b)
	rMul.T, rMul.Args = TYield, []V{prod}
	rKeep := &Region{T: TYield, Args: []V{rr}}
	r2 := nv("int")
	go1.Stmts = append(go1.Stmts, Stmt{Op: OIf, Args: []V{odd}, Res: []V{r2}, Sub: []*Region{rMul, rKeep}, FromTerm: true})
	e2 := op(go1, ODiv, "int", e, two)
	z2 := k(go1, 0)
	more := op(go1, OGt, "bool", e2, z2)
	bSq := &Region{}
	sq := op(bSq, OMul, "int", b, b)
	bSq.T, bSq.Args = TYield, []V{sq}
	bKeep := &Region{T: TYield, Args: []V{b}}
	b2 := nv("int")
	go1.Stmts = append(go1.Stmts, Stmt{Op: OIf, Args: []V{more}, Res: []V{b2}, Sub: []*Region{bSq, bKeep}, FromTerm: true})
	i2 := op(go1, OAdd, "int", i, one)
	go1.T, go1.Args = TContinue, []V{i2, e2, r2, b2}
	step.T, step.Cond, step.Then, step.Else = TBranch, past, stop2, go1
	body.T, body.Cond, body.Then, body.Else = TBranch, done, stop, step
	// the loop, from (0, n, 1, x)
	c.Body = &Region{Params: []V{x, n}}
	i0, r0 := k(c.Body, 0), k(c.Body, 1)
	res := nv("int")
	c.Body.Stmts = append(c.Body.Stmts, Stmt{Op: OLoop, Args: []V{i0, n, r0, x}, Res: []V{res}, Sub: []*Region{body}, FromTerm: true})
	c.Body.T, c.Body.Args = TYield, []V{res}
	return c
}

// longestChain is the last exponent whose power is written out: |x| ≥ 2 has its power in no word past it.
const longestChain = 64

func (k ep) within64() bool { return !k.lt(ei(0)) && !ei(longestChain).lt(k) }

// powChain is the definition at an exponent that is known, the loop's rounds one after another: x³ = x·x², where the loop asked three times which digits of 3 were left (found by writing the compiler's book, 2026-12-30). Its products are the loop's and
// no other, so the lemma is theirs too; the first is x itself, not 1·x. PlantKnownPowerLooped.
func powChain(bound string, k int64) *Func {
	c := &Func{Name: "pow", Types: []string{"int", "int"}, Params: []V{0, 1}}
	c.Body = &Region{Params: []V{0, 1}, T: TYield}
	put := func(s Stmt) V {
		v := V(len(c.Types))
		c.Types = append(c.Types, "int")
		s.Res, s.FromTerm = []V{v}, true
		c.Body.Stmts = append(c.Body.Stmts, s)
		return v
	}
	mul := func(a, b V) V {
		s := Stmt{Op: OMul, Args: []V{a, b}}
		if bound != "" {
			s.Lemma, s.Type = true, bound
		}
		return put(s)
	}
	r, b := V(-1), V(0)
	for ; k > 0; k >>= 1 {
		if k&1 == 1 {
			if r < 0 {
				r = b
			} else {
				r = mul(r, b)
			}
		}
		if k > 1 {
			b = mul(b, b)
		}
	}
	if r < 0 {
		r = put(Stmt{Op: OConst, Lit: core.Int(1)})
	}
	c.Body.Args = []V{r}
	return c
}

// PlantKnownPowerLooped expands a power of a known exponent by the loop of any, as before (TestAKnownPowerIsItsProducts).
var PlantKnownPowerLooped bool

// PlantPowBoundClipped spells the lemma's bound by factType, which clips it to
// the word: 3^100 is then computed in words and wraps
// (TestAPowerPastTheWordIsHeldInZ).
var PlantPowBoundClipped bool

// PlantPowLemmaUnread expands a power proven in the word with no bound on its
// products, as the intervals alone would: x ∈ 0..10, n ∈ 0..5's x^n, in the
// word, has its products refused (TestAPowerIsAMonoidHomomorphism).
var PlantPowLemmaUnread bool

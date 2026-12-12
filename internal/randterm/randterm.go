// Package randterm makes random programs of ℤ's operations, each with its meaning (randombits-2026-12-12). A term is its text in J,
// its value in math/big, and an interval that holds it, made by one walk; nothing of the value is the compiler's. The operations are
// ADR 0082's beside + − ·, at operands past 32 bits and inside conditionals, where a target has several forms of one operation and
// a wrong answer stood for six weeks: JavaScript's 32-bit `&` written in an arm whose and was not 32 bits. The interval keeps the
// arithmetic inside JavaScript's word, a product past it under a `mod`, so what is tried is the words' forms and not ℤ's.
package randterm

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
)

type bterm struct {
	text   string
	lo, hi *big.Int
	val    func(env []*big.Int) *big.Int
}

type bgen struct {
	r    *rand.Rand
	vars []bterm
}

var bword = new(big.Int).Lsh(big.NewInt(1), 52)

func bconst(v *big.Int) bterm {
	t := v.String()
	if v.Sign() < 0 {
		t = "(0 - " + new(big.Int).Neg(v).String() + ")"
	}
	return bterm{t, v, v, func([]*big.Int) *big.Int { return v }}
}

func bpow(k uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), k) }

// hullBits is the two's-complement window of both: [−2ᵏ, 2ᵏ), [0, 2ᵏ) where neither is negative, closed under &, | and ⊕.
func hullBits(a, b bterm) (*big.Int, *big.Int) {
	k := uint(0)
	for _, v := range []*big.Int{a.lo, a.hi, b.lo, b.hi} {
		if n := uint(v.BitLen()); n > k {
			k = n
		}
	}
	lo := new(big.Int)
	if a.lo.Sign() < 0 || b.lo.Sign() < 0 {
		lo.Neg(bpow(k))
	}
	return lo, new(big.Int).Sub(bpow(k), big.NewInt(1))
}

func (g *bgen) bin(op string, a, b bterm, lo, hi *big.Int, f func(z, x, y *big.Int) *big.Int) bterm {
	return bterm{"(" + a.text + " " + op + " " + b.text + ")", lo, hi, func(e []*big.Int) *big.Int {
		return f(new(big.Int), a.val(e), b.val(e))
	}}
}

func (g *bgen) leaf() bterm {
	if g.r.Intn(4) > 0 {
		return g.vars[g.r.Intn(len(g.vars))]
	}
	v := new(big.Int).Rand(g.r, bpow(uint(1+g.r.Intn(44))))
	if g.r.Intn(4) == 0 {
		v.Neg(v)
	}
	return bconst(v)
}

// fit is t where its interval is inside the word, and t mod a modulus else: what a program would write.
func (g *bgen) fit(t bterm) bterm {
	if new(big.Int).Neg(bword).Cmp(t.lo) < 0 && t.hi.Cmp(bword) < 0 {
		return t
	}
	return g.mod(t)
}

func (g *bgen) mod(t bterm) bterm {
	m := bpow(uint(8 * (1 + g.r.Intn(5))))
	if g.r.Intn(3) == 0 {
		m = big.NewInt(int64(2 + g.r.Intn(1<<30)))
	}
	return g.bin("mod", t, bconst(m), new(big.Int), new(big.Int).Sub(m, big.NewInt(1)), (*big.Int).Mod)
}

func (g *bgen) term(depth int) bterm {
	if depth == 0 {
		return g.leaf()
	}
	a, b := g.term(depth-1), g.leaf()
	if g.r.Intn(2) == 0 {
		b = g.term(depth - 1)
	}
	if g.r.Intn(2) == 0 {
		a, b = b, a
	}
	corners := func(f func(z, x, y *big.Int) *big.Int) (*big.Int, *big.Int) {
		var lo, hi *big.Int
		for _, x := range []*big.Int{a.lo, a.hi} {
			for _, y := range []*big.Int{b.lo, b.hi} {
				v := f(new(big.Int), x, y)
				if lo == nil || v.Cmp(lo) < 0 {
					lo = v
				}
				if hi == nil || v.Cmp(hi) > 0 {
					hi = v
				}
			}
		}
		return lo, hi
	}
	switch g.r.Intn(13) {
	case 0:
		lo, hi := corners((*big.Int).Add)
		return g.fit(g.bin("+", a, b, lo, hi, (*big.Int).Add))
	case 1:
		lo, hi := corners((*big.Int).Sub)
		return g.fit(g.bin("-", a, b, lo, hi, (*big.Int).Sub))
	case 2:
		lo, hi := corners((*big.Int).Mul)
		return g.fit(g.bin("*", a, b, lo, hi, (*big.Int).Mul))
	case 3, 4:
		lo, hi := hullBits(a, b)
		return g.bin("&", a, b, lo, hi, (*big.Int).And)
	case 5:
		lo, hi := hullBits(a, b)
		return g.bin("|", a, b, lo, hi, (*big.Int).Or)
	case 6:
		lo, hi := hullBits(a, b)
		return g.bin("⊕", a, b, lo, hi, (*big.Int).Xor)
	case 7:
		return bterm{"(~" + a.text + ")", new(big.Int).Not(a.hi), new(big.Int).Not(a.lo),
			func(e []*big.Int) *big.Int { return new(big.Int).Not(a.val(e)) }}
	case 8:
		k := uint(g.r.Intn(34))
		return g.fit(bterm{fmt.Sprintf("(%s << %d)", a.text, k), new(big.Int).Lsh(a.lo, k), new(big.Int).Lsh(a.hi, k),
			func(e []*big.Int) *big.Int { return new(big.Int).Lsh(a.val(e), k) }})
	case 9:
		k := uint(g.r.Intn(70))
		return bterm{fmt.Sprintf("(%s >> %d)", a.text, k), new(big.Int).Rsh(a.lo, k), new(big.Int).Rsh(a.hi, k),
			func(e []*big.Int) *big.Int { return new(big.Int).Rsh(a.val(e), k) }}
	case 10:
		return g.mod(a)
	default:
		x, y := g.leaf(), g.leaf()
		lo, hi := a.lo, a.hi
		if b.lo.Cmp(lo) < 0 {
			lo = b.lo
		}
		if b.hi.Cmp(hi) > 0 {
			hi = b.hi
		}
		return bterm{"(if " + x.text + " < " + y.text + " { " + a.text + " } else { " + b.text + " })", lo, hi, func(e []*big.Int) *big.Int {
			if x.val(e).Cmp(y.val(e)) < 0 {
				return a.val(e)
			}
			return b.val(e)
		}}
	}
}

// Program is seed's definition of name over Params, and its value at a point, the parameters' values.
func Program(seed int64, name string) (string, func(point []*big.Int) *big.Int) {
	g := &bgen{r: rand.New(rand.NewSource(seed))}
	var head []string
	for i, p := range Params {
		i := i
		g.vars = append(g.vars, bterm{p.Name, p.Lo, p.Hi, func(e []*big.Int) *big.Int { return e[i] }})
		head = append(head, fmt.Sprintf("%s ∈ %s..%s", p.Name, bconst(p.Lo).text, p.Hi))
	}
	var body []string
	for k := 0; k < 3; k++ {
		x := g.term(2 + g.r.Intn(2))
		xk := fmt.Sprintf("x%d", k)
		body = append(body, "    "+xk+" = "+x.text)
		g.vars = append(g.vars, bterm{xk, x.lo, x.hi, x.val})
	}
	last := g.term(2)
	// every binding is read, or its value is no part of the answer
	text := "    " + last.text + " + (x0 ⊕ x1) + (x1 & x2)\n"
	n := len(g.vars)
	x0, x1, x2 := g.vars[n-3], g.vars[n-2], g.vars[n-1]
	return "fn " + name + "(" + strings.Join(head, ", ") + ") (Int) {\n" + strings.Join(body, "\n") + "\n" + text + "}\n",
		func(e []*big.Int) *big.Int {
			v := new(big.Int).Xor(x0.val(e), x1.val(e))
			v.Add(v, new(big.Int).And(x1.val(e), x2.val(e)))
			return v.Add(v, last.val(e))
		}
}

var Params = []struct {
	Name   string
	Lo, Hi *big.Int
}{
	{"a", new(big.Int), new(big.Int).Sub(bpow(32), big.NewInt(1))},
	{"b", new(big.Int), bpow(40)},
	{"c", new(big.Int).Neg(bpow(31)), new(big.Int).Sub(bpow(31), big.NewInt(1))},
	{"d", big.NewInt(0), big.NewInt(31)},
}

// Points are the parameters' ends and a few points between.
func Points(r *rand.Rand) [][]*big.Int {
	var out [][]*big.Int
	for k := 0; k < 8; k++ {
		var e []*big.Int
		for i, p := range Params {
			v := p.Hi
			switch {
			case k < 4 && (k>>(i%2))&1 == 0:
				v = p.Lo
			case k >= 4:
				w := new(big.Int).Sub(p.Hi, p.Lo)
				v = new(big.Int).Add(p.Lo, new(big.Int).Rand(r, w.Add(w, big.NewInt(1))))
			}
			e = append(e, v)
		}
		out = append(out, e)
	}
	return out
}

package golang

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// THE DOUBLE WORD ON GO IS ITS THEORY (iota-research §3.1, eshapes-research §3): ir.ExpandDouble writes every value of E as two
// digits of U and every operation of E as the theory's term over them (emit/double.oro), so what reaches this printer is the
// theory's kernel, the operations the theory leans on and cannot write over U (iota-research §3.1):
//
//	a + b, a − b, a · b of two words, into E:          bits.Add64, bits.Sub64, bits.Mul64, the result's two digits, a signed
//	                                                   word's high digit its sign extension (the products' cross terms);
//	h << 64 and x | l, the digits composed:            the digits renamed;
//	x >> k by a constant, x & m, read back:            the digits' shift, the low digit's and;
//	x / d and x % d of a natural:                      bits.Div64(h, l, d), one division, its precondition h < d the
//	                                                   theory's (divq, remq: h ∈ 0..d − 1 decided where the instance is
//	                                                   inlined; divw, remw: guarded);
//
// each exact on the values the decision proved in E. A value of E is a statement's result, never a join, a loop's variable or a
// table's element: the expansion takes those (kernel). Anything else is refused here, naming the theory.

// isDbl says v is held in the double word.
func (p *printer) isDbl(v ir.V) bool { return p.dbl[v] || p.dbl[p.pl.Res(v)] }

// readsDouble says s computes an intermediate in E or reads one back.
func (p *printer) readsDouble(s *ir.Stmt) bool { return p.pl.ReadsDouble(s, p.dbl) }

// kernel says f's double word is the theory's kernel: each value of E a statement's result, made and read back by the forms
// above. ir.ExpandDouble leaves nothing else on Go; a function it did not take is the decision's refusal before it reaches here.
func (p *printer) kernel() error {
	var err error
	bad := func(format string, a ...any) {
		if err == nil {
			err = fmt.Errorf("the double word reaches Go only as its theory's kernel (ir.ExpandDouble): "+format, a...)
		}
	}
	p.f.Walk(func(r *ir.Region) {
		for _, q := range r.Params {
			if p.dbl[q] || ir.DoubleTable(p.f.Types[q]) {
				bad("%%%d, a region's parameter of E", q)
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range append(append([]ir.V(nil), s.Args...), s.Res...) {
				if v >= 0 && int(v) < len(p.f.Types) && ir.DoubleTable(p.f.Types[v]) {
					bad("%%%d, a table of E", v)
				}
			}
			resE := false
			for _, v := range s.Res {
				resE = resE || p.dbl[v]
			}
			if !resE && !p.readsDouble(s) {
				continue
			}
			if len(s.Res) != 1 || s.Name != "" || len(s.Sub) > 0 || len(s.Args) != 2 {
				bad("(%s %s) of E", s.Op, s.Name)
				continue
			}
			e := func(j int) bool { return p.isDbl(s.Args[j]) }
			c := func(j int) (int64, bool) {
				d := p.pl.Const[p.pl.Res(s.Args[j])]
				if d == nil || d.Kind != core.KInt {
					return 0, false
				}
				return d.Int, true
			}
			ok := false
			switch s.Op {
			case ir.OAdd, ir.OSub, ir.OMul:
				ok = resE && !e(0) && !e(1)
			case ir.OShl:
				k, kc := c(1)
				ok = resE && !e(0) && p.nat(s.Args[0]) && kc && k == 64
			case ir.OOr:
				ok = resE && e(0) && !e(1) && p.nat(s.Args[1])
			case ir.OShr:
				k, kc := c(1)
				ok = !resE && e(0) && kc && k >= 1 && k <= 127
			case ir.OAnd:
				ok = !resE && e(0) != e(1)
			case ir.ODiv, ir.ORem:
				d, dc := c(1)
				ok = !resE && e(0) && !e(1) && p.nat(s.Args[0]) && (!dc || d >= 1)
			}
			if !ok {
				bad("(%s %s) is not the kernel's", s.Op, s.Mode)
			}
		}
	})
	return err
}

// lo is v's lower end, by its type or its constant; ok false when unknown.
func (p *printer) loEnd(v ir.V) (*big.Int, bool) {
	if d := p.pl.Const[p.pl.Res(v)]; d != nil && d.Kind == core.KInt {
		return big.NewInt(d.Int), true
	}
	t := p.f.Types[p.pl.Res(v)]
	if lo, _, ok := core.IntRangeBig(t); ok && lo != nil {
		return lo, true // an intermediate's range, or a word's (never its Go type: a
		// range past the word would name math/big)
	}
	if t == core.U64Type || !p.isDbl(v) && p.typeOf(v) == "uint64" {
		return new(big.Int), true
	}
	return nil, false
}

// nat says v is a natural.
func (p *printer) nat(v ir.V) bool {
	lo, ok := p.loEnd(v)
	return ok && lo.Sign() >= 0
}

// halves are v's two digits as typed uint64 expressions: an intermediate's variables, a constant's literals, a word's sign
// extension, a natural's zero extension.
func (p *printer) halves(v ir.V) (h, l string) {
	if h, l, ok := p.pl.EConst(v); ok {
		return "uint64(" + h.String() + ")", "uint64(" + l.String() + ")"
	}
	if p.isDbl(v) {
		n := p.name(v)
		return n + "h", n + "l"
	}
	if c := p.constOf(v); c != nil {
		// a constant's two digits, computed: its residue mod 2⁶⁴ and its sign's extension
		hi := "uint64(0)"
		if c.Sign() < 0 {
			hi = "uint64(18446744073709551615)"
		}
		return hi, p.cvt(v, "uint64", p.ref(v))
	}
	x := p.ref(v)
	if p.typeOf(v) == "uint64" {
		return "uint64(0)", x
	}
	// A NATURAL'S SIGN EXTENSION IS ITS ZERO EXTENSION: x >> 63 is 0 for x ≥ 0, which the facts prove and the host's compiler
	// does not know, so the digit is the constant and a product's corrections fold away (ADR 0088)
	if p.nat(v) || ir.PlantSignedReadNatural {
		return "uint64(0)", "uint64(" + x + ")"
	}
	return "uint64(" + x + " >> 63)", "uint64(" + x + ")"
}

// back is a uint64 expression of a read-back's result in the result's type.
func (p *printer) back(res ir.V, u64 string) string {
	if p.typeOf(res) == "uint64" {
		return u64
	}
	return p.tg.HostType("int") + "(" + u64 + ")"
}

// PlantBitsAlways imports math/bits for every operation of the double word, written with it or not (TestGuardsOverTheIntegers).
var PlantBitsAlways bool

// dop prints s, a kernel operation of the double word (kernel).
func (p *printer) dop(s *ir.Stmt) {
	// the package where an operation of it is written: a closed operation is its digits, and a program of those alone did not build (guards-2026-12-13)
	defer func(before int) {
		if strings.Contains(p.b.String()[before:], "bits.") || PlantBitsAlways {
			p.imps["math/bits"] = true
		}
	}(p.b.Len())
	res := s.Res[0]
	n := p.name(res)
	inter := s.Mode == ir.MDouble
	needH := inter && p.highs[p.pl.Res(res)]
	h := make([]string, len(s.Args))
	l := make([]string, len(s.Args))
	for i, a := range s.Args {
		h[i], l[i] = p.halves(a)
	}
	// the result: an intermediate's digits, or a word's value
	needL := !inter || p.lows[p.pl.Res(res)]
	lv := n + "l" // the low digit's variable, or `_` where no use reads it
	if !needL {
		lv = "_"
	}
	put := func(hExpr, lExpr string) {
		if inter {
			if needL {
				p.line("%sl := %s", n, lExpr)
			}
			if needH {
				p.line("%sh := %s", n, hExpr)
			}
			return
		}
		p.define(res, p.back(res, lExpr))
	}
	// A KERNEL OPERATION OF TWO CONSTANTS IS CLOSED: x = a ∘ b in ℤ, its digits x mod 2⁶⁴ and ⌊x / 2⁶⁴⌋ mod 2⁶⁴ computed here,
	// where Go would evaluate the literal digits' cross terms as an exact constant expression and refuse its overflow
	if a, b := p.constOf(s.Args[0]), p.constOf(s.Args[min(1, len(s.Args)-1)]); inter && len(s.Args) == 2 && a != nil && b != nil &&
		(s.Op == ir.OAdd || s.Op == ir.OSub || s.Op == ir.OMul) && !PlantConstantConvertedExactly {
		x := new(big.Int)
		switch s.Op {
		case ir.OAdd:
			x.Add(a, b)
		case ir.OSub:
			x.Sub(a, b)
		default:
			x.Mul(a, b)
		}
		b64 := new(big.Int).Lsh(big.NewInt(1), 64)
		lo := new(big.Int).Mod(x, b64)
		hi := new(big.Int).Mod(new(big.Int).Rsh(x, 64), b64)
		put("uint64("+hi.String()+")", "uint64("+lo.String()+")")
		return
	}
	switch s.Op {
	case ir.OAdd, ir.OSub:
		// two words' digits (kernel): the high digits' sum or difference with the carry or the borrow, a natural's 0 left out
		f, sign := "Add64", "+"
		if s.Op == ir.OSub {
			f, sign = "Sub64", "-"
		}
		if !needH {
			put("", fmt.Sprintf("(%s %s %s)", l[0], sign, l[1]))
			return
		}
		p.line("%s, %sc := bits.%s(%s, %s, 0)", lv, n, f, l[0], l[1])
		hi := ""
		for _, d := range h {
			if d != "uint64(0)" {
				hi += d + " " + sign + " "
			}
		}
		switch {
		case PlantDoubleCarryDropped:
			p.line("_ = %sc", n)
			if hi == "" {
				hi = "uint64(0) + "
			}
			p.line("%sh := %s0", n, hi)
		case s.Op == ir.OSub && h[0] == "uint64(0)":
			hi = ""
			if h[1] != "uint64(0)" {
				hi = "- " + h[1] + " "
			}
			p.line("%sh := 0 %s- %sc", n, hi, n)
		default:
			p.line("%sh := %s%sc", n, hi, n)
		}
	case ir.OMul:
		if !needH {
			put("", fmt.Sprintf("(%s * %s)", l[0], l[1]))
			return
		}
		if h[0] == "uint64(0)" && h[1] == "uint64(0)" {
			p.line("%sh, %s := bits.Mul64(%s, %s)", n, lv, l[0], l[1])
			return
		}
		// the cross terms, x·y mod B² = (h₀ + xₗ·yₕ + xₕ·yₗ)·B + l, each 0 where a natural's high digit is
		p.line("%sh0, %s := bits.Mul64(%s, %s)", n, lv, l[0], l[1])
		hi := n + "h0"
		if h[1] != "uint64(0)" {
			hi += " + " + l[0] + "*" + h[1]
		}
		if h[0] != "uint64(0)" {
			hi += " + " + h[0] + "*" + l[1]
		}
		p.line("%sh := %s", n, hi)
	case ir.OAnd:
		// with U's all ones, 2⁶⁴ − 1, the low digit itself (identity)
		for j := range 2 {
			if c := p.constOf(s.Args[1-j]); c != nil && !p.isDbl(s.Args[1-j]) && c.Cmp(new(big.Int).SetUint64(1<<64-1)) == 0 &&
				p.isDbl(s.Args[j]) && !PlantNoIdentity {
				put("", l[j])
				return
			}
		}
		put("", fmt.Sprintf("(%s & %s)", l[0], l[1]))
	case ir.OOr:
		// ℤ's 2-adic or, digit by digit
		put(fmt.Sprintf("(%s | %s)", h[0], h[1]), fmt.Sprintf("(%s | %s)", l[0], l[1]))
	case ir.OShl:
		// h·2^64: the digit renamed (kernel)
		put(l[0], "uint64(0)")
	case ir.OShr:
		p.shr(s, n, h[0], l[0])
	case ir.ODiv, ir.ORem:
		p.div(s, n, h[0], l[0])
	default:
		p.fail("(%s …) of the double word is not the kernel's: the theory's (ir.ExpandDouble)", s.Op)
	}
}

// shr is x >> k read back into a word, k a constant in [1, 127] (kernel), logical for a natural and arithmetic otherwise (a
// difference's borrow).
func (p *printer) shr(s *ir.Stmt, n, xh, xl string) {
	c := p.pl.Const[p.pl.Res(s.Args[1])].Int
	high := func(k int64) string { // the high digit's own shift
		if !p.nat(s.Args[0]) {
			return fmt.Sprintf("uint64(int64(%s) >> %d)", xh, k)
		}
		return fmt.Sprintf("%s >> %d", xh, k)
	}
	lo := high(c - 64)
	if c == 64 && !PlantNoIdentity {
		lo = xh // the high digit itself, its bits the same in either reading
	}
	if c < 64 {
		lo = fmt.Sprintf("(%s>>%d | %s<<%d)", xl, c, xh, 64-c)
	}
	p.define(s.Res[0], p.back(s.Res[0], lo))
}

// div is x / d or x % d of a natural, d a positive constant or a run-time word: one 2-by-1 division, its precondition h < d the
// theory's (kernel).
func (p *printer) div(s *ir.Stmt, n, xh, xl string) {
	d := "uint64(" + p.ref(s.Args[1]) + ")"
	if c := p.pl.Const[p.pl.Res(s.Args[1])]; c != nil && c.Kind == core.KInt {
		d = fmt.Sprintf("uint64(%d)", c.Int)
	}
	q, r := "_", "_"
	if s.Op == ir.ODiv {
		q = n + "q"
	} else {
		r = n + "r"
	}
	p.line("%s, %s := bits.Div64(%s, %s, %s)", q, r, xh, xl, d)
	if s.Op == ir.ODiv {
		p.define(s.Res[0], p.back(s.Res[0], q))
		return
	}
	p.define(s.Res[0], p.back(s.Res[0], r))
}

// PlantDoubleCarryDropped leaves the low digits' carry out of the high digit of a sum: (−2⁶³ + −2⁶³)/2 is then not −2⁶³
// (TestTheDoubleWordOnEveryHost).
var PlantDoubleCarryDropped bool

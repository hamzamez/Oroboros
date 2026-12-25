package java

import (
	"fmt"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// THE DOUBLE WORD ON THE JVM IS ITS THEORY'S KERNEL (jvmkernel-2026-12-03, gokernel-2026-12-03's on Go): the expansion
// (ir.ExpandDouble) writes every operation of E as emit/double.oro's theory, and the printer realizes the kernel alone, the
// operations the theory cannot write without E. An element of E is two longs (h, l), x = h·2⁶⁴ + l mod 2¹²⁸. The JVM has no carry
// and no 128-by-64 division, so each kernel form is derived from Java's own operations:
//
//   - the carry of l = a + b, unsigned, is the majority function's top bit,
//     ((a ∧ b) ∨ ((a ∨ b) ∧ ¬l)) >>> 63; the borrow of l = a − b is
//     ((¬a ∧ b) ∨ (¬(a ⊕ b) ∧ l)) >>> 63 (Warren, Hacker's Delight §2-16);
//   - the unsigned high product of a, b is Math.multiplyHigh's signed one
//     corrected, mulhs(a, b) + (a >> 63 ∧ b) + (b >> 63 ∧ a), since a's
//     unsigned value is a + 2⁶⁴·[a < 0] (Warren §8-3);
//   - a shift's count is taken mod 64 by Java, so a count of 0 or 64 and more
//     is its own case;
//   - x / 2ᵏ, x % 2ᵏ, x mod 2ᵏ by the shifts and the mask (Go's), and by any
//     other positive constant d, Knuth's two-digit division by one in base
//     2³² (Algorithm 4.3.1 D; Warren's divlu, §9-4) on the magnitude, its
//     precondition |x|ₕ < d the quotient's < 2⁶⁴, a static method of the class
//     (oroDivlu, registered once as a member beside the records).

// divlu is oroDivlu's text, a member of the program's class.
const divlu = `    // THE QUOTIENT OF A 128-BIT NATURAL BY A 64-BIT ONE, u1 < v so that it
    // fits 64 bits: Knuth's Algorithm D for two digits by one in base 2^32
    // (Warren, Hacker's Delight, divlu), each digit's estimate corrected at
    // most twice. ADR 0103 on the JVM (ir/java/double.go).
    static long oroDivlu(long u1, long u0, long v) {
        final long b = 1L << 32;
        final int s = Long.numberOfLeadingZeros(v);
        v <<= s;
        final long vn1 = v >>> 32, vn0 = v & 0xFFFFFFFFL;
        final long un32 = (u1 << s) | (s == 0 ? 0L : u0 >>> (64 - s));
        final long un10 = u0 << s;
        final long un1 = un10 >>> 32, un0 = un10 & 0xFFFFFFFFL;
        long q1 = Long.divideUnsigned(un32, vn1);
        long rhat = un32 - q1 * vn1;
        while (Long.compareUnsigned(q1, b) >= 0 || Long.compareUnsigned(q1 * vn0, b * rhat + un1) > 0) {
            q1--;
            rhat += vn1;
            if (Long.compareUnsigned(rhat, b) >= 0) break;
        }
        final long un21 = un32 * b + un1 - q1 * v;
        long q0 = Long.divideUnsigned(un21, vn1);
        rhat = un21 - q0 * vn1;
        while (Long.compareUnsigned(q0, b) >= 0 || Long.compareUnsigned(q0 * vn0, b * rhat + un0) > 0) {
            q0--;
            rhat += vn1;
            if (Long.compareUnsigned(rhat, b) >= 0) break;
        }
        return q1 * b + q0;
    }
`

// kernel states the contract: a value of E is a statement's result, made by + − · of two words, << 64 and | (the digits
// composed), and read back by >> k and &, or divided by a word; anything else is refused by name. A program the expansion does
// not take is one the decision refused, so nothing correct reaches the refusal: it is what a fault in the expansion meets.
func (p *printer) kernel() error {
	var err error
	bad := func(format string, a ...any) {
		if err == nil {
			err = fmt.Errorf("the double word reaches the JVM only as its theory's kernel (ir.ExpandDouble): "+format, a...)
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

func (p *printer) isDbl(v ir.V) bool           { return p.dbl[v] || p.dbl[p.pl.Res(v)] }
func (p *printer) readsDouble(s *ir.Stmt) bool { return p.pl.ReadsDouble(s, p.dbl) }

// nat says v is a natural, by its range or its constant.
func (p *printer) nat(v ir.V) bool {
	if d := p.pl.Const[p.pl.Res(v)]; d != nil && d.Kind == core.KInt {
		return d.Int >= 0
	}
	t := p.f.Types[p.pl.Res(v)]
	if lo, _, ok := core.IntRangeBig(t); ok && lo != nil {
		return lo.Sign() >= 0
	}
	return t == core.U64Type
}

// halves are v's two digits as long expressions.
func (p *printer) halves(v ir.V) (h, l string) {
	if h, l, ok := p.pl.EConst(v); ok {
		return longLit(h, "long"), longLit(l, "long")
	}
	if p.isDbl(v) {
		n := p.name(v)
		return n + "h", n + "l"
	}
	if d := p.pl.Const[p.pl.Res(v)]; d != nil && d.Kind == core.KInt {
		return fmt.Sprintf("%dL", d.Int>>63), fmt.Sprintf("%dL", d.Int)
	}
	x := p.ref(v)
	if p.tyOf(v) != "long" {
		x = "((long) " + x + ")"
	}
	if p.f.Types[p.pl.Res(v)] == core.U64Type {
		return "0L", x // the unsigned word's value, read unsigned
	}
	// AND AN ENTRY'S PARAMETER OF THAT WORD, which is given its own set for its type and is held in the same long: its sign's extension made x + y of a y past 2⁶³ less by 2⁶⁴ (corners-2026-12-25). PlantEntryWordSigned.
	if p.entryWord(v) {
		return "0L", x
	}
	return "(" + x + " >> 63)", x
}

// entryWord says v is an entry's parameter of the unsigned word by its own set, 0..N of an N past 2⁶³.
func (p *printer) entryWord(v ir.V) bool {
	lo, hi, ok := core.IntRangeBig(p.f.Types[p.pl.Res(v)])
	return ok && lo.Sign() >= 0 && !hi.IsInt64() && !PlantEntryWordSigned
}

// PlantEntryWordSigned extends an entry's parameter of the unsigned word by the sign of the long that holds it, as before (cmd/gen, TestARowFindsTheWrongAnswers).
var PlantEntryWordSigned bool

// back is a long expression of a read-back's result, in its Java type.
func (p *printer) back(res ir.V, e string) string { return coerce(e, "long", p.tyOf(res)) }

// dop prints s, an operation of the double word.
func (p *printer) dop(s *ir.Stmt) {
	res := s.Res[0]
	n := p.name(res)
	inter := s.Mode == ir.MDouble
	needH := inter && p.highs[p.pl.Res(res)]
	h := make([]string, len(s.Args))
	l := make([]string, len(s.Args))
	for i, a := range s.Args {
		h[i], l[i] = p.halves(a)
	}
	put := func(hExpr, lExpr string) {
		if inter {
			p.line("final long %sl = %s;", n, lExpr)
			if needH {
				p.line("final long %sh = %s;", n, hExpr)
			}
			return
		}
		p.define(res, p.back(res, lExpr))
	}
	switch s.Op {
	case ir.OAdd:
		lE := fmt.Sprintf("(%s + %s)", l[0], l[1])
		if !needH {
			put("", lE)
			return
		}
		p.line("final long %sl = %s;", n, lE)
		if PlantDoubleCarryDropped {
			p.line("final long %sh = %s + %s;", n, h[0], h[1])
			return
		}
		p.line("final long %sh = %s + %s + (((%s & %s) | ((%s | %s) & ~%sl)) >>> 63);", n, h[0], h[1], l[0], l[1], l[0], l[1], n)
	case ir.OSub:
		a0, a1, b0, b1 := h[0], l[0], h[1], l[1]
		lE := fmt.Sprintf("(%s - %s)", a1, b1)
		if !needH {
			put("", lE)
			return
		}
		p.line("final long %sl = %s;", n, lE)
		p.line("final long %sh = %s - %s - (((~%s & %s) | (~(%s ^ %s) & %sl)) >>> 63);", n, a0, b0, a1, b1, a1, b1, n)
	case ir.OMul:
		lE := fmt.Sprintf("(%s * %s)", l[0], l[1])
		if !needH {
			put("", lE)
			return
		}
		p.line("final long %sl = %s;", n, lE)
		// THE SIGNED PRODUCT OF TWO WORDS IS (mulhs(a, b), a·b): with each high digit its sign extension, h = a >> 63, the
		// unsigned correction mulhu = mulhs + (a >> 63 ∧ b) + (b >> 63 ∧ a) and the cross terms h_a·b + a·h_b cancel mod 2⁶⁴,
		// whatever the signs. Otherwise (an intermediate's high digit, or a value of U, whose top bit is a digit) the terms are
		// each written, the ones a digit of 0 makes vanish left out
		word := func(v ir.V) bool { return !p.isDbl(v) && p.f.Types[p.pl.Res(v)] != core.U64Type && !p.entryWord(v) }
		hi := fmt.Sprintf("Math.multiplyHigh(%s, %s)", l[0], l[1])
		if !(word(s.Args[0]) && word(s.Args[1])) || ir.PlantSignedReadNatural {
			hi += fmt.Sprintf(" + ((%s >> 63) & %s) + ((%s >> 63) & %s)", l[0], l[1], l[1], l[0])
			if h[1] != "0L" {
				hi += fmt.Sprintf(" + %s * %s", l[0], h[1])
			}
			if h[0] != "0L" {
				hi += fmt.Sprintf(" + %s * %s", h[0], l[1])
			}
		}
		p.line("final long %sh = %s;", n, hi)
	case ir.OAnd:
		// the low digit's read-back by all ones, the mask's identity: the digit itself
		switch {
		case !PlantJavaNoIdentity && l[1] == "(-1)":
			put("", l[0])
		case !PlantJavaNoIdentity && l[0] == "(-1)":
			put("", l[1])
		default:
			put("", fmt.Sprintf("(%s & %s)", l[0], l[1]))
		}
	case ir.OOr:
		// ℤ's 2-adic or, digit by digit
		put(fmt.Sprintf("(%s | %s)", h[0], h[1]), fmt.Sprintf("(%s | %s)", l[0], l[1]))
	case ir.OShl:
		// x·2^c by a constant c in [0, 127]: the digits renamed and shifted, the low one 0 from 64 on
		c := p.pl.Const[p.pl.Res(s.Args[1])].Int
		switch {
		case c == 0:
			put(h[0], l[0])
		case c < 64:
			put(fmt.Sprintf("(%s << %d | %s >>> %d)", h[0], c, l[0], 64-c), fmt.Sprintf("(%s << %d)", l[0], c))
		default:
			put(fmt.Sprintf("(%s << %d)", l[0], c-64), "0L")
		}
	case ir.OShr:
		p.shr(s, n, h[0], l[0], needH)
	case ir.ODiv, ir.ORem:
		p.divide(s, n, h[0], l[0])
	default:
		p.fail("(%s …) of the double word is not printed on the JVM", s.Op)
	}
}

// shr is x >> k, k in [0, 127]: logical for a natural, arithmetic otherwise,
// Java's count being taken mod 64.
func (p *printer) shr(s *ir.Stmt, n, xh, xl string, needH bool) {
	sh := ">>"
	if p.nat(s.Args[0]) {
		sh = ">>>"
	}
	fill := "0L"
	if sh == ">>" {
		fill = "(" + xh + " >> 63)"
	}
	inter := s.Mode == ir.MDouble
	resL, resH := n+"l", n+"h"
	if !inter {
		resL = n + "sl"
	}
	// a read-back's count is a constant (kernel)
	if d := p.pl.Const[p.pl.Res(s.Args[1])]; d != nil && d.Kind == core.KInt {
		c := d.Int
		var lo, hi string
		switch {
		case c == 0:
			lo, hi = xl, xh
		case c < 64:
			lo, hi = fmt.Sprintf("((%s >>> %d) | (%s << %d))", xl, c, xh, 64-c), fmt.Sprintf("(%s %s %d)", xh, sh, c)
		case c == 64:
			lo, hi = xh, fill // the high digit itself: a shift by zero is the identity
		default:
			lo, hi = fmt.Sprintf("(%s %s %d)", xh, sh, c-64), fill
		}
		// a read-back that is a digit itself is that digit, not a copy of it
		if !inter && lo == xh && !PlantCopyBound {
			p.define(s.Res[0], p.back(s.Res[0], xh))
			return
		}
		p.line("final long %s = %s;", resL, lo)
		if inter && needH {
			p.line("final long %s = %s;", resH, hi)
		}
	}
	if !inter {
		p.define(s.Res[0], p.back(s.Res[0], resL))
	}
}

// divide is x / w or x % w of a natural x whose high digit is below w, the kernel's 2-by-1 division (the theory's divq, remq,
// divw and remw): one oroDivlu, the remainder x − q·w on the low digit. A quotient by a constant comes here only under
// ir.PlantDivisionByKernel: the theory divides by a constant's reciprocal where the division is emulated, as on the JVM.
func (p *printer) divide(s *ir.Stmt, n, xh, xl string) {
	p.tg.Printed().JavaRecords["oroDivlu"] = divlu
	dv := p.ref(s.Args[1])
	if p.tyOf(s.Args[1]) != "long" {
		dv = "((long) " + dv + ")"
	}
	q := n + "q"
	p.line("final long %s = oroDivlu(%s, %s, %s);", q, xh, xl, dv)
	if s.Op == ir.ODiv {
		p.define(s.Res[0], p.back(s.Res[0], q))
	} else {
		p.define(s.Res[0], p.back(s.Res[0], fmt.Sprintf("(%s - %s * %s)", xl, q, dv)))
	}
}

// PlantDoubleCarryDropped leaves the majority function's carry out of the high
// digit of a sum: (−2⁶³ + −2⁶³)/2 is then not −2⁶³ (TestTheDoubleWordOnEveryHost).
var PlantDoubleCarryDropped bool

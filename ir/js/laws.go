package js

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// THE PRINTERS' LAWS ON JAVASCRIPT (ir/plan/laws.go, the third printer's): a closed value is its literal and an operation with its
// identity or absorbing element its operand, as on Go and the JVM. What is JavaScript's is its residue: a number holds an integer
// exactly within ±(2⁵³ − 1), the word, so an exact operation's closed value is its literal there; a wrapped one is spelled by the
// target's form (Math.imul, `| 0`, `>>> 0`), whose representative the printer does not choose, so it is left to its statement.
// The laws are the IR's, on ℤ, whatever the spelling: x | 0 is x in ℤ, and its value is printed as it is.

// PlantJSNoFold leaves every closed value to its statements, as before (TestJavaScriptHasThePrintersLaws).
var PlantJSNoFold bool

// PlantJSNoIdentity prints an operation with its identity or absorbing element as written (TestJavaScriptHasThePrintersLaws).
var PlantJSNoIdentity bool

func (p *printer) fold() map[ir.V]*big.Int {
	if PlantJSNoFold {
		return map[ir.V]*big.Int{}
	}
	word := big.NewInt(1<<53 - 1)
	return p.pl.Fold(func(v ir.V, x *big.Int) (*big.Int, bool) {
		d := p.defs[v]
		if d == nil || d.Mode != ir.MExact && d.Mode != ir.MNone && x.Sign() != 0 || !p.number(v) || new(big.Int).Abs(x).Cmp(word) > 0 {
			return nil, false
		}
		return x, true
	}, func(s *ir.Stmt) bool { return s.Op == ir.OCall })
}

// number says v is a JavaScript number: an integer of the word, no BigInt, no pair's box.
func (p *printer) number(v ir.V) bool {
	t := p.f.Types[p.pl.Res(v)]
	return t == "int" || len(t) > 4 && t[:4] == "int "
}

// constOf is v's integer where it is a constant or a folded value.
func (p *printer) constOf(v ir.V) *big.Int {
	v = p.pl.Res(v)
	if x, ok := p.folded[v]; ok {
		return x
	}
	if d := p.pl.Const[v]; d != nil && d.Kind == core.KInt {
		return big.NewInt(d.Int)
	}
	return nil
}

// identity is the operand an operation with its identity or absorbing element is, among JavaScript's numbers.
func (p *printer) identity(s *ir.Stmt) (ir.V, bool) {
	if PlantJSNoIdentity || len(s.Res) != 1 || !p.number(s.Res[0]) {
		return 0, false
	}
	same := func(a, res ir.V) bool { return p.number(a) }
	return plan.Identity(s, p.constOf, same, func(ir.V) *big.Int { return nil }, false)
}

// Folded says v is a closed value the printer writes as its literal: to an expression tree it is a constant (plan.Folder).
func (p *printer) Folded(v ir.V) bool {
	_, ok := p.folded[p.pl.Res(v)]
	return ok
}

// literal is a folded value's text.
func literal(x *big.Int) string {
	if x.Sign() < 0 {
		return "(" + x.String() + ")"
	}
	return x.String()
}

// maskOf is what a remainder by a power of two is, where it is never negative: its low bits. ECMAScript's ToInt32 and ToUint32 (ECMA-262 §7.1.6, §7.1.7) take an integer modulo 2³², whatever its size, so for 0 ≤ k ≤ 31
//
//	x rem 2ᵏ = x & (2ᵏ − 1)   and   x rem 2³² = x >>> 0   where x rem 2ᵏ ≥ 0,
//
// which is where x ≥ 0, or 2ᵏ divides x and both are 0. V8 divides two doubles for `%`, and a `&` it does on the machine's word (jsmaps-2026-12-27). That it is not negative is the type's to say, the dividend's or the
// remainder's. Below 2³¹ the IR has taken it already (ir/shift.go).
func (p *printer) maskOf(s *ir.Stmt, args []string) (string, bool) {
	if s.Op != ir.ORem || s.Mode == ir.MTrap || len(s.Args) != 2 || len(s.Res) != 1 || !p.number(s.Args[0]) || !p.number(s.Res[0]) || PlantRemainderDivided {
		return "", false
	}
	c := p.constOf(s.Args[1])
	if c == nil || c.Sign() <= 0 || c.TrailingZeroBits() != uint(c.BitLen()-1) || !p.neverNegative(s.Args[0]) && !p.neverNegative(s.Res[0]) && !PlantMaskOfAnySign {
		return "", false
	}
	switch k := c.BitLen() - 1; {
	case k == 32:
		return "(" + args[0] + " >>> 0)", true
	case 1 <= k && k <= 31 || k > 32 && PlantMaskPastTheWidth:
		return "(" + args[0] + " & " + new(big.Int).Sub(c, big.NewInt(1)).String() + ")", true
	}
	return "", false
}

// neverNegative says v's type is a range from 0 or above.
func (p *printer) neverNegative(v ir.V) bool {
	var lo, hi string
	n, _ := fmt.Sscan(strings.TrimPrefix(p.f.Types[v], "int "), &lo, &hi)
	return n == 2 && !strings.HasPrefix(lo, "-")
}

// PlantRemainderDivided leaves every remainder to `%`, PlantMaskOfAnySign takes one of a number below zero for its low bits, and PlantMaskPastTheWidth one by more than 2³² (TestARemainderByAPowerOfTwoIsAMask).
var PlantRemainderDivided, PlantMaskOfAnySign, PlantMaskPastTheWidth bool

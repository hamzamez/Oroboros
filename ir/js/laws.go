package js

import (
	"math/big"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/ir"
	"github.com/hamzamez/Oroboros/ir/plan"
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

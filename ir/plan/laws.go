package plan

import (
	"math/big"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/ir"
)

// THE PRINTERS' LAWS, ONE COPY (assessment-2026-12-03b §5 item 3): a closed value is its literal, and an operation with its
// identity element is its other operand. Each is an algebra's, the same on every host (readonce-2026-12-03, printerlaws,
// jvmlaws); what differs is each host's, given by its printer: how a type reads an exact integer (its residue), what all ones is
// in a type, and which statements the printer keeps to itself (the double word's).

// Residue reads an exact integer as a value of v's type, the residue map onto the type's representatives, or answers false
// where the type holds no literal the printer writes.
type Residue func(v ir.V, x *big.Int) (*big.Int, bool)

// IntConst is v's integer where v is an integer literal of a word or of the double word (ADR 0252), nil where it is none or is
// held exactly, the host's own constant (ADR 0157) or a numeral's table.
func (p *Plan) IntConst(v ir.V) *big.Int {
	v = p.Res(v)
	d := p.Const[v]
	if d == nil || d.Kind != core.KInt && (ir.IsBigConst(p.Tg, p.F, v, d) || ir.ElemOf(p.Tg, p.F.Types[v]) != "") {
		return nil
	}
	if c, ok := ir.ConstValue(d); ok {
		return c
	}
	return nil
}

// EConst is the double word's literal v's two digits, its residue mod 2¹²⁸ (ADR 0252); ok is false where v is none.
func (p *Plan) EConst(v ir.V) (h, l *big.Int, ok bool) {
	c := p.IntConst(v)
	if c == nil || c.IsInt64() || c.Sign() >= 0 && c.BitLen() <= 64 {
		return nil, nil, false
	}
	m := new(big.Int).SetUint64(1<<64 - 1)
	return new(big.Int).And(new(big.Int).Rsh(c, 64), m), new(big.Int).And(c, m), true
}

// Fold computes the closed values exactly, by what each operation means on the IR: a constant, ℤ's + − · (an exact one proven in
// its word, a wrapping one the residue of ℤ's), U's u64+ u64- u64* and the rows' conversions, each the residue map mod 2⁶⁴; each
// result read by the printer's residue, and only a value so read feeding a later one. keep excludes a statement the printer
// writes itself.
func (p *Plan) Fold(residue Residue, keep func(s *ir.Stmt) bool) map[ir.V]*big.Int {
	out := map[ir.V]*big.Int{}
	val := func(a ir.V) *big.Int {
		a = p.Res(a)
		if x, ok := out[a]; ok {
			return x
		}
		return p.IntConst(a)
	}
	p.F.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || len(s.Sub) > 0 || p.Res(s.Res[0]) != s.Res[0] || keep != nil && keep(s) {
				continue
			}
			args := make([]*big.Int, len(s.Args))
			ok := len(s.Args) > 0
			for j, a := range s.Args {
				args[j] = val(a)
				ok = ok && args[j] != nil
			}
			var x *big.Int
			op := s.Op
			if !ok {
				// THE ABSORBING ELEMENT: x · 0 = 0 and x & 0 = 0 for every x, closed or not, an operation of the IR's (or its
				// realization's) whatever its mode, 0 being every residue system's representative of 0
				zero := func(j int) bool { return args[j] != nil && args[j].Sign() == 0 }
				// and ⌊x / 2^k⌋ = 0 for x a word of 64 bits and k ≥ 64, the carry out of a digit that was no sum
				if s.Op == ir.OCall && s.Name == "u64>>" && len(args) == 2 && args[1] != nil && args[1].Cmp(big.NewInt(64)) >= 0 && !PlantNoAbsorbing {
					if y, ok := residue(s.Res[0], new(big.Int)); ok {
						out[s.Res[0]] = y
					}
					continue
				}
				if len(args) != 2 || s.Op != ir.OMul && s.Op != ir.OAnd || s.Mode == ir.MDouble || PlantNoAbsorbing || !zero(0) && !zero(1) {
					continue
				}
				x = new(big.Int)
				if y, ok := residue(s.Res[0], x); ok {
					out[s.Res[0]] = y
				}
				continue
			}
			switch {
			case s.Op == ir.OCall && len(args) == 2 && (s.Name == "u64+" || s.Name == "u64-" || s.Name == "u64*"):
				op = map[string]ir.Op{"u64+": ir.OAdd, "u64-": ir.OSub, "u64*": ir.OMul}[s.Name]
			case s.Op == ir.OCall && len(args) == 1 && (s.Name == "u64-of" || s.Name == "int-of-u64"):
				x = new(big.Int).Set(args[0])
			case s.Name != "" || len(args) != 2 || s.Mode == ir.MDouble || s.Mode == ir.MTrap:
				continue
			}
			if x == nil {
				switch op {
				case ir.OAdd:
					x = new(big.Int).Add(args[0], args[1])
				case ir.OSub:
					x = new(big.Int).Sub(args[0], args[1])
				case ir.OMul:
					x = new(big.Int).Mul(args[0], args[1])
				default:
					continue
				}
			}
			if y, ok := residue(s.Res[0], x); ok {
				out[s.Res[0]] = y
			}
		}
	})
	// A CLOSED VALUE READS NOTHING: its literal is written where it is read and its operation nowhere, so what it alone read is
	// unread now, and liveness, the least fixpoint, is taken again. Counted before the folding, `0 & (b mod m)` left the
	// remainder's variable on Go, "declared and not used" (randombits-2026-12-12).
	if len(out) > 0 && !PlantFoldedReads {
		p.Closed = make(map[ir.V]bool, len(out))
		for v := range out {
			p.Closed[v] = true
		}
		p.CountUses()
	}
	return out
}

// Identity is the other operand where s is a monoid's operation with its identity element: x + 0, 0 + x, x − 0, x | 0, x ⊕ 0,
// x · 1, x & m with m all ones in x's type (ones), and a shift by zero, the identity action of (ℕ, +); and the absorbing element
// itself where it is one operand: x · 0 = 0 and x & 0 = 0, ℤ's 0 being absorbing for its product and for & (which
// PlantFoldedReads counts a closed value's operands as read (TestWhatAClosedValueReadIsUnread).
var PlantFoldedReads bool

// PlantNoAbsorbing leaves to the operation); for the IR's operations
// and, where calls says, U's (u64+ … u64>>). constOf is an operand's integer where it is closed; same says an operand's
// representation is the result's, which a shift asks of its shifted operand alone.
func Identity(s *ir.Stmt, constOf func(ir.V) *big.Int, same func(a, res ir.V) bool, ones func(v ir.V) *big.Int, calls bool) (ir.V, bool) {
	if len(s.Args) != 2 || len(s.Res) != 1 {
		return 0, false
	}
	is := func(j int, x int64) bool { v := constOf(s.Args[j]); return v != nil && v.Cmp(big.NewInt(x)) == 0 }
	all := func(j int) bool {
		v, m := constOf(s.Args[j]), ones(s.Args[1-j])
		return v != nil && m != nil && v.Cmp(m) == 0
	}
	op := s.Op
	if s.Op == ir.OCall {
		u := map[string]ir.Op{"u64+": ir.OAdd, "u64-": ir.OSub, "u64*": ir.OMul, "u64&": ir.OAnd, "u64|": ir.OOr, "u64^": ir.OXor,
			"u64<<": ir.OShl, "u64>>": ir.OShr}
		var ok bool
		if op, ok = u[s.Name]; !ok || !calls && op != ir.OShl && op != ir.OShr {
			return 0, false
		}
	} else if s.Via != "" && PlantRealizedNoLaw {
		// AN OPERATION'S REALIZATION IS THE OPERATION on its proven domain (ADR 0088: js.xor-u32 is ℤ's ⊕ on [0, 2³²)), so its laws
		// are the operation's
		return 0, false
	}
	switch op {
	case ir.OShl, ir.OShr:
		if is(1, 0) && same(s.Args[0], s.Res[0]) {
			return s.Args[0], true
		}
		return 0, false
	}
	if !same(s.Args[0], s.Res[0]) || !same(s.Args[1], s.Res[0]) {
		return 0, false
	}
	switch op {
	case ir.OAdd, ir.OOr, ir.OXor:
		if is(1, 0) {
			return s.Args[0], true
		}
		if is(0, 0) {
			return s.Args[1], true
		}
	case ir.OSub:
		if is(1, 0) {
			return s.Args[0], true
		}
	case ir.OMul:
		if is(1, 1) {
			return s.Args[0], true
		}
		if is(0, 1) {
			return s.Args[1], true
		}
		if z, ok := absorbing(is); ok {
			return s.Args[z], true
		}
	case ir.OAnd:
		if z, ok := absorbing(is); ok {
			return s.Args[z], true
		}
		if all(1) {
			return s.Args[0], true
		}
		if all(0) {
			return s.Args[1], true
		}
	}
	return 0, false
}

// PlantRealizedNoLaw keeps an operation by a chosen realization from the identity laws, as before (TestJavaScriptHasThePrintersLaws).
var PlantRealizedNoLaw bool

// PlantNoAbsorbing leaves x · 0 and x & 0 to their operation (TestJavaScriptHasThePrintersLaws).
var PlantNoAbsorbing bool

// absorbing is the operand that is 0, the absorbing element of ℤ's product and of &.
func absorbing(is func(j int, x int64) bool) (int, bool) {
	switch {
	case PlantNoAbsorbing:
	case is(1, 0):
		return 1, true
	case is(0, 0):
		return 0, true
	}
	return 0, false
}

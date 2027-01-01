package eval

import (
	"math/big"
	"slices"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// ofNumbers is a set of numbers that says more than its kind: a grid's elements in a range, the doubles in one.
func ofNumbers(ty string) bool {
	_, _, _, grid := core.GridRange(ty)
	return grid || core.IsF64Set(ty) && ty != core.F64Name
}

// saysOfNumbers is whether a set says of a number in it that it is of a set of numbers, whatever stands around it.
func (pr *Program) saysOfNumbers(ty string) bool {
	ty = pr.denotes(ty)
	if ofNumbers(ty) {
		return true
	}
	parts := core.ProdTypes(ty)
	if core.IsRecord(ty) {
		_, parts = core.RecordFields(ty)
	} else if el := core.ArrayElem(ty); el != "" {
		parts = []string{el}
	}
	return slices.ContainsFunc(parts, pr.saysOfNumbers)
}

// owesPartsOfNumbers owes a set part by part where the logic has no word for what makes a number of it, a rounding: of a rule, each element where it is made, at an index any of its domain; of a tuple or a
// record, each component. It says whether it did.
func (e *ev) owesPartsOfNumbers(name string, v Val, ty string) bool {
	if e.logic != nil || !e.prog.saysOfNumbers(ty) {
		return false
	}
	switch w := v.(type) {
	case rule:
		el := core.ArrayElem(ty)
		if el == "" {
			return false
		}
		n := e.atom(w.n)
		body := &region{Region: &ir.Region{Params: e.b.FreshN(1), T: ir.TYield}}
		var none ir.V
		e.within(body, func() {
			e.owesSet(name, e.ruleAt(w, dyn{body.Params[0]}), el)
			if !e.cur.closed {
				none = e.atom(integer(0))
			}
		})
		body.Args = []ir.V{none}
		if body.closed {
			body.T, body.Args = ir.TUnreachable, nil
		}
		e.one(ir.Stmt{Op: ir.OTabulate, Args: []ir.V{n}, Sub: []*ir.Region{body.Region}})
		return true
	case tup:
		cs := core.ProdTypes(ty)
		if cs == nil || len(cs) != len(w.vs) {
			return false
		}
		for i := range cs {
			e.owesSet(name, w.vs[i], cs[i])
		}
		return true
	case rec:
		if !core.IsRecord(ty) {
			return false
		}
		ls, ts := core.RecordFields(ty)
		for i, l := range ls {
			e.owesSet(name, e.get(w, l), ts[i])
		}
		return true
	}
	return false
}

// PlantElementOfNumbersTaken takes a table's element for one of any set of numbers it is claimed in (TestAResultInASetOfNumbersIsOwed).
var PlantElementOfNumbersTaken bool

// inNumbers is membership in a set of numbers: of one written out, known; of any other, the numbers' pass's to decide.
func (e *ev) inNumbers(v Val, ty string) *ir.Prop {
	q := new(big.Rat)
	switch w := v.(type) {
	case lit:
		switch w.t.Kind {
		case core.KInt:
			q.SetInt64(w.t.Int)
		case core.KDec:
			q = w.t.Dec.Rat()
		default:
			return ir.False
		}
	case num:
		q.SetInt(w.n)
	case dyn:
		return &ir.Prop{K: ir.PSet, L: e.termOf(v), X: ty}
	default: // a table's element in a claim, which is a term of the logic's
		if PlantNumbersSayNothing || PlantElementOfNumbersTaken {
			return ir.True
		}
		return &ir.Prop{K: ir.PSet, L: e.termOf(v), X: ty}
	}
	in := false
	if d, lo, hi, ok := core.GridRange(ty); ok {
		n := new(big.Rat).Mul(q, new(big.Rat).SetInt(d))
		in = n.IsInt() && q.Cmp(new(big.Rat).SetInt(lo)) >= 0 && q.Cmp(new(big.Rat).SetInt(hi)) <= 0
	} else if lo, hi, ok := core.F64Range(ty); ok {
		g, _ := core.FloatGrid(ty)
		in = g.Contains(q) && q.Cmp(lo.Rat()) >= 0 && q.Cmp(hi.Rat()) <= 0
	}
	if in {
		return ir.True
	}
	return ir.False
}

// owesFormat is what a number owes where the host wants one of a set of numbers, which is the set as of a definition's parameter; and where its type is narrower than a double, C's `float`, to be one of its
// values (ADR 0291). What the host made at that set is one. Only the second was asked, so a root of `set { x ∈ F64 : 0 <= x }` was taken of −6 (raylib's wall 63).
func (e *ev) owesFormat(v Val, ty, def, param string) {
	g := e.tg.OwedAt(ty)
	if s := e.prog.denotes(ty); g == "" && ofNumbers(s) && !PlantHostsNumbersUnasked {
		g = s
	}
	if g == "" {
		return
	}
	if made, _ := e.hostGiven(v); made != ty {
		e.owesNumbers(v, g, def, param)
	}
}

// PlantHostsNumbersUnasked asks nothing of a number a host's function takes in a set of decimals, as before (TestAHostsSetOfDecimalsIsAsked).
var PlantHostsNumbersUnasked bool

// owesNumbers is a parameter's claim in a set of numbers.
func (e *ev) owesNumbers(v Val, ty, def, param string) {
	if def == "" || e.logic != nil || !ofNumbers(ty) {
		return
	}
	p, args, _ := e.formula(func() Val { return prop{e.inNumbers(v, ty)} })
	if p == nil {
		return
	}
	if p.K == ir.PFalse {
		if q, ok := ratOf(v); ok {
			e.refuse("%s is declared in %s, and %s is not in it", core.ShowParam(def, param), core.ShowSet(ty), core.ShowTerm(core.Decimal(core.DecOfRat(q))))
		}
		e.refuse("%s is declared in %s, and is given %s", core.ShowParam(def, param), core.ShowSet(ty), e.kindSaid(v))
	}
	e.require(p, args, def, e.what(p, args)+" at "+core.ShowName(param))

}

// A CONSTANT OF ℚ IS AN ELEMENT OF ℚ (ADR 0156 on the sort ADR 0188 made the numbers', numbers.md §4): staging is a homomorphism
// on static values, so + − · and ÷ of two constants, a comparison of two, and a rounding of one are their values, exactly, as an
// integer constant's are; a loop over them is then static (ADR 0217). A value outside a rounding's set, and a divisor 0, are left
// to the code, whose decision says so as before; so is a string of constants (foldStr). PlantRationalUnfolded leaves every one to
// the code.
var PlantRationalUnfolded bool

// ratOf is a constant's exact value: an integer's, or a numeral's.
func ratOf(v Val) (*big.Rat, bool) {
	if n, ok := intOf(v); ok {
		return new(big.Rat).SetInt(n), true
	}
	if l, ok := v.(lit); ok && l.t.Kind == core.KDec && l.t.Dec != nil {
		return l.t.Dec.Rat(), true
	}
	return nil, false
}

// isNumeral says v is a constant of ℚ written as a numeral, not an integer.
func isNumeral(v Val) bool { l, ok := v.(lit); return ok && l.t.Kind == core.KDec }

// numeral is q as a constant of ℚ.
func numeral(q *big.Rat) Val { return lit{core.Decimal(core.DecOfRat(q))} }

// foldRat is fold over ℚ, where an operand is a numeral: + − · and the comparisons.
func foldRat(name string, as []Val) (Val, bool) {
	if PlantRationalUnfolded || len(as) != 2 || !isNumeral(as[0]) && !isNumeral(as[1]) {
		return nil, false
	}
	x, ok1 := ratOf(as[0])
	y, ok2 := ratOf(as[1])
	if !ok1 || !ok2 {
		return nil, false
	}
	switch name {
	case "+":
		return numeral(new(big.Rat).Add(x, y)), true
	case "-":
		return numeral(new(big.Rat).Sub(x, y)), true
	case "*":
		return numeral(new(big.Rat).Mul(x, y)), true
	case "=", "==":
		return boolean(x.Cmp(y) == 0), true
	case "<":
		return boolean(x.Cmp(y) < 0), true
	case "<=":
		return boolean(x.Cmp(y) <= 0), true
	case ">":
		return boolean(x.Cmp(y) > 0), true
	case ">=":
		return boolean(x.Cmp(y) >= 0), true
	}
	return nil, false
}

// quotient is a ÷ b of two constants, b ≠ 0.
func quotient(a, b Val) (Val, bool) {
	if PlantRationalUnfolded {
		return nil, false
	}
	x, ok1 := ratOf(a)
	y, ok2 := ratOf(b)
	if !ok1 || !ok2 || y.Sign() == 0 {
		return nil, false
	}
	return numeral(new(big.Rat).Quo(x, y)), true
}

// rounded is round(S, x, μ) of a constant x: r_μ(x·d) on S's grid (1/d)ℤ, as ir/numbers.go's realization computes it, and inside
// S's ends (`sat` clamped to them); false where S is no grid or the value leaves it.
func rounded(set, mode string, x Val) (Val, bool) {
	q, ok := ratOf(x)
	if !ok || PlantRationalUnfolded {
		return nil, false
	}
	d, lo, hi := big.NewInt(1), (*big.Int)(nil), (*big.Int)(nil)
	grid := false
	if gd, l, h, isGrid := core.GridRange(set); isGrid {
		d, lo, hi, grid = gd, new(big.Int).Mul(l, gd), new(big.Int).Mul(h, gd), true
	} else if l, h, isRange := core.IntRangeBig(set); isRange {
		lo, hi = l, h
	} else if set != "int" {
		return nil, false
	}
	u := new(big.Rat).Mul(q, new(big.Rat).SetInt(d))
	n, v := u.Num(), u.Denom() // v > 0
	f, rem := new(big.Int).DivMod(n, v, new(big.Int))
	one := big.NewInt(1)
	switch mode {
	case "zero":
		f.Quo(n, v)
	case "down":
	case "up":
		if rem.Sign() > 0 {
			f.Add(f, one)
		}
	case "away":
		if rem.Sign() > 0 && n.Sign() >= 0 {
			f.Add(f, one)
		}
	case "nearest", "half-away", "sat":
		switch c := new(big.Int).Lsh(rem, 1).Cmp(v); {
		case c > 0:
			f.Add(f, one)
		case c == 0 && mode == "half-away":
			if n.Sign() >= 0 {
				f.Add(f, one)
			}
		case c == 0:
			f.Add(f, new(big.Int).Mod(f, big.NewInt(2)))
		}
	default:
		return nil, false
	}
	if lo != nil {
		if mode == "sat" {
			if f.Cmp(lo) < 0 {
				f.Set(lo)
			}
			if f.Cmp(hi) > 0 {
				f.Set(hi)
			}
		} else if f.Cmp(lo) < 0 || f.Cmp(hi) > 0 {
			return nil, false
		}
	}
	if grid {
		return numeral(new(big.Rat).SetFrac(f, d)), true
	}
	return constant(f), true
}

// foldStr is the free monoid's (strings.md): `++` of two constants their concatenation, `string_of` of a constant scalar its
// generator, inside its domain [0, D7FF] ∪ [E000, 10FFFF]; outside it the code's `where` decides as before.
func (e *ev) foldStr(name string, as []Val) (Val, bool) {
	if PlantRationalUnfolded {
		return nil, false
	}
	str := func(v Val) (string, bool) {
		l, ok := v.(lit)
		if !ok || l.t.Kind != core.KStr {
			return "", false
		}
		return l.t.Str, true
	}
	switch {
	case name == core.ConcatName && len(as) == 2:
		a, ok1 := str(as[0])
		b, ok2 := str(as[1])
		if ok1 && ok2 {
			return lit{core.Str(a + b)}, true
		}
	case (name == "string-of" || name == "string_of") && len(as) == 1:
		if c, ok := intOf(as[0]); ok && c.IsInt64() {
			if n := c.Int64(); n >= 0 && n <= 0x10FFFF && (n <= 0xD7FF || n >= 0xE000) {
				return lit{core.Str(string(rune(n)))}, true
			}
		}
	// ℤ's NUMERAL IS ONE TEXT ON EVERY TARGET (ADR 0095, 0235), so a constant's is a constant: `num.decimal(1 ÷ 8, 2)` is "0.12". One past the target's word asks for the integers
	// above it, which what else reads the constant then has, so it is left to the code.
	case name == "decimal" && len(as) == 1 && !PlantNumeralAtRunTime:
		if n, ok := intOf(as[0]); ok && n.IsInt64() && n.Int64() >= e.tg.Word.Lo && n.Int64() <= e.tg.Word.Hi {
			return lit{core.Str(n.String())}, true
		}
	}
	return nil, false
}

// PlantNumeralAtRunTime leaves every constant's numeral to the code (TestAConstantsNumeralIsAConstant).
var PlantNumeralAtRunTime bool

// foldedOf records that the constant v is what the term src, as the program wrote it, folded to.
func (e *ev) foldedOf(v Val, src *core.Term) Val {
	if l, ok := v.(lit); ok {
		if e.folded == nil {
			e.folded = map[*core.Term]*core.Term{}
		}
		e.folded[l.t] = src
	}
	return v
}

// PlantFoldedUnnamed names a folded constant by its kind, "a float literal" where the program wrote `0.5 + 0.5`
// (TestAConstantOfQIsItsValue).
var PlantFoldedUnnamed bool

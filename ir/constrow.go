package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A CONSTANT IS THE LITERAL OF THE LEAST ROW THAT HOLDS IT AND ITS USES (ADR 0252).
//
// c ∈ ℤ is a nullary operation, realized in each row that holds it by that row's own literal: S's and ℤ's were (ADR 0157), and
// here U's and E's are. An integer past int64 reaches the IR as its numeral, Horner's form over 10¹⁵ (ADR 0156 item 3), whose
// pieces are values each with a row of its own. Once each value's row is chosen, a closed operation of the numeral's, whose value
// lies past int64, IS c in its row, and is written so; the pieces nothing reads then go. Two spellings of c made in two places are
// then one literal to W6, which two sums were not: `x > 5 && x < 2^63` on windows, x a product of two words, was refused.

// LiteralConstants writes each closed operation of U's or E's whose value lies past int64 as its row's literal, f's words chosen,
// and says how many it wrote. The decision is the program's, taken before (ADR 0210): what is taken out stays counted.
func LiteralConstants(tg *emit.Target, f *Func) int {
	if !tg.Word.Unsigned || PlantConstantPieces {
		return 0
	}
	val := map[V]*big.Int{}
	pieces := map[V]bool{}
	n := 0
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if len(s.Res) != 1 || len(s.Sub) > 0 {
				continue
			}
			c := closedValue(s, val)
			if c == nil {
				continue
			}
			v := s.Res[0]
			val[v] = c
			if s.Op == OConst || c.IsInt64() {
				continue
			}
			switch ty := f.Types[v]; {
			case ty == core.U64Type && c.Sign() >= 0 && c.BitLen() <= 64:
			case tg.DoubleWidth == 128 && s.Mode == MDouble && pastBothWords(pointType(c)):
				f.Types[v] = pointType(c)
			default:
				continue
			}
			for _, a := range s.Args {
				pieces[a] = true
			}
			*s = Stmt{Op: OConst, Lit: intLit(c), Res: s.Res, Src: s.Src, Node: s.Node}
			n++
		}
	})
	if n > 0 {
		dropPieces(f, pieces)
		Canonicalize(f)
		f.facts = nil
	}
	return n
}

// PlantConstantPieces leaves a constant past int64 as its numeral's pieces in U and E, as before
// (TestAConstantIsItsRowsLiteral).
var PlantConstantPieces bool

func pointType(c *big.Int) string { return "int " + c.String() + " " + c.String() }

// closedValue is s's integer where s is a constant, or an exact + − · or a row's conversion of closed values, val theirs. A
// conversion is the identity on the values that occur in both rows, and U's operations are ℤ's where the result lies in U.
func closedValue(s *Stmt, val map[V]*big.Int) *big.Int {
	if s.Op == OConst {
		if c, ok := ConstValue(s.Lit); ok {
			return c
		}
		return nil
	}
	arg := func(j int) *big.Int { return val[s.Args[j]] }
	for j := range s.Args {
		if arg(j) == nil {
			return nil
		}
	}
	inU := func(c *big.Int) *big.Int {
		if c.Sign() < 0 || c.BitLen() > 64 {
			return nil
		}
		return c
	}
	two := func(op Op) *big.Int {
		z := new(big.Int)
		switch op {
		case OAdd:
			return z.Add(arg(0), arg(1))
		case OSub:
			return z.Sub(arg(0), arg(1))
		case OMul:
			return z.Mul(arg(0), arg(1))
		}
		return nil
	}
	switch {
	case s.Op == OCall && s.Name == "u64-of" && len(s.Args) == 1:
		return inU(arg(0))
	case s.Op == OCall && len(s.Args) == 2 && (s.Name == "u64+" || s.Name == "u64-" || s.Name == "u64*"):
		return inU(two(map[string]Op{"u64+": OAdd, "u64-": OSub, "u64*": OMul}[s.Name]))
	case (s.Op == OAdd || s.Op == OSub || s.Op == OMul) && s.Name == "" && s.Via == "" && len(s.Args) == 2 &&
		(s.Mode == MExact || s.Mode == MDouble):
		return two(s.Op)
	}
	return nil
}

// dropPieces takes out what pieces names where nothing reads it, and then its own operands: a numeral's pieces once their value is
// a literal, or is spelled in ℤ by its use. Closed integer statements, so nothing observes them.
func dropPieces(f *Func, pieces map[V]bool) {
	for {
		uses := useCounts(f)
		gone := 0
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				for _, v := range r.Stmts[i].Store {
					uses[v]++
				}
			}
		})
		f.Walk(func(r *Region) {
			var out []Stmt
			for _, s := range r.Stmts {
				if len(s.Res) == 1 && pieces[s.Res[0]] && uses[s.Res[0]] == 0 {
					for _, a := range s.Args {
						pieces[a] = true
					}
					gone++
					continue
				}
				out = append(out, s)
			}
			if len(out) < len(r.Stmts) {
				r.Stmts = out
			}
		})
		if gone == 0 {
			return
		}
	}
}

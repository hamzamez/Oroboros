package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
)

// THE ORDERS OF ℤ/2⁶⁴ ON THE THEORY'S OUTPUT (reciprocal-2026-12-03, the JVM by the theory). The double word's theory is written
// once for every target in the language's own operations, so a digit read signed, σ(u) = ((u + 2⁶³) mod B) − 2⁶³, is arithmetic
// there, and its instances' comparisons are U's. Inlined into a function, two laws of the orders apply, whatever the printer:
//
//   - THE TRANSLATED ORDER. x ↦ x + 2⁶³ mod B carries the signed order of S onto the unsigned order of U: for x, y in S,
//     u64-of(x + 2⁶³) <ᵤ u64-of(y + 2⁶³) ⟺ x < y. The reducer cancels σ's two −2⁶³ in σ(a) < σ(b), a law of ℤ, and leaves the
//     translated comparison; here it is the signed comparison of the values themselves, `x < y` on a printer whose word is signed
//     (the JVM's `long`, where the unsigned one was compareUnsigned of two sums C2 did not cancel).
//   - THE DECIDED ORDER. 0 is U's least element, so x <ᵤ 0 is false and 0 ≤ᵤ x is true, whatever x: the theory's l < 0 at a
//     constant digit 0 (lts at (0, 0)).
//
// A closed value of U is read exactly (its constants, the rows' conversions, U's ring operations), as the Go printer's fold reads
// it. Only a comparison whose truth value no π is justified by is rewritten, so every branch keeps its relation (W6).
func orderLaws(f *Func) bool {
	if PlantTheoryOrdersKept {
		return false
	}
	b64 := new(big.Int).Lsh(big.NewInt(1), 64)
	t63 := new(big.Int).Lsh(big.NewInt(1), 63)
	def := map[V]*Stmt{}
	justifies := map[V]bool{} // a branch condition some π of it reads
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			for _, v := range r.Stmts[i].Res {
				def[v] = &r.Stmts[i]
			}
		}
		if r.T == TBranch && (len(r.Then.Pis) > 0 || len(r.Else.Pis) > 0) {
			justifies[r.Cond] = true
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OIf && len(s.Args) > 0 && len(s.Sub) == 2 && (len(s.Sub[0].Pis) > 0 || len(s.Sub[1].Pis) > 0) {
				justifies[s.Args[0]] = true
			}
		}
	})
	// closed is v's integer where it is a closed value: U's as its residue in [0, B), S's as itself
	var closed func(v V, depth int) *big.Int
	closed = func(v V, depth int) *big.Int {
		d := def[v]
		if d == nil || depth > 16 {
			return nil
		}
		arg := func(j int) *big.Int {
			if j >= len(d.Args) {
				return nil
			}
			return closed(d.Args[j], depth+1)
		}
		switch {
		case d.Op == OConst:
			c, _ := ConstValue(d.Lit) // U's literal past int64 too (ADR 0252)
			return c
		case d.Op == OCall && d.Name == "u64-of" && len(d.Args) == 1:
			if x := arg(0); x != nil {
				return new(big.Int).Mod(x, b64)
			}
		case d.Op == OCall && len(d.Args) == 2 && (d.Name == "u64+" || d.Name == "u64*" || d.Name == "u64-"):
			x, y := arg(0), arg(1)
			if x == nil || y == nil {
				return nil
			}
			z := new(big.Int)
			switch d.Name {
			case "u64+":
				z.Add(x, y)
			case "u64*":
				z.Mul(x, y)
			default:
				z.Sub(x, y)
			}
			return z.Mod(z, b64)
		}
		return nil
	}
	// translated says u is u64-of(x + 2⁶³ mod B), x a value of S: it answers x
	translated := func(u V) (V, bool) {
		d := def[u]
		if d == nil || d.Op != OCall || d.Name != "u64-of" || len(d.Args) != 1 {
			return 0, false
		}
		a := def[d.Args[0]]
		if a == nil || a.Op != OAdd || a.Mode != MWrap || len(a.Args) != 2 {
			return 0, false
		}
		for j := 0; j < 2; j++ {
			if c := closed(a.Args[1-j], 0); c != nil && new(big.Int).Mod(c, b64).Cmp(t63) == 0 {
				return a.Args[j], true
			}
		}
		return 0, false
	}
	fresh := func(ty string) V {
		v := V(len(f.Types))
		f.Types = append(f.Types, ty)
		return v
	}
	changed := false
	f.Walk(func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := r.Stmts[i]
			op, cmp := ops[s.Name]
			if s.Op != OCall || !cmp || len(s.Args) != 2 || len(s.Res) != 1 || justifies[s.Res[0]] {
				out = append(out, s)
				continue
			}
			a, b := s.Args[0], s.Args[1]
			ca, cb := closed(a, 0), closed(b, 0)
			// the decided order: 0 is U's least element
			if truth, ok := decidedByZero(op, ca, cb); ok {
				out = append(out, Stmt{Op: OConst, Lit: core.Bool(truth), Res: s.Res, Src: s.Src, Of: s.Of})
				changed = true
				continue
			}
			// the translated order: both sides translated, or one translated and the other a constant c, which is the
			// translation of c − 2⁶³ read signed
			x, xa := translated(a)
			y, yb := translated(b)
			signed := func(c *big.Int) V {
				k := new(big.Int).Sub(c, t63)
				k.Mod(k, b64)
				if k.Cmp(t63) >= 0 {
					k.Sub(k, b64)
				}
				v := fresh("int " + k.String() + " " + k.String())
				out = append(out, Stmt{Op: OConst, Lit: core.Int(k.Int64()), Res: []V{v}, FromTerm: true})
				return v
			}
			switch {
			case xa && yb:
			case xa && cb != nil:
				y = signed(cb)
			case yb && ca != nil:
				x = signed(ca)
			default:
				out = append(out, s)
				continue
			}
			out = append(out, Stmt{Op: op, Args: []V{x, y}, Res: s.Res, Src: s.Src, Of: s.Of, FromTerm: s.FromTerm, Held: s.Held})
			changed = true
		}
		r.Stmts = out
	})
	if changed {
		boolLaws(f)
	}
	return changed
}

// boolLaws are the guarded choice's on 𝔹 = 1 + 1, which the decided order leaves to apply: a choice whose arms yield one
// constant is that constant (if c then k else k = k), and one whose arms yield true and false is its condition (if c then true
// else false = c). A branch whose two arms yield one constant is that yield, its arms' π-parameters going with them.
func boolLaws(f *Func) {
	// constant is the truth value a region yields where it does nothing else
	constant := func(r *Region) (bool, bool) {
		if r == nil || r.T != TYield || len(r.Args) != 1 {
			return false, false
		}
		var k *core.Term
		for i := range r.Stmts {
			s := &r.Stmts[i]
			// a constant, a row's conversion, U's ring operation or order, or a comparison: pure, and read by nothing the arm yields
			pure := s.Op == OCall && (s.Name == "u64-of" || s.Name == "int-of-u64" || s.Name == "u64+" || s.Name == "u64-" ||
				s.Name == "u64*" || s.Name == "u64=" || ops[s.Name] != 0) || s.Op.IsCmp() && s.Name == ""
			if s.Op != OConst && !pure || len(s.Res) != 1 {
				return false, false
			}
			if s.Op == OConst && s.Res[0] == r.Args[0] {
				k = s.Lit
			}
		}
		if k == nil || k.Kind != core.KBool {
			return false, false
		}
		return k.IsTrue(), true
	}
	ren := map[V]V{}
	for again := true; again; {
		again = false
		f.Walk(func(r *Region) {
			if r.T == TBranch {
				a, okA := constant(r.Then)
				b, okB := constant(r.Else)
				if okA && okB && a == b {
					v := V(len(f.Types))
					f.Types = append(f.Types, "bool")
					r.Stmts = append(r.Stmts, Stmt{Op: OConst, Lit: core.Bool(a), Res: []V{v}, FromTerm: true})
					r.T, r.Args, r.Cond, r.Then, r.Else = TYield, []V{v}, 0, nil, nil
					again = true
				}
			}
			out := r.Stmts[:0]
			for _, s := range r.Stmts {
				if s.Op == OIf && len(s.Sub) == 2 && len(s.Res) == 1 && f.Types[s.Res[0]] == "bool" {
					a, okA := constant(s.Sub[0])
					b, okB := constant(s.Sub[1])
					switch {
					case okA && okB && a == b:
						out = append(out, Stmt{Op: OConst, Lit: core.Bool(a), Res: s.Res, FromTerm: true})
						again = true
						continue
					case okA && okB && a && !b:
						ren[s.Res[0]] = s.Args[0]
						again = true
						continue
					}
				}
				out = append(out, s)
			}
			r.Stmts = out
		})
		f.rename(ren)
	}
}

// ops are U's orders, by the IR's comparison of S they become under the translation.
var ops = map[string]Op{"u64<": OLt, "u64<=": OLe, "u64>": OGt, "u64>=": OGe}

// decidedByZero is the unsigned comparison's truth where one side is the constant 0, U's least element.
func decidedByZero(op Op, a, b *big.Int) (bool, bool) {
	zero := func(x *big.Int) bool { return x != nil && x.Sign() == 0 }
	switch {
	case op == OLt && zero(b), op == OGt && zero(a):
		return false, true // x < 0, 0 > x
	case op == OGe && zero(b), op == OLe && zero(a):
		return true, true // x >= 0, 0 <= x
	}
	return false, false
}

// PlantTheoryOrdersKept leaves the theory's comparisons as U's, translated and undecided, as before (TestTheTheorysOrdersAreS).
var PlantTheoryOrdersKept bool

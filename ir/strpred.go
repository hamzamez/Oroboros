package ir

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/presburger"
)

// A HOMOMORPHISM OF THE STRINGS IS FIXED BY ITS GENERATORS (ADR 0091, 0163): `nulfree` is the kernel of ν = h_{0}, and s ≠ "" is λ = h_Σ. Each
// is decided on how a string is made, and is an atom of what it is not seen to be made of. `utf8_valid` is the recognizer of V, true of
// a table of ASCII (ADR 0095).

// strPred is a predicate of a string or a table of bytes, as a formula.
func (x *prover) strPred(name string, v V, depth int) *presburger.Formula {
	yes, no := presburger.And(), presburger.Or()
	of := func(b bool) *presburger.Formula {
		if b {
			return yes
		}
		return no
	}
	v = x.rep(v)
	s := x.def[v]
	if name == "utf8-valid" {
		if e := x.fact(v); e.hasEl && (e.el.bot || !e.el.nlo && !e.el.phi && e.el.lo.sign() >= 0 && !ei(127).lt(e.el.hi)) {
			return yes
		}
		if s != nil && s.Op == OArray {
			var b []byte
			for _, a := range s.Args {
				d := x.def[x.rep(a)]
				if d == nil || d.Op != OConst || constOf(d.Lit) == nil || constOf(d.Lit).BitLen() > 8 {
					b = nil
					break
				}
				b = append(b, byte(constOf(d.Lit).Int64()))
			}
			if len(b) == len(s.Args) {
				return of(utf8.Valid(b) || PlantLiteralUTF8Valid)
			}
		}
		// a table of constants as static data: its bytes, as the `array`'s above (consttables-research)
		if xs, ok := globalIntsOf(s); ok && !PlantGlobalFactsDeclared {
			b := make([]byte, 0, len(xs))
			for _, c := range xs {
				if c.Sign() < 0 || c.BitLen() > 8 {
					b = nil
					break
				}
				b = append(b, byte(c.Int64()))
			}
			if len(b) == len(xs) {
				return of(utf8.Valid(b) || PlantLiteralUTF8Valid)
			}
		}
		if s != nil && s.Op == OCall && s.Name == "utf8-encode" {
			return yes
		}
		if s != nil && s.Op == OTabulate && depth < 8 && !PlantTableRulesOpaque {
			if f := x.tableRule(s, depth); f != nil {
				return f
			}
		}
	} else if s != nil && depth < 8 {
		switch {
		case s.Op == OConst && s.Lit.Kind == core.KStr:
			return of(strLit(name, s.Lit.Str))
		case s.Op == OCall && s.Name == core.ConcatName && !PlantConcatUnread:
			a, b := x.strPred(name, s.Args[0], depth+1), x.strPred(name, s.Args[1], depth+1)
			if name == "nonempty" {
				return presburger.Or(a, b)
			}
			return presburger.And(a, b)
		case s.Op == OCall && s.Name == "string-of":
			if name == "nonempty" {
				return yes
			}
			return presburger.Not(presburger.EqF(x.lin(s.Args[0])))
		case s.Op == OCall && s.Name == "decimal":
			return yes
		case s.Op == OIf && s.Sub[0].T == TYield && s.Sub[1].T == TYield:
			k := x.nth[v]
			c := x.truthOf(s.Args[0])
			return presburger.Or(presburger.And(c, x.strPred(name, s.Sub[0].Args[k], depth+1)),
				presburger.And(presburger.Not(c), x.strPred(name, s.Sub[1].Args[k], depth+1)))
		case s.Op == OIndex && !PlantTableEntriesUnread: // one of a literal table's entries, whatever the index is
			if t := x.def[x.rep(s.Args[0])]; t != nil && t.Op == OArray && len(t.Args) <= 64 {
				all := []*presburger.Formula{}
				for _, a := range t.Args {
					all = append(all, x.strPred(name, a, depth+1))
				}
				return presburger.Or(presburger.And(all...), x.strLeaf(name, v))
			}
		}
	}
	return x.strLeaf(name, v)
}

// strLeaf is a predicate of a text nothing says how it was made: to be nonempty is to be another than "", and the rest are propositions of it.
func (x *prover) strLeaf(name string, v V) *presburger.Formula {
	if name == "nonempty" && isText(x.f.Types[v]) {
		return compare("ne", x.lin(v), x.textNumber(""))
	}
	return presburger.Prop("s" + name + "(" + x.valueName(v) + ")")
}

func strLit(name, s string) bool {
	if name == "nonempty" {
		return s != ""
	}
	if PlantLiteralScalarsUnread {
		return true
	}
	return !strings.ContainsRune(s, 0)
}

// strArg is a predicate of a formula's argument.
func (x *prover) strArg(name string, e *Expr, args []V) (*presburger.Formula, bool) {
	switch {
	case e.K == EArg:
		return x.strPred(name, args[e.I], 0), true
	case e.K == ESym && len(e.Args) == 0 && strings.HasPrefix(e.X, "\""):
		if t, err := strconv.Unquote(e.X); err == nil && strLit(name, t) {
			return presburger.And(), true
		}
		return presburger.Or(), true
	}
	return nil, false
}

// emptyEq is an equation of a string and "", the negation of λ.
func (x *prover) emptyEq(a, b V) (*presburger.Formula, bool) {
	empty := func(v V) bool {
		s := x.def[x.rep(v)]
		return s != nil && s.Op == OConst && s.Lit.Kind == core.KStr && s.Lit.Str == ""
	}
	switch {
	case empty(a):
		return presburger.Not(x.strPred("nonempty", b, 0)), true
	case empty(b):
		return presburger.Not(x.strPred("nonempty", a, 0)), true
	}
	return nil, false
}

var strName = map[string]bool{"nulfree": true, "utf8-valid": true}

// tableRule is V on a table made by a rule, where the rule is one of the two V's algebra speaks of (ADR 0112, strings.md §11;
// the old refinement layer's catRule and copyRule): V is a submonoid of B*, so
//   - t = table(n, i ↦ x(i)) with n = len x is x, extensionally: t ∈ V iff x ∈ V;
//   - t = table(n, k ↦ if k < len x { x(k) } else { y(k − len x) }) with n = len x + len y is x·y: in V where x and y are.
//
// The length's equation is a conjunct of the formula, decided with the rest. Any other rule is no formula (nil).
func (x *prover) tableRule(s *Stmt, depth int) *presburger.Formula {
	r := s.Sub[0]
	if len(r.Params) != 1 || r.T != TYield || len(r.Args) != 1 || len(s.Args) != 1 {
		return nil
	}
	i, n := r.Params[0], s.Args[0]
	isI := func(v V) bool { return x.rep(v) == i }
	def := func(v V) *Stmt { return x.def[x.rep(v)] }
	index := func(v V) (t, at V, ok bool) {
		if d := def(v); d != nil && d.Op == OIndex && len(d.Args) == 2 {
			return x.rep(d.Args[0]), d.Args[1], true
		}
		return 0, 0, false
	}
	lenOf := func(v V) (V, bool) {
		if d := def(v); d != nil && d.Op == OLen && len(d.Args) == 1 {
			return x.rep(d.Args[0]), true
		}
		return 0, false
	}
	// a copy
	if t, at, ok := index(r.Args[0]); ok && isI(at) {
		return presburger.And(presburger.EqF(x.lin(n).Add(x.length(t), -1)), x.strPred("utf8-valid", t, depth+1))
	}
	// a concatenation
	d := def(r.Args[0])
	if d == nil || d.Op != OIf || len(d.Sub) != 2 || d.Sub[0].T != TYield || d.Sub[1].T != TYield || len(d.Sub[0].Args) != 1 ||
		len(d.Sub[1].Args) != 1 {
		return nil
	}
	c := def(d.Args[0])
	if c == nil || c.Op != OLt || !isI(c.Args[0]) {
		return nil
	}
	xt, ok := lenOf(c.Args[1])
	if !ok {
		return nil
	}
	t1, j1, ok := index(d.Sub[0].Args[0])
	if !ok || t1 != xt || !isI(j1) {
		return nil
	}
	yt, j2, ok := index(d.Sub[1].Args[0])
	if !ok {
		return nil
	}
	sub := def(j2)
	if sub == nil || sub.Op != OSub || !isI(sub.Args[0]) {
		return nil
	}
	if l, ok := lenOf(sub.Args[1]); !ok || l != xt {
		return nil
	}
	return presburger.And(presburger.EqF(x.lin(n).Add(x.length(xt), -1).Add(x.length(yt), -1)),
		x.strPred("utf8-valid", xt, depth+1), x.strPred("utf8-valid", yt, depth+1))
}

// PlantTableRulesOpaque reads a table made by a rule as an atom of V, as before: the realizations lang.cat and lang.text-v
// are then refused, str.text's utf8_valid not following (TestTheRealizationsByTheEvaluator).
var PlantTableRulesOpaque bool

// PlantConcatUnread reads a concatenation as an atom of the predicate, not by its sides (λ(a·b) = λa ∨ λb, ν's the conjunction);
// PlantTableEntriesUnread a literal table's read as an atom, not one of its entries; PlantLiteralScalarsUnread a literal as NUL-free
// without its scalars (emit's TestANonEmptyStringIsDecidedByItsHomomorphism and TestACStringIsTheKernelOfNu).
var PlantConcatUnread, PlantTableEntriesUnread, PlantLiteralScalarsUnread bool

// PlantLiteralUTF8Valid reads every literal's bytes as valid UTF-8 without φ (emit's TestValidUTF8IsRecognizedByItsMonoid).
var PlantLiteralUTF8Valid bool

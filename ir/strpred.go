package ir

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"oroboros/core"
	"oroboros/presburger"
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
				return of(utf8.Valid(b))
			}
		}
		// a table of constants as static data: its bytes, as the `array`'s above (consttables-research)
		if xs, ok := globalIntsOf(s); ok && !PlantGlobalFactsDeclared {
			b := make([]byte, 0, len(xs))
			for _, c := range xs {
				if c < 0 || c > 255 {
					b = nil
					break
				}
				b = append(b, byte(c))
			}
			if len(b) == len(xs) {
				return of(utf8.Valid(b))
			}
		}
		if s != nil && s.Op == OCall && s.Name == "utf8-encode" {
			return yes
		}
	} else if s != nil && depth < 8 {
		switch {
		case s.Op == OConst && s.Lit.Kind == core.KStr:
			return of(strLit(name, s.Lit.Str))
		case s.Op == OCall && s.Name == "concat":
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
		case s.Op == OIndex: // one of a literal table's entries, whatever the index is
			if t := x.def[x.rep(s.Args[0])]; t != nil && t.Op == OArray && len(t.Args) <= 64 {
				all := []*presburger.Formula{}
				for _, a := range t.Args {
					all = append(all, x.strPred(name, a, depth+1))
				}
				return presburger.Or(presburger.And(all...), presburger.Prop("s"+name+"("+x.valueName(v)+")"))
			}
		}
	}
	return presburger.Prop("s" + name + "(" + x.valueName(v) + ")")
}

func strLit(name, s string) bool {
	if name == "nonempty" {
		return s != ""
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

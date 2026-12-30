package eval

import (
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
)

// A CLAIM'S TERMS ARE OF SORTS, AS A PROGRAM'S ARE. To the prover a text is a number nobody chose, ι(s), another for another text and otherwise any: all that is asked of it is whether two are one (textno-2026-12-29). So an order, a sum
// or a number beside one says nothing of the texts and something of ι, which each proof has its own of: `"a" < "b"` was proven by one theorem and `"b" < "a"` by another, and from the two together that 70 is a place of a table of two
// (claimsorts-2026-12-29). A program is refused each of them; so is a claim, here.

// typeOf is the type of what a term stands for, "" where it is not known.
func (e *ev) typeOf(x *ir.Expr) string {
	switch {
	case x == nil:
		return ""
	case x.K == ir.EArg:
		if PlantOperandByPlace {
			return ""
		}
		return e.leafSort(dyn{ir.V(x.I)})
	case x.K == ir.EVar:
		if t, ok := e.prog.ofVar[x.X]; ok {
			return t
		}
		if e.logic != nil {
			return e.logic.of[x.X]
		}
		return ""
	case x.K == ir.EAt:
		return core.ArrayElem(e.typeOf(x.L))
	case x.K == ir.EIte:
		if t := e.typeOf(x.L); t != "" {
			return t
		}
		return e.typeOf(x.R)
	case x.K == ir.ESym && strings.HasPrefix(x.X, `"`):
		return "string"
	case x.K == ir.ESym && x.Spec != nil && !PlantSpecSortForgotten:
		return e.prog.specSort[x.X]
	case x.K == ir.ESym:
		if p, ok := e.tg.Prims.Get(x.X); ok && len(p.Results) <= 1 {
			return e.prog.denotes(p.Result)
		}
		return ""
	}
	return "int"
}

// kindInClaim is the sort of a value of a claim, "" where it is not known.
func (e *ev) kindInClaim(v Val) string {
	v = e.read(v)
	if t, ok := v.(term); ok {
		return e.sortNamed(e.typeOf(t.x))
	}
	if d, ok := v.(dyn); ok && e.sortOf(v) == "" {
		return e.sortNamed(e.hostTy[d.v])
	}
	return e.sortOf(v)
}

// sortNamed is the sort of a type's values, a host's string a text as the language's is: Go's, of bytes.
func (e *ev) sortNamed(ty string) string {
	if s := sortIn(ty); s != "" || ty == "" {
		return s
	}
	if h := e.tg.Types[ty]; h != "" && h == e.tg.Types["string"] {
		return "string"
	}
	return ""
}

// isText is whether a value of a claim is a text.
func (e *ev) isText(v Val) bool { return !PlantTextIsANumber && e.kindInClaim(v) == "string" }

// PlantTextIsANumber reads a text in a claim as the number the prover has for it, as before (TestATextInAClaimIsNoNumber).
var PlantTextIsANumber bool

// textBesideNumber refuses a text beside a number.
func (e *ev) textBesideNumber(a, b Val) {
	number := func(v Val) bool { k := e.kindInClaim(v); return k == "int" || k == "num" }
	if e.isText(a) && number(b) || e.isText(b) && number(a) {
		panic(undecided{"it compares a text with a number, and no text is one"})
	}
}

// ofType says what type a claim's variable is of.
func (e *ev) ofType(x term, ty string) {
	if ty = e.prog.denotes(ty); ty == "" {
		return
	}
	if e.logic.of == nil {
		e.logic.of = map[string]string{}
	}
	e.logic.of[x.x.X] = ty
}

// givenKind refuses a text where a host's function takes a number, and a number where it takes a text: its value there would be that of the text the number happens to stand for.
func (e *ev) givenKind(name string, v Val, ty string) {
	want, k := e.sortNamed(ty), e.kindInClaim(v)
	if want == "string" && (k == "int" || k == "num") && !PlantTextIsANumber || (want == "int" || want == "num") && e.isText(v) {
		panic(undecided{core.ShowName(name) + " takes " + core.ShowSet(ty) + ", and is given " + map[bool]string{true: "a text", false: "a number"}[k == "string"]})
	}
}

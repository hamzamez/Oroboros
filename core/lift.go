package core

import (
	"fmt"
	"strings"
)

// A SEPARATION INSIDE A FORMER IS ITS PREDICATE LIFTED (ADR 0228; Hermida and Jacobs 1998). A former F of sets, built of products, sums and
// tables, takes {x ∈ S : φ} to
//
//	F({x ∈ S : φ}) = {y ∈ F(S) : F̂(φ)(y)}
//	F̂ of a product, φ at each component; of a variant, tag(y) ∈ C_j ⇒ φ(slot_j(y)) (ADR 0227); of a table, ∀ k ∈ [0, len(y)) : φ(y(k))
//
// so a header's set is the base F(S), which is all a representation is chosen from, and the claim F̂(φ) is a conjunct of its `where` or its
// `ensure`, as a separation that is a binder's whole set is (separated). D writes it
//
//	(#member "T" x "S₀" φ₀ "S₁" φ₁ …)
//
// T the set with each separation an atom `#sep0`, `#sep1`, …, atom i the set {· ∈ Sᵢ : φᵢ}, Sᵢ of atoms after it. The evaluator computes F̂ over T
// (eval/lift.go): a variant's constructors are known there and not here.
const MemberName = "#member"

// SepAtom is the name of the i-th separation of a #member's set.
func SepAtom(i int) string { return fmt.Sprintf("#sep%d", i) }

// lifted is a header's set as its base and the claim its separations make of x, nil where it holds none.
func lifted(set, x Expr) (Expr, Expr) {
	if !holdsSep(set) {
		return set, nil
	}
	return eraseSeps(set), &Apply{Fn: &Var{Name: MemberName}, Args: []Expr{set, x}}
}

func holdsSep(e Expr) bool {
	if _, _, _, ok := separation(e); ok {
		return true
	}
	if a, ok := e.(*Apply); ok {
		for _, x := range a.Args {
			if holdsSep(x) {
				return true
			}
		}
	}
	return false
}

func eraseSeps(e Expr) Expr {
	if _, s, _, ok := separation(e); ok {
		return eraseSeps(s)
	}
	a, ok := e.(*Apply)
	if !ok || !holdsSep(e) {
		return e
	}
	out := *a
	out.Args = make([]Expr, len(a.Args))
	for i, x := range a.Args {
		out.Args[i] = eraseSeps(x)
	}
	return &out
}

// member is D of a lifted claim.
func (d *desugarer) member(set, x Expr) *Term {
	var rest []*Term
	n := 0
	var atoms func(e Expr) Expr
	atoms = func(e Expr) Expr {
		if b, s, phi, ok := separation(e); ok {
			i := n
			n++
			at := len(rest)
			rest = append(rest, nil, nil)
			rest[at], rest[at+1] = Str(TypeTerm(d.term(atoms(s)))), Fn([]string{b}, d.term(phi))
			return &Var{Name: SepAtom(i)}
		}
		a, ok := e.(*Apply)
		if !ok || !holdsSep(e) {
			return e
		}
		out := *a
		out.Args = make([]Expr, len(a.Args))
		for i, y := range a.Args {
			out.Args[i] = atoms(y)
		}
		return &out
	}
	t := Str(TypeTerm(d.term(atoms(set))))
	return &Term{Kind: KApp, Kids: append([]*Term{Name(MemberName), t, d.term(x)}, rest...)}
}

// IsMember recognises a lifted claim.
func IsMember(t *Term) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) >= 5 && len(t.Kids)%2 == 1 && t.Kids[0].Kind == KName && t.Kids[0].Name == MemberName &&
		t.Kids[1].Kind == KStr
}

// PlantSeparationErased drops a nested separation's claim, its base alone left (TestASeparationInsideAFormer).
var PlantSeparationErased bool

// showMemberSet is a lifted claim's set as the header wrote it, args its "T" x "S₀" φ₀ ….
func showMemberSet(args []*Term) string {
	if strings.HasPrefix(args[0].Str, AppliedAt) && args[3].Kind == KFn {
		return "{ applied where " + ShowTerm(args[3].Body()) + " }"
	}
	set := ShowSet(args[0].Str)
	for i, k := 2, 0; i+1 < len(args); i, k = i+2, k+1 { // atom k's set may hold atoms after it, met next
		phi := args[i+1]
		said := "set { x ∈ " + ShowSet(args[i].Str) + " : … }"
		if phi.Kind == KFn && len(phi.Params) == 1 {
			x, body := phi.Params[0], phi.Body()
			if x == setBinder { // of a set with no name for its element, `Even ∩ Third`: a letter that its condition says nothing by
				names := map[string]bool{}
				namesIn(body, names)
				for x = "n"; names[x]; x += "'" {
				}
				body = subst(body, map[string]*Term{setBinder: Name(x)})
			}
			said = "set { " + ShowName(x) + " ∈ " + ShowSet(args[i].Str) + " : " + ShowTerm(body) + " }"
			if phi.Params[0] == endBinder {
				said = shownRange(args[i].Str, phi.Body())
			}
		}
		if S, ok := onTheSet(phi); ok {
			said = Spell(S)
		}
		for _, atom := range []string{"`" + SepAtom(k) + "`", SepAtom(k)} {
			set = replaceAtom(set, atom, said)
		}
	}
	return set
}

// replaceAtom replaces an atom, #sep1 in it and not in #sep10.
func replaceAtom(s, atom, by string) string {
	var b strings.Builder
	for {
		i := strings.Index(s, atom)
		if i < 0 {
			break
		}
		j := i + len(atom)
		b.WriteString(s[:i])
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			b.WriteString(atom)
		} else {
			b.WriteString(by)
		}
		s = s[j:]
	}
	return b.String() + s
}

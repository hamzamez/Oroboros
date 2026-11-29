package core

import "strings"

// A SUM OF ATOMS IS ITS USES (sumbind-2026-11-29). A host call's result(T, E) is
//
//	if c ⟨0, v⟩ ⟨1, e⟩
//
// with c the niche test of the error and the components names and literals: a pure value made of atoms. Bound and then read, it was taken apart
// where it was bound (η for products), (if c ⟨ā⟩ ⟨b̄⟩)(λx̄. REST) ⟶ if c REST[ā/x̄]
// REST[b̄/x̄], which copies everything after the binding: k sums bound and read
// emitted 2ᵏ continuations, 3,335 lines of Go for eight os.Stat where the same
// eight read directly are 68. Three laws, each exact:
//
//	ASSOCIATIVITY of bind: let r = (p ≫= λx̄. M) in b  =  p ≫= λx̄. (let r = M in b)
//	β for a pure value:    let r = M in b             =  b[M/r]
//	CASE of a known sum:   (if c ⟨ā⟩ ⟨b̄⟩)(λx̄. A)      =  if c A[ā/x̄] A[b̄/x̄]
//
// so each reader meets the constructor, its arms the only thing copied, and tag
// and payload stay tied together for the analyses. Work stays where it was (ADR
// 0071): a reader tested the tag, and now tests c, a comparison of atoms.

// PlantTagTreeBound binds a sum of atoms as any value (TestASumOfAtomsIsItsUses).
var PlantTagTreeBound bool

// tagTree says t is a sum made of atoms: a conditional on a stable test between two
// tuples whose components are names and literals, or two such.
func (e *Env) tagTree(t *Term) bool {
	if PlantTagTreeBound {
		return false
	}
	n := 0
	var ok func(t *Term) bool
	ok = func(t *Term) bool {
		if n++; n > 8 {
			return false
		}
		if t.Kind == KFn && len(t.Params) == 1 && IsTupleBinder(t.Params[0]) {
			b := t.Closed()
			if b.Kind != KApp || b.Kids[0].Kind != KBound || b.Kids[0].Depth != 0 {
				return false
			}
			for _, c := range b.Kids[1:] {
				if !atom(c) {
					return false
				}
			}
			return true
		}
		return t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == "if" && e.Prim["if"] &&
			e.stableTest(t.Kids[1]) && ok(t.Kids[2]) && ok(t.Kids[3])
	}
	// a tuple alone is β's already (a λ is duplicable); a sum is a conditional
	return t.Kind == KApp && ok(t)
}

func atom(t *Term) bool {
	switch t.Kind {
	case KName, KInt, KBool, KBound, KStr:
		return true
	case KFn: // the unit, a tuple of none
		return len(t.Params) == 1 && IsTupleBinder(t.Params[0]) && len(t.Closed().Kids) == 1
	}
	return false
}

// stableTest is a test of atoms as cheap as the tag's comparison it stands for: a
// niche test of an atom, or a Boolean variable. The tests a sum is substituted
// with and the tests Shannon's expansion decides are this one set, so a reader
// under an arm that has decided one is never left with it.
func (e *Env) stableTest(t *Term) bool {
	switch t.Kind {
	case KBound:
		return true
	case KName:
		return !e.Prim[t.Name] && e.Defs[t.Name] == nil
	case KApp:
		return len(t.Kids) == 2 && t.Kids[0].Kind == KName && strings.HasPrefix(t.Kids[0].Name, "#niche:") &&
			e.Prim[t.Kids[0].Name] && e.Pure[t.Kids[0].Name] && atom(t.Kids[1])
	}
	return false
}

// tailSum is (λr. b) v re-associated, v a host call's continuation, a let or a
// mark ending in a sum of atoms: the binding moved to that tail, where β
// substitutes it.
func (e *Env) tailSum(v, lam *Term) (*Term, bool) {
	if e.tagTree(v) {
		return App(lam, v), true
	}
	if v.Kind != KApp || PlantTagTreeBound {
		return nil, false
	}
	under := func(k *Term) (*Term, bool) {
		names := e.freshNames(len(k.Params), k, lam)
		fresh := make([]*Term, len(names))
		for i := range names {
			fresh[i] = Name(names[i])
		}
		in, ok := e.tailSum(k.OpenWith(fresh), lam)
		if !ok {
			return nil, false
		}
		return Fn(names, in), true
	}
	switch {
	case isMultiApp(v, e):
		if k, ok := under(v.Kids[1]); ok {
			return App(v.Kids[0], k), true
		}
	case isLet(v) && len(v.Kids) == 3 && v.Kids[2].Kind == KFn && len(v.Kids[2].Params) == 1:
		if k, ok := under(v.Kids[2]); ok {
			return App(v.Kids[0], v.Kids[1], k), true
		}
	case IsRequireWhere(v):
		if in, ok := e.tailSum(v.Kids[3], lam); ok {
			return withWhere(v, in), true
		}
	}
	return nil, false
}

// SHANNON'S EXPANSION, ON A STABLE TEST. In if c {A} else {B}, c is true in A and
// false in B, for a c whose value is the same wherever it is read (stableTest, its
// names immutable). The laws above put a sum's test at each reader, so a reader
// under an arm that has decided it is left with a dead branch, its payload the
// placeholder of an unselected slot: Go printed nil.IsAbs() there, which nothing
// runs and Go does not compile. A conjunction true makes each conjunct true, a
// disjunction false each disjunct false.

// PlantTestForgotten leaves a decided test in its own arm
// (TestADecidedTestIsDecidedInItsArm).
var PlantTestForgotten bool

// given is the two arms of a conditional on c, each with c's tests decided in it,
// reduced again where one was met.
func (e *Env) given(c, a, b *Term, fuel *int) (*Term, *Term, error) {
	if PlantTestForgotten {
		return a, b, nil
	}
	arm := func(t *Term, value bool) (*Term, error) {
		tests := e.testsOf(c, value, nil)
		out := t
		for _, x := range tests {
			out = decide(out, x, value, false, 0)
		}
		if out == t {
			return t, nil
		}
		return normalize(out, e, fuel)
	}
	a, err := arm(a, true)
	if err != nil {
		return nil, nil, err
	}
	b, err = arm(b, false)
	return a, b, err
}

// testsOf are the stable tests whose value is `value` where c's is.
func (e *Env) testsOf(c *Term, value bool, out []*Term) []*Term {
	if e.stableTest(c) {
		return append(out, c)
	}
	if c.Kind == KApp && len(c.Kids) == 4 && c.Kids[0].Kind == KName && c.Kids[0].Name == "if" {
		switch x, y := c.Kids[2], c.Kids[3]; {
		case value && y.Kind == KBool && !y.IsTrue(): // x && y
			return e.testsOf(x, value, e.testsOf(c.Kids[1], value, out))
		case !value && x.Kind == KBool && x.IsTrue(): // x || y
			return e.testsOf(y, value, e.testsOf(c.Kids[1], value, out))
		}
	}
	return out
}

// decide is t with the test x, depth binders further in, its value wherever it is
// a CONDITION, cond saying t is one; t itself where it is none. A Boolean variable
// read as data stays the variable.
func decide(t, x *Term, value, cond bool, depth int) *Term {
	if cond && sameShifted(t, x, depth) {
		return Bool(value)
	}
	if len(t.Kids) == 0 {
		return t
	}
	d := depth
	if t.Kind == KFn {
		d++
	}
	isIf := t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == "if"
	var kids []*Term
	for i, k := range t.Kids {
		// a condition's conjuncts and disjuncts are its arms
		n := decide(k, x, value, isIf && (i == 1 || cond && i > 1), d)
		if n != k && kids == nil {
			kids = append([]*Term(nil), t.Kids...)
		}
		if kids != nil {
			kids[i] = n
		}
	}
	if kids == nil {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// sameShifted says t is x read depth binders further in.
func sameShifted(t, x *Term, depth int) bool {
	if t.Kind != x.Kind || len(t.Kids) != len(x.Kids) {
		return false
	}
	switch t.Kind {
	case KBound:
		return t.Depth == x.Depth+depth && t.Index == x.Index
	case KApp:
		for i := range t.Kids {
			if !sameShifted(t.Kids[i], x.Kids[i], depth) {
				return false
			}
		}
		return true
	}
	return t.Equal(x)
}

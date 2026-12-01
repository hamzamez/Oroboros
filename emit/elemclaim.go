package emit

import (
	"math/big"
	"strings"

	"oroboros/core"
)

// A TABLE'S SET AT A CALL IS THE SAME FORMULA (the book's finding 135). f with
// a parameter t ∈ Array(lo..hi), applied to a, owes ⟦a⟧ ∈ Array(lo..hi), which
// is ∀ k ∈ 0..len(a) − 1 : lo <= a(k) <= hi: tableSetFormula's universal, now
// an obligation where it was an assumption. ADR 0154's sort claim (#in S a i)
// is decided by the type checker, which compares sorts and reads a literal's or
// a rule's elements as an unranged int, so `g(array { 3, 10 })` against
// `fn g(t ∈ Array(0..9))` compiled; an argument declared Array(0..20) was
// refused by containment. So the claim's range part is this formula, a
// where-mark beside the typing mark, which two deciders read: the IR's, which
// proves it of every value a became from their element intervals
// (ir.DischargeRanges, el(a) ⊆ [lo, hi] ⇒ the universal), and the refinement
// layer's logic (ADR 0145). It is logic, erased once decided, so the argument
// is neither copied at run time nor kept from fusing.

// ElementsDef labels an element claim's where-mark.
const ElementsDef = "a table's elements"

// ElementsClaim is the formula a ∈ ty owes for its elements, for ty a table of
// an integer range with an end in int64; nil for any other set.
func ElementsClaim(ty string, a *core.Term) *core.Term {
	if PlantElementClaimUnowed {
		return nil
	}
	if core.IsBuffer(ty) {
		ty = "array " + strings.TrimPrefix(ty, "buffer ")
		if PlantLentElementsUnowed {
			return nil
		}
	}
	// A MAP'S VALUES are a table's, vals(m) = m ∘ keys(m)
	if _, v, ok := core.MapTypes(ty); ok {
		if PlantMapValuesUnowed {
			return nil
		}
		ty, a = "array "+v, core.App(core.Name(ValuesName), a)
	}
	lo, hi, ok := core.RangeEnds(core.ArrayElem(ty))
	if !ok {
		return nil
	}
	return readsIn(a, func(k *core.Term) *core.Term { return core.App(a, k) }, lo, hi)
}

// ElementsClaims are the formulas a ∈ ty owes for its elements: ElementsClaim, and of a table of products, or of records, each
// component's, ∀ k ∈ 0..len(a) − 1 : lo <= a(k)(j) <= hi (the book's finding 212). Only an integer table's was owed, and a body assumes
// every component's. Held flat the table is one of the HULL of their sets (Theorem P), which is all a body assumes of it and all a
// definition establishes, so [lo, hi] is the hull; a literal's components are columns, each owed in its own set.
func ElementsClaims(ty string, a *core.Term) []*core.Term {
	if phi := ElementsClaim(ty, a); phi != nil {
		return []*core.Term{phi}
	}
	if PlantElementClaimUnowed || PlantProductElementsUnowed {
		return nil
	}
	if core.IsBuffer(ty) {
		ty = "array " + strings.TrimPrefix(ty, "buffer ")
	}
	leaves := ProductLeaves(core.ArrayElem(ty))
	hlo, hhi, held := HullOf(leaves)
	var out []*core.Term
	for j, s := range leaves {
		lo, hi, ok := core.RangeEnds(s)
		// a literal's is its column's, a table of integers
		if col := literalColumn(a, j, len(leaves)); col != nil {
			if phi := readsIn(col, func(k *core.Term) *core.Term { return core.App(col, k) }, lo, hi); ok && phi != nil {
				out = append(out, phi)
			}
			continue
		}
		if !held {
			continue
		}
		read := func(k *core.Term) *core.Term {
			if len(leaves) == 1 {
				return core.App(a, k)
			}
			return core.App(core.App(a, k), core.Int(int64(j)))
		}
		if phi := readsIn(a, read, hlo, hhi); phi != nil {
			out = append(out, phi)
		}
	}
	return out
}

// HullOf is the least range that holds every component's, ok false where one is no range.
func HullOf(leaves []string) (lo, hi *big.Int, ok bool) {
	for j, s := range leaves {
		l, h, r := core.RangeEnds(s)
		if !r {
			return nil, nil, false
		}
		if j == 0 || lo != nil && (l == nil || l.Cmp(lo) < 0) {
			lo = l
		}
		if j == 0 || hi != nil && (h == nil || h.Cmp(hi) > 0) {
			hi = h
		}
	}
	return lo, hi, len(leaves) > 0
}

// ProductLeaves are the components a table's element has where it is a tuple or a record.
func ProductLeaves(elem string) []string {
	if core.IsRecord(elem) {
		return core.RecordLeafTypes(elem)
	}
	return core.ProdTypes(elem)
}

// literalColumn is column j of a literal table of n-tuples written out, nil where a is none.
func literalColumn(a *core.Term, j, n int) *core.Term {
	if a == nil || a.Kind != core.KApp || len(a.Kids) < 2 || a.Kids[0].Kind != core.KName || a.Kids[0].Name != "array" || n < 2 {
		return nil
	}
	col := []*core.Term{a.Kids[0]}
	for _, e := range a.Kids[1:] {
		if e.Kind != core.KFn || len(e.Params) != 1 {
			return nil
		}
		b := e.OpenWith([]*core.Term{core.Name("#k")})
		if b.Kind != core.KApp || len(b.Kids) != n+1 || b.Kids[0].Kind != core.KName || b.Kids[0].Name != "#k" {
			return nil
		}
		col = append(col, b.Kids[1+j])
	}
	return &core.Term{Kind: core.KApp, Kids: col}
}

// PlantProductElementsUnowed owes nothing of a table of products' elements, as before: a call of f(t ∈ Array((0..9, 0..9))) with a
// table of others compiles, and what f answers is read past a table's end (TestATableOfProductsOwesItsElements).
var PlantProductElementsUnowed bool

// ElementsRead is a formula ∀ k ∈ S : lo <= a(…) && a(…) <= hi read for its PROOF alone: every element of a in [lo, hi] makes it
// true whatever S is and whatever index reads a, so a's element interval proves it. It is not the formula of a's set, which
// ElementsOf reads, and nothing assumes it.
func ElementsRead(cond *core.Term) (a *core.Term, lo, hi *big.Int, ok bool) {
	if cond == nil || cond.Kind != core.KApp || len(cond.Kids) != 3 || cond.Kids[0].Kind != core.KName ||
		cond.Kids[0].Name != core.ForallName || cond.Kids[2].Kind != core.KFn || len(cond.Kids[2].Params) != 1 {
		return nil, nil, nil, false
	}
	const bound = "#ek"
	parts := []*core.Term{cond.Kids[2].OpenWith([]*core.Term{core.Name(bound)})}
	if b := parts[0]; isApp(b, "if", 3) && b.Kids[3].Kind == core.KBool && !b.Kids[3].IsTrue() {
		parts = []*core.Term{b.Kids[1], b.Kids[2]}
	}
	for _, p := range parts {
		if !isApp(p, "<=", 2) {
			return nil, nil, nil, false
		}
		r, c, top := p.Kids[1], p.Kids[2], true
		if c.Kind != core.KInt {
			r, c, top = c, r, false
		}
		// a product's component, t(k)(j): t's, read flat
		if r.Kind == core.KApp && len(r.Kids) == 2 && r.Kids[1].Kind == core.KInt && r.Kids[0].Kind == core.KApp && len(r.Kids[0].Kids) == 2 {
			r = r.Kids[0]
		}
		if c.Kind != core.KInt || r.Kind != core.KApp || len(r.Kids) != 2 || r.Kids[1].Kind == core.KFn ||
			mentionsName(r.Kids[0], bound) || a != nil && !a.Equal(r.Kids[0]) {
			return nil, nil, nil, false
		}
		a = r.Kids[0]
		if v := big.NewInt(c.Int); top {
			hi = v
		} else {
			lo = v
		}
	}
	return a, lo, hi, a != nil && a.Kind != core.KInt
}

// ValuesName is a map's values as a table, vals(m) = m ∘ keys(m), in a claim only.
const ValuesName = "#values"

// ValuesOf is the map whose values t is, and whether it is any's.
func ValuesOf(t *core.Term) (*core.Term, bool) {
	if t != nil && t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == ValuesName {
		return t.Kids[1], true
	}
	return t, false
}

// PlantLentElementsUnowed owes nothing of a lent buffer's elements at a call, and
// PlantMapValuesUnowed nothing of a map's values: each is then assumed of a table that
// has others, and a read past a table's end compiles (TestAParametersSetIsOwedAtTheCall).
var PlantLentElementsUnowed, PlantMapValuesUnowed bool

// PlantElementClaimUnowed owes no element claim at a call, as before:
// TestATablesSetIsOwedAtACall must see `g(array { 3, 10 })` accepted.
var PlantElementClaimUnowed bool

// ElementsOf reads back an element claim (core.ElementsOf).
func ElementsOf(cond *core.Term) (a *core.Term, lo, hi *big.Int, ok bool) {
	return core.ElementsOf(cond)
}

// rangeText is a range's end as J writes it, nothing for an open end.
func rangeText(v *big.Int) string {
	if v == nil {
		return ""
	}
	return v.String()
}

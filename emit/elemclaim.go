package emit

import (
	"math/big"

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
	lo, hi, ok := core.RangeEnds(core.ArrayElem(ty))
	if !ok {
		return nil
	}
	return elementsIn(a, lo, hi)
}

// PlantElementClaimUnowed owes no element claim at a call, as before:
// TestATablesSetIsOwedAtACall must see `g(array { 3, 10 })` accepted.
var PlantElementClaimUnowed bool

// ElementsOf reads back an element claim, the formula elementsIn writes:
// (#forall (.. 0 (- (len a) 1)) (fn (k) φ)), φ lo <= a(k), a(k) <= hi, or both
// conjoined, giving a and the ends, nil where unbounded.
func ElementsOf(cond *core.Term) (a *core.Term, lo, hi *big.Int, ok bool) {
	if cond == nil || cond.Kind != core.KApp || len(cond.Kids) != 3 || cond.Kids[0].Kind != core.KName ||
		cond.Kids[0].Name != core.ForallName || cond.Kids[2].Kind != core.KFn || len(cond.Kids[2].Params) != 1 {
		return nil, nil, nil, false
	}
	set := cond.Kids[1]
	if set.Kind != core.KApp || len(set.Kids) != 3 || set.Kids[0].Kind != core.KName || set.Kids[0].Name != ".." ||
		set.Kids[1].Kind != core.KInt || set.Kids[1].Int != 0 {
		return nil, nil, nil, false
	}
	top := set.Kids[2]
	if top.Kind != core.KApp || len(top.Kids) != 3 || top.Kids[0].Kind != core.KName || top.Kids[0].Name != "-" ||
		top.Kids[2].Kind != core.KInt || top.Kids[2].Int != 1 {
		return nil, nil, nil, false
	}
	ln := top.Kids[1]
	if ln.Kind != core.KApp || len(ln.Kids) != 2 || ln.Kids[0].Kind != core.KName || ln.Kids[0].Name != "len" {
		return nil, nil, nil, false
	}
	a = ln.Kids[1]
	// THE BODY CLOSED, its read (a′ k) with k the binder's own index, #0.0,
	// and a′ the set's table under one more binder: a residual is locally
	// nameless, so the same table is #0.0 outside the λ and #1.0 inside it.
	// Compared exactly, since a program's own `where` of this shape may read
	// another table under a's range.
	body := cond.Kids[2].Closed()
	under := core.Shift(a, 0, 1)
	isRead := func(t *core.Term) bool {
		return t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Equal(under) &&
			t.Kids[1].Kind == core.KBound && t.Kids[1].Depth == 0 && t.Kids[1].Index == 0
	}
	var parts []*core.Term
	if c, d, isConj := erasedAnd(body); isConj {
		parts = []*core.Term{c, d}
	} else {
		parts = []*core.Term{body}
	}
	for _, p := range parts {
		if p.Kind != core.KApp || len(p.Kids) != 3 || p.Kids[0].Kind != core.KName || p.Kids[0].Name != "<=" {
			return nil, nil, nil, false
		}
		switch {
		case p.Kids[1].Kind == core.KInt && isRead(p.Kids[2]) && lo == nil:
			lo = big.NewInt(p.Kids[1].Int)
		case isRead(p.Kids[1]) && p.Kids[2].Kind == core.KInt && hi == nil:
			hi = big.NewInt(p.Kids[2].Int)
		default:
			return nil, nil, nil, false
		}
	}
	return a, lo, hi, lo != nil || hi != nil
}

// rangeText is a range's end as J writes it, nothing for an open end.
func rangeText(v *big.Int) string {
	if v == nil {
		return ""
	}
	return v.String()
}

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

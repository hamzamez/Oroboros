package emit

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

// PlantElementClaimUnowed owes no element claim at a call, as before:
// TestATablesSetIsOwedAtACall must see `g(array { 3, 10 })` accepted.
var PlantElementClaimUnowed bool

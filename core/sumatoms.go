package core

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

// SHANNON'S EXPANSION, ON A STABLE TEST. In if c {A} else {B}, c is true in A and
// false in B, for a c whose value is the same wherever it is read (stableTest, its
// names immutable). The laws above put a sum's test at each reader, so a reader
// under an arm that has decided it is left with a dead branch, its payload the
// placeholder of an unselected slot: Go printed nil.IsAbs() there, which nothing
// runs and Go does not compile. A conjunction true makes each conjunct true, a
// disjunction false each disjunct false.

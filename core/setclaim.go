package core

import ()

// A CLAIM ACTS ON ITS SET'S COMPONENTS. x ∈ S is the partial identity id_S, defined on S, and a set made of sets is a functor
// of them, whose claim is the functor's action on theirs:
//
//	id_{S₁ × … × Sₙ}  = id_{S₁} × … × id_{Sₙ}             a tuple's, its components'
//	id_{Π l ∈ L : S_l} = Π id_{S_l}                        a record's, its fields' (record.go)
//	id_{F(S)}          = F(id_S)                           a variant's, the payload's where its tag selects it
//	id_{S → T}(f)      = id_T ∘ f ∘ id_S                   an arrow's, its argument's at each application
//
// and at a range it is the mark the logic decides. A table's and a map's is a formula (ADR 0170, 0197), since no application
// of an identity to each element is the program's. So a structured set needs no rule of its own: the mark is moved to its
// components where the value is taken apart, which every product is.

// PlantStructuredClaimUnowed owes nothing of a tuple's or a variant's set, as before: f('some(1000)) at f(o ∈ Option(0..9))
// compiles (TestAClaimActsOnItsSetsComponents).
var PlantStructuredClaimUnowed bool

// BinderClaim labels a binder's claim of a table's or a map's set, with the binder's name.
const BinderClaim = "the claim "

// PlantBinderTableUnowed leaves a binder's claim of a table's set to the type checker, which reads its sort: x ∈ Array(0..9) over
// a table of 1000 compiles (TestAClaimActsOnItsSetsComponents).
var PlantBinderTableUnowed bool

// claimsElements is whether ty is a table's or a map's set whose elements are a range.
func claimsElements(ty string) bool {
	elem := ArrayElem(ty)
	if _, v, ok := MapTypes(ty); ok {
		elem = v
	}
	_, _, ok := IntRangeBig(elem)
	return ok
}

// PlantPayloadElementsUnowed owes nothing of the elements of a table a tuple, a record or a variant holds, as before: f of Option(Array(0..9))
// given others answers them (TestATableOfProductsOwesItsElements).
var PlantPayloadElementsUnowed bool

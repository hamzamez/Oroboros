package core

import ()

// A CONDITIONAL THAT WRITES m STATE BINDERS IS A φ OF m NAMES. S translates `if c { a } else { b }`, a statement, to
// (x₁ … xₘ) := if c then π(S⟦a⟧) else π(S⟦b⟧), π the selection of what either arm writes: SSA's φ (Appel 1998), which
// for m = 1 is a `let`. At m ≥ 2 it is a tuple pattern over a conditional, and case-of-case would push what follows
// into each arm, which n statements copy 2ⁿ times. The mark says it is a φ: ((#phi V) (fn (x̄) K)).
//
// Its meaning is (V (fn (x̄) K)), which the reducer reads where V is no conditional (a known condition's arm), or where a
// component is a sum's value or a function, so that K reduces against it: there the copy is the gain. Where every
// component is data K reduces against nothing, and V is a join point (Maurer, Downen, Ariola and Peyton Jones 2017),
// K its continuation, in the text once. A record's or a tuple's component is its components (associativity of ×), and the
// unit's is none (1 × A ≅ A).
const PhiName = "#phi"

// PlantPhiPushed reads the mark as nothing: the copies are back (TestAStatementThatWritesIsAJoin).
var PlantPhiPushed bool

// column is one component of a product: a record's labels, a tuple's size, or -1 for a scalar.
type column struct {
	labels string
	size   int
}

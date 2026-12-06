package emit

// THE ARRAY PROPERTY FRAGMENT (ADR 0145 stage 3; logic-research §4.2): a
// universal over a table's indices in Γ, `∀ i ∈ 0..n-1 : a[i] <= a[i]`'s kind,
// decided by instantiation over the sequent's index set.
//
// A SEQUENT IS PREPARED ON THE PROGRAM'S OWN TERMS, where a read is still a
// read and a quantifier's binder still a λ, before anything is a formula of
// integers:
//   - the goal's polarity first: a premise P ⇒ Q moves into Γ; a ∀ of the goal
//     is a fresh name with its set's bounds in Γ (Theorem S); a conjunction is
//     one sequent per conjunct;
//   - a ∀ in Γ is a SCHEMA, instantiated at every term of the INDEX SET I: the
//     index of every read a[e] in the sequent, every bound of a quantifier's
//     set, and 0 (Bradley, Manna and Sipma, "What's decidable about arrays?",
//     VMCAI 2006, Theorem 1: for a formula in the fragment, its instances over
//     I are equisatisfiable with it). A schema of k variables gives |I|ᵏ
//     instances, each ground;
//   - a READ IS A FUNCTION'S APPLICATION, so for two reads of one table,
//     e₁ = e₂ ⇒ a[e₁] = a[e₂] joins Γ: Ackermann's reduction (1954) of
//     equality with uninterpreted functions, quadratic in the reads;
//   - a literal table read at an unknown index is the choice among its
//     elements, its graph (finding 101's derivation), so a sorted literal is
//     sorted by the case split.
// What is left is ground, read by the translation (formula.go) with each read
// an unknown, and decided by presburger.Valid.

import (
	"oroboros/core"
)

type prepare struct {
	r *refiner
	n int
}

// PlantSkolemShared names every Skolem constant alike: two ∃s in Γ then share
// a witness, and ∃ i : b[i] = 0 ∧ d[i] = 0 follows from one for each table
// (TestAnExistentialIsDecidedByAWitness).
var PlantSkolemShared bool

// schema is a ∀ assumed in Γ: its binders' sets and its body, opened at terms.
type schema struct {
	sets []*core.Term
	body func(ts []*core.Term) *core.Term
}

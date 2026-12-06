package emit

import (
	"oroboros/core"
)

// FACTS ABOUT A TABLE'S CONTENTS — F-D₁, spec/theories.md §7.11, array-facts.md.
//
// An F-D₁ fact about a table t is `∀s. 0 ≤ s < len t → φ(t[s], x̄)`, with φ a
// conjunction of linear inequalities over the element and frame terms. It is
// represented as φ itself, a term over the placeholder `#e` standing for the
// element, and kept in facts.content under the table's name.
//
// CONSUMING ONE IS INSTANTIATION (Theorem D): at a read `(t i)` whose domain
// obligation is PROVEN, φ[#e := (t i)] holds. A read whose bound is only
// propagated gives nothing — an undefined read has no value to state a fact of.
//
// ESTABLISHING ONE IS INDUCTION ON A LINEAR BUFFER'S STORE CHAIN (Theorems S and
// S′). ADR 0018 makes every write a `set` on the buffer's current version, so a
// table is the zero fill acted on by a word of stores, and a property the zero
// fill satisfies and every store preserves holds of every slot: the invariant of a
// monoid action. The one judgement below decides it structurally:
//
//	holds(t, F, C) — which φ ∈ C hold of every slot of the table-valued term t
//
// and a loop threading buffers runs Houdini over candidate φ exactly as
// loopInvariants does over scalar templates.

// elemVar is the placeholder an F-D₁ fact uses for the element.
const elemVar = "#e"

// RECORD FACTS (refinements.md §5e). A table read at stride k is a table of
// records, Π_{s < k·n} V ≅ Π_{j < n} Vᵏ (component.go), and a record fact is
//
//	∀j. 0 ≤ j < n → φ(t[k·j], t[k·j + 1], …, t[k·j + k − 1], x̄)
//
// one universal over the records, φ linear over a record's components jointly
// and frame terms: Bradley, Manna and Sipma's array property fragment over the
// curried table, at a plain index. It is written `(#rec k φ)`, the components
// `#e0 … #e(k−1)`. Smashing one cell per component holds no relation between
// components; freq's spans need one, beg ≤ end.

// structCall is a host call a struct's reference was lent to: the primitive,
// the parameter the reference is, and the name its result is bound to.
type structCall struct {
	prim   Prim
	param  int
	result string
	args   []*core.Term
	// leaves are the names the program's reads of the struct after the call are
	// bound to, by path: a promise over several is assumed at the last of them
	leaves map[string]string
}

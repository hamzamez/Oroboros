package emit

import (
	"math/big"

	"oroboros/core"
)

// A DEFINITION'S CONTRACT IS CHECKED AT ITS CALLS (ADR 0028, refinements.md §6b).
//
// Reduction inlines every non-exported call, so a declared parameter range or a
// `where` has no call site left once anything is analysed. The reducer marks
// them instead (core.Env.Requires, core.Env.Wheres):
//
//	(#req  "def" "param" "type" a)    a range, on the argument; its value is a
//	(#reqw "def" cond body)           a `where`, on the call's result; its value is body
//
// DischargeRequires decides every mark immediately after reduction and returns
// the residual with the marks erased — the term reduction gives without them —
// so nothing downstream ever sees one. The order is literal (decided by the
// reducer as it reduces), then the interval analysis, then the refinement layer
// with every fact in scope; an obligation none of them proves is refused.

type requireFail struct {
	def, param, ty, arg, got, known string
	literal                         bool
	// why is a conjunct a string homomorphism decides false on its literal
	// (ADR 0091, 0163), said instead of "does not follow"; may, that the
	// literal is only one of the values the argument may take
	why string
	may bool
	// raw is the definition whose contract the mark is, as the program names
	// it, and cond the obligation as a term: what a kept definition's lifting
	// reads (ADR 0113, Theorem 4), and what names the definition P4 inlines.
	raw  string
	cond *core.Term
}

// conjTerm is a conjunction in the reader's erased spelling, `(if a b false)`,
// which every consumer of a `where` already reads (booleans.md).
func conjTerm(a, b *core.Term) *core.Term {
	if a == nil {
		return b
	}
	return core.App(core.Name("if"), a, b, core.Bool(false))
}

// ---------------------------------------------------------------- the set a range denotes

// rangeSet is the set a declared range denotes on a target: exact within the
// word, and ABOVE the word its least member of H, the sets a sign and a bit
// length decide (ADR 0029): [0, 2^bits) for a range with no negative value,
// (−2^bits, 2^bits) for one with, bits the bit length of max(|lo|, |hi|).
type rangeSet struct {
	lo, hi *big.Int // exact; nil when bitwise
	bits   int      // above the word: |x| < 2^bits
	signed bool     // above the word: negative values admitted
}

// span is an interval of ℤ̄ with exact ends: a nil end is infinite, and bot is
// the empty interval (no value reaches the point).
type span struct {
	lo, hi *big.Int
	bot    bool
}

// ---------------------------------------------------------------- the refinement layer's half

// conjunction is (a, b) when cond is a ∧ b, `(if a b false)`.
func conjunction(cond *core.Term) (*core.Term, *core.Term, bool) {
	if cond.Kind == core.KApp && len(cond.Kids) == 4 && cond.Kids[0].Kind == core.KName && cond.Kids[0].Name == "if" &&
		cond.Kids[3].Kind == core.KBool && !cond.Kids[3].IsTrue() {
		return cond.Kids[1], cond.Kids[2], true
	}
	return nil, nil, false
}

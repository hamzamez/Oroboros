package emit

import "github.com/hamzamez/oroboros/core"

// conjTerm is a conjunction in the reader's erased spelling, `(if a b false)`, which every consumer of a `where` or an `ensure` reads (booleans.md).
func conjTerm(a, b *core.Term) *core.Term {
	if a == nil {
		return b
	}
	return core.App(core.Name("if"), a, b, core.Bool(false))
}

// conjunction is (a, b) when cond is a ∧ b, `(if a b false)`.
func conjunction(cond *core.Term) (*core.Term, *core.Term, bool) {
	if cond.Kind == core.KApp && len(cond.Kids) == 4 && cond.Kids[0].Kind == core.KName && cond.Kids[0].Name == "if" &&
		cond.Kids[3].Kind == core.KBool && !cond.Kids[3].IsTrue() {
		return cond.Kids[1], cond.Kids[2], true
	}
	return nil, nil, false
}

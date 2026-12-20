package emit

import (
	"github.com/hamzamez/Oroboros/core"
)

// THE CONNECTIVES AS D LEAVES THEM. J's `&&` and `||` are D's `if` (ADR 0017,
// 0160), so a formula a declaration states reaches the loader as
// `(if a b false)` and `(if a true b)`; these read them back. Target-free on
// purpose: the reader writes the language's own `if`, whatever the target.

// erasedAnd reads a conjunction, `(if p q false)`. `(if p false true)`, `not`,
// is no conjunction, its third argument being `true`.
func erasedAnd(t *core.Term) (*core.Term, *core.Term, bool) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName {
		return nil, nil, false
	}
	if !isOp(t.Op().Name, "if") {
		return nil, nil, false
	}
	a := t.Args()
	if len(a) != 3 || a[2].Kind != core.KBool || a[2].IsTrue() {
		return nil, nil, false
	}
	return a[0], a[1], true
}

// erasedOr reads a disjunction, `(if a true b)`.
func erasedOr(t *core.Term) (*core.Term, *core.Term, bool) {
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName || !isOp(t.Op().Name, "if") {
		return nil, nil, false
	}
	a := t.Args()
	if len(a) != 3 || a[1].Kind != core.KBool || !a[1].IsTrue() {
		return nil, nil, false
	}
	return a[0], a[2], true
}

// conjuncts are a formula's conjuncts, `a && b` being D's (if a b false).
func conjuncts(t *core.Term) []*core.Term {
	if a, b, ok := conjunction(t); ok {
		return append(conjuncts(a), conjuncts(b)...)
	}
	return []*core.Term{t}
}

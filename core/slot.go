package core

import (
	"fmt"
)

// A CELL A CALLBACK CAPTURES IS ITS SLOT (ADR 0133 items 4–6, callbacks.md
// §7). The window procedure's state is a cell of the scope that installs it,
// captured by the λ at the class's field. The host calls the λ from inside its
// own calls, re-entrantly, so the state must be what the last activation left
// at every host call in the scope, inside the λ as outside it: Theorem T's
// lending, which is, observably, C's one global read and written in place
// (callbacks-research §3.3). So the cell's storage is that global: a static
// slot, one per captured cell, every read of the cell a load of it and every
// write a store, in program order. No host call need be classified (1.3, option
// 3): any host call may run the λ, and the next read sees what it wrote.
//
// The loader rewrites, before the state translation, so nothing below it sees
// such a cell:
//
//	(#cell e (fn (x) b))   ↦ ((fn (#_) b′) (#sset N e))
//	(set x v)              ↦ (#sset N v)          x read, x.l read: (#sget N), its projection
//	x at a cell parameter  ↦ (#sref N)
//
// and in a definition with a cell parameter p, `fn step(s ∈ S inout, …)` (1.4b):
//
//	p read                 ↦ (#deref p)           (set p v) ↦ (#setref p v)
//
// which β meets with p := (#sref N): (#deref (#sref N)) is (#sget N), and
// (#setref (#sref N) v) is (#sset N v). The reducer expands (#sget N) into the
// record of its leaves' loads and (#sset N v) into each leaf's store, its
// value claimed in the leaf's set (ADR 0048's claim, as a scalar cell's is at a
// host's cell). The slot's set is the cell parameter's set S, so a read is
// known in S and a write is proven in S.

// The slot forms' heads, and CbFnName, a λ at a callback's field marked as
// one: the host applies it, never the program, so it is a value however
// impure its body (pureTerm), substituted where its binder is used once.
const (
	CbFnName   = "#cbfn"
	SGetName   = "#sget"
	SSetName   = "#sset"
	SRefName   = "#sref"
	DerefPName = "#deref-p"
	SetRefName = "#setref"
)

// SlotLeafName is the primitive reading (get) or writing (set) leaf k of slot
// n, `n~k~get` and `n~k~set`.
func SlotLeafName(n string, k int, op string) string { return fmt.Sprintf("%s~%d~%s", n, k, op) }

// PlantCellLentTwice lets one cell be lent to one call twice: the call then
// has two copies of it, and all but the last write back is lost
// (TestACellIsLentToACallOnce).
var PlantCellLentTwice bool

// PlantCellLentOverLambda lets a λ use a cell the same call is lent (M3's second
// half off): the two writes are to two copies, and one is lost
// (TestAModeIsKept).
var PlantCellLentOverLambda bool

// PlantModedValue lets a definition with a mode be bound or handed on (M1 off),
// and PlantCellTakesValue and PlantLentTakesValue let a cell or a lent parameter
// take a value (M2 off): the write is lost (TestAModeIsKept).
var PlantModedValue, PlantCellTakesValue, PlantLentTakesValue bool

// ValueVariantSuffix names a definition's value variant, `f~cellv`.
const ValueVariantSuffix = "~cellv"

// isCbFn says t is a λ marked as a callback's, (#cbfn λ).
func isCbFn(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == CbFnName && t.Kids[1].Kind == KFn
}

func isSRef(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == SRefName && t.Kids[1].Kind == KStr
}

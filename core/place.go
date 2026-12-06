package core

import (
	"fmt"
)

// A BUFFER IN PROGRAM ORDER (ADR 0052, spec/local.md §2.1).
//
// A buffer is a state binder whose value is a table: a cell written element by
// element, Ref(Seq(A)) with point update. Its meaning is §3's state-passing
// translation S, whose image is the single-threaded programs (Schmidt 1985),
// which are today's threaded ones. D writes each new form by its equation, so
// S meets only cell writes, `(set b (set b i v))` being b := set(b, i, v), and
// the one new clause, the BORROW: a call that lends a buffer at a linear
// parameter, whose callee hands it back first, then its result, a unit result
// dropped (B × 1 ≅ B):
//
//	S⟦f(…, b, …)⟧ = let (b', r̄) = f(…, b, …) in (r̄, σ[b ↦ b'])
//
// RULES R0–R4 are Reynolds' syntactic control of interference (1978) and the
// freshness of a buffer's value; checkPlace decides them on each place's scope,
// so that S's image is single-threaded by construction.

// BorrowDecl is what a callee says about the buffers it borrows: the indices of
// its linear parameters, and how many components its result has after the
// buffers it hands back (0 for a unit result).
type BorrowDecl struct {
	Params  []int
	Results int
}

// BorrowDeclTerm is the form a target hands the loader, (borrows RESULTS i…).
func BorrowDeclTerm(d BorrowDecl) *Term {
	kids := []*Term{Name("borrows"), Int(int64(d.Results))}
	for _, i := range d.Params {
		kids = append(kids, Int(int64(i)))
	}
	return &Term{Kind: KApp, Kids: kids}
}

func readBorrowDecl(t *Term) (BorrowDecl, error) {
	if t == nil || t.Kind != KApp || len(t.Kids) < 3 {
		return BorrowDecl{}, fmt.Errorf("a borrows form is (borrows RESULTS i…), got %s", t)
	}
	var ints []int
	for _, k := range t.Kids[1:] {
		if k.Kind != KInt {
			return BorrowDecl{}, fmt.Errorf("a borrows form is (borrows RESULTS i…), got %s", t)
		}
		ints = append(ints, int(k.Int))
	}
	return BorrowDecl{Results: ints[0], Params: ints[1:]}, nil
}

// At reports whether argument i of a call is a borrowed parameter.
func (d BorrowDecl) At(i int) bool { return d.at(i) }

func (d BorrowDecl) at(i int) bool {
	for _, p := range d.Params {
		if p == i {
			return true
		}
	}
	return false
}

// NotEmpty is `s != ""`, λ(s): s is no product of no generators (ADR 0163).
func NotEmpty(s *Term) *Term {
	return App(Name("if"), App(Name("="), s, Str("")), Bool(false), Bool(true))
}

// PlantR2Off lets one buffer be handed to one call twice, R2's hole: the
// premise of `noalias` on a lent buffer (ir/llvm.tableAttr), which
// TestALentBufferIsNoalias must see LLVM read once R2 is gone.
var PlantR2Off bool

// PlantIgnoreNoUnit reads `ignore(e)` as a value that may be any: a conditional whose arm ends in one is no φ, and what
// follows it is copied (TestAStatementThatWritesIsAJoin).
var PlantIgnoreNoUnit bool

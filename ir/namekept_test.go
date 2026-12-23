package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/presburger"
)

// WHAT A PROVER KEEPS OF THE FORMULAS IT HAS SEEN HAS A BOUND (NamesKept; proofmem-2026-12-19): its tables are keyed by the formula, so each entry holds its formula live, and a
// proof makes millions. What is kept is computed again where it is gone, so the answer is the same. Planted: no bound.
func TestWhatAProofKeepsHasABound(t *testing.T) {
	planted.Beside(t)
	kept := func() (syms, names int) {
		x := &prover{}
		for i := int64(0); i < int64(3*(1<<14)); i++ {
			f := presburger.And(presburger.Ge(presburger.Var("a").Add(presburger.Const(i), 1)), presburger.Prop("p"))
			if vs, ns := x.symbols(f), x.named(f); len(vs) != 2 || vs[1] != "a" || len(ns) != 1 || ns[0] != "p" {
				t.Fatalf("formula %d: %v and %v", i, vs, ns)
			}
			if vs := x.symbols(f); len(vs) != 2 {
				t.Fatalf("and asked again: %v", vs)
			}
		}
		return len(x.syms1), len(x.names1)
	}
	if s, n := kept(); s > NamesKept || n > NamesKept {
		t.Errorf("%d and %d are kept, past the bound %d", s, n, NamesKept)
	}
	if !planted.Due(t) {
		return
	}
	was := NamesKept
	NamesKept = 0
	defer func() { NamesKept = was }()
	if s, n := kept(); s <= was || n <= was {
		t.Errorf("with no bound %d and %d are kept: the test cannot see one", s, n)
	}
}

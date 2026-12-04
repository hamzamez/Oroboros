package presburger

import (
	"fmt"
	"testing"
)

// A CONTEXT'S MEMO IS BOUNDED (MemoBound): conversion is a function of its formula, so the memo starts afresh past its bound and no
// answer changes; keyed by a formula's identity, with every query making its formulas afresh, it kept every formula a prover ever
// converted alive (280 MB of the evaluator's JSON tree). Fifty formulas decided in one context under a bound of 8 leave at most 8,
// each answer the same as a fresh context's; with no bound, all fifty are kept.
func TestAContextsMemoIsBounded(t *testing.T) {
	decide := func(bound int) (int, []Result) {
		saved := MemoBound
		MemoBound = bound
		defer func() { MemoBound = saved }()
		c := NewContext()
		var rs []Result
		for i := 0; i < 50; i++ {
			x := Var(fmt.Sprintf("x%d", i))
			// x ≥ i and x ≤ i − (i mod 2): unsatisfiable for odd i, satisfiable for even
			f := []*Formula{Ge(x.Add(Const(int64(i)), -1)), Ge(Const(int64(i - i%2)).Add(x, -1))}
			rs = append(rs, c.Quick(f))
		}
		return len(c.memo), rs
	}
	n, bounded := decide(8)
	if n > 8 {
		t.Errorf("the memo holds %d formulas under a bound of 8", n)
	}
	all, free := decide(0)
	if all <= 8 {
		t.Errorf("with no bound the memo holds %d formulas, so this test cannot see the bound", all)
	}
	for i := range bounded {
		if bounded[i] != free[i] {
			t.Errorf("formula %d: %v bounded, %v not: the bound changed an answer", i, bounded[i], free[i])
		}
	}
}

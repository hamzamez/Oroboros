package ir

import "testing"

// THE SEARCH IS THE CLAIM'S SLICE (sliced): Houdini infers the invariants of the loops an open claim's backward slice reaches,
// since a hypothesis over variables none of the sequent's, and satisfiable, changes no verdict. Two sibling loops, a claim on the
// second's result: the second is searched, the first not. PlantEveryLoopSearched searches both.
func TestTheSearchIsTheClaimsSlice(t *testing.T) {
	const text = `(ir 1
  (target go)
  (stage A)
  (ops const add lt loop yield break continue branch)
  (func f (params (%0 int)) (results int)
    (region
      (val (%1 int) (const 0))
      (val (%2 int)
        (loop (init %1)
          (region
            (params (%3 int))
            (val (%4 bool) (lt %3 %0))
            (branch %4
              (region
                (val (%5 int) (const 1))
                (val (%6 int) (add %3 %5))
                (continue %6))
              (region
                (break %3))))))
      (val (%7 int)
        (loop (init %1)
          (region
            (params (%8 int))
            (val (%9 bool) (lt %8 %0))
            (branch %9
              (region
                (val (%10 int) (const 1))
                (val (%11 int) (add %8 %10))
                (continue %11))
              (region
                (break %8))))))
      (yield %7))))
`
	p, err := Read(text)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	first, second := &f.Body.Stmts[1], &f.Body.Stmts[2]
	claim := &Stmt{Op: ORequire, Args: []V{second.Res[0]}}
	need := (&prover{f: f}).sliced([]*Stmt{claim})
	if !need[second] || need[first] {
		t.Errorf("the slice of a claim on the second loop's result searches the second %v and the first %v; want the second alone", need[second], need[first])
	}
	PlantEveryLoopSearched = true
	all := (&prover{f: f}).sliced([]*Stmt{claim})
	PlantEveryLoopSearched = false
	if all != nil {
		t.Error("PlantEveryLoopSearched: the search is the slice still, so this test cannot see it")
	}
}

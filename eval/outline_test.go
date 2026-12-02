package eval_test

import (
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
)

// called is the program functions an entry point calls whose names begin with a definition's.
func called(us []eval.Unit, def string) map[string]bool {
	out := map[string]bool{}
	for _, u := range us {
		u.Func.Walk(func(r *ir.Region) {
			for _, s := range r.Stmts {
				if s.Op == ir.OCall && strings.HasPrefix(s.Name, def+"~") {
					out[s.Name] = true
				}
			}
		})
	}
	return out
}

// Two calls of one definition at two constants are one function (anti-unification), and the planted fault that makes a function of
// every block makes two.
func TestOneShapeIsOneFunction(t *testing.T) {
	us, err := compileWith("windows", "testdata/blocks.oro", "", "a", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fs := called(us, "widen"); len(fs) != 1 {
		t.Fatalf("widen is %d functions: %v", len(fs), fs)
	}
	ir.PlantNoBlockShare = true
	defer func() { ir.PlantNoBlockShare = false }()
	us, err = compileWith("windows", "testdata/blocks.oro", "", "a", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fs := called(us, "widen"); len(fs) != 2 {
		t.Fatalf("under the planted fault widen is %d functions: %v", len(fs), fs)
	}
}

// A program the generalized code is refused and the specialized one is not compiles (the size dial never changes a verdict): the
// ledger's num.decimal(x, 2), whose places fix a number's grid. The planted fault keeps the refusal.
func TestTheSizeDialKeepsTheVerdict(t *testing.T) {
	if _, err := compileWith("windows", "../examples/num/ledger.oro", "", "a", false, nil); err != nil {
		t.Fatal(err)
	}
	eval.PlantGeneralVerdict = true
	defer func() { eval.PlantGeneralVerdict = false }()
	_, err := compileWith("windows", "../examples/num/ledger.oro", "", "a", false, nil)
	if err == nil || !strings.Contains(err.Error(), "a number of N in a table, a map or a cell") {
		t.Fatalf("under the planted fault: %v", err)
	}
}

package ir

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A PARAMETER'S ONE END IS ASSUMED (ir/assumed.go): `n ∈ Nat` has no other, and was told to no one in a realization's body (lengths-2026-12-14).
func TestAParametersOneEndIsAssumed(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	at := func() (int, iv) {
		f := &Func{Name: "f", Params: []V{0}, Types: []string{"int 0 +inf"}, Results: []string{"int"}, Body: &Region{T: TYield, Args: []V{0}}}
		n := AssumeParams(tg, f)
		f.Types[0] = "int" // as at a site, where an argument stands for it
		return n, analyse(tg, f)[0].v
	}
	if n, x := at(); n != 1 || x.nlo || x.lo != ei(0) {
		t.Errorf("a natural's end is stated of %d parameters, and it is %s", n, show(x))
	}
	PlantOpenSetUnassumed = true
	n, x := at()
	PlantOpenSetUnassumed = false
	if n != 0 || !x.nlo && x.lo.sign() >= 0 {
		t.Errorf("with a set of one end stated to no one, %d are, and it is %s", n, show(x))
	}
}

// AN ASSUMPTION WEIGHS NOTHING (ir/outline.go, size): it prints nothing, nor does what is computed for it alone; a constant that code reads too is code.
func TestAnAssumptionWeighsNothing(t *testing.T) {
	p, err := Read(`(ir 1 (target go) (stage A) (ops const add ge assume yield)
  (func f (params (%0 int)) (results int)
    (region (val (%1 int) (const 0)) (val (%2 bool) (ge %0 %1)) (do (assume %2)) (val (%3 int) (const 7)) (val (%4 bool) (ge %0 %3)) (do (assume %4)) (val (%5 int) (add %0 %3)) (yield %5))))`)
	if err != nil {
		t.Fatal(err)
	}
	ss := p.Funcs[0].Body.Stmts
	if n := size(ss); n != 2 {
		t.Errorf("a constant and a sum weigh %d", n)
	}
	PlantAssumptionWeighs = true
	n := size(ss)
	PlantAssumptionWeighs = false
	if n != len(ss) {
		t.Errorf("with an assumption counted, %d of %d", n, len(ss))
	}
}

// A TABLE'S LENGTH IS SAID WHERE WAYS MEET (ir/long.go), and only of one whose length is read.
func TestATablesLengthIsSaidWhereWaysMeet(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	text := func() string {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const len new if yield)
  (func f (params (%0 bool)) (results int)
    (region (val (%1 int) (const 3)) (val (%2 int) (const 5))
      (val (%3 (buffer int)) (new %1)) (val (%4 (buffer int)) (new %2))
      (val (%5 (buffer int)) (if %0 (region (yield %3)) (region (yield %4))))
      (val (%6 (buffer int)) (if %0 (region (yield %4)) (region (yield %3))))
      (val (%7 int) (len %5)) (yield %7))))`)
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		f.sayLengths(tg, analyse(tg, f))
		return Print(p)
	}
	if s := text(); !strings.Contains(s, "(long (%5 3 5))") {
		t.Errorf("the one whose length is read is of 3 or of 5:\n%s", s)
	}
	PlantLengthUnsaid = true
	s := text()
	PlantLengthUnsaid = false
	if strings.Contains(s, "(long") {
		t.Errorf("with no length said:\n%s", s)
	}
}

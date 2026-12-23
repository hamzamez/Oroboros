package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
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

// A TABLE'S LENGTH IS SAID WHERE THE READING IS CUT (ir/long.go), of a loop's variables here: a choice's result is as long as its ways are.
func TestATablesLengthIsSaidWhereTheReadingIsCut(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	text := func() string {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const len new if loop yield break continue branch)
  (func f (params (%0 bool)) (results int)
    (region (val (%1 int) (const 3)) (val (%2 int) (const 5))
      (val (%3 (buffer int)) (new %1)) (val (%4 (buffer int)) (new %2))
      (val (%5 (buffer int)) (if %0 (region (yield %3)) (region (yield %4))))
      (val (%6 (buffer int)) (if %0 (region (yield %4)) (region (yield %3))))
      (val (%7 (buffer int)) (loop (init %5 %6) (region (params (%8 (buffer int)) (%9 (buffer int))) (val (%10 int) (len %8)) (branch %0 (region (break %8)) (region (continue %3 %4))))))
      (val (%11 int) (len %7)) (yield %11))))`)
		if err != nil {
			t.Fatal(err)
		}
		f := p.Funcs[0]
		f.knowLengths(tg, analyse(tg, f))
		return Print(p)
	}
	if s := text(); !strings.Contains(s, "(long (%8 3 5) (%9 3 5))") {
		t.Errorf("the one whose length is read is of 3 or of 5:\n%s", s)
	}
	PlantLengthUnsaid = true
	s := text()
	PlantLengthUnsaid = false
	if strings.Contains(s, "(long") {
		t.Errorf("with no length said:\n%s", s)
	}
}

// A TABLE OF CONSTANTS HOLDS THEM WHERE NO RUN COMES (ir/final.go): a fact there is of nothing, and said of it, the text had a table of 44 and 93 hold 0.
func TestATableOfConstantsHoldsThemWhereNoRunComes(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	holds := func() string {
		p, err := Read(`(ir 1 (target go) (stage A) (ops const gt global index if yield)
  (func f (params (%0 (int 0 9))) (results int)
    (region (val (%1 int) (const 20)) (val (%2 bool) (gt %0 %1))
      (val (%3 int) (if %2 (region (val (%4 (array int)) (global t (array 44 93))) (val (%5 int) (const 0)) (val (%6 int) (index %4 %5)) (yield %6)) (region (yield %0))))
      (yield %3))))`)
		if err != nil {
			t.Fatal(err)
		}
		if err := finalTypes(tg, p.Funcs[0]); err != nil {
			t.Fatal(err)
		}
		return p.Funcs[0].Types[4]
	}
	if s := holds(); s != "array int 44 93" {
		t.Errorf("a table of 44 and 93 is %s", s)
	}
	PlantDeadTableHoldsNothing = true
	s := holds()
	PlantDeadTableHoldsNothing = false
	if s != "array int 0 0" {
		t.Errorf("with its fact taken for it, it is %s", s)
	}
}

// TWO BLOCKS MADE ONE FUNCTION are of tables as long as either's (ir/outline.go), and where one's is not known, nothing is said.
func TestOneFunctionOfTwoBlocksIsOfEithersLengths(t *testing.T) {
	t.Parallel()
	f := &Func{Long: map[V][2]int64{0: {3, 5}, 1: {2, 2}}}
	f.joinLengths(&Func{Long: map[V][2]int64{0: {4, 9}, 2: {1, 1}}})
	if len(f.Long) != 1 || f.Long[0] != [2]int64{3, 9} {
		t.Errorf("3 to 5 and 4 to 9, and of two of which one is known: %v", f.Long)
	}
}

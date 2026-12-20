package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
	"github.com/hamzamez/Oroboros/ir"
)

// A LENT VALUE IS COPIED (ADR 0048: a host writes a cell through a reference to a fresh copy). A cell holds a value, and a
// literal table's value is static data (ADR 0209), the program's one copy read by every statement naming it; lent as it was to
// crypto/subtle's ConstantTimeCopy, the host wrote the global, and every later "......" read "abcdef" (the Go library's crypto
// acceptance program, the evaluator by default). lent.oro: what the host is lent is made by no `global`; PlantLentValueShared
// lends the global. round.oro lends it in a loop: the copy is the entry's, made once in front of the loop, and the loop carries
// the place's storage; PlantOwnEachRound makes it in the body, every round.
func TestALentValueIsCopied(t *testing.T) {
	// lentFrom is what defines the table each ConstantTimeCopy writes, and how many `new`s stand inside a loop
	lentFrom := func(src string) (ops []ir.Op, inLoop int) {
		t.Helper()
		us, err := compileWith("go", src, "", "gen", false, nil)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		def := map[ir.V]ir.Op{}
		var calls []ir.Stmt
		var walk func(r *ir.Region, loops int)
		walk = func(r *ir.Region, loops int) {
			for _, s := range r.Stmts {
				for _, v := range s.Res {
					def[v] = s.Op
				}
				if s.Op == ir.ONew && loops > 0 {
					inLoop++
				}
				if s.Op == ir.OCall && strings.HasSuffix(s.Name, "ConstantTimeCopy") {
					calls = append(calls, s)
				}
				in := loops
				if s.Op == ir.OLoop {
					in++
				}
				for _, sub := range s.Sub {
					walk(sub, in)
				}
			}
			for _, sub := range []*ir.Region{r.Then, r.Else} {
				if sub != nil {
					walk(sub, loops)
				}
			}
		}
		for _, u := range us {
			walk(u.Func.Body, 0)
		}
		for _, c := range calls {
			ops = append(ops, def[c.Args[1]])
		}
		return ops, inLoop
	}
	global := func(ops []ir.Op) bool {
		for _, o := range ops {
			if o == ir.OGlobal {
				return true
			}
		}
		return false
	}
	if ops, _ := lentFrom("testdata/own/lent.oro"); len(ops) != 2 || global(ops) {
		t.Errorf("lent.oro: the host is lent tables made by %v; want two, neither static data", ops)
	}
	eval.PlantLentValueShared = true
	ops, _ := lentFrom("testdata/own/lent.oro")
	eval.PlantLentValueShared = false
	if !global(ops) {
		t.Errorf("PlantLentValueShared: the host is lent tables made by %v, so this test cannot see the global lent", ops)
	}
	if _, n := lentFrom("testdata/own/round.oro"); n != 0 {
		t.Errorf("round.oro: %d table(s) made inside the loop; want the copy in front of it", n)
	}
	eval.PlantOwnEachRound = true
	_, n := lentFrom("testdata/own/round.oro")
	eval.PlantOwnEachRound = false
	if n == 0 {
		t.Error("PlantOwnEachRound: no table made inside the loop, so this test cannot see the copy made every round")
	}
}

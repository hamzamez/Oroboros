package llvm_test

import (
	"github.com/hamzamez/Oroboros/ir/llvm"
	"strings"
	"testing"
)

// THE ZERO OF A TABLE IS THE EMPTY TABLE (Theorem R, frames-2026-12-16). A variant's slot its tag does not select holds its
// type's zero, and a table's crosses a boundary marked nonnull dereferenceable(8): as null, the call was undefined behaviour
// and LLVM deleted the path that made it (TinyRetroPad's failed save taken for a written one). The witness prints a program
// whose 'none crosses a kept function's boundary and reads the zero's spelling; THE PLANTED FAULT spells it null again.
func TestATablesZeroIsTheEmptyTable(t *testing.T) {
	const src = "fn first(o ∈ Option(Array(0..255))) (Int) { case o { 'some(p) -> if len(p) > 0 { 100 + p[0] } else { 1 }; 'none -> 0 } }\n" +
		"export fn f(t ∈ Array(0..255), k ∈ 0..9) (Int) { first(if k > 4 { 'some(t) } else { 'none }) + first('none) }\n"
	got, err := compile(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "@oro.zerotable") {
		t.Fatalf("no table's zero is printed, so the test does not reach the rule:\n%s", got)
	}
	if strings.Contains(got, "ptr null") {
		t.Errorf("a table's zero printed null:\n%s", got)
	}
	llvm.PlantZeroTableNull = true
	got, err = compile(t, src)
	llvm.PlantZeroTableNull = false
	if err != nil || !strings.Contains(got, "ptr null") {
		t.Errorf("with the fault planted the zero should be null again, so the test reaches the rule: %v", err)
	}
}

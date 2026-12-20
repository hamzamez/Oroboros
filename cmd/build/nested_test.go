package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/ir/llvm"
)

// A NESTED STRUCT BY POINTER (ADR 0136 item 2): where C's struct holds the address of
// another, the record holds the other's value, and the pointer is the layout's, `&prc`.
// The nested structs lie in the call's region after the struct, their addresses in its
// fields, and come back with it. examples/native/header-win.oro asks a header control
// for its place in a rectangle, HDM_LAYOUT through a struct of two pointers, on both
// triples. A field by pointer whose set is no C struct is refused at the load.
//
// The faults: the nested structs laid out in the struct itself, which is not C's layout
// and clang says so (TestAStructsLayoutIsTheCCompilers), and the program's host reads
// the rectangle's bytes as addresses; the pointers left null, and the host writes
// nothing that comes back.
func TestANestedStructByPointer(t *testing.T) {
	b, err := os.ReadFile("../../examples/native/header-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	const want = "0 0 200 1 100"
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOn(t, string(b), target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
		for what, plant := range map[string]*bool{"laid out in the struct": &emit.PlantNestedByValue, "the pointers null": &llvm.PlantNestedUnpointed} {
			*plant = true
			got, err := runOnMayFail(t, string(b), target)
			*plant = false
			if err == nil && got == want {
				t.Errorf("%s: %s: want another answer, the fault seen", target, what)
			}
		}
	}
	const decl = `module windows/mv {
    use windows/minwindef
    pub set S = record { n ∈ minwindef.INT }
    repr S c(&n)
    pub fn F(s ∈ S inout) (r ∈ minwindef.INT) { host expr call F(&s) stdcall lib "kernel32" }
}
`
	src := "use win/print\nuse windows/mv\nexport fn main() {\n    var s := record { n : 1 }\n    ignore(mv.F(s))\n    print.print_int(s.n)\n}\n"
	if _, err := bothTriples(t, decl, src, "windows"); err == nil || !strings.Contains(err.Error(), "a field by pointer is a nested C struct's") {
		t.Errorf("a field by pointer that is no struct: want it refused, got %v", err)
	}
}

package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE IS OF WHAT IT WAS MADE OF, where nothing that is stored in it or read of it says more (writtenkinds-2027-01-01): by the typing's default its elements were integers, and a table of `false`
// whose length alone is read was refused for its own making.
func TestATableIsOfWhatItWasMadeOf(t *testing.T) {
	planted.Beside(t)
	const use, made = "use io\nuse os\n", "export fn main() () { var b := array { false : _ ∈ 0..len(os.Args())-1 }; "
	length := use + made + "io.print_int(len(b)) }\n"
	marks := "use io\nfn run(n) {\n    b = { var b := array { false : _ ∈ 0..n-1 }; loop k = 3 { k >= n -> b; else -> { b[k] := true; again(k + 3) } } }\n" +
		"    loop k = 1, c = 0 { k >= n -> c; b[k] -> again(k + 1, c); else -> again(k + 1, c + 1) }\n}\nexport fn main() () { io.print_int(run(1)); io.print_int(run(5)) }\n"
	for _, c := range []struct{ what, src, want string }{
		{"its length is read", length, "1"},
		{"one call reads none of it", marks, "0 3"},
		{"given to a header of its set", use + "fn g(x ∈ Array(Bool)) (Int) { len(x) }\n" + made + "io.print_int(g(b)) }\n", "1"},
		{"a table of texts", use + "fn g(x ∈ Array(String)) (Int) { len(x) }\nexport fn main() () { var b := array { \"\" : _ ∈ 0..len(os.Args())-1 }; io.print_int(g(b)) }\n", "1"},
		{"given to a header of another", use + "fn g(x ∈ Array(Int)) (Int) { len(x) }\n" + made + "io.print_int(g(b)) }\n", "!b is Array(Bool), but Array(Int) is required here"},
		{"of integers, to one of truths", use + "fn g(x ∈ Array(Bool)) (Int) { len(x) }\nexport fn main() () { var b := array { 0 : _ ∈ 0..len(os.Args())-1 }; io.print_int(g(b)) }\n", "!b is Array(Int), but Array(Bool) is required here"},
		{"another kind stored", use + made + "if len(b) > 0 { b[0] := 7 }; io.print_int(len(b)) }\n", "!this table is made of false, a truth value, and what is stored in it here is Int"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go") })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantDefaultIsAFact, length, "1", "go")
	withFault(t, &ir.PlantDefaultIsAFact, marks, "0 3", "go")
}

package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TUPLE IS SAID BY WHAT IT IS (tuplesaid-2026-12-23), several values by their sets and a variant's value by its set. A `Result` was "a tuple of 3", which
// is how the compiler holds one and nothing a program wrote.
func TestATupleIsSaidByWhatItIs(t *testing.T) {
	planted.Beside(t)
	main := func(body string) string {
		return "use io\nuse result\nuse go/os\nuse go/strconv\n\nexport fn main() {\n    " + body + "\n}\n"
	}
	other := main("case os.Remove(\"x\") { 'some(x) -> io.print_int(1); 'none -> () }")
	logicAsk(t, []logicCase{
		{"a number and a result", main("n = strconv.Atoi(\"12\"); io.print_int(n + 1)"), "main, line 7: in argument 1 of io.print_int: in argument 1 of `+`: (Int, result.Result) is a tuple, but Int is required here: take it apart with `(x1, x2) = …`"},
		{"taken apart", main("(n, r) = strconv.Atoi(\"12\"); ignore(r); io.print_int(if n < 9 { n } else { 0 })"), ""},
		{"a pair", main("p = (1, \"a\"); io.print_int(p + 1)"), "(Int, String) is a tuple"},
		{"an index", main("b = array { 1, 2 }; io.print_int(b[strconv.Atoi(\"1\")])"), "in an index: (Int, result.Result) is a tuple"},
		{"a component past them", main("p = (1, 2); io.print_int(p[2])"), "(Int, Int) has 2 components, and none numbered 2"},
		{"a component", main("p = (1, 2); io.print_int(p[1])"), ""},
		{"another variant's cases", other, "this one is given a value of result.Result"},
		{"an equality", main("var m := map(4); m[1] := 2; x = m[1]; io.print_int(if x == 2 { 1 } else { 0 })"), "`==` between an Option and an integer literal"},
	})
	logicPlanted(t, &eval.PlantTupleCounted, "counted, it is how it is held", other, "this one is given a tuple of 3")
}

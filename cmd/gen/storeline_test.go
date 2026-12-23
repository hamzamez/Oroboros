package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A STORE THAT IS REFUSED SAYS THE LINE IT IS ON (innerkinds-2026-12-23). A store was marked by no line of its own, so it had its block's, the first
// statement's; and a renaming made each node again without its line.
func TestAStoreSaysItsLine(t *testing.T) {
	planted.Beside(t)
	src := func(first, bad string) string {
		return "use io\n\nexport fn main() {\n    " + first + "\n    io.print_int(1)\n    " + bad + "\n    io.print_int(len(b))\n}\n"
	}
	const table, dict = "var b := array { 0 : k ∈ 0..3 }", "var b := map(0)"
	logicAsk(t, []logicCase{
		{"a store past the end", src(table, "b[7] := 2"), "main, line 6: b[7]"},
		{"a store in it", src(table, "b[3] := 2"), ""},
		{"a map's capacity", src(dict, "b[1] := 2"), "main, line 6: a map's capacity"},
		{"a store in a loop", "use io\n\nexport fn main() {\n    var b := array { 0 : k ∈ 0..3 }\n    loop i = 0 {\n        i < 5 -> {\n            io.print_int(i)\n            b[i] := 2\n            again(i + 1)\n        }\n        else -> ()\n    }\n    io.print_int(len(b))\n}\n", "main, line 8: b[i]"},
	})
	logicPlanted(t, &core.PlantStoreLineLost, "with its line lost, the first statement's", src(table, "b[7] := 2"), "main, line 5: b[7]")
}

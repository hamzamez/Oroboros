package gen

import (
	"strings"
	"testing"
)

// A RANGE OF A MAP'S KEYS is not built, and is refused by its name: it was "`0 5 int`, which is no set", the compiler's own spelling (hostwalk-2026-12-23).
func TestAMapsKeysHaveNoRange(t *testing.T) {
	t.Parallel()
	const main = "use io\n\nfn g(m ∈ KEYS) (Int) { len(m) }\n\nexport fn main() {\n    var m := map(4)\n    m[3] := 2\n    io.print_int(g(m))\n}\n"
	at := func(set string) string { return strings.Replace(main, "KEYS", set, 1) }
	logicAsk(t, []logicCase{
		{"integers", at("Map(Int, Int)"), ""},
		{"a range of values", at("Map(Int, 0..5)"), ""},
		{"a range of keys", at("Map(0..5, Int)"), "its map's keys in 0..5"},
		{"a half line of keys", at("Map(0.., Int)"), "its map's keys in Nat"},
		{"in a table", at("Array(Map(0..5, Int))"), "its map's keys in 0..5"},
		{"a binder's", "export fn f(m ∈ Map(Int, Int)) (Int) { k ∈ Map(0..5, Int) = m; len(k) }\n", "whose keys are in 0..5"},
	})
}

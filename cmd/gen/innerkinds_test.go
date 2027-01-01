package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A TABLE OR A MAP HOLDS IS OF ONE KIND, and of the kind that is claimed of it (ir/sorts.go, eval/within.go; innerkinds-2026-12-23). `m ∈ Map(String,
// Int)` of a map of integers was a false claim accepted, and `m[1] := 2; m["a"] := 3` was Go's compiler's to refuse and ran in a browser. Each beside
// the true one it is a letter from.
func TestWhatATableHoldsIsOfOneKind(t *testing.T) {
	planted.Beside(t)
	main := func(body string) string { return "use io\n\nexport fn main() {\n" + body + "}\n" }
	at := func(set, body, of string) string {
		return "use io\n\nfn g(x ∈ " + set + ") (Int) { len(x) }\n\nexport fn main() {\n" + body + "    io.print_int(g(" + of + "))\n}\n"
	}
	const ints, texts = "    var m := map(4)\n    m[1] := 2\n", "    var m := map(4)\n    m[\"a\"] := 2\n"
	const unread = "    var b := array { k : k ∈ 0..3 }\n    b[1] := \"a\"\n    io.print_int(len(b))\n"
	const read = "    io.print_int(case m[1] { 'some(x) -> x; 'none -> 0 })\n"
	logicAsk(t, []logicCase{
		{"a map of integers", at("Map(Int, Int)", ints, "m"), ""},
		{"a map of integers for one of texts", at("Map(String, Int)", ints, "m"), "main, line 8: g's x: m is Map(Int, Int), but Map(String, Int) is required here"},
		{"a map of texts", at("Map(String, Int)", texts, "m"), ""},
		{"a map of texts for one of integers", at("Map(Int, Int)", texts, "m"), "m is Map(String, Int), but Map(Int, Int) is required"},
		{"a map's values", at("Map(Int, String)", ints, "m"), "m is Map(Int, Int), but Map(Int, String) is required"},
		{"an empty map is of any", at("Map(String, Int)", "    var m := map(4)\n", "m"), ""},
		{"a map as written", at("Map(Int, Int)", "", "map { 1 : 2 }"), ""},
		{"a map as written, its keys", at("Map(Int, Int)", "", "map { \"a\" : 2 }"), "in row 1 of a map"},
		{"a list", at("Array(String)", "", "array { \"a\", \"b\" }"), ""},
		{"a list of another kind", at("Array(String)", "", "array { 1, 2 }"), "in the entry at index 0 of a table"},
		{"a rule of another kind", at("Array(String)", "", "array { k : k ∈ 0..3 }"), "in the entry at index 0 of a table"},
		{"a buffer of another kind", at("Array(Bool)", "    var m := array { k : k ∈ 0..3 }\n    m[0] := 5\n", "m"), "m is Array(Int), but Array(Bool) is required"},
		{"a table given on", "fn g(x ∈ Array(Bool)) (Int) { len(x) }\n\nexport fn f(t ∈ Array(0..9)) (Int) { g(t) }\n", "f, line 3: g's x: t is Array(Int), but Array(Bool) is required"},
		{"a table of pairs", at("Array((Int, String))", "", "array { (1, \"a\") }"), ""},
		{"two keys", main("    var m := map(4)\n    m[1] := 2\n    m[2] := 3\n" + read), ""},
		{"two keys of two kinds", main("    var m := map(4)\n    m[1] := 2\n    m[\"a\"] := 3\n" + read), "main, line 6: a key is String, and every key of this map is in Int"},
		{"two values of two kinds", main("    var m := map(4)\n    m[1] := 2\n    m[2] := \"a\"\n    io.print_int(len(m))\n"), "a value is String, and every value of this map is in Int"},
		{"a read at another kind", main(texts + read), "main, line 6: a key is Int, and every key of this map is in String"},
		{"a read of a map as written", main("    m = map { \"a\" : 2 }\n" + read), "a key is Int, and every key of this map is in String"},
		{"rows of two kinds", main("    m = map { 1 : 2, \"a\" : 3 }\n    io.print_int(len(m))\n"), "a map's keys are of one sort"},
		{"rows of two kinds of value", main("    m = map { 1 : 2, 2 : \"a\" }\n    io.print_int(len(m))\n"), "a map's values are of one sort"},
		{"a store of another kind", main("    var b := array { k : k ∈ 0..3 }\n    b[1] := \"a\"\n    io.print_int(b[2])\n"), "the value stored is String"},
		{"a store of another kind in a table whose length alone is read", main(unread), "main, line 5: the value stored is String"},
		{"and in one that nothing reads", main("    var b := array { k : k ∈ 0..3 }\n    b[1] := \"a\"\n    io.print_int(4)\n"), "main, line 5: the value stored is String"},
		{"a key of another kind in a map that nothing reads", main("    var m := map(4)\n    m[1] := 2\n    m[\"a\"] := 3\n    io.print_int(4)\n"), "main, line 6: a key is String"},
		{"an index of another kind, what is there read by nothing", main("    t = array { 1, 2 }\n    u = t[\"a\"]\n    io.print_int(4)\n"), "main, line 5: an index is String"},
		{"a table that nothing reads", main("    var b := array { k : k ∈ 0..3 }\n    b[1] := 7\n    io.print_int(len(b))\n"), ""},
		{"an index of another kind", main("    t = array { 1, 2 }\n    io.print_int(t[\"a\"])\n"), "an index is String"},
		{"a host's map", "use go/maps\nuse io\n\nexport fn main() {\n" + ints + "    maps.Keys(m, fn(k) { true })\n}\n", "in argument 1 of `go/maps`.Keys: m is Map(Int, Int)"},
	})
	logicPlanted(t, &ir.PlantInnerKindsUnasked, "unasked, a map of integers is one of texts", at("Map(String, Int)", ints, "m"), "")
	logicPlanted(t, &ir.PlantKindsOfTheReadAlone, "asked of what is read alone, a text is in a table of integers", main(unread), "")
}

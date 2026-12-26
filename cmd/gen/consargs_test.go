package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTRUCTOR OF SEVERAL ARGUMENTS IS OF THEIR PRODUCT (ADR 0271): 'c(a, b) = 'c((a, b)) where it is declared, made and matched. A variant's own parameters are its
// generic form's, N(T) = N#sets(T, T × T). THE PLANTED FAULT: PlantTagOfOneArgument, one argument alone, as before.
func TestAConstructorOfSeveralArgumentsIsOfTheirProduct(t *testing.T) {
	planted.Beside(t)
	msg := func(made, arms string) string {
		return "set Msg = 'say(0..999, String) ∪ 'left(0..999)\nfn mk(n ∈ 0..9) (Msg) { if n > 3 { " + made + " } else { 'left(n) } }\nexport fn f(n ∈ 0..9) (Int) { case mk(n) { " + arms + "; 'left(k) -> k } }"
	}
	two := func(made string) string {
		return "set M(T) = 'one(T) ∪ 'two(T, 0..5) ∪ 'no\nfn mk(n ∈ 0..9) (M(String)) { if n > 3 { " + made + " } else { 'one(\"b\") } }\n" +
			"export fn f(n ∈ 0..9) (Int) { case mk(n) { 'two(_, b) -> b; 'one(s) -> 1; 'no -> 0 } }"
	}
	held := func(answer string) string {
		return "set A = 'x(record { p ∈ 0..9, q ∈ String }) ∪ 'n\nset M = 'came(0..99, A) ∪ 'z\nfn mk(n ∈ 0..9) (M) { if n > 3 { 'came(n, 'x(record { p : n, q : \"a\" })) } else { 'z } }\n" +
			"export fn f(n ∈ 0..9) (Int) { case mk(n) { 'came(k, a) -> case a { 'x(r) -> " + answer + "; 'n -> 0 }; 'z -> 1 } }"
	}
	right := msg(`'say(n, "a")`, "'say(from, text) -> from")
	logicAsk(t, []logicCase{
		{"two arguments", right, ""},
		{"a literal among the parts", msg(`'say(n, "a")`, `'say(from, "a") -> from; 'say(from, text) -> 1`), ""},
		{"made of a pair", msg(`'say((n, "a"))`, "'say(p) -> p[0]"), ""},
		{"one too few", msg(`'say(n)`, "'say(from, text) -> from"), "0..999 × String is required here"},
		{"one too many", msg(`'say(n, "a", 3)`, "'say(from, text) -> from"), "of 3 values, but 0..999 × String is required here, of 2"},
		{"a pattern of one too many", msg(`'say(n, "a")`, "'say(a, b, c) -> a"), "a pattern of 3 name(s) takes apart a value of 2 components"},
		{"a part of another set", msg(`'say(n, 3)`, "'say(from, text) -> from"), "String is required here"},
		{"a part outside its range", msg(`'say(n + 995, "a")`, "'say(from, text) -> from"), "does not establish"},
		{"a part that is a variant holding a record", held("k + r.p"), ""},
		{"and its record's part of another set", held("k + r.q"), "Int is required here"},
		{"a parameter of its own", two(`'two("a", 5)`), ""},
		{"a parameter of its own, a part outside its range", two(`'two("a", 6)`), "does not establish"},
		{"a parameter of its own, a part of another set", two(`'two(1, 5)`), "String is required here"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &core.PlantTagOfOneArgument, "one argument alone", right, "expected")
	logicPlanted(t, &core.PlantProductOfPartsRefused, "a product of an instance unread", held("k + r.p"), "a constructor is a tag")
}

// A MODULE'S SET IS NAMED FROM ANOTHER (ADR 0271): `pub set Point = record { … }` is an abbreviation, unfolded where it is used in its module or out of it, as a pub
// set-valued function's was; and a variant whose payloads are sets of their own is one. A set with no `pub` is no name outside. THE PLANTED FAULT: PlantSetFnsUnimported.
func TestAModulesSetIsNamedFromAnother(t *testing.T) {
	planted.Beside(t)
	const m = `pub cap = 9
pub set Point = record { x ∈ Int, y ∈ Int }
pub set Small = 0..5
pub set Digit = 0..cap
pub set Msg = 'say(0..999, String) ∪ 'at(Point) ∪ 'left(0..999)
pub set Reply(T) = 'one(T) ∪ 'two(T, T) ∪ 'nothing
set Hidden = 0..3
pub fn size(m ∈ Msg) (Int) { case m { 'say(k, s) -> k; 'at(p) -> p.x; 'left(k) -> k } }
pub fn mk(n ∈ 0..9) (Msg) { if n > 3 { 'say(n, "a") } else { 'left(n) } }
`
	ask := func(src string) error {
		t.Helper()
		_, err := surfaceGen(t, "go", map[string]string{"m.oro": m, "p.oro": "use m\n" + src + "\n"})
		return err
	}
	reply := func(made string) string {
		return "fn h(n ∈ 0..9) (m.Reply(Int)) { if n > 3 { " + made + " } else { m.'nothing } }\nexport fn f(n ∈ 0..9) (Int) { case h(n) { m.'one(a) -> a; m.'two(a, b) -> a; m.'nothing -> 0 } }"
	}
	const taken = "fn g(x ∈ m.Msg) (Int) { case x { m.'say(k, s) -> k; m.'at(p) -> p.y; m.'left(k) -> k } }\nexport fn f(n ∈ 0..9) (Int) { g(m.mk(n)) + g(m.'say(n, \"b\")) }"
	for _, c := range []logicCase{
		{"its variant, made there and here", taken, ""},
		{"its variant, a part of another set", "export fn f(n ∈ 0..9) (Int) { m.size(m.'say(n, 3)) }", "String is required here"},
		{"its variant, a part outside its range", "export fn f(n ∈ 0..9) (Int) { m.size(m.'say(1000, \"b\")) }", "0..999"},
		{"its record", "fn g(p ∈ m.Point) (Int) { p.x }\nexport fn f(n ∈ 0..9) (Int) { g(record { x : n, y : 1 }) }", ""},
		{"its record, a field of another set", "fn g(p ∈ m.Point) (Int) { 1 }\nexport fn f(n ∈ 0..9) (Int) { g(record { x : n, y : \"a\" }) }", "Int is required here"},
		{"its range, to its constant", "export fn f(n ∈ m.Small) (m.Digit) { n }", ""},
		{"its range, too small", "export fn f(n ∈ m.Digit) (m.Small) { n }", "its result is [0, 9]"},
		{"a set of ours holding its sets", "set Mine = 'x(m.Point) ∪ 'y(m.Msg)\nfn h(n ∈ 0..9) (Mine) { if n > 3 { 'x(record { x : n, y : 1 }) } else { 'y(m.'left(n)) } }\n" +
			"export fn f(n ∈ 0..9) (Int) { case h(n) { 'x(p) -> p.x; 'y(q) -> m.size(q) } }", ""},
		{"its variant of a parameter", reply("m.'two(n, 1)"), ""},
		{"its variant of a parameter, a part of another set", reply(`m.'two(n, "a")`), "Int is required here"},
		{"a set it does not mark", "export fn f(n ∈ m.Hidden) (Int) { n }", "module m defines the set Hidden and does not make it `pub`"},
	} {
		if err := ask(c.src); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: want %q, got %v", c.what, c.want, err)
		}
	}
	// WHAT A SET NAMES OF ITS MODULE'S IMPORTS IS THEIRS, whatever the importer calls by the same alias: here `n` is a in one and b in the other
	files := map[string]string{
		"a.oro": "pub set Q = 0..5\npub top = 3\npub set V = 'v(Int) ∪ 'w\n",
		"b.oro": "pub set Q = 0..9\npub top = 8\npub set V = 'v(String) ∪ 'w\n",
		"m.oro": "use a as n\npub cap = 7\npub set P = n.Q\npub set S = set { x ∈ Int : 0 <= x && x <= n.top }\npub set R = record { v ∈ n.V, cap ∈ Int, k ∈ 0..cap }\npub fn small(x ∈ P) (P) { x }\n",
	}
	deep := func(src string) error {
		t.Helper()
		files["p.oro"] = src + "\n"
		_, err := surfaceGen(t, "go", files)
		return err
	}
	const captured = "use b as n\nuse m\nexport fn f(x ∈ n.Q) (m.P) { x }"
	const past = "use b as n\nuse m\nexport fn f(x ∈ 0..4) (m.S) { x }"
	const aliased = "use m as q\nexport fn f(x ∈ q.P) (0..5) { q.small(x) }"
	for _, c := range []logicCase{
		{"its import's range, by the importer's alias for another", captured, "its result is [0, 9]"},
		{"its import's range", "use b as n\nuse m\nexport fn f(x ∈ 0..5) (m.P) { x }", ""},
		{"by an alias", aliased, ""},
		{"its import's constant in a formula", "use b as n\nuse m\nexport fn f(x ∈ 0..3) (m.S) { x }", ""},
		{"its import's constant in a formula, past it", past, "does not establish"},
		{"its import's variant", "use a as z\nuse m\nfn g(r ∈ m.R) (Int) { r.k + r.cap }\nexport fn f(x ∈ 0..7) (Int) { g(record { v : z.'v(1), cap : 100, k : x }) }", ""},
		{"another's variant", "use b as n\nuse m\nfn g(r ∈ m.R) (Int) { r.k }\nexport fn f(x ∈ 0..7) (Int) { g(record { v : n.'v(\"a\"), cap : 1, k : x }) }", "is a value of b.V, but a.V is required here"},
	} {
		if err := deep(c.src); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: want %q, got %v", c.what, c.want, err)
		}
	}
	// TWO MODULES THAT USE EACH OTHER are read to an end
	surfaceGen(t, "go", map[string]string{"m.oro": "use w\npub set P = w.Q\n", "w.oro": "use m\npub set Q = m.P\n", "p.oro": "use m\nexport fn f(x ∈ m.P) (Int) { 1 }\n"})
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		fault *bool
		what  string
		wrong func() bool
	}{
		{&core.PlantSetFnsUnimported, "no set carried from a module", func() bool { return ask(taken) != nil }},
		{&core.PlantAliasReadAsPath, "an alias read as part of the path", func() bool { return deep(aliased) != nil }},
		{&core.PlantCarriedSetCaptured, "a carried set's names left to the importer's aliases", func() bool {
			return deep(past) == nil // b's top, 8, for a's, 3
		}},
	} {
		*c.fault = true
		if !c.wrong() {
			t.Errorf("with %s the answers are the same, so this test cannot see the rule", c.what)
		}
		*c.fault = false
	}
}

// A BLOCK'S DEFINITIONS END WITH IT (ADR 0271): a block of a file is a module, whose sets another block or the file names through an import, and never bare. THE PLANTED
// FAULT: PlantBlockLeavesItsSets, the block's sets and constants left to the rest of the file, as before.
func TestABlocksDefinitionsEndWithIt(t *testing.T) {
	planted.Beside(t)
	const leaked = "module m { pub cap = 5 }\nexport fn f(x ∈ 0..cap) (Int) { x }"
	logicAsk(t, []logicCase{
		{"a block's set by its import", "module m { pub set T = 0..4 }\nuse m\nexport fn f(n ∈ m.T) (0..4) { n }", ""},
		{"a block's set by its import, too small", "module m { pub set T = 0..4 }\nuse m\nexport fn f(n ∈ 0..5) (m.T) { n }", "its result is [0, 5]"},
		{"a block's set, bare", "module m { pub set T = 0..4 }\nuse m\nexport fn f(n ∈ 0..4) (T) { n }", "T, which is no set"},
		{"a block's constant, bare", leaked, "cap is no end of a range"},
		{"two blocks' sets of one name", "module m { pub set T = 0..4 }\nmodule k { pub set T = 0..9 }\nuse m\nuse k\nexport fn f(n ∈ k.T) (m.T) { n }", "its result is [0, 9]"},
		{"a block's set for the file's", "set T = 0..2\nmodule k { pub set T = 0..4; pub fn g(n ∈ T) (T) { n } }\nmodule m { pub fn g(n ∈ T) (T) { n } }\nuse k\nuse m\n" +
			"export fn f(n ∈ T) (0..4) { k.g(n + 2) + m.g(n) - n }", ""},
		{"a block's variant for the file's set", "set T = 0..9\nmodule k { pub set T = 'a ∪ 'b\npub fn g(t ∈ T) (Int) { case t { 'a -> 1; 'b -> 2 } } }\nuse k\n" +
			"export fn f(n ∈ T) (Int) { k.g(k.'a) + n }", ""},
		{"one name twice in a block", "module k { pub set T = 0..4\n set T = 0..9 }\nexport fn f(n ∈ 0..9) (Int) { n }", "set T is defined twice"},
	})
	if !planted.Due(t) {
		return
	}
	core.PlantBlockLeavesItsSets = true
	defer func() { core.PlantBlockLeavesItsSets = false }()
	if logicGen(t, leaked) != nil {
		t.Error("with a block's constants left to its file the program is refused all the same, so this test cannot see the rule")
	}
}

// A PRODUCT IS OF ITS SET'S SIZE, a record of its set's labels, wherever it is held and whether or not anything reads it: every g here reads nothing. THE PLANTED FAULT:
// PlantInnerSizesUnasked, asked where it is read alone, as before.
func TestAProductIsOfItsSetsSize(t *testing.T) {
	planted.Beside(t)
	at := func(set, v string) string {
		return "set S = 'a(Int, Int) ∪ 'b\nset P = record { x ∈ Int, y ∈ Int }\nfn g(s ∈ " + set + ") (Int) { 1 }\nexport fn f(n ∈ 1..9) (Int) { " + v + " }"
	}
	const want = "of 3 values, but Int × Int is required here, of 2"
	wrong := at("S", "g('a(n, 2, 3))")
	logicAsk(t, []logicCase{
		{"a payload", at("S", "g('a(n, 2))"), ""},
		{"a payload of three", wrong, want},
		{"an option's", at("Option((Int, Int))", "g('some((n, 2)))"), ""},
		{"an option's of three", at("Option((Int, Int))", "g('some((n, 2, 3)))"), want},
		{"a table's entry", at("Array((Int, Int))", "g(array { (n, 2) })"), ""},
		{"a table's entry of three", at("Array((Int, Int))", "g(array { (n, 2, 3) })"), want},
		{"a table's rule", at("Array((Int, Int))", "t = alloc(array { (i, i) : i ∈ 0..n }); g(t)"), ""},
		{"a table's rule of three", at("Array((Int, Int))", "t = alloc(array { (i, i, 1) : i ∈ 0..n }); g(t)"), "a table of rows of 3 values"},
		{"a table of records", at("Array(P)", "g(array { record { x : n, y : 1 } })"), ""},
		{"a table of records, one label short", at("Array(P)", "g(array { record { x : n } })"), "gives no y"},
		{"a claim", at("Int", "t ∈ Array((Int, Int)) = array { (n, 2, 3) }; 1"), want},
	})
	if !planted.Due(t) {
		return
	}
	eval.PlantInnerSizesUnasked = true
	defer func() { eval.PlantInnerSizesUnasked = false }()
	if logicGen(t, wrong) != nil {
		t.Error("with a payload's size asked where it is read alone the program is refused all the same, so this test cannot see the rule")
	}
}

package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE'S RULE IS RUN ONCE FOR EACH ENTRY (falseHere), so what it requires is owed where there is one: windows alone refused `k / cols` at no columns, and each target a division by a zero known while compiling.
func TestATableOfNoEntriesOwesNothing(t *testing.T) {
	planted.Beside(t)
	in := func(defs, body string) string {
		return "use io\nuse os\n" + defs + "\nexport fn main() () { a = len(os.Args()); " + body + " }\n"
	}
	const g = "fn g(x ∈ Int) (Int) where x > 3 { x }"
	none := in("", "n = 0; k = 0; t = alloc(array { i / k : i ∈ 0..n - 1 }); io.print_int(len(t) + a)")
	law := in("fn ok(k ∈ Nat, c ∈ Nat) () where k < 2 * c ensure c >= 1 && 0 <= k / c { }\nfn f(cols ∈ Nat) (Int) { t = alloc(array { { assert ok(k, cols); k / cols } : k ∈ 0..2 * cols - 1 }); len(t) }", "io.print_int(f(0))")
	pairs := in(g, "var t := array { g(2) : _ ∈ 0..-1 }; u = alloc(array { (g(1), 2) : _ ∈ 0..-1 }); io.print_int(len(t) + len(u))")
	unknown := in("", "n = if a > 3 { if a < 2 { 1 } else { 0 } } else { 0 }; k = 0; t = alloc(array { i / k : i ∈ 0..n - 1 }); loop i = 0 { i >= len(t) -> (); else -> { io.print_int(t[i]); again(i + 1) } }; io.print_int(a)")
	one := in("", "k = 0; t = alloc(array { i / k : i ∈ 0..0 }); io.print_int(len(t) + a)")
	some := in("", "k = 0; t = alloc(array { i / k : i ∈ 0..a - 1 }); io.print_int(len(t))")
	call := in(g, "t = alloc(array { g(2) : _ ∈ 0..a % 2 - 1 }); io.print_int(len(t))")
	answersOn(t, none, "1", "go", "windows")
	answersOn(t, law, "0", "go", "windows")
	answersOn(t, pairs, "0", "go", "windows")
	answersOn(t, unknown, "1", "go", "windows")
	answersOn(t, one, "!`/`'s `where` is false at a call", "go", "windows")
	answersOn(t, some, "!`/`'s `where` is false at a call", "go", "windows")
	answersOn(t, call, "!g's `where` is false at a call: g requires x > 3, which is false, with x = 2", "go", "windows")

	if !planted.Due(t) {
		return
	}
	sees := func(p *bool, src, why, target string) {
		t.Helper()
		*p = true
		defer func() { *p = false }()
		if got, ok := answeredOn(t, src, why, target); !ok {
			t.Errorf("planted, what a table of no entries does not owe is to be refused: %s", got)
		}
	}
	sees(&eval.PlantEmptyTablesRuleOwes, pairs, "!g's `where` is false at a call", "go")
	sees(&ir.PlantNowhereUnasked, none, "!`/`'s `where` is false at a call", "go")
}

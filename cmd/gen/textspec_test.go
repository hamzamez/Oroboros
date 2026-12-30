package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION OF THE LOGIC MAY BE IN THE TEXTS (the book's finding 411). Of a text the logic knows whether it is another and no more, and an equation asks no more, so a fold of texts says what it is as a fold of numbers does.
// It has the sort of a text: it is no number, to be added or put in order.
func TestAFunctionOfTheLogicMayBeInTexts(t *testing.T) {
	const up = "fn up(n ∈ Nat) (String) { if n == 0 { \"\" } else { up(n - 1) } }\nfn none(n ∈ Nat) () ensure up(n) == \"\" { if n > 0 { assert none(n - 1) } }\n"
	of := func(s string) string { return up + "export fn f(n ∈ 0..9) (Int) { " + s + "; 1 }\n" }
	all := func(step string) string {
		return "use next/algebra\n" +
			"export fn all(t ∈ Array(String)) (r ∈ String) ensure r == algebra.folded(String, t, len(t), algebra.monoid(\"\", fn(a, b) { a ++ b })) {\n    loop i = 0, s = \"\" invariant 0 <= i && i <= len(t) && s == algebra.folded(String, t, i, algebra.monoid(\"\", fn(a, b) { a ++ b })) { i >= len(t) -> s; else -> again(i + 1, " + step + ") }\n}\n"
	}
	logicAsk(t, []logicCase{
		{"at a number", of("assert up(3) == \"\""), ""},
		{"by a theorem", of("assert none(n); assert up(n) == \"\""), ""},
		{"and not another", of("assert none(n); assert up(n) == \"a\""), "is false"},
		{"what a loop makes", all("s ++ t[i]"), ""},
		{"the other way about", all("t[i] ++ s"), "is not kept by every `again`"},
		{"no number", of("assert up(n) == 0"), "it compares a text with a number"},
		{"nor to be added to", of("assert up(n) + 1 > up(n)"), "takes numbers, and is given a text"},
	})
	logicPlanted(t, &eval.PlantSpecOfNoText, "refused as before", of("assert up(3) == \"\""), "one of another sort is not built")
	logicPlanted(t, &eval.PlantSpecSortForgotten, "taken for a number", of("assert up(n) + 1 > up(n)"), "")
}

// A FUNCTION OF THE LOGIC OVER ANY S IS ASKED AT TEXTS WHERE ITS BODY HAS A MEANING THERE, for every set at once, and at its own set where it writes an element of its own. What is tried at texts and has no meaning there is taken back:
// left among the program's, the program was refused for a text it never wrote.
func TestAFunctionOfTheLogicIsAtTextsWhereItsBodyIs(t *testing.T) {
	of := func(base, set, x, is string) string {
		return "fn f(S, x ∈ S, n ∈ Nat) (S) { if n <= 0 { " + base + " } else { f(S, x, n - 1) } }\n" +
			"fn L(S, x ∈ S, n ∈ Nat) () ensure f(S, x, n) == f(S, x, 0) { if n > 0 { assert L(S, x, n - 1) } }\n" +
			"fn M(n ∈ Nat) () ensure f(" + set + ", " + x + ", n) == " + is + " { assert L(" + set + ", " + x + ", n) }\nexport fn g(n ∈ 0..9) (Int) { n }\n"
	}
	const sums = "use next/algebra\nfn f(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ algebra.Way(S)) (S) { if n <= 0 { m.unit } else { m.op(f(S, t, n - 1, m), t[n - 1]) } }\n" +
		"fn L(t ∈ Array(0..9), n ∈ 0..len(t)) () ensure f(0..9, t, n, record { unit : 0, op : fn(a, b) { a + b } }) <= 9 { }\nexport fn g(n ∈ 0..9) (Int) { n }\n"
	const swaps = "fn L(S, x ∈ S, y ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure) () where ∀ a ∈ S : ∀ b ∈ S : op(a, b) == op(b, a) ensure op(x, y) == op(y, x) { }\n"
	logicAsk(t, []logicCase{
		{"what it is given", of("x", "0..9", "1", "1"), ""},
		{"a number of its own", of("0", "0..9", "1", "0"), ""},
		{"one the set has not", of("10", "0..9", "1", "10"), "its header says its values lie in 0..9"},
		{"a text of its own", of("\"\"", "String", "\"a\"", "\"\""), ""},
		{"a text, and its set is of numbers", of("\"\"", "0..9", "1", "1"), "says its values lie in 0..9, and answers a text"},
		{"a number, and its set is the texts", "fn s(n ∈ Nat) (String) { if n <= 0 { 3 } else { s(n - 1) } }\nexport fn g(n ∈ 0..9) (Int) { n }", "says its values lie in String, and answers an integer"},
		{"an operation that leaves its set", sums, "does not establish its `ensure`"},
		{"by a law, of a set of two", swaps + "fn M() () ensure 0 == 0 { assert L(0..1, 1, 0, fn(a, b) { if a < b { a } else { b } }) }\nexport fn g(n ∈ 0..9) (Int) { n }", ""},
		{"and by one that has it not", swaps + "fn M() () ensure 0 == 0 { assert L(0..1, 1, 0, fn(a, b) { a }) }\nexport fn g(n ∈ 0..9) (Int) { n }", "L(0..1)'s `where` is false at a call"},
	})
	logicPlanted(t, &eval.PlantRefusedMemberLeft, "what was tried is the program's", of("0", "0..9", "1", "0"), "f(String)")
	logicPlanted(t, &eval.PlantEquationAtAnySet, "asked at texts whatever its body is", of("0", "0..9", "1", "0"), "f(String)")
	logicPlanted(t, &eval.PlantSpecArmsUnasked, "a text among the numbers", of("\"\"", "0..9", "1", "f(0..9, 1, 0)"), "")
}

// A LOOP THAT WRITES MANY TABLES IS COMPILED (raylib's wall 55). Whether it ends is asked of what falls at each round, and only a number does. Its tables, one a field, were each asked against each, through every choice they might
// have come by: four tables of records of six fields, in three functions of one loop, were not compiled in 45 seconds, and take half of one.
func TestALoopThatWritesManyTablesIsCompiled(t *testing.T) { // it counts, so it is beside no other
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true
	const tables = `use io
set R = record { x ∈ 0..999, y ∈ 0..999, z ∈ 0..999, u ∈ 0..999, v ∈ 0..999, w ∈ 0..999 }
fn f0(a ∈ Array(R) inout, b ∈ Array(R) inout, c ∈ Array(R) inout, d ∈ Array(R) inout) where len(a) == 64 && len(b) == 64 && len(c) == 64 && len(d) == 64 {
    loop i = 0 {
        i >= 64 -> ()
        else -> {
            q = a[i]
            if q.x > 0 { b[i] := q with { y : 0 }; if q.y > 5 { c[i] := q with { z : 0 }; if q.z > 5 { d[i] := q; a[i] := q with { x : 0 } } } }
            again(i + 1)
        }
    }
}
fn f1(a ∈ Array(R) inout, b ∈ Array(R) inout, c ∈ Array(R) inout, d ∈ Array(R) inout) where len(a) == 64 && len(b) == 64 && len(c) == 64 && len(d) == 64 {
    loop i = 0 {
        i >= 64 -> ()
        else -> {
            q = a[i]
            if q.x > 1 { b[i] := q with { y : 1 }; if q.y > 5 { c[i] := q with { z : 1 }; if q.z > 5 { d[i] := q; a[i] := q with { x : 0 } } } }
            again(i + 1)
        }
    }
}
export fn main() {
    var a := array { record { x : 1, y : 2, z : 3, u : 0, v : 0, w : 0 } : _ ∈ 0..63 }
    var b := array { record { x : 1, y : 2, z : 3, u : 0, v : 0, w : 0 } : _ ∈ 0..63 }
    var c := array { record { x : 1, y : 2, z : 3, u : 0, v : 0, w : 0 } : _ ∈ 0..63 }
    var d := array { record { x : 1, y : 2, z : 3, u : 0, v : 0, w : 0 } : _ ∈ 0..63 }
    loop k = 0 {
        k >= 100 -> ()
        else -> {
            loop j = 0 { j >= 4 -> (); else -> {
                f0(a, b, c, d)
                f1(a, b, c, d)
                again(j + 1)
            } }
            again(k + 1)
        }
    }
    io.print(decimal(a[1].x) ++ "\n")
}
`
	asked := func() int {
		was := ir.DifferencesAsked.Get()
		if err := logicGen(t, tables); err != nil {
			t.Fatal(err)
		}
		return ir.DifferencesAsked.Get() - was
	}
	few := asked()
	if few == 0 {
		t.Error("nothing was asked, so this test sees nothing")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTableHasASize = true
	many := asked()
	ir.PlantTableHasASize = false
	t.Logf("%d differences asked, and %d with a table's", few, many)
	if many < 20*few {
		t.Errorf("with a table's change asked too, %d differences for %d: this test cannot see the rule", many, few)
	}
}

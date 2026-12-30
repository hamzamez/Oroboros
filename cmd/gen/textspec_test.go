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
	logicPlanted(t, &eval.PlantSpecOfNoText, "refused as before", all("s ++ t[i]"), "one of another sort is not built")
	logicPlanted(t, &eval.PlantSpecSortForgotten, "taken for a number", of("assert up(n) + 1 > up(n)"), "")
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

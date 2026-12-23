package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE BY A RULE IS A VALUE (ADR 0253, eval/rule.go): the graph of its rule in the state where it is bound, whatever is written after.
// Each line is such a table read after what its rule reads was written, and then, where it says `now`, the place or a function of it,
// which means what it holds when it runs.
const ruleValues = `use io

fn shifted(u, d) { array { if k < 1 { u[k] } else { u[k] + d } : k ∈ 0..3 } }

export fn main() {
    var x := 1
    t = array { x * 10 + k : k ∈ 0..3 }
    loop i = 0 {
        i >= 3 -> ()
        else -> { ignore(io.print_int(t[i])); x := x + 1; ignore(io.print_int(x)); again(i + 1) }
    }
    var p := record { a : 5, b : 6 }
    u = shifted(array { p.a + k : k ∈ 0..3 }, p.b)
    p.a := 70
    p.b := 80
    ignore(io.print_int(u[0]))
    ignore(io.print_int(u[2]))
    loop i = 0 {
        i >= 2 -> ()
        else -> { var y := 1; w = shifted(array { y + k : k ∈ 0..3 }, 100); a = w[i]; y := 50; ignore(io.print_int(a - w[i] + y)); again(i + 1) }
    }
    var c := 3
    v = array { c + k : k ∈ 0..3 }
    if x > 2 { c := 100 } else { () }
    ignore(io.print_int(v[1]))
    ignore(io.print_int(c))
    f = fn(k) { c + k }
    c := 200
    ignore(io.print_int(f(1)))
    w = array { f(k) : k ∈ 0..3 }
    c := 300
    ignore(io.print_int(w[1]))
    ignore(io.print_int(f(1)))
}
`

func TestATableByARuleIsAValue(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const want = "10 2 11 3 12 4 5 13 50 50 4 100 201 201 301"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if got, err := runOnMayFail(t, ruleValues, target); err != nil || got != want {
			t.Errorf("%s: want %s, got %s: %v", target, want, got, err)
		}
	}
	// what a buffer held before a store is in no copy, so the table is refused, and said how to keep
	buffer := func(keep string) string {
		return "use io\n\nexport fn main() {\n    var b := array { 0 : _ ∈ 0..7 }\n    b[0] := 7\n    w = " + keep + "\n    b[0] := 50\n" +
			"    ignore(io.print_int(w[0]))\n}\n"
	}
	if _, err := runOnMayFail(t, buffer("array { b[k] + 1 : k ∈ 0..3 }"), "go"); err == nil || !strings.Contains(err.Error(), "copy it with alloc") {
		t.Errorf("a rule over a buffer read after a store: want it refused, with alloc the way; got %v", err)
	}
	if got, err := runOnMayFail(t, buffer("alloc(array { b[k] + 1 : k ∈ 0..3 })"), "go"); err != nil || got != "8" {
		t.Errorf("kept by alloc it is what it was: want 8, got %s: %v", got, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRuleReadsNow = true
	got, err := runOnMayFail(t, ruleValues, "go")
	eval.PlantRuleReadsNow = false
	if err == nil && got == want {
		t.Error("with a rule's places read where the rule is, the tables should change, so the witness can fail")
	}
}

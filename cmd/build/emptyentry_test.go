package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// AN ENTRY OF A TABLE THAT HAS NONE IS NO VALUE (emptyentry-2026-12-31). A function reads its table under a guard, `if k < len(t) { t[k] … }`, and is given `array { }`: the read is in an arm that no run takes, and the compiler, which knows the table, has nothing to
// put there. It put a number, so a function over records was refused for a list that begins empty, in a claim ("a term is a record") and in code ("one arm of a choice gives a value and another record …").
const emptyEntries = `use io
use os
set State = 'open ∪ 'done(String)
set T = record { id ∈ 1..1000, in ∈ Array(Int), w ∈ State }
fn sum(t ∈ Array(Int), m ∈ T) (Int) { loop i = 0, s = m.id { i >= len(t) || i >= 9 -> s; else -> again(i + 1, s + t[i]) } }
fn added(t ∈ Array(T), w ∈ String) (Array(T)) where len(t) < 100 { n = len(t); array { if k < n { t[k] } else { record { id : 5, in : array { 6 }, w : 'done(w) } } : k ∈ 0..n } }
fn rows(t ∈ Array(Array(Int)), k ∈ 0..9) (Int) { if k < len(t) { len(t[k]) + (if len(t[k]) > 2 { t[k][1] } else { 1 }) } else { 8 } }
fn field(t ∈ Array(T), k ∈ 0..9) (Int) { if k < len(t) { u = t[k]; case u.w { 'done(w) -> { io.print_line(w); u.id }; 'open -> sum(u.in, u) } } else { 9 } }
fn with_four(t ∈ Array(T), k ∈ 0..9) (T) { if k < len(t) { t[k] with { id : 4 } } else { record { id : 3, in : array { 1, 2 }, w : 'open } } }
fn pair(t, k ∈ 0..9) { if k < len(t) { (a, b) = t[k]; a + b } else { 7 } }
export fn main() () {
    k = len(os.Args()) % 10
    t = added(array { }, if k > 8 { "a" } else { "b" })
    case t[0].w { 'open -> io.print_line("open"); 'done(w) -> io.print_line(w) }
    io.print_int(rows(array { }, k))
    io.print_int(field(array { }, k))
    io.print_int(with_four(array { }, k).in[1])
    io.print_int(pair(array { }, k))
    io.print_int(field(t, k - k))
}
`

func TestAnEmptyTablesEntryHasItsShape(t *testing.T) {
	planted.Beside(t)
	answersOn(t, emptyEntries, "b 8 9 2 7 b 5", "go", "windows")
	// that the index is one is owed as before
	const unguarded = `use io
use os
set T = record { id ∈ 1..1000, w ∈ Int }
fn f(t ∈ Array(T), k ∈ 0..9) (Int) { t[k].id }
export fn main() () { io.print_int(f(array { }, len(os.Args()) % 10)) }
`
	answersOn(t, unguarded, "!is an indexing, and k < 0 is false here", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantNothingIsANumber = true
	_, err := runOnMayFail(t, emptyEntries, "go")
	eval.PlantNothingIsANumber = false
	if err == nil || !strings.Contains(err.Error(), "record") {
		t.Errorf("an entry of nothing read as a number: %v; want a refusal that names a record", err)
	}
}

// A ROW IS ADDED TO A TABLE OF RECORDS THAT HOLD TABLES: the new row's own table is written, `in : array { 6 }`, and is no term of the logic, so the entries' set had no form, "a table of the compiler's, as a value". What is said of a choice is said of each arm under its condition.
func TestARowIsAddedToATableOfRecords(t *testing.T) {
	planted.Beside(t)
	src := func(row string) string {
		return `use io
use os
set T = record { id ∈ 1..1000, in ∈ Array(0..90) }
fn added(t ∈ Array(T)) (Array(T)) where len(t) < 100 { n = len(t); array { if k < n { t[k] } else { record { id : 5, in : ` + row + ` } } : k ∈ 0..n } }
export fn main() () {
    k = len(os.Args()) % 10
    t = added(added(array { record { id : 1, in : array { k : _ ∈ 0..k } } }))
    io.print_int(len(t) * 100 + len(t[0].in) * 10 + len(t[2].in))
}
`
	}
	answersOn(t, src("array { 6 }"), "321", "go", "windows")
	answersOn(t, src("array { 6 : _ ∈ 0..2 }"), "323", "go")
	answersOn(t, src("array { 91 }"), "!does not establish that its result is in Array(record", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantStaticArmUndecided = true
	answersOn(t, src("array { 6 }"), "!a table of the compiler's, as a value", "go")
	eval.PlantStaticArmUndecided = false
	eval.PlantOneArmsSetOwed = true
	answersOn(t, src("array { 91 }"), "321", "go")
	eval.PlantOneArmsSetOwed = false
}

// A QUANTIFIER IN A PROGRAM'S CONDITION is refused in the program's words: `#exists is not bound` named what no program writes.
func TestAQuantifierIsNoCondition(t *testing.T) {
	planted.Beside(t)
	src := func(q string) string {
		return "use io\nfn f(t ∈ Array(Int)) (Bool) { if " + q + " k ∈ 0..len(t) - 1 : t[k] == 3 { true } else { false } }\nexport fn main() () { io.print_int(if f(array { 1, 3 }) { 1 } else { 0 }) }\n"
	}
	for _, q := range []string{"∃", "∀"} {
		answersOn(t, src(q), "!`"+q+" … : φ` is a formula", "go")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantQuantifierUnbound = true
	answersOn(t, src("∃"), "!#exists is not bound", "go")
	eval.PlantQuantifierUnbound = false
}

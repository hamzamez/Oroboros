package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A FAMILY'S MEMBERS RUN (core/family.go): a list of texts, one of integers and one of records by one `add`, a table searched, and a function of each element, on every target.
func TestOneListIsOfEachSet(t *testing.T) {
	t.Parallel()
	answersOn(t, `use io
use int
use time
set List(S) = record { t ∈ Array(S), n ∈ Nat }
set P = record { a ∈ 0..9, b ∈ String }
fn put(S, t ∈ Array(S) inout, n ∈ Nat inout, x ∈ S) () where n < len(t) ensure n' == n + 1 && t'[n] == x { t[n] := x; n := n + 1 }
fn add(S, l ∈ List(S) inout, x ∈ S) () where l.n < len(l.t) ensure l'.n == l.n + 1 { put(l.t, l.n, x) }
fn find(S, t ∈ Array(S), x ∈ S) (r ∈ Option(Nat)) { loop i = 0 { i >= len(t) -> 'none; t[i] == x -> 'some(i); else -> again(i + 1) } }
fn each(S, T, t ∈ Array(S), f ∈ fn(x ∈ S) (T) pure) (r ∈ Array(T)) ensure len(r) == len(t) { alloc(array { f(t[k]) : k ∈ 0..len(t) - 1 }) }
fn at(r ∈ Option(Nat)) (Int) { case r { 'some(i) -> i; 'none -> 99 } }
export fn main() () {
    k = if time.unix() < 0 { 4 } else { 3 }
    var l := record { t : array { "" : _ ∈ 0..4 }, n : 0 }
    add(l, "x")
    add(String, l, int.decimal(k))
    var m := record { t : array { 0 : _ ∈ 0..4 }, n : 0 }
    add(0..9, m, k)
    add(Int, m, k * 1000)
    var r := record { t : array { record { a : 0, b : "" } : _ ∈ 0..2 }, n : 0 }
    add(r, record { a : k, b : "p" })
    p = r.t[0]
    u = each(Int, String, alloc(m.t), fn(x) { int.decimal(x + 1) })
    io.print_line(int.decimal(at(find(String, alloc(l.t), "3"))) ++ " " ++ int.decimal(at(find(alloc(m.t), 7))) ++ " " ++ int.decimal(m.t[1]) ++ " " ++ p.b ++ int.decimal(p.a) ++ " " ++ u[0] ++ " " ++ int.decimal(l.n + m.n + r.n))
}
`, "1 99 3000 p3 4 5", "go", "windows", "browser")
}

// THE SORT IS OF ANY SET (lib/sort.oro), proven once at texts for every sort of rows (eval/family.go's free): a table of texts, and one of records, sorted by an order on them.
func TestASortIsOfAnySet(t *testing.T) {
	planted.Beside(t)
	const (
		texts = `use sort
use order
use io
export fn main() () {
    r = sort.by(array { "pear", "fig", "apple", "fig" }, fn(x, y) { order.compare_strings(x, y) })
    p = sort.places(array { "pear", "fig", "apple", "fig" }, fn(x, y) { order.compare_strings(x, y) })
    loop i = 0 { i >= len(r) -> (); else -> { io.print_line(r[i]); io.print_int(p[i]); again(i + 1) } }
}`
		rows = `use sort
use io
set Person = record { name ∈ String, born ∈ 1900..2100 }
export fn main() () {
    t = array { record { name : "Ada", born : 1915 }, record { name : "Kurt", born : 1906 }, record { name : "Emmy", born : 1982 }, record { name : "Alan", born : 1906 } }
    r = sort.by(t, fn(x, y) { x.born - y.born })
    loop i = 0 { i >= len(r) -> (); else -> { io.print_line(r[i].name); again(i + 1) } }
}`
		ranges = `use sort
use io
set Row = record { a ∈ 0..9, s ∈ String }
fn below(t ∈ Array(Row)) (Int) where len(t) > 0 { r = sort.by(Row, t, fn(x, y) { x.a - y.a }); q = r[0].a; assert q <= 9; q }
export fn main() () { io.print_int(below(array { record { a : 7, s : "x" }, record { a : 3, s : "y" } })) }`
		into = `fn f(S, T, x ∈ T) (S) { x }
set P = record { a ∈ 0..9, b ∈ Int }
set Q = record { a ∈ 0..99, b ∈ Int }
export fn g(n ∈ 0..99) (Int) { r = f(P, Q, record { a : n, b : 1 }); r.a }
export fn main() () { ignore(g(3)) }`
	)
	answersOn(t, texts, "apple 2 fig 1 fig 3 pear 0", "go", "browser", "windows")
	answersOn(t, rows, "Kurt Alan Ada Emmy", "go", "browser", "windows")
	answersOn(t, strings.Replace(rows, "x.born - y.born", "x.born + y.born", 1), "!is false at a call", "go")
	answersOn(t, into, "!f(record", "go")
	answersOn(t, ranges, "3", "go")
	if !planted.Due(t) {
		return
	}
	eval.PlantElementsAreIntegers = true
	answersOn(t, texts, "!a loop's invariant does not hold on entry", "go")
	eval.PlantElementsAreIntegers = false
	eval.PlantEachSortProven = true
	answersOn(t, rows, "!a term is a", "go")
	eval.PlantEachSortProven = false
	eval.PlantFreeProofOfRanges = true
	defer func() { eval.PlantFreeProofOfRanges = false }()
	if refusedFor(t, into, "go", "f(record") {
		t.Error("a row of a wider set proven by texts, which have no range: refused all the same, so the fault shows nothing")
	}
}

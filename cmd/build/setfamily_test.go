package build

import (
	"testing"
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
fn add(S, l ∈ List(S) inout, x ∈ S) () where l.n < len(l.t) ensure l'.n == l.n + 1 { put(S, l.t, l.n, x) }
fn find(S, t ∈ Array(S), x ∈ S) (r ∈ Option(Nat)) { loop i = 0 { i >= len(t) -> 'none; t[i] == x -> 'some(i); else -> again(i + 1) } }
fn each(S, T, t ∈ Array(S), f ∈ fn(x ∈ S) (T) pure) (r ∈ Array(T)) ensure len(r) == len(t) { alloc(array { f(t[k]) : k ∈ 0..len(t) - 1 }) }
fn at(r ∈ Option(Nat)) (Int) { case r { 'some(i) -> i; 'none -> 99 } }
export fn main() () {
    k = if time.unix() < 0 { 4 } else { 3 }
    var l := record { t : array { "" : _ ∈ 0..4 }, n : 0 }
    add(String, l, "x")
    add(String, l, int.decimal(k))
    var m := record { t : array { 0 : _ ∈ 0..4 }, n : 0 }
    add(0..9, m, k)
    add(Int, m, k * 1000)
    var r := record { t : array { record { a : 0, b : "" } : _ ∈ 0..2 }, n : 0 }
    add(P, r, record { a : k, b : "p" })
    p = r.t[0]
    u = each(Int, String, alloc(m.t), fn(x) { int.decimal(x + 1) })
    io.print_line(int.decimal(at(find(String, alloc(l.t), "3"))) ++ " " ++ int.decimal(at(find(Int, alloc(m.t), 7))) ++ " " ++ int.decimal(m.t[1]) ++ " " ++ p.b ++ int.decimal(p.a) ++ " " ++ u[0] ++ " " ++ int.decimal(l.n + m.n + r.n))
}
`, "1 99 3000 p3 4 5", "go", "windows", "browser")
}

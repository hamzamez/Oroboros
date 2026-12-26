package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A PRODUCT STANDS WHERE A RECORD DOES (ADR 0300): it is one labelled by place. In another product, at a definition's parameter, in a constructor, in a map and in a message it was refused, "a product is an ELEMENT type" and "is not a type", where a record of the same parts was taken.
func TestAProductStandsWhereARecordDoes(t *testing.T) {
	planted.Beside(t)
	on := []string{"go", "windows"}
	const head = "use os\nuse io\n"
	main := func(e string) string {
		return "export fn main() () { k = len(os.Args()) % 2; ignore(io.print_int(" + e + ")) }\n"
	}
	cases := []struct{ what, src, want string }{
		{"at a parameter, one in another", head + "fn g(m ∈ ((0..9, 0..9), 0..9)) (Int) { (q, n) = m; (a, b) = q; a * 100 + b * 10 + n }\n" + main("g(((k, 7), 3))"), "173"},
		{"a record in one", head + "set P = record { a ∈ 0..9, b ∈ 0..9 }\nfn g(m ∈ (P, 0..9)) (Int) { (q, n) = m; q.a * 100 + q.b * 10 + n }\n" + main("g((record { a : k, b : 5 }, 3))"), "153"},
		{"one in a constructor of two", head + "set M = 'ask((String, 0..9), 0..1) ∪ 'stop\nfn g(m ∈ M) (Int) { case m { 'ask(q, n) -> { (s, d) = q; d * 10 + n }; 'stop -> 0 } }\n" + main("g('ask((\"a\", 4), k)) + g('stop)"), "41"},
		{"a map's values", head + "fn g(m ∈ Map(Int, (0..9, 0..9)), at ∈ Int) (Int) { case m[at] { 'some(p) -> { (a, b) = p; a * 10 + b }; 'none -> 7 } }\n" +
			main("{ var m := map(4); m[k] := (k, 6); g(m, 1) * 10 + g(m, 2) }"), "167"},
		{"a table's entries, answered", head + "fn made(n ∈ 0..1) (Array(((0..9, 0..5), 0..9))) { array { ((i, i + n), i * i) : i ∈ 0..3 } }\n" + main("{ t = made(k); (q, s) = t[2]; (a, b) = q; a * 100 + b * 10 + s }"), "234"},
		{"a message", head + "set Reply = 'said((0..9, 0..9), 0..9) ∪ 'no\nset To = 'ask((0..8, 0..9), Address(Reply)) ∪ 'stop\nfn w() () receive To { receive { 'ask(q, back) -> { (a, b) = q; send(back, 'said((a + 1, b), 5)) }; 'stop -> () } }\n" +
			"export fn main() () receive Reply {\n    k = len(os.Args()) % 2\n    send(start(w()), 'ask((k, 8), self))\n    receive { 'said(q, n) -> { (a, b) = q; ignore(io.print_int(a * 100 + b * 10 + n)) }; 'no -> () }\n}\n", "285"},
		{"each part owed its set", head + "fn g(m ∈ ((Int, 0..9), Int)) (Int) { 1 }\n" + main("g(((1, 10 + k), 3))"), "!0..9"},
		{"each part answered owed its", head + "fn g(n ∈ 0..9) (((0..9, 0..5), Int)) { ((n, n), n) }\n" + main("{ (q, n) = g(k); n }"), "!does not establish"},
	}
	for _, c := range cases {
		if c.want[0] == '!' {
			answersOn(t, c.src, c.want, "go")
			continue
		}
		answersOn(t, c.src, c.want, on...)
		answersOn(t, strings.Replace(strings.Replace(c.src, "len(os.Args()) % 2", "1", 1), "use os\n", "", 1), c.want, "browser") // which has no arguments
	}
	if !planted.Due(t) {
		return
	}
	for _, i := range []int{0, 3} {
		withFault(t, &core.PlantProductIsAnElement, cases[i].src, cases[i].want, "go")
	}
}

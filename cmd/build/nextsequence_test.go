package build

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A SEQUENCE (lib/next/sequence) IS WHAT WAS PUT INTO IT: random pushes, pops, cuts and changes on a sequence of texts, one of records and one of numbers at once, held to a slice of Go's. Of texts nothing is proven (sequence-2026-12-26 §3),
// so here is where it is asked.
const sequenceProgram = `use next/sequence
use io
` + drawing + `
export fn main() {
    a = sequence.new("")
    b = sequence.new(0)
    c = sequence.new(record { x : 0, s : "" })
    loop i = 0, s0 = SEED invariant 0 <= i && a.ok() && b.ok() && c.ok() && a.size() == b.size() && b.size() == c.size() {
        i >= 4000 -> ()
        else -> {
            s = next(s0)
            n = a.size()
            what = s / 64 % 100
            k = next(s) / 64 % (n + 1)
            put = fn(x) { a.push(decimal(x)); b.push(x); c.push(record { x : x * 3, s : "r" ++ decimal(x) }) }
            if what < 70 { put(s) } else if what < 80 { if n > 0 { io.print_line(a.at(0)); x = b.pop(); y = a.pop(); z = c.pop(); io.print_line(decimal(x) ++ " " ++ y ++ " " ++ z.s) } else { () } }
            else if what < 81 { a.cut(k); b.cut(k); c.cut(k) }
            else if k < n { a.set(k, "at " ++ decimal(i)); b.set(k, i); c.set(k, record { x : i, s : a.at(n - 1 - k) }) } else { () }
            again(i + 1, next(s))
        }
    }
    t = a.table()
    u = b.table()
    v = c.table()
    loop i = 0 invariant 0 <= i { i >= len(t) || i >= len(u) || i >= len(v) -> (); else -> { io.print_line(t[i] ++ " " ++ decimal(u[i]) ++ " " ++ decimal(v[i].x) ++ " " ++ v[i].s); again(i + 1) } }
    io.print_line(decimal(len(t)) ++ " " ++ decimal(len(u)) ++ " " ++ decimal(len(v)))
}
`

func TestASequenceIsWhatWasPutIntoIt(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	type rec struct {
		x int64
		s string
	}
	var a []string
	var b []int64
	var c []rec
	var want strings.Builder
	s0 := seed
	next := func(s int64) int64 { return s * 48271 % 2147483647 }
	for i := range int64(4000) {
		s := next(s0)
		s0 = next(s)
		n := int64(len(a))
		what, k := s/64%100, s0/64%(n+1)
		switch {
		case what < 70:
			a, b, c = append(a, fmt.Sprint(s)), append(b, s), append(c, rec{3 * s, "r" + fmt.Sprint(s)})
		case what < 80:
			if n > 0 {
				fmt.Fprintln(&want, a[0]) // often, for the first is what a table that grows badly loses, and a cut soon has another in its place
				fmt.Fprintln(&want, b[n-1], a[n-1], c[n-1].s)
				a, b, c = a[:n-1], b[:n-1], c[:n-1]
			}
		case what < 81:
			a, b, c = a[:k], b[:k], c[:k]
		case k < n:
			a[k], b[k] = fmt.Sprint("at ", i), i
			c[k] = rec{i, a[n-1-k]}
		}
	}
	for i := range a {
		fmt.Fprintln(&want, a[i], b[i], c[i].x, c[i].s)
	}
	fmt.Fprintln(&want, len(a), len(b), len(c))
	src := strings.ReplaceAll(sequenceProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "sequence.oro",
		[2]string{"if i < q.size { q.items[i] } else { e }", "if i > 0 && i < q.size { q.items[i] } else { e }"}, // these three are in what both layers do: where a header is, its `ensure` refuses them (TestASequenceKeepsWhatWasThere)
		[2]string{"q.size := one(q.size - 1, q.size); q.items[q.size] }", "q.size := one(q.size - 1, q.size); q.items[0] }"},
		[2]string{"fn alone(q) { alloc(array { q.items[k]", "fn alone(q) { alloc(array { q.items[q.size - 1 - k]"},
		[2]string{"cut : fn(k) { q.size := upto(k, q.size) }", "cut : fn(k) { ignore(upto(k, q.size)) }"},
		[2]string{"set : fn(k, x) { q.items[one(k, q.size)] := x }", "set : fn(k, x) { q.items[one(k, q.size) / 2] := x }"})
}

// sequenceDoubled proves what is in its sequence as it grows, by what `push` promises.
const sequenceDoubled = `use next/sequence
use io
use time
fn doubled(w ∈ Array(Int)) (r ∈ Array(Int)) ensure len(r) == len(w) && (∀ k ∈ 0..len(w) - 1 : r[k] == 2 * w[k]) {
    var q := record { items : array { 0 : _ ∈ 0..3 }, size : 0 }
    loop i = 0 invariant 0 <= i && i <= len(w) && q.size == i && (∀ k ∈ 0..i - 1 : q.items[k] == 2 * w[k]) { i >= len(w) -> (); else -> { sequence.push(q, 2 * w[i]); again(i + 1) } }
    sequence.push(q, 7)
    x = sequence.pop(Int, q)
    assert x == 7
    sequence.table(q)
}
export fn main() { r = doubled(array { time.now() mod 2 + 2 * k : k ∈ 0..99 }); io.print_line(decimal(r[99] / 4)) }
`

// What is asked of a place that is not there is refused, texts and numbers alike; and what is proven once of numbers is known to who lends a sequence.
func TestASequenceAsksForWhatIsThere(t *testing.T) {
	t.Parallel()
	within := func(body string) string {
		return "use next/sequence\nuse io\nuse time\nexport fn main() {\n    q = sequence.new(\"\")\n    q.push(\"a\")\n    " + body + "\n}\n"
	}
	refusedWith(t, "the first", within("io.print_line(q.at(0))"), nil, "")
	refusedWith(t, "one past the last", within("io.print_line(q.at(1))"), nil, "one requires k < n")
	refusedWith(t, "one taken off", within("q.cut(0)\n        io.print_line(q.at(0))"), nil, "one requires k < n")
	refusedWith(t, "the last of none", within("q.cut(0)\n        io.print_line(q.pop())"), nil, "one's parameter k is declared in Nat")
	refusedWith(t, "more kept than there are", within("q.cut(2)\n        io.print_line(\"\")"), nil, "upto requires k <= n")
	refusedWith(t, "a place that is unknown", within("k = time.now()\n        io.print_line(q.at(k))"), nil, "one")

	client := sequenceDoubled
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, client, target); err != nil || got != "99" {
			t.Errorf("%s: %v, %q", target, err, got)
		}
	}
	refusedWith(t, "a claim that is false", strings.Replace(client, "assert x == 7", "assert x == 8", 1), nil, "assert")
}

// AND WHAT IS PROVEN OF IT IS PROVEN OF ANY SET'S: `push`, `pop` and `table`, given a set or left to find it, of texts, of records and of numbers.
func TestASequenceIsOfAnySet(t *testing.T) {
	t.Parallel()
	const src = `use io
use int
use next/sequence
use time
set P = record { a ∈ 0..9, b ∈ String }
fn both(q ∈ sequence.Sequence(String) inout, x ∈ String, y ∈ String) () ensure q'.size == q.size + 2 && q'.items[q.size] == x && q'.items[q.size + 1] == y { sequence.push(q, x); sequence.push(q, y) }
fn back(n ∈ 0..9, x ∈ String) (r ∈ Bool) ensure r == true { var q := record { items : array { "" : _ ∈ 0..0 }, size : 0 }; both(q, x, int.decimal(n)); y = sequence.pop(String, q); z = sequence.pop(String, q); z == x }
export fn main() () {
  k = if time.unix() < 0 { 4 } else { 3 }
  var q := record { items : array { "" : _ ∈ 0..1 }, size : 0 }
  loop i = 0 invariant 0 <= q.size && q.size <= len(q.items) && len(q.items) <= 2^30 + 16 {
    i >= 40 -> (); else -> { sequence.push(q, int.decimal(i * k)); again(i + 1) } }
  io.print_line(sequence.pop(String, q))
  io.print_line(int.decimal(len(sequence.table(q))))
  var r := record { items : array { record { a : 0, b : "" } : _ ∈ 0..0 }, size : 0 }
  sequence.push(P, r, record { a : k, b : "x" })
  sequence.push(P, r, record { a : k + 1, b : "y" })
  p = sequence.pop(P, r)
  var b := record { items : array { false : _ ∈ 0..0 }, size : 0 }
  sequence.push(b, k == 3)
  sequence.push(b, k == 4)
  io.print_line(p.b ++ int.decimal(p.a) ++ (if back(k, "q") && sequence.table(b)[0] { " same" } else { "" }))
}
`
	answersOn(t, src, "117 39 y4 same", "go", "windows", "browser")
	answersOn(t, strings.Replace(src, "z == x", "y == x", 1), "!does not establish its `ensure`", "go")
	answersOn(t, strings.Replace(src, "sequence.push(P, r, record { a : k, b", "sequence.push(P, r, record { a : k + 9, b", 1), "!`next/sequence`.push(record { a ∈ 0..9, b ∈ String })'s parameter x.a is in 0..9", "go")
}

// WHAT `push`, `pop` AND `table` PROMISE, EACH PART OF IT, IS PROVEN, AND A SEQUENCE IS ONE THING: a sequence that says it has more than there is room for is refused where it is lent.
func TestASequenceKeepsWhatWasThere(t *testing.T) {
	planted.Beside(t)
	more := strings.Replace(sequenceDoubled, "    sequence.push(q, 7)\n", "    q.size := len(q.items) + 1\n    sequence.push(q, 7)\n", 1)
	refusedWith(t, "more in it than there is room for", more, nil, "push(Int) requires q ∈ set { q ∈ record { items ∈ Array(Int), size ∈ Nat } : q.size <= len(q.items)")
	if !planted.Due(t) {
		return
	}
	b, err := os.ReadFile("../../lib/next/sequence.oro")
	if err != nil {
		t.Fatal(err)
	}
	refusedWith(t, "the library as it is", sequenceDoubled, map[string]string{"sequence": string(b)}, "")
	const mine = "the body does not establish its `ensure`"
	const once = "use next/sequence\nuse io\nuse time\nexport fn main() {\n    var q := record { items : array { 0 : _ ∈ 0..3 }, size : 0 }\n    sequence.push(Int, q, time.now())\n    x = sequence.pop(Int, q)\n    io.print_int(x + len(sequence.table(q)))\n}\n"
	refusedWith(t, "one push, one pop", once, map[string]string{"sequence": string(b)}, "")
	for _, f := range [][3]string{
		{"if i < q.size { q.items[i] } else { e }", "if i > 0 && i < q.size { q.items[i] } else { e }", mine},   // the first is lost as the table grows
		{"    q.items[q.size] := x\n", "    q.items[0] := x\n", mine},                                           // x in another's place
		{"    q.size := q.size + 1\n", "    q.size := q.size + 0\n", mine},                                      // and not counted
		{"0..2 * q.size + 15 }", "0..4 * q.size + 15 }", mine},                                                  // a table longer than a Sequence's may be
		{"q.size); q.items[q.size] }", "q.size); q.items[0] }", mine},                                           // another than the last
		{"q.size); q.items[q.size] }", "q.size); x = q.items[q.size]; q.items[0] := x; x }", mine},              // the last, and the first is changed
		{"fn alone(q) { alloc(array { q.items[k]", "fn alone(q) { alloc(array { q.items[q.size - 1 - k]", mine}, // backwards
	} {
		if n := strings.Count(string(b), f[0]); n != 1 {
			t.Fatalf("sequence.oro has %q %d times, and the fault changes it once", f[0], n)
		}
		refusedWith(t, f[1]+" for "+f[0], once, map[string]string{"sequence": strings.Replace(string(b), f[0], f[1], 1)}, f[2])
	}
}

// Two sequences that grow in one loop, of which only one is said to be `ok`: how long the other is follows of what `push` does, and Windows, where a table's bytes are counted in the word, has to know it. Refused with `n = q.size`
// written in put, and examples/files/copy.oro with it (listone-2026-12-29).
func TestTwoSequencesGrowInALoop(t *testing.T) {
	t.Parallel()
	answersOn(t, `use io
use os
use next/sequence
export fn main() () {
    q = sequence.new(0)
    w = sequence.new(0)
    w.push(len(os.Args()) + 30)
    loop more = true invariant w.ok() { !more || w.size() < 1 -> (); else -> { x = w.pop(); if x > 0 { w.push(x - 1) } else { () }; q.push(7); again(true) } }
    io.print_int(len(q.table()))
}
`, "32", "windows", "go")
}

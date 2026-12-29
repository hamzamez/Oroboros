package build

import (
	"fmt"
	"strings"
	"testing"
)

// A LIST (lib/next/list) IS WHAT WAS PUT INTO IT: random pushes, pops, cuts and changes on a list of texts, one of records and one of numbers at once, held to a slice of Go's. Of texts nothing is proven (list-2026-12-26 §3),
// so here is where it is asked.
const listProgram = `use next/list
use io
` + drawing + `
export fn main() {
    a = list.new("")
    b = list.new(0)
    c = list.new(record { x : 0, s : "" })
    loop i = 0, s0 = SEED invariant 0 <= i && a.ok() && b.ok() && c.ok() && a.size() == b.size() && b.size() == c.size() {
        i >= 4000 -> ()
        else -> {
            s = next(s0)
            n = a.size()
            what = s / 64 % 100
            k = next(s) / 64 % (n + 1)
            put = fn(x) { a.push(decimal(x)); b.push(x); c.push(record { x : x * 3, s : "r" ++ decimal(x) }) }
            if what < 70 { put(s) } else if what < 80 { if n > 0 { x = b.pop(); y = a.pop(); z = c.pop(); io.print_line(decimal(x) ++ " " ++ y ++ " " ++ z.s) } else { () } }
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

func TestAListIsWhatWasPutIntoIt(t *testing.T) {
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
	src := strings.ReplaceAll(listProgram, "SEED", fmt.Sprint(seed))
	relateHolds(t, src, want.String(), "list.oro",
		[2]string{"if i < n { t[i] } else { e }", "if i > 0 && i < n { t[i] } else { e }"}, // the numbers' `ensure` refuses it too, where it is read
		[2]string{"pop : fn() { n := one(n - 1, n); t[n] }", "pop : fn() { n := one(n - 1, n); t[0] }"},
		[2]string{"cut : fn(k) { n := upto(k, n) }", "cut : fn(k) { ignore(upto(k, n)) }"},
		[2]string{"set : fn(k, x) { t[one(k, n)] := x }", "set : fn(k, x) { t[one(k, n) / 2] := x }"},
		[2]string{"table : fn() { alloc(array { t[k]", "table : fn() { alloc(array { t[n - 1 - k]"})
}

// What is asked of a place that is not there is refused, texts and numbers alike; and what is proven once of numbers is known to who lends the two cells.
func TestAListAsksForWhatIsThere(t *testing.T) {
	t.Parallel()
	within := func(body string) string {
		return "use next/list\nuse io\nuse time\nexport fn main() {\n    l = list.new(\"\")\n    l.push(\"a\")\n    " + body + "\n}\n"
	}
	refusedWith(t, "the first", within("io.print_line(l.at(0))"), nil, "")
	refusedWith(t, "one past the last", within("io.print_line(l.at(1))"), nil, "one requires k < n")
	refusedWith(t, "one taken off", within("l.cut(0)\n        io.print_line(l.at(0))"), nil, "one requires k < n")
	refusedWith(t, "the last of none", within("l.cut(0)\n        io.print_line(l.pop())"), nil, "one's parameter k is declared in Nat")
	refusedWith(t, "more kept than there are", within("l.cut(2)\n        io.print_line(\"\")"), nil, "upto requires k <= n")
	refusedWith(t, "a place that is unknown", within("k = time.now()\n        io.print_line(l.at(k))"), nil, "one")

	client := `use next/list
use io
use time
fn doubled(w ∈ Array(Int)) (r ∈ Array(Int)) ensure len(r) == len(w) && (∀ k ∈ 0..len(w) - 1 : r[k] == 2 * w[k]) {
    var t := array { 0 : _ ∈ 0..3 }
    var n := 0
    loop i = 0 invariant 0 <= i && i <= len(w) && n == i && n <= len(t) && (∀ k ∈ 0..i - 1 : t[k] == 2 * w[k]) { i >= len(w) -> (); else -> { list.push(t, n, 2 * w[i]); again(i + 1) } }
    list.push(t, n, 7)
    x = list.pop(t, n)
    assert x == 7
    list.table(t, n)
}
export fn main() { r = doubled(array { time.now() mod 2 + 2 * k : k ∈ 0..99 }); io.print_line(decimal(r[99] / 4)) }
`
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, client, target); err != nil || got != "99" {
			t.Errorf("%s: %v, %q", target, err, got)
		}
	}
	refusedWith(t, "a claim that is false", strings.Replace(client, "assert x == 7", "assert x == 8", 1), nil, "assert")
}

// AND WHAT IS PROVEN OF IT IS PROVEN OF ANY SET'S: `push`, `pop` and `table`, given a set or left to find it, of texts, of records and of numbers.
func TestAListIsOfAnySet(t *testing.T) {
	t.Parallel()
	const src = `use io
use int
use next/list
use time
set P = record { a ∈ 0..9, b ∈ String }
fn back(n ∈ 0..9, x ∈ String) (r ∈ Bool) ensure r == true { var t := array { "" : _ ∈ 0..0 }; var s := 0; list.push(t, s, x); list.push(t, s, int.decimal(n)); y = list.pop(t, s); z = list.pop(t, s); z == x }
export fn main() () {
  k = if time.unix() < 0 { 4 } else { 3 }
  var t := array { "" : _ ∈ 0..1 }
  var n := 0
  loop i = 0 invariant n <= len(t) && len(t) <= 2^30 + 16 && 0 <= n {
    i >= 40 -> (); else -> { list.push(t, n, int.decimal(i * k)); again(i + 1) } }
  io.print_line(list.pop(t, n))
  io.print_line(int.decimal(len(list.table(t, n))))
  var r := array { record { a : 0, b : "" } : _ ∈ 0..0 }
  var m := 0
  list.push(P, r, m, record { a : k, b : "x" })
  list.push(P, r, m, record { a : k + 1, b : "y" })
  p = list.pop(P, r, m)
  io.print_line(p.b ++ int.decimal(p.a) ++ (if back(k, "q") { " same" } else { "" }))
}
`
	answersOn(t, src, "117 39 y4 same", "go", "windows", "browser")
	answersOn(t, strings.Replace(src, "z == x", "y == x", 1), "!does not establish its `ensure`", "go")
	answersOn(t, strings.Replace(src, "list.push(P, r, m, record { a : k, b", "list.push(P, r, m, record { a : k + 9, b", 1), "!`next/list`.push(record { a ∈ 0..9, b ∈ String })'s parameter x.a is in 0..9", "go")
}

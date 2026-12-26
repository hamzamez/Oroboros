package build

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT A LIBRARY'S HEADER DID NOT ASK, AND NOW DOES: a matrix with another's shape, the least of nothing, the fourth of one, the thirty-first of February. Each was taken and answered something (libaudit-2026-12-26). The programs beside them, one word away, are taken.
func TestALibraryAsksForWhatItAnswersOf(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("refuses programs")
	}
	matrix := func(a, b, what string) string {
		return `use next/matrix
use io
R = matrix.ring(0, 1, fn(a, b) { (a + b) mod 97 }, fn(a, b) { a * b mod 97 })
export fn main() {
    a = matrix.of(` + a + `, fn(i, j) { i + j })
    b = matrix.of(` + b + `, fn(i, j) { i + 2 * j })
    ignore(io.print_line(decimal(matrix.at(` + what + `, 0, 0))))
}
`
	}
	heap := func(at string) string {
		return "use next/heap\nuse io\nexport fn main() { heap.with(4, 50, fn(x, y) { x - y }, fn(q) { q.push(7); " + at + "ignore(io.print_line(decimal(q.least()))) }) }\n"
	}
	ring := func(k string) string {
		return "use next/ring\nuse io\nexport fn main() { ring.with(4, fn(q) { q.put(5); q.put(6); ignore(io.print_line(decimal(q.nth(" + k + ")))) }) }\n"
	}
	day := func(d string) string {
		return "use next/calendar\nuse io\nexport fn main() { ignore(io.print_line(decimal(calendar.days(2026, 2, " + d + ")))) }\n"
	}
	for _, c := range []struct{ what, src, why string }{
		{"two by three times three by two", matrix("2, 3", "3, 2", "matrix.times(R, a, b)"), ""},
		{"two by three times two by three", matrix("2, 3", "2, 3", "matrix.times(R, a, b)"), "times requires a.cols == b.rows"},
		{"a sum of one shape", matrix("2, 3", "2, 3", "matrix.plus(R, a, b)"), ""},
		{"a sum of two shapes", matrix("2, 3", "3, 2", "matrix.plus(R, a, b)"), "plus requires a.rows == b.rows"},
		{"a power of one that is not square", matrix("2, 3", "2, 3", "matrix.power(R, a, 3)"), "power requires m.rows == m.cols"},
		{"the least of one", heap(""), ""},
		{"the least of none", heap("ignore(q.pop()); "), "top requires 0 < n"},
		{"the second of two", ring("1"), ""},
		{"the third of two", ring("2"), "one requires k < n"},
		{"the 28th of February", day("28"), ""},
		{"the 31st of February", day("31"), "days requires d <= "},
	} {
		refusedWith(t, c.what, c.src, nil, c.why)
	}
}

// WHAT THE HEADERS NOW SAY IS READ WITHOUT THE BODIES, and is refused where it is false: a moment is its date's, a question's yes is a day there is, a shuffled order holds each number once, letters are so many.
func TestWhatALibraryNowSaysIsProven(t *testing.T) {
	planted.Beside(t)
	const (
		moments = "use next/calendar\nuse time\nfn back(t ∈ Int) (r ∈ Int) where calendar.FIRST <= t && t <= calendar.LAST ensure r == t { calendar.moment(calendar.of(t)) }\nexport fn main() { ignore(back(time.unix())) }\n"
		orders  = "use next/random\nuse sort\nuse time\nfn hand(n ∈ 1..52) (p ∈ Array(Int)) ensure len(p) == n && (∀ k ∈ 0..n - 1 : p[k] < n) && (∀ x ∈ 0..n - 1 : sort.count(p, n, x) == 1) { (p, s) = random.order(n, random.seed(7)); p }\nexport fn main() { ignore(len(hand(1 + time.now() mod 52))) }\n"
	)
	for _, c := range []struct{ what, src, why string }{
		{"a moment there and back", moments, ""},
		{"a moment there and back is one more", strings.Replace(moments, "ensure r == t ", "ensure r == t + 1 ", 1), "does not establish"},
		{"each number once", orders, ""},
		{"each number twice", strings.Replace(orders, "x) == 1)", "x) == 2)", 1), "does not establish"},
	} {
		refusedWith(t, c.what, c.src, nil, c.why)
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct{ what, file, old, new, src string }{
		{"every hundredth year a leap one", "calendar.oro", "(y % 100 != 0 || y % 400 == 0) }", "(y % 100 != 0 || y % 200 == 0) }", moments},
		{"a minute of 61 seconds", "calendar.oro", "second : r / 1000 % 60", "second : r / 1000 % 61", moments},
		{"an order from 1", "random.oro", "var p := array { i : i ∈ 0..n - 1 }", "var p := array { i + 1 : i ∈ 0..n - 1 }", orders},
	} {
		if p, err := nextProgram(t, changedLibrary(t, f.file, f.old, f.new), f.src, "go"); err == nil {
			t.Errorf("%s is taken, and answers %q", f.what, p())
		} else if !strings.Contains(err.Error(), "does not") {
			t.Errorf("%s is refused, and not for its claim: %v", f.what, err)
		}
	}
}

// IN THE ORDER OF THEIR TEXTS MOMENTS ARE IN THE ORDER OF TIME, as the calendar says: 3,000 pairs, most of them near each other, beside Go's own texts of them.
func TestTextsOfMomentsAreInTheOrderOfTime(t *testing.T) {
	t.Parallel()
	const n = 3000
	seed := 1 + uint64(planted.Seed(t))%2147483645
	src := strings.ReplaceAll(`use next/calendar
use io
use order
use os
fn draw(x ∈ 1..2147483646) (1..2147483646) { y = 48271 * x % 2147483647; if y < 1 { 1 } else { y } }
export fn main() {
    loop i = 0, x = SEED + len(os.Args()) mod 2, bad = 0 invariant 0 <= i && 0 <= bad && bad <= i {
        i >= 3000 -> ignore(io.print_line(decimal(bad)))
        else -> {
            y = draw(x)
            z = draw(y)
            t = calendar.FIRST + y * 100000
            u = t + z / 7 % (case i % 3 { 0 -> 3000; 1 -> 90000000; _ -> 40000000000 })
            a = calendar.text(calendar.of(t))
            b = calendar.text(calendar.of(u))
            if i < 5 { ignore(io.print_line(a ++ "|" ++ b)) } else { () }
            // of two in one second the texts are the same
            c = order.compare_strings(a, b)
            same = (t - calendar.FIRST) / 1000 == (u - calendar.FIRST) / 1000
            again(i + 1, z, if c > 0 || (c == 0) != same { bad + 1 } else { bad })
        }
    }
}
`, "SEED", fmt.Sprint(seed))
	p, err := nextProgram(t, "../../lib", src, "go")
	if err != nil {
		t.Fatal(err)
	}
	x := int64(seed + 1)
	draw := func(x int64) int64 { return max(1, 48271*x%2147483647) }
	want := ""
	for i := range 5 {
		y := draw(x)
		z := draw(y)
		at := -11644473600000 + y*100000
		u := at + z/7%[]int64{3000, 90000000, 40000000000}[i%3]
		want += time.UnixMilli(at).UTC().Format(time.DateTime) + "|" + time.UnixMilli(u).UTC().Format(time.DateTime) + "\n"
		x = z
	}
	if got := p(); got != want+"0\n" {
		t.Errorf("from %d: %q, want %q and no pair out of order", seed, got, want)
	}
}

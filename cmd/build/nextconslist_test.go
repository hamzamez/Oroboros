package build

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// LISTS ARE WHAT WAS PUT BEFORE THEM, AND STAY SO (lib/next/list): twelve lists that share their ends, made of each other at random, one shown at each round with how many pairs there are, whichever way it was made and whatever was made of it since. Held to
// slices of Go's. One operation of a whole list in a program: with four in its loop the compiler took more than two minutes (conslist-2026-12-29 §5).
const conslistProgram = `use next/list
use io
` + drawing + `
export fn main() {
    p = list.new(record { x : 0, s : "" })
    var u := array { 0 : _ ∈ 0..11 }
    loop i = 0, s0 = SEED invariant 0 <= i && p.ok() && (∀ k ∈ 0..11 : p.has(u[k])) {
        i >= 1500 -> ()
        else -> {
            s = next(s0)
            l = u[s / 4096 % 12]
            m = u[s / 262144 % 12]
            s2 = next(s)
            what = s2 / 64 % 100
            x = s2 / 8192
            r = case {
                what < 60 -> p.cons(record { x : x, s : "r" ++ decimal(x) }, l)
                what < 75 -> case p.open(l) { 'none -> l; 'some((y, rest)) -> { io.print_line(y.s); rest } }
                else -> WHOLE
            }
            if i % 60 == 59 { p.clear(); u := array { 0 : _ ∈ 0..11 } } else { u[s / 64 % 12] := r }
            io.print_line(decimal(p.size()) ++ p.fold(u[s / 262144 % 12], "", fn(w, y) { w ++ " " ++ y.s ++ decimal(y.x) }))
            again(i + 1, next(s2))
        }
    }
}
`

type conslistThing struct {
	x int64
	s string
}

func TestAListIsWhatWasPutBeforeIt(t *testing.T) {
	t.Parallel()
	type things = []conslistThing
	for _, c := range []struct {
		whole  string
		is     func(l, m things, x int64) things // what it answers
		shared func(l, m things) int             // how much of that is a list there was, and no new pair
		faults [][2]string
	}{
		{"p.map(l, fn(y) { y with { x : y.x / 2 + 1 } })", func(l, m things, x int64) things {
			r := slices.Clone(l)
			for k := range r {
				r[k].x = r[k].x/2 + 1
			}
			return r
		}, nil, [][2]string{
			{"fn(x, l) { put(p, x, one(l, p.size), e) }", "fn(x, l) { put(p, x, one(l, p.size) / 2, e) }"},  // before another list
			{"if i < p.size { p.heads[i] } else { e }", "if i < 0 && i < p.size { p.heads[i] } else { e }"}, // every pair lost as the pool grows: of the first eight alone, a night's draw read none
			{"a.put(p.heads[at])", "a.put(p.heads[l])"},                                                     // a fold of the first, again and again
			{"clear : fn() { p.size := 1 }", "clear : fn() { p.size := p.size }"}}},
		{"p.reverse(l)", func(l, m things, x int64) things {
			r := slices.Clone(l)
			slices.Reverse(r)
			return r
		}, nil, [][2]string{{"put(p, p.heads[at], r, e); again", "put(p, p.heads[at], 0, e); again"}}}, // the last alone
		{"p.reverse(p.reverse(l))", func(l, m things, x int64) things { return l }, func(l, m things) int { return -len(l) }, nil},
		{"p.append(l, m)", func(l, m things, x int64) things { return slices.Concat(l, m) }, func(l, m things) int { return len(m) }, [][2]string{
			{"onto(p, t, one(m, p.size), e)", "onto(p, t, one(l, p.size), e)"}, // l after l
			{"i == 0 -> r; else -> { c = put", "i == 1 -> r; else -> { c = put"}}},
		{`p.onto(array { record { x : x + k, s : "o" } : k ∈ 0..x % 4 - 1 }, l)`, func(l, m things, x int64) (r things) {
			for k := range x % 4 {
				r = append(r, conslistThing{x + k, "o"})
			}
			return slices.Concat(r, l)
		}, func(l, m things) int { return len(l) }, [][2]string{{"put(p, t[i - 1], r, e); again(i - 1, c)", "put(p, t[len(t) - i], r, e); again(i - 1, c)"}}}, // a table backwards
		{"p.onto(p.table(l), p.empty())", func(l, m things, x int64) things { return l }, nil, [][2]string{{"t[i] := heads[at]", "t[i] := heads[l]"}}},
	} {
		seed := relateSeed(t)
		var u [12]things
		var want strings.Builder
		pairs := 0
		next := func(s int64) int64 { return max(s*48271%2147483647, 1) }
		s0 := seed
		for i := range 1500 {
			s := next(s0)
			l, m := u[s/4096%12], u[s/262144%12]
			s2 := next(s)
			what, x := s2/64%100, s2/8192
			var r things
			switch {
			case what < 60:
				r = append(things{{x, "r" + fmt.Sprint(x)}}, l...)
				pairs++
			case what < 75:
				if len(l) > 0 {
					fmt.Fprintln(&want, l[0].s)
					r = l[1:]
				}
			default:
				r = c.is(l, m, x)
				pairs += len(r)
				if c.shared != nil {
					pairs -= c.shared(l, m)
				}
			}
			if i%60 == 59 {
				u, pairs = [12]things{}, 0
			} else {
				u[s/64%12] = r
			}
			fmt.Fprint(&want, pairs)
			for _, y := range u[s/262144%12] {
				fmt.Fprintf(&want, " %s%d", y.s, y.x)
			}
			want.WriteString("\n")
			s0 = next(s2)
		}
		t.Log(c.whole)
		relateHolds(t, strings.NewReplacer("SEED", fmt.Sprint(seed), "WHOLE", c.whole).Replace(conslistProgram), want.String(), "list.oro", c.faults...)
	}
}

// WHAT cons, head, tail AND table PROMISE IS PROVEN, once for each set, and so is that a cons changes no list there was. The programs claim it of texts, of records and of numbers.
const conslistClaims = `use next/list
use io
use time
set P = record { a ∈ Int, b ∈ String }
fn two(S, p ∈ list.Pool(S) inout, x ∈ S, y ∈ S, l ∈ Nat) (r ∈ Nat) where l < p.size ensure p'.size == p.size + 2 && r < p'.size && p'.heads[r] == x && p'.heads[p'.tails[r]] == y {
    list.cons(p, x, list.cons(p, y, l))
}
fn law(p ∈ list.Pool(Int) inout, x ∈ Int, l ∈ Nat) (r ∈ Bool) where l < p.size && 0 < p.size ensure r == true { m = list.cons(p, x, l); list.head(Int, p, m) == x && list.tail(Int, p, m) == l }
// b is a and more
fn same(a ∈ list.Pool(Int), b ∈ list.Pool(Int), l ∈ Nat) (r ∈ Bool)
    where l < a.size && a.size <= b.size && (∀ k ∈ 1..a.size - 1 : b.heads[k] == a.heads[k] && b.tails[k] == a.tails[k]) && b.heads[0] == a.heads[0]
    ensure r == true
{
    assert list.kept(a.tails, b.tails, a.size, l, 0)
    len(list.table(a, l)) == len(list.table(b, l))
}
export fn main() () {
    k = if time.unix() < 0 { 4 } else { 3 }
    var p := record { heads : array { "" : _ ∈ 0..15 }, tails : array { 0 : _ ∈ 0..15 }, size : 1 }
    l = loop i = 0, l = 0 invariant 0 <= i && 0 <= l && l < p.size && (∀ j ∈ 1..p.size - 1 : p.tails[j] < j) { i > 40 -> l; else -> again(i + 1, list.cons(p, decimal(i * k), l)) }
    m = two(p, "x", "y", l)
    t = list.table(p, m)
    io.print_line(list.head(String, p, list.tail(String, p, m)) ++ " " ++ decimal(len(t)) ++ (if len(t) > 2 { t[0] ++ t[1] ++ t[2] } else { "" }))
    var q := record { heads : array { record { a : 0, b : "" } : _ ∈ 0..15 }, tails : array { 0 : _ ∈ 0..15 }, size : 1 }
    o = two(P, q, record { a : k, b : "o" }, record { a : k + 1, b : "" }, 0)
    r = list.head(P, q, o)
    var z := record { heads : array { 0 : _ ∈ 0..15 }, tails : array { 0 : _ ∈ 0..15 }, size : 1 }
    io.print_line(decimal(r.a) ++ r.b ++ (if law(z, k, 0) && same(z, z, 1) { " so" } else { "" }))
}
`

func TestWhatAListPromisesIsProven(t *testing.T) {
	planted.Beside(t)
	answersOn(t, conslistClaims, "y 43xy120 3o so", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	b, err := os.ReadFile("../../lib/next/list.oro")
	if err != nil {
		t.Fatal(err)
	}
	refusedWith(t, "the library as it is", conslistClaims, map[string]string{"list": string(b)}, "")
	const mine = "the body does not establish its `ensure`"
	for _, f := range [][3]string{
		{"if i < p.size { p.heads[i] } else { e }", "if i > 1 && i < p.size { p.heads[i] } else { e }", mine}, // the first pair lost as the pool grows
		{"    p.tails[p.size] := l\n", "    p.tails[p.size] := l / 2\n", mine},                                // another tail
		{"    p.heads[p.size] := x\n", "    p.heads[p.size] := e\n    p.heads[1] := x\n", mine},               // x in another's place
		{"t[i] := heads[at]", "t[i] := heads[l]", "a loop's invariant does not hold"},                         // a table of the first
		{"0 < l && l < p.size ensure r == p.tails[l] && r < l", "0 < l && l < p.size ensure r == p.tails[l] && r < l - 1", mine},
		{"&& place(b, l, k) == place(a, l, k)", "&& place(b, l, k) == place(a, l, k + 1)", mine},
	} {
		if n := strings.Count(string(b), f[0]); n != 1 {
			t.Fatalf("list.oro has %q %d times, and the fault changes it once", f[0], n)
		}
		refusedWith(t, f[1]+" for "+f[0], conslistClaims, map[string]string{"list": strings.Replace(string(b), f[0], f[1], 1)}, f[2])
	}
}

// What is asked of a list that is not there is refused, and a text that is no list is refused where it is wrong.
func TestAListIsReadWhereThereIsOne(t *testing.T) {
	t.Parallel()
	within := func(body string) string {
		return "use next/list\nuse io\nuse time\nfn said(n ∈ Int) (Int) { io.print_int(n); n }\nexport fn main() () {\n    n = if time.unix() < 0 { 9 } else { 1 }\n    p = list.new(0)\n    l = list.of(p) {n, 2, 3}\n    show = fn(l) { io.print_line(p.fold(l, \"\", fn(s, x) { s ++ decimal(x) ++ \" \" })) }\n    " + body + "\n}\n"
	}
	for _, c := range [][2]string{
		{"show(p.fold(l, p.empty(), fn(r, x) { p.cons(2 * x, r) }))", "6 4 2"}, // a fold that makes a list in the pool it goes over
		{"io.print_int(p.head(p.empty()))", "!pair requires 0 < k"},
		{"io.print_int(p.tail(p.empty()))", "!pair requires 0 < k"},
		{"io.print_int(p.head(7))", "!pair requires k < n"},
		{"p.clear()\n    io.print_int(p.head(l))", "!pair requires k < n"},
		{"q = list.new(\"\")\n    io.print_line(q.head(l))", "!pair requires k < n"},
		{"show(list.of(p) {said(n + 7), said(8) | p.tail(l)})", "8 8 8 8 2 3"}, // in the order they stand in
		{"show(list.of(p) { })\n    show(list.of(p) {(n + 1) * 2, if n > 5 || n < 0 { 5 } else { 6 }})", "4 6"},
		{"q = list.new(\"\")\n    io.print_line(q.fold(list.of(q) {\"a, b | \\\"c\", \"d\"}, \"\", fn(s, x) { s ++ x }))", "a, b | \"cd"},
		{"case p.open(p.tail(l)) { 'none -> (); 'some((x, rest)) -> { io.print_int(x); show(rest) } }", "2 3"},
		{"show(list.of(p) {1, , 2})", "!`, , 2`: a thing is missing here"},
		{"show(list.of(p) {1, 2,})", "!a thing is missing here"},
		{"show(list.of(p) {| l})", "!a thing is missing here"},
		{"show(list.of(p) {1 |})", "!after this stands the list it goes on with"},
		{"show(list.of(p) {1 | l, 2})", "!after `|` stands one list, and nothing behind it"},
	} {
		answersOn(t, within(c[0]), c[1], "go")
	}
}

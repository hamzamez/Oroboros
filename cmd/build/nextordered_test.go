package build

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

const orderedLaws = `use io
use num
use os
use sort
use order
use next/fold
use next/ordered

fn next(s ∈ 0..2^31-2) (0..2^31-2) { s * 48271 mod (2^31 - 1) }

fn values(n ∈ 0..12, seed ∈ 0..2^31-2) (Array(0..39)) {
    var t := array { 0 : _ ∈ 0..n - 1 }
    loop i = 0, s = seed {
        i >= n -> t
        else -> { t[i] := next(s) / 64 mod 40; again(i + 1, next(s)) }
    }
}

fn say(x ∈ Int) () { io.print_line(decimal(x)) }

set Values = Array(0..39)

fn tens(x) { x / 10 }

fn all(t ∈ Array(Int)) () { loop i = 0 { i >= len(t) -> (); else -> { say(t[i]); again(i + 1) } } }

fn sorted(t ∈ Values) () { all(sort.by(t, order.then(order.reversed(order.key(tens)), order.key(fn(x) { x mod 3 })))) }

fn topmost(t ∈ Values) () where len(t) <= 12 {
    g = alloc(array { tens(t[i]) : i ∈ 0..len(t) - 1 })
    all(fold.over(array { i : i ∈ 0..len(t) - 1 }, fold.top(3, order.key(fn(i) { g[i] }))))
}

fn runs(t ∈ Values) () {
    v = sort.by(t, order.key(tens))
    loop i = 0 {
        i >= len(v) -> ()
        else -> { j = ordered.run(v, i, order.key(tens)); say(j); again(j) }
    }
}

fn chosen(t ∈ Values, k ∈ Nat) () where k < len(t) { say(tens(ordered.least(t, k, order.key(tens))[k])) }

fn merged(a ∈ Values, b ∈ Values) () where len(a) <= 12 && len(b) <= 12 {
    c = order.key(tens)
    x = sort.by(a, c)
    y = sort.by(b, c)
    all(ordered.merge(array { if k < len(x) { x[k] } else { y[k - len(x)] } : k ∈ 0..len(x) + len(y) - 1 }, len(x), c))
}

fn place(t ∈ Values) () { say(ordered.first(sort.by(t, order.key(fn(x) { x })), fn(a) { a >= 20 })) }

export fn main() {
    loop r = 0, s = SEED {
        r >= 40 -> ()
        else -> {
            n = next(s) / 64 mod 13
            t = values(n, next(s))
            sorted(t)
            topmost(t)
            runs(t)
            if len(t) > 0 { chosen(t, next(next(s)) / 64 mod len(t)) } else { () }
            merged(t, values(next(next(s)) / 64 mod 13, next(next(s))))
            place(t)
            again(r + 1, next(next(next(s))))
        }
    }
}
`

// orderedAnswers is what orderedLaws prints, by Go's stable sort and nothing of the library's.
func orderedAnswers(seed int) []string {
	var out []string
	say := func(xs ...int) {
		for _, x := range xs {
			out = append(out, fmt.Sprint(x))
		}
	}
	tens := func(x, y int) int { return x/10 - y/10 }
	sorted := func(t []int, c func(x, y int) int) []int {
		t = slices.Clone(t)
		slices.SortStableFunc(t, c)
		return t
	}
	s := seed
	for r := 0; r < 40; r++ {
		t := tableOf(next(s)/64%13, 40, 0, next(s))
		say(sorted(t, func(x, y int) int {
			if d := tens(y, x); d != 0 {
				return d
			}
			return x%3 - y%3
		})...)
		places := make([]int, len(t))
		for i := range places {
			places[i] = i
		}
		say(sorted(places, func(i, j int) int { return tens(t[i], t[j]) })[:min(3, len(t))]...)
		v := sorted(t, tens)
		for i := range v {
			if i+1 == len(v) || tens(v[i], v[i+1]) != 0 {
				say(i + 1)
			}
		}
		if len(t) > 0 {
			say(v[next(next(s))/64%len(t)] / 10)
		}
		u := tableOf(next(next(s))/64%13, 40, 0, next(next(s)))
		say(sorted(append(v, sorted(u, tens)...), tens)...)
		below := 0
		for _, x := range t {
			if x < 20 {
				below++
			}
		}
		say(below)
		s = next(next(next(s)))
	}
	return out
}

// TABLES IN ORDER, HELD TO GO'S STABLE SORT on 40 random tables of 0 to 12 numbers with many beside each other (lib/next/ordered.oro,
// lib/order.oro's orders made of orders, fold.top): a sort by one order turned round and then another; the three first by position,
// which are the first three of the sorted; the ends of the runs; the k-th; two tables merged; the first place at or above 20.
//
// What `merge`, `part`, `run` and `first` promise is proven, and this asks what is not: that `merge` takes the first part's first of
// two beside each other, and that `top` leaves out nothing that comes before what it keeps. THE PLANTED FAULTS are those two: a
// merge that takes the second part's first, and a `top` that looks at nothing once it is full. Both compile, every promise kept.
func TestTablesInOrder(t *testing.T) {
	planted.Beside(t)
	seed := 1 + rand.New(rand.NewSource(planted.Seed(t))).Intn(1<<31-10)
	want := orderedAnswers(seed)
	for _, target := range []string{"go", "browser", "windows"} {
		got, err := seeded(t, orderedLaws, target, "../../lib", seed)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if d := differs(got, want); d != "" {
			t.Errorf("%s, seed %d: %s", target, seed, d)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{
		{"next/ordered.oro", "i < mid && j < len(t) && c(t[j], t[i]) < 0 ->", "i < mid && j < len(t) && c(t[j], t[i]) <= 0 ->"},
		{"next/fold.oro", "if n < k || c(x, b[k - 1]) < 0 {", "if n < k {"},
	} {
		got, err := seeded(t, orderedLaws, "go", libWith(t, f[0], f[1], f[2]), seed)
		if err != nil {
			t.Errorf("%s: %v", f[2], err)
		} else if differs(got, want) == "" {
			t.Errorf("%s, seed %d: the answers are the same", f[2], seed)
		}
	}
}

const ordersOfOrders = `use io
use order

fn max3(x ∈ Int, y ∈ Int, z ∈ Int, c ∈ order.Preorder(Int)) (r ∈ Int)
    ensure c(r, x) >= 0 && c(r, y) >= 0 && c(r, z) >= 0
{
    m = if c(x, y) >= 0 { x } else { y }
    if c(m, z) >= 0 { m } else { z }
}

fn both(x ∈ Int, y ∈ Int, z ∈ Int, c ∈ order.Preorder(Int), d ∈ order.Preorder(Int)) (Int) { max3(x, y, z, order.then(c, d)) }
fn back(x ∈ Int, y ∈ Int, z ∈ Int, c ∈ order.Preorder(Int)) (Int) { max3(x, y, z, order.reversed(c)) }
fn along(x ∈ Int, y ∈ Int, z ∈ Int, f ∈ fn(u ∈ Int) (Int) pure) (Int) { max3(x, y, z, order.key(f)) }

export fn main() {
    f = fn(u) { u mod 10 }
    io.print_int(both(13, 23, 32, order.key(f), order.reversed(order.key(fn(u) { u }))))
    io.print_int(back(13, 23, 32, order.key(f)))
    io.print_int(along(13, 23, 32, f))
}
`

// AN ORDER MADE OF ORDERS IS AN ORDER, of every order there is and of every function to the integers: `then`, `reversed` and `key`
// are given to a definition that asks for order.Preorder(Int), inside definitions that know of c, d and f no more than that they
// are orders and a function. THE PLANTED FAULTS, each no order and refused as one: `then` that asks the second only where the first
// says after, and `key` that says of each that it is not before the other.
func TestOrdersMadeOfOrdersAreOrders(t *testing.T) {
	t.Parallel()
	if out, err := runOn(t, ordersOfOrders, "go"); err != nil || out != "13 32 13" {
		t.Fatalf("got %q, %v; want 13 32 13", out, err)
	}
	for _, f := range [][3]string{
		{"if r != 0 { r } else { d(u, v) }", "if r > 0 { r } else { d(u, v) }", "both"},
		{"pub fn key(f) { fn(u, v) { f(u) - f(v) } }", "pub fn key(f) { fn(u, v) { f(u) - f(v) + 1 } }", "both"},
	} {
		if _, err := seeded(t, plantOnce(t, plantOnce(t, ordersOfOrders, "use order\n", "use order\nuse os\n"), "both(13,", "both(SEED,"), "go", libWith(t, "order.oro", f[0], f[1]), 13); !says(err, "(v, u)") || !says(err, f[2]) {
			t.Errorf("%s: want %s to refuse it as no order; got %v", f[1], f[2], err)
		}
	}
}

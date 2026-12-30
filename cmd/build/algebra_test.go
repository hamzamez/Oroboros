package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE WAYS TO PUT TWO THINGS TOGETHER (lib/next/algebra). What is proven of them is proven where they are taken; asked here is that one record means one thing in every module that takes
// it, that the laws are true of the records of which they cannot be asked, and that what is no such way is refused, with the law it breaks.

const threeModules = `use next/algebra
use next/fenwick
use next/fold
use next/matrix
use next/ways
use io
N = 6
fn next(s) { s * 48271 mod (2^31 - 1) }
fn said(t) { loop k = 0 invariant 0 <= k { k >= len(t) -> (); else -> { io.print_int(t[k]); again(k + 1) } } }
fn asked(w, s0) {
    var tail := array { 0 : _ ∈ 0..9 }
    var head := array { 0 : _ ∈ 0..9 }
    var cost := array { 0 : _ ∈ 0..9 }
    loop i = 0, s = s0 {
        i >= 10 -> ()
        else -> { a = next(s); b = next(a); c = next(b); tail[i] := a / 64 % N; head[i] := b / 64 % N; cost[i] := c / 64 % 90; again(i + 1, c) }
    }
    t = ways.table(N, tail, head, cost, w)
    said(t)
    said(matrix.power(record { rows : N, cols : N, t : t }, 3, w).t)
    said(ways.close(t, N, w))
    said(array { fold.over(t, fold.of(w.plus)), fold.over(t, fold.keeping(fn(x) { x % 2 == 0 })(fold.of(w.plus))) })
    said(array { fold.over(t, fold.by(4, fn(x) { x % 4 }, fold.of(w.plus)))[k] : k ∈ 0..3 })
}
fn stretches(s0) {
    seen = fenwick.new(0..999, 20, algebra.modulo(1000).plus)
    loop i = 0, s = s0 invariant 0 <= i && seen.ok() {
        i >= 60 -> ()
        else -> {
            a = next(s); b = next(a); c = next(b); d = next(c)
            seen.add(a / 64 % 20, b / 64 % 1000)
            from = c / 64 % 21
            to = d / 64 % 21
            if from <= to { io.print_int(seen.stretch(from, to)) }
            again(i + 1, d)
        }
    }
}
export fn main() {
    loop k = 0, s = SEED { k >= 30 -> (); else -> { asked(ways.shortest, s); asked(ways.widest, s); again(k + 1, next(s)) } }
    stretches(SEED)
}
`

func TestOneRecordIsTakenByFiveModules(t *testing.T) {
	t.Parallel()
	const n, far = 6, 1<<31 - 1
	seed := 1 + int64(planted.Seed(t)%1_000_000)
	next := func(s int64) int64 { return s * 48271 % far }
	var want strings.Builder
	said := func(t []int64) {
		want.WriteString(strings.ReplaceAll(strings.Trim(fmt.Sprint(t), "[]"), " ", "\n") + "\n")
	}
	asked := func(s int64, no, here int64, plus, times func(a, b int64) int64) {
		d := make([]int64, n*n)
		for p := range d {
			d[p] = no
			if p%(n+1) == 0 {
				d[p] = here
			}
		}
		for range 10 {
			a := next(s)
			b := next(a)
			s = next(b)
			p := a/64%n*n + b/64%n
			d[p] = plus(d[p], s/64%90)
		}
		said(d)
		at := d
		for k := 2; k <= n; k++ { // the best by at most k roads, one road more at a time: there is always a way of no road at all
			more := make([]int64, n*n)
			for p := range more {
				more[p] = no
				for q := range int64(n) {
					more[p] = plus(more[p], times(at[int64(p)/n*n+q], d[q*n+int64(p)%n]))
				}
			}
			at = more
			if k == 3 || k == n {
				said(at)
			}
		}
		all, even, parts := no, no, []int64{no, no, no, no}
		for _, x := range d {
			all = plus(all, x)
			if x%2 == 0 {
				even = plus(even, x)
			}
			parts[x%4] = plus(parts[x%4], x)
		}
		said([]int64{all, even})
		said(parts)
	}
	s := seed
	for range 30 {
		asked(s, far, 0, func(a, b int64) int64 { return min(a, b) }, func(a, b int64) int64 { return min(a+b, far) })
		asked(s, 0, far, func(a, b int64) int64 { return max(a, b) }, func(a, b int64) int64 { return min(a, b) })
		s = next(s)
	}
	s = seed
	var things [20]int64
	for range 60 {
		a := next(s)
		b := next(a)
		c := next(b)
		s = next(c)
		things[a/64%20] += b / 64 % 1000
		if from, to := c/64%21, s/64%21; from <= to {
			sum := int64(0)
			for _, x := range things[from:to] {
				sum += x
			}
			fmt.Fprintln(&want, sum%1000)
		}
	}
	relateHolds(t, strings.ReplaceAll(threeModules, "SEED", fmt.Sprint(seed)), want.String(), "algebra.oro",
		[2]string{"if a <= b { a } else { b }", "if a <= b { b } else { a }"},
		[2]string{"plus.op(c, times.op(x, y)) }", "times.op(x, y) }"},
		[2]string{"back : fn(a) { (n - a) mod n }", "back : fn(a) { a mod n }"})
}

// The laws of the records no program can ask them of: of numbers modulo a large prime the machine's words are not enough for the proof, and fractions and matrices are no numbers.
// Each law is counted on things drawn at random, and - , which keeps none, is counted beside them.
const lawsTried = `use next/algebra
use next/matrix
use next/random
use next/ratio
use io
P = 998244353
R = algebra.modulo(P)
Q = algebra.semiring(algebra.monoid(ratio.whole(0), fn(a, b) { ratio.plus(a, b) }), algebra.monoid(ratio.whole(1), fn(a, b) { ratio.times(a, b) }))
fn one(b) { if b { 0 } else { 1 } }
// how many of a semiring's laws are broken by x, y and z
fn broken(r, x, y, z, same) {
    one(same(r.plus.op(r.plus.unit, x), x) && same(r.plus.op(x, r.plus.unit), x)) +
        one(same(r.times.op(r.times.unit, x), x) && same(r.times.op(x, r.times.unit), x)) +
        one(same(r.plus.op(r.plus.op(x, y), z), r.plus.op(x, r.plus.op(y, z)))) +
        one(same(r.times.op(r.times.op(x, y), z), r.times.op(x, r.times.op(y, z)))) +
        one(same(r.plus.op(x, y), r.plus.op(y, x))) +
        one(same(r.times.op(r.plus.unit, x), r.plus.unit) && same(r.times.op(x, r.plus.unit), r.plus.unit)) +
        one(same(r.times.op(x, r.plus.op(y, z)), r.plus.op(r.times.op(x, y), r.times.op(x, z)))) +
        one(same(r.times.op(r.plus.op(x, y), z), r.plus.op(r.times.op(x, z), r.times.op(y, z)))) +
        one(same(r.add(x, y, z), r.plus.op(x, r.times.op(y, z))))
}
fn next(s) { s * 48271 mod (2^31 - 1) }
fn main_(s0) {
    loop k = 0, s = s0, m = 0, w = 0, q = 0, t = 0 invariant 0 <= k && 0 <= m && 0 <= w && 0 <= q && 0 <= t && 0 <= s && s < 2^31 - 1 {
        k >= 300 -> (m, w, q, t)
        else -> {
            a = next(s); b = next(a); c = next(b); d = next(c)
            // of matrices of two rows, whose times has an order
            square = matrix.square(2, R)
            x = matrix.of(2, 2, fn(i, j) { (a + i * b + j * c) % P })
            y = matrix.of(2, 2, fn(i, j) { (b + i * d + j * a) % P })
            z = matrix.of(2, 2, fn(i, j) { (c + i * a + j * d) % P })
            again(k + 1, d,
                m + broken(R, a % P, b % P, c % P, fn(u, v) { u == v }),
                w + broken(square, x, y, z, fn(u, v) { u.t == v.t }),
                q + broken(Q, ratio.of(a % 2000 - 1000, 1 + b % 60), ratio.of(b / 64 % 2000 - 1000, 1 + c % 60), ratio.of(c / 64 % 2000 - 1000, 1 + d % 60), fn(u, v) { ratio.equal(u, v) }),
                t + broken(record { plus : algebra.monoid(0, fn(u, v) { u - v }), times : algebra.modulo(P).times, add : algebra.modulo(P).add }, a % 100, b % 100, c % 100, fn(u, v) { u == v }))
        }
    }
}
export fn main() { (m, w, q, t) = main_(SEED); io.print_line(decimal(m) ++ " " ++ decimal(w) ++ " " ++ decimal(q) ++ (if t > 300 { " and - keeps none" } else { "" })) }
`

func TestTheLawsOfWhatCannotBeAskedAreTried(t *testing.T) {
	t.Parallel()
	seed := 1 + int64(planted.Seed(t)%1_000_000)
	src := strings.ReplaceAll(strings.ReplaceAll(lawsTried, "SEED", fmt.Sprint(seed)), "use next/random\n", "")
	relateHolds(t, src, "0 0 0 and - keeps none\n", "matrix.oro",
		[2]string{"r.add(c[i * cols + j], x, at(b, k, j))", "r.add(c[i * cols + j], at(b, k, j), at(b, k, j))"},
		[2]string{"r.plus.op(at(a, i, j), at(b, i, j))", "r.plus.op(at(a, i, j), at(a, i, j))"})
}

// What is not such a way is refused where it is given, and the refusal shows the law. The premise, that the law is false of it, is computed first.
func TestAWayThatBreaksALawIsRefused(t *testing.T) {
	t.Parallel()
	least := func(a, b, lo, hi int) int { return max(lo, min(hi, a+b)) }
	if a, b, c := 5, 5, -5; least(least(a, b, -9, 9), c, -9, 9) == least(a, least(b, c, -9, 9), -9, 9) {
		t.Fatal("a sum held to an end on both sides is one in which grouping does not matter, and the case says nothing")
	}
	for _, c := range []struct{ name, set, record, says string }{
		{"a sum", "Commutative(Int)", "algebra.sum", ""},
		{"a sum that stops at an end", "Commutative(0..100)", "algebra.monoid(0, fn(a, b) { if a + b > 100 { 100 } else { a + b } })", ""},
		{"a sum that stops at two ends", "Monoid(-9..9)", "algebra.monoid(0, fn(a, b) { if a + b > 9 { 9 } else if a + b < -9 { -9 } else { a + b } })", "associative(-9..9, m.op): m.op(m.op(-9, -9), 1) == m.op(-9, m.op(-9, 1)), which is false"},
		{"a difference", "Monoid(Int)", "algebra.monoid(0, fn(a, b) { a - b })", "neutral(Int, 0, m.op), which does not hold"},
		{"the first of two", "Commutative(Int)", "algebra.monoid(0, fn(a, b) { if a == 0 { b } else { a } })", "commuting(Int, m.op), which does not hold"},
		{"the greater, taken out again", "Group(0..9)", "record { unit : 0, op : fn(a, b) { if a >= b { a } else { b } }, back : fn(a) { a } }", "undone(0..9, m.unit, m.op, m.back): m.op(m.back(1), 1) == m.unit, which is false"},
		{"what is not in the set", "Monoid(0..9)", "algebra.monoid(0, fn(a, b) { a + b })", "m.op"},
		{"numbers modulo 97", "Semiring(0..96)", "algebra.modulo(97)", ""},
		{"a longest way", "Semiring(0..100)", "algebra.semiring(algebra.greatest(0), algebra.monoid(0, fn(a, b) { if a + b > 100 { 100 } else { a + b } }))", "ending(0..100, m.plus.unit, m.times.op): m.times.op(m.plus.unit, 1) == m.plus.unit, which is false"},
	} {
		got := relateRun(t, "../../lib", "use next/algebra\nuse io\nfn lawful(m ∈ algebra."+c.set+") () { }\nexport fn main() { lawful("+c.record+"); io.print_int(3) }\n", "go")
		if c.says == "" && got != "3\n" {
			t.Errorf("%s is refused: %s", c.name, got)
		}
		if c.says != "" && (!strings.HasPrefix(got, "refused: ") || !strings.Contains(got, c.says)) {
			t.Errorf("%s: %s, and it is to be refused by %s", c.name, got, c.says)
		}
	}
}

// Two may each take a part of a table: the theorem, called by a program, and its fault.
func TestATableIsPutTogetherInParts(t *testing.T) {
	t.Parallel()
	k := planted.Seed(t) % 11 & 7
	src := fmt.Sprintf(`use next/algebra
use io
fn put(t ∈ Array(Int), from ∈ Nat, n ∈ Nat) (r ∈ Int) where from + n <= len(t) ensure r == algebra.folded_from(t, from, n, algebra.sum) {
    loop i = 0, r = 0 invariant 0 <= i && i <= n && r == algebra.folded_from(t, from, i, algebra.sum) { i >= n -> r; else -> again(i + 1, r + t[from + i]) }
}
fn both(t ∈ Array(Int), k ∈ Nat) (r ∈ Int) where k <= len(t) ensure r == algebra.folded(t, len(t), algebra.sum) {
    assert algebra.split(t, k, len(t) - k, algebra.sum)
    loop i = 0, r = 0 invariant 0 <= i && i <= k && r == algebra.folded(t, i, algebra.sum) { i >= k -> r + put(t, k, len(t) - k); else -> again(i + 1, r + t[i]) }
}
export fn main() { io.print_int(both(array { i * i : i ∈ 0..9 }, %d)) }
`, k)
	relateHolds(t, src, "285\n", "algebra.oro", [2]string{"m.op(folded_from(S, t, k, n - 1, m), t[k + n - 1])", "m.op(t[k + n - 1], folded_from(S, t, k, n - 1, m))"})
}

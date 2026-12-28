package build

import (
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// next is the programs' generator, Lehmer's.
func next(s int) int { return s * 48271 % (1<<31 - 1) }

// tableOf is the programs' `values`: n numbers below m, less.
func tableOf(n, m, less, s int) []int {
	t := make([]int, n)
	for i := range t {
		s = next(s)
		t[i] = s/64%m - less
	}
	return t
}

// libWith is the library with one line of one file changed.
func libWith(t *testing.T, file, old, new string) string {
	t.Helper()
	lib := filepath.Join(t.TempDir(), "lib")
	if err := os.CopyFS(lib, os.DirFS("../../lib")); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(lib, filepath.FromSlash(file))
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(plantOnce(t, string(b), old, new)), 0o644); err != nil {
		t.Fatal(err)
	}
	return lib
}

// seeded builds src over lib with its SEED drawn, and answers what it prints, in words. On Go and windows the seed is unknown
// while compiling; the browser has no arguments to ask.
func seeded(t *testing.T, src, target, lib string, seed int) ([]string, error) {
	t.Helper()
	dir := t.TempDir()
	s := fmt.Sprintf("%d + len(os.Args()) mod 2", seed-1)
	if target == "browser" {
		s = fmt.Sprint(seed)
		src = plantOnce(t, src, "use os\n", "")
	}
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(plantOnce(t, src, "SEED", s)), 0o644); err != nil {
		t.Fatal(err)
	}
	art, mk := artifact(dir, target)
	cmd, err := built(mk, func() error { return run("../../targets", path, target, art, lib, false, false, "") })
	if err != nil {
		return nil, err
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: running it: %v", target, err)
	}
	return strings.Fields(string(out)), nil
}

// differs is the first place two lists of words are apart, or "".
func differs(got, want []string) string {
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			return fmt.Sprintf("word %d: got %v, want %v", i, got[min(i, len(got)):min(i+8, len(got))], want[i:min(i+8, len(want))])
		}
	}
	if len(got) != len(want) {
		return fmt.Sprintf("%d words, want %d", len(got), len(want))
	}
	return ""
}

const foldLaws = `use io
use num
use os
use next/fold
use next/stat

fn next(s ∈ 0..2^31-2) (0..2^31-2) { s * 48271 mod (2^31 - 1) }

fn values(n ∈ 0..12, seed ∈ 0..2^31-2) (Array(-4..4)) {
    var t := array { 0 : _ ∈ 0..n - 1 }
    loop i = 0, s = seed {
        i >= n -> t
        else -> { t[i] := next(s) / 64 mod 9 - 4; again(i + 1, next(s)) }
    }
}

fn say(x ∈ Int) () { io.print_line(decimal(x)) }
fn yes(b) { if b { say(1) } else { say(0) } }
fn or(a, z) { case a { 'none -> z; 'some(x) -> x } }

fn alone(t ∈ Array(-4..4)) () {
    say(fold.over(t, fold.sum()))
    say(fold.over(t, fold.count()))
    say(or(fold.over(t, fold.most()), -9))
    say(or(fold.over(t, fold.least()), 9))
    yes(fold.over(t, fold.any(fn(x) { x == 3 })))
    yes(fold.over(t, fold.all(fn(x) { x != 3 })))
    say(or(fold.over(t, fold.first()), 9))
    say(or(fold.over(t, fold.last()), 9))
}

fn paired(t ∈ Array(-4..4)) () {
    (p, q) = fold.over(t, fold.both(fold.both(fold.sum(), fold.count()), fold.both(fold.most(), fold.least())))
    (a, b) = p
    (c, d) = q
    say(a)
    say(b)
    say(or(c, -9))
    say(or(d, 9))
    (u, v) = fold.over(t, fold.both(fold.any(fn(x) { x == 3 }), fold.all(fn(x) { x != 3 })))
    yes(u)
    yes(v)
    (f, l) = fold.over(t, fold.both(fold.first(), fold.last()))
    say(or(f, 9))
    say(or(l, 9))
}

fn parts(t ∈ Array(-4..4), h ∈ Nat, m) {
    fold.joined(fold.over(array { i : i ∈ 0..len(t) - 1 }, fold.by(2, fn(i) { if i < h { 0 } else { 1 } }, fold.mapping(fn(i) { t[i] })(m))), m)
}

fn halves(t ∈ Array(-4..4), h ∈ 0..12) () {
    say(parts(t, h, fold.sum()))
    say(parts(t, h, fold.count()))
    say(or(parts(t, h, fold.most()), -9))
    say(or(parts(t, h, fold.least()), 9))
    yes(parts(t, h, fold.any(fn(x) { x == 3 })))
    yes(parts(t, h, fold.all(fn(x) { x != 3 })))
    c = if h <= len(t) { h } else { len(t) }
    say(or(fold.first().join(fold.over(t[0:c], fold.first()), fold.over(t[c:len(t)], fold.first())), 9))
    say(or(fold.last().join(fold.over(t[0:c], fold.last()), fold.over(t[c:len(t)], fold.last())), 9))
}

fn staged(t ∈ Array(-4..4)) () {
    square = fold.mapping(fn(x) { x * x })
    big = fold.keeping(fn(x) { x > 1 })
    say(fold.over(t, big(square(fold.sum()))))
    say(fold.over(t, fold.then(square, big)(fold.sum())))
    say(fold.over(t, big(fold.from(0, fn(a, x) { (3 * a + x) mod 101 }))))
    g = fold.over(t, fold.by(3, fn(x) { x mod 3 }, big(fold.count())))
    say(g[0])
    say(g[1])
    say(g[2])
}

export fn main() {
    loop r = 0, s = SEED {
        r >= 40 -> ()
        else -> {
            n = next(s) / 64 mod 13
            t = values(n, next(s))
            alone(t)
            paired(t)
            halves(t, next(next(s)) / 64 mod 13)
            staged(t)
            again(r + 1, next(next(next(s))))
        }
    }
}
`

// foldAnswers is what foldLaws prints, by loops written out.
func foldAnswers(seed int) []string {
	var out []string
	say := func(xs ...int) {
		for _, x := range xs {
			out = append(out, fmt.Sprint(x))
		}
	}
	s := seed
	for r := 0; r < 40; r++ {
		t := tableOf(next(s)/64%13, 9, 4, next(s))
		sum, most, least, any, first, last := 0, -9, 9, 0, 9, 9
		big, squares, hash := 0, 0, 0
		var groups [3]int
		for i, x := range t {
			sum, most, least, last = sum+x, max(most, x), min(least, x), x
			if i == 0 {
				first = x
			}
			if x == 3 {
				any = 1
			}
			if x*x > 1 {
				squares += x * x
			}
			if x > 1 {
				big += x * x
				hash = (3*hash + x) % 101
				groups[x%3]++
			}
		}
		for range 3 {
			say(sum, len(t), most, least, any, 1-any, first, last)
		}
		say(big, squares, hash)
		say(groups[:]...)
		s = next(next(next(s)))
	}
	return out
}

// THE FOLDS' LAWS (lib/next/fold.oro), each asked of 40 random tables of 0 to 12 small numbers and held to loops written in Go:
//   - each fold's answer is its loop's;
//   - two folds in one pass answer what they answer in two (`both`);
//   - the states of a table cut in two, joined, are the state of the whole, `joined` over `by` and `join` alike;
//   - a stage before a fold is the fold of the changed table, and `then` is one stage after the other.
//
// THE PLANTED FAULTS, in the library's text: `both` gives the second fold nothing once the first is full (`first` is, at once);
// the join of two lasts is the first's; `then` puts its stages the other way round. Nothing that is
// claimed is false of them, so only the run sees them. A sum whose join forgets the second is refused by the law `joined` asks, and a fold whose step is wrong, a count by two, by what it says.
func TestTheFoldsLaws(t *testing.T) {
	planted.Beside(t)
	seed := 1 + rand.New(rand.NewSource(planted.Seed(t))).Intn(1<<31-10)
	want := foldAnswers(seed)
	for _, target := range []string{"go", "browser", "windows"} {
		got, err := seeded(t, foldLaws, target, "../../lib", seed)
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
	for _, f := range []struct{ what, old, new, refused string }{
		{"the second fold is not given what the first has no use for", "put : fn(x) { p.put(x); q.put(x) }", "put : fn(x) { if p.full() { () } else { p.put(x); q.put(x) } }", ""},
		{"the last of two tables is the first's", "fn(a, b) { either(b, a) }", "fn(a, b) { either(a, b) }", ""},
		{"a sum's join forgets the second", "pub fn sum() { plain(0, fn(a, x) { a + x }, fn(a, b) { a + b }", "pub fn sum() { plain(0, fn(a, x) { a + x }, fn(a, b) { a }", "m.join(m.start(), t(i)) == t(i)"},
		{"the stages the other way round", "s(t(m))", "t(s(m))", ""},
		{"a count that counts by two", "pub fn count() { plain(0, fn(a, x) { a + 1 }", "pub fn count() { plain(0, fn(a, x) { a + 2 }", "is not kept by every `again`"},
	} {
		got, err := seeded(t, foldLaws, "go", libWith(t, "next/fold.oro", f.old, f.new), seed)
		switch {
		case f.refused != "" && !says(err, f.refused):
			t.Errorf("%s: want it refused, a fold's words not kept by its loop; got %v", f.what, err)
		case f.refused == "" && err != nil:
			t.Errorf("%s: %v", f.what, err)
		case f.refused == "" && differs(got, want) == "":
			t.Errorf("%s, seed %d: the answers are the same", f.what, seed)
		}
	}
}

const foldClaims = `use io
use next/fold

fn revenue(t ∈ Array(0..90000)) (r ∈ Int) ensure r == fold.total(array { t[i] : i ∈ 0..len(t) - 1 }, len(t)) { fold.over(t, fold.sum()) }

fn sums(t ∈ Array(0..90000), group ∈ Array(0..7)) (r ∈ Array(Int)) where len(group) == len(t)
    ensure len(r) == 8 && (∀ g ∈ 0..7 : r[g] == fold.total_in(array { t[i] : i ∈ 0..len(t) - 1 }, array { group[i] : i ∈ 0..len(t) - 1 }, g, len(t)))
{
    fold.over(array { i : i ∈ 0..len(t) - 1 }, fold.by(8, fn(i) { group[i] }, fold.mapping(fn(i) { t[i] })(fold.sum())))
}

fn greatest(t ∈ Array(0..90000)) (r ∈ Int) where len(t) > 0 ensure ∀ i ∈ 0..len(t) - 1 : t[i] <= r { case fold.over(t, fold.most()) { 'none -> -1; 'some(m) -> m } }

export fn main() {
    t = array { 5, 7, 9 }
    io.print_int(revenue(t))
    io.print_int(sums(t, array { 1, 0, 1 })[1])
    io.print_int(greatest(t))
}
`

// A PROGRAM CLAIMS WHAT ITS FOLD SAYS: a sum, each group's sum, a greatest, proven from what the library's folds say of their
// states, through a stage and the groups. THE FALSE CLAIMS are refused where they are made: a sum of all but the last, a group's
// sum that is its neighbour's, a greatest above which there is something.
func TestAFoldsWordsAreAProgramsClaim(t *testing.T) {
	t.Parallel()
	if out, err := runOn(t, foldClaims, "go"); err != nil || out != "21 14 9" {
		t.Fatalf("got %q, %v; want 21 14 9", out, err)
	}
	for _, f := range [][3]string{
		{"r == fold.total(array { t[i] : i ∈ 0..len(t) - 1 }, len(t))", "r == fold.total(array { t[i] : i ∈ 0..len(t) - 1 }, len(t)) + 1", "revenue"},
		{"}, g, len(t))", "}, 7 - g, len(t))", "sums"},
		{"t[i] <= r", "t[i] < r", "greatest"},
	} {
		if _, err := runOn(t, plantOnce(t, foldClaims, f[0], f[1]), "go"); !says(err, "does not establish its `ensure`") || !says(err, f[2]) {
			t.Errorf("%s: want its ensure refused; got %v", f[1], err)
		}
	}
}

const statAnswers = `use int
use io
use num
use os
use next/stat

fn next(s ∈ 0..2^31-2) (0..2^31-2) { s * 48271 mod (2^31 - 1) }
fn say(x ∈ Int) () { io.print_line(decimal(x)) }

export fn main() {
    loop r = 0, s = SEED {
        r >= 60 -> ()
        else -> {
            n = next(s) / 64 mod 40 + 1
            sum = next(next(s)) / 64 mod 2001 - 1000
            q = sum * sum + next(next(next(s))) / 64 mod 5000
            say(stat.mean(n, sum))
            assert sum * sum <= n * (sum * sum)
            v = stat.variance(n, sum, q)
            say(v)
            say(int.root(v))
            again(r + 1, next(next(next(s))))
        }
    }
}
`

// THE STATISTICS ARE THE EXACT ONES, ROUNDED DOWN (lib/next/stat.oro): 60 random counts and sums of either sign, held to rationals.
// THE PLANTED FAULTS: a mean of a sum below nought cut toward it, and a variance over n for n², each refused by its own promise.
// A variance asked of sums no table has is refused: sum² above n · squares.
func TestTheStatisticsAreExact(t *testing.T) {
	planted.Beside(t)
	seed := 1 + rand.New(rand.NewSource(planted.Seed(t))).Intn(1<<31-10)
	var want []string
	s := seed
	for r := 0; r < 60; r++ {
		n, sum := next(s)/64%40+1, next(next(s))/64%2001-1000
		q := sum*sum + next(next(next(s)))/64%5000
		// Euclidean division by a divisor above 0 is the floor
		mean := new(big.Int).Div(big.NewInt(int64(sum)), big.NewInt(int64(n)))
		v := new(big.Int).Div(big.NewInt(int64(n*q-sum*sum)), big.NewInt(int64(n*n)))
		want = append(want, mean.String(), v.String(), new(big.Int).Sqrt(v).String())
		s = next(next(next(s)))
	}
	for _, target := range []string{"go", "browser", "windows"} {
		got, err := seeded(t, statAnswers, target, "../../lib", seed)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if d := differs(got, want); d != "" {
			t.Errorf("%s, seed %d: %s", target, seed, d)
		}
	}
	if _, err := seeded(t, plantOnce(t, statAnswers, "q = sum * sum +", "q = 1 +"), "go", "../../lib", seed); !says(err, "does not follow") {
		t.Errorf("a variance of sums no table has: want its where refused; got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{
		{"-share(n, -s + (n - 1))", "-share(n, -s)", "mean"},
		{"v = share(n * n, n * q - s * s)", "v = share(n * n, n * q)", "variance"},
	} {
		if _, err := seeded(t, statAnswers, "go", libWith(t, "next/stat.oro", f[0], f[1]), seed); !says(err, "does not establish its `ensure`|does not follow") || !says(err, f[2]) {
			t.Errorf("%s: want %s refused; got %v", f[1], f[2], err)
		}
	}
}

// PUT TOGETHER OF PARTS (ADR 0308; hamza, 2026-12-28): pieces that follow each other ask that grouping does not matter, and groups that the order does not either. So the last of the pieces is the
// last of the whole, the last of the groups is refused, and a way in which grouping matters is refused of both, each by the law it breaks. THE PLANTED FAULT: groups that ask nothing of the
// order, and the last of the last group is answered, which is not the last of the table.
func TestPartsArePutTogetherByTheirLaws(t *testing.T) {
	t.Parallel()
	of := func(call string) string {
		return `use os
use io
use next/algebra
use next/fold
fn told(a) { case a { 'none -> io.print_line("none"); 'some(x) -> io.print_line(decimal(x)) } }
fn say(x) { io.print_line(decimal(x)) }
export fn main() () {
    n = len(os.Args()) mod 2 + 5
    t = alloc(array { k * k mod 7 : k ∈ 0..n })
    m = fold.` + call + `
}
`
	}
	by := func(m string) string { return "over(t, fold.by(3, fn(x) { x mod 3 }, " + m + "))" }
	n := 6 // of a program run with no arguments
	sum, most, last := 0, 0, 0
	groups := [3]int{-1, -1, -1}
	for k := 0; k <= n; k++ {
		x := k * k % 7
		sum, most, last = sum+x, max(most, x), x
		groups[x%3] = x
	}
	if groups[2] == last || groups[2] < 0 {
		t.Fatal("the last of the last group is the last of the table, and the case says nothing")
	}
	for _, c := range []struct{ name, src, want string }{
		{"a sum of groups", of(by("fold.sum()") + "\n    say(fold.of_groups(m, fold.sum()))"), fmt.Sprint(sum)},
		{"the greatest of groups", of(by("fold.most()") + "\n    told(fold.of_groups(m, fold.most()))"), fmt.Sprint(most)},
		{"the last of pieces", of("last()\n    p = array { fold.over(t[0:3], m), fold.over(t[3:3], m), fold.over(t[3:len(t)], m) }\n    told(fold.joined(p, m))"), fmt.Sprint(last)},
		{"the last of groups", of(by("fold.last()") + "\n    told(fold.of_groups(m, fold.last()))"), "!also(a, t(i))"},
		{"a difference", of("of(algebra.monoid(0, fn(a, b) { a - b }))\n    say(fold.joined(t, m))"), "!m.join(m.start(), t(i)) == t(i)"},
	} {
		answersOn(t, c.src, c.want, "go")
	}
	const asked = "fn(a, b) { m.join(a, b) == m.join(b, a) }"
	lib := libWith(t, "next/fold.oro", asked, "fn(a, b) { true }")
	if got := relateRun(t, lib, of(by("fold.last()")+"\n    told(fold.of_groups(m, fold.last()))"), "go"); strings.TrimSpace(got) != fmt.Sprint(groups[2]) {
		t.Errorf("with groups that ask nothing of the order, the last of them is %d; got %s", groups[2], got)
	}
}

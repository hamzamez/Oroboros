package build

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// onFour runs a program on the four targets and wants one output.
func onFour(t *testing.T, src, want string) {
	t.Helper()
	for _, target := range []string{"go", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != want {
			t.Errorf("%s: want %q, got %q, %v", target, want, got, err)
		}
	}
	for _, target := range []string{"js", "java"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: want %q, got %q, %v", target, want, got, err)
		}
	}
}

// A PATTERN IS A SUBSET AND THE ARMS A PARTITION (ADR 0162). Zeller's congruence
// and the month lengths, against Python's calendar: 53 Fridays the 13th and 11,323
// days in 2000..2030, 2026-11-23 a Monday, 1582-10-15 a Friday.
func TestTheCalendarIsAPartition(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	b, err := os.ReadFile("../../examples/case/calendar.oro")
	if err != nil {
		t.Fatal(err)
	}
	onFour(t, string(b), "53 11323 Monday Friday")
}

// Each form on four targets: a guard, a literal payload, a set, `_`, a name for
// the whole of a variant, and a scrutinee with an effect run once.
func TestEveryPatternOnEveryTarget(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const forms = `use io

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'empty

fn size(s) {
    case s {
        'circle(r) -> r
        'square(a) -> a
        'empty -> 0
    }
}

fn f(s) {
    case s {
        'circle(r) if r > 10 -> 1
        'circle(0) -> 2
        'circle(r) -> r
        'square(x ∈ 0..9) -> x * x
        'square(_) -> 99
        'empty -> 7
    }
}

fn g(s) {
    case s {
        'empty -> 100
        other -> size(other) + 1
    }
}

fn noisy(n) { io.print_int(n); n }

fn fizz(n ∈ 1..100) (String) {
    case n {
        x if x % 15 == 0 -> "FizzBuzz"
        x if x % 5 == 0 -> "Buzz"
        x if x % 3 == 0 -> "Fizz"
        _ -> "."
    }
}

export fn main() {
    io.print_int(f('circle(20)))
    io.print_int(f('circle(0)))
    io.print_int(f('circle(5)))
    io.print_int(f('square(3)))
    io.print_int(f('square(30)))
    io.print_int(f('empty))
    io.print_int(g('circle(5)))
    io.print_int(g('empty))
    r = case noisy(3) {
        0 -> 10
        x if x > 2 -> x * 2
        _ -> 0
    }
    io.print_int(r)
    io.print_line(fizz(15))
    io.print_line(fizz(10))
    io.print_line(fizz(9))
    io.print_line(fizz(7))
}
`
	onFour(t, forms, "1 2 5 9 99 7 6 100 3 6 FizzBuzz Buzz Fizz .")
}

// THE LAST ARM IS EARNED: its test is dropped only because its pattern is proven
// to hold of what the arms above leave. With the obligation dropped, 3 ∈ ℤ/7, which
// no arm matches, runs the last arm.
func TestTheLastArmIsEarned(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	const src = `use io

fn f(n ∈ 0..1000) (Int) {
    case n % 7 {
        0 -> 10
        1 -> 20
        5 -> 30
    }
}

export fn main() { io.print_int(f(3)) }
`
	if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), "no arm for its value") {
		t.Errorf("a value no arm matches should be refused: %v", err)
	}
	core.PlantCaseCoverDropped = true
	got, err := runOnMayFail(t, src, "go")
	core.PlantCaseCoverDropped = false
	if err != nil || got != "30" {
		t.Errorf("with the obligation dropped the last arm should run for 3: %q, %v", got, err)
	}
}

// A TAG IN A TAG IS NO BINDER: `'full('a)` matched every 'full and printed 1 for
// 'full('b), the wrong answer ADR 0162 found. Built since, it matches 'full('a)
// alone, and 'full('b) takes `else`.
func TestATagInATagIsNoBinder(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	const src = `use io

set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing

fn f(x) {
    case x {
        'full('a) -> 1
        else -> 2
    }
}

export fn main() { io.print_int(f('full('b))) }
`
	if got, err := runOnMayFail(t, src, "go"); err != nil || got != "2" {
		t.Errorf("'full('b) should take else: %q, %v", got, err)
	}
	core.PlantNestedTagBinds = true
	got, err := runOnMayFail(t, src, "go")
	core.PlantNestedTagBinds = false
	if err != nil || got != "1" {
		t.Errorf("with the fault planted 'a binds and the arm is taken for 'b: %q, %v", got, err)
	}
}

// A PRODUCT OF PATTERNS IS DECIDED BY USEFULNESS: FizzBuzz as (n mod 3, n mod 5), on
// four targets, and a product the arms leave a value of refused. The two arms below
// cover ℤ but 1; with the one-integer piece lost when ℤ is cut at the patterns' ends,
// they seem to cover it, the last arm needs no proof, and (1, 0) runs it.
func TestAProductOfPatternsIsDecided(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const fizz = `use io

fn fizz(n ∈ 1..100) (String) {
    case (n % 3, n % 5) {
        (0, 0) -> "FizzBuzz"
        (0, _) -> "Fizz"
        (_, 0) -> "Buzz"
        _      -> "."
    }
}

export fn main() {
    loop i = 1 {
        i <= 15 -> { io.print_line(fizz(i)); again(i + 1) }
        else -> ()
    }
}
`
	onFour(t, fizz, ". . Fizz . Buzz Fizz . . Fizz Buzz . Fizz . . FizzBuzz")
	const short = `use io

fn f(n ∈ 0..1000) (Int) {
    case (n % 3, 0) {
        (a ∈ ..0, _) -> 10
        (b ∈ 2.., _) -> 20
    }
}

export fn main() { io.print_int(f(1)) }
`
	if _, err := runOnMayFail(t, short, "go"); err == nil || !strings.Contains(err.Error(), "no arm for its value") {
		t.Errorf("(1, 0) has no arm and should be refused: %v", err)
	}
	core.PlantSinglePieceDropped = true
	got, err := runOnMayFail(t, short, "go")
	core.PlantSinglePieceDropped = false
	if err != nil || got != "20" {
		t.Errorf("with the difference losing an edge, (1, 0) should run the last arm: %q, %v", got, err)
	}
}

// NESTED PATTERNS ON EVERY TARGET (ADR 0162 item 8): a tag inside a tag, decided
// complete with no `else`, and tags inside a tuple, each combination of two Options.
func TestNestedPatternsOnEveryTarget(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const src = `use io

set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing

fn f(x) {
    case x {
        'full('a) -> 1
        'full('b) -> 2
        'nothing -> 3
    }
}

fn pick(i ∈ 0..2) { if i == 0 { 'full('a) } else { if i == 1 { 'full('b) } else { 'nothing } } }

fn add(a, b) {
    case (a, b) {
        ('some(x), 'some(y)) -> x + y
        ('some(x), 'none) -> x
        ('none, 'some(y)) -> 100 + y
        ('none, 'none) -> 0
    }
}

fn opt(i ∈ 0..9) { if i < 5 { 'some(i) } else { 'none } }

export fn main() {
    loop i = 0 {
        i < 3 -> { io.print_int(f(pick(i))); again(i + 1) }
        else -> ()
    }
    io.print_int(add(opt(2), opt(3)))
    io.print_int(add(opt(4), opt(7)))
    io.print_int(add(opt(8), opt(1)))
    io.print_int(add(opt(8), opt(9)))
}
`
	onFour(t, src, "1 2 3 5 4 101 0")
}

// THE SAME OF WHAT IS NOT KNOWN (blindtests-2026-12-20): the two tests above print constants on every target since the compiler computes their programs whole, so no target is asked of a pattern there. Here the number, and so the constructor
// and its payload, is read of a table at the run's index: a guard, a literal, a set, a name for the whole, an arm that takes the rest, each against the same written in Go.
func TestAPatternOfWhatIsNotKnown(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const src = `use io

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'empty

fn size(s) { case s { 'circle(r) -> r; 'square(a) -> a; 'empty -> 0 } }
fn f(s) {
    case s {
        'circle(r) if r > 10 -> 1
        'circle(0) -> 2
        'circle(r) -> r
        'square(x ∈ 0..9) -> x * x
        'square(_) -> 99
        'empty -> 7
    }
}
fn g(s) { case s { 'empty -> 100; other -> size(other) + 1 } }
fn fizz(n ∈ 0..100) (Int) { case n { x if x % 15 == 0 -> 15; x if x % 5 == 0 -> 5; x if x % 3 == 0 -> 3; _ -> 1 } }
fn shape(n ∈ 0..100) { case n % 3 { 0 -> 'circle(n / 3); 1 -> 'square(n / 3); _ -> 'empty } }

export fn main() {
    t = array { 0, 1, 2, 3, 4, 5, 13, 28, 29, 30, 33, 34, 45, 60, 61, 100 }
    loop i = 0 {
        i >= len(t) -> ()
        else -> {
            s = shape(t[i])
            ignore(io.print_int(f(s) * 10000 + g(s) * 100 + fizz(t[i])))
            again(i + 1)
        }
    }
}
`
	var want []string
	for _, n := range []int{0, 1, 2, 3, 4, 5, 13, 28, 29, 30, 33, 34, 45, 60, 61, 100} {
		r, f, g := n/3, 7, 100
		switch n % 3 {
		case 0:
			g = r + 1
			switch {
			case r > 10:
				f = 1
			case r == 0:
				f = 2
			default:
				f = r
			}
		case 1:
			g = r + 1
			if f = 99; r <= 9 {
				f = r * r
			}
		}
		z := 1
		switch {
		case n%15 == 0:
			z = 15
		case n%5 == 0:
			z = 5
		case n%3 == 0:
			z = 3
		}
		want = append(want, fmt.Sprint(f*10000+g*100+z))
	}
	onFour(t, src, strings.Join(want, " "))
}

package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/core"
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
// 'full('b), the wrong answer this step found.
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
        'nothing -> 2
    }
}

export fn main() { io.print_int(f('full('b))) }
`
	if _, err := runOnMayFail(t, src, "go"); err == nil || !strings.Contains(err.Error(), "a tag inside a tag's pattern") {
		t.Errorf("a nested tag should be refused: %v", err)
	}
	core.PlantNestedTagBinds = true
	got, err := runOnMayFail(t, src, "go")
	core.PlantNestedTagBinds = false
	if err != nil || got != "1" {
		t.Errorf("with the fault planted 'a binds and the arm is taken for 'b: %q, %v", got, err)
	}
}

// A PRODUCT OF PATTERNS IS DECIDED ON BOXES: FizzBuzz as (n mod 3, n mod 5), on four
// targets, and a product the arms leave a box of refused. The two arms below cover
// ℤ but 1; with box difference losing an edge they seem to cover it, the last arm
// needs no proof, and (1, 0) runs it.
func TestAProductOfPatternsIsDecidedOnBoxes(t *testing.T) {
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
	core.PlantBoxDifferenceLosesAnEdge = true
	got, err := runOnMayFail(t, short, "go")
	core.PlantBoxDifferenceLosesAnEdge = false
	if err != nil || got != "20" {
		t.Errorf("with the difference losing an edge, (1, 0) should run the last arm: %q, %v", got, err)
	}
}

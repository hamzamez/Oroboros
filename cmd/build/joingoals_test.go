package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A RESULT'S BOUND IS ASKED OF WHAT THE LOOP LEAVES WITH, and of what each round gives the next: it is a claim about a join, and so one about each way in. And what a given function answers is in its set, where the set has one end only: a monoid of ℕ
// folds to a number of ℕ (the book's finding 392).
func TestAResultsBoundIsAskedOfWhatTheLoopLeavesWith(t *testing.T) {
	planted.Beside(t)
	const far = `use io
use time

fn far(t ∈ Array(0..100), base ∈ 0..1000, rows ∈ 0..20) (r ∈ Int) ensure r >= base {
    loop k = 0, b = base + 1 {
        k == rows -> b
        else -> again(k + 1, loop i = 0, a = b { i == len(t) -> a; t[i] > k -> again(i + 1, base + t[i]); else -> again(i + 1, a) })
    }
}

export fn main() { io.print_int(far(array { 3, 14, 5 }, if time.unix() > 0 { 7 } else { 1 }, 4)) }
`
	const most = `use io
use time

set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }

fn most(t ∈ Array(Nat), m ∈ Monoid(Nat)) (Nat) {
    loop i = 0, a = m.unit { i == len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }
}

largest = record { unit : 0, op : fn(a, b) { if a >= b { a } else { b } } }

export fn main() {
    io.print_int(most(array { 3, if time.unix() > 0 { 14 } else { 1 }, 5 }, largest))
}
`
	// what the function answers decides an arm of the loop's
	once := strings.Replace(most, "loop i = 0, a = m.unit { i == len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }",
		"loop i = 0, a = m.unit, s = 0 { i == len(t) -> s; else -> { b = m.op(a, t[i]); again(i + 1, b, if b >= 0 { b } else { -5 }) } }", 1)
	answersOn(t, once, "14", "go")
	answersOn(t, far, "12", "go", "windows")
	answersOn(t, most, "14", "go", "windows")
	answersOn(t, strings.Replace(far, "base + t[i]", "base + t[i] - 1", 1), "11", "go")
	answersOn(t, strings.Replace(far, "base + t[i]", "base + t[i] - 2", 1), "!does not establish its `ensure`, r >= base", "go")
	answersOn(t, strings.Replace(most, "a = m.unit", "a = m.unit - 1", 1), "!does not establish 0 <= result", "go")
	if !planted.Due(t) {
		return
	}
	ir.PlantResultGoalKept = true
	notWithout(t, far, "12", "go")
	ir.PlantResultGoalKept = false
	ir.PlantCodomainTwoEnds = true
	notWithout(t, once, "14", "go") // (with a loop round it, what the definition ensures is the loop's invariant by itself: laws-2026-12-28)
	ir.PlantCodomainTwoEnds = false
}

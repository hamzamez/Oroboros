package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A LOOP CALLS SAYS THE LOOP'S INVARIANT (ir/invariant.go, claimed; wholeclaim-2026-12-23, the book's finding 338). A machine's step takes a state its
// `where` holds of and ensures the next is one: the claim, whole, is the invariant. Each lock that is wrong is refused.
func TestACalleesWhereIsALoopsInvariant(t *testing.T) {
	planted.Beside(t)
	const one = "!(s.a == 2 && s.b == 2) && s.locked == (s.a == 2 || s.b == 2)"
	lock := func(ensure, leaves, first string) string {
		return `use io

set State = record { a ∈ 0..2, b ∈ 0..2, locked ∈ Bool }

// 0 is idle, 1 waiting, 2 critical
fn move(pc ∈ 0..2, locked ∈ Bool) (0..2, Bool) {
    case { pc == 0 -> (1, locked); pc == 1 -> if locked { (1, locked) } else { (2, true) }; else -> ` + leaves + ` }
}

fn step(s ∈ State, who ∈ Bool) (t ∈ State) where ` + one + ` ` + ensure + ` {
    if who { (pc, l) = move(s.a, s.locked); s with { a : pc, locked : l } } else { (pc, l) = move(s.b, s.locked); s with { b : pc, locked : l } }
}

export fn main() {
    loop i = 0, s = record { a : 0, b : 0, locked : ` + first + ` } {
        i >= 9 -> ()
        else -> { t = step(s, i mod 2 == 0); io.print_int(t.a); again(i + 1, t) }
    }
}
`
	}
	const kept, free = "ensure !(t.a == 2 && t.b == 2) && t.locked == (t.a == 2 || t.b == 2)", "(0, false)"
	down := func(by string) string {
		return "fn half(n ∈ 0..99, m ∈ 0..99) (r ∈ 0..99) where n + m == 9 || n == m ensure r == n { n }\n" +
			"export fn f(k ∈ 0..9) (Int) {\n    loop i = 0, n = 9, m = 0 {\n        i >= k || n == 0 -> n\n        else -> { h = half(n, m); again(i + 1, h - 1, " + by + ") }\n    }\n}\n"
	}
	// a range's claim names the state's a again, and its l is itself: a true at the first state and l at the next is no state at all
	flag := func(last string) string {
		return `set State = record { a ∈ 0..2, l ∈ Bool }
fn step(s ∈ State) (t ∈ State) where !s.l || s.a == 2 {
    case { s.a == 0 -> s with { a : 1 }; s.a == 1 -> s with { a : 2 }; else -> s with { a : 0, l : ` + last + ` } }
}
export fn f(k ∈ 0..9) (Int) {
    loop i = 0, s = record { a : 0, l : false } { i >= k -> s.a; else -> { t = step(s); again(i + 1, t) } }
}
`
	}
	logicAsk(t, []logicCase{
		{"a flag that is never raised", flag("false"), ""},
		{"a flag raised as what it says ends", flag("true"), "step requires"},
		{"a lock", lock(kept, free, "false"), ""},
		{"a lock that is never freed", lock(kept, "(0, true)", "false"), "the body does not establish its `ensure`"},
		{"a lock that starts taken by no one", lock(kept, free, "true"), "step's `where` is false at a call"},
		{"a step that says half of what it keeps, its body open", lock("ensure !(t.a == 2 && t.b == 2)", free, "false"), ""},
		{"a step that says half, and breaks the other", lock("ensure !(t.a == 2 && t.b == 2)", "(0, true)", "false"), "step requires"},
		{"one of two sentences, kept", down("m + 1"), ""},
		{"one of two sentences, kept once", down("m + 2"), "half requires"},
	})
	logicPlanted(t, &ir.PlantClaimNotWhole, "by its terms alone it is not found", lock(kept, free, "false"), "step requires")
	logicPlanted(t, &ir.PlantVariableByName, "with the state's part known by one name, the next state is half the last", flag("true"), "")
}

// A CALL OF TWO VALUES SAYS THE LOOP'S INVARIANT TOO, by the sentence that speaks of the loop's (ir/invariant.go, claimed; winvar-2026-12-28): the other is made anew at each turn, or is no number.
func TestACallOfTwoValuesSaysTheLoopsInvariant(t *testing.T) {
	planted.Beside(t)
	loop := func(leaves, first string) string {
		return "set Part = record { a ∈ 0..9, b ∈ 0..9 }\n" +
			"fn add(s ∈ Part, x ∈ Part) (t ∈ Part) where (s.a == 0 || s.b == 0) && (x.a == 0 || x.b == 0) ensure t.a == 0 || t.b == 0 {\n" +
			"    if s.a == 0 { record { a : (s.b + x.b) mod 10, b : 0 } } else { record { a : 0, b : (s.a + x.a) mod 10 } }\n}\n" +
			"export fn f(k ∈ 0..9, u ∈ 0..9) (Int) {\n    loop i = 0, s = record { a : " + first + ", b : 1 } {\n        i >= k -> s.b\n" +
			"        else -> { x = if (u + i) mod 2 == 0 { record { a : 0, b : (u + i) mod 10 } } else { record { a : (u + i) mod 10, b : 0 } }; t = add(s, x); again(i + 1, " + leaves + ") }\n    }\n}\n"
	}
	logicAsk(t, []logicCase{
		{"what is asked of the loop's, kept", loop("t", "0"), ""},
		{"not true at first", loop("t", "1"), "add"},
		{"not kept", loop("t with { a : 1, b : 1 }", "0"), "add requires"},
	})
	logicPlanted(t, &ir.PlantClaimOfTwoUntried, "with a claim of two values tried by no part", loop("t", "0"), "add requires")
}

// WHAT A DEFINITION ENSURES OF THE ANSWER OF ITS LOOP IS THE LOOP'S INVARIANT, read at each way out (ir/invariant.go, leaving; winvar-2026-12-28). What the steps ensure of the next state stands in the loop as
// what is known, and nothing in the loop asks it.
func TestAnAnswersClaimIsTheLoopsInvariant(t *testing.T) {
	planted.Beside(t)
	loop := func(first, step, out string) string {
		return "set Part = record { a ∈ 0..9, b ∈ 0..9 }\n" +
			"fn turn(s ∈ Part, x ∈ 0..9) (t ∈ Part) ensure t.a == 0 || t.b == 0 { if s.a == 0 { record { a : x, b : 0 } } else { record { a : 0, b : x } } }\n" +
			"fn all(k ∈ 0..9, u ∈ 0..9) (t ∈ Part) ensure t.a == 0 || t.b == 0 {\n    loop i = 0, s = record { a : " + first + ", b : u } {\n        i >= k -> " + out + "\n" +
			"        else -> again(i + 1, " + step + ")\n    }\n}\n" +
			"export fn f(k ∈ 0..9, u ∈ 0..9) (Int) { t = all(k, u); t.a + t.b }\n"
	}
	right := loop("0", "turn(s, (u + i) mod 10)", "s")
	logicAsk(t, []logicCase{
		{"what each step ensures", right, ""},
		{"one of two ways out", loop("0", "turn(s, (u + i) mod 10)", "if s.a > 3 { s } else { record { a : 0, b : 5 } }"), ""},
		{"not true at first", loop("u", "turn(s, (u + i) mod 10)", "s"), "does not establish its `ensure`"},
		{"not kept", loop("0", "turn(s, (u + i) mod 10) with { a : 1, b : 1 }", "s"), "does not establish its `ensure`"},
		{"kept, and not what is answered", loop("0", "turn(s, (u + i) mod 10)", "s with { a : 1, b : 1 }"), "does not establish its `ensure`"},
	})
	logicPlanted(t, &ir.PlantAnswersClaimNoInvariant, "with an answer's claim no invariant", right, "does not establish its `ensure`")
}

package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const noMain = "\nexport fn main() (Int) { 0 }\n"

// A QUOTIENT TIMES ITS DIVISOR and what is left are what was divided, by a divisor nobody knows, of any signs, where it is not zero (remainder-2026-12-31).
func TestAQuotientTimesItsDivisor(t *testing.T) {
	planted.Beside(t)
	whole := "fn w(a ∈ Int, d ∈ Int) () where d != 0 ensure a == a / d * d + a % d { }" + noMain
	logicAsk(t, []logicCase{
		{"of any signs", whole, ""},
		{"what is left is below it", "fn rest(n, d) { n - n / d * d }\nfn w(a ∈ Nat, d ∈ 1..) () ensure 0 <= rest(a, d) && rest(a, d) < d && rest(a, d) == a % d { }" + noMain, ""},
		{"where it may be zero", "fn w(a ∈ Int, d ∈ Int) () ensure a == a / d * d + a % d { }" + noMain, "does not establish its `ensure`"},
		{"times another", "fn w(a ∈ Nat, d ∈ 1.., e ∈ 1..) () ensure a == a / d * e + a % d { }" + noMain, "does not establish its `ensure`"},
		{"of a number below zero", "fn w(a ∈ Int, d ∈ 1..) () ensure a - a / d * d >= 0 { }" + noMain, "does not establish its `ensure`"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantDivisionUntied, "with the two untied", whole, "does not establish its `ensure`")
}

// AN ARM WHOSE OWN FACTS CONTRADICT ONE ANOTHER shows anything, though they are of no value the claim names.
func TestAnArmThatContradictsItself(t *testing.T) {
	planted.Beside(t)
	below := func(ensures string) string {
		return "fn g(k ∈ Nat) (Int) { if k == 0 { 1 } else { 2 * g(k - 1) } }\n" +
			"fn up(m ∈ Nat, r ∈ Nat) () where m >= r ensure 1 <= g(r) && g(r) <= g(m) { if m > r { assert up(m - 1, r) } else { if m > 0 { assert up(m - 1, m - 1) } } }\n" +
			"fn below(m ∈ Nat, r ∈ Nat) () where g(m) < g(r) ensure " + ensures + " { if m >= r { assert up(m, r) } }" + noMain
	}
	logicAsk(t, []logicCase{
		{"g is rising", below("m < r"), ""},
		{"and by no more than one", below("m + 1 < r"), "does not establish its `ensure`, m + 1 < r"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantContradictionUnasked, "with it unasked", below("m < r"), "does not establish its `ensure`, m < r")
}

// A CALL OF THE LOGIC AT A CHOICE is the choice of two calls: f(c ? a : b) = c ? f(a) : f(b).
func TestACallAtAChoiceIsAChoiceOfCalls(t *testing.T) {
	planted.Beside(t)
	const same = "use int\nfn L(n ∈ Int, d ∈ 1..) (r ∈ Int) ensure int.common(int.abs(r), d) == int.common(int.abs(r), d) { if n > d { n } else { -n } }" + noMain
	logicAsk(t, []logicCase{
		{"one call twice", same, ""},
		{"the arm there is", "use int\nfn even(k ∈ Nat) (Bool) { if k == 0 { true } else { !even(k - 1) } }\n" +
			"fn L(n ∈ Int) () where n < 0 ensure int.common(int.abs(n), 6) == int.common(-n, 6) && (even(int.abs(n)) ⇔ even(-n)) { }" + noMain, ""},
		{"in a sum", "use int\nfn L(n ∈ Int, d ∈ 1..) () ensure int.common(int.abs(n) + 1, d) == int.common(1 + int.abs(n), d) { }" + noMain, ""},
		{"at another number", "use int\nfn L(n ∈ Int, m ∈ Int, d ∈ 1..) () ensure int.common(int.abs(n), d) == int.common(int.abs(m), d) { }" + noMain, "does not establish its `ensure`"},
		{"the arm there is not", "use int\nfn L(n ∈ Int) () where n < 0 ensure int.common(int.abs(n), 6) == int.common(n + 1, 6) { }" + noMain, "does not establish its `ensure`"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantChoiceInACallUnread, "with the choice unread", same, "does not establish its `ensure`")
}

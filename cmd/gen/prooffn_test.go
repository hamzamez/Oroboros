package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A PROOF IS A FUNCTION (ADR 0268 item 1), and `fn` its one word. What calls itself is a function of the logic, never run. What answers nothing and concludes something of what it is given, by steps
// that do nothing, is a theorem with its proof: proven whether or not it is used, and used by its call. Planted: core.PlantSelfCallRefused and core.PlantTheoremUnread.
func TestAProofIsAFunction(t *testing.T) {
	planted.Beside(t)
	const odds = "fn odds(n ∈ Nat) (Int) { if n == 0 { 0 } else { odds(n - 1) + 2 * n - 1 } }\n"
	const square = "fn square(n ∈ Nat) () ensure odds(n) == n * n { if n > 0 { square(n - 1) } }\n"
	const climb = "export fn climb(n ∈ 0..100) (r ∈ Int) ensure r == odds(n) { square(n); n * n }\n"
	const unused = "fn up(n ∈ Nat) () ensure n < 5 { }\nexport fn g(n ∈ 0..9) (Int) { n }\n"
	logicAsk(t, []logicCase{
		{"used by its call", odds + square + climb, ""},
		{"and by an assertion", odds + square + "export fn climb(n ∈ 0..100) (r ∈ Int) ensure r == odds(n) { assert square(n); n * n }\n", ""},
		{"a false conclusion", odds + square + "export fn climb(n ∈ 0..100) (r ∈ Int) ensure r == odds(n) { square(n); n * n + 1 }\n", "does not establish its `ensure`"},
		{"not used, nothing known", odds + square + "export fn climb(n ∈ 0..100) (r ∈ Int) ensure r == odds(n) { n * n }\n", "does not establish its `ensure`"},
		{"a false theorem nothing uses", unused, "up, line 1: the body does not establish its `ensure`, n < 5"},
		{"a false theorem by itself", "fn up(n ∈ Nat) () ensure n < 5 { if n > 0 { up(n - 1) } }\nexport fn g(n ∈ 0..9) (Int) { n }\n", "up, line 1: the body does not establish its `ensure`, n < 5"},
		{"a value where it answers ()", "fn two() (Int) { 2 }\nfn up(n ∈ Nat) () ensure n >= 0 { two() }\nexport fn g(n ∈ 0..9) (Int) { up(n); n }\n", "its header says it answers ()"},
		{"a function of the logic run", odds + "export fn f(n ∈ 0..9) (Int) { odds(n) }\n", "odds calls itself, so it is a function of the logic: it is never run"},
		{"a value for a theorem", "fn fine(n ∈ Nat) () ensure n + 1 > n { }\nexport fn f(n ∈ 0..9) (Int) { if fine(n) { 1 } else { 2 } }\n", "() is a tuple, but Bool is required here"},
		{"a premise unmet", "fn half(n ∈ Nat) () where n % 2 == 0 ensure n / 2 * 2 == n { }\nexport fn f(n ∈ 0..9) (Int) { half(n); n }\n", "half"},
		{"a function that does nothing, its parameter of no set", "fn all(n) () ensure n >= 0 { }\nexport fn f(n ∈ 0..9) (Int) { all(n); n }\n", ""},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &core.PlantSelfCallRefused, "with a function that calls itself refused, as before", odds+square+climb, "recursive")
	logicPlanted(t, &core.PlantTheoremUnread, "with a theorem read as a function that runs, which may not use itself", odds+square+climb, "recursive")
}

// AN EXPRESSION IN A PROOF IS NO PROOF (the containers' fifth finding): the blocks of an `if` in an assertion, in a value and in a theorem's argument have values, and were read as steps. A choice of steps is one still.
func TestAnExpressionInAProofIsNoProof(t *testing.T) {
	planted.Beside(t)
	const lemma = `fn size(b ∈ Nat) (Int) { if b == 0 { 1 } else { size(b - 1) + 1 } }
fn grows(b ∈ Nat) () ensure size(b) >= 1 {
    c = if b == 0 { 0 } else { b - 1 }
    if b > 0 { grows(c); assert size(b) == (if b == 0 { 1 } else { size(b - 1) + 1 }) } else { assert size(b) == (if b > 3 { 0 } else { 1 }) }
}
fn use_(b ∈ Nat) () ensure size(b) + 1 >= 2 { grows(if b == 0 { 0 } else { b }) }
export fn f(n ∈ 5..6) (Int) { n }
`
	logicAsk(t, []logicCase{
		{"a value, an assertion and an argument", lemma, ""},
		{"an assertion that is false", strings.Replace(lemma, "b > 3 { 0 }", "b < 3 { 0 }", 1), "size(b) == (if b < 3 { 0 } else { 1 })"},
		{"a step that is none", strings.Replace(lemma, "assert size(b) == (if b > 3 { 0 } else { 1 })", "1", 1), "its block has no value"},
	})
	logicPlanted(t, &core.PlantProofInExpressions, "its blocks steps", lemma, "its block has no value")
}

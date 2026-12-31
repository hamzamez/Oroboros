package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT THE SECOND OPERAND OF AN `&&` CHOSE IS KNOWN AFTER IT (andchoice-2026-12-31): `i < 7 && j < w(a, i)`, w(a, i) one of two numbers, or a loop's, is the condition of a call whose `where` is j < w(a, i). Two nested `if`s gave it and one
// condition did not. The last three are false: another bound, the two joined by `||`, and one more than it.
func TestWhatASecondOperandChoseIsKnown(t *testing.T) {
	planted.Beside(t)
	const choice = "fn w(a ∈ 0..100, i ∈ Nat) (r ∈ 0..100) { if i == 0 { a } else { a / 2 } }\n" +
		"fn text(a ∈ 0..100, i ∈ Nat, j ∈ Nat) (Int) where j < w(a, i) { j }\n" +
		"export fn cell(a ∈ 0..100, i ∈ Nat, j ∈ Nat) (Int) { if i < 7 && j < w(a, i) { text(a, i, j) } else { 0 } }"
	const entry = "fn f(e ∈ Array(0..100), i ∈ Nat) (r ∈ 0..100) where i < len(e) { if i == 0 { 0 } else { e[i - 1] } }\n" +
		"fn text(e ∈ Array(0..100), i ∈ Nat, j ∈ Nat) (Int) where i < len(e) && j < f(e, i) { j }\n" +
		"export fn cell(e ∈ Array(0..100), i ∈ Nat, j ∈ Int) (Int) { if i < len(e) && 0 <= j && j < f(e, i) { text(e, i, j) } else { 0 } }"
	const loop = "fn w(t ∈ Array(0..9)) (Int) { loop i = 0 { i >= len(t) -> i; t[i] == 0 -> i; else -> again(i + 1) } }\n" +
		"fn text(t ∈ Array(0..9), j ∈ Nat) (Int) where j < len(t) { t[j] }\n" +
		"export fn cell(t ∈ Array(0..9), i ∈ Nat, j ∈ Nat) (Int) { if i < 7 && j < w(t) { text(t, j) } else { 0 } }"
	logicAsk(t, []logicCase{
		{"one of two numbers", choice, ""},
		{"an entry before this one, third of three", entry, ""},
		{"a loop's", loop, ""},
		{"another bound", strings.Replace(choice, "where j < w(a, i)", "where j < w(a, i) && j < 50", 1), "j < 50"},
		{"either of the two", strings.Replace(choice, "i < 7 &&", "i < 7 ||", 1), "j < w(a, i)"},
		{"one more", strings.Replace(choice, "&& j < w(a, i)", "&& j <= w(a, i)", 1), "j < w(a, i)"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantArmsChoiceUnread, "the choice is not read", choice, "j < w(a, i)")
	logicPlanted(t, &ir.PlantArmsChoiceUnread, "the loop is not read", loop, "j < len(t)")
}

# What the second operand of an `&&` chose is known after it, 2026-12-31

```oro
fn w(a ∈ 0..100, i ∈ Nat) (r ∈ 0..100) { if i == 0 { a } else { a / 2 } }
fn text(a ∈ 0..100, i ∈ Nat, j ∈ Nat) (Int) where j < w(a, i) { j }
export fn cell(a ∈ 0..100, i ∈ Nat, j ∈ Nat) (Int) { if i < 7 && j < w(a, i) { text(a, i, j) } else { 0 } }
```

"text requires j < w(a, i), which does not follow here", of a program that had just asked it. Written as two nested `if`s it was taken. [numbertable](numbertable-2026-12-29.md) had met it in `next/csv`, and could not make it small.

## The cause

`A && B` is `if A { B } else { false }`, so w(a, i) is computed in an arm, and the call is not in it. Where the condition holds the arm was come to, and what is known of the arm's values is taken under its condition: their sets, what their
calls promise (`operand`, `stated`, `ir/prove.go`). **What a value of the arm IS, where it is itself a choice or a loop, was stepped over.** So the guard said j < x, and nothing said what x is.

## The rule

A choice s made in an arm of truth values' choices, come to under c₁ ∧ … ∧ cₙ, gives (c₁ ∧ … ∧ cₙ) ⇒ (one of s's exits, with what holds there): the same formula as for a choice on the way to the question, under the arms' conditions. The
last attempts of a claim take it, as they take the others. Loops likewise. `armsChoice`; `PlantArmsChoiceUnread`.

`TestWhatASecondOperandChoseIsKnown`: three programs taken, and three false ones refused, `j < 50` that nobody asked, `||` in place of `&&`, and `<=` in place of `<`.

`next/csv`'s `cell` is one line again. A program that reads one cell is compiled in 9 s, where the refusal took 24.

## Paid and bought

| | |
|---|---|
| bought | a condition of two parts gives what its second part chose, as two conditions do |
| emitted text | 488 examples on Go, each the same |
| compile time | the 488 together from an empty store 993 s and 1,003, beside other work; `text/expenses`, which read longer, 13.0 s and 13.7, medians of three |
| compiler | 12 lines of `ir/prove.go` |
| checked by | the 93 tests that name a fault of that file, their faults planted |
| rules made less general | none |

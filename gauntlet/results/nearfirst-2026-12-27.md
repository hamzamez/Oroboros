# The nearest loops first: 2026-12-27

`examples/access/who.oro`, 150 lines over the library's rules, relations and calendar, took two minutes to compile where nothing was stored. A profile said the prover's search for loop invariants was 85 of the 123 seconds, and printing each search said the rest: **one search, of 119 loops, for one claim**.

## 1. What it was

The claim is the invariant a library function states of its hash table, fourteen facts of which eleven followed at once. The three left say what the table's slots hold. The nearest eight loops prove them (1,289 questions, 5 s). The search was given 119.

A claim's search is of what the claim rests on ([modular](modular-2026-12-26.md) §2): a variable is made by its first value, its next ones and the conditions on the ways to them, and each of those rests on others in its turn. Followed to its end in a `main` with everything inlined, that is most of the program: 3,612 values here. 1,597 candidates, 4,559 states, 16,971 questions.

## 2. What is so of a search

What a search keeps is an **inductive set**: each candidate is true of the first state, and of every next state where all of them are true of this one (Flanagan and Leino 2001). So

- **a search is sound of any loops at all**. Which loops are given decides only what may be found;
- **what one search keeps is true for good**. A wider search has it to use, and asks nothing of it;
- what one search *drops* is not false for good. With more candidates beside it, it may be inductive. So it is asked again.

The search is therefore of the nearest loops first, eight for each claim, counted breadth first along what it rests on, and of four times as many while a claim is open. That is iterative deepening (Korf 1985): where each step costs four times the one before, all the failed ones cost a third of the last.

Five things beside it, each found by measuring the first:

| what was done again | now |
|---|---|
| a claim of fourteen facts was sought whole | the facts that do not follow at once are sought, each at its place: Γ ⊢ φ ∧ ψ iff Γ ⊢ φ and Γ ⊢ ψ |
| eight loops for all the claims together | eight for each: `containers/schedule.oro` has eleven claims in two places, and the ones in the second got none |
| "which word holds this number?" was asked of every loop of the program, when the ones it rests on said no | it is asked of every variable of those loops, and there it ends. Most often the answer *is* no |
| the same questions were put to the prover after each round, a hundred of them in `num/balance.oro`, and most were answered no each time | they are sought once, of all the loops they rest on |
| a table's size was asked beside the claims, and every claim was proven a second time for it | the claims were proven by then, or the program was refused: they are facts |

**A claim still open after all that is asked of every loop there is, as before**, so no program is refused by this.

## 3. What failed first

- **A question was asked only of the variables it rests on**, on the argument that Γ₂ cannot help where it shares no variable with Γ₁. `examples/containers/desk.oro` then held a counter as an integer of any size: `served + 1` is in the word because of *another* counter of the same loop, which it shares nothing with. But they go round together, and that is what they share. So the unit is the loop, and the argument is right of loops.
- **Claims that share no loop, searched apart**: no program was faster (six measured, 0 to 3%), and it was taken out.
- **A question asked in rounds, as a claim is**: `examples/num/balance.oro` came out of the first form slower, 12.9 s for 8.9 with its library's claims remembered. A claim's rounds end when it is proven; a question's answer is most often no, so every round's work was for nothing. Asking again only where a round had found something new gained nothing more, measured on three programs, and was taken out.
- **Each fact of a claim asked again before the search, with the whole of the prover**: `examples/logic/linkrev.oro` took 7 to 9 s where it had taken 4. What costs there is what tables hold, and a fact that wants that is open. They are asked up to it and no further.

## 4. Measured

Each pair by two compilers at the same moment, nothing remembered, the emitted text the same byte for byte in each.

| program, target | before | after |
|---|---:|---:|
| `access/who.oro`, windows | 76.0 s | 28.2 s |
| `containers/schedule.oro`, go | 34.3 | 23.7 |
| `text/expenses.oro`, go | 61.1 | 43.7 |
| `num/balance.oro`, go | 13.7 | 13.2 |
| `logic/linkrev.oro`, go | 9.04 | 9.03 |

Every example (467 on each target), each compiler with a store of its own, on a machine that had other work: Go **717.9 s → 619.2 s**, Windows **1,609.1 → 1,453.6**. The text and the messages are the same in all 934 pairs. Most of the gain is of three programs, and most programs have no claim that needs a search.

## 5. Not built

- What the search costs still is the questions' size: every fact of a `main` is a fact beside each. A call that stays closed is the cure ([modular-research](../../docs/modular-research.md) §4, items 2 to 4).
- `examples/text/expenses.oro` still searches 27 loops for one claim about a table of rows, ten seconds of its compile: a claim of what is in *another* table's range, which wants the loops that filled both.

## Paid and bought

| | |
|---|---|
| **compile time** | §4; a program with no open claim takes what it took |
| **run time, code size** | none: no emitted byte changed |
| **proofs, refusals** | the same, over the 934 |
| **compiler** | about 200 lines (`ir/narrow.go`, and the rounds in `ir/prove.go`) |
| **language** | none |
| **rules made less general** | one: a question of which word holds a number is asked of the loops it rests on, and not of the whole program. No example changed by it |

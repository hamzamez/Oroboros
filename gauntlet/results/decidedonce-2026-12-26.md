# A program's loops are searched once: 2026-12-26

[modular-research](../../docs/modular-research.md) §4 asks to measure first where the time goes. It went into deciding one body again and again.

## Measured

`main` of `json/squeeze` is 3,900 statements, of `types/infer` 7,000: programs of 300 lines, everything inlined. Each analysis of it, by who asks (seconds on a machine in use, so only their ratio says anything):

| the decision | squeeze, before | now |
|---|---:|---:|
| of the copy whose marks carry their calls' arguments | 5.5 | 2.9 |
| for the claims | 5.4 | 0.25 |
| of the fits | 6.8 | 0.23 |
| after the claims are gone | 7.1 | 0.27 |
| after the guards | 6.0 | 0.21 |
| ten more, after each representation | 0.3 to 1.2 | 0.2 to 1.2 |

Five decisions at the whole price came before the program's representations were chosen. The dozen after it cost a twelfth each, since they begin from the invariants of the one before ([heads](heads-2026-12-20.md)).

## Why it is sound

Let F be a loop's round, monotone on facts. An x with init ⊑ x and F(x) ⊑ x is above the least fixed point (Tarski 1955), whoever thought of it. So what an earlier decision found is **asked**, in one round, and used only where the round gives it back.

The first five were left out because the claims, which are there until they are proven, tell the analysis more. That is a reason to ask, and it is asked. What held under a claim since proven holds without it; what does not hold is searched as before.

**And from the copy to the entry.** The first decision is of a copy of the program, its marks carrying their calls' arguments. The two are one program with their loops' variables of one name, so the copy's invariants are given to the entry and asked there (`Func.HeadsOf`).

Under `-checked` nothing is carried, as before: there the premise is false.

## And within the one search

**Whether a loop ends** is the decision's question, and its proof was a fifth of a loop's analysis. It was made in each round of the loop outside, where what a round answers is thrown away with the round. While the outer loop climbs it is now left to who reads it, which is one place: what is known past a loop is known only
if the loop ends (`intervals.halted`). **What a loop reads of outside itself** is a function of its text, and was walked for at each of its searches; it is walked once.

| of the search's processor time | before | now |
|---|---:|---:|
| `json/squeeze` | 7.8 s | 6.5 s |
| `types/infer` | 19.2 s | 17.3 s |

**What the search is made of** in `types/infer`: 47 loops of the source are 92 in `main`, and their bodies are evaluated 4,836 times, 3,154 of them in a second or later copy of a loop. In `squeeze`, 30, 40, 2,286 and 704. So a definition decided once is worth two thirds of the first and a third of the second.

**And no record of an answer wins it.** Counted over all analyses of `infer`, 59,191 evaluations:

| what a record could answer | evaluations |
|---|---:|
| a loop whose text and facts are another's, its copy's | 222 |
| a loop inside a climbing one, asked what it was asked before | 3,548 |

Staging makes each copy a text of its own, and in a climb nearly each question is new. Four fifths are in 57 searches of loops with ten or more loops inside; the largest, of `main`, has 91 inside and takes 6,986. What is left is to have less text: a call that stays closed ([modular-research](../../docs/modular-research.md) §4, items 2 and 3).

## What failed first

The test asked for Go, whose definitions are not kept as functions, so there is no copy and the second fault did nothing.

## Paid and bought

- **Lines**: 28 of `ir/heads.go`, 45 of `ir/interval.go`, 4 elsewhere, 70 of a test (`TestAProgramsLoopsAreSearchedOnce`, with `PlantVerdictsHeadsUnasked`, `PlantCopysHeadsUnread` and `PlantHaltsAskedEachRound`).
- **Compile time**: `json/squeeze` on windows, analyses 13.9 to 6.4 s of processor time, on a machine in use; `types/infer` 62 to 22 s of all analyses' time, the same. To be timed on a quiet machine.
- **Emitted text, proofs, refusals**: none changed. Every program and library file compiled by each compiler, twice, once a step: 299 programs for windows, 399 for Go, 250 for the browser and 221 for the JVM the same bytes and the same counts, and the others refused by both

## What is left

A program whose definitions are kept as functions is staged again, and its loops have other names, so they are searched once more: 2.7 of the 22 s of `types/infer`. The one search left is of the whole program inlined, which is items 2 and 3 of the design: a definition decided once, its callers with its header.

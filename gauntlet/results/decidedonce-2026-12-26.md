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

## What failed first

The test asked for Go, whose definitions are not kept as functions, so there is no copy and the second fault did nothing.

## Paid and bought

- **Lines**: 28 of `ir/heads.go`, 4 elsewhere, 60 of a test (`TestAProgramsLoopsAreSearchedOnce`, with `PlantVerdictsHeadsUnasked` and `PlantCopysHeadsUnread`).
- **Compile time**: `json/squeeze` on windows, analyses 13.9 to 6.4 s of processor time, on a machine in use; `types/infer` 62 to 22 s of all analyses' time, the same. To be timed on a quiet machine.
- **Emitted text, proofs, refusals**: COMPARED

## What is left

A program whose definitions are kept as functions is staged again, and its loops have other names, so they are searched once more: 2.7 of the 22 s of `types/infer`. The one search left is of the whole program inlined, which is items 2 and 3 of the design: a definition decided once, its callers with its header.

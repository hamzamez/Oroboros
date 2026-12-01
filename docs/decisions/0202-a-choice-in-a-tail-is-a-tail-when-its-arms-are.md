# 0202 — A choice in a tail is a tail when its arms are

Date: 2026-12-01
Status: Accepted (hamza, 2026-12-01: "I agree to the recommendations, when the algebra demands more, let me know", and, told that it demands `if` too,
"yes on B", on [set-aside-2026-12-01](../set-aside-2026-12-01.md) §4). Reverses [0015](0015-loop-and-again.md)'s "never under an `if`" and item 4 of
[0076](0076-a-case-in-a-tail-is-a-tail-when-its-arms-are.md), and completes its item 1. **Built**: [tails](../../gauntlet/results/tails-2026-12-01.md).

## Context

ADR 0076 closed the tail sort under a sum's eliminator and left out 𝔹's, `if` and the guarded choice, because "an `if`'s condition can always move into
the loop's guards". It cannot where it reads a name the arm bound: a binary search reads its middle once and chooses by it (the book's finding 304). And since ADR
0162 gave a pattern a guard, the same choice with a scrutinee compiled: `case m { _ if a[m] < t -> again(m + 1, hi); _ -> again(lo, m) }`. One term
had two verdicts by its spelling.

## Decision

1. **The Tail sort is closed under every sum's eliminator**: `case e { pᵢ -> tᵢ }`, `case { φᵢ -> tᵢ; else -> t }`, `if c { t } else { u }` and `if c { t }`,
   whose other arm is (), are Tails when each arm is. 𝔹 = 1 + 1 is a sum.
2. **Why it is sound** is ADR 0076's item 2: step ∘ [t, u] = [step ∘ t, step ∘ u], and the eliminator runs one arm, once, now. The core term is the one that a
   clause list is, `(if c t u)`, so nothing below the reader changes.
3. **Only in a tail**, as ADR 0076's item 3.

## Why not

- **ADR 0015's reason**, that the clause list is the loop's whole control flow: it was no longer so since 0041 and 0076, and it asked for a computation to be written twice, once a
  guard.
- **The guarded choice alone** (A): `if c { t } else { u }` is `case { c -> t; else -> u }`, so it would be two verdicts of one term again.
- **A jump in a statement that is not last**, `if c { again(x) }; rest`: it is `if c { again(x) } else { rest }`, which is written. A statement whose value is discarded is no tail.
- **A tail inside an operand**, `1 + if c { again(x) } else { 2 }`: K ∘ [g, h] = [K ∘ g, K ∘ h] would give the jump an operand waiting for it, which is recursion (ADR 0014).

## Consequences

- A loop's exits are read off its arms and the choices that end them, not off the arms alone.
- A cell or a buffer written in an arm that jumps is carried by the back edge, as in any clause.

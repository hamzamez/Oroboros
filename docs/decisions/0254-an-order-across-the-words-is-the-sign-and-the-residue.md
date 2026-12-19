# 0254 — An order across the words is the sign and the residue

**Status**: accepted, 2026-12-19. Amends [ADR 0033](0033-an-integers-representation-is-chosen-on-the-ir.md) item on order operations, whose rule it
extends to the one case it refused.

## Context

An integer is held in the signed word S = [−2⁶³, 2⁶³) or in the unsigned one U = [0, 2⁶⁴), by its fact. The map between them, q, is the identity where
they meet and preserves no order elsewhere, so ADR 0033 computes an order operation in a word that holds both operands. Where one is past 2⁶³ and the other
may be negative there is none, and `u < k` was refused on Go, windows and the JVM: "no realization holds both". The browser, which holds the two in
ℤ, accepts it since [hidden](../../gauntlet/results/hidden-2026-12-19.md), so a portable program was refused for how two values are held.

## Decision

ℤ is its negatives below its naturals, and u is a natural. So for u ∈ U and k ∈ S

    u < k  ⟺  0 ≤ k ∧ u <ᵤ q(k)        and the same of ≤ and =
    u > k  ⟺  k < 0 ∨ u >ᵤ q(k)        and the same of ≥ and ≠

where q(k) = k on the arm that reads it, k being in both words there. The words' selection writes it so (`ir/words.go`, `orderAcross`): one test of a
sign more than a comparison, in the host's own `&&` and `||`.

## Why not

- **In two words, or ℤ**, the next rows up, which hold both: the same two tests after the double word's order is specialized at a high digit of 0, reached by
  widening both and folding back. On ℤ it allocates.
- **Refused, as before.** A refusal is for a program that is wrong or a thing that is not built, and this is neither.
- **The quotient and the remainder too.** A quotient of u by a negative k may lie below −2⁶³ and needs two words for its value, so the identity is not of
  the words alone; no program asks. Refused still, with the same words.

## Consequences

A comparison of a 64-bit hash with any `Int` is accepted on every target. The comparison is an `if` of the IR by the time it is printed, and what its guard
proved has been read by then, so names that state it are dropped as a decided comparison's are.

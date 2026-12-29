# 0314 — A condition may ask what a given set is a part of

Date: 2026-12-29
Status: Accepted (hamza, 2026-12-29, to [bodies-research](../bodies-research.md) §4)
Follows: [ADR 0311](0311-a-definition-over-sets-is-a-family.md), [0312](0312-several-bodies-are-an-if-and-the-proof-chooses.md), [0213](0213-a-range-is-a-static-set-and-erased-or-refused.md)

## Context

A table of bytes is sorted by counting and looked through with 256 marks; a table of any integers is not. Which body is right depends on the set a definition is given. The test cannot be one of the values: to ask of a million entries whether each is below 256 costs a pass.

## Decision

1. **`S ⊆ T` may be asked in a condition**: of an `if`, of an arm of a `case` or of a loop, itself or under `&&`, `||` and `!`. S is given while compiling (ADR 0311), so it is a truth value known there, and the member at each set has one body.
2. **It is decided by the sets as they are written**: of sets of numbers as parts of ℚ, ranges, grids and the doubles alike (`0..9 ⊆ D(1, 0..10)`), of products and records part by part, of tables by their elements, and of two kinds of value it is false. An empty set is in every set. **Nothing is asked of the prover**, so a better one never changes an answer.
3. **Where this has no rule the program is refused**: a set with a condition no range says, an end only a run knows, two unions of tags.
4. **A definition that asks looks at its set**, so no other proves it at texts (ADR 0313), nor one that names it: its body there is another body.
5. Anywhere else `⊆` stays refused, as every operator on sets in a computation (ADR 0073).

## Why not

- **Two names for one function**, `sort.bytes` and `sort.by`. Who writes a function over S would have to choose, and cannot.
- **`if proven(φ)`** (ADR 0312's "Why not"): its answer would be the compiler's and not the program's.
- **Asked of the set a table is known to have, where S is left out.** What is known grows with the prover, and with it another body would run. The set left out is the whole sort (ADR 0066), and the quicker body is asked for by saying S.
- **`⊆` as a truth value anywhere**, `b = S ⊆ T`. It would be sound. No program needs it, and a set's operator in a computation has one refusal today.

## Consequences

- A function given two sets may answer differently at each, as one given two numbers may. Where its `ensure` has one solution, as a sort's has, it cannot.
- Built: [sortany](../../gauntlet/results/sortany-2026-12-29.md).

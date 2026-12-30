# 0320 — A function of the logic says the set of its values

Date: 2026-12-30
Status: Accepted
Follows: [ADR 0230](0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md), [0268](0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md), [0299](0299-a-function-of-the-logic-may-take-a-function.md), [0311](0311-a-definition-over-sets-is-a-family.md)

## Context

A definition that calls itself is a function of claims, given by its equation and never run. Its values were `(Int)` or `(Bool)`, and what set they lie in was a theorem's to say. Three things came of it.

- **The theorem had to be named at every use.** `algebra.folded`, a table put together by an operation, was of integers alone. That a fold of bytes by an operation on bytes is a byte was `folded_stays`, with `from_stays`, `split_in`, `grouped` and `longer`
  beside it, each with two numbers `lo` and `hi` for a set the program had already named.
- **A tree of sums was of integers alone**, its set two numbers in its record, and a premise in each of its functions.
- **A header said less than it knew.** `list.length(tails, l)` is of `0..l`; it said `(Int)`, and each walk of a list first asserted a theorem.

## Decision

1. **Its result may be any set of integers**, `(Nat)`, `(0..n)`, `(S)` for a set it is given, `{ x ∈ S : φ }`: `fn folded(S, t ∈ Array(S), n ∈ 0..len(t), m ∈ Way(S)) (S)`.
2. **That its values lie there is proven once, by the induction it is defined by**: its body is in the set where each use of itself, at something smaller, is. A use that is seen to fall nowhere proves nothing, and the definition is refused.
3. **What is proven is known of each application, where its arguments are in their sets**, and where the functions it is given keep to theirs: that `op` answers a byte of two bytes is a law of the `op` given, and is asked of it. A symbol whose set was known of any function would be a false axiom.
4. **It has no term at texts** where it answers in a set it is given or takes a function that does, since the logic's values are numbers and truths. So what is so of it is proven at its own set, and not for every sort at once (ADR 0313).
   *Amended the same day* ([textspec](../../gauntlet/results/textspec-2026-12-30.md)): the logic's values are texts too, so it has one at texts wherever its body has a meaning there, and is asked at its own set where it writes a number for an element.

## Why not

- **An `ensure` on it.** It says more than a set does, by a formula that names the value; the proof is the same induction. A theorem says it, by name, where it is needed; a set is asked at every use and has to stay cheap.
- **The set known whatever the functions are.** Tried first: `fold(n, fn(a, b) { a + b }) <= 9` was proven of an operation declared on `0..9`. It never shipped.
- **The set asked at each use, and proven nowhere.** Each use would be the induction again.

## Consequences

- The tree of sums is of any set, `fenwick.new(0..2^32 - 1, things, algebra.modulo(2^32).plus)`, its set no part of its record; seven theorems of `next/algebra` and one of `next/fenwick` are gone, and `list.counts`.
- The prover needed four things of its own, each a rule about how a law is used: [setofvalues](../../gauntlet/results/setofvalues-2026-12-30.md).
- Texts as a value's sort: built the same day (item 4). Not built: `x ∈ S` of a set that is given, in a header's formula.

# 0237 — A spec's equation is of its sets, and a proof may be by cases

Date: 2026-12-13
Status: Accepted (hamza, 2026-12-13: "let the algebra pick what is next … recreate a famous program or a famous algorithm", "carry on, follow the algebra where it leads"). Corrects
[ADR 0230](0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md), whose equation was believed past the sets it was proven in, and completes it.

## Context

The sieve of Eratosthenes, proven, is the assessment's first program. Its lemmas speak of `left(n, k)`, what is left of n when k is taken away as often as it can be, with k ∈ 1.., and of `many(n, k)`, how often.

`spec many(n ∈ Nat, k ∈ 1..) (Int) { if n < k { 0 } else { many(n - k, k) + 1 } }` defines a function because n falls at each use of itself, and n falls because k ≥ 1. That is proven in the sets, where the spec is
defined. The equation was then a hypothesis at every application, in them or not. At k = 0 it says many(n, 0) = many(n, 0) + 1, and from that everything follows: `10 / k` was accepted at a k that may be 0, since 2026-12-12.

## Decision

1. **The hypothesis is x̄ ∈ S̄ ⇒ f(x̄) = e.** It is true at every x̄: in the sets by the descent, and past them f is some function no one says anything of. It is the conservative extension ADR 0230 meant.
   An application past its sets is not refused, only unknown, so `k > 0 ⇒ many(n, k) >= 0` may be written with no order among its parts.
2. **A lemma's choice may be by a claim**: `if left(p, k) == 0 { … } else { … }`, or `if ∀ i ∈ … : φ`. A lemma is never run, so its condition need not be computed; φ ∨ ¬φ, and each case has its own for a fact.
3. **A lemma may be used at any term of the logic**: `assert times(k, many(n, k))`. The term is named, an unknown with what it is for a fact.
4. **Both are refused in a loop's round**, inside a proof. The unknown is one value and the claim is another at each round, and one value for both would be a contradiction.
5. **What is said of a spec bears on every application of it**: a premise of left(b, q) is opened where the goal is of left(b − q, q), since the equation relates them.

## Why not

- **An application past its sets refused**, as a call's argument is. A formula is not evaluated in an order, so whether `k > 0` guards what stands beside it is a question of which side is read first, and every formula would
  need a condition that it means something. Dafny does so, and its users write the guard. The implication needs nothing written.
- **A spec total by a value of our choosing**, 0 past its sets. Every proof could then use that 0, which no program text says.
- **A choice by a claim in a program.** It is run, and no machine decides ∀ over ℕ. `-checked` runs what is finite (ADR 0232).

## Consequences

- A proof by a spec's equation shows its arguments in their sets, which a range, a test or a premise does. No proof of the corpus was lost, and ten that were timed took 0.90 to 1.03 times as long.
- `examples/logic/eratosthenes.oro` proves the sieve with both its shortcuts, the start at p·p and the stop at √n, by nineteen lemmas, each a line or a few.

# 0181 — A sort owes its comparator's law over its elements; the rank is guarded by membership

Date: 2026-11-26
Status: Accepted (hamza, 2026-11-26, on [sortensure-research.md](../sortensure-research.md) §5:
"(A) Law at parameter", and for decisions 2 and 3 "Both"). Amends
[ADR 0177](0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md) decision 1 and
[ADR 0180](0180-a-preorder-is-read-through-its-rank-licensed-by-a-proof.md) item 3. **Built**:
item 2, the guarded rank ([rankrange](../../gauntlet/results/rankrange-2026-11-26.md)); the rest in
the order below, all of it by [ADR 0231](0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md), which found freq's law needs no induction.

## Context

ADR 0177 decision 1 has a call owe c's laws; sorted-research §1 offered a conditional `ensure`
refusing no call; the two were not reconciled. Measured (sortensure-research §1): with
`c ∈ order.Preorder(Int)` at `sort.by`, every arithmetic comparator's law is proven at its call in
about 2 s, and freq is refused, its `wcmp` a loop over word indices whose laws over every integer
need induction and reads outside its domain.

## The derivation

1. **freq's comparator is a pullback**: wcmp = lex ∘ (w × w), w a word's bytes; the pullback of a
   total order along any function is a total preorder, so its laws are lex's at w(u), w(v), w(w),
   ground instances, once the order on strings is an operation with its laws (as plan item 5
   derives equality from each sort's construction).
2. **The rank on S**: the lemma of ADR 0180 holds on S, so c(s, t) ⋈ 0 is read (s ∈ S ∧ t ∈ S) ⇒
   ρ(s) ⋈ ρ(t) where it is assumed and s ∈ S ∧ t ∈ S ∧ ρ(s) ⋈ ρ(t) where it is owed, by polarity:
   weaker and stronger, so sound; over ℤ the guards are true.
3. **A law as a hypothesis of claims only** (the conditional `ensure`) is two Hoare triples, {law}
   body {sorted} and {true} body {safe}, a premise the language has no word for.

## Decision

1. `sort.by(t ∈ Array(S), c ∈ order.Preorder(S))`: a call owes the law over t's element set and
   gains sorted(r).
2. The rank reading is guarded by membership (item 2 of the derivation), so a law may range over
   any S.
3. The order on strings, and on tables, is derived with equality (plan item 5), its laws stated
   once; freq's `wcmp` its first program, rewritten as a pullback of it.

The order of building, so that no step refuses a program the corpus compiles: the guarded rank
(item 2); then plan items 3–5, item 5 with the order (item 3); then `sort.by`'s `ensure` with the run
table and dead-buffer elimination (ADR 0177 item 4), freq's comparator by then a pullback.

## Why not

- **Two entries** (`sort.by` with no law, `sort.sorted` with it): two names for one function, the
  difference a promise, and one body shared by two claims.
- **The conditional `ensure`**: derivation item 3.
- **freq's law by induction** (stage 5): the pullback needs none, and removes freq's loop.
- **The rank over ℤ only**: a comparator over indices, freq's, reads a table at its arguments.

## Consequences

- freq waits on the order on strings for its sort's `ensure`; it compiles as today until then.
- `sort.by` takes a set parameter, a definition over sets (ADR 0066), instantiated per call by the
  static level.

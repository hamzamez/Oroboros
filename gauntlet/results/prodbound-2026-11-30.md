# A product's bound at every iteration: 2026-11-30

Two false claims accepted, ahead of the plan (the book's finding 190), in Theorem 3 of `ir/trip.go` (ADR 0179,
[claimabove](claimabove-2026-11-26.md)) since it was built. Found reading it to add a term to it.

## 1. What was accepted

    fn g(n ∈ 0..3) (0..0) { loop q = 0, p = 5 { q >= n -> p; else -> again(q + 1, p * q) } }        // g(0) = 5
    fn f(n ∈ 0..70000) (0..1) { loop q = 1, p = 1 { q > n -> p; else -> again(q + 1, p * q) } }     // the factorial

A definition's result is a fact of its caller (ADR 0072, [ensured](ensured-2026-11-30.md)), so each was a false fact, and
the second computed a factorial in a machine word.

## 2. The theorem and what was computed

p_k ≤ z.hi · Π_{i<k} uᵢ **for every k ≤ B**, and the fact at a loop's head is of every one of them. So the head's end is
max_k z.hi · Π_{i<k} uᵢ, k = 0 among them. Two errors:
- the product at k = B was taken for the largest, which it is where every uᵢ ≥ 1; a counter from 0 has u₀ = 0, and the entry's
  value was lost;
- past 2¹⁶ back edges, u₀^B was taken for the product, with uᵢ = min(q₀.hi + i·d, F) **rising** in i: u₀ is the least
  factor and not the greatest. It is u_{B−1}^B.

The proof in the file was right and the code computed another thing, at the two ends of its range, k = 0 and large B. The
concrete interpreter's cases (`TestTheLoopRulesAreSound`) start every factor at 1 or 2 and run tens of iterations.

## 3. Faults

`ir.PlantLastProductIsTheLargest` and `ir.PlantFirstFactorIsTheLargest` are the code as it shipped; each accepts its claim
again (`cmd/gen/prodbound_test.go`).

## Paid and bought

| | |
|---|---|
| bought | two false claims refused |
| refusals | more: a product's claim past 2¹⁶ edges is bounded by the last factor |
| emitted text, proofs | the check's |
| less general | nothing that was true |

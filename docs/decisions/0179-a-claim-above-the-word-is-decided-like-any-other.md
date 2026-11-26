# 0179 — A claim above the word is decided like any other, and the decision is exact at every size

Date: 2026-11-26
Status: Accepted (hamza, 2026-11-26: "agree, the uniform rule", on chapter 7 §7.10; then, on the six
programs it refused, "Precision first, then decide", and on the four loops left, "Prove them").
Amends [ADR 0029](0029-above-the-word-one-set-on-every-representation.md) (a claim above the word
enforced at run time), [ADR 0087](0087-a-results-set-is-a-claim-by-its-ends-inside-the-word.md) (a
result's ends inside the word), [ADR 0105](0105-the-decisions-ends-are-192-bit-and-the-double-word-has-two-readings.md)
(192-bit ends) and [ADR 0152](0152-the-one-set-is-checked-where-it-claims.md) item 1 (a fit at
each claim); extends [ADR 0156](0156-an-integer-constant-is-an-element-of-z.md) to ℤ's bit operators.

## Context

hamza asked why §7.10's `wide(n ∈ 0..2^40) (0..2^80) { n * n }` was "checked when the program runs,
where the compiler could not prove it". It could prove it. A result's set was read as a premise, its
ends past int64 dropped (sound for a premise, an obligation unchecked for a claim), and
`signAtRunTime` left such a claim to ADR 0029's fit, which checks the program's one set by sign and
bit length, (−2⁸¹, 2⁸¹) for `wide`, not the claim. Probed: `fn h(n ∈ Nat) (0..2^80)` returned 2⁸² at
h(2⁴¹), checked by nothing; `big-sign` printed −2²⁰¹ + 1 past its claim −2²⁰⁰..2²⁰⁰.

## The derivation

1. A result's set is a claim, an obligation; dropping an end of one is a claim unchecked. Every
   finite end is a conjunct, past int64 a constant of ℤ (`rangeClaim`); a parameter's set, a
   premise, keeps its weakening (`rangePremise`).
2. A claim is decided at its definition, proven or refused (ADR 0072), above the word as inside it.
   `-checked` is for operations, and does not trap a claim inside the word, so not above it either.
   A proven claim's run-time fit is the identity on its domain, a dead test, removed.
3. Deciding claims past 2¹⁹⁰ needs ends past it: an interval's end is exact at any size, the three
   words its fast path and its digits past them, compared by value so a loop's fixpoint test holds.
   Only an end past 2^(2²⁰) is ∞.
4. ℤ's bit operators are its 2-adic operations (ADR 0082), so on closed integers they fold as `+`
   does: &, |, ⊕, ~, <<, >> and `mod`.
5. A product along a loop is bounded (Theorem 3, ir/trip.go): if p ≥ 0 and every continue passes p
   or p · f with f ≥ 0, then p_k ≤ z.hi · Π_{i<k} uᵢ, uᵢ the factor's bound at the i-th edge; where
   the factor is a counter stepping by d, uᵢ = q₀ + i·d, so `acc * i` is bounded by n!, exactly.
6. On the way a false claim was proven: the linear facts held a let-bound constant past int64 as its
   Horner form wrapped in int64, and the logic proved −2²⁰⁰ − 2²⁰⁰ ≥ −2²⁰⁰. A linear term whose
   arithmetic leaves int64 is no linear term: refused as a goal, dropped as an assumption.

## Decision

1. **A result's set claims every finite end** (`rangeClaim`, core/read.go).
2. **A claim is decided at its definition or the program refused**, past the word included;
   `signAtRunTime`'s exception and the claims' fits are reached only under `PlantClaimAtRunTime`.
3. **An interval's end is an integer of any size** (ir/endpoint.go), ∞ only past 2^(2²⁰).
4. **ℤ's bit operators and `mod` fold on closed integers**, a negative count or modulus left as
   the decision's obligation.
5. **Theorem 3, a product along a loop**, beside Theorems 1 and 2.
6. **A linear term never wraps** (emit/linear.go's `bad`); a let past the fragment, x = C + R, is
   held as its sign's weakening x − R ≥ 1 (or ≤ −1).
7. **A kept definition's declared result set is its post**, assumed at each call.

## Why not

- **`-checked` trapping an unproven claim at its own set**: a second rule for claims, where
  `-checked` is for operations; and every program it would have served is proven by items 3–5.
- **Restating the loops' results as `Nat`**: their claims are true, and they would have lost fixed
  limbs for a proof the algebra supplies.
- **Keeping the run-time fit at a claim**: it checked the program's one set, which accepted values
  outside the claim, and nothing where the result was inlined.
- **A larger fixed end** (four or eight limbs): a bound is an approximation wherever it is drawn;
  a claim past it is refused though true.
- **The factorial recognized by its shape**: Theorem 3 is a derivation, covering every product
  whose factor is bounded or is a counter.

## Consequences

- Every program in the corpus compiles, one more than before (`inz`); `big-sign`'s claim widened to
  the truth (−2²⁰²..2²⁰⁰), its false one refused in cmd/build's test.
- Fits at claims are gone from the emitted code; a fit remains where an operation has no finite fact
  (ADR 0152 item 2), and fixed limbs keep their width's traps (item 4).
- popcount's windows binary grew 17% (its constants and products now facts the selection reads),
  run time unchanged.

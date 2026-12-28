# 0309 — Two words are divided by any word

Date: 2026-12-28
Status: Accepted (hamza's rule of 2026-12-07, a program is as fast as a good programmer's; the case found by the one-walk trial)
Amends: items 3 and 4 of [ADR 0149](0149-the-double-word-is-every-hosts.md), and the divisor's rule of [ADR 0104](0104-k-n-star-is-in-base-2-63-the-largest-base-the-decision-proves.md)

## Context

A value past one word and inside two is held in two (ADR 0103). A quotient of one was read back only where it was proven to fit in one word, and a remainder by a word of the run only where that quotient was. Otherwise the dividend and all it came from were integers of any size: `a * b % n` for any a, b and n was 8,329 lines on Windows and `math/big` on Go.

The proof asked for was the premise of the machine's instruction, not of division.

## Decision

1. **A value of two words is divided by any positive word**, a constant or one of the run: `x / d`, `x % d`, `x mod d`. It is the short division (Knuth, TAOCP 2 §4.3.1, exercise 16) of two digits by one, B = 2⁶⁴ and x = h·B + l:

   h = q₁·d + r, r < d, and x = q₁·d·B + (r·B + l), so ⌊x / d⌋ = q₁·B + ⌊(r·B + l) / d⌋ and x mod d = (r·B + l) mod d.

   The second step is the machine's 2-by-1 division, whose premise is that its high digit is below d. That digit is r, a remainder by d. So nothing is asked of x.
2. **The quotient is held in one word or in two**, by its own fact, as every value is (ADR 0079).
3. **A quotient proven one digit saves the first step**: then h < d, and one division gives it, and its remainder. The proof is worth a division, and decides nothing.
4. A dividend that may be negative is divided by its magnitude and the sign put back, on both digits where there are two: (q ⊕ s) − s for s = −[x < 0]. Beside one, a divisor of the run is a signed word.
5. **By a constant this holds on every target with two words; by a word of the run, where the target has the 2-by-1 division** (ADR 0149 item 4), so not on i686.

## Why not

- **Ask the prover harder for the quotient's bound.** For any a, b and n it is false.
- **LLVM's `udiv i128` by a word**: a call to `__udivti3`, which no windows program links.
- **Two divisions always**: measured on Go, a modular product whose quotient is proven a digit is then two hardware divisions for one.
- **i686 by two steps of its `divl`**: its digit is 32 bits, so a divisor of 64 is no digit, and the division is Knuth's Algorithm D. It waits for a program.

## Consequences

The result document is [widequotient-2026-12-28](../../gauntlet/results/widequotient-2026-12-28.md).

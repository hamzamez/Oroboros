# ordacross: an order across the two words (2026-12-19)

Plan item 1 of [assessment-2026-12-19](../../docs/assessment-2026-12-19.md), [ADR 0254](../../docs/decisions/0254-an-order-across-the-words-is-the-sign-and-the-residue.md).

`u < k` of u ∈ 0..2^64-1 and k ∈ -2^63..2^63-1, each in a word and no word holding both, is `0 <= k && u < k`; `u > k` is `k < 0 || u > k`. On Go:

```go
if ((v1 >= 0) && ((v0 < (uint64(v1))))) {
```

## Measured

Each of the six relations, either way round, at 25 corners of the two words, is `math/big`'s on Go, windows, the JVM and JavaScript.

## Found on the way

**A table's literal past 2⁶³ was printed on the JVM as a term**, `(+ (* 18446 1000000000000000) 744073709551615)`, which no javac reads: the initializer's
shortcut for constants passed by the reading of a literal. No program of the corpus has one. It is `-1L` there now, its 64 bits.

## Paid and bought

| | |
|---|---|
| refusals | an order of the two words is accepted on Go, windows and the JVM |
| run time | a sign test a comparison, where there was no program |
| proofs, emission | the corpus's unchanged |
| compiler lines | about 45 |
| a rule made less general | none |

## Witness

`TestAnOrderAcrossTheWords` (`PlantOrderSignUnread`, a wrong answer; `PlantOrderOfTwoWords`, the refusal). `TestWhatNoRealizationHoldsIsRefused` keeps the
refusal, of a remainder now.

## Not built

- A quotient or a remainder across the words, where a divisor may be negative: refused, and no program asks.

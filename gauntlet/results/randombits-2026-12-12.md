# Random terms of ℤ's operations, with an exact oracle, 2026-12-12

[exprform](exprform-2026-12-12.md) was a wrong answer six weeks old in the one place a target has several forms of one operation,
and the random programs (loopcarry-2026-12-01) had no bit operation at all. This is the generator that was missing.

## What it is

A term is made by one walk as three things: its text in J, its value in `math/big`, and an interval holding it. The operations are
ℤ's: + − ·, ADR 0082's & | ⊕ ~ << >> mod, and a conditional, over parameters that end at 2³² − 1, 2⁴⁰ and ±2³¹, with three named
intermediates. The interval keeps the arithmetic inside JavaScript's word, a product past it under a `mod`, so what is tried is the
words' forms and what a program would write. The oracle shares nothing with the compiler (`internal/randterm`). Each term is run at
eight points: on JavaScript a module each (`cmd/gen/randombits_test.go`, 16 fixed seeds and 24 fresh ones a run), on Go and windows
eight to an executable, whose points reach the terms unknown (`cmd/build/randomterms_test.go`, 8 and 16). `ORO_SEED` and `ORO_SEEDS`
repeat a run or lengthen it. With `PlantExprDefaultForm`, the bug before, some of the fixed seeds answer wrongly, so the test can
fail.

## What it found, in its first 300 programs

No wrong answer. One program that compiled to broken Go, and correct programs refused for three causes:

1. **`declared and not used`, on Go.** `0 & (b·b mod m)` is 0 by the absorbing element, a printer's law, written as its literal;
   the remainder it alone had read was counted as read before the folding, and kept its variable. A closed value's operation is
   written nowhere, so it reads nothing: liveness, the least fixpoint, is taken again after the folding (`plan.Closed`,
   `PlantFoldedReads`).
2. **`(a << 20) mod 1000` refused on JavaScript** past the word, where `(a * 2^20) % 1000` is held exactly and reported (ADR
   0150). The rung asks of a statement whether it is the language's or a host's, by a list of names that had + − · / % and the
   comparisons, and none of the operations ADR 0082 added (`langOp`). The same line is why **`(a * 1024) mod 1000` was refused**
   as "mod of a value held in the unsigned word as a pair … not built": a value of U leaves its pair where the pair does not compute
   a use, and a `mod` was no use of the language's (`PlantBitsNotTheLanguages`).
3. **`(a * a) mod m` refused on Go**, the JVM and windows, its dividend past 2⁶³ and held in the unsigned word. On ℕ the Euclidean
   remainder is the truncating one, so it is U's `%`, which every one of them has (`PlantModOutsideU`).

4. **`((a | c) << 24) mod 2^40` refused on JavaScript**, "the result of `|` lies in [-2147483648, 2147483647], and target browser
   computes `|` only where the result is proven in one of -2147483648..2147483647, …", a reason that refutes itself. A pair's high
   digit was the constant 2³² − 1, staging folded its shift exactly, (2³² − 1)·2²⁴, past JavaScript's word, and fusion, which folds a
   closed term to its residue, kept a literal as it was. π_n ∘ π_W = π_n: the term reads the residue, −2²⁴, and that is what is
   written (`inTheWord`, `PlantWideLiteralKept`). Found first as a **wrong answer** on the browser's statements, not yet landed,
   whose first realization asked nothing of its operands; the statements now ask (ADR 0225).

Then 2,516 terms on JavaScript and 1,008 on Go and on windows, all accepted, every answer the oracle's.

## Paid and bought

| | |
|---|---|
| emitted text, run time, size, proofs | none on the corpus |
| refusals | four kinds of correct program accepted |
| the corpus's reports | 9 compiles of `popcount` and `stein` name more operations held exactly: `1 << n`, `x & (x - 1)`, `y >> 1`, always held so and left out of the report |
| compiler lines | 45, ir and ir/plan |
| check time | 3 s on JavaScript, 7 s on Go and windows |
| a rule made less general | none |

## Not built

- The terms on the JVM, whose plain target is to be archived, and with divisions by a variable.
- JavaScript's `mod` of an exact dividend proven ≥ 0 is written as a closure, `r < 0n ? r + m : r`, where `%` alone would do, as
  ADR 0182 has it on the words.

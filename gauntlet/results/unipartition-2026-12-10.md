# unicode's General_Category is a total partition of the code space, 2026-12-10

**What it was.** The next of the night's packages by their algebra. unicode's tables were all declared already (262 of them),
and the acceptance program counted some of their characteristic functions over [0, 0x3000]. The category tables' own algebra,
a partition, had not been stated.

**The algebra.** General_Category assigns each code point one category, so the majors are sets of scalars:
- L, M, N, P, S, Z and C are a partition, pairwise disjoint and covering;
- each major is the union of its minors: L = Lu ∪ Ll ∪ Lt ∪ Lm ∪ Lo, M = Mn ∪ Mc ∪ Me, N = Nd ∪ Nl ∪ No.

Over characteristic functions these are Boolean identities, checked at every point.

## Measured: over all 1,114,112 code points, Go the oracle

`gauntlet/stdlib/acceptance/unicode.oro` gains `partition`, and `unicodeReference` gains the same in Go.

| law | printed |
|---|---|
| no code point in two majors; the code points in exactly one | 0 1114112 |
| χ_L ≠ χ_Lu ∨ … ∨ χ_Lo, and the same for M and N: the points where it fails | 0 0 0 |

**Every code point lies in exactly one major.** Go's `unicode.C` includes the unassigned points (Cn) and the surrogates (Cs),
so the seven majors partition the whole code space [0, 0x10FFFF], not only the assigned scalars. The law was written expecting
a cover of the assigned points, and the program stated the stronger fact Go's tables have. The section runs over every point
in 0.4 s; its 42 operations and 15 loops are all proven.

## What failed first

- **A line beginning with `+`.** J ends an expression at a line break unless an operator ends the line, as Go does, so the sum
  was written with its operators at the line ends.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines, declarations | none |
| coverage | unchanged (the tables were declared) |

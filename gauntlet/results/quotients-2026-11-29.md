# The sort ℚ: a quotient is a number

2026-11-29. ADR 0188's order (numbers.md §10): the specification rewritten, then its steps 1 and 2 and the set of
step 3. Built in a copy while the check of [unstated](unstated-2026-11-29.md) ran.

## The algebra

N is ℚ, the directed union of the grids G(d) = (1/d)ℤ ordered by divisibility (bases-research Theorem 1). What
was built for the chain of powers of ten is its restriction to a chain of that lattice: max is lcm, a sum of
scales is a product of denominators. So the pass changes one structure, (ℕ, ≤, +) to (ℕ⁺, |, ·), and every law
of §6.1 is stated once over it.

- **The numeral is its lowest terms** (p, q). It has a decimal numeral exactly when q has no prime but 2 and 5
  (`Places`), and is spelled p/q otherwise.
- **÷ is N's own operation** (an IR operation that lives between lowering and the pass, as a rounding does): by
  a constant p/q, m·q·sgn(p) at s·|p|. N's closed terms are folded exactly. A rounding of a quotient nothing else
  reads is the rounding of its two operands, so `x = a ÷ b; round(S, x)` needs no grid for x.
- **By an integer of a finite set** without 0, every member divides L, the set's lcm, its least upper bound in the
  divisibility order: a ÷ b = a·(L / b) at s·L, the integer division exact. `total ÷ people < 12.5` with
  people ∈ 1..20 is `total * (232792560 / people) < 2909907000`. The cap is the word's own: an L past it holds
  nothing.
- **`fixed(d, R)`** is the grid's set, and `D(k, R)` is `fixed(10^k, R)`, one type.

## What it buys past the sort

Lowest terms make numerators smaller: 0.0825 is 33/400 where it was 825/10000. The book's program
`n * m * 0.0825 < 3`, whose numerator passed the double word at 8.25 × 10³⁸, is at 3.3 × 10³⁷ and runs in it.
Emitted code multiplies and divides by less (`cents * 0.08` is `* 2`, `/ 25`, where it was `* 8`, `/ 100`).

## What failed first

- A divisor written `0 - 2.5` is an operation on constants, not one, and was refused as data. Closed terms are
  evaluated now, quotients among them.
- **The book's finding 37 was a wall of this step**: a rounded quotient's operands are made of one sign by a
  negation of its own, which Go and windows do not spell, so the first program that divided by data compiled for
  neither. −x is 0 − x, which every target has; a constant divisor's sign is decided when compiling. Finding 38
  (`--7` on JavaScript) was the same negation.
- The lcm's planted fault gave the right answer at 1..12, since lcm(1..11) = lcm(1..12); it is planted at 1..7. And the
  lcm's first cap let 10²³ through, a factor no word holds, refused later and for another reason.
- **A wrong answer, found before it left the copy.** The divisor's set was read off the interval analysis before
  the numbers are integers, and the analysis had no transfer for a rounding: its fact was the unset [0, 0], so
  `round(Int, x) + 1` was a divisor known to be 1, L = 1, and 1000 ÷ 10 was 0. A rounding's fact is its set's now
  and a quotient's is ⊤; and the set is only a *candidate* there, proven on the rewritten function (after the
  roundings' own obligations, whose sets are then facts), or the program is refused. **Corrected
  2026-11-29**: this said that nothing shipped read that fact. The committed compiler's claim check did, and accepted a
  false claim by it ([numberclaim](numberclaim-2026-11-29.md)). It is CLAUDE.md's lesson again, a
  proof from no premise.
- The refusal named the parameters `#0.0` and `#0.1`; the quotient carries their names.

## Witness

`TestAQuotientIsExact`, on four targets: a third three times, degrees, minutes and seconds on `fixed(3600, …)`, the
mean of three prices on `fixed(300, …)`, halves and thirds in sixths, a product of two grids, a negative divisor, a
bound quotient rounded. Planted: lcm as max (an alignment the pass refuses), a product's denominator the lcm
(12.0833 for 6.0417), a negative divisor's sign lost (5.03 for −5.03), a
bounded divisor's lcm one short (1/7 + 1/12 = 0.2167 for 0.2262). `TestARoundedQuotientIsEveryTargets`,
planted with the negation. `TestADivisorIsProvenInItsSet`, planted with the
rounding's fact unset (refused, the proof failing) and with the proof skipped too (0.000 for 100.000).
`TestARationalIsItsLowestTerms`, planted with the numerators alone compared. The old
obligations' test holds, with a division by a constant 0, and a value on a grid that does not hold it.

## Not built

A ÷ by unbounded data outside a rounding (§6.4's rational of any size), numerals in a
base, `float`, √; a number in a table, a map or a cell, as before. Found on the way and older: a literal table
of integers summed with a numeral is typed a table of numbers and refused.

## Paid and bought

| | |
|---|---|
| emitted text | `ledger` on four targets, the same operations on smaller constants (`* 33`, `% 400` where `* 825`, `% 10000`), no line more or fewer; one new differential case |
| proofs | 14,574 of 14,626 operations, unchanged; the loops are [rational](rational-2026-11-29.md)'s |
| refusals | `÷` by a constant or a bounded integer, a rounding's dynamic ÷ on Go and windows, and the second branch of every program whose numerator fitted in lowest terms, accepted; none added |
| run time | not measured: smaller constants, the same operations |
| compile time | not judged |
| compiler lines | with [rational](rational-2026-11-29.md), `core` +21 net, `emit` +15, `ir` +557 |
| language | `÷` outside a rounding; the set `fixed` (a name a program can no longer give a set of its own at that shape) |
| a rule made less general | none |
| the book | chapter 9 §9.4 rewritten, §9.10's code, the summary; findings 37 and 38 fixed |

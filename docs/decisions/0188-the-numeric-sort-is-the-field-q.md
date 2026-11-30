# 0188 — The numeric sort is the field ℚ

Date: 2026-11-28
Status: Accepted; **built in part** (2026-11-29, [quotients](../../gauntlet/results/quotients-2026-11-29.md): the
sort, ÷ by a constant or under a rounding, `fixed`; [numbase](../../gauntlet/results/numbase-2026-11-30.md): `base` and
`sexagesimal`). Amends [ADR 0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md)
(its item 1's sort, item 2's placing of ÷ among the operations that leave the ring, item 4's facts).

## Context

ADR 0086 made one numeric sort, ℤ[1/10], the least ring holding ℤ, every binary float and every decimal
numeral. hamza asked for a more general form, in which a number with a point and a floating one can be
in any base, 2, 10, 60 or another, realized by the host's operations where it has them.
[bases-research.md](../bases-research.md) separates what a base does into three: notation, the grid
("the point"), and the radix of the exponent ("the floating"). A number has none of them. A grid is the
lattice G(d) = (1/d)ℤ, the grids are the divisibility lattice, and ℚ is their union (Theorem 1), so
ℤ[1/10] holds only the grids whose d has no prime but 2 and 5: a third, a sixtieth and every sexagesimal
numeral are outside it.

hamza (2026-11-28): "numbers in any base, I agree", to the note's §9 as it recommends.

## Decision

1. **The sort N is ℚ**, and `÷` is exact on it where its divisor is not 0. `+ − · = <` are ℚ's, all exact
   and decidable. `/` and `%` stay ℤ's. Every value a program has today is in ℤ[1/10] ⊂ ℚ, so no answer
   changes. √, exp, log, the trigonometric functions and pow still leave the sort, one at the root of a
   rounding (ADR 0086's Theorem T, unchanged); ÷ is no longer among them.
2. **A denominator the facts do not bound is held exactly and reported**, ADR 0150's rule carried over: a
   value's facts are its interval and a bound on its denominator in (ℕ⁺ ∪ {∞}, |), and at ∞ ρ is a
   rational of any size. `-words` refuses it, and a program that wants a bounded cost writes a rounding.
3. **No literal syntax for a based numeral yet**: `base(b, digits, places)` in the library, which folds to
   the exact rational with constant arguments. A literal waits for a program that needs one.
4. **The sets' names are `fixed(d, R)` and `float(b, p, emin, emax)`**, with `D`, `Q`, `F` and `F64` their
   abbreviations, all definitions of `lib/num`.
5. **Decimal floats**, `float(10, p, …)`, wait for a program that needs one.
6. **The order**: the specification ([spec/numbers.md](../spec/numbers.md)) rewritten; the sort and the
   denominator fact, with the conformance cases (÷ exact, 1/3 + 1/3 + 1/3 = 1 on every target, `dms` in a
   word); then `fixed(d, R)` and `sexagesimal`, YBC 7289's 1;24,51,10 the first program; then the rational
   of any size and its report; then `float(b, …)` at its trigger.

What enters the language is items 1 and the rounding onto any locally uniform set (Theorem 4). The sets,
the numerals and the printing are a library's, and the realizations each target's.

## Why not

- **ℤ[1/10], with primes added one at a time** (ℤ[1/30] for base 60): each addition is this argument
  again, for less, and ÷ still leaves the ring at the next prime.
- **ℚ refused for its denominators**, ADR 0086's own "Why not". Theorem 3 splits the objection: ÷ by a
  static rational keeps a static grid, so its value is a scaled word like any other, and only a dynamic
  divisor makes the denominator data. That case is ADR 0150's, decided the same way for ℤ.
- **A dynamic denominator refused**: the same refusal at an operation that ADR 0150 removed for integers.
- **A base in the number's type**: a base changes no value (Theorem 2), so two sorts would hold one number
  twice, with a conversion between them that computes nothing.
- **Ada's `b#digits#` now**: lexical, unneeded by any program yet, and no alphabet past base 36.
- **A float of radix 60 as the sexagesimal form**: its wobble is a factor 60, about 4.9 bits lost at the
  worst point (Theorem 5). Time and angles are grids, which have none.

## Consequences

- Division joins the closed operations, so a program divides without a rounding around it, and a rounding
  is written only where a value is put on a grid or a format.
- The core's numeral becomes a rational in lowest terms; `ir/numbers.go`'s scaled word is for any d.
- A loop's denominator can climb forever, so its fact is widened to ∞, as an interval is.
- A rational of any size has to be realized on four targets, windows' by two limb numerals.
- The cost of a program that divides by data in a loop is paid in denominators that grow with it, and the
  report says so.

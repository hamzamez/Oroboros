# 0211 — A closed constant in U is the unsigned word's literal

Date: 2026-12-04
Status: Accepted (amends [0210](0210-legality-is-decided-before-a-representation-is-chosen.md)'s consequence on constants;
[stepfive-2026-12-03](../../gauntlet/results/stepfive-2026-12-03.md), the differential with the evaluator by default)

## Context

ρ of a value is its proven fact's (ADR 0079, 0150): the signed word S where S holds it, the unsigned word U where U does, the
double word E, and ℤ only past them. The rung above the word (`ir/big.go`) is a least fixed point of supply and demand, and one
rule supplied it with every closed constant term outside S, on the premise that bounded-by-default refuses such a term as a
word. That premise predates U being chosen on the same IR: 2⁶⁴ − 1 is a point of U, and every target with a word realizes U.

Four exceptions had grown beside the rule, each found by a program the rule refused or took to ℤ:
- a closed constant in U joined with a residue mod 2⁶⁴ is the residue's literal (windows32's fnv64, printed);
- a closed constant in U beside a residue or a value of U past S, under + − ·, is U's literal (σ printed, ADR 0210);
- a residue's spine (Fuse's `hi·10¹⁵ + lo` under the target's own `+`) is a literal (chapter 7's hash64);
- on a target with no bignum, a value of U at `decimal` is no demand (windows' print_int, whose arms above the words are
  dead for it).

A fourth was met with the evaluator by default: `digitsum(2^64 - 1)` on windows, where the rung ran for another reason and took
the constant to ℤ, and the digit sum's loop with it, losing its bound (u64-digits).

## Decision

1. **A closed constant term whose value is in U = [0, 2⁶⁴) is not supply to the rung on a target that realizes U** (its own
   unsigned word or a pair of digits). It is U's literal, chosen by the words pass after the rung, as any value of U is.
2. **Where an exact value demands it**, it is widened as a point, spelled exactly in the rung (`bigConst`), never through
   U ↪ ℤ: a constant needs no conversion, being its own value in every representation.
3. The four exceptions are removed. The first three are this rule's instances: each constant they spared, the spine's
   hi·10¹⁵ included, is a point of U. The fourth is the dead arm's (holdsWide, the same day): print_int's `decimal` arms are
   dead for a value of U, their π ⊥ and inside S, and a statement that never runs asks for no rung.

## Why not

- **Keep the exceptions**: each is the rule at one shape of program, and the next shape was a fourth refusal. A list of cases
  where a derivation exists is what the rule forbids.
- **Supply every constant outside S and widen U ↪ ℤ** where U meets ℤ: U ↪ ℤ is not built on windows (u128-2026-11-19), and a
  constant needs no conversion.
- **Keep the dead arm's `decimal` from running the rung only** (`holdsWide`, done the same day): right, and not enough. The rung
  runs for live reasons too, and then took every constant of U with it.

## Consequences

`ir/big.go` loses three exception blocks and one clause for one predicate (`uLiteral`); `PlantResidueSpineExact` and
`PlantDecimalDemandsU` are gone with their rules. `PlantUConstantSupply` restores the old supply rule: σ printed
(`TestTheSignedReadingOfAnUnsignedWordCompiles`) and chapter 7's hash64 on Go (`TestIntIsTheIntegersAtTheBoundary`) are
refused under it, and windows' printed hash (`TestPrintIntIsTotalOnTheIntegers`) under it with `PlantDeadArmAsks`, the two
rules that each hold it.

A constant of U had been ℤ wherever the rung ran, and one program leaned on it: the book's `square(4000000000)` printed, whose
main yields io.print_int's n, 1.6·10¹⁹, into a result that claims nothing, typed `int`. Such a result is held as its yields are
(ADR 0062 item 8), which the rung applied to ℤ and the words pass did not apply to U: it is now U's where every yield is proven
in U and one outside S (`resultsInU`, `TestAnUnclaimedResultIsHeldAsItsYields`, `PlantUnclaimedResultInS`). A value of U that
is no constant still cannot be printed on Go through io.print_int, which demands it in ℤ: U ↪ ℤ, not built, as before.

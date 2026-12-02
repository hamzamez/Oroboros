# 0208 — An ascription chooses no representation

Date: 2026-12-02
Status: Accepted (completes ADR 0150; amends ADR 0034's rule (D))

## Context

ADR 0034's least fixed point of supply and demand lists among its demands "an ascription above the word (a claim inlined, whose
value is its operand's: ADR 0079)": an inlined definition's declared result above the word made the rung hold its operand in ℤ.
That was ADR 0079's consent, a claim above the word choosing the rung. ADR 0150 withdrew consent ("no declared set consents; ρ alone
chooses"), and ADR 0179 made such a claim one the decision proves at its definition; the rung kept the demand.

The book's `integers/down.oro`, `fn square(n ∈ Nat) (Nat) { n * n }` and `square(n) / 2^40` for n ∈ 0..2⁴⁰, showed what it cost:
n·n ∈ [0, 2⁸⁰] lies in the double word E (ADR 0103, 0149), so ρ, the least row whose domain holds the fact, is E, and the quotient is
back in the word. Go held n·n in `big.Int`, the JVM in `BigInteger`, and windows refused the program (its K(ℕ\*) division instance
compared a value of U with one of fact ⊤).

## Decision

An ascription above the word demands nothing of an operand the double word's selection holds. That selection is read at the
rung's input as the pipeline takes it after the rung, on a copy with the keeping ascriptions erased (as the rung erases them),
and D_A (ADR 0150) reads the same selection, so a value the double word holds is demanded by neither: before, D_A's copy kept the
ascription, which the selection counts as a use leaving E, and so sent the value to ℤ wherever it reached no sink. A value the
selection does not hold (its use a function's result, a host's word) is demanded as before, by the ascription or by D_A; on a
target with no double word (JavaScript, i686) nothing changes.

## Why not

- **Keep the demand**: it is ADR 0079's consent, which ADR 0150 withdrew; it costs a bignum on Go and the JVM, and a refusal on
  windows, for a value two words hold.
- **Drop the demand everywhere**: where no double word exists, nothing else would hold a value past the words that reaches no
  arithmetic past them (a claim over a join), and D_A takes only operations. Measured first where it is safe.
- **Drop the demand wherever the operand's fact lies in E**: built first, and wrong: `grow(x)` returned as an export's unstated
  result, a use E cannot hold, was then neither E's nor demanded (`TestTheConsentToTheRungAboveIsAClaim`), and `fact(30)` at a
  map's word value lost its refusal in the program's terms. The selection decides, not the fact.
- **Read an ascription as a π inside the double word's selection** (its uses its operand's): the same algebra, but the pipeline's
  own selection never sees a keeping ascription, so the copy is made as the pipeline's is, with them erased.

## Consequences

`down.oro` compiles on windows, and on Go and the JVM in two words instead of a bignum; with inputs unknown to it (a loop's
counter printed through windows' `print_int`, which is no sink), on windows too. Chapter 7's listing of `down.oro` changes with it. `PlantAscriptionDemands` puts
the demand back; `TestAnAscriptionKeepsTheDoubleWord` (`cmd/gen`) sees it; `gauntlet/differential/cases/ascription-double.oro` runs
the quotient near 2⁸⁰ on four targets.

# 0197 — A header's set is a claim, whatever it is a set of

Date: 2026-11-30
Status: Accepted, by derivation (hamza, 2026-11-30: "always mathematical and algebraic, follow the algebra where it
leads"; a false claim accepted goes ahead of the plan, assessment-2026-11-16 §3.4). Amends
[0028](0028-a-definitions-contract-is-checked-at-its-calls.md), [0072](0072-a-declared-result-is-a-claim-decided-at-its-definition.md)
and [0170](0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md). **Built**
([setclaims](../../gauntlet/results/setclaims-2026-11-30.md)).

## Context

f ∈ Π(x ∈ P). R is Hoare's triple {x ∈ P} f {f(x) ∈ R}. Its rule of consequence uses the triple in one way: a caller that
**owes** x ∈ P may **assume** f(x) ∈ R, and the body, which may assume x ∈ P, **owes** f(x) ∈ R. Four sets escaped it:

| set | at the call | at the definition | since |
|---|---|---|---|
| the whole word, `-2^63..2^63-1` | not owed: "every `int` is held in a word" (ADR 0026), false since ADR 0147 | decided | 0028 |
| a target's name of a range, `go.Word` | not owed | not decided | 0064 |
| a lent buffer's elements, a map's values | not owed | not decided | 0020, 0058 |
| a table's elements | owed (0170) | not decided | 0072 |

What the body was decided under, and what its `ensure` told the caller, was then of values nobody had: `g(2^63 + n)` at
`fn g(v ∈ -2^63..2^63-1) (r ∈ Int) ensure r <= 2^63 - 1 { v }` made a read past a table's end provable, and it compiled.

## Decision

1. **A range is a range.** A definition's parameter in the whole word is owed at its call as any other. A host's is not
   marked: its call is a sink of the word, which the representation refuses (ADR 0150).
2. **A target's manifest set is what it names**, in a header as in an ascription: `go.Word` is -2^63..2^63-1, at a
   parameter and at a result.
3. **A lent buffer's elements and a map's values are owed at the call**, χ of the set by its construction: a table's
   formula (0170), and a map's as its table of values, vals(m) = m ∘ keys(m). Both are the IR's to decide, and the
   buffer's the logic's.
4. **A result's set is decided at the definition by the same formula**, for a table, a map, a component that is one, and
   what is left in a buffer lent; the IR's element interval first, then the logic. `-checked` clears no claim, of a table
   as of an integer (0072).
5. **A kept definition's result is in its header's set and its body's hull**, and not in typing's type of it.

## Why not

- **Assume nothing of a parameter that is not owed** (drop the premise where the obligation is missing): sound, and the
  header would say less than it is written to. The obligation is what makes a header worth writing.
- **Leave the word vacuous where the argument is held in one**: which representation holds a value is chosen from what is
  proven of it (ADR 0150); a claim that reads the choice back is circular.
- **A run-time check at the call**: ADR 0029's, removed by 0179 for the same reason, the claim is the program's to prove.
- **Decide a lent buffer's claim at each instance**: the definition alone decides it once; over a function parameter,
  where the definition cannot, it is left as it was, nothing assuming it.

## Consequences

- An export of a table of words whose elements are not proven in the word is refused under `-checked` too, where it
  trapped; `(Array(Int))` says the integers.
- A table of tuples' or of records' elements, a buffer's of them, and a table a variant holds, are owed and decided since 2026-12-01
  ([prodelems](../../gauntlet/results/prodelems-2026-12-01.md)), and a result's claim over a sum is its cases'. This document said none
  of them was a premise any body is decided under: a table of tuples' hull was, and a read past a table's end compiled.
- Not built: a table of tables'.

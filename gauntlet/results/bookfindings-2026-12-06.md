# The book's open findings: 300, 303, 309, 307, 305, 306 (assessment-2026-12-06b item 4)

Date: 2026-12-06, the order the plan gives. Each was run first, on the commit after [claimsonce](claimsonce-2026-12-06.md).

| | finding | today | done |
|---|---|---|---|
| 300 | a result bounded only by an invariant relating three terms is ⊤ at its claim | refused: the book's quotient, and binary search without its defensive first arm (`m + 1` past the word) | **fixed**: an assumed conjunction propagated to its fixed point |
| 303 | a loop variable started from a conditional or a shift is no term the entry check reads | **accepted** already, both forms | nothing: fixed by the evaluator, unrecorded until now |
| 309 | the length of a rule handed to a host is not the rule's | **accepted** already, as an export and through `main` | nothing: fixed by the evaluator |
| 307 | a variant at an entry point's parameter refused as a closure | **compiled**, to its tag and slot: a refusal had gone | **refused again**, as ADR 0165's |
| 305 | the JVM's result `long` for a result claimed inside 32 bits | as reported | set aside, below |
| 306 | no zero of a record with a table component | as reported, a gap | set aside: tables of a fixed length are a set the language has not got |

## 300: an assumed conjunction propagated to its fixed point

An invariant assumed at its loop's head is a conjunction of comparisons over terms. The intervals read each comparison once, in
the order written, and narrowed only its two sides. So binary search's `0 <= lo && lo <= hi && hi <= len(a) && m == lo + (hi - lo)
/ 2` left m at ⊤: lo <= hi was read before hi <= len(a) bounded hi, and m's right side had been computed before any conjunct
narrowed lo or hi. The set the conjunction denotes is a polyhedron, with division by constants, and what the intervals want is
its projection on each variable. Bounds propagation (HC4-revise: Benhamou, Goualard, Granvilliers and Puget 1999) over-approximates
that projection soundly. For each comparison, evaluate both sides forward through their terms on the current intervals, narrow
each side by the other, narrow each term's operands backward through the inverse operations (a quotient by a constant c > 0:
the dividend within c − 1 of q·c), and repeat while anything shrinks, four rounds at most (`ir/propagate.go`). Every step meets a
fact with a superset of the true values, and the sequence decreases.

**What failed first, a wrong answer.** The comparisons were kept per region across a loop's rounds. Round 2 then propagated
through `m == lo + (hi − lo) / 2` while that term's statements still held round 1's facts. lo, hi and m stayed at their first
state, and the search's result was [3, 3] for every target. Go printed the right answers, since its code does not read the
facts. On windows the factored second staging believed that hull (ADR 0214), so the search printed 3 3 3 3 and the quotient
0. It was found by the witness's run on windows, before any commit. The comparisons propagated together are now the current
pass's alone.

**What `back` lacked.** The guards' backward pass stops where the value's own fact does not shrink, and an assumption has narrowed
that fact already (`narrowAssumed`). So the propagation has its own revise, which always descends into the term's operands.

Measured: the book's quotient, `(0..2^31)` proven where it was refused as arbitrary precision; binary search with its first arm
`lo >= hi` alone compiles, answers 3 0 5 −1 on Go and windows, and its three loops are proven to terminate where two were.

Witnesses: `ir.PlantAssumedOneAtATime`, in cmd/build's TestAnInvariantsTermsBoundEachOther (the search refused again) and eval's
TestAQuotientsResultIsBoundedByItsInvariant (the quotient refused again).

## 307: a variant at an entry point refused again

ADR 0165 keeps an entry point's sum parameter "not built" until a caller of another language passes one: its tag and slots,
curried into parameters, are a representation no caller has been given. The refusal tested `Applied(type)`, which `Option(Int)`
is and a program's own `set Light = 'red ∪ 'green ∪ 'amber` is not. The old compiler then refused it as "a λ in value position is
a closure", the finding's complaint. The evaluator, staging an entry's parameters as it stages a definition's unknowns, made it
the tag and a slot, and `wait(l ∈ Light)` compiled to `func GenWait(v0 int, v1 int) int`, a refusal gone with no decision. Its own
variant is now a variant at the boundary too (`core/reduce.go`): "wait's parameter l ∈ light is a variant, and wait is an entry
point: … as a parameter it is not built". Witness: `core.PlantOwnSumParam` (TestAnEntryPointsVariantIsRefused). Owed: the set
is shown by its core spelling, `light`.

## Set aside

- **305.** The IR gives an entry point's result the type `int`; only a parameter carries its declared range. The Java printer
  types a result by the IR, so it is `long`. Typing it by its set needs the IR's text to carry a result's declared set (ADR 0038),
  for every printer. On windows32 an export's result would then be an `i32` where the C harnesses declare `int64_t`, a change to a
  boundary's ABI. No wrong answer; the decision is the IR's format and the boundary's, and it needs a decision.
- **306.** A record's zero needs a zero of each component (data.md §4.6). A table's zero is a table of a fixed length, a set the
  language does not name, and C's `uint8_t payload[N]` is a host struct's inline array (ADR 0136). It is a new set former.

## Found on the way

- **The differential's pow-big on windows** had been skipped as "table allocation(s) cannot be proven to have a size". Its sizes
  are proven now, by the propagation, and the case builds. Without `-checked` every one of its 173 operations is proven and it
  answers Python's values. With `-checked`, the fixed limbs' fit at calc's claim above the word (ADR 0152) is a trap, four of
  them. The two pipelines decide that claim differently. The skip now states that reason, and the difference is owed.
- **Three witnesses** reached by the propagation (cmd/gen's TestATablesElementIsAWord under `PlantNoDiffBound`, ir's
  TestAProvenAscriptionConvertsItsOperand under `PlantTheUnconverted`): the bound each fault removes, the propagation derives
  another way. Each fault is planted with the propagation off as well, its witness being about the readings without it.

## Paid and bought

- **Compile time**: bounds propagation runs at each assumed comparison, over the region's. Measured by the check's compile times.
- **Proofs**: more operations proven where an invariant or a `where` relates three terms; the check's counts say how many.
- **Refusals changed**: the book's quotient and the reduced binary search accepted; an entry point's own variant refused.
- **Compiler lines**: propagate.go 150, reduce.go 10. **Tests**: 4.
- **Rules made less general**: none.

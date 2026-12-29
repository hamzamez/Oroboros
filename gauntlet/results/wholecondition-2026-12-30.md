# A choice is tested by its whole condition, and a body is told what it is given by its shape

2026-12-30. Two things found while asking why a small game compiles five times slower since 2026-12-27 (raylib's Comet, 3.5 s from an empty store against 1.5 s with its bodies in place).

## A wrong answer, in main since 2026-12-08

```oro
fn at(n ∈ Int, m ∈ Int) (Option(5..10)) { if n % 100 > 50 || m % 100 > 50 { 'none } else { 'some(5 + (n % 6 + 6) % 6) } }
```

`case at(10, 60) { 'some(v) -> v; 'none -> 99 }` answered 0 on every target; it is 99.

**The cause.** Where the arms of a choice are constants, a later test of which it was is the choice's own condition again: `if c { 1 } else { 0 } == 1` is c (ir.md's L4). The evaluator kept with a condition what it *says* where it holds and where it does not, for the
facts a reader may use: of `A || B` that fails, ¬A and ¬B. It then used that list as the condition. An implication was read as an equivalence: "it is not `'none`" became ¬A alone.

**What is done.** What a condition says is marked as being the condition only for a comparison, which is the two facts it says. Everything else is tested by its own value (`eval/join.go`, `says.is`). `TestAChoiceIsTestedByItsWholeCondition` draws conditions of `&&`, `||` and `!` and asks each choice of the
four ways it can be tested, against Go's own answer; its fault `PlantFactTakenForItsCondition`.

No search had found it: the random programs draw conditions, and tests of a variant, and not a variant chosen by a condition of two parts.

## Why a claim that holds had every body opened

An entry of 300 statements or more has each definition's body compiled once ([closed](closed-2026-12-27.md), [closedwin](closedwin-2026-12-27.md)); a claim of the entry's that is not proven beside them has bodies opened and the entry decided again. Four things made that happen, or happen for too many:

1. **A variant inside a record was said nothing of**, nor anything of the record's other parts: the header's set was matched to a flat record alone. What a loop gives back was then any number. It is said by the value's own shape now, a record, a pair, a variant or one inside another, a tag as one of its constructors.
2. **A missing payload is 0** (ADR 0042) and was said to be in the payload's set. A second look at what each body is really given caught it and did the round again; it is said to be in the set or 0.
3. **A body that answers nothing was told to its callers as less than each number it was given**, 0 < 20 ≤ x: true, and said by the two sets already. Ouroboros had 27 such facts in each frame, and a claim about a table that no such body is given was past what the prover tries. What the two sets say is no
   relation (`ir/relations.go`).
4. **The entry's function made again had lost its marks**, that its refusal is told to nobody and names the calls it rests on, so a second refusal opened every body there was.

Comet, Vitrail, Ouroboros, Foundry, Perpetua and Roundelay for windows, one at a time from an empty store, ms:

| | Comet | Vitrail | Ouroboros | Foundry | Perpetua | Roundelay |
|---|---|---|---|---|---|---|
| before | 3515, 13 opened | 2839 | 12553, 7 opened | 4568 | 6306 | 30009, 1 opened |
| now | 1749, none | 2765 | 7107, none | 4451 | 6288 | 29312, 1 opened |
| with the bodies in place | 1496 | 2075 | 6967 | 3328 | 5201 | 22758 |

The first saves Comet's thirteen, the third Ouroboros's seven. The second and the fourth save a round and a body of the programs of their tests and nothing of these six.

## What is left

- **In place is still the faster for each of the six**, by 2% to 34%. The bodies are apart for the programs that are not small, where a body is called from many places; of these six none is.
- A variant a body answers has its payload's set known to its caller only as "the set or 0", so of a payload whose set lacks 0 (`'ready(5..90)`) a claim of it opens the body. That it is in the set where the tag is its own is the header's formula, which the caller could be told.

## Paid and bought

| | |
|---|---|
| compile time | the table above; of nothing else measured |
| compiler | about 90 lines more |
| emitted text | of 487 examples, for windows 26 and for Go 3 differ, by the names and numbers of values alone, and `fleet` by the order of two frees: no example had the wrong answer |
| refusals | none |
| witnesses | `TestAChoiceIsTestedByItsWholeCondition`, `TestAMissingPayloadIsZero`, `TestAVariantInARecordIsSaid`, `TestASecondRefusalOpensWhatItRestsOn`, `TestWhatTheSetsSayIsNoRelation`, each with its fault |
| owed | run time of the six games, which are not run here |

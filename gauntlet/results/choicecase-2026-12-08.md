# A case over a run-time choice is decided in the choice's arms (2026-12-08)

[assessment-2026-12-07](../../docs/assessment-2026-12-07.md) item 5, the book's finding 310: a variant chosen by a run-time
`if` and taken apart at once kept its tag. The old compiler had moved the `case` into the arms of the choice that made the
variant; the evaluator stages the choice as a join (a φ for the tag and one per slot) and the `case` tested the φ. No wrong
answer; longer code in chapters 1, 11, 14, 17 and 22.

## The algebra

The law is the commuting conversion *a `case` applied to a choice is a choice between `case`s*,

    case (if c then A else B) of K  =  if c then (case A of K) else (case B of K),

the one §5.10 (the book) applies to a function chosen by an `if`. The evaluator does not reorder its staging, so it takes
the law's two consequences that hold of the join it has already made, each an identity on the values:

- **L4, a φ of constants compared with a constant is its condition.** With φ = (c ? k₀ : k₁), k₀ and k₁ integer constants,
  `φ == k` is c where k = k₀ ≠ k₁, ¬c where k = k₁ ≠ k₀, true where both and false where neither. A variant's tag chosen by
  `if` is such a φ, so the `case`'s test of it is the choice's own test. ¬c is the comparison c was, its relation negated
  (`<` and `>=`, `=` and `!=`, where the target declares it): the complement in a total order, or of the diagonal.
- **L5, a φ read where its condition is known is its arm.** (c ? a : b) is a wherever c holds and b wherever it fails; where
  a and b were made before the choice they are in scope after it, so the slot read under the `case`'s test (which by L4 is
  c) is the value the arm put there. The condition's truth is the evaluator's L1 (`truthOf`), extended to a condition L4
  made as another's negation; an arm's value is read so before the arm ends, since the join lifts it after.

The tag's φ is then read by nothing and `ir.Prune` removes it; so is the slot's where L5 applied. The tour's `pick`,

    area(if n < 10 { 'point } else { 'circle(n) })

was `v3, v4 = 2, 0 / 0, v0; if v3 == 0 { … } if v3 == 1 { … }` and is now `if v0 >= 10 { return 3 * (v0 * v0) }; return 0`,
the code a person writes; chapter 11's `or_zero` is `if v0 > 4 { return v0 }; return 0`, and `five` is
`(v0 > 4) && (v0 == 5)`.

## What failed first

- **A program refused that had compiled** (`examples/lines/ages.oro` on Go, `sum + age` unproven). Its `Sscan` returns a
  partial success whose tag is chosen by `err == nil`, a test of the host's error, not of integers; the `&&` chain after it
  began with that tag's test, `tag == 0`, and L4 made it `err == nil`. With the tag's comparison, a comparison of plain
  integers, the decision carried what the conjunction proves (`age <= 150`) to the sum; with the host's test it did not. L4
  now applies only where the choice's condition is a comparison of plain values, which the evaluator reads as one
  (`e.said`). A condition `ages` met the law with is recorded as a planted fault, `eval.PlantChoiceOfAnyTest`. So a host's
  result keeps its tag (chapter 17's `save`).
- **A refusal lost**: L4 intercepted `==` before the check that two variants' tags meet in no test (ADR 0196), and
  `TestAVariantsTagIsNoOthers` saw a kept definition's variant compared with `Option`'s on windows compile. L4 is applied
  after the sets', the sorts' checks and the fold.
- **The arm's value read after the arm**: a join lifts its arms' values once they have ended, where the arm's condition is
  no longer known, so `or_zero`'s payload kept its φ until an arm's value was read under L5 before the arm ends.

## L6, the same night: two choices on one condition are one

L4 and L5 left a payload an arm computes, `'just(c - 48)`: made inside the arm, not in scope after the join, so its φ stayed,
made under c and read under c again. The commuting conversion's last step is the fusion

    (if c A B); (if c C D)  =  if c (A; C) (B; D),

true where nothing between the two is written, made or run, since c has one value throughout. The evaluator stages the second
choice's arms inside the first's, each from where that arm ended (its store and renaming), the first's results read there
as that arm's yields, and keeps the first's yields beside the second's for what reads them later; a condition L4 made as c's
negation joins with the arms crossed. Each region keeps its last choice, so a choice nested in an arm joins too, and a φ of
constants is decided outright where its condition is known (L5 on constants). `digit_of` is `if c >= 48 && c <= 57 { return
c - 48 }; return 0`; chapter 11's nested `code` is `if n == 0 { return 0 }; if n == 1 { return 1 }; return 2`, its dead
`'amber` arm gone with the tag; chapter 17's `must` and `or_zero` are a test and a shift.

**What failed first for L6**: `examples/lines/shape.oro` (many choices on `j >= 0`, joined) no longer verified, W6: a π
stated what its arm's guard implies, but the guard was a truth value made by `&&` and joined into a choice of several results,
and Theorem E's routes read a guard off a choice of one result only. Its routes are a homomorphism over the arms' yields, so
the k-th result's end in each arm's k-th yield: `ir/verify.go`'s `implied` and `routes` take the result's index
(`ir.PlantIfResultFirst`, every result read off the first yield, refuses shape). And `cmd/check`'s package listing failed
once while a test wrote a generated file under `cmd/gen`: `go list -e` now.

## What it does not reach

- **A host's result** (`os.ReadFile`'s `Result`, chapters 17's `save` and 22): its tag is chosen by a test of the host's
  error, no comparison of plain values, so L4 leaves it (see above), and the `case` tests the tag.
- **A condition that is no comparison** (a Boolean parameter): L4 has no negation to write for its second arm.
- **A choice after a write or a new place**: L6 joins only where nothing between the two choices is written or made, the
  places' versions being the arms'.

## Witness and planted faults

`cmd/gen/choicecase_test.go`, **TestACaseOverAChoiceIsDecidedInItsArms**: `pick`'s and `digit_of`'s Go exactly, and `ages`
proven. **`eval.PlantChoicesApart`** (L6 off: the payload a variable of its own) brings `digit_of`'s old code back.
**`eval.PlantConstChoiceTested`** (L4 off: the tag in a variable, tested) and **`eval.PlantPhiUnderConditionKept`** (L5 off:
the payload a variable of its own) each bring their old code back; **`eval.PlantChoiceOfAnyTest`** (L4 on a host's test)
refuses `ages`.

## Paid and bought

- **Emitted text**: 41 of the emitted texts changed (the accept, `gauntlet/check/ACCEPTED.md`), every program with a
  variant chosen by a run-time `if` on plain values and taken apart; the corpus's IR 349,092 → 347,230 operations (the
  check's `ir` step, 1,825 → 1,817 functions). L6, after: 29 more texts, 347,230 → 346,911 operations; no proof count moved, no gauntlet file
  changed. Twelve of the book's blocks in four chapters regenerated, and the prose that read
  their tags (chapters 1, 11, 14, 17) rewritten to the code shown.
- **Run time**: one comparison and one or two variables fewer where it applies; not measured apart, no gauntlet file
  changed by it (the check's gauntlet step).
- **Proofs, refusals**: none changed.
- **Compiler lines**: about 150 in `eval` (`join.go`'s two laws, the condition's negation, an arm's value read under it); the
  test, 60.
- **Language**: none.

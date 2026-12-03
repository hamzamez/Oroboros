# Correct programs the old reducer refused by its step limit, which the evaluator answers (2026-12-03)

[assessment-2026-12-03](../../docs/assessment-2026-12-03.md) §5 item 0, put on the plan by hamza's rule ("put separate tasks in the
plan and do them in the appropriate order"). It was found by the check's own fresh seed: `TestRandomProgramsAnswer`, with
`ORO_SEED=729277212142`, met five random programs whose reduction did not end within the step limit, and the test refused to read
so few. The same seed failed at 879f4290, before the step that met it, so the failure predates that step.

## What was measured

- **The programs end.** Seed 105 at twice the fuel (2,000,000 steps) compiles, in 7 s. Every loop of the compile has a measure
  (noend-2026-11-17), so the limit refused correct programs, not endless reductions.
- **Their work is superlinear in their size.** The steps of each of the run's 28 programs, at a fuel of 64,000,000:
  - most take 1,000 to 3,000 steps a line (seed 118: 141 lines, 139,420 steps; seed 100: 121 lines, 237,010);
  - the refused ones take 5,000 to 18,000: seed 105, 134 lines, 1,909,807 steps; …145, 143 lines, 1,718,976; …149, 300 lines,
    5,355,818; …154, 201 lines, 1,050,840;
  - …155 is refused even at 64,000,000.

  What they share are cells written under λs that a definition applies twice (`two(…, fn(w) { r := … })`), and choices nested
  in a variant's arms.
- **The evaluator answers every one.** Staging is evaluation (ADR 0203), and the evaluator compiles each of the five in 0.4–0.6 s.
  Run through the random test's own harness (`runRandom` with the evaluator), all 28 programs compile, and each answers what it
  means on n = 0…9: none refused, none wrong.

## What was built

The random test now holds both compilers to the same programs:
- Every program must be answered correctly by the evaluator, the compiler the rewrite builds, and be refused by nothing.
- A refusal by the old reducer's step limit, of a program the evaluator answers, is named in the log and not counted as the old
  compiler reading too few. It hides no answer, since the evaluator's answer to the same program is checked.

The cure for the old reducer is step 5, which deletes it.

## Paid and bought

- **Emitted text, proofs, refusals**: unchanged.
- **The check**: one more compile of each random program, by the evaluator, about 6 s in a test of 300. A fresh seed no longer
  fails the check by the old reducer's limit. A fresh seed that the evaluator refuses or answers wrongly now fails it, which is
  a stronger check than before.
- **Test lines**: `cmd/gen/random_test.go` +25. `PlantStepLimitCounted` counts those refusals again, as before.

## Not built

- The old reducer's superlinear work, profiled to its rule. It is deleted by step 5, and the evaluator does not have it.

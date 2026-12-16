# The faults are the daily run's again (2026-12-16)

hamza asked, with the check at 40 minutes, whether there is a simpler way that takes less time.

## Where the time went

The accept of the token step (`2247c112`) re-ran every step, because its base had changed. Times are read from each log's
last write:

| phase | wall time |
|---|---|
| emission, alone | about 3 min |
| everything else at once: vet, endings, gauntlet, ir, assemble, differential, book, tooling, eval | done within 7½ min |
| the compiler step | about 38 min |

The compiler step's eleven processes add up to about 80 minutes of work. The memory budget (6.7 GB, up to 7 compiles at once)
keeps only a few running together, so the total work sets the wall time, not the longest process (12 min 51 s).

**What the work is.** The slowest test, `TestASortOwesAnOrderOfItsElements`, took 204 s alone on a quiet machine and 416 s in
the check. Of its 204 s, about 170 went to planted faults: a weakened prover searching until it gives up, 90 s under
`PlantNoLazy` and 53 s under `PlantLazyShallow`.

**The rule that wore away.** On 2026-11-30 hamza decided ("B") that a fault's compiles run in the daily run, the run from
scratch, and an incremental run where the test's own file is edited (`planted.Due`). The rule depended on each test asking
for it, and 513 tests with faults never asked. They weigh 3,604 of the 7,931 recorded seconds. This is the lesson "a check that
runs only where a caller remembers to ask is no property", met again in the check itself.

## What changed

- **`planted.DueAt(t, skip)`**: a helper shared by several files asks about its caller's file.
- **The shared helpers ask for themselves**: `logicPlanted` (cmd/gen), the sort tests' `refused`, and the replacement test's
  `planted`.
- **The 22 heaviest tests' fault sections** are wrapped in `if planted.Due(t) { … }`. A section stops where a test's own
  property resumes (rational's `-words` run, the adder's fib(300), checked's `java.neg`, numeraltable's `kept`).
- **The guard**, `TestEveryFaultAsksWhetherItIsDue` (planted/): it counts the test functions that switch a fault on without
  asking `Due`. The count may only fall: it is 431 now, and a new test has to ask. It has its own anti-vacuity case: one
  gated and one ungated function, of which it must count exactly one.

## Measured

`TestASortOwesAnOrderOfItsElements` with its faults not due: 204 s → 36 s alone. Three converted tests in cmd/gen together:
79 s. The incremental check's total is measured at the next step's check, since in this step every converted file is edited
and its faults run.

## Paid and bought

- **Compile time, run time, code size, proofs, refusals, emitted text:** unchanged; no compiler file changed.
- **The check:** an incremental run skips the converted tests' faults, which still run daily, in the run from scratch and
  where their file is edited.
- **Lines:** about 260 in 22 test files (mostly re-indentation), `planted` +10, the guard +60.
- **Rule made less general:** none. The 2026-11-30 rule is now enforced rather than remembered.
- **Owed:** 431 functions still switch a fault on without asking. The guard keeps the count from rising, and each one is
  converted when its file is next touched, heaviest first.

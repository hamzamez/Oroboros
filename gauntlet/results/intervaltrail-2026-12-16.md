# The interval trail saves what changed (2026-12-16)

The interval analysis keeps one table of facts and an undo trail: an arm's refinements are entries, and leaving the arm
restores them in reverse order. Each entry held a whole `fact`: a value's interval, its length's and its elements', about
270 bytes, 390 with the rest of the entry. Most entries come from `back`, which moves a value's interval alone, so most
of what was saved was never changed. `back` was 8.5 GB of the prover's heaviest tests' allocation (linforms-2026-12-16).

## What changed

A trail entry is a sum, each variant holding what its change needs:

| variant | made by | holds |
|---|---|---|
| a value's interval | `back`, the disjunctions' join | the old interval |
| a value's whole fact | `learn` (an assumption can narrow a length or the elements) | the old fact, by pointer |
| a difference of the zone | `noteEntry`, `learnDiff` | its old entry, and whether it had one |
| the mark ⊥ | an unsatisfiable condition | nothing |

An entry is about 130 bytes. A value-only entry restores the interval alone. That is exact because every other change to
the same value between the save and the restore has its own entry, and entries are restored in reverse order. The check
confirms it.

## Measured

- **The check:** byte-identical emission and the same proof counts, every step passing. One run's
  `TestTheStorageOfALoopsIntegers` found a lost cell at seed 696650123371. It is lost at the commit before 2026-12-16's
  steps too, so it is owed (not-built.md).
- **Allocation**, the four heaviest prover tests of cmd/gen: 95.6 → 88.8 GB. `back`: 8.5 → 2.6 GB. Since quickbuf, the
  first step of this round: 125 → 88.8 GB, −29%.

## Paid and bought

- **Compile time:** allocation −7% on these tests; time not judged.
- **Run time, code size, proofs, refusals, emitted text:** unchanged.
- **Lines:** ir/interval.go +15 −5, ir/holds.go +2 −1.
- **Rule made less general:** none.

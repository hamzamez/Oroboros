# What a check waits for, 2026-12-31

The check of this morning's batch took 49 minutes, used 52% of the processors' time, and its processes waited 15 hours for memory, added together, with 8.1 GB held at the most of the 13.2 it might use. Two causes, and neither is the size of the room.

## The gates came last

A step's work asks for memory in one queue, first come, first served. Every test group asks at the compiler step's beginning. The gates, which run what was proven over ℤ, ask when the book's programs are compiled, so they stood behind all of them: they began at the minute the last group did, and windows', 6 minutes, ran alone at the end with half the machine idle.

They take the next free place now (`pool.next`). It is Graham's rule, the longest first, of a queue already standing.

## A group claims what its heaviest test holds

What a group claims it claims for its whole run. Tests were spread over the groups by time alone, and one in ten of `cmd/build` holds 2.4 GB or more where the middle one holds 1.1: nearly every group had one, claimed 3 GB, and held one most of the time.

Tests are put in classes by what they held, each class √2 times the one before, and a group is of one class (`planByMemory`). The schedule of the last run's 213 minutes of tests, computed from its measured times and memory, in the pool the check has:

| room | by time alone | classes ×2 | classes ×√2 | classes ×1.26 |
|---|---|---|---|---|
| 6 GB | 104 min, 37 groups | 72, 91 | 71, 132 | 68, 173 |
| 10.9 GB | 49 min, 37 groups | 38, 91 | 37, 132 | 32, 173 |

Letting a small group past a large one that does not fit yet, and asking in the order of size, or of size times length, move it by a tenth or less, either way: the queue is as it was.

These are computed and not run. The computation takes a process to begin in three seconds and says nothing of the processors, so the run is to say what is gained. It also says why this could not wait: a test nobody has measured claims its package's 1.6 GB, and 577 of this run were new; measured, the next check would have claimed more, and been longer.

## Paid and bought

| | |
|---|---|
| bought | **not a shorter check yet**: 48 min 52 s after 49 min, with 8 h 7 min of work done in it after about 6 h 45, 62% of the processors' time after 52 (the merge check of this batch, continued after a failure, every step but one run again) |
| more processes | about 130 test processes for 48, each some seconds to begin |
| compiler, language, emitted text | none |
| checked by | `TestAGateBeginsBeforeTheGroupsThatWait` (`PlantGatesLast`), `TestAGroupsTestsHoldAlike` (`PlantMemoryMixed`) |

## What the run says

Its emission was asked alone, 7 minutes, then everything else at once, the compiler's 2,887 tests the longest: 37 minutes, where the schedule above gives 37. So the computation was right of the tests, and the whole is no shorter because
the work grew. **What is left is in the claims**: the pool could give 13.0 GB, its processes held 8.9 at the most, and they waited 52 hours for it, added together. A group claims the most each of its tests ever held, for as long as it
runs, and those peaks do not come together. That is the next thing to measure.

# A group of tests asks for the memory its tests were seen to hold

2026-12-28. A check gives each group of tests a part of the machine's memory before it begins, and a group had asked for one figure whatever was in it. On the run of the 27th the processes waited 54 hours for memory, added up, with room for 2.9 GB at the start.

Each run now writes what each test's process held at the most, and a group asks for the most of its tests, and a third more (`cmd/check/testmemory.go`). A test that was never seen asks as before.

What a run of 2,689 tests held, in MB:

| package | median | nine of ten under | most |
|---|---|---|---|
| `cmd/build` | 1294 | 2719 | 4208 |
| `cmd/gen` | 622 | 1842 | 2615 |
| `emit` | 874 | 2137 | 2339 |
| `eval` | 573 | 962 | 2134 |
| `ir` | 1332 | 2213 | 2904 |

**It bought less than was hoped.** Up to six tests run beside each other in one process, so a test's figure is its group's, and the figures of one package say little of one test. In that run the processes still waited 10 hours, added up, and used 57% of the processors.
The largest holder was the check itself, 4.5 GB, in the step that reads the IR's text back. With each function written once ([onebody](onebody-2026-12-28.md)) and that step beside the emission alone, the whole check held 6.0 GB at the most, 0.1 of it the check's own at that moment; the check's own most, with the tests beside it, is to be read in the next full run.

## Paid and bought

| | |
|---|---|
| bought | groups are let in by what they hold; how much sooner a full check ends is not measured against the same tree without it |
| the check's code | counted in [stopped](stopped-2026-12-28.md) |
| witnesses | `TestATestsMemoryIsMeasured`, `TestAGroupClaimsWhatItsTestsHeld` |
| compiler, language, emitted text | none |

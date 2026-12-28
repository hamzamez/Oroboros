# No compile waits for the store's trim

2026-12-28. **Once an hour one compile stopped to clean the store, and a program that is refused in 0.3 s took 29.** Found by a new test that took 29.5 s the first time and 0.2 s every time after; on an empty store it takes 0.3 s.

## What it was

The store of instances and answers (`%LocalAppData%\oroboros\instances`) keeps the entries of the 64 executables used last, and none untouched for two days. Whoever read it first in an hour removed the rest before reading, some tens of thousands of small files here. The store's stamp was of the second of the slow run. A user who builds the compiler seldom has one executable and little to remove, so it is this repository's work that paid most.

It may be what was seen before as a stall of `oro` with no output and 0.1 GB; that one was not caught again, so it is not said to be the cause.

## What it is now

The trim runs beside the compile and ends with its process (`ir/instcache.go`). So that a trim cut short is not left for an hour, its stamp is kept an hour old less a minute while it works, and is made new when it is done: another process carries on after a minute.

## Paid and bought

| | |
|---|---|
| compile time | the one compile an hour: 29.5 s to 0.3 s here |
| other compiles, run time, code, proofs, refusals | nothing |
| compiler | +36 lines |
| witness | `TestNoCompileWaitsForTheTrim`, with `PlantTrimWaitedFor` |
| owed | a compile beside a trim shares the disk with it: not measured |

`emit`'s own trim of its indexes takes 200 files at most and is waited for still.

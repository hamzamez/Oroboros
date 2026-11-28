# Every target a process loaded stayed in memory

Date: 2026-11-28. hamza, during a check: "what ever yu did is blocking the computer", and "yes, go ahead
with 1 to 4", item 4: measure memory on one test process, then limit the check by it.

## Measured

A plain `cmd/check` held 32 GB of memory at 96–99%, its seven test processes about 18 GB (the largest
4.7). One process alone, `cmd/build`'s 21 tests named `TestAC…`, 4 processors:

| | peak | live at the end | seconds |
|---|---|---|---|
| HEAD (648d9864) | 1,104 MB | 495 MB | 93 |
| HEAD with the incremental half | 1,258 MB | 612 MB | 96 |
| this tree before the fix | 1,104 MB | 510 MB | 97 |
| **this tree** | **72 MB** | **1.5 MB** | 99 |

94% of what was live was loaded targets. The incremental half, suspected first, added about 110 MB.

## The cause

What the compiler records of one load, the program functions built for it and several caches, was in
global maps keyed by the target: `keptOn` and `keptLeg` (ADR 0113), `callees` (ADR 0101), and the caches
`realizationCache`, `tableAliases` and `elemMemo`. A map's key is reachable, so every target a process
loaded stayed; a test process loads one per compile. It is older than this day's memos. What grew is a
target: the Go library took Go's from 314 of its surveyed names declared to 1,594.

**The leak hid a second fault.** `limbCache` and `realize.go`'s `instances` were keyed by the target's
printed address, `%p`, which is reused once a target is freed: the unsoundness of
[analysismemofix](analysismemofix-2026-11-28.md) again, masked because no target that reached them was freed.

## The algebra

Each of these is a component of one load's state, read only with the target in hand, so it is the
target's: a table on it (`emit.Target.Cache`, each user keyed by a type of its own), freed with it and
shared with no other. ir's registry is `ir/registry.go`. `liftedWheres` is a field of its environment.

`TestATargetIsFreed` (ir) and `TestAVersionIsOneValueOfItsTargetWhichIsFreed` (cmd/build, through
`Keep`): every target is collected after its compile. Planted: a global that keeps a registry's target,
and none is.

## The check's memory is a resource it is given

The schedule divided the processors and not the memory. Now the check has a budget, L = available −
a quarter of the machine, the quarter its user's (`cmd/check/memory.go`):
- a pool the steps share, 0.85 L: each claims its measured peak, a test group 1.5 GB, and waits until
  the claims running fit;
- a watch: the check and all it starts are one Windows job, and past nine tenths of L the check says so
  and ends, its processes with it;
- a cap, L, which the system enforces; and the job below normal priority (`-timing` excepted).

It prints its budget at the start, and at the end its peak and the programs that held it.
`TestTheCheckStaysInItsMemory` (the claims running never sum past the budget, on every machine of a
grid; planted: every claim granted at once) and `TestTheCheckEndsPastItsMemory` (a watched process of
256 MB whose child takes 512; planted: no job). What the pool bounds is the claims, which are
measurements; the watch and the cap hold a claim that is wrong.

Each step alone, under the budget: differential 5.5 GB (seven `oro-build` at once 4.3), book 1.6,
tooling 1.1, the emission step 1.6 with three compiles at once.

## What failed first

- **The first run from scratch under the budget ended itself at 9.6 of 10.3 GB**, 7 min 46 s in. The
  bound then counted the test groups alone, at 1.5 GB each, and this document said the check stayed in
  its budget by construction. The steps beside them were never measured, and together wanted about 13.
  With the pool, the second held 6.2 of 9.9 GB at the most, in 22 min 53 s (it failed on a test of
  emit's, [analysismemofix](analysismemofix-2026-11-28.md)); one `oro-build` held 4.2 GB of it, which
  nothing yet explains, and the differential step alone, read as seven sharing 4.3, may be the same one.
- **A cap alone hangs.** Under a job limit with no watch, a Go process refused memory stopped and did
  not fail: the first test waited out its two minutes.
- **The first freeing test failed on 0 of 2** with the registries moved: the caches held the targets too.
- **A check left running**: the app listed it as stopped after a restart of the session, and it ran on. The
  budget bounds what such a run can do to the machine; nothing here ends it.

**The third run from scratch passes every step** (2026-11-28, 22 min 30 s, 1,091 compiler tests, emission
byte-identical, 14,575 of 14,627 and 1,936 of 2,239), at 6.2 of 10.1 GB at the most. It is the first from
scratch to cover the instance, body and entailment memos; the analysis memo is off in it.

## Paid and bought

| | |
|---|---|
| memory | a test group 1,104 → 72 MB; ir's entailment group 574 MB, where its processes held up to 3.5 GB in the check |
| the emission step alone, 3 compiles at once | 1.6 GB at its peak, of the 10.5 its budget gave |
| compile time | not measured: 93–99 s for the 21 tests, inside the noise |
| run time, code size, emitted text, proofs, refusals | none: emission byte-identical |
| compiler lines | `ir/registry.go` 43, `cmd/check/memory*.go` about 330 |
| a rule made less general | none |
| owed | what one `oro-build` holds 4.2 GB for; a check that outlives its session |

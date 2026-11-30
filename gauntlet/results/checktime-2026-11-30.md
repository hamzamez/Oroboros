# The check's time, again

2026-11-30, hamza: "we will have to try and cut the checking time because again most of the time is spent on them", then "look at the
code, see if anything can be cut, merged not run as often".

## What was measured

**The machine.** One test, `TestTheMergeIsProvenOnce`: 36 s at 10:46, 86 s at 11:45, the processor at 45% of its maximum frequency
and the power plan "Silent". So a figure of one run is of the machine's hour, and only a comparison in one window says anything.
Nothing here is a claim of a whole run's minutes before against after.

**What the tests do.** `cmd/build`'s 217 tests make 1,565 compiles, 1,985 of their 2,080 s. Exact repeats (one program, target and
planted fault) are 38 s: there is nothing to merge. 42 compiles of more than 10 s are half of it, K(ℕ\*) programs on Windows; the
library's own instances are 327 s, 164 builds of 38, Windows' `render` 171 s. 397 compiles under a planted fault are 754 s.

**The collector.** A compiling test uses two processors, one of them the collector's. Six at once, GOGC 100 against 400 with a
1,200 MiB limit: 555 → 316 s of CPU and 57 → 45 s of wall time, then 749 → 443 and 109 → 69 in a slower window.

**What was guessed and is false**: that the host toolchains are most of a test (13%, measured 2026-11-28); that the check's
processes are slowed by their priority (36.2 and 36.3 s, 44 at full speed); that three times as many groups end sooner (14½ min
against 12, the processors already taken).

## What was built

- **A verdict is keyed on what it reads, finer.** A test file is read by its package's tests: an edited one leaves the keys of
  the emission, the gauntlet, the IR, the assembly, the differential and the book. A compiler package whose tests passed under
  the key of what they read is reused, and `cmd/build`, `ir` and `cmd/gen`, nine tenths of the step, read no other package's
  tests, nor the check, the surveys' tests, the baseline or the differential's runner (`cmd/check/keys.go`).
- **An accept reuses verdicts.** An `-accept` of a tree with no passing run ran everything from scratch, with no memo, no sample and
  no test cache. I had started every check of two days so.
- **A property over a corpus is sampled in an incremental run**, a third, drawn afresh, and whole in the daily one: the two memos and
  the library's decision. The analysis memo's test is the daily run's alone, the memo being off.
- **The collector's settings** for the test processes.
- `TestTheCalibrationIsStable` asks a quiet machine of the step that fills it: its premise is `ORO_QUIET`'s now.

## Not built

A disk memo of the library's instances (12% of `cmd/build`).

## The planted faults, daily (hamza: "B")

A planted fault is a test of a test: it shows that a witness can fail, and says nothing of the compiler's answers, which the
test's assertions do in every run. `planted.Due(t)` is true in the run from scratch, once a day, and in an incremental run for a
test whose file the change edits, so a new witness is always held to its faults (`planted/`, `cmd/check/groups.go`). Of the 624 s
the faults' compiles take in `cmd/build`, twenty tests hold 487, one of them 131: those are guarded, with four of `ir`'s. The
other 178 files' faults run as they did, 137 s among them.

**What it gives up**: a witness gone blind is noticed within a day, and not in the run that blinded it. A wrong answer is not.

## Paid and bought

| | |
|---|---|
| bought | an edited test, or the check's own test, reruns its package; an accept costs what a plain run does |
| emitted text, proofs, refusals | none |
| the check | no verdict less: each is computed when what it reads moved, and all daily; twenty-four tests' planted faults daily |
| compiler | 0; the check 190 lines, 120 of tests |
| compile time, run time | none |

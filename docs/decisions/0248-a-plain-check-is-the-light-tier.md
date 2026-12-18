# 0248 — A plain check is the light tier; the heavy tests are the merge's

Date: 2026-12-18
Status: Accepted (hamza, 2026-12-18: "Yes to both", to "should the plain check be tiered: light tests, the sweep, the book and the
differential at each commit, with the 490 heavy tests only in the full run before each merge?"). Built with
[checktrim](../../gauntlet/results/checktrim-2026-12-18.md).

## Context

hamza asked for a plain check under five minutes, "not just parallelism, taking out what is unnecessary". It took about 21½. Its
critical path is the compiler step: about 6,000 test-seconds in a run from scratch, six test processes at a time, the memory
budget's bound (a heavy proof holds 1.5 GB). What was measured first:

- **No work is done twice.** cmd/gen's tests made 2,069 compiles of 2,057 distinct inputs (12 repeated, 1.6 s of 606).
- **No cheap waste in a compile.** The prover's conversion memo, keyed by structure, cut conversions 3.5×, and CPU time did not
  move; compiling from memory instead of a folder per program, and `GOGC=400`, did not either (each measured, each reverted).
- **Selection by dependencies does not select.** Each test of 2 s or more (490, 91% of the time) was run alone with coverage and
  Go's test log, and the last sixty commits replayed against what each read: a compiler commit reruns 99% of their time at the
  median (mean 62%, the prose commits none). Every heavy test runs the compiler's whole path.

So the heavy tests' time is the price of each compiler change, and a plain check under five minutes leaves them out.

## Decision

In a plain run (incremental, not `-retest`) the compiler step runs the light tier: every test whose recorded weight is under 2 s
(`heavyAt`), every test with no weight yet, and a heavy test whose own file the change edits. The heavy tier runs in the check from
scratch, which runs once before every merge into main (and whenever the last is a day old). The sweep of every program on every
target, byte for byte, the book, eval and the differential run at every commit as before. A package's verdict from the light tier
is recorded under its own key (`#light`), reused by another light tier and by no run of every test. The step's verdict says how
many heavy tests, and how many seconds, it left.

## Why not

- **Selection by each test's dependencies** (Gligoric et al. 2015, Ekstazi): measured, 99% rerun at the median.
- **Memory claims by measured peak**: at most about 25% more processes at once, the heavy proofs being the large ones; it pays
  with the prover holding less (lazy congruence, next), not alone.
- **Every test at every commit**: about 21 minutes a commit, the heavy tests finding at the commit what the merge finds an hour
  later; the sweep already sees every change of emitted code, proof count and refusal at the commit.
- **A random sample of the heavy tests**: a heavy test is a program, not a draw; a quarter of them is a quarter of the programs,
  and which quarter fails is chance.

## Consequences

A heavy test's failure is found at the merge's run from scratch, not at the commit: a branch may carry it for a few commits, never
main. A new heavy test runs at every commit until its weight is recorded (`-accept "why" -retest`), and an edited one runs whenever
its file is edited. The rule's witness is cmd/check's TestAPlainRunIsTheLightTier, its planted fault a light verdict reused whole.

# checktime: the check's 42 minutes, where they go

2026-11-27. hamza, 2026-11-27: "the full check takes 42min now, so see if we can shorten it". Time
limit: a working session, beside the plan's item 6 ([chapters](chapters-2026-11-27.md)).

## The law

checktime-2026-11-21 found the bound: every step runs at once on 16 logical cores, so the check's
wall is bounded below by the larger of two quantities. One is the longest chain of work that cannot
be split (one test, one differential case). The other is the total CPU work Σ over the cores.
Rescheduling moves the first. Only less work moves the second. So the question has two parts: which
step is the pole, and which work it does that it need not.

## What was measured

**The steps of one full run** (2026-11-27, wall, every step at once):

| step | wall |
|---|---|
| differential | 37.5 min |
| compiler | 29 min (its longest process `cmd/build`'s, 32 tests, weights from 11-26) |
| book | 25 min |
| tooling | 15 min |
| emission | about 4 min, alone first |

Run alone, the differential took 1,191 s. The driver printed no time per case, so each case's
seconds are now printed on its line, with the total and the ten slowest at the end
(`gauntlet/differential/run.go`). The pole is one case. **pow-big took 1,469 s**, and the next,
big-nat-ops, 95 s. pow-big is a skip on windows (a fixed-limb result at a kept export rendered by
`decimal`, powers-2026-11-27). A skip is a checked claim: the driver builds it and requires the
failure. So the step's critical path is a compile meant to fail.

**That compile, profiled** (`gen -cpuprofile`, pow-big's `run` on windows):
- 758 s, its pipeline running twice: the kept attempt, then "every definition inlined", both refused;
- about a quarter of its CPU in `ElemOf → aliasOf → HostType → strings.Fields`, under the interval
  analysis's `declared`. A host alias is a function of the target and the spelling alone, and it was
  searched again at every declared value of every pass. Each search builds a unifier over every
  element type the target knows.

## What was built

**`ElemOf` memoized** per (target, spelling) (`ir/types.go`). The search is a pure function of its key,
so the memo is its graph, stored once. The memo is sound only if nothing asks before a target is
whole and nothing changes a target after. Two things witness that:
- `TestElemOfsMemoChangesNoProgram`: the IR with the memo is the IR without it (`PlantElemUnmemoized`)
  on wc on Go and windows and count on the JVM;
- the emission step, byte for byte on every source × target.

| | before | after |
|---|---|---|
| pow-big's windows compile | 758 s | **300 s** |
| pow-big's case, the differential's pole | 1,469 s | **322 s** |
| freq on Go, best of three, serial | 17.2 s | 16.0 s (inside the noise floor) |

The ordinary compile gains little: in freq's windows compile the alias search is no longer visible.
Its time is the interval analysis (`region`/`stmt`/`cond`, 32%), the refinement layer's loop
invariants (Fourier–Motzkin and Farkas, 19%) and the collector (`gcDrain`, 37% of samples). The
allocation is spread across `farkas`, `combine`, `normalizeRow` and the intervals' maps, with no
single site to remove. `GOGC=400` gave freq 14.2 s against 16.0, one measurement, and not taken: ten
processes at once with four times the heap.

**The full check after** (2026-11-27, the same tree, nothing else running):

| step | before | after |
|---|---|---|
| **the full check, wall** | 42 min | **26 min 12 s** |
| compiler | 29 min | 22 min 53 s (1,067 tests in 8 processes, the longest `cmd/build`'s 31 at 22 min 30 s) |
| differential | 37.5 min | 22 min 17 s (5,998 case-seconds; pow-big 910 s under load, then big-popcount 248, big-bits 214, big-negmid 210) |
| book | 25 min | 20 min 2 s |
| tooling | 15 min | 13 min 28 s |
| emission, alone first | about 4 min | 3 min 12 s |

The steps now finish within three minutes of one another, so the wall is the machine's total work
again, as on 2026-11-21. No single case or test is its pole. pow-big under load is 910 s, 2.8× its
time alone: ten processes share sixteen logical cores, and a fixed compile slows with them. The
accept after it, reusing the run's verdicts with `-retest`, took 3 min 28 s. The re-recorded
weights total 11,211 s against 8,478, being taken under load. That leaves the schedule's shares as
they were (`cmd/build` still ⌈W/τ⌉ = 5 groups), so they move nothing on this machine.

## What failed first

- **The first profile was of the wrong compile.** The driver's skip had to be traced first: the case
  "skipped" on windows took the most time, because a skip is built.
- **The memo's test first named a program the JVM does not compile** (`os/ls`, `go/os`.Args), which
  was replaced by `io/count`.

## Not built

- **pow-big's windows limit itself.** Fixing it would turn the slowest skip into a passing case. A kept
  export's fixed-limb result loses its bound at the caller (bigbits-2026-11-19, owed: "a kept
  definition returning a numeral typed as its table at the caller"). `calc`'s claim
  −2³⁴⁰..2³⁴⁰ bounds `decimal`'s table at 104 digits, but the caller sees [2, 2⁶³ − 1].
- **The pipeline's second attempt** when the first refusal is not the keeping's. The refusal text is
  part of the baseline, so this is a change of verdict path, its own step.
- **The intervals' state as a persistent map.** The analysis copies an environment per arm and
  condition, and that is where its allocation goes. Ruled by "optimizing the compile" in CLAUDE.md's
  deliberately not next, and now asked for: a step of its own, measured first.
- **Less total work.** With the poles gone, the wall is Σ work / cores, so only a cheaper compile
  moves it further: the intervals' allocation above, and the collector's 37% with it.

## Paid and bought

| | |
|---|---|
| check time | the differential's pole 1,469 → 322 s alone; **the full run 42 → 26 min**; an accept after it 3½ min |
| compile time | pow-big's windows compile 758 → 300 s; freq unchanged within the noise |
| run time, code size | none |
| proofs, refusals changed | none |
| compiler lines | `ir/types.go` +20; the test 31 |
| check lines | `gauntlet/differential/run.go` +24 (each case's seconds, the ten slowest); `testtimes.txt` re-recorded |
| emitted text changed | none |
| rules made less general | none |
| owed | pow-big's windows limit; the second attempt; the intervals' allocation |

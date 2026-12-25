# The check as a memoized function

2026-11-28. hamza: "we have to do something about the full check, most of the time is spent
running it. either cut down, merge duplicates, run less often, run the full check once a day …
follow the algebra, see how we can improve". Measurements in this note are from 2026-11-28, the
machine quiet unless said.

## 1. What the check is

The check is a conjunction of verdicts, C(t) = ⋀ᵢ vᵢ(t), over a tree t. Each verdict is a function
of what it reads, vᵢ(t) = vᵢ(t|Rᵢ), where Rᵢ is the set of files it reads (its tests' and its
processes'), together with the toolchain that reads them. checktime-2026-11-21 found the wall's two
bounds: the longest chain of work that cannot be split, and the total CPU work divided by the cores.
Rescheduling (11-21) and the pow-big memo (11-27) moved the first. The steps now finish together, so
the second is the bound, and only less work moves it.

There are three ways to do less work, each a law:

- **Memoization (incrementality).** If t|Rᵢ = t′|Rᵢ then vᵢ(t) = vᵢ(t′): a verdict whose read-set
  did not change since a passing run is that run's. This is a build system whose targets are
  verdicts, and the literature has it whole: *verifying traces* (Mokhov, Mitchell and Peyton Jones,
  "Build Systems à la Carte", ICFP 2018), recorded dynamically as Shake and Bazel record them. The
  memo is sound exactly when Rᵢ covers every read, so it needs an oracle: a run from scratch.
- **Common subexpressions (merging duplicates).** A term computed twice is computed once. Here the
  repeated term is the host toolchain's fixed cost, c₀, paid per program: n programs cost
  n·c₀ + Σ wⱼ, and as one host program (the coproduct of their entry points, dispatched by an
  argument) c₀ + Σ wⱼ.
- **Sampling.** A property checked on k random cases detects a fault present in a fraction p of the
  case space with probability 1 − (1 − p)ᵏ. A fixed seed draws the same k cases every run, which adds
  nothing after the first; a fresh seed per run, recorded, accumulates cases over runs.

## 2. Measured

**The compiler step** (gauntlet/check/testtimes.txt, 1,070 tests): **243 CPU-minutes**.

| package | tests | seconds | share |
|---|---|---|---|
| cmd/build | 160 | 8,355 | 57% |
| ir | 124 | 3,566 | 24% |
| emit | 414 | 1,115 | 8% |
| cmd/gen | 54 | 661 | 5% |
| cmd/check | 44 | 578 | 4% |
| core and the rest | 274 | 317 | 2% |

The median test takes 1.2 s. The 58 tests over a minute take 70% of the step, and the 25 slowest 48%.

**A program in a test, split** (one small program, serial, warm, the least of two):

| target | our compile | the whole build | the host's share |
|---|---|---|---|
| Go | 147 ms | 1,251 ms | 88% (`go build` and its link) |
| JVM | 80 ms | 600 ms | 87% (`javac`) |
| windows | 251 ms | 470 ms | 47% (clang, lld-link) |

**And its first run**: a fresh executable's first run took 423 and 765 ms, and each later run of the
same file 56–62 ms. The extra 0.4–0.7 s is Windows Defender's scan of an executable it has not seen.
Every test builds a fresh binary and runs it once, so every test pays it.

So a Go program in a cmd/build test costs about 1.8 s, of which our compiler is 0.15 s.

**The fixed-seed tests**: `TestTheLoopRulesAreSound` (580 s) checks the same 396 programs every run
(seed 7). `TestTheLibraryIsDecidedOnEveryTargetItServes` (517 s) decides a theory that is a function
of the compiler and the library alone (ADR 0035's "checked once").

**The commits** (the last 150, by the files they touch):

| a commit touches | commits | which verdicts can change |
|---|---|---|
| prose only (results, docs but book and spec, CLAUDE.md, README) | 32 (21%) | none but endings (9 s) |
| prose and book chapters | 12 more (8%) | the chapters' blocks |
| the Go library (targets/go, gauntlet/stdlib, prose) | 15 more (10%) | the verdicts that read targets/go |
| the compiler | 79 (53%) | all of them |

Every one of them paid a full run, 20–37 minutes. The check reuses verdicts only for an identical
tree, keyed on one hash over every tracked file (verdict.go).

Prose is read by no verdict. A grep for every string literal naming a path finds only two tests
reading `docs/spec/` (inventory.md and j.md), and the endings step. The tree walks in tests read
`.oro` files.

## 3. The plan

1. **Per-step keys over path classes.** Each step hashes only its read-set's classes: prose out of
   every step but endings; the book its chapters, the compiler, lib and targets; tooling the
   compiler, targets/go, lib and gauntlet/stdlib; and so on. A step whose key matches the last
   passing record takes its verdict. The read-sets are static, from the grep, kept true by a test
   that fails when Go code names a prose path (a planted literal). Bought: 21% of commits check in
   seconds, 8% in the book's time.
2. **The full run from scratch once a day**, the memo cleared: the oracle for the read-sets, since a
   read a key misses shows as a verdict the incremental run did not compute. This is "run the full
   check once a day", with a reason: it is the memo's planted fault, run daily.
3. **One host build per test, not per program.** A test collects its programs, (source, target,
   want) triples, and builds one host program per target, each program an entry dispatched by an
   argument: n·(c₀ + scan) → c₀ + scan. In cmd/build (57%) the host's share is 87–88% on Go and the
   JVM. The number of builds per run is owed (counting oro-build's invocations); the saving is
   bounded by it.
4. **Per-test read-sets, traced**: the loader records the files it reads, a subprocess through an
   environment variable, so a test that never loads targets/go is not re-run for a Go library change.
   This is the dynamic half of verifying traces; it needs every read through one layer, which a test
   checks.
5. **Fresh seeds** for the fixed-seed property tests, k cases per run, the seed printed, and the
   whole count on the daily run.

What is not proposed: removing tests or weakening any check. Every verdict is still computed when
its inputs change, and every one daily.

## 4. Built (2026-11-28, hamza: "I agree to all, build them all")

- **Items 1 and 2**: per-step keys over the three classes, the chapters each its own key, the record
  merged run to run, `-full` and the daily run from scratch (`cmd/check/keys.go`). Measured: the
  unchanged tree checks in **17 s**, a chapter's edit in **7.7 s** (one chapter run, 20 reused),
  where every run took 20–37 minutes.
- **The book's tools once per step**, not per chapter: one chapter 11.4 s → 2.0 s; the step alone
  4 min 12 s.
- **Item 5**: the four heavy property tests in ir sample a quarter of their cases from a fresh seed in
  an incremental run, their fixed seeds whole from scratch (`ir/property_test.go`).
- **Item 4, at package granularity**: Go's own test cache is the verifying trace (it records each
  file opened and each variable read), sound for a package whose code starts no `go` or `git`
  process; ir/..., cmd/gen and cmd/oro, 29% of the compiler step, are answered from it in an
  incremental run. cmd/build, emit, core and cmd/check start such processes (`go run ./cmd/gen`,
  `go build ./...`, `git ls-files`, `go run run.go`) and run whole; making their tests read in
  process would bring them in, owed.
- **The scan** (hamza excluded the repository from it): the check's processes' temporary directory
  (`TMP`, `TEMP`, `GOTMPDIR`) is the sibling `oroboros-tmp` when it exists, an excluded folder, so a
  fresh executable's first run is 71–114 ms, not 435–502. Not the repository itself: a test's
  temporary `lib/` under it was shadowed by the repository's, the reader's root being the nearest
  `go.mod`, and `t.TempDir()` follows `GOTMPDIR`.

- **A program by its tokens** (2026-12-17, [checkkeys](../gauntlet/results/checkkeys-2026-12-17.md)): a license
  is prose, and a step reading an `.oro` file only through the compiler is keyed on the lexer's image of it and its
  directives, so a comment's edit reruns the chapters that quote the file and the check's own tests alone.

**Item 3, measured, bounded and not built.** Every host build of cmd/build's tests logged
(`ORO_BUILD_LOG`): 634 builds in the package's 2,754 s alone, 368 s of them in the host toolchains
(Go 195 × 1,152 ms, windows 217 × 321, the JVM 76 × 561, windows32 62 × 413, JavaScript 84 × 63),
13%, and about 210 s of first-run scans, 8%, which the temporary directory now removes. So 79% of
the package is our compiler, and batching programs into one host build could buy at most the 13%,
the Go links mostly, a few minutes of CPU per full run, for restructuring 160 tests. The per-program
figure of §2 (88% the host's) was a small program's; a test's program is our compiler's. Not built;
the compiler's own time in its tests is the larger lever, and a compile-time item of its own.

- **Item 4, of a test and of `targets/`** (2026-12-25, [testreads](../gauntlet/results/testreads-2026-12-25.md)): what a test can read there is worked out from its strings by the loader's own closure, and the trace is asked whether it held. The trace alone is no key: a memo shared by two tests logs the first's reads, and every load asks each file what is in it.

## 5. For hamza (answered)

1. **Cadence**: the check incremental per commit, and from scratch once a day (or before each
   assessment and each push)? Recommended: daily, and before a push.
2. **Sampling** (item 5): per run, the fixed-seed property tests draw fresh cases at a fraction of
   their count (say a quarter), the full count daily. Recommended: yes, the seed printed so any
   failure reproduces.
3. **Defender's scan**: excluding the check's work directories (`.check/` and the Go test temporary
   directory) from real-time scanning would remove the 0.4–0.7 s per fresh binary. It is a security
   setting of your machine, so it is yours to make or not; I will not change it.
4. **Order**: 1 and 2 first (cheap, and they take the prose and book commits out at once), then 3
   (the largest saving on a compiler change), then 4 and 5.

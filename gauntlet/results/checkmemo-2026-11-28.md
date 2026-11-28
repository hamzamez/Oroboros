# The check as a memoized function

Date: 2026-11-28. hamza: "we have to do something about the full check, most of the time is spent
running it … follow the algebra, see how we can improve", then, on
[check-research.md](../../docs/check-research.md): "I agree to all, build them all."

## The law

The check is a conjunction of verdicts, C(t) = ⋀ᵢ vᵢ(t), and each verdict is a function of the part
of the tree it reads, vᵢ(t) = vᵢ(t|Rᵢ). A verdict whose part is unchanged since a run in which it
passed is that run's: the memo of a build system whose targets are verdicts (Mokhov, Mitchell and
Peyton Jones, "Build Systems à la Carte", ICFP 2018, verifying traces). The memo is sound only if the
parts are right, so its oracle is a run from scratch, daily.

## Built

| item | what | where |
|---|---|---|
| 1 | each step keyed on its part: prose (a `.md` outside `docs/book/` and `docs/spec/`) read by no verdict, each chapter by the book step alone, the base by the rest; the record merged run to run, each step's entry the statement "under key K it passed" | `cmd/check/keys.go`, `verdict.go`, `main.go`, `book.go` |
| 2 | a run from scratch (`-full`, or any run when the last one is a day old) reuses nothing, and is recorded as one only when every step ran and passed | `keys.go` (`fromScratch`) |
| — | the book's checker and its five tools built once per step, given by `ORO_BOOK_TOOLS` | `book.go`, `docs/book/check.go` |
| 5 | the four heavy property tests in ir draw a quarter of their cases from a fresh, logged seed in an incremental run, their fixed seeds whole from scratch; `ORO_SEED` reproduces | `ir/property_test.go` |
| 4 | Go's test cache answers the traced packages (`ir/...`, `cmd/gen`, `cmd/oro`) in an incremental run: it records every file a test opens and every variable it reads, blind only to subprocesses, so a package qualifies when its code starts no `go` or `git` | `groups.go` (`tracedPackages`, `cached`) |
| — | the check's processes' temporary directory the sibling `oroboros-tmp` (hamza excluded it and the repository from the real-time scan) | `main.go` |
| — | a run's record kept through a prose edit made while it runs, a chapter edited during it not recorded | `verdict.go` (`recordRun`) |

Each rule's witness, with its planted fault: `TestAProseChangeLeavesEveryKey` (prose hashed into the
base), `TestAStepIsReusedOnlyUnderItsKey` (the key ignored), `TestTheMemoRunsFromScratchDaily`,
`TestNoVerdictReadsProse` (an AST scan of every file-opening call in the code the steps run, a
planted read of CLAUDE.md), `TestAPropertyTestSamplesItsCases`, `TestATracedPackageStartsNoReader`
(a planted `go run`, and cmd/build cached), `TestAProseEditDuringARunKeepsItsRecord` (the whole
tree compared), and `TestAVerdictIsReusedOnlyForItsTree` updated to the base key.

## What failed first

- **The scan's literals**: `TestNoVerdictReadsProse` first named two calls, the accept appending
  `ACCEPTED.md` (written, not read) and a test's `spec.md` in its own temporary directory; each is a
  named exemption that must still match a call.
- **The temporary directory inside the repository.** Moving `TMP` into `.check/tmp`, under the
  exclusion, failed `TestARetractionIsRefusedWhereTheAlgebraFails`: the reader finds a root by the
  nearest `go.mod`, and the test's temporary `lib/result.oro` was shadowed by the repository's. Then
  `GOTMPDIR` alone inside it failed the same test: `t.TempDir()` follows `GOTMPDIR` when it is set
  (a probe test showed it). So both stay outside, in a sibling folder.
- **"Unchanged since"** printed the record's last run, which after a reuse is the reuse itself; each
  step's entry now carries the time its verdict was computed.
- **The record was discarded by any edit during a run**, a result written while the check ran
  included; it is now kept unless the base moved.

## Measured

| | before | after |
|---|---|---|
| an unchanged tree | 20–37 min, every run | **17 s** |
| one chapter edited | the same | **7.7 s**, one chapter run and 20 reused |
| one chapter's check | 11.4 s (its six tools built) | **2.0 s** |
| the book step alone | about 9 min within a run | 4 min 12 s |
| a fresh executable's first run | 435–725 ms | **70 ms** in `oroboros-tmp` |
| a run from scratch | 35 min (11-28 morning) | **19 min** (before `oroboros-tmp` was used) |
| a traced test group answered by the cache | 11.0 s | 1.1 s |

**Item 3, measured and not built.** Every host build of cmd/build's tests logged (`ORO_BUILD_LOG`,
kept as an instrument): 634 builds in the package's 2,754 s alone, 368 s of them in the host
toolchains (Go 195 × 1,152 ms, windows 217 × 321, the JVM 76 × 561, windows32 62 × 413, JavaScript
84 × 63), 13%, and about 210 s of first-run scans, which the temporary folder removes. So 79% of the
package is our compiler, and batching programs into one host build could buy at most the 13%. The
88% host share of a program measured first was a small program's. Not built.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, emitted text, proofs, refusals | none: the emission byte-identical, the counts unchanged |
| the check's time | as measured above; an incremental run of a compiler change still runs every base step |
| check lines | `cmd/check` +450 (keys, the record, the cache, the book's tools, the tests); `ir` +60 (sampling); `docs/book/check.go` +10; `cmd/build` +12 (the build log) |
| language and compiler lines | none |
| a rule made less general | a property test's per-run cases a quarter of before in an incremental run, the whole count daily; a verdict reused under its key, checked from scratch daily |
| owed | cmd/build, emit, core and cmd/check into the cache (their tests that start `go` or `git` made to read in process); the compiler's own time in its tests, 79% of cmd/build's |

# The one-command check

```bash
go run ./cmd/check                    # every step
go run ./cmd/check -skip tooling,acceptance   # every step but the host surveys, which need every toolchain
go run ./cmd/check -only emission     # one step, or a comma-separated list
go run ./cmd/check -accept "reason"   # keep this run's emission as the baseline, and log why
go run ./cmd/check -tier2             # and the second tier, windows32
```

**The second tier, windows32** (hamza, 2026-11-19: "a second tier platform, check less often than
the others"). `-tier2` adds two steps:
- `emission-windows32`: the sweep on windows32 alone, against its own baseline in
  [windows32/](windows32/), with the same rules and its own compile-time gate. It runs alone, after
  `emission`;
- `differential-windows32`: `run.go -targets windows32`, every case built and run on windows32. A
  case declares windows32 in its `// skip:` and `// checked:` lines as it does any target.

It runs at each assessment, and before accepting a change to the LLVM layer (`targets/llvm/`,
`ir/llvm`), `lib/rt` or windows32's targets. An `-accept` with `-tier2` keeps both baselines, each
needing its own differential to pass.

| step | what it runs |
|---|---|
| `vet` | `go vet ./...` |
| `endings` | no carriage return in a tracked `eol=lf` text file **as the working tree holds it**, the set read off `git ls-files --eol` (checks-2026-11-16): git keeps the repository LF, but a file a tool rewrote with CRLF stays clean to git and is what the tests read |
| `compiler` | `go test ./core/ ./emit/ ./ir/... ./cmd/...`, scheduled (below); in a plain run the light tier, a test of 2 s or more left to the run from scratch unless its file is edited (ADR 0248) |
| `emission` | every `.oro` under `examples/`, `lib/` and `gauntlet/differential/cases/`, on every target, compared with the baseline in this directory — its output byte for byte, and what each compile cost |
| `gauntlet` | the 34 files the gauntlet's harnesses call and windows32's runtime (`lib/rt/i686.ll`, ADR 0123), 35 in all, regenerated from [`gauntlet/regen.txt`](../regen.txt) (target, source, `-name`, output, then `gen`'s flags) and compared byte for byte with the committed copies. A difference fails, naming the file: run `bash gauntlet/regen.sh`, then time the harnesses that call it, as the rule for emission asks |
| `ir` | the IR ([docs/spec/ir.md](../../docs/spec/ir.md) §11): the sweep runs `gen -ir`, so every program that emits is also lowered, verified (W1–W10) and printed to `.check/ir/`. This step fails if a program that emitted has no IR, a refused one has one, or `print ∘ read ∘ print ≠ print`. It keeps no baseline of its own until a printer reads the IR |
| `assemble` | every windows `.ll` the sweep emitted, through `clang -O2 -Wno-override-module -c`, the flags the target's own build uses: text the emission step compares can still be text clang refuses (llvmf64-2026-11-06's `icmp sgt double`); and what each object leaves free is an import or one of the triple's own symbols, `llvm-nm -u` (ADR 0194) |
| `differential` | `gauntlet/differential/run.go`: build, **run** and agree on four targets, and every skipped case × target built and run too, its skip a claim that must fail for its stated reason ([README](../differential/README.md)) |
| `book` | every committed chapter of [docs/book](../../docs/book/README.md), re-run by `docs/book/check.go`: each example's file, output, refusal and emitted code against what the chapter prints |
| `tooling` | `go test ./gauntlet/stdlib/` but the acceptance programs: the surveys twice, the pins, the hand declarations against the host; keyed on the loader, the targets and the library alone (checktrim-2026-12-18) |
| `acceptance` | the surveys' tests that build programs with cmd/build (`acceptanceTests` in `cmd/check/keys.go`), keyed on the whole base |

**The emission step runs first and alone**, since its compile-time gate measures CPU time, which a
neighbour's load moves; **the other eight then run at once**, each a verdict no load changes, and each is
reported as it finishes (differential-2026-11-13). A full check took about 50 minutes run step by step,
and about 4½ so. The emission step is about a minute plus 7 s for each suspect its gate pairs serially
(its note prints its phases); its baseline should be the current compiler's, so after an accept on a
slow machine leaves `compiletime.txt` behind, re-record it with `-accept "why" -retime` on a quiet one.

**The compiler step is a schedule** (`cmd/check/groups.go`). Its tests are jobs of measured weight,
[testtimes.txt](testtimes.txt), and `-testprocs` m (half the cores by default) is the processes it
assumes at once. No schedule finishes before τ = max(maxᵢ wᵢ, Σw/m); a package heavier than τ is split
into ⌈Wₚ/τ⌉ groups by Graham's LPT rule (within 4/3 of the optimum), each its own
`go test -run '^(…)$'`, so a planted fault never leaks from one group into another; the lighter packages
share one `go test`. The partition is checked: every test `go test -list` names must report in the
`-json` stream, or the step fails naming it. A test the table does not know weighs its median;
`-accept "why" -retest` re-records the table from the run whose verdicts the accept uses, every
test having run (`-retime` is the compile-time table's, and needs `-timing`, which runs no test).

**A test's time is judged** (hamza, 2026-12-15; [polybox](../results/polybox-2026-12-15.md)): a test that takes past five minutes and
three times its weight in the table, or past five minutes with none recorded, makes the compiler step a REVIEW naming it. Make it
faster, or keep its time with `-accept "why" -retest`, which an accept allows where the tests' times are the step's only review. The
weight is a time measured in a check like this one, so a load that slows every test slows it too, and the floor keeps a test of
seconds from being judged by its noise. A claims' prover test took 25 minutes in a check that passed, and nothing asked why.

**Which planted faults a run plants** (hamza, 2026-12-19: "plant only the affected bugs at a merge, all nightly"; `cmd/check/faults.go`): a run from
scratch plants those the branch affects, of each test file changed since main and of each naming a fault that a changed code file declares; `-night`, a
run from scratch, plants every one, at night, and each check says how long ago that was. `-witnesses` runs the compiler step's tests that plant a fault, every fault planted, and nothing else, recording no verdict: what a change to an analysis may have blinded, in ten minutes ([witnesses](../results/witnesses-2026-12-20.md)). Until then:

**A planted fault runs daily** (hamza, 2026-11-30): in the run from scratch, and in an incremental run
for a test file the change edits, by `planted.Due(t)` at the head of the test's faults
([checktime](../results/checktime-2026-11-30.md)).

**The check has a memory budget** (`cmd/check/memory.go`, [targetleak](../results/targetleak-2026-11-28.md)):
what is available less a quarter of the machine, its user's. Each step claims its measured peak, whole, and
each test group is granted what it is expected to hold, about half of its claim ([roomclaims](../results/roomclaims-2026-12-31.md)),
from one pool of 0.85 L, and waits until that fits; the check and
all it starts are one Windows job below normal priority, which ends, naming the programs that hold the
memory, past nine tenths of L. It prints L first, and last its peak and who held it. The job is
made and watched by a process outside it ([guardout](../results/guardout-2026-12-22.md)): `check` starts itself.

**Each step's verdict is a function of what it reads, and is reused while that is unchanged**
(`cmd/check/keys.go`, [check-research.md](../../docs/check-research.md)). The tree has three classes:
**prose** (a Markdown file outside `docs/book/` and `docs/spec/`: the results, the decisions, the notes,
CLAUDE.md, README.md; a license or a notice), which no verdict reads (`TestNoVerdictReadsProse`); **a chapter**
(`docs/book/*.md`), read by the book step alone; and **the base**, every other file. A step's key hashes
its part with `go version` and `-tier2`: the base for every step but endings (which reads every file and
always runs) and book, which is keyed chapter by chapter on the base and the chapter. **A program is
read by its tokens** ([checkkeys](../results/checkkeys-2026-12-17.md)): a step that reads an `.oro` file
only through the compiler is keyed on the lexer's image of it, each token at its line and column, and the
directive comments its harness reads (`// expect:`, `// skip:` …), so a comment's edit that keeps the
lines reruns none of them; a chapter reads by their bytes the files it quotes (`file`, `part`), and the
check's own tests every program. Go is keyed on its bytes. A run records, in
`.check/verdict.json`, each step's status under its key, merged with the prior record (a reused or
skipped step keeps its entry), and only if the tree is the same when it ends. A plain run reuses each
step that passed under its current key, and each chapter that held; the emission step runs whenever
`ir` or `assemble` does, which read its outcomes. So a prose commit checks in seconds and a chapter's
edit in that chapter's time. **The memo's oracle is a run from scratch**, reusing nothing: `-short`, which decides a merge and leaves to the
night the tests that the change does not reach (`when.txt`; every one runs where the branch has accepted an emission already), `-full`, or
any plain run when the last run from scratch ended over a day ago (a run from scratch is recorded as
one only when every step ran and passed). An incremental run's compiler step samples the property
tests: a quarter of their cases, drawn from the key of the code they read (`planted.Seed`, `ORO_DRAW`), so that a verdict is of the code, and in a run that continues a failed one from the key they had there, so that the case that failed is asked again (`cmd/check/draw.go`), logged (`ORO_PROPERTY=sample`, `ORO_SEED`
reproduces, `ir/property_test.go`); a run from scratch draws their fixed seeds whole. And in an
incremental run **Go's test cache answers the traced packages' groups** (`ir/...`, `cmd/gen`;
`cmd/check/groups.go`): `go test` records every file a test opens and every variable it
reads, a verifying trace, blind only to subprocesses, so a package qualifies when none of its files
starts `go` or `git` (`TestATracedPackageStartsNoReader`); every other package, and every package in a
run from scratch, runs with `-count=1`.

**A run from scratch that fails is continued** ([resume](../results/resume-2026-12-23.md)): the same command within a day takes what passed in it under its key and runs the rest, the heavy tests and the planted faults with them; when the last passes, that is a run from scratch, as old as its first part. What it did not reach has no verdict, and nothing older stands in for it. A plain run in between ends that, since a plain run takes from the memos inside the steps. A test of `cmd/gen`, `cmd/build`, `cmd/oro`, `ir`, `presburger` or `library` is keyed on its own code and what that calls, not on its neighbours' (`testimage.go`), and of `targets/` on the files its programs can reach (`testreads.go`, [testreads](../results/testreads-2026-12-25.md)), where a run was seen to read no other: the compiler says each load it makes and for which test (`ORO_READS`, `core/opened.go`), and Go's log of the process has every other open; a test that read more, or was not asked, keeps the key on all of `targets/`. The surveys' tables and the gauntlet's scripts and logs are in the keys of the tests that read them alone (`TestTheEvidenceIsTheSurveysAlone`). A failing test is named when it fails, while the rest runs on.

**Tests that set nothing of their process run six at once in one** ([sideby](../results/sideby-2026-12-23.md); `besideWide`, `cmd/check/groups.go`), since the memory, and not the processors, is what holds the run. A test says `t.Parallel()`, or `planted.Beside(t)` where its faults stand behind `planted.Due(t)`; `TestATestBesideOthersSetsNothing` refuses a mark on one that sets a variable, the environment or a fault, or reads one of the process's counts, and says which. Such a test runs alone.

**Temporary files go where the real-time scan does not look**: a test builds fresh executables in
its temporary directory, and a fresh executable's first run took 435–502 ms where the scan looks and
71–114 in an excluded folder. A test's temporary directory must stay outside the repository, since
the reader finds a root by its `go.mod` and a temporary `lib/` under the repository is shadowed by the
repository's (it failed the retraction test), and `t.TempDir()` follows `GOTMPDIR` when it is set. So
`TMP`, `TEMP` and `GOTMPDIR` are the sibling folder `oroboros-tmp` when that exists, excluded by the
machine's owner, and the system's otherwise.

**An accept reuses a passing run of the same base** (`cmd/check/verdict.go`): `-accept` on a tree whose
base key is the one the record's compiler and differential steps passed under runs the emission step
alone, for the baselines it writes, and takes every other verdict from the record; its emission must be
the recorded one, outcome for outcome, or the accept is refused. So a step pays one full run and an
accept of a minute or so, not two full runs. **Under `-full` (or `-night`) an accept reuses nothing**: every step runs from scratch and
the baselines are kept in the same run, which is recorded as one from scratch, so a merge whose emission changed is one run
(`acceptReuses`, hamza 2026-12-21).

**The book step builds its tools once**, the checker and its five tools into `.check/book-tools/`,
given to every chapter by `ORO_BOOK_TOOLS`; each chapter built its own six before (one chapter 11.4 s
→ 2.0 s).

**The quick rules are asked first** in a run from scratch ([rulesfirst.go](../../cmd/check/rulesfirst.go), [fewerruns](../results/fewerruns-2026-12-25.md)): the tests that read the sources alone, then `vet`, `endings` and `gauntlet`; what they refuse is mended before an hour is spent. After them, and in every other run,
**every step runs**, whatever the others did, so one run reports everything. Exit codes:
`0` all pass and emission is byte-identical, `1` a step failed, `2` emission changed or a compile got slower, and needs review.
**Under `go run` a non-zero code shows as 1**, with the real one on the last line (`exit status 2`).
The summary's `REVIEW` or `FAIL` is what to read; `go build ./cmd/check` gives a binary whose exit code
is the real one.
Every step's full output is in `.check/logs/`, which git ignores.

## The rule for emission

**Byte-identical is the default.** Emitted code is compared byte for byte with `testdata/emitted/`, and every
compiler outcome with `outcomes.txt`:
- whether each source emitted or was refused on each target;
- the hash of what it emitted;
- every line the compiler printed, including the per-program **proof counts** and any refusal.

So a weaker proof shows as a change before it shows as a refusal, and a program that stops emitting
cannot vanish from the comparison. The sweep this replaces did both of those wrong, and it skipped
`examples/tally`.

**A difference is a change, not a failure and not a pass.** It is reported for review (exit code `2`),
with a `git diff --no-index` command for each changed file. Then:

- **Keep it** when the new result is **correct and no slower**:
  1. the compiler, differential, tooling and acceptance suites pass;
  2. where the program is one the gauntlet benchmarks, the benchmark does not regress beyond the 15%
     noise floor (CLAUDE.md), measured against hand-written code as the gauntlet requires.

  Then `-accept "reason"` makes it the baseline and appends the reason to [ACCEPTED.md](ACCEPTED.md).
  The reason should say what changed and what evidence shows it is an improvement.
- **Otherwise it is a regression**, and the code is fixed, not the baseline.

**`-accept` is refused unless the compiler and differential steps ran and passed in the same run.** The
reason is written by a person; the correctness evidence is not. If the tooling step was skipped, the log
records that.

Two conventions the sweep reads rather than guesses (ADR 0023):
- **The differential cases are compiled with `-checked`**, because `run.go` builds them that way.
- **An example compiled with `-checked`** says so on its first line: `; BUILT WITH \`-checked\``.

## The rule for compile time

**Two checks, one for each kind of quantity** (hamza, 2026-11-24, [timing](../results/timing-2026-11-24.md)).
Correctness is a function of the tree: emitted bytes, proofs, refusals and test verdicts are the same
on any machine at any time. Compile time is a function of the tree and of the machine's state,
T = t(c) · m · κ · (1 + ε), and a verdict on it is only as good as the conditions it was taken under.

- **`go run ./cmd/check`** judges correctness. It sweeps once, and **notes** the compile times: the
  median against the table, and how many compiles read past the rule. It never runs a second sweep or a
  pair, never fails on time, and its `-accept` moves no entry of the table and writes none: a new
  compile gets its first from the next `-timing -accept`, whose store is off (a plain accept's was on, and
  `freight` stood at 6 s where it takes 141, [timing](../results/timing-2026-12-28.md)).
- **`go run ./cmd/check -timing`** judges compile time, the emission step alone, by the rule below. It
  first asks whether the machine is quiet: a fixed integer workload pinned to one P-core
  (`cmd/check/quiet.go`, about 0.7 s, steady to 2%) within 1.15× of its recorded reference
  ([calibration.txt](calibration.txt)), and the sweep's median compile within 1.25× of the table. If not,
  it says why and judges nothing, but for one case: a quiet calibration with a median past the band is
  either the compiler moving every compile or a load one core cannot see, and the five compiles at the
  median are paired serially against the baseline's binary, where the machine cancels; paired at 1.25×
  or more, the compiler moved the median, for review ([golibtime-2026-11-28](../results/golibtime-2026-11-28.md):
  the Go target read `lib/result.oro` 328 times a load, and the check said only "not quiet").
  **Its sweep runs four compiles at once** unless `-jobs` says otherwise (hamza, 2026-12-11, by the algebra,
  set-aside-2026-12-10 §1): with the instance store off each compile builds its target's instances itself, and twelve
  at once loaded the machine the gate then judged (1.69×, "not quiet", its pairs 1.00×; 0.51× at four,
  [timing-2026-12-10](../results/timing-2026-12-10.md)); a compile's time is the compile's, so the rest is held fixed.
  `-timing -accept "why"` moves the table on evidence, and records the
  calibration's reference; it needs no other step, its tree's emission being the baseline's. `-retime`
  goes with `-timing`.

Run `-timing` when the machine is quiet: before an assessment, after a change to a compile's hot path,
or when the plain check notes compiles far from the table. A regression under the plain check's notice
is found at the next timing check and placed by its pair, which is against the commit its number is of.

What follows is the timing check's rule.

**Every compile it judges runs with the instance store off** (`ORO_NOCACHE=1`, hamza 2026-12-10, set-aside-2026-12-09 §3),
both sweeps and every pair. A target's instances are stored once a machine (instcache-2026-12-09), a memo of a compile's time
across processes that belongs to the machine's state, not the compiler's. A warm sweep measures the memo's lookups and would
hide a regression in any instance it answers; a cold one measures its writes, contended. The table was recorded before the
store, so the store off compares like with like. The store's own gain is measured apart when it changes, and the plain check's
note keeps the store, as a developer's machine has it.

**A compile is SLOWER than the baseline when it takes at least 1.5× the time and at least 250 ms
more.** Either half alone is wrong, and both were measured rather than chosen
([compiletime-2026-09-21](../results/compiletime-2026-09-21.md)):

- the ratio **1.5** sits above the largest variation seen between three sweeps of one compiler for a
  compile over 300 ms (1.21×), and below the smallest regression this gate exists for (freq, 1.67×);
- the delta **250 ms** sits above what Windows' 15.6 ms CPU-time tick does to a small program, where
  16 ms against 47 ms is one tick against three and a ratio of 2.9 means nothing.

The delta is also what lets the rule catch a *small* program that became slow. A floor on the
baseline would have been the obvious design, and it would have missed the tokeniser, whose baseline
was 234 ms when it went to 2,109.

**What is measured** is the CPU time of each `gen` process in the emission sweep — user plus system.
It is not the time a person waits: the sweep runs 16 compilations at once, and the tokeniser costs
about 2.5× its serial time there. It is **repeatable on a quiet machine**, because the job order and
so the contention are fixed. It is **not repeatable against a neighbour's load**
([compiletime-2026-09-25](../results/compiletime-2026-09-25.md)):
- the same compile of freq costs 1.6× the CPU on an E-core as on a P-core;
- Go's collector runs idle mark workers on every idle core, so a GC-heavy compile's CPU time also
  grows with how many cores happen to be idle.

Under load, freq read 1.63× in two consecutive sweeps with the compiler unchanged. So **the sweep
screens, and a pair decides.** This run's times, with wall time beside them, are in
`.check/compiletime.txt`.

**Within one mode, noise only adds time** — a cache miss, a neighbour's GC — so the minimum over
repeated observations is the estimate (Chen & Revels, *Robust benchmarking in noisy environments*,
2016). **Across modes it is not.** A heavy compile's sweep time has two modes about 1.5× apart, P-cores
and E-cores: `big-bits` on windows was recorded at 83, 86, 58, 85, 76 and 48 s with nothing to explain
it ([gaterule-2026-11-23](../results/gaterule-2026-11-23.md)). The rule's ratio is 1.5, so an entry
taken in the low mode makes every ordinary run a suspect. Hence:

- **what a compile takes from a sweep is the minimum of two**, because one slow reading would hide a
  regression;
- **the table moves only on evidence about the compiler** (`recordTimes`). A compile inside the band
  keeps its entry, so a run in the low mode changes nothing, and a slowdown under the rule accumulates
  against a fixed entry;
- **a suspect explains itself before it is reported**: the sweep runs again and the rule is applied
  to the per-compile minimum. A clean run pays nothing for this. The second sweep also compares the
  two sweeps' emission, which is the only place the check runs the emitter twice;
- **a suspect both sweeps keep is PAIRED against the baseline's own binary.**
  - That binary is `gen` built from the commit that last wrote **that suspect's line** of
    `compiletime.txt`, in a tree extracted with `git archive`, so it reads its own targets and sources.
    A number is an entry's, so its commit is: the file's last commit may have added another case's
    lines alone, and is then the compiler being judged (timing-2026-12-12).
  - It and this run's `gen` compile the suspect alternately and serially, with `GOMAXPROCS=1`. gen is
    single-threaded, so one P changes only how its collector is scheduled, and CPU time becomes the
    compile's work.
  - **Both are pinned to one logical processor of the fastest class** (`cmd/check/affinity.go`). The
    kind of core is a factor κ of the observation, and on this machine a large one: `big-bits` costs
    38.0 s on a P-core and 73–75 s left to the scheduler. On one core κ is the same on both sides and
    cancels in the ratio ([pinned](../results/pinned-2026-11-23.md)).
  - A pinned pair stops after two rounds whose ratios agree within 2%, and takes a third otherwise.
    One that could not be pinned takes all three, and the note says so.
  - The rule is applied to the ratio of the two minima.

  A suspect the pair clears is **not reported**, and `-accept` **corrects its entry** to
  max(B, N / (r · max(d, 1))): B the entry, N the sweep's time, r the pair's ratio and d the median
  drift. N/r is what the baseline's compiler would read in this sweep, so a real slowdown the pair
  measured stays out of the entry, and dividing by d keeps a loaded afternoon from widening the gate.
  The suspect then stops costing a pair on every run. A suspect it confirms is listed with both
  figures. When no pair can be
  made, the suspect stands and the note says why: `compiletime.txt` has uncommitted changes, or the
  baseline commit does not build.

  **Serial alone would not do.** freq costs 0.68× its sweep time serially, so a serial time held
  against the sweep's baseline would let a 1.47× regression through. A pair costs four compiles on a
  P-core when its rounds agree (`big-bits`, the largest suspect, under 3 minutes), and only on a run
  the sweep flagged twice.

**The machine moves too.** The same binary measured 7.0 s on 2026-09-17 and 8.8 s on 2026-09-21. So
the verdict carries the **median ratio** over the compiles above 300 ms: one regression moves a few
of them, the machine moves all of them. A median of 1.3× or more is reported as the machine being
slower than when the baseline was taken, with the advice to re-run idle and on mains power.

**A slower compile is a change for review**, like a changed output: exit code `2`, the compiles
listed with their ratios, and kept only with `-accept "reason"`, which logs every accepted slower
compile in [ACCEPTED.md](ACCEPTED.md).

**A FASTER compile is the mirror**: at most 1/1.5 of the baseline and at least 250 ms quicker. It is
reported, not a failure, and `-accept` records it **once it is confirmed the way a slower one is**:
faster in both sweeps (the larger of the two), with the machine's median speed taken out, and faster
in a pair against the baseline's binary. A buy-back is then locked in, so a regression all the way
back is caught ([tokenize-compile-2026-09-23](../results/tokenize-compile-2026-09-23.md)), and a run
that merely landed on P-cores records nothing.

**`-accept "reason" -retime` raises entries and never lowers one**: each becomes max(B, N / max(d, 1)),
so an entry taken in the low mode rises to the ordinary one, and a retime that itself ran in the low
mode changes nothing. A real gain below the rule's resolution (the memos' 1.78× serial measured 1.48×
in the sweep) is therefore **not recorded**: a sweep cannot tell it from the low mode. Its only cost is
that a regression back to the old time passes the screen.

**What this does not catch**: a slowdown under 1.5× on one program (freq on the JVM moved 1.30× at
7e36002 and would pass), and a uniform slowdown of the whole compiler under the machine's own drift.
The median is printed on every run so that the second is at least visible.

## What this does not do, and the gap it found

**It does not benchmark the emitted code.** That is the second half of the emission rule and stays a
person's measurement against hand-written code. It does gate what the COMPILER costs, above.

**It says which benchmarks a change reaches, and leaves the timing to a person.** The generated files
the gauntlet benchmarks (`gauntlet/go/gen_*.go`, `gauntlet/js/gen_*.mjs`, `gauntlet/java/gen/*.java`)
are listed in `gauntlet/regen.txt` with the source, target and name that produce them, and the
`gauntlet` step regenerates each and fails on a difference (since 2026-10-25). Until then the list was
run by hand: gauntlet-2026-09-07 found three files still on the retired portable layer, all 26 were the
term backends' output of August until gauntlet-2026-09-29, and `regen.sh` failed silently from the J
switch to work-2026-10-22, so `gen_report_native.go` was a week stale.

## Files

| file | what |
|---|---|
| `testdata/emitted/` | the baseline's emitted code, one file per source and target — under `testdata/` so the go tool never compiles it as a package |
| `outcomes.txt` | every source × target outcome, hash and compiler output |
| `compiletime.txt` | every source × target compile time in the sweep, the minimum of two sweeps, in milliseconds |
| `ACCEPTED.md` | every accepted change, with its reason |
| `windows32/` | the second tier's baseline, the same four files (`-tier2`) |
| `../../.gitattributes` | keeps git from converting this directory's line endings |

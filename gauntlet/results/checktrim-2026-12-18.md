# checktrim: the check's time, trimmed where it was work done twice (2026-12-18)

hamza asked for a map of the check and then for the time it wastes: "remove the duplicate compiles and split tooling first",
then "go ahead, don't stop until you are done. if you see any other time that we can win and shorten it take it."

## What was measured first

A plain check took about 35 minutes: the emission sweep alone (about 2 minutes), then the compiler step (33 minutes, the
critical path) beside the book (11.7), the tooling (12.1), eval (8.1) and the differential (4.5), each timed under the load of
the others. Three facts set the work:

- **Each compile loaded its target.** `emit.LoadTargetLayers` took 276 ms on Go (96 files, 2,780 declarations), 116 on windows
  and 46 on the browser, against some 12 ms for a small program's own compile. Every test that compiles many programs, the
  book's blocks and eval's 1,384 compiles paid it at each one.
- **The random tests were 1,081 of the compiler step's 5,700 test-seconds**, each drawing its whole count in every run.
- **`TestABookBlockIsChecked` took 130 s** building the book checker's five tools for chapters that needed none; **the tooling
  step** reran its declarations' 70 s at every change to the compiler, keyed on the whole base because its acceptance
  programs read it.

## What was built

1. **A target is loaded once a process, and each compile is handed its own copy** (`emit/loadmemo.go`). A load is a function of
   its files, the planted faults and the `ORO_` switches: the memo's key is those, the files by a fingerprint of each one's
   path, size and time of writing under the load's roots (about 5 ms). A compile writes onto its target, so it is handed a
   copy: Go's load 276 → about 20 ms, windows 116 → 8, the browser 46 → 6.
2. **The book's checker builds a tool when a block first needs it** (`docs/book/check.go`): `TestABookBlockIsChecked` 130 s → 0.6.
3. **A plain run draws a quarter of a random test's fresh cases** (`planted.Sample`, the rule `ir/property_test.go`'s
   `propertyCases` already kept for four tests): nine more tests, their fixed seeds whole, their planted faults the daily run's
   and the edited files' (`planted.Due`). A run from scratch, and any run by hand, draws everything.
4. **The tooling step is two**: `tooling`, the declarations held to their hosts, keyed on what its tests link (core, emit,
   planted, the targets, the library, its own folder), and `acceptance`, the programs `cmd/build` builds, keyed on the base.

## What failed first

- **The emission oracle found 2 of 120 programs emitting otherwise in one process than alone**, the same with every load fresh.
  Bisected: `wordcount-go` on Go was refused in-process and emitted by the sweep, because the sweep compiles it with `-checked`
  (its first line says so) and the test did not. The test now compiles each program as the sweep does (`needsChecked`'s rule).
  No state leaks from one compile to the next.
- **The copy panicked** on unexported fields of a struct held in a map: copied through an addressable temporary.
- **The instance memo turned off**: it pays only where a process loads twice, which it asked of `Loads()`, counted in the load
  that the memo no longer ran. Loads are counted where a target is handed out.
- **`TestALoadReadsEachImportOnce` counted nothing**, a memoized load reading no file: it calls the load itself.
- **A heredoc wrote my two new tests over `emit/loadmemo_test.go`**, the import and library-form memos' tests. The plant census
  caught it (two faults switched on by no test); restored, mine in `emit/loadcopy_test.go`.

## Witnesses

| rule | test | planted fault |
|---|---|---|
| a compile's writes are its own copy's | `emit` TestACompileWritesOnlyItsOwnTarget | `PlantLoadShared` |
| a load is keyed on its files | `emit` TestALoadIsKeyedOnItsFiles | `PlantLoadKeyWithoutFiles` |
| programs compiled in one process emit what they emit alone | `cmd/gen` TestTheLoadMemoChangesNoEmission, a twentieth of the emitted outcomes | `PlantCopyLosesAliases` |
| the declarations' step is keyed on what it reads | `cmd/check` TestToolingIsKeyedOnWhatItReads | `PlantToolingReadsAll` |
| it reads its Go dependencies alone | `cmd/check` TestToolingReadsItsDependenciesAlone, by `go list -deps` | (a package outside the set fails it) |
| every survey that builds is the acceptance step's | `cmd/check` TestEveryTestThatBuildsIsAcceptances | (the scan's own anti-vacuity) |
| a plain run draws a quarter | `planted` TestASampleIsAQuarterInAPlainRun | |

## Paid and bought

- **Check time**: the compiler step 33 → 23¼ minutes; under its load the book 11.7 → 4.4, eval 8.1 → 3.4, the differential
  4.5 → 2.1, the tooling 12.1 → 2.5 and the acceptance 3.7. A plain check about 35 → 26 minutes, on a machine hamza was using.
  `TestALoopsIntegersGoRound` 238 → 131 s, `TestRandomTablesOwnTheirNumerals` 92 → 48, `TestNoFalseClaimIsProven` 65 → 33,
  `TestAClaimChangedIsRefusedOrTrue` 64 → 28, `TestRandomResiduesAnswer` 64 → 18.
- **What a plain run no longer sees**: three quarters of the fresh random cases of nine tests, seen by the daily run; the planted
  faults of those tests' files when they are not edited, as for every other test since 2026-11-30.
- **Compile time, run time, code size, proofs, refusals**: unchanged; emission byte-identical (6,320 of 6,322 operations, 1,388
  of 1,511 loops). A `gen` compiling one program loads once, as before, plus the 5 ms fingerprint.
- **Memory**: a process keeps up to eight loads (Go's about 40 MB); the check's peak 6.1 GB of its 8.3.
- **Lines**: `emit/loadmemo.go` 230, tests 260; `cmd/check` 120; `planted` 25.
- **Rules made less general**: none. A load's memo rests on the fingerprint: a file rewritten within the clock's grain at the
  same size would be missed, which no test or tool does.

## Then the two designs hamza took ("yes, do both: the overlay and the run memo")

5. **A compile writes above its target, never into it** (`emit/overlay.go`). A compile's signature is the coproduct Σ_T ⊎ Σ_P:
   the target's operations as loaded, and the program's own, its outlined functions and the instances it makes, under names the
   load does not hold (a probe of the writes after a load found only those: `ir/progfunc.go`'s program functions and two of
   `eval/factor.go`'s). So `Target.Prims` is an `Overlay[Prim]`, the load frozen once and shared, a compile's layer above it: a
   lookup the layer's and then the load's, the left-biased union of two finite functions less what the layer deleted. The type
   made the Go compiler find every one of the 269 places that read the map; each became `At`, `Get`, `All` or `Len`, rewritten
   mechanically, and every write already went through `SetPrim` and `DeletePrim`. The other fields are copied two levels deep
   (each map cloned, its maps cloned and slices clipped; each slice clipped, so an append reallocates), the rest shared. A
   memoized Go load 20 → 2.9 ms (the fork 1 ms, the files' fingerprint the rest), windows 8 → 2.1, the browser 6 → 1.9.
6. **A host build is a function of what it reads** (`cmd/build/hostmemo.go`): the work directory's files by their bytes, the
   command, each tool by its path, size and time of writing (and windows' clang, lld-link and llvm-dlltool as its script finds
   them), and the variables the toolchain reads. The compiler is none of it, so a program emitted again byte for byte, most of
   what the book runs and the differential builds from one commit to the next, is read back from the store
   (`%LocalAppData%\oroboros\builds`, trimmed at 3 GB by last read) and no toolchain runs. A failed build and a directory (javac's
   classes) are not stored; `ORO_NOCACHE=1` turns it off, as the instance store. Like that store it stays on in the run from
   scratch: its soundness rests on the key, which the planted fault below shows can fail.

| rule | test | planted fault |
|---|---|---|
| no compile writes the load it shares: every field of each load the same after a twentieth of the corpus | `cmd/gen` TestTheLoadMemoChangesNoEmission, `emit` FieldDigests | `PlantOverlayWritesTheLoad` |
| a declaration read from the overlay is not written through | `emit` TestEveryWriteOfADeclarationTakesAVersion, the scan extended to `Prims.At(n).Args[0] = s` | (planted forms in the scan) |
| a host build is keyed on what it reads | `cmd/build` TestAHostBuildIsKeyedOnWhatItReads | `PlantHostKeyMainOnly` |
| a program built again is read back, another built | `cmd/build` TestAProgramBuiltAgainIsReadBack, on Go and windows | |

**Paid and bought, the two**: the emission sweep 2m33s → 1m34s, the compiler step 23¼ → 19m50s, so a plain check about 26 → 21½
minutes, on a machine in use; the book 6m13s with the store filling from empty, its runs read back from the next check on.
Emission byte-identical, no count changed. Compile time noted 1.36× the baseline (1.30× in the run before, both while hamza
used the machine): owed, `check -timing` on a quiet machine, a `gen` now paying the 2–5 ms fingerprint and an overlay's second
lookup. Lines: `emit/overlay.go` 150, `cmd/build/hostmemo.go` 230, tests 150; 119 files rewritten from map indexing to the
overlay's methods. Disk: up to 3 GB of artifacts. Rule made less general: none; a host build is reused only where every byte it
reads is the same.

## What the run from scratch found

The first run from scratch after the two failed in `cmd/build`'s TestRandomGuards: at seed 350342900 a program on Go was refused,
`IR_P does not verify`, W6: a π `(int -3 9223372036854775810)` over a source `int`. Not today's: the commit before today's work
refuses it too. Its `n` has the double word's interval, [-3, 2^63+2]; under `n >= 9 && n < 2^63-1` the double word's expansion
(`ir/expanddouble.go`) writes `n` into the signed word's row through a conversion, and the π of the guard `n <= 2^32` below,
renamed onto that conversion, kept the double word's interval: a restriction of its source wider than its source. A π is its own
interval met with its source's (`metInRow`, after the expansion's renames): the program verifies and answers as its meaning,
`0 -8 -1 0 -4294967297 -9223372036854775809 0 0`. Test `cmd/build` TestAGuardOverADoubleWordValueIsInItsRow, the program as drawn
then; planted fault `PlantPiRowKept`. A refusal of a true program, not a wrong answer: the verifier stopped it. The `ir` step's ranges 520,646 → 520,656, given by their own statement 515,270 → 515,280: ten π's of the corpus now met with their sources; emission byte-identical. The run from scratch then passed, the compiler step 23m20s, the book 4m49s with its host builds read back.

## Then under five minutes: what was measured, and the tier (hamza: "not just parallelism, taking out what is unnecessary")

Each claimed waste was measured before it was kept, and four were not:

- **The prover's conversions** were 9 of the 24 GB a radix sort's proof allocated in 38 s, and 21 million conversions were of
  635,000 distinct formulas. Keyed by the formula's structure (an exact key, no hash), the memo answered 47% where the pointer
  answered 8%, three and a half times fewer conversions, and the CPU time did not move (141.5 against 143.1 s, then 131.5 against
  127.7, alternated): the allocation was there, the time was not. Reverted.
- **A folder per compiled program**: a profile under load put 22 s of a 110-second proof in removing them; compiled from memory
  instead, alternated with folders, 46.4 and 41.3 s against 41.8 and 41.7. Reverted.
- **`GOGC=400`**: a fifth less CPU, the same wall time, more memory, which is what bounds the check. Not kept.
- **Work done twice**: cmd/gen's tests made 2,069 compiles of 2,057 distinct inputs, 12 repeated, 1.6 s of 606.
- **Selection by each test's dependencies** (Gligoric et al. 2015): each test of 2 s or more (490, 91% of the step's time) run
  alone with coverage and Go's test log, the sixty commits before replayed against the functions, package declarations, files and
  test files each read: a compiler commit reruns 99% of their time at the median, 62% on the mean, the prose commits none.

What a heavy proof holds at its peak, 570 of 643 MB live, is the prover's congruence of reads, `i = j ⇒ t[i] = t[j]` for every pair
of reads of a table (Ackermann's reduction, eager), and the check runs its tests under `GOMEMLIMIT=1200MiB`, so such a proof
collects almost continuously. Lazy congruence, a pair's fact made only where a model breaks it (Bruttomesso et al. 2006), is the
design that answers both; it changes which reads a round brings in, so it is a step of its own.

7. **A plain check is the light tier** ([ADR 0248](../../docs/decisions/0248-a-plain-check-is-the-light-tier.md), hamza "yes"): a
   test of 2 s or more runs from scratch, before every merge, and in a plain run only where its file is edited; a light verdict is
   recorded under its own key and reused by no run of every test. Test cmd/check TestAPlainRunIsTheLightTier, planted fault
   `PlantLightReusedWhole`.
8. **The sweep beside the other steps** in a plain run whose budget is 8 GB or more; alone first under `-timing`, `-accept` or a
   smaller budget, where starting every step at once built twenty binaries together and a 3 GB budget ended the check. Test
   cmd/check TestTheSweepRunsBesideWhatDoesNotReadIt, every step reading what the sweep makes found from the source.
9. **The instance store's trim removes inside the desktop app**: `os.RemoveAll` fails there on every entry ("too many levels of
   symbolic links"), and the trim removed nothing from 2026-12-09, 3,044 executables' entries, 16 GB, until hamza removed them; an
   entry is now removed file by file where removing it whole fails. Nothing tested the trim. Test ir TestTheStoresTrimRemovesWhatIsOld,
   planted fault `PlantTrimRemovesNothing`. The host store's cap is 1 GB, a day's builds filling three on a disk that had six free.

**Paid and bought, the tier**: the first plain run after a restart, every cache cold (Go's build cache emptied for disk space, the
instance store cleared, the host store trimmed), ran the compiler step's light tier in 10m46s against 19m50s for every test, its test
binaries built from scratch; the book was the longest step, 13m55s, chapter 22's windows programs built one after another with no
stored build to read. The next plain run, warm, reused every step but cmd/check's tests: 22 s. Owed: the light tier's time on a
compiler commit with warm caches, measured at the next one. What a plain run no longer sees: the 490 heavy tests' failures until
the merge's run from scratch. The kernel's pools, 9.6 GB (6.1 paged, 3.5 nonpaged) before a restart and 1.3 after, left a 3 GB
budget that ended two checks: the stores' churn through the app's redirected `%LocalAppData%` is the suspect, watched.

## The law the run from scratch found: a guard's name read through

The run from scratch before the merge failed one law of cmd/gen's TestAChangeThatKeepsTheMeaningKeepsTheVerdict, a value read where
a test has named it, at a fresh seed, 1061664131893, on Go and windows, the commit before the day's work failing it too:
`x = (2³¹ + c) + c·a − (7 + c); x / 2⁶²` held in two words, and the same quotient under `if x > 2⁶²` held in ℤ, every operation of
x's an integer of any size. Traced: the double word's selection kept x's operations; the rung's one demand was the arm's yield, the
quotient's fact [1, 2⁶³ + 1] past the word. x's box counts c twice, its upper end 2¹²⁵ + 2⁶² + 2³¹ − 7 where its value's is
2¹²⁵ − 2⁶² + 2³¹ − 7, and unguarded the quotient is put back in the word by relate (`ir/relate.go`), which reads x's definition,
c cancelled; under the guard the quotient's operand is the π, which relate read as an atom bounded by its source's box narrowed,
the slack kept. A π is its source named on an arm (Theorem E, ADR 0234), so relate now reads through it as through an ascription,
its own fact and its guard against its other side two more hypotheses, sound where the term runs as before. Test cmd/gen
TestAGuardsNameIsReadThrough, planted fault `PlantPiReadAsAtom`. A guard by `&&` (`x > 2⁶² && x < 2¹²⁵`) is still held in ℤ: its
arm's test is a boolean join, and no π of x is on it; noted, not the law's case.

## Adding a program: 21 minutes to 31 seconds (hamza: "why does it require running all the tests for the other programs?")

It did not. A program's outcome is a function of the compiler, the targets, the library and the files it reads, its own folder
among them; adding one changes none of the others' inputs, and a property of the corpus is a ∀ over programs, so adding q owes P(q)
alone. The check ran everything because its keys put every program in one base, every step keyed on it, and memoized whole steps.
Four refinements, each a key read off what is read:

1. **Each step on the corpus it reads** (keys.go's `corpusReads`): the sweep, ir, assemble, eval and the compiler's tests read it;
   the gauntlet `examples/json` and `examples/native`, the acceptance programs `examples/os` and `examples/tally`, a chapter the
   files it names and their folders; the differential, the surveys and vet (Go alone) none. A test derives the folders from each
   step's sources, and found one named only in comments.
2. **The sweep memoized per run** (`sweepmemo.go`): each run keyed on the generator's bytes, the targets and the library, its
   program's folder by token image, its flags and the environment, its outcome and three files restored. Its first measurement
   read nothing: `go build` stamps the commit and a modified tree into every binary, and the generator is now built with
   `-buildvcs=false`, a test reading its build information.
3. **Each compiler test by its own key** (`testcorpus.go`): 150 of 1,464 reach the corpus, by a path, the sweep's outcome files or a
   helper that names them (an over-approximation by name across the module); the rest are keyed without `examples/`.
4. **ir, assemble and the eval gate memoized per program**, each factor under the step's key without the corpus and the program's
   own text; eval's book compiles through the sweep's memo.

Measured, one program added to `examples/hash/`, after a run that filled the memos: **31 s**. The sweep 6 s (36 runs compiled,
1,152 read), ir 1 s, assemble 1 s, eval 3 s (two targets' gates, the others with nothing left), the compiler step 29 s (309 tests:
the corpus's walkers and tests with no pass recorded yet; 489 reused); vet, the gauntlet, the differential, the book, the surveys
and the acceptance programs reused. Witnesses: cmd/check's TestACorpusProgramRerunsOnlyWhatReadsIt, TestEachStepReadsTheCorpusItNames,
TestTheSweepReusesARunOfTheSameInputs, TestTheGeneratorIsItsCodeAlone, TestATestReadsTheCorpusOnlyWhereItNamesIt,
TestAStepsFactorsAreKeptByTheirInputs, each with its planted fault. The oracle is the run from scratch, daily, which reads no memo.
**What is left**: the corpus's walkers rerun whole, ∀ over every program where P(q) is owed; each would take the changed programs
as its domain to reach a few seconds.

## Lazy congruence, measured and not kept

Built in an hour's limit in its first form: the congruences of reads made and marked seen as before, the decision asking the rest
first (`Quick` handing back its model, its search unchanged), then only the congruences the values broke, twelve rounds at most,
and every one where no model or refutation came. Its verdict is the eager one's by construction (a refutation of fewer facts is one
of more; a model of the rest keeping every congruence is a model of all). On the radix sort's and the sort's proofs, alternated:
95.4 and 79.7 s with it, 72.5 and 62.0 without, both passing. The rounds that end in a broken congruence, or in no model, cost more
than deciding the congruences at once, and where they are many `Lazily` already chooses facts by counterexample after one bounded
decision of all. Reverted. The form that builds no congruence until a model breaks it would also save their 570 MB, and is owed
only where a program's proof is measured to need it.

## Not built here

- Batching the sweep's compiles into fewer processes, now worth about 3 ms of load each; the corpus-wide tests reading the
  sweep's IR; `TestALoopsIntegersGoRound`'s fixed twenty seeds (131 s), each built and run: measured again by the next checks.

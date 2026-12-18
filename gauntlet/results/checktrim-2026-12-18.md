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

## Not built here

- **The copy itself**, 14 of Go's 20 ms, most of it the 2,780 declarations. A compile's signature is Σ_T ⊎ Σ_P, the load's
  and the program's own: next, the load frozen and shared, each compile writing a layer above it (hamza: "yes, do both").
- **A host build whose emitted program did not change**: the book's `run` blocks and the differential's cases build and run
  programs whose text the sweep proves byte-identical from commit to commit. Next: the build memoized on everything it reads.
- Batching the sweep's compiles into fewer processes, the corpus-wide tests reading the sweep's IR: measured again after the two.

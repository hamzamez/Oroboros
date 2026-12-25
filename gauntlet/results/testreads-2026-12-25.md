# A test is keyed on what it reads of the targets and of the surveys

2026-12-25. An edit of one browser declaration, or of one line of `gauntlet/stdlib/win32/prose.tsv`, ran the compiler's 2,185 tests again, an hour. hamza's rule: "a commit enters main when every test has passed on what it reads of that commit, and no test is run twice on the same". The word is *reads*: a key that leaves out something a test reads lets a wrong answer in, which is far worse than an hour.

## What a verdict is a function of

A verdict is v(t) = v(tree|R(t)), R(t) what the test t reads: its code and the code linked with it, the files it opens, those it looks for and does not find, the folders it lists, the environment and the tools. So a pass is good for any tree equal to that one on some S ⊇ R(t). This is a verifying trace (Mokhov, Mitchell and Peyton Jones, *Build Systems à la Carte*). A trace recorded by a pass is a sound key when it has every read, since a deterministic test whose reads are the same makes the same reads.

Two things break that here, and each decides part of the design:

- **A read may be another test's.** Two tests of one process share the loader's memo, and only the first opens the file.
- **A read may be another process's.** A test starts `oro`, `go`, `node`, `clang`. Go's log has only the test's own process.

## What is built

**1. The surveys' evidence is keyed where it is read.** `gauntlet/stdlib` holds what a header or a page was read to say, and the Go that reads it; its own tests read it, `webidl`'s and `cmd/check`'s. No step but `tooling`, `acceptance`, `compiler`, `vet` and `endings` is keyed on it now. Nor is a compiler's package on the gauntlet's scripts, tables and logs (`measured`, `cmd/check/keys.go`), which also ran everything again. `core`, `emit` and `eval` stay keyed on its Go, which they read as text. `TestTheEvidenceIsTheSurveysAlone` reads every string of every package and refuses one that names a file its key leaves out, or a call into a survey package other than `ReadHand`, which reads `targets/` alone. Traced too: 167 light tests of `emit` (30), `cmd/gen` (42), `cmd/build` (44), `ir` (32) and `ir/llvm` (19), run with Go's log of their opens, opened no such file; `core` and `eval` were not traced. Each run of the check now asks the same, and a file it finds is in that package's keys from then on (`TestAStrangerIsKeyedFromThenOn`).

**2. A test of `cmd/gen`, `cmd/build`, `ir` or `presburger` is keyed on the target files its programs can reach** (`cmd/check/testreads.go`). Two halves, neither enough alone:

- *Worked out.* The loader takes of a target the part that the program's text reaches, a closure monotone in its words. A test's programs are made of strings it holds and of files those name. So the closure of all of them at once holds the closure of each: that is S(t), whole files, on all targets, computed by the loader's own code (`emit/partreads.go`), in about 4 s for every test (the prototype's; 12 s in the test that asks it of 1,469, beside other work).
- *Asked.* The compiler says each load it makes, for which test and of which files (`ORO_READS`, `core/opened.go`), in the test's process and in those it starts. Go's log of the process has every open the compiler did not make. **A verdict is kept under the narrow key only by a run that was seen to read no more than S(t).** Otherwise it keeps the key it had, on all of `targets/`. A load that nobody can attribute, as one inside a `sync.Once`, counts against every test of the process.

So a mistake in the first half costs a rerun, and not a wrong verdict.

**3. One index a folder** (`emit/partindex.go`). `%LocalAppData%\oroboros\instances\modules` held 150,672 files, one for each *list* of folders a load names; a test writes its program in a folder of its own, so each made another that nobody would read. The index is now of a folder of 16 files or more, in `parts/`, and goes a week after it was last read. The old ones go 200 a write, and all at the check's start.

## What each test sees

| test | its fault |
|---|---|
| `TestTheEvidenceIsTheSurveysAlone` | `PlantEvidenceKeyed`, `PlantProgramsAreEvidence` |
| `TestATestIsKeyedOnTheTargetFilesItReaches`: 11 edits against 10 tests of a small tree | `PlantReachOfNoFile`: the programs in files left out, and the test of one keeps its key |
| `TestARunSaysWhatItRead`: real processes, a path put together of two strings, a child, a load of the whole, a listing, a `sync.Once`, a file opened by hand | `PlantReachUnasked`, `core.PlantOnceIsOneTests` |
| `TestTheStepRunsWhatReadsTheEdit`: the compiler step end to end; a file edited reruns the test that names it and the one that hides its name, and not the third | `PlantReachUnasked`: the one that hides it keeps its verdict |
| `TestAStrangerIsKeyedFromThenOn` | `PlantStrangersUnkeyed` |
| `TestWhatManyProgramsReadHoldsWhatEachDoes` (`emit`): the closure of many is asked against each program's own load | `PlantReadsUnsaid` |
| `TestTheIndexIsOfTheTargetsFolder`, `TestAnIndexNobodyReadsGoes` | `PlantIndexOfEveryFolder`, `PlantIndexesKept` |

## What it buys

Each of the last 30 commits of `main` against its parent, both keys computed on the two trees. Tests to run, and their recorded weight:

| commit | before | after |
|---|---|---|
| 3ef650e3, 9f2978e6: evidence and tests | 2,207 and 2,186; 4,883 and 4,862 s | 644 and 644; 350 and 359 s |
| 118cb3ff: the gauntlet's files of windows | 2,207; 4,883 s | 115; 76 s |
| 2008896b: `webgpu.oro`, evidence, two tests | 2,186; 4,862 s | 1,006; 1,811 s |
| b9ea7630: `webgpu.oro`, `xhr.oro`, one example, evidence | 2,207; 4,883 s | 1,265; 2,528 s |
| the other 25: 10 run none, 15 change the compiler, the check or their own tests | | the same |
| **all 30** | **35,329; 72,544 s** | **28,010; 53,294 s** |

So 21% fewer tests and 27% less time. **The first part is most of it**: 13,843 s of the 19,250 saved are its three commits. The other 5,406 s are two commits of thirty, which need both parts. What the second part is for is the incident: one declaration mended between a run that failed and the same run continued.

One file edited alone, of the 1,551 tests that can have a narrow key (3,837 s):

| file | tests | seconds |
|---|---|---|
| `targets/browser/webgpu.oro` | 143 | 198 |
| `targets/win32/ipmib.oro` | 167 | 198 |
| `targets/go/sort.oro` | 128 | 210 |
| `targets/win32/winuser.oro`, `targets/go/strings.oro` | 1,551 | 3,837 |

Beside them 644 of `emit`, `core`, `eval`, `cmd/check` and `planted` always run, some 350 s. The last row is the limit: 86 files are in every program's part, by what the language's own names need, and an edit of one runs everything.

## What failed first

- **The reuse bought almost nothing, and every test passed.** Names are followed without scopes, and "a test that walks a folder reads all of `targets/`" reached a helper of nearly every test: 752 of `cmd/build`'s 769 and all of `ir`'s 244 were on all of `targets/`. Sound, and useless. Only the count over real commits said so. Now a listing is the loader's to say, 76 of 1,469 are on all, and the test holds it under a tenth.
- One test that lists `targets/` itself took the narrow key from all 31 of its process. The 34 that name `targets/` to open run apart now (`plan`).
- `core.PlantOnceIsOneTests` was not seen, because the helper's process never switched it on.

## Why not

- **The trace alone as the key.** The loader's memo gives a shared read to the first test only; and every load asks each file of a target what is in it, so the trace has them all.
- **What is worked out alone.** A path put together of pieces is in no string.
- **Single declarations as the unit.** Of 23 commits that edit a file every program has, 14 left the text a program keeps as it was. But a line number, the list of a module's members and what was cut also reach a compile, and each would have to be in the key. Worth asking again if the last row above hurts.
- **`examples/` and `lib/` the same way.** The closure needs their text and not only their names; they do not fall out of the same door. Not built.

## What this does not reach

A package whose tests are light enough to run whole in one command (`presburger` and the printers' packages, some 80 tests) is not asked, so it keeps the whole key and reruns as before; so does a group that Go's own cache answers.

## What this does not see

A table of compiles that tests share with each other, under a path no string says: there is none today (every package variable of these packages' test files was listed), and nothing refuses one. A test that starts a process which reads `targets/` and is not our compiler, other than `go test`, which is known by its strings. The run from scratch is the oracle of both, as of every key.

## Paid and bought

- **Bought**: the table above. The store's 150,672 files to one a folder.
- **Paid, code**: about 1,350 lines of Go added and 109 taken out, 860 of them in `cmd/check/testreads.go` and `core/opened.go`, and about 800 of tests. The language, the emitted text, the proofs and the refusals: nothing changed.
- **Paid, time**: about 4 s of the compiler step to work out the reaches; the asking itself is under this machine's noise: 42 tests of `cmd/gen` took 49.8 and 34.0 s of processor time unasked, 42.5 asked, other sessions running (their wall, three pairs before, was 13 to 23% longer asked). It is owed on a quiet machine. The next check runs every test once, its keys being new.
- **Less general**: the tests that open `targets/` themselves no longer share a process with the others, up to two more groups a package.
- **Owed**: a whole check on this branch, which no worker may run; the first such run says how many tests keep the narrow key. Of the 131 traced here in the packages that may, those that open `targets/` themselves apart, 104 kept it, 27 are on all by name, and none was found reading more.

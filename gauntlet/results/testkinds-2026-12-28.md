# What each slow test is for

2026-12-28. The slowest tests, down to 80% of the time of a full run, were read one by one: 593 entries of the time table, 581 of which are tests that
still exist. The question was hamza's: are there checks we do not need? The survey changed nothing; what was then done of it is [below](#what-was-done), and hamza had three tests deleted and one cut down.

## In short

**Almost nothing repeats, and much is asked at the wrong time.** Tests that only repeat what another step or test asks are 2% of the time. The larger part
is tests that a merge cannot have affected, and work done several times inside one test.

| kind | s | share | |
|---|---|---|---|
| A, the language is right on programs of its own | 5,601 | 42% | |
| C, a planted fault | 2,235 | 17% | about 540 s of it in 93 tests that plant their faults in every merge |
| D, a random search | 2,040 | 15% | |
| B, a wrong program or claim is refused | 1,430 | 11% | |
| F, compared with a host | 891 | 7% | |
| E, a shortcut of the compiler's changes nothing | 853 | 6% | |
| G, repeats another | 242 | 2% | |
| together | 13,292 | | and 360 s of 12 entries whose tests are gone |

**When each needs to run**, by my reading of what can turn it red:

| | tests | s | share |
|---|---|---|---|
| in each merge the change can affect | 292 | 5,362 | 40% |
| only when its own files, or the code of its program, change | 242 | 5,991 | 45% |
| at night | 47 | 1,939 | 15% |

- **To the night, 1,939 s**: the random searches over the whole compiler (`TestWhatIsAskedIsAnswered`, `TestRandomProgramsAnswer`), the tests of the compiler's kept answers over
  the whole corpus (`TestTheLoadMemoChangesNoEmission`, `TestATreesEffectIsNoLessThanItsCodes`), and the tests that are nothing but a planted fault. A merge that changes the
  part one is about must still run it, as `planted.Nightly` already does for three. A merge that changes the prover must keep `TestNoFalseClaimIsProven`.
- **Only when their own files change, 5,991 s**: 54 tests of a library module (2,245 s), 68 of one small part of the compiler (2,038 s), 85 of declarations of a target, mostly
  Windows (1,297 s), 22 of one example or page (261 s), 13 of the check itself (151 s). For the libraries, the targets and the examples this is safe only with a second
  condition: the code emitted for the test's program is what it was. A change in the compiler can break a library's answer while the library is untouched, and the emission step sees only the
  programs of `examples/`, the differential cases and each library file by itself. So it needs [check.md §8](../../docs/architecture/check.md)'s first item.
- **Waste inside tests, about 3,100 s**, a quarter of the time, in 266 tests. Four causes are most of it:
  1. **Programs the emission step has just compiled are compiled again to be run**, about 450 s in two tests (2 and 4). They should take its text, build and run it, and only where it changed.
  2. **93 tests plant their faults in every merge**, about 540 s, since they do not ask `planted.Due`. Two lines a test; a merge then plants the faults of a test whose file it changes, or that names a fault declared in a `.go` file it changes, and the night plants all. **A fault that is a changed copy of a library or a declaration is not asked for by a change of that `.oro` file**, only by the test's own or at night.
  3. **Small programs are built one by one**, each with a host build of its own, where one program a target would do: 36 tests, 22, 67, 74 and 99 the largest.
  4. **Searches drawn whole in a merge**, or fixed cases kept for faults that no longer exist (7, 11, 14, 25, 30, 113, 114, 118). Test 14 asks 25 terms for the one that was wrong.
- **What repeats, 242 s.** In full: `TestKNStarsInstancesByTheEvaluator` (62, in a merge without its faults), `TestASquareIsPolarizations` (227) and `TestPrintingIsATreeOfDivisions` (469), each the
  differential step's own case, and `TestALengthIsNotReadAfterItsTable` (573), the book's own run. In part: 1, 23, 56, 64, 106, 133, 297, 424, 467, 479. The table of waste shows each by file and line.

If all of it were done, a merge that touches none of the own files would have about 3,900 of these 13,292 s left.

**What was deleted** (hamza, the same day: yes). 573, 479 and 420, and 467 but for five programs, about 22 s together, what they alone asked put elsewhere:
- 573 plants no fault, and the book step runs the same program and compares the same line (docs/book/28-words.md:94).
- 479 and 467 are the `ir` step's (cmd/check/ir.go:97-102, 274) but for five programs the sweep does not compile and one question, that no value of Go or Java is left without a type: the step asks that now (`leftUntyped`), of 770 programs where 479 asked 14; 467 keeps the five; 479 is gone.
- 420 planted nothing any more; what it computed is in a case of the differential step (`map-len-order.oro`). (392 was the fourth; its fault is planted again.)

**Tests that promised what they did not do**, as the survey found them; each is mended or says what is true now:
- 531 ends in an empty block where its fault was: nothing shows that it can fail. 360 the same.
- 179, 225, 392, 420, 424, 472, 473, 478 and 584 name a planted fault in their comment and plant none. The faults named by 179, 478 and 584 (`PlantKeptCallSink`, `PlantInvariantUnchecked`, `PlantMapNotEmpty`, `PlantNoMapTemplate`) exist only in those comments.
- 488 compares nothing unless its faults are due: in an ordinary merge its 7 s ask nothing.
- 43 chooses what it asks by the process's number, so its answer is not a function of its key.
- 269 and its like: a helper asks `planted.Due` for its own file, so a change of the test's file plants nothing.

## What was read and what is guessed

- **Read**: every test's source, its comment and its helpers; its log in the run (what it built, whether its faults were planted). What is called a repeat was compared with the other place, file by file.
- **The times** are of one full run, that of `wt-lib-exact`, which ended at 04:55 on 2026-12-28, of a commit before c6e6d68f9, which is from 08:04. It was a merge's run, not a night's: random tests drew a quarter, and faults
  were planted only where a file of the branch declares or tests them. Up to six tests share a process, so the seconds contain waiting; several `emit` tests wait for one load and each counts it.
- **The run failed**, in 10 tests. Two are in this table. `TestEachRowHoldsAtItsCorners` (44) asked too much: it wanted a fault where `x mod y` makes a value nobody reads, each answer being right
  ([choice](choice-2026-12-28.md), mended at 05:13), so it found no wrong answer, and it passes now. `TestAValueOfTheWrongSetIsRefused` (90) is the other. The other eight took from 0.1 to 5.5 s.
- **Guessed**: how a test's time divides between its parts, and so the shares of the kinds; every saving. Those marked *guess* are weaker still. No test was run for the survey; what was run for the work after it is said there.
- **Not read**: the other 2,509 entries, 3,411 s, the longest of them about 5.5 s.

## What was done

The same day, in test files alone, on this branch. No test was deleted, none was merged with another, and the two tests that run the examples are as they were.

**1. 96 tests ask whether their faults are due.** Each asks first what it asks without a fault, then `if !planted.Due(t) { return }`, or `continue` in a table's loop. A merge plants the faults of the test files it changes, and of those that name a
fault of a `.go` file it changes; the night plants all. **A fault that is a line changed in a copy of a library is asked for only by its test's own file or at night**, for a change of the `.oro` file is not looked at. The census's `ungatedMost` is 370,
from 422: the rest of the 96 had one gate already and other faults outside it. 10 tests said `t.Parallel()` and set a variable: they say `planted.Beside(t)` now. **`TestASpelledRealizationIsCaught` (230) is nothing but a fault**, and in a
merge that does not ask for it says it passed having asked nothing; the project already has such tests, 18, 52, 135 and 155 among them.

**2. Tests that promised what they did not do.**

| # | now |
|---|---|
| 392, 424, 584 | plant a fault of today's compiler, and fail with it: `ir.PlantSignFault`, `ir.PlantInvariantUnassumed`, `ir.PlantInsertUnbounded` |
| 360, 420, 472, 531 | plant nothing, and the comment says so and why. 360 was given `ir.PlantNeverIsTop` and passed with it: that fault is seen elsewhere, by `TestALoopWhoseExitsAreInfeasibleNeverYields` |
| 179, 225, 473, 478, 551 | the comment named faults of the old compiler, which are gone; it no longer does. 179 passes with `ir.PlantTaintThroughAWord` on |
| 488 | a chain's memo is compared in every run, on the program of Catalan's numbers |
| 43 | chooses by `planted.Seed`, not by the process's number |
| 269 and its like | four helpers, `relateHolds`, `seen`, `planting` and `askedHost`, ask for the file of the test that calls them |

**Three things found on the way**, each by a fault that was planted and not seen:

- 392's program was of constants, so its sums were folded and no sum of the group's was made: the fault it had once named could not have been seen by it. Its operands are the run's now.
- 41, `TestANumberIsReadAsItWasWritten`, saw two of its seven faults only by the luck of its draw: a text ending in its point and one beginning with it. An edit of its file changed the draw, and they were unseen. `12.`, `.5` and `-.5` are asked in every
  run now.
- 14, `TestAResidueIsNoValueToRelate`: the one term that was wrong answers right alone, with the fault on; it is wrong only among the others. So its draw is **not** cut, against what the table proposed.

**3. Searches.** 7, 11, 25, 30, 113, 127 and 574 draw a quarter in a merge and the whole at night; the fixed cases of 25, 114, 118 and 574, kept for a fault, run where it is due. Each named fault was then planted with the quarter alone, and seen; 7 is whole wherever its fault is due, and 127 plants none:

| # | test | asked by day | s, faults not due | s, due |
|---|---|---|---|---|
| 7 | `TestATreesEffectIsNoLessThanItsCodes` | a quarter of the corpus; the whole where its faults are due | 69 | 208 |
| 11 | `TestWhatIsAskedIsAnswered` | 7 of 30 programs | 25 | 34 |
| 25 | `TestRandomProgramsAnswer` | 4 of 16 fresh, 2 of 10 fixed | 33 | 61 |
| 30 | `TestATermOfTheRingIsItsValue` | 6 of 25 terms | 34 | 35 |
| 113 | `TestATablesGrowthHoldsOfEveryRun` | 15 of 60 | 3 | 3 |
| 114 | `TestALoopsIntegersGoRound` | its 20 fixed where due | 4 | 30 |
| 118 | `TestRandomResiduesAnswer` | its 5 fixed where due | 3 | 20 |
| 127 | `TestRandomTermsAnswerOnGoAndWindows` | 2 of 8 fixed, no fault is planted | 6 | 7 |
| 574 | `TestRandomBitTermsAnswer` | 6 of 24 fresh, 5 fixed for the fault | 1 | 2 |

**4. When each test is to be asked** is [gauntlet/check/when.txt](../check/when.txt), 274 rows, 43 of them at night, for the full check to say what a short one would have run. They are 7,600 of the run's 17,000 s, the most it could leave out. Every path and every test in it is there, by a program and then by `TestEveryRowOfWhenNamesWhatIsThere`, which is given ten false rows and refuses each. Of the 274, the table had named something that is no path in 8; and 82 were given files the table
had not, for this reason: **a library's own file emits nothing**, a stub of 63 bytes on Go, since what it defines is static, and so does a host module's. A change of the compiler would never have asked for its test. Such a row names the programs of `examples/`
that use the library, and a row about a refusal names the prover. 15 tests the table called *own files* or *night* are left out, and so stay in every merge: 9 that no program of the corpus stands for, 2 whose files are not known, 1 a guess, 2 that any pass
can turn red (467, 479), and `TestNoFalseClaimIsProven`. The two that failed in the run were in every merge already.

**What a row does not promise**: a library's test may use a function no example uses, and a change of the compiler that touches only that is seen at night.

### Paid and bought

- **Tests**: the 115 test functions changed were each run plain and with every fault due, and pass, after two that did not were mended (360, 392); so were 50 whose helper or comment alone changed, and the nine above by the quarter. The faults of all of them were seen. None was left out. `cmd/check` itself was not run, so the whole of it is owed to the merge. The builds of the test programs went on beside a test now and then, against the rule of one process at a time.
- **Time**: measured on a machine with a full check and two others running, so no saving is claimed from it: the 115 took 2,478 s plain and 1,799 s after it with every fault planted, the load being larger than the difference. One after the other, in the
  same minutes, 22 of the 96 took 104 s with their faults not due and 155 s with them. The estimate stays the table's, a guess: about 980 s of the 17,000.
- **At night** the ten tests that say `planted.Beside` run alone where they ran beside others: not measured, owed.
- **Lines**: 1,001 added and 484 taken away of test code, 94 of them the new test; none of the compiler or the language. No emitted text, proof count, refusal, code size or compile time changed.
- **Less general**: a merge no longer plants 96 tests' faults, so a test that has lost its power to fail is found the next night and not at the merge, unless its file or its fault's file changed.
- **Not built**: the small programs merged into one; the examples' own text given to the two tests that run them; `.oro` files in what makes a fault due.

## The table

The tests in the order of their time; the number is the place in that order, and the lists above and below use it. **s** is seconds in the run of 2026-12-28. **When** is my proposal: *merge*, in each merge the change can affect;
*own files*, only where the files in the last column, or the code of the program it runs, change; *night*. `*` after the kinds: its faults were not planted in this run, so their time is not in it.

| # | s | test | kind | what it asks | a change here can turn it red | when | its own files |
|---|---|---|---|---|---|---|---|
| 1 | 418 | `TestARadixSortIsProven` cmd/gen | A80 G20 | a radix sort is proven: the program, a second form of it, and three changed ones refused for their reason | ir/prove.go, ir/invariant.go, ir/relations.go, eval/ | merge | ir/prove.go, ir/invariant.go, examples/logic/cards.oro |
| 2 | 385 | `TestTheLibrarysExamplesAnswerAlike` cmd/build | A100 | 14 examples of the library are compiled, built and run on go, js and windows, one answer | lib/next/, the compiler's whole path, targets/ | merge | lib/next/, examples/ (the 14 programs that use it) |
| 3 | 360 | `TestPrologAnswersWhatItsRulesDo` cmd/build | D35 C65 | one random set of rules, 24 questions, against a Prolog written in Go, on 3 targets; six changed copies of the library must answer wrong | lib/next/prolog.oro | own files | lib/next/prolog.oro |
| 4 | 277 | `TestTheExamplesAnswerAlike` cmd/build | A98 C2 | 48 examples that only print are built and run on go, js and windows, one answer; one wrong printer must be seen | the compiler's whole path, targets/ | merge | eval/, ir/, the printers |
| 5 | 260 | `TestABrokenContainerIsRefused` cmd/build | B60 A40 | a container whose body breaks what it says is refused, six changed modules; each whole module is accepted | lib/next/heap.oro, ring.oro, fenwick.oro, union.oro | own files | the same four files |
| 6 | 251 | `TestTheLoadMemoChangesNoEmission` cmd/gen | E60 C40 | a compile that shares its loaded target emits what one with its own does; a twentieth of the outcomes | emit/loadmemo.go, emit/version.go, any write to a target | night | emit/loadmemo.go, emit/version.go |
| 7 | 192 | `TestATreesEffectIsNoLessThanItsCodes` eval | E100 * | the effect read off the tree is no less than the one read off the code, for each definition of examples/ on Go | eval/purity.go, ir/effect.go | night | eval/purity.go, ir/effect.go |
| 8 | 186 | `TestTheContainersAreWhatTheyAreSaidToBe` cmd/build | D75 C25 | one random program of all containers against Go's own, 3 targets; a wrong version must be seen | lib/next/ containers, compiler | own files | lib/next/heap.oro, ring.oro, fenwick.oro, union.oro |
| 9 | 162 | `TestASortOwesAnOrderOfItsElements` cmd/gen | A40 B45 C15 | a sort is accepted of an order and refused of what is none, elements of several kinds | eval/element.go, ir/prove.go, lib/sort.oro, lib/order.oro | merge | eval/element.go, lib/sort.oro, lib/order.oro |
| 10 | 159 | `TestADefinitionCalledOnceStandsAlone` cmd/gen | A95 B5 * | a definition called once is staged alone and the program answers the same; what does not stand is opened | eval/shared.go, eval/bodies.go, ir/ | merge | eval/shared.go |
| 11 | 156 | `TestWhatIsAskedIsAnswered` cmd/build | D100 * | 30 random functions of integers, asked at their corners on js, go, windows and java | ir/big.go, ir/pairs.go, ir/expanddouble.go, ir/fuse.go, the four printers | night | ir/expanddouble.go, ir/pairs.go |
| 12 | 143 | `TestTheSieveOfTruthValuesIsProven` cmd/gen | A33 B50 C17 | a sieve of truth values is proven, two mistakes in it are refused | ir/prove.go, ir/invariant.go | merge | ir/prove.go, ir/invariant.go |
| 13 | 136 | `TestAHeldTableIsGivenBackAfterItsHolder` cmd/build | A20 C80 | a table lent to Windows is given back after the handle that holds it; four faults | ir/modes.go, ir/taken.go, ir/release.go, targets/win32/wave.oro | own files | ir/taken.go, targets/win32/wave.oro |
| 14 | 132 | `TestAResidueIsNoValueToRelate` cmd/build | A100 * | one fixed seed's 25 terms on go and windows, the seed that once found a wrong answer | ir/relate.go | own files | ir/relate.go |
| 15 | 128 | `TestARunThatCostsTooMuchIsCode` cmd/build | A30 C70 | a loop staging runs costs no more than its budget, and a longer one is left as code, on 2 targets | eval/loop.go, eval/rule.go | own files | eval/loop.go, eval/rule.go |
| 16 | 128 | `TestCompilesBesideEachOther` cmd/build | E100 | nine compiles beside each other give what each gives alone, twice; the race detector at night | emit/alias.go, any package variable a compile writes | merge | emit/alias.go, emit/host.go, emit/loadmemo.go, ir/progfunc.go, ir/registry.go |
| 17 | 118 | `TestHowAKindEndsIsItsModules` cmd/gen | B90 A10 * | a module says how its kind's values end, and says it whole: 18 modules, nearly all refused | emit/implicit.go | own files | emit/implicit.go |
| 18 | 108 | `TestAKeyedHeapThatBrokeItsWordIsRefused` cmd/build | C100 | six changed copies of the keyed heap must each be refused by the proof | lib/next/keyed.oro, heap.oro | own files | lib/next/keyed.oro, heap.oro |
| 19 | 101 | `TestTheStatisticsAreExact` cmd/build | D60 B40 | mean, variance and the rest against exact rationals on 60 random tables, 3 targets; three changed copies refused | lib/next/stat.oro | own files | lib/next/stat.oro |
| 20 | 99 | `TestAFactIsSoWhereTheRungReadsIt` ir | D92 C8 | each fact is asked of runs, where the rung above the word reads it; 24 programs, a merge draws 6, 3 targets | ir/decidedguards.go, ir/interval.go, ir/limbs.go | night | ir/decidedguards.go, ir/interval.go |
| 21 | 95 | `TestWhatALibrarysFitTakesIsSo` ir | D100 | what the library of integers of any size takes as known is so in 60 runs a step; a merge draws a third | ir/fit.go, targets/llvm/nat.oro | night | targets/llvm/nat.oro, ir/fit.go |
| 22 | 94 | `TestWhatAMessageHoldsIsGivenBack` cmd/build | A100 * | 33 windows programs, each leaves no storage behind when what a message holds dies | ir/release.go, ir/contract.go, ir/share.go, ir/modes.go | merge | ir/release.go, ir/share.go |
| 23 | 93 | `TestTheSieveIsProven` cmd/gen | B80 G20 | the sieve of Eratosthenes changed in four places is refused, each for its reason | ir/prove.go, ir/invariant.go | merge | ir/invariant.go |
| 24 | 84 | `TestEachFaultFailsItsWitness` cmd/build | C100 | 21 planted faults are each switched on from outside, and the named test must fail | the witnesses' own packages | night | the 21 tests it runs |
| 25 | 81 | `TestRandomProgramsAnswer` cmd/gen | D95 C5 | random programs answer on Go as their meaning says: 12 fixed seeds and 16 new | eval/, ir/, ir/golang | night | eval/, ir/ |
| 26 | 81 | `TestAKeyThatChangesIsFollowed` cmd/build | D85 C15 | a random history of a keyed heap, 600 steps, against one by hand, 3 targets; four wrong copies on Go | lib/next/keyed.oro, heap.oro | own files | lib/next/keyed.oro, heap.oro |
| 27 | 80 | `TestACarriedBodyIsTheOneEvaluated` ir | E100 * | a body carried from another compile is the one evaluated; a third of examples/ in a merge | ir/carried.go, eval/ | night | ir/carried.go |
| 28 | 80 | `TestASheetIsItsPieces` cmd/build | D40 C60 | 500 random sheets cut and read back, 3 targets; five faults | lib/next/csv.oro | own files | lib/next/csv.oro |
| 30 | 73 | `TestATermOfTheRingIsItsValue` cmd/build | D100 * | 25 random terms of the ring ℤ/2ⁿ on go and windows | ir/demand.go, ir/fuse.go | night | ir/demand.go, ir/fuse.go |
| 31 | 72 | `TestAnOpenClaimIsRun` cmd/build | A35 B45 C20 | under -checked a claim over finitely many integers that is not proven is run where it stands: true goes on, false stops; one false or infinite is refused | eval/runclaim.go | merge | eval/runclaim.go |
| 32 | 71 | `TestTheTheoriesAreCheckedOnceOnTheirTargets` eval | A100 * | the libraries of integers are accepted by the decision, at four widths and on both windows triples | targets/llvm/nat.oro, emit/biglimb.go, ir/ | merge | targets/llvm/nat.oro, emit/biglimb.go |
| 33 | 71 | `TestTheEvaluatorsRelevanceIsUsages` eval | E33 C67 | a parameter's use on every path is the same by the reader and by the evaluator, 622 programs | core/usage.go, eval/ | own files | core/usage.go |
| 34 | 70 | `TestAFolderIsListedAsItIs` cmd/build | A60 F40 | 6 random trees listed and measured as Go does | lib/next/files.oro, examples/files/ | own files | lib/next/files.oro, examples/files/ls.oro, du.oro |
| 35 | 70 | `TestAFileIsReadAsItWasWrittenAndAFailureIsNamed` cmd/build | D100 * | random files read whole, by lines and by pieces, and each failure named, both hosts that have files | lib/next/files.oro | own files | lib/next/files.oro |
| 36 | 68 | `TestAFormulaIsWhatItSays` cmd/build | A100 | a formula in the notation is the arithmetic it says, 3 targets | lib/next/units.oro, formula.oro | own files | lib/next/units.oro, formula.oro |
| 37 | 67 | `TestTheMeetIsAntitone` cmd/oro | A100 | the common word of more targets is no wider, along a chain of four sets of targets, blas last | cmd/oro/check.go, a word declared in targets/ | own files | targets/*/ (repr word), cmd/oro/check.go |
| 38 | 66 | `TestASheetOfAFileIsItsParts` cmd/build | A60 D40 | a column of a sheet read from a file, sheets longer than a buffer among them | lib/next/csv.oro, examples/files/column.oro | own files | the same two |
| 40 | 65 | `TestOneRecordIsTakenByFiveModules` cmd/build | D100 * | one record of a monoid is taken by five modules, against Go, 3 targets | lib/next/algebra.oro | own files | lib/next/algebra.oro |
| 41 | 63 | `TestANumberIsReadAsItWasWritten` cmd/build | D60 C40 | random numerals written and read back, 3 targets; two wrong copies | lib/int.oro, lib/num.oro | own files | lib/int.oro, lib/num.oro |
| 42 | 62 | `TestWhatIsGivenUpHoldsNoMore` cmd/gen | A33 B33 C33 | what a call is given up no longer holds what it held | eval/eval.go (`during`) | merge | eval/eval.go |
| 43 | 60 | `TestNamesByModuleIsNamesUnder` emit | E100 | the names of one module read alone are those of the walk of all | emit/companion.go (namesByModule) | own files | emit/companion.go |
| 44 | 60 | `TestEachRowHoldsAtItsCorners` cmd/gen | A100 | 1,538 to 3,945 small functions a host, each at the corners of its sets, about 950,000 answers on four hosts | ir/interval.go, ir/words.go, the four printers | merge | ir/, the four printers |
| 45 | 59 | `TestEveryGeneratorIsClosedByItsTriplesRuntime` cmd/build | F100 | what each code generator may ask of the runtime is there: clang on every generator, three triples | targets/llvm/, targets/win32/, ir/llvm/ | own files | targets/llvm/, targets/win32/, ir/llvm/ |
| 46 | 58 | `TestAListIsReversedInPlace` cmd/gen | A15 B15 C70 | a linked list reversed in place is proven; what the prover must do for it, taken away, is seen | ir/content.go, ir/prove.go | merge | ir/content.go |
| 47 | 55 | `TestPrologAndRulesAgree` cmd/build | D100 * | two libraries answer one question of random facts alike | lib/next/prolog.oro, lib/next/rules.oro | own files | the same two |
| 49 | 52 | `TestATableOfTextsReadsBackAsItWasWritten` cmd/build | D60 C40 | random tables of texts written and read back, 3 targets; two faults | lib/next/csv.oro | own files | lib/next/csv.oro |
| 50 | 51 | `TestAMessageHoldsANumberPastTheWord` cmd/build | A100 | a message carries an integer past the word, 3 targets | ir/sentwords.go, ir/share.go, ir/big.go | merge | ir/sentwords.go |
| 51 | 51 | `TestAReaderByPiecesIsHeldToItsWord` cmd/build | A30 B70 | a reader by pieces is held to what its header says: seven wrong uses refused | lib/next/csv.oro, eval/claim.go | own files | lib/next/csv.oro |
| 52 | 51 | `TestARowFindsTheWrongAnswers` cmd/gen | C100 | eleven wrong answers of the past, planted again, are each found by a row of test 44 | ir/, the four printers | night | the plants it names, in ir/, ir/llvm, ir/java, ir/golang |
| 53 | 50 | `TestASortsProofReadsItsElements` cmd/gen | C100 | a sort's proof fails when a table's elements are not said to be in it | eval/logic.go | night | eval/logic.go |
| 54 | 50 | `TestAClaimMayCallWhatLoops` cmd/gen | A45 B35 C20 | a claim may call a function that loops, and what it says is used | eval/element.go, eval/fnlogic.go, ir/prove.go | merge | eval/element.go |
| 55 | 50 | `TestAPageOfTheWebIsOneOnEveryHost` cmd/build | A60 F40 * | one page asked of a server of the test's own, one answer on 3 hosts | lib/next/web/ | own files | lib/next/web/ |
| 56 | 49 | `TestASymbolTheCodeGeneratorNeedsIsADLLs` cmd/build | A65 C20 G15 | a symbol the code generator asks for on its own is linked, 11 programs | emit/importlib.go, ir/llvm/ | own files | emit/importlib.go |
| 57 | 49 | `TestWhatAProofTakesAsKnownIsSo` ir | D100 | what a proof takes as known is so in 60 runs; a merge draws a third | ir/known/, ir/prove.go | night | ir/known/ |
| 58 | 48 | `TestTheLibraryIsDecidedOnEveryTargetItServes` ir | A92 C8 | each step of integers of any size is accepted on each target it serves; a merge draws a third | targets/llvm/nat.oro, ir/ | merge | targets/llvm/nat.oro, ir/pipeline.go |
| 59 | 48 | `TestPicturesAreNamedByTheirTime` cmd/build | A100 | pictures are renamed by the time inside them, 2 builds | examples/files/photos.oro | own files | examples/files/photos.oro |
| 60 | 48 | `TestTheProgramsOfProcesses` cmd/build | A100 * | six programs of processes answer the same on four targets, windows32 among them | eval/ and ir/ (processes), lib/supervise.oro | merge | examples/processes/, lib/supervise.oro |
| 61 | 48 | `TestTheBodyMemoChangesNoFact` ir | E100 * | the kept facts of a body change no fact; a third of the programs in a merge | ir/bodymemo.go | night | ir/bodymemo.go |
| 62 | 47 | `TestKNStarsInstancesByTheEvaluator` eval | G100 * | 25 steps of integers of any size are accepted on windows | targets/llvm/nat.oro, eval/theory.go, ir/reuse.go | night | targets/llvm/nat.oro |
| 63 | 46 | `TestAnImportLibraryIsAFunctionOfTheProgram` emit | A85 B15 | the library a program is linked with is made of its own declarations | emit/importlib.go | own files | emit/importlib.go |
| 64 | 45 | `TestTheRealizationsByTheEvaluator` cmd/gen | A20 G25 C55 | each target's realization of the language's operations is staged and accepted | eval/entry.go, ir/realize.go, ir/assumed.go, ir/strpred.go | own files | ir/realize.go, ir/strpred.go |
| 65 | 44 | `TestATokenVariantIsItsResultsStorage` ir | A80 B20 | a step has a form that makes its result in what it was given exactly where every path of it makes one | targets/llvm/nat.oro, ir/inorder.go (guess) | own files | targets/llvm/nat.oro |
| 66 | 43 | `TestAWalkComesToAPlaceByTheFewestSteps` cmd/build | D100 * | shortest walks on random graphs against Go, 3 targets | lib/next/reach.oro | own files | lib/next/reach.oro |
| 67 | 43 | `TestARecordIsAResultBesideOthers` cmd/build | A92 B8 | a record is a result beside others: 12 programs on four targets | eval/structs.go, the four printers | merge | eval/, the four printers |
| 68 | 43 | `TestAProductIsAMapsValue` cmd/build | A80 C20 | a product is a map's value, 2 programs on 5 targets | ir/maps.go, ir/typing.go | merge | ir/maps.go |
| 69 | 41 | `TestARationalOfAnySize` cmd/build | A60 C40 | rationals of any size, 3 targets; two wrong copies in every merge | lib/next/ratio.oro, ir/numbers.go, ir/outline.go, ir/verify.go | own files | lib/next/ratio.oro, ir/numbers.go |
| 70 | 41 | `TestPegIsTheCombinatorsGrammar` cmd/build | A45 B20 C35 | a grammar written as text is the combinators', faults of the library | lib/grammar.oro, lib/next/, eval/eval.go | own files | lib/grammar.oro, examples/json/peg.oro |
| 71 | 40 | `TestWhatALibraryNowSaysIsProven` cmd/build | A35 B25 C40 | what two modules now promise is proven, and used by a caller | lib/next/calendar.oro, lib/next/random.oro | own files | the same two |
| 72 | 40 | `TestAChangeThatKeepsTheMeaningKeepsTheVerdict` cmd/gen | D100 | a program rewritten by a law that keeps its meaning keeps its verdict: 8 a law, a merge draws 2 | ir/interval.go, ir/prove.go, eval/ | night | ir/, eval/ |
| 73 | 39 | `TestASortsProofSearchesDeep` cmd/gen | C100 | a sort's proof fails when the search is cut short | presburger/ | night | presburger/ |
| 74 | 39 | `TestCheckedStopsOnEveryTarget` cmd/build | A92 C8 | an operation left open stops the program under -checked, on four targets | ir/decide.go, ir/big.go, the four printers | merge | ir/decide.go, the four printers |
| 76 | 38 | `TestACsvFileIsReadAsGoReadsIt` cmd/build | F70 D30 | 20 random sheets read as Go's encoding/csv reads them | lib/next/csv.oro | own files | lib/next/csv.oro |
| 78 | 37 | `TestApiSaysWhatAPackageExports` cmd/build | F100 | a program lists a package's exported names as go/types does | targets/go/go/types.oro, examples/gosrc/api.oro | own files | the same two |
| 79 | 37 | `TestAFractionIsMathBigs` cmd/build | D50 F50 * | 40 random fractions are math/big's, 3 targets | lib/next/ratio.oro | own files | lib/next/ratio.oro |
| 80 | 37 | `TestNoFalseClaimIsProven` cmd/gen | D100 | random claims that are false are refused: 150, a merge draws a quarter | ir/prove.go, ir/invariant.go, presburger/ | night | ir/, presburger/ |
| 81 | 36 | `TestAStructsLayoutIsTheCCompilers` emit | F80 C20 | the offsets of every declared struct are the C compiler's | targets/win32/, emit/layout.go | own files | targets/win32/, emit/layout.go |
| 82 | 36 | `TestATableOfTextsInAMessageIsGivenBack` cmd/build | A100 * | a table of texts in a message is given back, on windows and windows32 | ir/share.go, ir/sentwords.go, ir/release.go | merge | ir/share.go, ir/sentwords.go |
| 83 | 36 | `TestKNStarIsInTheTriplesDigit` cmd/build | A60 C40 | integers of any size on a 32-bit machine are in its own digit | targets/llvm/nat.oro, emit/biglimb.go, ir/llvm/llvm.go | own files | targets/llvm/nat.oro, emit/biglimb.go |
| 84 | 35 | `TestRulesSayNoMoreThanFollows` cmd/build | D100 * | random facts and rules: nothing is said that does not follow | lib/next/rules.oro | own files | lib/next/rules.oro |
| 85 | 34 | `TestAFolderIsCopied` cmd/build | A100 | a folder is copied, on both hosts that have files | lib/next/files.oro | own files | lib/next/files.oro |
| 86 | 34 | `TestALibrarysFactsAreOfItsSets` ir | A100 | the facts of a library function are of its sets alone | ir/fit.go | own files | ir/fit.go |
| 87 | 34 | `TestAQuantifierOverAConjunctionIsItsParts` ir | A50 C50 | a ∀ over a conjunction is its parts | ir/prove.go | own files | ir/prove.go |
| 88 | 34 | `TestAMessageAPacketAndAnEngineAreGivenUp` cmd/build | B100 | a message, a packet and an engine never given up are refused: 11 changed programs | targets/win32/, ir/taken.go | own files | targets/win32/wincrypt.oro, examples/win/ |
| 89 | 33 | `TestTablesInOrder` cmd/build | D55 C45 | sorted tables against Go, 3 targets; two wrong copies | lib/next/ordered.oro, fold.oro | own files | the same two |
| 90 | 33 | `TestAValueOfTheWrongSetIsRefused` cmd/gen | B70 A20 C10 | a value of the wrong set at each place of the language is refused; places × values, a merge draws a part | eval/claim.go, eval/onekind.go, eval/sumclaim.go | merge | eval/claim.go, eval/onekind.go, eval/sumclaim.go |
| 91 | 32 | `TestAContainerAsksWhatItNeeds` cmd/build | B100 | a container used without what it asks for is refused, nine programs | lib/next/ containers | own files | lib/next/heap.oro, ring.oro, fenwick.oro, union.oro |
| 92 | 32 | `TestAMessageHoldsATableOfNumbersPastTheWord` cmd/build | A100 * | a message carries a table of integers past the word | ir/big.go, ir/limbs.go, ir/modes.go, ir/ownnum.go | merge | ir/ownnum.go |
| 93 | 32 | `TestTextsInUnitsInPiecesAndInColumns` cmd/build | D30 C70 | random texts in UTF-16 units, in pieces and in columns; seven wrong copies | lib/next/utf16.oro, split.oro, format.oro | own files | the same three |
| 94 | 32 | `TestACFunctionTakesAFloat` cmd/build | A40 B30 C30 | a C function that takes a float is called with one, against a library built by clang | emit/hostdouble.go, ir/llvm/ | own files | emit/hostdouble.go |
| 95 | 31 | `TestRulesSayAllThatFollows` cmd/build | D100 * | random facts and rules: all that follows is said | lib/next/rules.oro | own files | lib/next/rules.oro |
| 96 | 31 | `TestAFactIsKeptOnce` ir | E100 * | a fact kept for a body is kept once | ir/bodymemo.go | own files | ir/bodymemo.go |
| 97 | 31 | `TestAFolderIsRemovedAndNothingBesideIt` cmd/build | A100 | a folder is removed and nothing beside it | lib/next/files.oro | own files | lib/next/files.oro |
| 98 | 30 | `TestATableHandedOnIsReadAtOneWidth` cmd/build | A35 C65 | a table given to a function is read at the width it was written | ir/final.go, ir/verify.go | merge | ir/final.go |
| 99 | 30 | `TestADoubleOfAnIntegerOnJavaScript` cmd/build | A85 B10 C5 | the double of an integer, on JavaScript beside four others: six programs | emit/pastword.go, ir/js/ | merge | emit/pastword.go, ir/js/ |
| 100 | 30 | `TestTheCalendarIsGos` cmd/build | F100 * | 3,067,671 days, each Go's date | lib/next/calendar.oro | own files | lib/next/calendar.oro |
| 101 | 30 | `TestTheServerIsAskedForWhatTheAddressSays` cmd/build | D100 * | 260 random addresses are taken apart as Go does, 3 targets | lib/next/web/ | own files | lib/next/web/ |
| 102 | 29 | `TestACallThroughAnAddressSaysWhatItReads` cmd/gen | B100 | a call through an address says what it reads, or is refused | emit/address.go, targets/win32/ | own files | emit/address.go |
| 103 | 29 | `TestLastFactsAreTheFacts` ir | E100 * | the facts kept from the last round are those found again; a third of the programs in a merge | ir/lastfacts.go | night | ir/lastfacts.go |
| 104 | 28 | `TestTheLimbRungKeepsEveryAnswer` ir | D100 | random programs past the word answer as integers do, by the interpreter: 42, a merge draws 10 | ir/limbs.go, ir/big.go | night | ir/limbs.go |
| 105 | 28 | `TestWhatACStructOwns` cmd/gen | B70 A30 * | a C struct that owns what its fields hold: 20 programs, most refused | eval/structs.go, emit/parts.go | merge | eval/structs.go, emit/parts.go |
| 106 | 28 | `TestEveryCorpusFileReadsInJ` core | A40 G60 | every .oro file is read and spelled again | core/jparse.go, core/jlex.go | own files | core/jparse.go |
| 107 | 28 | `TestTheLawsOfWhatCannotBeAskedAreTried` cmd/build | D100 * | the laws of a record that cannot be proven are tried on random values | lib/next/algebra.oro | own files | lib/next/algebra.oro |
| 108 | 27 | `TestBytesAsATextAreGosLetters` cmd/build | F50 D50 * | bytes as letters are Go's hex and base64, 3 targets | lib/next/hex.oro, lib/base64.oro | own files | the same two |
| 109 | 27 | `TestTheBoxOffice` cmd/build | A100 | the box office, whose printers die at a ticket: calls, a server and a pool of workers, on four targets | examples/processes/tickets.oro, lib/next/, the compiler | merge | examples/processes/tickets.oro |
| 110 | 27 | `TestAShortcutIsMadeAndRead` cmd/build | F50 A50 | a Windows shortcut is made by the program and read by Windows, and back | examples/win/lnk.oro, targets/win32/ | own files | the same two |
| 112 | 27 | `TestAnUnsupportedLimbOperationIsRefusedByName` emit | A100 * | an operation the fixed limbs lack moves the program to integers of any size; kept on them, it is refused by name | ir/limbs.go, emit/biglimb.go | own files | ir/limbs.go, emit/biglimb.go |
| 113 | 27 | `TestATablesGrowthHoldsOfEveryRun` cmd/gen | D100 * | 60 random programs that grow a table stay inside what is said of its length | ir/trip.go, ir/interval.go | night | ir/trip.go |
| 114 | 26 | `TestALoopsIntegersGoRound` cmd/build | D100 * | random loops over integers of any size, 20 fixed and 40 new, a merge draws 10 of the new; 3 targets | ir/bigpool.go, ir/big.go, eval/ | night | ir/bigpool.go, ir/big.go |
| 115 | 26 | `TestAScalarIsHeldWhereItsRangeIs` ir/llvm | A50 C50 | a value is held in a register as wide as its range | ir/llvm/scalar.go | own files | ir/llvm/scalar.go |
| 116 | 26 | `TestTheBaseIsItsParameter` emit | A100 | the digit of integers of any size is the word of its machine | targets/llvm/nat.oro, emit/ | own files | targets/llvm/nat.oro |
| 117 | 26 | `TestAKeyedHeapAsksWhatItNeeds` cmd/build | A30 B70 | a keyed heap used without what it asks for is refused | lib/next/keyed.oro | own files | lib/next/keyed.oro |
| 118 | 25 | `TestRandomResiduesAnswer` cmd/build | D100 * | random programs modulo 2ⁿ, 5 fixed and 6 new, a merge draws 1 of the new | ir/bigconst.go, ir/ringdouble.go | night | ir/bigconst.go, ir/ringdouble.go |
| 119 | 25 | `TestABlockIsGivenBackOnce` cmd/build | A50 C50 | a block of memory is given back once, both windows triples | targets/win32/held.oro, ir/release.go | own files | targets/win32/held.oro |
| 120 | 25 | `TestATableIsRepresentedPositionByPosition` cmd/build | A60 C40 | a table of products has a width a position, five targets | ir/ztable.go, ir/bigreuse.go | merge | ir/ztable.go |
| 121 | 25 | `TestAResultInASetOfNumbersIsOwed` cmd/build | A45 B45 C10 | a result said to be in a set of numbers must be shown to be | eval/define.go, eval/numbers.go | merge | eval/define.go, eval/numbers.go |
| 122 | 25 | `TestTheFoldsLaws` cmd/build | D40 C60 | the laws of folds on random tables, 3 targets; four wrong copies | lib/next/fold.oro | own files | lib/next/fold.oro |
| 123 | 25 | `TestAMatrixIsItsRowsAndColumns` cmd/build | D100 * | random matrices against Go, 3 targets | lib/next/matrix.oro | own files | lib/next/matrix.oro |
| 124 | 25 | `TestALoopsIntegersOnWindows` cmd/build | D100 | random loops over integers of any size on windows: 16, a merge draws 4 | ir/llvm/, ir/pairs.go | night | ir/llvm/, ir/pairs.go |
| 125 | 24 | `TestEveryTargetDefinitionResolves` eval | A95 B5 | each definition of each target is resolved | targets/, emit/ | own files | targets/ |
| 126 | 24 | `TestAKindEndsItself` cmd/build | A20 C80 | a kind that says how it ends is ended at its last use; four faults | ir/implicit.go, ir/taken.go | own files | ir/implicit.go, ir/taken.go |
| 127 | 24 | `TestRandomTermsAnswerOnGoAndWindows` cmd/build | D100 | random terms on go and windows: 8 fixed and 72 new, a merge draws 18 | eval/, ir/, ir/llvm/ | night | ir/llvm/, eval/ |
| 128 | 24 | `TestATestIsKeyedOnTheTargetFilesItReaches` cmd/check | A60 C40 | a test's verdict is kept by the target files its programs can reach | cmd/check/testreads.go | own files | cmd/check/testreads.go |
| 129 | 23 | `TestAnOperationHoldsAtItsCorners` ir | A100 * | 61 operations at the corners of their sets, 3.6 million runs | ir/bitival.go, ir/relate.go, ir/interval.go | own files | ir/bitival.go, ir/interval.go |
| 130 | 23 | `TestAnObjectOfTheProgramsOwn` cmd/build | A100 | an object of the program's own is called by Go, 8 programs | targets/go/ (its interfaces), emit/object.go | merge | emit/object.go |
| 131 | 23 | `TestAVersionIsOneValueOfItsTargetWhichIsFreed` cmd/build | E70 C30 | a target's version names one value, and what hangs on it is freed | emit/version.go, ir/registry.go | own files | the same two |
| 132 | 23 | `TestALineSaidAnswersNothing` cmd/build | A65 B35 | a line said answers nothing: 18 programs on the targets | the four printers, eval/ | merge | the four printers |
| 133 | 23 | `TestTheBooksFindings100And101` cmd/build | A60 G40 | five programs the book's writing found broken | compiler | own files | examples/map/, examples/table/ |
| 134 | 22 | `TestTheSpecificationsBlocksAreJ` cmd/gen | A100 | each block in the specifications is read by the compiler | core/jparse.go, docs/spec/ | own files | docs/spec/ |
| 135 | 22 | `TestATableALoopCarriesLeavesTheWord` cmd/build | A70 C30 | a table a loop carries leaves the word where its sums do, five targets | ir/ztable.go, eval/loop.go | own files | ir/ztable.go |
| 136 | 22 | `TestPrintIntIsTotalOnTheIntegers` cmd/build | A100 | the least and the largest integers are printed, both windows triples | ir/big.go, lib/int.oro, ir/llvm/ | merge | ir/big.go, lib/int.oro |
| 137 | 22 | `TestWhoADirectoryHasIsWritten` cmd/build | A60 F15 C25 | what a directory server (of the test) says of its people is written as LDIF, long and binary values among them | examples/win/entries.oro, targets/win32/ | own files | the same two |
| 138 | 22 | `TestTheKeyHoldsWhatChangesAnInstance` ir | E100 | the key of the instances kept on disk changes with what changes them | ir/instcache.go | own files | ir/instcache.go |
| 139 | 22 | `TestAnAddressIsAskedOfFirst` cmd/build | B75 A25 | an address is asked for only where the program said it may be | lib/next/web/ | own files | lib/next/web/ |
| 140 | 21 | `TestTheTasksAreTasklists` cmd/build | F70 C30 | the processes a program lists are tasklist's | targets/win32/wtsapi32.oro | own files | targets/win32/wtsapi32.oro, examples/win/ |
| 141 | 21 | `TestContactsInABrowser` cmd/build | A100 | a page is used in Chrome | examples/page/contacts.oro, ir/js/ | own files | examples/page/contacts.oro, targets/browser/ |
| 142 | 21 | `TestRandomNumbersAreXoshirosAndAShuffleKnuths` cmd/build | D100 * | random numbers are xoshiro's and a shuffle Knuth's, 3 targets | lib/next/random.oro | own files | lib/next/random.oro |
| 143 | 21 | `TestTheSchedulerPlansAFile` cmd/build | A100 | a schedule is made from a file, in the browser too | examples/containers/sched.oro, schedule.oro | own files | examples/containers/sched.oro, schedule.oro |
| 144 | 21 | `TestWhatIsNotBuiltIsNot` cmd/gen | B100 | each program that shows something not built is still refused | gauntlet/notbuilt.txt, compiler | merge | gauntlet/notbuilt.txt |
| 145 | 20 | `TestANumberNamesAThing` cmd/build | A20 B65 C15 | a number that names a thing is no number to count with | emit/target.go, eval/kinds.go | merge | emit/target.go, eval/kinds.go |
| 146 | 20 | `TestAJoinOfReadsPutInATableIsCopied` cmd/build | A50 C50 | a choice of two texts put in a table is copied | ir/contract.go | merge | ir/contract.go |
| 147 | 20 | `TestEveryDeclarationsClaimIsAFormula` eval | A90 B10 | the claim of each declaration of windows32 is a formula | targets/, emit/ | own files | targets/ |
| 148 | 20 | `TestAClaimOfAWholeTableIsNotItsSegments` emit | A100 * | no claim of a call on a segment speaks of the whole buffer but by its length: every variant derived on three targets | emit/segment.go | own files | emit/segment.go |
| 149 | 20 | `TestEachHandleHasItsOwnEnd` cmd/gen | A45 B55 | each handle of Windows has the function that ends it: 19 programs, over half refused | targets/win32/, ir/taken.go | own files | targets/win32/ |
| 150 | 20 | `TestAHostsDoubleIsNoNumber` cmd/gen | B60 A40 * | a double of the host is no number of the language: 24 cases | eval/hostdouble.go | merge | eval/hostdouble.go |
| 151 | 20 | `TestTheVaultIsGosCryptography` cmd/build | F100 | seals and opens files as Go's crypto does, 6 lengths, both windows triples; an emitted text unchanged (emission step) is an answer unchanged | compiler (windows' path), examples/win/vault.oro, targets/win32/bcrypt.oro | own files | examples/win/vault.oro, targets/win32/bcrypt.oro |
| 152 | 20 | `TestTheBitOperationsAreSound` ir | A82 D18 | transfer functions of the bit operations against ℤ, every pair of about 130 intervals; D 4,000 draws from fixed seed 7, a merge draws all. No compile | ir/bitival.go, ir/interval.go, ir/endpoint.go | own files | ir/bitival.go, ir/interval.go |
| 154 | 19 | `TestTheStoreAnswersAsACompileFromNothing` cmd/gen | E100 * | a program compiled after its edit through the store answers as with none, 6 edits, each with the way back | ir/verdict.go, any fact a proof reads and the key does not (compiler) | merge | ir/verdict.go |
| 155 | 19 | `TestAHostSaysNoMore` cmd/gen | C78 A22 | the run against a host that promises no more than declared stops 6 planted faults and no right program; whole test is behind planted.Due | ir/hostrun.go | own files | ir/hostrun.go, cmd/gen/hostrun_test.go |
| 156 | 19 | `TestRandomTablesOwnTheirWords` cmd/build | D100 * | random programs of tables of texts answer on windows as on Go; 6 cases, a merge draws 2 (planted.Sample, two at least) | compiler, chiefly ir/release.go, ir/contract.go (windows) | night | ir/release.go, ir/contract.go |
| 157 | 18 | `TestTheContainerProgramsAnswerAlike` cmd/build | A100 | desk, rankings, network print a Python program's answers on go, browser, windows | compiler, examples/containers/*.oro, lib/next/{ring,fenwick,union,algebra}.oro, lib/sort.oro | own files | examples/containers/, lib/next/ |
| 158 | 18 | `TestWhatAHostWroteIsNoZero` cmd/build | A75 C25 | what Windows wrote into a buffer is not its zeros to the fit of a number, by two arguments | ir/fit.go, ir/prove.go, compiler (windows) | merge | ir/fit.go |
| 159 | 18 | `TestARegionLeavesWhatIsOutsideAsItWas` ir | A75 D25 * | evaluating a region leaves outside facts as they were: a third of the corpus's logic and differential cases (sampleOf, 30 s at most), and 25 random claims | ir/holds.go, compiler's proofs | night | ir/holds.go |
| 160 | 18 | `TestTheStepRunsWhatReadsTheEdit` cmd/check | E60 C40 | the check's own reuse: a test reruns when a target file it reads is edited, over a made module of three tests | cmd/check (testreads.go, the compiler step), Go's test log | own files | cmd/check/testreads.go, cmd/check/testimage.go |
| 161 | 18 | `TestTheHostsSystemPackagesDoWhatTheyAreSaidTo` cmd/build | A78 B22 | what Go's system packages' declarations promise is so: 8 programs run, 5 refused | targets/go/ (os, net, flag, log/slog, reflect, os/exec), compiler | own files | targets/go/ |
| 162 | 18 | `TestEveryTargetProvidesTheLanguageOperators` emit | A100 | each target has the ten arithmetic and comparison names, each stated or with a template. No compile | targets/{go,js,java,llvm,windows}/ (lang, realize files), emit/target.go | own files | emit/target.go, targets/ |
| 163 | 18 | `TestPagesSaysWhichAreThere` cmd/build | A100 | pages.oro tells which pages are there, in order, against a local server, on go and windows; on go asked at once | compiler, examples/net/pages.oro, lib/next/web/{go,windows}.oro, lib/next/web.oro | own files | examples/net/pages.oro, lib/next/web/ |
| 164 | 18 | `TestTargetCannotDeclareTheConditional` emit | A100 | `if` is the language's in every target, and no target declares booleans. No compile | targets/, emit/target.go | own files | emit/target.go, targets/ |
| 165 | 18 | `TestAKeyIsRemoved` cmd/build | A88 B12 * | `remove` from a map of words, products, texts and numerals answers as Go's own map, on go, browser, windows; 6 refusals | ir/maps.go, ir/mapcontent.go, compiler; targets/llvm | merge | ir/maps.go, ir/mapcontent.go |
| 166 | 18 | `TestTheRowIsTwoCarryChains` cmd/build | F100 * | products, signed rows and printing rows by the carry-chain kernel are math/big's, for a plain machine, one with ADX, and this one | ir/llvm/row.go, compiler (windows) | own files | ir/llvm/row.go |
| 167 | 18 | `TestABodyAnswersNoDigits` eval | A33 C67 | a body that would answer a count in digits is opened, in vouched.oro; two faults | eval/bodies.go, examples/win/vouched.oro | own files | eval/bodies.go |
| 168 | 18 | `TestEveryFaultOfATextIsTold` cmd/build | D100 * | every spoiled line of a random settings file is told once, at its line; 199 files in one built program, whole in a merge (nearly free) | lib/grammar.oro, compiler | own files | lib/grammar.oro, cmd/build/testdata/grammar_faults.oro |
| 169 | 18 | `TestAMapValueIntoAVarIsACopy` cmd/build | A85 C15 | a map value into a `var` is a copy: 4 programs on go, windows, js, java, and the book's | eval/eval.go, ir/maps.go, compiler | merge | eval/eval.go, ir/maps.go |
| 170 | 18 | `TestEachFaultChangesItsCorpusWitness` cmd/build | C100 | each of 18 faults changes the emitted text of a corpus program | each fault's own file; cmd/build/plantwitness_test.go | night | cmd/build/plantwitness_test.go |
| 171 | 18 | `TestACallbackOverATable` cmd/build | A75 C25 | a callback over a table is bounded by its length: a histogram on js, java, go, counts with no guard | ir/interval.go, ir/trip.go, emit/lend.go, compiler | merge | ir/interval.go |
| 172 | 18 | `TestAConsoleAChainAndAnEventsFileAreGivenUp` cmd/build | B100 | 8 changed copies of recorded, vouched, roots, traced that lose or repeat an end are refused, by name; the rule itself is asked by TestWhatIsGivenWhereACallSucceeded | ir/taken.go, targets/win32/{wincrypt,consoleapi,handleapi}.oro | own files | targets/win32/wincrypt.oro, targets/win32/consoleapi.oro, ir/taken.go |
| 173 | 17 | `TestANumeralInABase` cmd/build | A85 B7 C8 | a numeral in base 60 is its value on five targets; a digit outside the base is refused | ir/trip.go, lib/num.oro, compiler | merge | ir/trip.go, lib/num.oro |
| 174 | 17 | `TestTwoSegmentsOfOneBuffer` cmd/build | A65 B20 C15 | two parts of one buffer are lent to one call where apart: 13 accepted, 5 refused or so, on both windows triples | eval/call.go, emit (segments), ir/content.go | merge | eval/call.go |
| 175 | 17 | `TestASortsProofIsLazy` cmd/gen | C100 | a sort's whole proof fails without lazy facts; already nothing but its fault, behind planted.Due | ir/content.go, ir/prove.go | night | ir/content.go, ir/prove.go |
| 176 | 17 | `TestARuleHoldsAtItsCorners` ir | A100 * | each interval rule holds, and is exact where it says so, at the corners of the words. No compile | ir/interval.go, ir/bitival.go, ir/endpoint.go | own files | ir/interval.go, ir/bitival.go, ir/endpoint.go |
| 177 | 17 | `TestTheStorageOfALoopsIntegers` ir | D100 | random loops over big integers run with storage: none freed twice or lost, and right; 12 programs, a merge draws 3 | compiler (windows), ir/release.go, ir/contract.go, ir/heaprun_test.go | night | ir/release.go, ir/contract.go |
| 178 | 17 | `TestAFileIsCompressedAndRestored` cmd/build | F100 | Windows' four compressors make files the size they make for Go's direct call, and undo them | compiler (windows), examples/win/squeeze.oro, targets/win32/compressapi.oro | own files | examples/win/squeeze.oro, targets/win32/compressapi.oro |
| 179 | 17 | `TestAKeptParameterIsNoSink` cmd/build | A100 | under -checked a printed power past the word is exact, and one stored in a word's table traps, on four targets | ir/big.go, ir (the taint of -checked), compiler | merge | ir/big.go |
| 180 | 17 | `TestABodyIsOfTheKindsItSays` cmd/build | A47 C53 | a body's kinds are what its header and calls say: 4 programs compile with none opened; 5 faults | eval/bodies.go | own files | eval/bodies.go |
| 181 | 17 | `TestShowTermReadsBackToItsTerm` core | A100 | ReadTerm(ShowTerm(t)) is t for every definition of the corpus. No compile | core/jshow.go, core/jparse.go, core/desugar.go | own files | core/jshow.go, core/jparse.go |
| 182 | 17 | `TestAPrinterAWatchAndASpoolFileAreGivenUp` cmd/build | B78 A22 | a printer, a watch and a spool file are each given up once by their own function; 3 accepted, 9 refused | ir/taken.go, targets/win32/{winspool,handleapi,fileapi,synchapi}.oro | own files | targets/win32/winspool.oro, ir/taken.go |
| 183 | 17 | `TestASettledTestOfAPastValue` cmd/build | A100 * | a test already answered by those above it takes its dead arm out: 3 programs on go and windows | ir/decidedguards.go, compiler | merge | ir/decidedguards.go |
| 184 | 17 | `TestAHostsWalkGivesItsBufferBack` cmd/build | A45 B55 * | a host's walk gives a table or map back; one that says nothing does not, 4 refusals | ir/holders.go, ir/verify.go, eval/eval.go, emit/observer.go | merge | ir/holders.go, ir/verify.go |
| 185 | 17 | `TestAResultTableIsRhoOfItsElements` cmd/build | A100 | a result Array(Int) is held as its elements are proven, bounded and not, on go, browser, java | ir (rho of tables), compiler | merge | ir/rho.go |
| 186 | 16 | `TestAKnownLoopIsRunBesideACell` cmd/build | A67 C33 | a loop over known values is run while compiling though a cell has changed, and one that writes a cell is code | eval/loop.go | merge | eval/loop.go |
| 187 | 16 | `TestAMapsKeysAreReleasedWithIt` ir | A25 C75 | a map's keys are freed with it, by the frees printed; 8 faults | ir/release.go, ir/modes.go | merge | ir/release.go, ir/modes.go |
| 188 | 16 | `TestAFalseRangeIsNotBelieved` ir | D100 | a range made false by a value a run had is seen by the judge; 8 functions of corpus programs drawn at random, 12 times each, whole in a merge | ir/judge/, the ranges the compiler writes | night | ir/judge/ |
| 189 | 16 | `TestANumeralIsMadeAtItsLength` cmd/build | F70 C30 | integers of every length and sign print as Go's strconv, both windows triples | targets/llvm/lang.oro, compiler (windows) | own files | targets/llvm/lang.oro |
| 190 | 16 | `TestTheRunWithStorageFindsTheFaultsOfOwnership` ir | A50 C50 | the run with storage finds a value freed twice and one never freed; it tests the test's own interpreter | ir/heaprun_test.go, ir/contract.go, ir/release.go | own files | ir/heaprun_test.go, ir/contract.go |
| 191 | 16 | `TestADeclarationsLibraryNamesAreTheLibrarys` cmd/gen | A100 | a library function a declaration's promise names is one the library has. No compile: four target loads | targets/, lib/ (names) | own files | targets/, lib/ |
| 192 | 16 | `TestAProgramOfFilesIsRefusedInAPage` cmd/build | B94 A6 | a program that needs files is refused in a page, in js and in java, 5 programs each; one is taken by go | lib/next/files.oro, examples/files/, core (module resolution) | own files | lib/next/files.oro, examples/files/ |
| 193 | 16 | `TestTheLanguagesArithmeticIsTypedByTheLanguage` emit | A100 | arithmetic's result is int on every target. No compile | targets/, emit/target.go | own files | emit/target.go, targets/ |
| 194 | 16 | `TestNoTargetDeclaresTheAscription` emit | A100 | the ascription is injected and declared by no target. No compile | targets/, emit/target.go | own files | emit/target.go |
| 195 | 16 | `TestAFunctionGivenToAHostAnswersSeveral` cmd/build | A68 B25 C7 | a function given to a Go host answers several values or a Result: 8 run, 6 refused | eval/call.go, emit (callbacks), compiler (go) | merge | eval/call.go |
| 196 | 16 | `TestTheRecordsAreNslookups` cmd/build | F75 C25 | DNS records are what nslookup says; needs the network, so its verdict can change with no change here | network, targets/win32/windns.oro, examples/win/records.oro, compiler (windows) | night | targets/win32/windns.oro, examples/win/records.oro |
| 197 | 16 | `TestTheCountriesAreTheRegistrys` cmd/build | F50 C50 | every country of the registry's list, its code and prefix, both triples | targets/win32/tapi.oro, examples/win/dial.oro, compiler (windows) | own files | targets/win32/tapi.oro, examples/win/dial.oro |
| 198 | 16 | `TestACheckedFormIsATerm` cmd/build | A90 C10 | products inside and past the word: exact or a trap on four targets under -checked | targets/{go,js,java,llvm}/ lang and terms, ir/realize.go, compiler | merge | targets/go/lang.oro, targets/js/terms.oro, ir/realize.go |
| 199 | 16 | `TestAFormulaIsRefusedWhereItIsWrong` cmd/build | B100 | six wrong formulas and units are refused where they are wrong | lib/next/formula.oro, lib/next/units.oro, core (notations) | own files | lib/next/formula.oro, lib/next/units.oro |
| 200 | 16 | `TestABlockAnswersFunctionsOverItsCell` cmd/build | A93 B4 C3 | a block's cell outlives it with what reaches it: 12 programs on go, browser, windows; 3 refusals | eval/outlive.go, compiler | merge | eval/outlive.go |
| 201 | 16 | `TestEveryNodeHasItsLine` core | A50 C50 | every node of every tree the reader makes of the corpus has its line. No compile | core/jparse.go, core/abs.go | own files | core/jparse.go, core/abs.go |
| 202 | 16 | `TestWhoIsAllowedIsIcaclss` cmd/build | F75 C25 | who is allowed what of a file and folder is what icacls says, both triples | targets/win32/securitybaseapi.oro, examples/win/allowed.oro, compiler (windows) | own files | targets/win32/securitybaseapi.oro, examples/win/allowed.oro |
| 203 | 15 | `TestIntsFunctionsAreMathBigs` cmd/build | F100 * | gcd, lcm, root and digits are math/big's; 60 random draws in one program, whole in a merge (free), on go, windows, browser | lib/next/numeral.oro, compiler | own files | lib/next/numeral.oro |
| 204 | 15 | `TestATargetsCPUIsInItsModule` ir/llvm | A98 C2 | windows-v3's module states its CPU and windows' states none. No compile | targets/windows-v3/, ir/llvm/llvm.go | own files | targets/windows-v3/, ir/llvm/llvm.go |
| 205 | 15 | `TestAChainOfStoresIsReadAtOnce` ir | A40 C60 | a chain of eight stores is read at once, so base32's invariant is kept | ir/content.go | merge | ir/content.go |
| 206 | 15 | `TestAProductStandsWhereARecordDoes` cmd/build | A92 B8 * | a product stands where a record does: 6 programs on go, windows, browser; 2 refused | core/read.go, eval, compiler | merge | core/read.go |
| 207 | 15 | `TestRelationsTurnedAndJoined` cmd/build | D100 * | relations turned, selected, composed and joined are the plain meaning's on random ones; one program, whole in a merge (free), on go, windows, browser | lib/next/relation.oro, compiler | own files | lib/next/relation.oro |
| 208 | 15 | `TestTheOperatorSearchRespectsTheResultKind` emit | A100 | a comparison answers Bool and arithmetic does not, on three targets. No compile | targets/, emit/target.go | own files | emit/target.go, targets/ |
| 209 | 15 | `TestTheBitOperationsAreTheLanguagesOnEveryTarget` emit | A100 | the bit operations are realized on every target, and JavaScript's in their windows. No compile | targets/{go,java,js,windows,llvm}/, emit/target.go | own files | targets/js/terms.oro, targets/js/realize.oro |
| 210 | 15 | `TestTheFileIsItsTextsPrint` eval | A43 C57 | a windows file is its text's print, asked with factoring off; the check's ir step asks the same of every program with it on | eval/compile.go, ir/print, ir/read.go, ir/llvm | merge | eval/compile.go, ir/read.go |
| 211 | 15 | `TestAClaimOfALiteralTable` cmd/gen | A40 B30 C30 | claims of a table written out: 8 proven, 7 false ones refused | ir/prove.go, ir/content.go, eval/logic.go | merge | ir/prove.go |
| 212 | 15 | `TestChatInABrowser` cmd/build | A100 | a chat of two pages over a WebSocket, in Chrome | compiler (js), examples/page/chat.oro, targets/browser/ | own files | examples/page/chat.oro, targets/browser/ |
| 213 | 15 | `TestAGuardOnATextIsKnown` cmd/gen | A40 B40 C20 | `s != "."` is known under its guard on go and windows, and a wrong claim is refused | ir/lower.go | merge | ir/lower.go |
| 214 | 15 | `TestRandomTablesOwnTheirNumerals` cmd/build | D100 * | random programs of tables of big integers answer on windows as on Go; 4 cases, a merge draws 2 | compiler, chiefly ir/ownnum.go, ir/contract.go (windows) | night | ir/ownnum.go, ir/contract.go |
| 215 | 15 | `TestAFoldSaysWhyItEnded` cmd/build | A40 C60 | each fold over a Windows list says whether it ended or failed, one program of 18 lists | targets/win32/{winevt,winbase,wincrypt,setupapi,winnls,psapi}.oro, compiler (windows) | own files | targets/win32/winevt.oro, targets/win32/winbase.oro, targets/win32/wincrypt.oro |
| 216 | 15 | `TestADeterminantAndASolutionAreMathBigs` cmd/build | F100 * | determinants and Cramer's solutions of 40 random matrices are math/big's; one program, whole in a merge (free), on go, windows, browser | lib/next/exact.oro, compiler | own files | lib/next/exact.oro |
| 217 | 15 | `TestTheUnsignedTransfersAreTheResidueMap` ir | A100 | each unsigned transfer function against the residue map, every pair of about 130 intervals. No compile | ir/interval.go, ir/words.go | own files | ir/interval.go |
| 218 | 15 | `TestTheBrowserStatesItsRealizations` cmd/gen | A85 C15 | the browser's stated realizations are those the search finds, but four; 5 texts | targets/js/realize.oro, targets/js/terms.oro, emit/target.go, ir/realize.go | own files | targets/js/realize.oro |
| 219 | 15 | `TestASignedQuotientOfEIsTheMagnitudes` ir/llvm | A50 C50 | a signed double word divided by 7 is printed as an unsigned division, 3 programs | ir/llvm/llvm.go | own files | ir/llvm/llvm.go |
| 220 | 15 | `TestWhatIsGivenWhereACallSucceeded` cmd/gen | A45 B50 C5 | what a call gives where it succeeded is owed there and not elsewhere: 9 accepted, 13 refused | ir/taken.go, emit (declarations' ensures) | merge | ir/taken.go |
| 221 | 15 | `TestNarrowIsSound` ir | A100 | a guard's narrowed interval holds every value that passes, six relations over every pair. No compile | ir/interval.go | own files | ir/interval.go |
| 222 | 14 | `TestACallbackIsPrintedFromItsText` ir/llvm | A100 | a callback is printed from its text alone, both triples; guess: the ir step reprints each corpus program that has a window procedure | ir/llvm, ir/read.go, ir/progfunc.go | own files | ir/llvm/llvm.go, ir/read.go |
| 223 | 14 | `TestOrdersOfProgramsDrawn` ir/staged | D100 | every order a random program of processes may take is drawn, and no other; up to 80 drawn, 12 held, 40,000 seeds each, whole in a merge | ir/schedule.go, ir/world.go, eval (processes) | night | ir/schedule.go, ir/world.go |
| 224 | 14 | `TestTheHopsAreTracerts` cmd/build | F67 C33 | the first hop is what tracert names; needs a network | network, targets/win32/{ipexport,icmpapi}.oro, examples/win/hops.oro, compiler (windows) | night | targets/win32/ipexport.oro, examples/win/hops.oro |
| 225 | 14 | `TestAConstantInAClaimsCopyIsItsValue` cmd/build | A97 B3 | a constant in a claim's copy is its value: 6 programs on go, js, java, one on windows both | eval (claims' copies), compiler | merge | eval/claim.go |
| 226 | 14 | `TestThePrintersAreTheRegistrys` cmd/build | F100 | each printer of the registry is told with its driver and port, both triples | this machine's printers, targets/win32/winspool.oro, examples/win/printers.oro, compiler (windows) | own files | targets/win32/winspool.oro, examples/win/printers.oro |
| 227 | 14 | `TestASquareIsPolarizations` cmd/build | G100 * | G: the differential step runs big-sqr.oro on windows with inputs hidden and its `// expect:` (gauntlet/differential/run.go:170, 209), what cmd/build/sqr_test.go:12 asks before its fault | emit/biglimb.go, emit/bignum.oro, compiler (windows) | night | emit/biglimb.go |
| 228 | 14 | `TestAVariantsTagIsNoOthers` cmd/build | B60 A25 C15 | one variant's value given where another is asked is refused: 10 flows on five targets, 7 right programs | core/tagset.go, eval/eval.go, eval/onekind.go | merge | core/tagset.go, eval/onekind.go |
| 229 | 14 | `TestAWindowProcedureReadsWhatItIsLent` cmd/build | A25 B50 C25 | a window procedure reads only what its message lends: the program on both triples, 8 refused on both | targets/win32/{lent,winuser}.oro, emit, ir/prove.go | own files | targets/win32/winuser.oro, targets/win32/lent.oro |
| 230 | 14 | `TestASpelledRealizationIsCaught` ir/llvm | C100 | with names found by spelling, TestATargetStatesItsRealizations sees it; nothing but its fault, a whole windows load | emit/target.go | own files | emit/target.go, targets/llvm/lang.oro |
| 231 | 14 | `TestMatchReachesEveryBackend` emit | A100 | a loop reaches each of four printers as a loop; the emission step compares every loop's text on them | core/desugar.go, the four printers, compiler | own files | core/desugar.go |
| 232 | 14 | `TestAQuestionIsLeft` cmd/gen | A60 C40 | a cube's identity past 2^120 is left unanswered, not pursued for twelve minutes; wall time limit 3 min | ir/prove.go, presburger/ | merge | ir/prove.go |
| 233 | 13 | `TestDiscInABrowser` cmd/build | A100 | the WebGPU page says `no adapter` in Chrome; it asks nothing of the drawing | compiler (js), examples/page/disc.oro, targets/browser/ | own files | examples/page/disc.oro |
| 234 | 13 | `TestGuardsOverTheIntegers` cmd/gen | A52 C48 | ten programs once refused by one target, and two texts Go would not compile | ir/decidedguards.go, ir/prove.go, ir/golang, compiler | merge | ir/decidedguards.go, ir/golang/ |
| 235 | 13 | `TestAPrologTextIsRefusedForWhatIsWrong` cmd/build | B93 A7 | wrong Prolog texts and questions are refused where wrong: 13, and one right | lib/next/prolog.oro, lib/grammar.oro, compiler | own files | lib/next/prolog.oro |
| 236 | 13 | `TestABodyGivesWhatItWasGiven` cmd/build | A15 B40 C45 | what a body gives, takes and holds is found: a file closed by another function; 4 refusals | ir/bodygives.go, eval/bodies.go, ir/taken.go | merge | ir/bodygives.go, eval/bodies.go |
| 237 | 13 | `TestEveryNameAPromiseSaysIsBound` emit | A100 | every name a declaration's promise says is bound. No compile: three target loads | targets/{go,browser,windows,win32}/ | own files | targets/ |
| 239 | 13 | `TestAFailureIsTheJoinOfWhatWasTried` cmd/build | D100 * | where a text is wrong and what was expected, against the meaning; 400 random texts in one built program, whole in a merge (nearly free) | lib/grammar.oro, compiler | own files | lib/grammar.oro, cmd/build/testdata/grammar_expected.oro |
| 240 | 13 | `TestTheCheckEndsPastItsMemory` cmd/check | A100 * | of the check, not the language: it ends past its memory, with what it started | cmd/check/memory.go | own files | cmd/check/memory.go |
| 241 | 13 | `TestAPageIsFetchedAndSent` cmd/build | A100 | fetch.oro sends and receives what a local server saw and said, both triples | compiler (windows), examples/win/fetch.oro, targets/win32/winhttp.oro | own files | examples/win/fetch.oro, targets/win32/winhttp.oro |
| 242 | 13 | `TestANegationOfADoubleIsOne` cmd/build | A94 C6 | a negated double is one: 5 bodies on go, browser, windows | ir/doubles.go, compiler | merge | ir/doubles.go |
| 243 | 13 | `TestNoProgramOfHostCallsReachesTheVerifier` cmd/gen | D90 C3 A7 | no random program of Go's calls is refused by the verifier or crashes; 150 drawn, 11 found before, whole in a merge | eval, emit (go), targets/go/{strings,bytes,strconv} | night | eval/claim.go |
| 244 | 13 | `TestTheSoundDevicesAreNamed` cmd/build | F100 | the sound devices are those winmm names to Go, both triples | compiler (windows), examples/win/sound.oro, targets/win32/mmeapi.oro | own files | examples/win/sound.oro, targets/win32/mmeapi.oro |
| 245 | 13 | `TestAPureCallWritesItsCells` cmd/build | A67 C33 | a pure C function that writes its answers into cells is not left out, against a library built by clang, both triples | ir/effect.go, compiler (windows) | merge | ir/effect.go |
| 246 | 13 | `TestADateIsReadAsItsCountryWritesIt` cmd/build | F100 | dates in several countries' orders are Go's; 40 random dates a country, whole in a merge (free: two builds) | compiler (windows), examples/win/dated.oro, targets/win32/oleauto.oro | own files | examples/win/dated.oro, targets/win32/oleauto.oro |
| 247 | 13 | `TestSumCrossesEveryBoundary` emit | A100 | an exported sum is a tag and a payload in the text of each target; guess: no other test names the shape | core (sums), eval, the four printers | merge | core/sum.go, ir/golang/, ir/js/, ir/java/, ir/llvm/ |
| 248 | 13 | `TestStringsAreInOrder` cmd/build | A75 B8 C17 | a sort by compare_strings is proven and right on go, js, java, windows; one that is no order is refused | eval/logic.go, ir/prove.go, lib/order.oro, lib/sort.oro | merge | lib/order.oro, eval/logic.go |
| 249 | 13 | `TestABufferWrittenInAnOrderedHost` cmd/build | A85 C15 | a buffer written in a callback under an ordered host: js, java, go, and windows both triples | ir/interval.go, emit/lend.go, compiler | merge | emit/lend.go |
| 250 | 13 | `TestABodysRelationsAreTrue` ir | D100 | what is said of a body's answer is so: 10 small bodies, 400 random runs each, whole in a merge (the runs are cheap, the ten compiles the cost) | ir/relations.go, eval | own files | ir/relations.go |
| 251 | 13 | `TestATableAnObjectKeepsIsWrittenThroughIt` cmd/build | A45 B55 * | a table an object keeps is written through it; reads after are refused, copies run | compiler | merge | ir/lent.go targets/go/encoding/json.oro |
| 252 | 13 | `TestAProgramIsRunInAnotherOrder` cmd/oro | A100 | oro run -order/-orders: one seed one order on go and browser, flags and answers said | ir/schedule.go ir/orders.go cmd/oro | merge | cmd/oro/orders_test.go ir/orders.go |
| 253 | 13 | `TestSqueezeIsGosCompact` cmd/build | F100 | example squeeze equals Go's json.Compact on 4 documents | compiler lib/grammar.oro | own files | examples/json/squeeze.oro lib/grammar.oro |
| 254 | 13 | `TestAStructsFieldsAreClaimed` cmd/gen | A50 B50 | a C struct's fields lie in their sets, seven ways, true and false beside each | ir (claims at structs) | merge | ir/prove.go targets/win32/richedit.oro |
| 255 | 13 | `TestAWindowsClassIsAKind` cmd/build | A45 B45 C10 | a window class is a kind of handle; wrong kinds and bad C constants refused | eval emit targets/win32 | merge | targets/win32/richedit.oro emit/target.go |
| 256 | 13 | `TestAVoiceIsG711s` cmd/build | F70 C30 | voice converts G.711 a-law and mu-law as a Go reference, both triples | compiler targets/win32/msacm.oro host | own files | examples/win/voice.oro targets/win32/msacm.oro |
| 257 | 13 | `TestWhatAHostKeepsIsAliveAtTheEnd` ir | D15 C85 | what a host may keep is alive at the end. D: 16 random programs, a merge draws 4 | ir (release, modes, contract) | merge | ir/release.go ir/modes.go ir/contract.go |
| 258 | 13 | `TestEveryTargetHasTheLanguagesConstructs` emit | A100 | `if` and `loop` are in all 8 targets, of the right kind | emit targets | own files | emit/target.go targets/ |
| 259 | 13 | `TestAPowerPastTheWordIsHeldInZ` cmd/build | A50 B50 * | 3^100 is held in Z, and a power past the word traps under -checked, four targets | compiler | merge | ir/pow.go ir/heads.go |
| 260 | 13 | `TestAClaimKnownIsKnown` cmd/gen | A35 B30 C35 | a claim known word for word is known at a call; another digit is refused | ir/prove.go | merge | ir/prove.go |
| 261 | 12 | `TestASheetIsToldAllThatIsWrongWithIt` cmd/build | A100 | the alarms sheet's faults and answers, written by hand | compiler lib/grammar.oro | own files | examples/text/alarms.oro lib/grammar.oro |
| 262 | 12 | `TestATableOfWordsIsTheTableOfTheirSegments` cmd/build | A65 C35 | a table of words is segments: windows answers as Go, three programs | ir/segtab.go ir/llvm | merge | ir/segtab.go |
| 263 | 12 | `TestAnAskIsGivenUpAtItsTime` cmd/build | A100 | an ask is given up at its time, on go, browser and windows | ir (processes) lib/next/server.oro | merge | lib/next/server.oro ir/schedule.go ir/timers.go |
| 264 | 12 | `TestTheTargetSaysWhichBackendCompilesIt` emit | A100 | which backend compiles each of four targets | emit/target.go targets | own files | emit/target.go |
| 265 | 12 | `TestAKeptNumeralIsReadByItsAbstractionFunction` cmd/build | A100 | a definition on fixed limbs reads a kept numeral right, windows | eval ir/limbs.go ir/outline.go | merge | ir/limbs.go ir/outline.go |
| 266 | 12 | `TestWindowsTakesAndAnswersADouble` cmd/build | F60 A40 | doubles and floats cross Windows calls, both triples, answers as Go's | compiler targets/win32 host | merge | targets/win32/oleauto.oro ir/llvm/llvm.go |
| 267 | 12 | `TestAnIntermediatePastEIsTheIntegersOwn` cmd/gen | A55 B15 C30 | a product past E is held exactly on 5 targets; at a sink refused or trapped | ir/exact.go ir/big.go | merge | ir/exact.go |
| 268 | 12 | `TestACellWrittenInACallbackOnEveryTarget` cmd/build | A55 C45 | a cell is written in a callback: js, java, both windows | ir ir/js ir/java ir/llvm | merge | ir/js/js.go ir/java ir/llvm/llvm.go |
| 269 | 12 | `TestAPrimeIsDecidedAndANumberParted` cmd/build | F40 A60 * | primality and factoring as math/big's; 17 fixed numbers and 60 drawn, all drawn in a merge | compiler lib/next/residue.oro | merge | lib/next/residue.oro |
| 270 | 12 | `TestTheLoopThatCostsIsLeft` cmd/build | A45 C55 | of the closed loops the costly one alone is left as code | eval ir/run.go | merge | ir/closed.go eval/loop.go |
| 271 | 12 | `TestTheDoubleWordsTheoryIsTheIntegers` ir | A85 C15 | each double-word operation answers Z/2^128 on 31 values, go and java; decided on windows | targets/theory/double.oro ir compiler | merge | targets/theory/double.oro ir/doubletheory.go |
| 272 | 12 | `TestAValueGivenAndKeptIsCopied` cmd/gen | A50 C50 | a value given and kept is copied, counted by releases with the rule and without | ir/contract.go | merge | ir/contract.go |
| 273 | 12 | `TestATablePutInATableStaysWhatItWas` cmd/build | A60 B30 C10 | a store into a table put in another is refused; its copy runs | compiler | merge | ir/holders.go eval/place.go |
| 274 | 12 | `TestSortedInABrowser` cmd/build | A100 | the sorted page sorts by its heads in Chrome | compiler ir/js host | own files | examples/page/sorted.oro |
| 275 | 12 | `TestAQuotientIsExact` cmd/build | A60 C40 | a quotient of decimals is exact, four targets | ir/numbers.go | merge | ir/numbers.go |
| 276 | 12 | `TestBase32IsGosOnEveryTarget` cmd/build | F100 | base32 is Go's at 13 lengths, 3 targets | compiler lib/base32.oro | merge | lib/base32.oro |
| 277 | 12 | `TestThePairIsItsTheory` ir | A95 C5 | JavaScript's pair of 32-bit digits answers Z/2^64: 30 values, every shift count | targets/theory compiler | merge | targets/theory/double.oro ir/pairs.go |
| 278 | 12 | `TestAnEnvelopePastTheProceduresIsNoFact` ir | A50 C50 | a square plus 3 is no zero divisor; envelopes past the procedures left out | ir/prove.go presburger | merge | ir/prove.go |
| 279 | 12 | `TestASortsPositionsKeepTies` cmd/gen | A55 B45 * | a sort of positions keeps ties; two wrong tie rules refused | ir/prove.go lib/sort.oro | merge | lib/sort.oro ir/prove.go |
| 280 | 12 | `TestACCallIsDerivedFromItsPrototype` ir/llvm | A100 | a C call is its prototype's image on x86-64 and i686 | ir/llvm emit | merge | ir/llvm/llvm.go emit/layout.go |
| 281 | 12 | `TestAnInstanceReadBackIsTheOneBuilt` ir | E85 C15 | an instance encoded and decoded is the one built; Func has 52 fields | ir/store.go ir/ir.go | merge | ir/store.go ir/ir.go |
| 282 | 12 | `TestAnEnsureNamesAComponent` cmd/build | A65 B33 C2 | a claim names a component of several results; false ones refused | eval core ir/prove.go | merge | core/jparse.go ir/prove.go |
| 283 | 12 | `TestWhyADocumentIsNoJSON` cmd/build | A100 | why a document is no JSON, 9 documents by hand | compiler lib/grammar.oro | own files | examples/json/why.oro lib/grammar.oro |
| 284 | 12 | `TestAnExitsComponentIsEvaluated` cmd/gen | A100 | an exit's component is evaluated once, 9 shapes, 3 targets | eval | merge | eval/loop.go |
| 285 | 12 | `TestANumberOfDigitsIsANumber` cmd/build | A50 C50 | a number held as digits is a number to a closed body, windows | eval | merge | eval/bodies.go |
| 286 | 11 | `TestAWordReadByItsBytes` cmd/build | A100 * | a word read by its bytes, both windows as go | ir ir/llvm | merge | ir/share.go |
| 287 | 11 | `TestUUIDsAreMadeAndRead` cmd/build | A100 | uuid makes and reads UUIDs, 45 arguments, both triples | compiler targets/win32/rpcdce.oro host | own files | examples/win/uuid.oro |
| 288 | 11 | `TestTheBestOfAllWays` cmd/build | A100 | shortest, widest, longest ways and their counts against Go; 60 drawn graphs, all in a merge | compiler lib/next/ways.oro | merge | lib/next/ways.oro |
| 289 | 11 | `TestATargetWithNoAllocatorIsTold` emit | A100 | windows has an allocator, a bare target none | emit targets/windows | own files | emit/target.go |
| 290 | 11 | `TestACaseOverAChoiceIsDecidedInItsArms` cmd/gen | A55 C45 | a case over a choice is decided in its arms: Go's text | eval ir | merge | eval/join.go |
| 291 | 11 | `TestAGoalDisequalityIsItsAtom` ir | A50 C50 | lang.div is proven by a goal that is a disequality | presburger targets/llvm/lang.oro | merge | presburger/formula.go presburger/simplex.go targets/llvm/lang.oro |
| 292 | 11 | `TestAnEntryIsOfItsTablesKind` cmd/gen | A20 B80 * | an entry is of its table's kind: 8 refused, 2 accepted, 3 targets | ir/sorts.go eval | merge | ir/sorts.go ir/operand.go |
| 293 | 11 | `TestAWordReadOutlivesItsPlace` cmd/build | A100 * | a word read outlives its place, go and windows | ir/release.go ir/llvm | merge | ir/release.go ir/modes.go |
| 294 | 11 | `TestArithmeticModuloNIsMathBigs` cmd/build | F40 A60 | arithmetic modulo n is math/big's; 40 drawn, all in a merge | compiler lib/next/residue.oro | merge | lib/next/residue.oro |
| 295 | 11 | `TestATextOfAutomationsIsGivenBack` cmd/build | F40 A15 B20 C25 | a BSTR is given back over 500,000 rounds; ended twice is refused | targets/win32/oleauto.oro ir/release.go host | merge | targets/win32/oleauto.oro |
| 296 | 11 | `TestTheSecondStagingDecidesNothing` eval | E50 C50 | staged again with definitions kept, nothing is decided anew | eval/factor.go | own files | eval/factor.go |
| 297 | 11 | `TestTheBitOperationsAboveTheWordRun` cmd/build | G80 A20 | Stein's gcd and popcount above the word on go and windows; G of gauntlet/differential/cases/big-stein.oro:1 and big-popcount.oro:1 | compiler | own files | examples/big/stein.oro examples/big/popcount.oro |
| 298 | 11 | `TestAFunctionAnswersANegation` cmd/build | A45 C55 | -x answered by a function is a double | ir/doubles.go eval | merge | ir/doubles.go |
| 299 | 11 | `TestOperatorsAreTheLadder` cmd/build | D100 * | operators by levels equal the ladder of rules; 600 texts, all drawn in a merge | compiler lib/grammar.oro | merge | lib/grammar.oro |
| 300 | 11 | `TestWhatAHostSaysOfADoubleIsKnown` cmd/build | A80 B10 C10 | what a host says of a double is known at the call | ir/doubles.go | merge | ir/doubles.go |
| 301 | 11 | `TestARenderedTextIsFreed` ir | A50 C50 | a rendered text is freed, by the interpreter | ir/release.go targets/llvm/nat.oro | merge | ir/ownnum.go ir/release.go targets/llvm/nat.oro |
| 302 | 11 | `TestWhatATableHoldsIsOfOneKind` cmd/gen | A35 B65 * | tables and maps hold one kind, 24 cases | ir/sorts.go eval/within.go | merge | ir/sorts.go eval/within.go |
| 303 | 11 | `TestATargetIsFreed` ir | A50 C50 | a target is freed after its compile (memory, no answer) | ir/registry.go | own files | ir/registry.go |
| 304 | 11 | `TestACallOfWhatNeverEndsStays` cmd/gen | A75 B25 * | a call that never ends stays; under an unordered host refused | eval ir/sct.go | merge | ir/sct.go ir/effect.go |
| 305 | 11 | `TestALentBuffersEnsure` cmd/build | A75 B25 | what a lent buffer is after a call: 6 true, 5 false | compiler | merge | ir/prove.go eval/claim.go |
| 306 | 11 | `TestAnAbsentPointIsTheZero` cmd/build | A60 B5 C35 | an absent point is the host's zero: go, js, java | emit/absent.go printers | merge | emit/absent.go |
| 307 | 11 | `TestAStoppedGroupGoesOn` cmd/check | A50 C50 | a stopped group goes on, each test run once | cmd/check | own files | cmd/check/groups.go |
| 308 | 11 | `TestAReadInAnArmOutlivesItsPlace` cmd/build | A100 * | a read in an arm outlives its place, 4 programs, windows | ir/release.go | merge | ir/release.go ir/ownnum.go |
| 309 | 11 | `TestARunGoesIntoABody` cmd/gen | A45 E15 C40 | a run goes into a called body; right programs pass and compile alike | ir/hostrun.go eval | merge | ir/hostrun.go |
| 310 | 11 | `TestFunctionsThatMayFailAreGivenToGo` cmd/build | A100 | Go's callbacks that may fail are given by programs, 4 cases | compiler targets/go host | merge | targets/go/net/http.oro targets/go/archive/zip.oro |
| 311 | 11 | `TestEveryValueIsInsideItsFact` ir | D25 C75 | every value is inside its fact. D: 40 random programs, NOT sampled in a merge | ir/interval.go ir/invariant.go | merge | ir/interval.go |
| 312 | 11 | `TestAWindowsExportsIntegersAreCs` cmd/gen | A25 B45 C30 | a windows export's integers are C's: six refused, three accepted | ir/pipeline.go | merge | ir/pipeline.go |
| 313 | 11 | `TestASegmentAtAHostThatWritesIt` cmd/build | A80 B20 | a segment at a host that writes it, four targets | compiler emit targets | merge | emit/segment.go targets/go/os.oro targets/win32/os.oro |
| 314 | 11 | `TestAnOrderDrawnIsOneTheMeaningAllows` ir/staged | D100 * | every order drawn is one the meaning allows; 15 programs, 4,000 to 8,000 runs | ir/orders.go ir/schedule.go | merge | ir/orders.go ir/world.go |
| 315 | 11 | `TestASortedTableHoldsWhatItWasGiven` cmd/gen | A35 B30 C35 | a sort's answer holds what it was given | ir/prove.go targets/go/sort.oro | merge | ir/content.go ir/prove.go |
| 316 | 11 | `TestEveryClaimWrittenHasANumber` core | A95 C5 | every written claim has a number, over the whole corpus | core/claimno.go core/jparse.go | merge | core/claimno.go |
| 317 | 11 | `TestATableOfNumerals` cmd/gen | A35 C65 | tables of numerals are freed; stores and reads kept right | ir/release.go ir/ownnum.go | merge | ir/ownnum.go ir/release.go |
| 318 | 10 | `TestAFalseClaimIsRefusedSoon` cmd/gen | B100 | a false claim is refused soon, the Omega test unasked; guess: up to a third is its fault | ir/prove.go presburger | merge | ir/prove.go |
| 319 | 10 | `TestAReplacementIsItsImage` cmd/gen | A50 B45 C5 | a set by replacement is its image, 33 cases | core/image.go ir/prove.go | merge | core/image.go ir/image.go |
| 320 | 10 | `TestAWindowKeepsATable` cmd/build | A70 B30 * | a window's state holds an Option and a table | eval ir/llvm targets/win32 | merge | emit/layout.go eval/object.go |
| 321 | 10 | `TestAClaimWithQuantifiersIsDecided` cmd/build | A85 B10 C5 | claims with quantifiers are decided; leap and midpoint on five targets | ir/prove.go presburger | merge | presburger/formula.go examples/logic/leap.oro |
| 322 | 10 | `TestAnObjectWindowsCalls` cmd/build | F70 A30 | an object of the program's is called by Windows through its table, both triples | targets/win32 ir/llvm host | merge | targets/win32/objidl.oro eval/object.go |
| 323 | 10 | `TestAListSaysHowItEnded` cmd/build | F40 C60 | what Windows lists says how it ended | targets/win32 host | night | targets/win32/tlhelp32.oro targets/win32/winnls.oro |
| 324 | 10 | `TestAMapOfEveryKeyWithAnEquality` cmd/build | A85 B15 * | maps of strings and integers on four targets; a Boolean key refused | compiler ir/js | merge | ir/js/js.go ir/mapkey.go |
| 325 | 10 | `TestTlscatIsAClientOverTLS` cmd/build | F100 | tlscat against Go's TLS server | compiler targets/go/crypto/tls.oro host | own files | examples/net/tlscat.oro targets/go/crypto/tls.oro |
| 326 | 10 | `TestAnObjectsFactOutlivesACallThatCannotReachIt` cmd/build | A55 B45 * | an object's fact outlives calls that cannot reach it, 17 cases | ir/stateat.go | merge | ir/stateat.go |
| 327 | 10 | `TestAnInterfaceIsItsBase` cmd/gen | A40 B20 C40 | an interface is its base; a window is none | eval emit targets/win32 | merge | targets/win32/objidl.oro eval/kinds.go |
| 328 | 10 | `TestAWrittenDeclarationsRow` emit | A100 | each form of `ensure x'` is read into its row, 11 forms | emit core | own files | emit/target.go |
| 329 | 10 | `TestAStructIsNotGiven` cmd/gen | A30 B70 * | a struct is not given; a claim of it refused | emit | merge | emit/implicit.go |
| 330 | 10 | `TestWhatAPureAnswerHoldsIsKept` cmd/build | A100 * | what a pure answer holds is kept, go and windows | ir/modes.go ir/reuse.go | merge | ir/modes.go |
| 331 | 10 | `TestAWordNamedAgainstADoubleWord` cmd/build | A100 * | a word named by a guard against a double word | ir/expanddouble.go | merge | ir/expanddouble.go |
| 332 | 10 | `TestAStoredInstanceIsKeyedByItsFaults` ir | E55 C45 | a stored instance is keyed by its faults, failures too; guess: an ordinary fault shows from scratch | ir/instcache.go | own files | ir/instcache.go |
| 333 | 10 | `TestTheParallelDifferentialStillFails` cmd/check | C60 A40 | the differential's runner still fails, and in order | gauntlet/differential/run.go | own files | gauntlet/differential/run.go |
| 334 | 10 | `TestWeblogIsItsFold` cmd/build | F100 | weblog's report is Go's fold of a drawn log. D-like: 8 logs, 2 in a merge | compiler host | own files | examples/lines/weblog.oro |
| 335 | 10 | `TestATableAClaimNamesIsTheCalls` cmd/gen | A57 B43 * | a table a claim names is the call's, 7 claims, 3 targets | ir/claimtable.go | merge | ir/claimtable.go |
| 336 | 10 | `TestATableOfTablesIsReadAtItsRowsWidth` cmd/build | A100 * | a table of tables is read at its rows' width, 4 programs, 4 targets | ir/final.go | merge | ir/final.go |
| 337 | 10 | `TestAKeptFunctionsStateIsTheEntryPoints` cmd/build | A70 B25 C5 | a kept function's state is main's: 9 pages, 5 refused | core/kept.go ir/js | merge | core/kept.go ir/js/js.go |
| 338 | 10 | `TestAClaimWrittenAgainIsOwed` cmd/build | B50 A50 * | a claim written again is owed, go and windows | ir/prove.go eval/bodies.go | merge | ir/prove.go eval/bodies.go |
| 339 | 10 | `TestAClaimComputesNothing` cmd/gen | A60 C40 | a claim computes nothing: the text with it and without it is one | ir/prune.go | merge | ir/prune.go |
| 340 | 10 | `TestABodyNobodyCallsIsLeftOut` cmd/build | C100 | nothing but a fault: weblog falls back with a body nobody calls | eval/bodies.go examples/lines/weblog.oro | night | eval/bodies.go |
| 341 | 10 | `TestAFormatIsAsked` cmd/build | A65 B25 C10 | a format is asked of a double | ir/format.go eval | merge | ir/format.go |
| 342 | 10 | `TestEveryTargetHasMultipleResults` emit | A100 | several results on four targets, by text; guess: the differential's tuple cases ask near the same | compiler | merge | emit/target.go eval/product.go |
| 343 | 10 | `TestAConstantsNumeralIsAConstant` cmd/gen | A90 C10 | a constant's numeral is a constant, 3 targets | eval lib/num.oro | merge | eval/numbers.go |
| 344 | 10 | `TestMirrorInABrowser` cmd/build | A60 F40 | the mirror page with Chrome's fake camera, let and refused | compiler ir/js host | own files | examples/page/mirror.oro |
| 345 | 10 | `TestTheTargetChoosesTheRepresentation` emit | A100 | the representation above the word: limbs on windows, the host's elsewhere | emit targets | own files | emit/bigrep.go emit/target.go |
| 346 | 10 | `TestTheScheduledTasksAreListed` cmd/build | F100 | the tasks listed are schtasks', both triples | compiler targets/win32/taskschd.oro host | own files | examples/win/schedule.oro targets/win32/taskschd.oro |
| 347 | 10 | `TestASetValuedFunctionIsUnfolded` cmd/build | A80 B20 | a set-valued function is unfolded; a broken law refused | compiler lib/order.oro | merge | lib/order.oro eval/fnlogic.go |
| 348 | 10 | `TestAPoolAnswersEachPieceOnce` ir/staged | D35 C65 | a pool answers each piece once. D: 12 random programs by 60 runs, NOT sampled in a merge | lib/next/pool.oro ir/schedule.go | merge | lib/next/pool.oro |
| 349 | 10 | `TestACFunctionAnswersAStruct` cmd/build | F60 C40 | a C function answers a struct by value, both triples | ir/llvm emit/layout.go | merge | ir/llvm/llvm.go emit/layout.go |
| 350 | 10 | `TestADoubleWordTable` cmd/build | A65 C35 | a table of the double word on four targets | ir printers | merge | ir/ztable.go |
| 351 | 10 | `TestTheInterpretationAgreesWithTheLanguage` ir | A100 | each realized term agrees with the language's operation on 24 edges | targets/llvm/lang.oro ir/realize.go | merge | targets/llvm/lang.oro ir/realize.go |
| 352 | 10 | `TestALoopLeavesWhatItDoesNotWrite` cmd/build | A70 B30 * | what a loop does not write is as it was, 14 cases | ir/footprint.go | merge | ir/footprint.go |
| 353 | 10 | `TestWhichTextsAreWrittenInPlace` cmd/build | A100 * | which texts are written in place, 16 forms, go and windows, by text | ir/growtext.go printers | merge | ir/growtext.go |
| 355 | 10 | `TestAnInstallersDatabaseKeepsWhatItIsGiven` cmd/build | F100 | files kept in an MSI database are read back by Go, both triples | compiler targets/win32/msi.oro host | own files | examples/win/catalog.oro targets/win32/msi.oro |
| 356 | 10 | `TestTheCalibrationIsStable` cmd/check | F100 | the calibration measures something, > 0; the machine's own time | cmd/check | own files | cmd/check/quiet.go |
| 357 | 10 | `TestWordsAreCountedInADatabase` cmd/build | A60 F40 | words counted in an ESE database as by a Go map, both triples | compiler targets/win32/esent.oro host | own files | examples/win/words.oro targets/win32/esent.oro |
| 358 | 10 | `TestAFunctionGivenToAHostWritesSeveralBuffers` cmd/build | A100 * | a function given to a host writes several buffers, five targets | eval printers | merge | eval/call.go |
| 359 | 10 | `TestADoubleInAClaim` cmd/gen | A50 B50 * | a double in a claim is no integer, 20 cases | ir/dgrid.go | merge | ir/dgrid.go |
| 360 | 10 | `TestWhatFollowsALoopThatNeverExitsIsUnreachable` cmd/build | A100 | after a loop that never exits nothing is reached: 2 crashes, 4 targets | compiler | merge | ir/effect.go |
| 361 | 10 | `TestACFunctionAnswersADouble` cmd/build | F40 B60 | C's double at a call through msvcrt's cos; F64 there refused | targets/llvm emit ir/llvm host | merge | targets/llvm/lang.oro emit/target.go |
| 362 | 10 | `TestWhatABodyAnswersIsEnded` eval | A60 C40 | what a body answers is ended by its caller: lnk, outline | ir/ended.go eval | merge | ir/ended.go eval/bodies.go |
| 363 | 10 | `TestACellWrittenInACallbackIsThreadedInTheHostsOrder` cmd/build | A45 B40 C15 | a cell written in an ordered callback is threaded; unordered refused | eval ir | merge | eval/call.go ir/callback.go |
| 364 | 10 | `TestKaratsubasProductIsTheIntegers` cmd/build | A100 * | Karatsuba's nine products on windows are Python's; big-kara.oro is near, its sizes not chosen at run time | targets/llvm/nat.oro ir/llvm | merge | targets/llvm/nat.oro emit/biglimb.go |
| 365 | 9 | `TestTheEvidenceIsTheSurveysAlone` cmd/check | A60 C40 | the evidence is the surveys' alone; no test names a file its key leaves out | cmd/check any test's text | own files | cmd/check/keys.go |
| 366 | 9 | `TestACheckedFormTrapsExactlyOutsideTheWord` ir | A100 | checked forms trap exactly outside the word | targets/llvm/lang.oro ir/realize.go | merge | targets/llvm/lang.oro ir/realize.go |
| 367 | 9 | `TestAWindowEnds` cmd/build | A50 B30 C20 | a window ends: 6 run, 12 refused | ir/lent.go ir/statename.go emit | merge | ir/lent.go ir/statename.go |
| 368 | 9 | `TestTheCommandIsTheSameInEveryFolder` cmd/oro | A100 | the installed command is the same in every folder, 12 command lines | cmd/oro embed.go | merge | cmd/oro embed.go |
| 369 | 9 | `TestPlayerInABrowser` cmd/build | A60 F40 | the player page in Chrome, three ways | compiler ir/js host | own files | examples/page/player.oro |
| 370 | 9 | `TestGodocReadsAPackage` cmd/build | F100 | godoc prints what go/doc gives for three packages | compiler targets/go/go/doc.oro host | own files | examples/gosrc/godoc.oro targets/go/go/doc.oro |
| 371 | 9 | `TestATableCountedInALoopWithinALoop` cmd/gen | A35 B65 * | a table counted in nested loops: each bound reached, one less refused | ir/trip.go | merge | ir/trip.go |
| 372 | 9 | `TestARawRegionsZeroByteIsAtItsLayout` cmd/build | A70 C30 | a raw region's zero byte: crc32 over six path lengths, both windows | ir/storage.go ir/llvm | merge | ir/storage.go |
| 373 | 9 | `TestACrashBesideAStoreLeavesTheBufferAsItIs` cmd/build | A100 | a crash beside a store leaves the store, four targets | compiler | merge | eval/eval.go |
| 374 | 9 | `TestTheOldCheckersProgramsStaged` emit | A35 B65 | the old checker's programs: seven refused, five accepted; "hello"+1 on four targets | ir/sorts.go eval | merge | ir/sorts.go |
| 375 | 9 | `TestATermPastItsHostDomainIsCaught` ir | C100 | a term past its host's domain is seen (always on, no planted.Due) | ir/realize.go targets/llvm/lang.oro | night | targets/llvm/lang.oro ir/realize.go |
| 376 | 9 | `TestTheFullAdderNeedsItsCarryInZeroOne` cmd/build | A100 * | the full adder needs its carry in 0..1; fib(300) by adc | ir/llvm/carry.go targets/llvm/nat.oro | merge | ir/llvm/carry.go |
| 377 | 9 | `TestEveryTargetDeclaresTheCarryTrap` emit | A100 | every target declares `trap-if`, impure | targets emit | own files | targets/ |
| 378 | 9 | `TestRandomTextsThatGrow` cmd/build | D100 | texts that grow against their meaning; 16 random bodies by 4 arguments, NOT sampled in a merge | ir/growtext.go printers | merge | ir/growtext.go |
| 379 | 9 | `TestACheckedFormTrappingTheWrongWayIsCaught` ir | C100 | a checked + trapping the wrong way is seen (always on) | ir/realize.go targets/llvm/lang.oro | night | targets/llvm/lang.oro ir/realize.go |
| 380 | 9 | `TestTheCalculatorAnswers` cmd/build | A100 | the calculator's nine answers, by hand | compiler lib/grammar.oro | own files | examples/num/calc.oro lib/grammar.oro |
| 381 | 9 | `TestAPageFindsItsDeadLinks` cmd/build | A70 F30 | a page finds its dead links in Chrome | compiler lib/next/web.oro host | own files | examples/page/links.oro lib/next/web.oro |
| 382 | 9 | `TestMetronomeInABrowser` cmd/build | A70 F30 | the metronome's beats in Chrome | compiler ir/js host | own files | examples/page/metronome.oro |
| 383 | 9 | `TestAServersReplyIsItsHeaders` cmd/build | F100 | reply asks a server for its headers, both triples | compiler targets/win32/winhttp.oro host | own files | examples/win/reply.oro targets/win32/winhttp.oro |
| 384 | 9 | `TestASearchSaysHowItEnded` cmd/build | F70 A30 | a search of files says how it ended, 5 patterns | targets/win32/fileapi.oro host | merge | targets/win32/fileapi.oro |
| 385 | 9 | `TestADialogIsAValue` cmd/build | A75 B25 | windows/dialog encodes two dialog templates to exact bytes on both triples; two bad styles and the raw call refused | compiler; targets/win32/dialog.oro | merge | targets/win32/dialog.oro |
| 386 | 9 | `TestADirectoryIsMirroredWithItsTimes` cmd/build | F100 | mirror.oro copies a directory with bytes, attributes and times, compared with Go's os on both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32; examples/win/mirror.oro; host | own files | examples/win/mirror.oro |
| 387 | 9 | `TestADateIsReadAsGoReadsIt` cmd/build | D60 F40 * | 900 random dates read as Go's time.Parse reads them, on go, windows, browser; seed fresh, not reduced by Sample | compiler; lib/next/calendar.oro | night | lib/next/calendar.oro |
| 388 | 9 | `TestTheSignedReadingOfAnUnsignedWordCompiles` cmd/build | A92 C8 | sigma(u) and two relatives answer right at three points on go, java, windows | compiler (ir/words.go, ir/pipeline.go) | merge | ir/words.go; ir/pipeline.go |
| 389 | 9 | `TestATableALoopCarriesIsKnown` cmd/build | A100 | two loops over tables of known state are run by staging and answer alike on five targets | eval (closed loops run by staging) | merge | eval |
| 390 | 9 | `TestWhoVouchesForACertificateIsWhoSignedIt` cmd/build | F100 | vouched.oro judges certificate chains made by Go's x509, 7 cases on both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/wincrypt.oro; examples/win/vouched.oro; host | own files | examples/win/vouched.oro; targets/win32/wincrypt.oro |
| 391 | 9 | `TestADefinitionsHeaderIsItsOwn` emit | A50 C50 | a nearer layer's definition is read under its own header; two whole loads of windows; a reader of targets, any real shadowing would show in emission | emit/target.go | own files | emit/target.go; emit/companion.go |
| 392 | 9 | `TestASignedSumIsTheGroupCompletions` cmd/build | A100 | signed sum 3^100 - 5^60 on windows prints the exact numeral | ir/limbs.go; ir/big.go; emit/biglimb.go; lib/num | merge | ir/limbs.go; ir/big.go |
| 393 | 9 | `TestAClosedBodyOwesItsAnswer` cmd/build | A55 B12 C33 | a closed body's ensure is proven once or owed at calls: one program right on 3 targets, one refused | eval/bodies.go; ir | merge | eval/bodies.go |
| 394 | 9 | `TestAFamilyIsOneDeclarationPerMember` cmd/build | A45 B15 C40 | caret-win.oro answers on both triples; a family constant outside its set is refused | ir/llvm/llvm.go; emit/target.go; targets/win32/richedit.oro | merge | emit/target.go; ir/llvm/llvm.go; examples/native/caret-win.oro |
| 395 | 9 | `TestAmountsAreAddedExactly` cmd/build | D60 F40 | amounts.oro sums 60 random amounts for each country as Go's integers do, both triples; fresh seed, not reduced by Sample; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32; examples/win/amounts.oro; host | own files | examples/win/amounts.oro |
| 396 | 9 | `TestAServersCertificateIsJudgedForAName` cmd/build | F100 | serves.oro judges a server certificate for a name, 11 cases against certificates made by Go, both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/wincrypt.oro; examples/win/serves.oro; host | own files | examples/win/serves.oro; targets/win32/wincrypt.oro |
| 397 | 9 | `TestRelationsAsSets` cmd/build | D100 * | random relations as sets (union, minus, common) against a Go model, on go, windows, browser; fresh seed, not reduced by Sample | compiler; lib/next/relation.oro | night | lib/next/relation.oro |
| 398 | 9 | `TestAConditionAskedTwiceIsOneCondition` cmd/build | A80 C20 | a condition computed twice is one term, so the claim holds; a linked list reversed in place is proven | ir/congruent.go; ir/prove.go; eval | merge | ir/congruent.go |
| 399 | 9 | `TestADLLIsAskedForWhatIsCalledInIt` cmd/build | A50 B50 * | a DLL made by clang is asked for the names called in it: 2 run, 1 built, 3 refused; nothing else sees dllasks.go fail | cmd/build/dllasks.go; emit | own files | cmd/build/dllasks.go |
| 400 | 9 | `TestASharedPlaceIsTouchedByItsSteps` cmd/build | A35 C65 | 320,000 concurrent requests on Go count to 320,000 under a step's lock, and a step that crashes gives it back | eval/step.go; targets/go/net/http; host | merge | eval/step.go |
| 401 | 9 | `TestARuleThatIsNoneIsRefusedWhereItIsWrong` cmd/build | B100 | 9 texts that are no rule are refused saying why; examples and TestRulesSayAllThatFollows run the right ones | compiler; lib/next/rules.oro | own files | lib/next/rules.oro |
| 402 | 9 | `TestAFlowNoRunTakesIsNoDenial` cmd/gen | A50 C50 | the judge does not accuse one random program (seed 880532552722) of denying itself; cmd/check ir step runs the judge on every program | ir/judge/judge.go | own files | ir/judge/judge.go |
| 403 | 9 | `TestAnXMLReaderReadsTheProgramsStream` cmd/build | A100 | XmlLite reads the program's own stream object, 4 documents on both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/xmllite.oro, ISequentialStream.oro; examples/win/outline.oro; host | own files | examples/win/outline.oro; targets/win32/xmllite.oro |
| 404 | 9 | `TestACallHasASortsPromise` cmd/gen | A35 C65 | a call of sort.by is told the promise and not the proof's steps: claims counted | eval/element.go; ir/invariant.go | merge | eval/element.go; ir/invariant.go |
| 405 | 9 | `TestAProductGrowsWithItsFactor` cmd/gen | A35 B32 C33 | 10 claims by a product growing with its factor proven, 9 one stronger refused | ir/content.go; ir/prove.go | merge | ir/content.go |
| 406 | 9 | `TestAProvenClaimGoesWithItsCall` ir | A95 C5 | a claim proven at a call is assumed in its body; hand-built IR, the time is loading windows | ir/assumed.go | merge | ir/assumed.go |
| 407 | 9 | `TestAGrammarReadBackwards` cmd/build | D100 * | 300 random texts written back by a grammar have the same tree, on go; fresh seed, not reduced by Sample | compiler; lib/grammar.oro | night | lib/grammar.oro |
| 409 | 9 | `TestAPageOfTheWebInChrome` cmd/build | F100 | the table of web questions in Chrome, whose fetch differs from Node's; TestAPageOfTheWebIsOneOnEveryHost asks the same table on three hosts, not in Chrome | compiler (js); lib/next/web; targets/browser; host | own files | lib/next/web.oro; lib/next/web |
| 410 | 9 | `TestACallThatMayOverlapHoldsWhatIsShared` cmd/build | A23 B38 C39 | what a function whose calls may overlap may hold: 7 taken, 12 refused, each refusal with its fault | ir/shared.go; eval/step.go | merge | ir/shared.go; eval/step.go |
| 411 | 8 | `TestALawIsAskedWhereItStands` cmd/gen | A65 B35 * | a law is used at whole sides: two groups proven, a monoid that need not commute refused; instance store off | ir/lawmatch.go; ir/prove.go | merge | ir/lawmatch.go |
| 412 | 8 | `TestServeServesAsGosHandlersDo` cmd/build | F100 | serve.oro answers 22 requests as Go's handlers do; emission compares its text | compiler (go); targets/go/net/http; examples/net/serve.oro, lookup.oro | own files | examples/net/serve.oro; examples/net/lookup.oro; targets/go/net/http |
| 413 | 8 | `TestEveryPortableNameRunsOnEveryHost` cmd/build | A100 | every name of os and io is called by roundtrip.oro and answers alike on go, java, windows; no step else runs it | compiler; lib/os.oro; lib/os; lib/io; targets | merge | lib/os.oro; lib/os; lib/io |
| 414 | 8 | `TestAFunctionSaysWhatItGives` cmd/gen | A30 B70 * | `ensure r ↦ _`: about 10 programs accepted, 21 refused with their reasons, in one compile each | ir/given.go; eval | merge | ir/given.go |
| 415 | 8 | `TestAComponentsWriteIsItsOwn` cmd/gen | A48 B17 C35 | a record component's write is evaluated before the place is read, 11 programs run in Node; 4 refused | core/desugar.go; eval; ir/js | merge | core/desugar.go |
| 416 | 8 | `TestAPatternsRefusals` cmd/gen | B100 | 19 bad patterns refused, each for its reason | eval; core | merge | eval; core |
| 417 | 8 | `TestGroupingAndBasesAtTheirEdges` cmd/build | F70 A30 | grouping and bases 2..36 at their edges against Go's strconv, on go, windows, js | compiler; lib/next/format.oro | own files | lib/next/format.oro |
| 418 | 8 | `TestACallIntoTheEmptySetNeverReturns` ir/llvm | A50 C50 | a call into the empty set ends its block by unreachable | emit/target.go; ir/llvm | merge | emit/target.go; ir/llvm/llvm.go |
| 419 | 8 | `TestATableANameHoldsIsCopied` cmd/build | A67 C33 | a table a name still holds is copied: three programs on go and windows | eval/eval.go; ir | merge | eval/eval.go |
| 420 | 8 | `TestAMapsLengthIsReadWhereItIsWritten` cmd/build | A100 | len of a map read before inserts, on 4 targets; gauntlet/differential/cases/map-len-order.oro:1 asks the same rule on the same 4 targets, without the call size(m) | ir (order of effects, W7); eval | merge | ir/plan; ir |
| 421 | 8 | `TestAParametersOneEndIsAssumed` ir | A95 C5 | a parameter of one end is assumed; hand-built IR, the time is loading windows | ir/assumed.go | merge | ir/assumed.go |
| 422 | 8 | `TestALockIsGivenUpOnce` cmd/gen | A33 B50 C17 | what is locked is given up once on every path: 10 accepted, 15 refused | ir/taken.go | merge | ir/taken.go; targets/win32/winbase.oro |
| 423 | 8 | `TestWhatABodyAnswersIsItsCallers` ir | A100 * | a body answering what it was given is run with storage: no fault, no leak, 4 or more small programs (guess on the count) | ir/shareanswer.go; ir/release.go; eval/bodies.go | merge | ir/shareanswer.go |
| 424 | 8 | `TestATablesPropertyIsDecided` cmd/build | A39 G50 B11 | three proven programs run on 5 targets; go, js, windows runs are repeated by TestTheExamplesAnswerAlike (cmd/build/examplesalike_test.go:82, any example that only prints); here the value is pinned, java and windows32 added, 2 refused | ir/prove.go; compiler | merge | ir/prove.go; examples/logic/sorted.oro; examples/logic/maximum.oro; examples/logic/bsearch.oro |
| 425 | 8 | `TestALengthAskedInAnAndIsKnown` cmd/gen | A40 B40 C20 | a length asked in the first arm of && is known after it, and not of \|\|, on go and windows | ir/prove.go | merge | ir/prove.go |
| 426 | 8 | `TestABufferHoldingACStringIsOne` cmd/build | A38 B12 C50 | a byte buffer known to hold a NUL is given as a C string on both triples; without the guard refused | emit/cstrbuf.go; ir/prove.go; ir/invariant.go | merge | emit/cstrbuf.go |
| 427 | 8 | `TestZonesWalksAPlacesOffsets` cmd/build | F100 | zones.oro gives a place's offsets as Go's Zone asked each half hour, 3 places; emission compares its text | compiler (go); targets/go/time; examples/os/zones.oro | own files | examples/os/zones.oro |
| 428 | 8 | `TestTheTablesOfTheNetworksAreTheOldOnes` cmd/build | F100 | routes.oro lists routes, neighbours and addresses as Windows' old tables say, both triples; depends on the machine; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/netioapi.oro, iphlpapi.oro; examples/win/routes.oro; host | own files | examples/win/routes.oro; targets/win32/netioapi.oro |
| 429 | 8 | `TestATextHoldsTheProgramsExpressions` cmd/gen | A42 B48 C10 | a notation's text holds the program's expressions: 9 texts right, 10 refused | core/written.go; core/reduce.go | merge | core/written.go |
| 430 | 8 | `TestAWordIsReadThroughItsText` cmd/build | A50 C50 | windows counts words as Go does, a word read through its text | ir/copysink.go | merge | ir/copysink.go |
| 431 | 8 | `TestTheWebProgramSpeaksToGos` cmd/build | F100 | web.oro gets pages from Go's server and serves one to Go's client, both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/winsock2.oro; examples/win/web.oro; host | own files | examples/win/web.oro; targets/win32/winsock2.oro |
| 432 | 8 | `TestAnEmptyCellHoldsNothing` eval | A50 C50 | no body of events.oro is opened again when closed on windows | ir/lent.go; eval/bodies.go | merge | ir/lent.go; eval/bodies.go |
| 433 | 8 | `TestAParametersSetIsOwedAtTheCall` cmd/build | A52 B42 C6 | a lent buffer's and a map's elements are owed at the call: 5 accepted and 500 refused, each on 4 targets | eval/logic.go | merge | eval/logic.go |
| 434 | 8 | `TestAServerKeepsWhatItSays` cmd/build | B100 | tickets.oro changed in 6 ways that sell a seat twice, each refused | ir/prove.go; eval; lib/next/server.oro; lib/next/pool.oro | merge | lib/next/server.oro; lib/next/pool.oro; examples/processes/tickets.oro |
| 435 | 8 | `TestACallbacksOptionIsItsHostsPoint` cmd/build | A30 B25 C45 | a callback over Options is given to Go's WalkDir as its host point; 4 wrong callbacks refused | emit/absent.go; eval; ir/golang | merge | emit/absent.go |
| 436 | 8 | `TestAConstantPastTheWordIsRounded` cmd/build | A70 B12 C18 | integers past the word round to F64, 4 constants on go; 2^1024 refused | ir/doubles.go | merge | ir/doubles.go |
| 437 | 8 | `TestDgstSignsWithAKeyOfAnyScheme` cmd/build | F100 | dgst.oro signs and verifies with 4 schemes against Go's crypto; emission compares its text | compiler (go); targets/go/crypto.oro; examples/crypto/dgst.oro | own files | examples/crypto/dgst.oro; targets/go/crypto.oro |
| 438 | 8 | `TestASlotReadBackHoldsAllItsUses` ir | A95 C5 | a slot read back from the IR's text holds all its uses; the time is loading windows | ir/progfunc.go | merge | ir/progfunc.go |
| 439 | 8 | `TestAPathIsItsNames` cmd/build | D100 * | 160 texts, 128 of them random, are paths or not as the test's own rule says, on go and windows; not reduced by Sample | compiler; lib/next/path.oro | night | lib/next/path.oro |
| 440 | 8 | `TestTheRungsRemainderIsKnown` cmd/build | A70 C30 | a remainder by a number of any size is known below its dividend, on 4 targets | ir/big.go; ir/interval.go | merge | ir/big.go; ir/interval.go |
| 441 | 8 | `TestATermsHostWhereIsDecided` ir | A50 C50 | lang.cat's instance proves utf8_valid of a concatenation; two loads of windows | ir/strpred.go; targets/llvm/lang.oro | merge | ir/strpred.go |
| 442 | 8 | `TestADefinitionIsNotTheTargetsRealization` cmd/build | A83 C17 | a program's definition named as a target's realization is its own, on 4 targets | emit/target.go; core | merge | emit/target.go |
| 443 | 8 | `TestAReadIsPrintedBeforeTheStoreThatFollowsIt` cmd/build | A100 * | a read is printed before the store after it, in a loop, on 4 targets; differential case read-order.oro:1 asks the same rule on the same 4, without a loop | ir/plan/plan.go | merge | ir/plan/plan.go |
| 444 | 8 | `TestAReadNamedBeforeAStore` cmd/build | A100 | a read of a product named before a store keeps what was there: 3 programs on 4 targets | eval; ir/plan | merge | eval |
| 445 | 8 | `TestASkipIsACheckedClaim` cmd/check | A25 C75 | a skip in a differential case is run and must fail for its stated reason: one right, 3 wrong skips; the harness itself is asked, not the compiler | gauntlet/differential/run.go | own files | gauntlet/differential/run.go |
| 446 | 8 | `TestAJoinOfTwoHostTypesIsAboveBoth` cmd/build | A89 B11 * | 8 joins of two host types take a type above both, run on go; one refused | ir/hostjoin.go; ir/sorts.go | merge | ir/hostjoin.go |
| 447 | 8 | `TestALoopsChoicesAreForgottenFirst` ir | A100 * | walking 16 cells written in a round takes no more than 6 times the states of 4 | ir/taken.go | merge | ir/taken.go |
| 448 | 8 | `TestATableOfTextsIsReadInALoopThatIsRun` cmd/build | A60 C40 | a claim true by its constants is no claim: a joined table of texts, 2 programs | eval/logic.go; ir/prove.go | merge | eval/logic.go |
| 449 | 8 | `TestWindowsHasTables` emit | A100 | a windows table is one pointer with its length first, three strings in the emitted text; emission sees any change of it | ir/llvm; ir/words.go; emit | merge | ir/llvm/llvm.go |
| 450 | 8 | `TestAnInlineArrayIsTheStructsOwn` cmd/build | A67 C33 | an inline array of a C struct is written and read back, 3 programs on both triples | emit/layout.go; ir/llvm/llvm.go | merge | emit/layout.go; ir/llvm/llvm.go |
| 451 | 8 | `TestTwoProcessesShareATable` cmd/build | A100 | relay.oro sums halves in two processes over shared memory, 5 sizes on both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/memoryapi.oro; examples/win/relay.oro; host | own files | examples/win/relay.oro |
| 452 | 8 | `TestAHeadersSetIsAskedOfAnObject` cmd/gen | A43 B57 * | a header's set is asked of a host object: 6 accepted, 8 refused | ir/sorts.go; eval/claim.go | merge | eval/claim.go; ir/sorts.go |
| 453 | 8 | `TestALibrarysFactsGoWithItsCopy` cmd/gen | A50 C50 | a library division's own facts go with its copy, one program on windows | ir/fit.go; ir/numbers.go | merge | ir/fit.go |
| 454 | 7 | `TestAnObjectOwesItsHeaders` cmd/gen | A15 B85 * | an object given to Go owes its methods' headers: 2 accepted, 11 refused | emit/object.go; eval/within.go | merge | emit/object.go |
| 455 | 7 | `TestRoundingIsTheSpecifications` ir | A100 | 6 rounding modes interpreted over a grid equal the specification's; every tie and sign, about 67,000 runs; no seed | ir/numbers.go | own files | ir/numbers.go |
| 456 | 7 | `TestATablesPointerIsARegions` ir/llvm | A50 C50 | a table parameter is printed nonnull, dereferenceable(8); emission sees any change of it | ir/llvm/llvm.go | merge | ir/llvm/llvm.go |
| 457 | 7 | `TestATableFilledHasItsClaimedSet` cmd/build | A55 B37 C8 | a table filled in a loop has its header's set: 3 programs on 2 targets, 5 refused | ir/invariant.go; ir/prove.go | merge | ir/invariant.go |
| 458 | 7 | `TestTodoInABrowser` cmd/build | A100 | todo.oro in Chrome adds, ticks and removes; emission compares its text | compiler (js); targets/browser; examples/page/todo.oro; host | own files | examples/page/todo.oro |
| 459 | 7 | `TestAListOfCStringsIsAPrefixCode` cmd/build | A50 B25 C25 | a list of C strings deletes both files by SHFileOperationA, literal and at run time, both triples; two bad lists refused | core/outcell.go; eval/structs.go; emit/layout.go | merge | core/outcell.go |
| 460 | 7 | `TestAMessageLeftIsReadAgain` cmd/build | A100 * | a message no arm takes is read again by the next receive, on go, browser, windows | ir/release.go; eval (processes) | merge | ir/release.go |
| 461 | 7 | `TestATableFieldsCopyIsReleased` ir | A55 C45 | a struct's table field is moved out once and released: frees counted, and hand-built IR | ir/release.go; ir/modes.go | merge | ir/release.go |
| 462 | 7 | `TestPagesOverPlainHTTP` cmd/build | A100 | five pages say what plain http lacks, in Chrome; emission compares their text | compiler (js); targets/browser; 5 examples of examples/page; host | own files | examples/page |
| 463 | 7 | `TestAModeIsKept` cmd/build | A68 B23 C9 | a place is lent once and by name: 3 right and 6 refused on go, 4 more on go, js, java | eval/claim.go | merge | eval/claim.go |
| 464 | 7 | `TestACubeIsPrintedOnWindows` cmd/build | A100 * | a word's cube is printed exactly, on windows, windows32, go | ir/limbs.go; emit/biglimb.go | merge | ir/limbs.go |
| 465 | 7 | `TestAnObjectAnswersAnother` cmd/gen | A27 B73 * | an object's method answers another of its kind: 3 programs right, 8 refused | core/maker.go; eval | merge | core/maker.go |
| 466 | 7 | `TestADirectoryIsWalkedAsGoWalksIt` cmd/build | F100 | walk.oro lists a directory as Go's WalkDir, both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/fileapi.oro; examples/win/walk.oro; host | own files | examples/win/walk.oro |
| 467 | 7 | `TestRoundTrip` ir | G64 A36 | print, read, print, verify on 14 programs; the ir step does it on every emitted program (cmd/check/ir.go:97-102 and :274), 9 of the 14 among them; the other 5 are 4 differential cases and ir/testdata/js-any-dot.oro | ir/print.go; ir/read.go; ir/verify.go | own files | ir/print.go; ir/read.go |
| 468 | 7 | `TestATheoryInstanceIsStagedByTheEvaluator` eval | A67 C33 | the double word's 16 operations staged and interpreted equal arithmetic modulo B squared, 19 values, at two widths; fixed seed | emit/doublefunc.go; eval/theory.go | merge | emit/doublefunc.go; eval/theory.go |
| 469 | 7 | `TestPrintingIsATreeOfDivisions` cmd/build | G100 * | 11 long numerals printed on windows; without its fault it is gauntlet/differential/cases/big-render.oro itself, read by radix_test.go:26, which the differential runs on windows (gauntlet/differential/run.go:393) | emit/biglimb.go; ir/limbs.go | own files | emit/biglimb.go |
| 470 | 7 | `TestTheTreesScanIsOneSwitch` cmd/gen | A20 C80 | the windows JSON tree's scan is one loop: no function `space?`, one release; emission sees a change of that text | ir/outline.go; ir/release.go; eval/factor.go | merge | ir/outline.go; ir/release.go; eval/factor.go |
| 471 | 7 | `TestATableOwnsWhatWasMovedIn` cmd/build | A83 C17 | a table made of another's texts owns its own: 2 programs, windows and windows32 as go | ir/release.go | merge | ir/release.go |
| 472 | 7 | `TestATableIsNamedBeforeItIsRead` cmd/build | A85 B15 | a table is named before it is indexed, on 4 targets; an index past the end refused | eval; core | merge | eval |
| 473 | 7 | `TestASequenceOfKeptCallsTakesTheMaximumDepth` cmd/build | A100 | 6 os calls in sequence print on windows as on go; a kept definition without a stated result | eval; lib/os; targets/win32/os.oro | merge | eval; lib/os/windows.oro |
| 474 | 7 | `TestAWayThatBreaksALawIsRefused` cmd/build | A35 B65 | 3 records are the algebra they claim, 6 are refused showing the law | ir/prove.go; lib/next/algebra.oro | merge | lib/next/algebra.oro |
| 475 | 7 | `TestWhoSignedAProgramIsSaid` cmd/build | F100 | signer.oro says who signed explorer.exe as Go reads the message, and that a changed copy is wrong, both triples; emission compares its text byte for byte (windows; windows32 is not in the sweep) | compiler (windows); targets/win32/wincrypt.oro, wintrust.oro; examples/win/signer.oro; host | own files | examples/win/signer.oro; targets/win32/wintrust.oro |
| 476 | 7 | `TestAWrapIsTheTargetsWidth` ir | A67 C33 | the interpreter wraps at the target's width; hand-built IR, the time is loading browser and go | ir/run.go | merge | ir/run.go |
| 477 | 7 | `TestANamesNumberIsWhenItCame` cmd/build | D85 B15 * | 2,500 random names numbered in order of arrival against a Go map, on go, windows, browser; fresh seed, not reduced by Sample; one refusal | compiler; lib/next/names.oro | night | lib/next/names.oro |
| 478 | 7 | `TestALoopsInvariantIsHoaresRule` cmd/build | A55 B45 | a loop's stated invariant is used, or refused as not kept: 7 programs right, 6 refused, most on go and windows | ir/invariant.go; ir/prove.go | merge | ir/invariant.go |
| 479 | 7 | `TestCorpusLowersAndVerifies` ir | G60 A40 | 14 programs verify; its comment says cmd/check's ir step does it on every program (ir.go:274); its own part is that no Go or Java value is typed `any` | ir/verify.go; ir/typing | own files | ir/verify.go |
| 480 | 7 | `TestATableReadOfAnObjectIsAWindow` cmd/gen | A62 B38 * | a table read of an object by a pure call is a window: 5 accepted, 3 refused | emit/window.go; ir | merge | emit/window.go |
| 481 | 7 | `TestSumsAreAMapsKeysInOrder` cmd/build | F100 | sums.oro adds amounts by name in either order as Go's map does, 500 lines; emission compares its text | compiler (go); examples/lines/sums.oro | own files | examples/lines/sums.oro |
| 482 | 7 | `TestALatentEffectKeepsTheCall` cmd/build | A50 C50 | A host call whose λ writes a cell is kept though its result is unread, on Go and JS. | ir/effect.go eval/ ir/golang ir/js | merge | ir/effect.go cmd/build/latent_test.go |
| 483 | 7 | `TestTheCacheIsFoldedToItsEnd` cmd/build | A30 F35 C35 | Folding the internet cache ends at 0 and counts as two raw functions do; fault removes a line of the declaration. | targets/win32/wininet.oro targets/win32/ compiler | merge | targets/win32/wininet.oro cmd/build/win32ten_test.go |
| 484 | 7 | `TestARemainderByAWordOfTheRun` cmd/build | A100 | Remainder and quotient by a divisor known only at run time, words and any size, against math/big, Go and windows. | ir/fit.go ir/big.go ir/limbs.go targets/llvm/nat.oro | merge | ir/fit.go ir/big.go cmd/build/randomring_test.go |
| 485 | 7 | `TestEqualityIsTheDiagonal` cmd/build | A50 B5 C45 | Equality at every sort answers alike on four targets; a function's and two sorts' are refused. | core eval/ ir/ emit/ ir/js ir/java | merge | core/desugar.go eval/call.go eval/eval.go emit/target.go cmd/build/eq_test.go |
| 486 | 7 | `TestAStructsSizeIsItsLayouts` cmd/gen | A50 C50 | `size(n)` of NMHDR is 24 on x86_64 and 12 on i686 in the printed copy. | emit/layout.go emit/spec.go targets/win32/ compiler | merge | emit/spec.go emit/layout.go cmd/gen/lent_test.go |
| 487 | 7 | `TestAStatementThatWritesIsAJoin` cmd/gen | A100 | n conditionals that write in a row cost n times the code, not 2ⁿ; five shapes at 2, 4, 16. | eval/join.go eval/ core/phi.go | merge | eval/join.go cmd/gen/phijoin_test.go |
| 488 | 7 | `TestAChainIsItsPoints` ir | E100 * | The release pass's memo of a point's chain changes no function's text, on roundtrip and Catalan. | ir/release.go | own files | ir/release.go ir/chain_test.go |
| 489 | 7 | `TestAnAnswerIsMovedToTheCaller` ir | A34 C66 | A remainder's answer is moved to its caller: no cell of the library's lost or freed twice, run with storage. | ir/release.go targets/llvm/nat.oro ir/limbs.go | merge | ir/release.go targets/llvm/nat.oro ir/heapcases_test.go |
| 490 | 7 | `TestWindowsSizesABooleanTableByTheByte` emit | A100 | A table of truth values is stored and indexed by the byte on windows. | ir/llvm ir/storage.go | own files | ir/llvm/ ir/storage.go emit/table_ir_test.go |
| 491 | 7 | `TestTheSplitCompilerStepRunsEveryTest` cmd/check | A50 C50 | The check's own split step runs every test of a small module, and fails when one is dropped. | cmd/check/groups.go cmd/check/ | own files | cmd/check/groups.go cmd/check/split_test.go |
| 492 | 7 | `TestAVarIsGivenAsOftenAsItIsNamed` cmd/build | A80 B20 * | A `var` named twice with no later store is sent as one value, three targets; with a later store it is refused. | ir/oncefrozen.go eval/ ir/ | merge | ir/oncefrozen.go cmd/build/messages_test.go |
| 493 | 7 | `TestAQuestionsAnswerIsItsRows` cmd/build | F100 | ODBC's text driver answers the rows a filter in Go picks. | targets/win32/sql.oro targets/win32/sqlucode.oro examples/win/query.oro compiler host | own files | targets/win32/sql.oro targets/win32/sqlucode.oro examples/win/query.oro cmd/build/win32programs_test.go |
| 494 | 7 | `TestAPolynomialIdentityIsDecided` cmd/gen | A20 B30 C50 | Polynomial identities proven, wrong ones refused; and the search's size counted. | ir/prove.go ir/content.go presburger/ | merge | ir/prove.go presburger/ cmd/gen/lemma_test.go |
| 495 | 7 | `TestATableLentIsWrittenWhole` cmd/build | A95 B5 * | A table reassigned inside a function a host calls is written into the storage lent, on Go, JS and windows. | eval/object.go eval/ ir/ | merge | eval/object.go cmd/build/lentwhole_test.go |
| 496 | 7 | `TestAStatingTargetsFormsAreStated` cmd/gen | A60 C40 | A target's operations and equality are what it states, not found by a name; no program compiled. | emit/target.go ir/plan/plan.go targets/ | merge | emit/target.go ir/plan/plan.go cmd/gen/statedforms_test.go |
| 497 | 7 | `TestAHandleIsAHostTypeAndItsFailureANiche` cmd/build | A45 B30 C25 | A handle is its own kind; a failed call's handle is 'none; three programs on two triples, wrong uses refused. | eval/claim.go emit/retract.go targets/win32/ ir/ | merge | emit/retract.go eval/claim.go examples/native/note-win.oro cmd/build/handle_test.go |
| 498 | 7 | `TestATableKeepsAWordOfARoundsTable` cmd/build | A75 C25 | A table that outlives the round that lent it a word holds its own copy. | ir/share.go ir/release.go | merge | ir/share.go cmd/build/nextrepairs_test.go |
| 499 | 7 | `TestANumeralReadIsAWordsHoweverItsSumIsWritten` cmd/build | A92 B8 * | A number read digit by digit is in 0..999 however its sum is written; one more is refused. | ir/trip.go ir/prove.go | merge | ir/trip.go cmd/build/numbase_test.go |
| 500 | 7 | `TestAFalseAtSaysOnlyWhatTheRefusalNames` cmd/gen | B70 C30 | A refusal's `false at:` names only the program's variables. | ir/known.go ir/prove.go | merge | ir/known.go cmd/gen/known_test.go |
| 501 | 7 | `TestAReadOfATreeStandsWhereItIsWritten` cmd/build | F100 | Reads of a go/ast tree before and after a change answer as the same calls in Go. | targets/go/go/ast.oro compiler host | own files | targets/go/go/ast.oro targets/go/go/parser.oro cmd/build/gotree_test.go |
| 502 | 7 | `TestRandomGuards` cmd/build | D100 * | D: 9 random programs of guards (4 Go, 4 browser, 1 windows) against their meaning, 3 by day (planted.Sample); fault: 12 fixed. | ir/ core eval/ | night | ir/decidedguards.go ir/words.go cmd/build/randguards_test.go |
| 503 | 7 | `TestAMapsTableGrowsWithItsContents` cmd/build | A35 C65 | A map grown from 16 slots answers on windows as on Go. | ir/maps.go targets/llvm/ | merge | ir/maps.go cmd/build/grow_test.go |
| 504 | 7 | `TestWhatACertificateSaysOfItsKey` cmd/build | F100 | A certificate's uses, dates and extension read through wincrypt, of certificates Go makes; both triples. | targets/win32/wincrypt.oro compiler host | own files | targets/win32/wincrypt.oro cmd/build/win32fourteen_test.go |
| 505 | 7 | `TestAnInstanceItsContractDoesNotProveIsInlined` ir | A100 * | A library function not provable under its own sets is inlined and the program accepted; two faults held on to reach the case. | ir/limbs.go targets/llvm/nat.oro | merge | ir/limbs.go ir/factoring_test.go |
| 506 | 7 | `TestTheLimbsHoldASignedSetByTheGroupCompletion` emit | A100 | A claim above the word, signed or not, is a limb table on windows: only the result's type is read. | eval/ ir/limbs.go ir/shift.go | own files | ir/limbs.go emit/decision_ir_test.go |
| 507 | 7 | `TestAZeroMadeIsFreed` ir | A100 | One found random loop (seed 908388619332) leaves no cell unreleased. | targets/llvm/nat.oro ir/release.go | merge | targets/llvm/nat.oro ir/heapcases_test.go |
| 508 | 7 | `TestASecretIsShownToItsWordAlone` cmd/build | F30 A70 | What dpapi hides is shown to the same word by either triple, to no other, and not changed. | targets/win32/dpapi.oro examples/win/secret.oro compiler host | own files | targets/win32/dpapi.oro examples/win/secret.oro cmd/build/win32five_test.go |
| 509 | 7 | `TestANotationSaysWhatItsGrammarExpected` cmd/gen | A25 B75 * | A notation's refusal says what its grammar expected, four texts. | lib/grammar.oro ir/run.go eval/ | merge | ir/run.go lib/grammar.oro cmd/gen/notationtext_test.go |
| 510 | 7 | `TestTheLogsAreWevtutils` cmd/build | F100 | The event logs and their counts are wevtutil's. | targets/win32/winevt.oro examples/win/logs.oro compiler host | own files | targets/win32/winevt.oro examples/win/logs.oro cmd/build/win32nine_test.go |
| 511 | 7 | `TestAPairLeavesForTheIntegers` cmd/build | A45 C55 | An unsigned word held as two digits on JavaScript leaves for BigInt where it cannot compute; four targets, one answer. | ir/pairs.go ir/words.go ir/js | merge | ir/pairs.go cmd/build/pairsel_test.go |
| 512 | 7 | `TestACrashInABodyEndsItsProcess` cmd/build | A85 C15 | A crash inside a separately compiled body ends its process alone; three targets. | eval/bodies.go ir/ lib/ | merge | eval/bodies.go examples/processes/total.oro cmd/build/onebody_test.go |
| 513 | 7 | `TestAPowersClaimAboveTheWordIsDecided` ir | A75 B25 | n^41 and n^k are proven in a claim above the word on three targets; one past it refused. | ir/interval.go ir/pow.go | merge | ir/interval.go ir/pow_test.go |
| 514 | 7 | `TestAnObjectsCountIsItsOwners` cmd/build | A100 | Each reference to a COM object is given back once, by the object's own count; both triples. | targets/win32/shobjidl_core.oro targets/win32/com.oro ir/release.go eval/ | merge | targets/win32/com.oro targets/win32/IUnknown.oro ir/release.go cmd/build/com_test.go |
| 515 | 7 | `TestACallsResultIsTakenApartWhereItIsMade` cmd/build | A100 | A host call's or a buffer's product is taken apart where it is made; Go, Java, windows, refused in the browser. | eval/call.go eval/ ir/ | merge | eval/call.go cmd/build/apartform_test.go |
| 517 | 7 | `TestASignatureIsWhatPowerShellSays` cmd/build | F100 | WinVerifyTrust says of three files what PowerShell says. | targets/win32/wintrust.oro examples/win/signed.oro compiler host | own files | targets/win32/wintrust.oro examples/win/signed.oro cmd/build/win32six_test.go |
| 518 | 6 | `TestCmpComparesOnEveryHost` cmd/build | A60 C40 | examples/io/cmp.oro compares files alike on Go, Java and windows; and ReadAt's `ensure` is believed. | lib/os.oro ir/interval.go targets/ | merge | examples/io/cmp.oro lib/os.oro cmd/build/portable_test.go |
| 519 | 6 | `TestAnUnreadClaimIsOwedAtEverySize` cmd/gen | A45 B55 | A parameter's range past int64 is owed even if the body never reads it; seven kinds, true and false. | core eval/claim.go ir/prove.go | merge | eval/claim.go cmd/gen/unreadclaim_test.go |
| 520 | 6 | `TestAnEmptySlotsStorageIsItsOwn` cmd/build | A100 | A variant's empty table slot owns its storage: windows answers as Go, three shapes. | eval/place.go ir/release.go ir/maps.go | merge | ir/release.go cmd/build/emptyslot_test.go |
| 521 | 6 | `TestTheFewestParentheses` cmd/build | D95 A5 * | D: 1,000 random trees, whole in every run (not planted.Sample): written with the fewest parentheses, by trying every choice. | lib/grammar.oro | own files | lib/grammar.oro cmd/build/grammarall_test.go cmd/build/testdata/grammar_fewest.oro |
| 522 | 6 | `TestHashInABrowser` cmd/build | F60 A40 | The browser's own SHA-256, by the page, is Go's. | examples/page/hash.oro targets/browser targets/js compiler host | own files | examples/page/hash.oro cmd/build/page_hash_test.go |
| 523 | 6 | `TestAQuestionOfTwoWordsIsNotSearchedFor` ir | E50 C50 | No loop's invariants are searched for a question two words already answer: a count of work, not an answer. | ir/fit.go ir/prove.go | own files | ir/fit.go ir/prove.go ir/fitterm_test.go |
| 524 | 6 | `TestTheCounterInABrowser` cmd/build | A100 | The counter page, clicked in Chrome, shows its count; three starts of Chrome. | examples/page/counter.oro ir/js targets/browser host | own files | examples/page/counter.oro cmd/build/kept_test.go |
| 525 | 6 | `TestAFileIsSignedBesideIt` cmd/build | F100 | A detached signature is right by Go's x509, wrong once the file changes, no key left behind. | targets/win32/wincrypt.oro examples/win/sealed.oro compiler host | own files | targets/win32/wincrypt.oro examples/win/sealed.oro cmd/build/win32thirteen_test.go |
| 526 | 6 | `TestAMapStandsAroundAJump` cmd/build | A100 | A map made in a loop's arm is that pass's; three targets. | eval/place.go eval/ ir/ | merge | eval/place.go cmd/build/mapjump_test.go |
| 527 | 6 | `TestAnAllocationsSizeIsAnObligation` ir | A50 B50 | An allocation past the target's longest table, or perhaps negative, is refused; Go and Java. | ir/decide.go ir/interval.go | merge | ir/decide.go ir/require_test.go |
| 528 | 6 | `TestAFailedTrialIsRemembered` cmd/gen | E100 * | A definition tried whole and failed is remembered: the second compile tries none. A count of work. | ir/theorem.go | own files | ir/theorem.go cmd/gen/trial_test.go |
| 529 | 6 | `TestATraversalAndAStackFoldOneTree` cmd/build | A100 | A walk by the host and one by a stack print the same totals of one tree, on Go. | examples/os/tree.oro examples/os/du.oro targets/go compiler | own files | examples/os/du.oro examples/os/tree.oro cmd/build/absent_test.go |
| 530 | 6 | `TestABufferLentToAStatementIsGivenBack` cmd/build | A100 * | A thousand buffers lent to a host's statement are given back: the heap holds no more. | ir/modes.go ir/release.go | merge | ir/modes.go cmd/build/lentstatement_test.go |
| 531 | 6 | `TestADroppedValuesRangeIsDecidedOnTheIR` cmd/build | A100 | `ignore(os.WriteFile(…))` compiles and runs on windows. | ir/ lib/os.oro targets/win32/os.oro | own files | cmd/build/setclaim_test.go |
| 532 | 6 | `TestAPiIsJustifiedByItsBranch` ir | C100 | C (its subject is the verifier): five false π's written into dot's IR are each refused by W6. | ir/verify.go | own files | ir/verify.go ir/ir_test.go |
| 533 | 6 | `TestARoundingOntoAFloatIsOne` cmd/build | A95 B5 | Rounding onto a float once is the float's own operation, 295 answers against Go's float32, three targets. | ir/format.go targets/ | merge | ir/format.go ir/doubles.go cmd/build/format_test.go |
| 534 | 6 | `TestACellsTableIsItsOwn` cmd/build | A50 C50 | A table in a cell a Go function writes is a copy; three shapes of json.Unmarshal. | eval/call.go ir/ | merge | eval/call.go cmd/build/celltable_test.go |
| 535 | 6 | `TestNoonInGreenwichElsewhere` cmd/build | F100 | Eight time zones at two noons are Go's; a day that is none is none. | targets/win32/timezoneapi.oro examples/win/zones.oro compiler host | own files | targets/win32/timezoneapi.oro examples/win/zones.oro cmd/build/win32four_test.go |
| 536 | 6 | `TestAReadOfALiteralTableIsItsEntries` cmd/gen | A25 B60 C15 | A read of a literal table is in the hull of the entries its index reaches; claims that omit one refused. | ir/interval.go ir/fit.go | merge | ir/interval.go cmd/gen/intdecimal_test.go |
| 537 | 6 | `TestARefusalNamesWhatEndedItsFact` cmd/gen | B100 * | A refusal names the store or call that ended its fact, thirteen programs, five of them with nothing to name. | ir/ended.go | merge | ir/ended.go ir/prove.go cmd/gen/ended_test.go |
| 538 | 6 | `TestASegmentIsLentToADefinition` cmd/build | A60 B25 C15 | A segment `b[lo:hi]` lent to a definition writes its places; its claims are owed; four targets. | eval/eval.go eval/place.go ir/ | merge | eval/eval.go eval/call.go cmd/build/segdef_test.go |
| 539 | 6 | `TestAModOfTheUnsignedWordIsItsRemainder` cmd/gen | A50 C50 | `mod` of an unsigned word is the target's `%`; by 2^64 the mask; Go and windows. | ir/fuse.go ir/words.go | merge | ir/fuse.go cmd/gen/randomfound_test.go |
| 540 | 6 | `TestAMapIsReadAtAnyKey` cmd/build | A85 C15 | A map read at a key past the word is 'none; four targets. | ir/readkey.go | merge | ir/readkey.go cmd/build/readkey_test.go |
| 541 | 6 | `TestATargetsDefinitionNamesItsSiblingBare` cmd/build | A50 B25 C25 | `fileapi.search` counts files by pattern; the raw calls behind it are refused as the target's own. | core/reduce.go targets/win32/fileapi.oro | merge | core/reduce.go targets/win32/fileapi.oro cmd/build/winscope_test.go |
| 543 | 6 | `TestACommandsProcessesAreTraced` cmd/build | F100 | A command's processes, their libraries and ends, by the debugger's functions; a crash told as such. | targets/win32/debugapi.oro examples/win/traced.oro compiler host | own files | targets/win32/debugapi.oro targets/win32/minwinbase.oro examples/win/traced.oro cmd/build/win32twelve_test.go |
| 544 | 6 | `TestAComparisonTheFactsDecideIsItsValue` ir | A34 C66 | A comparison the facts decide against a negative constant is its value. | ir/words.go ir/decidedguards.go | merge | ir/words.go ir/decided_test.go |
| 545 | 6 | `TestAFoldHasItsLaws` cmd/gen | A35 B65 * | Laws of a fold over any monoid are proven, false ones and ill-made logic functions refused. | core/reduce.go eval/logic.go ir/spec.go ir/prove.go | merge | eval/logic.go ir/spec.go cmd/gen/foldlaw_test.go |
| 546 | 6 | `TestWhatIsKnownAfterAnArmThatEnds` cmd/gen | A60 B15 C25 | After an arm that ends, the other arm's fact is known; seven true on three targets, six false. | eval/join.go ir/ | merge | eval/join.go cmd/gen/afterone_test.go |
| 547 | 6 | `TestARoundingsObligationsAreDecided` ir | A45 B55 | A decimal rounding's obligations are decided: nine true programs, nine false, each refusal's reason. | ir/numbers.go | merge | ir/numbers.go ir/numbers_test.go |
| 548 | 6 | `TestAProductIntoItsSum` ir | A100 * | s + a·k is one multiply-accumulate of the library, right against math/big, storage given back. | ir/limbs.go targets/llvm/nat.oro ir/release.go | merge | ir/limbs.go targets/llvm/nat.oro ir/muladd_test.go |
| 549 | 6 | `TestLLVMsFloatingOperationsAnswer` cmd/build | F100 | Every floating operation of LLVM declared is called and answers as Go's math or IEEE 754, two triples; an uncalled declaration is an error. | targets/llvm/floating.oro host | own files | targets/llvm/floating.oro cmd/build/floating_test.go |
| 550 | 6 | `TestProxyAnswersAsGosDoes` cmd/build | F100 | The proxy example answers as Go's reverse proxy, twelve requests. | targets/go/net/http/httputil.oro examples/net/proxy.oro compiler host | own files | targets/go/net/http/httputil.oro examples/net/proxy.oro cmd/build/proxy_test.go |
| 551 | 6 | `TestAClaimAboveTheWordIsDecided` cmd/build | A55 B25 C20 | Claims above the word are proven exactly (50!, bit operators) or refused. | ir/interval.go ir/fit.go presburger/ | merge | ir/interval.go presburger/ cmd/build/claimabove_test.go |
| 552 | 6 | `TestAFileIsHeldByWhoOpenedIt` cmd/build | F100 | Who holds a file open is this process while it does, and nobody after. | targets/win32/restartmanager.oro examples/win/holders.oro compiler host | own files | targets/win32/restartmanager.oro examples/win/holders.oro cmd/build/win32nine_test.go |
| 553 | 6 | `TestATupleIsSaidByWhatItIs` cmd/gen | A20 B80 * | A refusal says a tuple by its sets, eight programs. | eval/claim.go core/ | merge | eval/claim.go cmd/gen/tuplesaid_test.go |
| 554 | 6 | `TestToneInABrowser` cmd/build | A60 F40 | The page's tone, packed as WAV, is the sine the test computes. | examples/page/tone.oro targets/browser host | own files | examples/page/tone.oro cmd/build/page_media_test.go |
| 555 | 6 | `TestAProcessIsToldWithThoseItStarted` cmd/build | F100 | A process and its child are told in order with the memory Windows says. | targets/win32/tlhelp32.oro targets/win32/psapi.oro examples/win/family.oro compiler host | own files | targets/win32/tlhelp32.oro targets/win32/psapi.oro examples/win/family.oro cmd/build/win_family_test.go |
| 556 | 6 | `TestTheRunWithStorageFindsWhoHasAWord` ir | A50 C50 | C (its subject is the storage run): three ownership faults, W11 unasked, are each seen by it. | ir/share.go ir/release.go ir/heaprun_test.go | own files | ir/share.go ir/release.go ir/heapwords_test.go |
| 557 | 6 | `TestTheReportNamesEveryOperation` cmd/gen | A50 C50 | The report names every operation held exactly and where a derived one came from. | ir/exact.go ir/ | merge | ir/exact.go cmd/gen/report_test.go |
| 558 | 6 | `TestANamesAddressesAreGos` cmd/build | F100 | A name's addresses are Go's resolver's; four literal addresses in full. | targets/win32/ws2tcpip.oro examples/win/lookup.oro compiler host | own files | targets/win32/ws2tcpip.oro targets/win32/winsock2.oro examples/win/lookup.oro cmd/build/win32five_test.go |
| 559 | 6 | `TestALengthIsMadeAgainOnlyWhereItsTableLives` ir | A50 C50 | An outlined block is handed a length, not a table freed before it, on IR written by hand. | ir/outline.go | own files | ir/outline.go ir/outlinelen_test.go |
| 560 | 6 | `TestAGenericTypeIsGos` cmd/build | F100 | Generic instantiation, its error, hash and Eval answer as go/types does. | targets/go/go/types.oro compiler host | own files | targets/go/go/types.oro cmd/build/gotypes_test.go |
| 561 | 6 | `TestReflectWritesNoTable` cmd/build | A50 C50 | No reflect call writes a table of the program's; the fault puts Go's own Index in the declaration. | targets/go/reflect.oro compiler | own files | targets/go/reflect.oro cmd/build/golib_reflect_test.go cmd/build/testdata/golib-reflect/tables.oro |
| 562 | 6 | `TestTheServicesAreWhatScSays` cmd/build | F100 | The running services and one's settings are what sc says. | targets/win32/winsvc.oro examples/win/services.oro compiler host | own files | targets/win32/winsvc.oro examples/win/services.oro cmd/build/win32nine_test.go |
| 563 | 6 | `TestTheLogicIsErased` cmd/gen | A25 B25 C50 | What only the logic reads is not printed: msort has two tables and five loops; a wrong merge is refused. | ir/prune.go ir/prove.go | merge | ir/prune.go examples/logic/msort.oro cmd/gen/logicerased_test.go |
| 564 | 6 | `TestADivisorKnownNotToBeZero` cmd/build | A55 B45 * | A divisor is not 0 by its `where` or a guard; four wrong ones refused. | ir/numbers.go | merge | ir/numbers.go cmd/build/quotient_test.go |
| 565 | 6 | `TestALoopComputesItsSpec` cmd/gen | A40 B45 C15 | A loop computes its recursive spec (sum, Horner, Fibonacci); five wrong steps refused. | ir/spec.go ir/content.go ir/prove.go | merge | ir/spec.go ir/content.go cmd/gen/lemma_test.go |
| 566 | 6 | `TestWordsInABrowser` cmd/build | A100 | Words marked in a page, in Chrome, seven searches and back. | examples/page/words.oro ir/js targets/browser host | own files | examples/page/words.oro cmd/build/page_dom_test.go |
| 567 | 6 | `TestAProgramHasNoAddresses` cmd/build | B75 A15 C10 | Sixteen programs that would use an address are refused, by name; one that stays runs. | core/address.go eval/claim.go | merge | core/address.go cmd/build/address_test.go |
| 568 | 6 | `TestAKeyOfKeysIsTheMaps` cmd/build | A50 C50 | A key read out of keys(m) is the map's while it lives, on windows. | ir/share.go ir/release.go | merge | ir/share.go cmd/build/owned_test.go |
| 569 | 6 | `TestWhatACallTakes` cmd/gen | A15 B65 C20 | What a host call takes may not be read after; eight uses and four ill declarations. | emit/taken.go ir/taken.go | merge | emit/taken.go ir/taken.go cmd/gen/lock_test.go |
| 570 | 6 | `TestAWalkStaysWhereOneCanGet` cmd/gen | A50 B50 | A theorem of lib/next/reach, asserted, proves a claim that is refused without it. | lib/next/reach.oro ir/prove.go | own files | lib/next/reach.oro cmd/gen/nextrelate_test.go |
| 571 | 6 | `TestTheSizeDialKeepsTheVerdict` eval | A50 C50 | A program refused when generalized is compiled specialized: the size dial changes no verdict. | eval/compile.go ir/outline.go | merge | eval/compile.go examples/num/ledger.oro eval/outline_test.go |
| 572 | 6 | `TestASizeIsAClaim` cmd/build | A75 B5 C20 | An allocation's size the intervals do not bound is asked of the prover; one it cannot prove refused. | ir/fit.go | merge | ir/fit.go cmd/build/nextrepairs_test.go |
| 573 | 6 | `TestALengthIsNotReadAfterItsTable` cmd/build | G100 | G: tale.oro built and run on windows says 58 distinct words: docs/book/28-words.md:94 (`run windows …/tale.oro`, its whole output, :106) asks it in the book step. | ir/outline.go ir/release.go | own files | docs/book/code/words/tale.oro cmd/build/class_test.go |
| 574 | 6 | `TestRandomBitTermsAnswer` cmd/gen | D70 A15 C15 | D: 40 terms (16 fixed seeds and 24 fresh) at a few points on JavaScript against ℤ; a merge draws all 40, no planted.Sample. | ir/fuse.go ir/pairs.go ir/plan/plan.go ir/js core eval/ | night | ir/fuse.go ir/pairs.go ir/plan/plan.go cmd/gen/randombits_test.go |
| 575 | 6 | `TestWhatAKeptFunctionWritesEndsAWindow` cmd/build | A100 * | A window read after a function the host kept has written is refused; a length read before stays. | ir/statename.go | merge | ir/statename.go cmd/build/keptfn_test.go |
| 576 | 6 | `TestABodyIsGivenAPartOfAKnownLength` cmd/build | A35 C65 | A part of a struct's table given to a body has its length: the program stands with bodies apart. | eval/structs.go eval/bodies.go | merge | eval/structs.go eval/bodies.go cmd/build/bodykinds_test.go |
| 577 | 6 | `TestLinesFoldedAreTheFontFilesWidths` cmd/build | F100 | Lines folded by gdi32's measure are the font file's widths, three faces. | targets/win32/wingdi.oro examples/win/fold.oro compiler host | own files | targets/win32/wingdi.oro examples/win/fold.oro cmd/build/win_fold_test.go |
| 578 | 6 | `TestALogsEventsAreWevtutils` cmd/build | F100 | A log's events are wevtutil's, three questions. | targets/win32/winevt.oro examples/win/events.oro compiler host | own files | targets/win32/winevt.oro examples/win/events.oro cmd/build/win32six_test.go |
| 579 | 6 | `TestALocalesWaysAreWindows` cmd/build | F100 | French's months and pictures, and every locale name, are Windows'. | targets/win32/winnls.oro examples/win/ways.oro compiler host | own files | targets/win32/winnls.oro examples/win/ways.oro cmd/build/win32five_test.go |
| 580 | 6 | `TestSeveralServersAreHeardAsTheySpeak` cmd/build | A60 F40 | Several servers are heard in the order they speak; one's end ends no other. | targets/win32/winsock2.oro examples/win/gather.oro compiler | own files | targets/win32/winsock2.oro examples/win/gather.oro cmd/build/win32six_test.go |
| 581 | 6 | `TestAFileReadIsReleasedByItsOwnLayout` cmd/build | A45 C55 | A file of 8,191 bytes read on windows is given back by its own layout. | ir/storage.go ir/release.go | merge | ir/storage.go cmd/build/files_test.go |
| 582 | 6 | `TestAClaimReadsARecordsField` cmd/gen | A50 B50 | A claim reads a record parameter's field, six places, each a true and a false program. | core/decl.go eval/claim.go ir/prove.go | merge | eval/claim.go cmd/gen/fieldclaim_test.go |
| 583 | 6 | `TestChartInABrowser` cmd/build | A100 | Bars drawn in Chrome are as high as their numbers. | examples/page/chart.oro ir/js targets/browser host | own files | examples/page/chart.oro cmd/build/page_chart_test.go |
| 584 | 6 | `TestAMapsCapacityIsAClaimOnLen` cmd/build | A70 B30 | A map within its capacity answers, past it is refused; Go and windows. | ir/maps.go ir/invariant.go core/cell.go | merge | ir/maps.go ir/invariant.go cmd/build/capacity_test.go |
| 585 | 6 | `TestTheLanguagesSortTakesATableOfAnyLength` cmd/gen | A100 * | The library's sort of a table of any length compiles on four targets, with no BigInt on JavaScript. | ir/relate.go core/desugar.go lib/sort.oro | merge | ir/relate.go lib/sort.oro cmd/gen/sort_test.go |
| 586 | 6 | `TestALentBufferIsNoalias` cmd/build | B25 A75 * | A buffer lent twice to one call is refused, and a lent buffer is printed `noalias`. | eval/place.go ir/llvm | merge | eval/place.go ir/llvm/ cmd/build/noalias_test.go |
| 587 | 6 | `TestWhatIsUncoveredIsAskedOfEachPoint` cmd/build | D50 F50 | D: 12 random pages of boxes a triple, fixed seed 7, whole every run: Windows' regions leave the points each point says. | targets/win32/wingdi.oro examples/win/uncovered.oro compiler host | own files | targets/win32/wingdi.oro examples/win/uncovered.oro cmd/build/win_uncovered_test.go |
| 588 | 6 | `TestAProcessIsMadeOfItsFiles` cmd/build | F100 | A process's files are its program and ntdll. | targets/win32/imagehlp.oro examples/win/loaded.oro compiler host | own files | targets/win32/imagehlp.oro examples/win/loaded.oro cmd/build/win32five_test.go |
| 589 | 6 | `TestLoopsInsideLoopsAreNotAPower` ir | E100 * | The bodies one analysis evaluates grow slowly with loops nested two to eight deep: a count of work. | ir/goeson.go ir/interval.go | own files | ir/goeson.go ir/goeson_test.go |
| 590 | 6 | `TestTheTriplesRuntimeDivides` cmd/build | A70 C30 | On i686 the language's own 64-bit division answers as Go's, edges and 300,000 pairs. | lib/rt/i686.ll lib/rt/i686.oro targets/windows32 ir/llvm | own files | lib/rt/i686.ll emit/target.go cmd/build/runtime_test.go |
| 591 | 6 | `TestCertfieldsPrintsWhatACertificateHas` cmd/build | F100 | Every field of a certificate, by reflect in the language, is Go's own walk's. | examples/crypto/certfields.oro targets/go/reflect.oro compiler host | own files | examples/crypto/certfields.oro targets/go/reflect.oro cmd/build/certfields_test.go |
| 592 | 6 | `TestARoundedQuotientIsEveryTargets` cmd/build | A85 C15 | A quotient rounded with either sign answers alike on four targets. | ir/numbers.go | merge | ir/numbers.go cmd/build/quotient_test.go |
| 593 | 6 | `TestTypesMadeAreGos` cmd/build | F100 | Types a program makes print, hash and measure as go/types'. | targets/go/go/types.oro compiler host | own files | targets/go/go/types.oro cmd/build/gotypes_test.go |

**In the time table and no longer in the tree**, 12 entries, 360 s: `TestTheAnalysisMemoChangesNoFact` (ir, 76), `TestALoopsIntegersGoRound` (cmd/gen, 65), `TestTheEntailmentMemoChangesNoAnswer` (ir, 53), `TestARegionsRecordNamesItsAllocator` (cmd/build, 38), `TestAReleaseFreesByItsRecord` (cmd/build, 38), `TestTinyRetroPadsWindow` (cmd/build, 27), `TestAnUnfoldingIsAFunctionOfItsDefinition` (cmd/build, 19), `TestTheLimbLibraryChecksAsATheory` (emit, 13), `TestTinyRetroPadsGoTo` (cmd/build, 10), `TestTheNumeralsOfAnyLengthCheckAsATheory` (emit, 9), `TestEachFaultFailsItsWitness` (ir, 7), `TestTinyRetroPadsDocument` (cmd/build, 6).

## The waste, by what it would save

Of each test, what I would change. "Still caught when due" means that the fault is planted when the test's file, or the file that declares the fault, changes, and each night. The seconds are estimates, and two rows
may count one thing: 21 and 58, 258 and the four it names.

| # | saves, s | of | test | the change, and whether its fault is still caught |
|---|---|---|---|---|
| 2 | 250 | 385 | `TestTheLibrarysExamplesAnswerAlike` | the emission step has already compiled the same 14 programs on the same targets: give the test that text (`.check/emitted`) and only build and run it, and only where it differs from the baseline, ~250 s (guess: compiling is most of it); no fault here |
| 4 | 200 | 277 | `TestTheExamplesAnswerAlike` | as test 2: the emission step compiled these 144 already; build and run its text, only where it differs from the baseline, ~200 s (guess); the fault keeps its own two compiles, so it is still caught |
| 7 | 125 | 192 | `TestATreesEffectIsNoLessThanItsCodes` | walks every program in a merge: `sampleOf` as its neighbours use, ~125 s; its fault (off here) is seen in a program of its own **Done: its draw cut.** |
| 14 | 120 | 132 | `TestAResidueIsNoValueToRelate` | only one of the 25 terms was wrong: write that term as a small program, ~120 s; its fault is caught by that same term |
| 11 | 90 | 156 | `TestWhatIsAskedIsAnswered` | all 30 in a merge: planted.Sample(30), ~90 s (guess: the four builds stay); a fault here, off, has its own function **Done: its draw cut.** |
| 17 | 80 | 118 | `TestHowAKindEndsIsItsModules` | each case writes a layer of its own and so loads windows afresh, 18 times: put the wrong modules on a small target, ~80 s (guess); what is refused is a rule of the loader, so the same |
| 5 | 75 | 260 | `TestABrokenContainerIsRefused` | the whole library is copied and compiled once for each of four modules though the copy is the same: one control, ~75 s; the six refusals are untouched |
| 1 | 70 | 418 | `TestARadixSortIsProven` | the unchanged program is examples/logic/cards.oro, which the emission step compiles and whose proof counts it compares on four targets: drop that compile, ~70 s (guess, one of five proofs); the refusals keep their own check of the reason |
| 6 | 70 | 251 | `TestTheLoadMemoChangesNoEmission` | under the fault stop at the first difference, ~70 s (guess); still caught, since the first difference is what the test asks for |
| 25 | 63 | 81 | `TestRandomProgramsAnswer` | only seeds 102 and 113 serve a fault that still exists: drop the other ten, ~28 s, and planted.Sample(16) of the new, ~35 s more; the fault is still caught by the two seeds **Done: its draw cut.** |
| 16 | 60 | 128 | `TestCompilesBesideEachOther` | three programs × three targets × 2, of which eratosthenes is the slow one: a cheaper program with a loop, ~60 s (guess); PlantAliasWritesShared should still be seen (guess) |
| 22 | 50 | 94 | `TestWhatAMessageHoldsIsGivenBack` | 33 programs built one by one: one program with a case a function, ~50 s (guess); each case's count is printed apart, so a fault still names its case |
| 37 | 50 | 67 | `TestTheMeetIsAntitone` | `meet` is asked of the four sets and again of three of them, and loads every target of each: keep the first answers and load each target once, ~50 s (guess); no fault |
| 21 | 48 | 95 | `TestWhatALibrarysFitTakesIsSo` | it builds the same steps as test 58 and drops the error: one pass asks both, ~48 s; 58's fault kept as it is |
| 33 | 47 | 71 | `TestTheEvaluatorsRelevanceIsUsages` | the corpus is walked again for each of two faults, in every merge: planted.Due, ~47 s; still caught when due **Done: its faults ask now.** |
| 62 | 47 | 47 | `TestKNStarsInstancesByTheEvaluator` | these 25 are among those test 32 asks of the same function (eval/theorycheck_test.go:34-42, eval/theory_test.go:254): only when its faults are due, ~47 s; the faults, off here, stay in it |
| 8 | 45 | 186 | `TestTheContainersAreWhatTheyAreSaidToBe` | the wrong version is planted in every merge: behind planted.Due, ~45 s; still caught when its file changes and each night **Done: its faults ask now.** |
| 19 | 40 | 101 | `TestTheStatisticsAreExact` | the three changed copies in every merge: planted.Due, ~40 s; still caught when stat.oro or its test changes and each night **Done: its faults ask now.** |
| 30 | 40 | 73 | `TestATermOfTheRingIsItsValue` | all 25 in a merge: planted.Sample(25), ~40 s (guess) **Done: its draw cut.** |
| 12 | 35 | 143 | `TestTheSieveOfTruthValuesIsProven` | its two mistakes are those of test 23 written over booleans (guess): keep one, ~35 s; the fault is planted on the true program |
| 24 | 35 | 84 | `TestEachFaultFailsItsWitness` | `go test` links the package again for each of 21: build each test program once, ~35 s (guess) |
| 67 | 30 | 43 | `TestARecordIsAResultBesideOthers` | 48 builds of small programs: one program a target, ~30 s; no fault |
| 74 | 25 | 39 | `TestCheckedStopsOnEveryTarget` | 36 builds of nine programs: one program that takes the case as its argument, as test 31 does, ~25 s; the fault on the same program |
| 258 | 25 | 13 | `TestEveryTargetHasTheLanguagesConstructs` | loads whole targets for one lookup; with 264 289 345 377 one test, one load: guess ~25 s for the five (LoadTarget is memoized within a process, so less where they share one); no fault |
| 99 | 22 | 30 | `TestADoubleOfAnIntegerOnJavaScript` | 30 builds: one program a target, ~22 s; the fault is refused by the same program |
| 86 | 20 | 34 | `TestALibrarysFactsAreOfItsSets` | loads every target and uses the first: load that one, ~20 s (guess); no fault here |
| 68 | 19 | 43 | `TestAProductIsAMapsValue` | the two as one program, ~12 s; the fault behind planted.Due, ~7 s; both still seen when due **Done: its faults ask now.** |
| 23 | 18 | 93 | `TestTheSieveIsProven` | the unchanged program is examples/logic/eratosthenes.oro, compiled and its counts compared by the emission step: drop it, ~18 s |
| 82 | 18 | 36 | `TestATableOfTextsInAMessageIsGivenBack` | 16 builds: one program a target with a case a function, ~18 s (guess) |
| 102 | 18 | 29 | `TestACallThroughAnAddressSaysWhatItReads` | seven loads of windows, one a wrong module: a small target, ~18 s (guess) |
| 113 | 18 | 27 | `TestATablesGrowthHoldsOfEveryRun` | all 60 in a merge: planted.Sample(60), ~18 s; the fault is off here **Done: its draw cut.** |
| 118 | 18 | 25 | `TestRandomResiduesAnswer` | the 5 fixed serve the faults alone: only when due, ~18 s; still caught when due **Done: its draw cut.** |
| 157 | 18 | 18 | `TestTheContainerProgramsAnswerAlike` | TestTheExamplesAnswerAlike (cmd/build/examplesalike_test.go:51, 82) already builds and runs the same three on go, js, windows and compares them with each other: put the three wanted lines there and drop this, ~18 s (whole test); no fault here |
| 170 | 16 | 18 | `TestEachFaultChangesItsCorpusWitness` | any one file's change runs all 18: run only the witnesses whose fault's file changed, ~12 s; it links cmd/oro again where oroExe (cmd/build/shared_test.go:62) keeps one a process, ~4 s; every fault still caught at night |
| 56 | 15 | 49 | `TestASymbolTheCodeGeneratorNeedsIsADLLs` | the fault in every merge: planted.Due, ~8 s; examples/num/heron.oro on go and js is built by test 4 too: windows alone, ~7 s **Done: its faults ask now.** |
| 60 | 15 | 48 | `TestTheProgramsOfProcesses` | on go, js and windows the emission step compiled the six: as test 4, ~15 s (guess) |
| 88 | 15 | 34 | `TestAMessageAPacketAndAnEngineAreGivenUp` | 11 whole programs compiled for one refusal each: cut them down to the functions that hold the thing, ~15 s (guess); each states its reason |
| 92 | 15 | 32 | `TestAMessageHoldsATableOfNumbersPastTheWord` | 28 builds: one program a target, ~15 s (guess) |
| 106 | 15 | 28 | `TestEveryCorpusFileReadsInJ` | its own comment says the gate compiles them; the examples are compiled by the emission step, the chapters by the book step: read only lib/ and targets/ files no program uses, ~15 s (guess); no fault |
| 114 | 15 | 26 | `TestALoopsIntegersGoRound` | the 20 fixed serve the faults alone: run them only when due, ~15 s; still caught when due **Done: its draw cut.** |
| 69 | 14 | 41 | `TestARationalOfAnySize` | the two wrong copies behind planted.Due like the third, ~14 s; still caught when due **Done: its faults ask now.** |
| 89 | 14 | 33 | `TestTablesInOrder` | the wrong copies behind planted.Due, ~14 s; still caught when due **Done: its faults ask now.** |
| 122 | 14 | 25 | `TestTheFoldsLaws` | the wrong copies in every merge: planted.Due, ~14 s; still caught when due **Done: its faults ask now.** |
| 187 | 14 | 16 | `TestAMapsKeysAreReleasedWithIt` | keysSrc is compiled clean three times: once, ~2.7 s; the 8 faults are in every run: behind planted.Due, ~11 s; all still caught when due **Done: its faults ask now.** |
| 227 | 14 | 14 | `TestASquareIsPolarizations` | put the clean run behind planted.Due with the fault, ~13.5 s in a merge that does not plant it; the fault caught when due |
| 230 | 14 | 14 | `TestASpelledRealizationIsCaught` | not behind planted.Due: ~13.5 s of an ordinary merge; caught when due **Done: its faults ask now.** |
| 115 | 13 | 26 | `TestAScalarIsHeldWhereItsRangeIs` | the fault in every merge: planted.Due, ~13 s; still caught when due **Done: its faults ask now.** |
| 119 | 12 | 25 | `TestABlockIsGivenBackOnce` | the fault in every merge: planted.Due, ~12 s; still caught when due **Done: its faults ask now.** |
| 133 | 12 | 23 | `TestTheBooksFindings100And101` | four of the five are built and run by test 4 (cmd/build/examplesalike_test.go:51), which compares hosts with each other: put the wanted answers there, ~12 s; its comment names faults that no longer exist |
| 167 | 12 | 18 | `TestABodyAnswersNoDigits` | guess: a small program in place of vouched.oro (a whole Win32 program compiled three times), ~12 s; the faults must be seen to show on it first |
| 178 | 12 | 17 | `TestAFileIsCompressedAndRestored` | winRunWith builds squeeze.oro anew for each of 5 files on 2 triples, 10 builds of 2 programs (win_sums_test.go:12): build once with sysExe, ~12 s; no fault here |
| 204 | 12 | 15 | `TestATargetsCPUIsInItsModule` | guess: the time is the load of a whole second windows target to read one attribute; a target file of three lines asks the same, ~12 s; fault caught |
| 26 | 11 | 81 | `TestAKeyThatChangesIsFollowed` | the wrong copies in every merge: planted.Due, ~11 s; still caught when due **Done: its faults ask now.** |
| 64 | 11 | 45 | `TestTheRealizationsByTheEvaluator` | crc32 and words on windows are the emission step's: ~11 s; the faults are on other programs |
| 152 | 11 | 20 | `TestTheBitOperationsAreSound` | the 4,000 fixed draws find nothing new a second time: planted.Sample and planted.Seed, ~3 s; TestARuleHoldsAtItsCorners (ir/corners_test.go:124) asks the same law of and, or, xor, mod, shl, shr at other intervals, so the small ones could go from [-6,6] to [-4,4], ~8 s; no fault here |
| 215 | 11 | 15 | `TestAFoldSaysWhyItEnded` | the four planted cases first build clean what the big program has asked already, and all four plant in every run, each a copy and reload of targets: planted.Due for the whole loop, ~11 s; caught when due **Done: its faults ask now.** |
| 352 | 11 | 10 | `TestALoopLeavesWhatItDoesNotWrite` | the true programs in one per target, 16 builds to 2 ~5 s; faults ask all 14 with no stop at the first found ~6 s when due; still caught |
| 130 | 10 | 23 | `TestAnObjectOfTheProgramsOwn` | one program, ~10 s; no fault |
| 132 | 10 | 23 | `TestALineSaidAnswersNothing` | the prints of one target in one program, ~10 s; no fault |
| 356 | 9.7 | 10 | `TestTheCalibrationIsStable` | two whole calibrations on a P-core, and without ORO_QUIET only > 0 is asked: skip unless ORO_QUIET or quiet.go changed ~9.7 s; no fault |
| 121 | 9.0 | 25 | `TestAResultInASetOfNumbersIsOwed` | 12 right programs, 12 builds: one program, ~9 s; the fault is a refusal of its own |
| 146 | 9.0 | 20 | `TestAJoinOfReadsPutInATableIsCopied` | the fault in every merge: planted.Due, ~9 s; still caught when due **Done: its faults ask now.** |
| 188 | 9.0 | 16 | `TestAFalseRangeIsNotBelieved` | no planted.Sample: 3 functions in a merge (its floor of 50 asked lowered to match), ~9 s |
| 223 | 9.0 | 14 | `TestOrdersOfProgramsDrawn` | no planted.Sample: hold 4 in a merge, ~9 s; no fault here |
| 243 | 9.0 | 13 | `TestNoProgramOfHostCallsReachesTheVerifier` | no planted.Sample: 37 in a merge, ~9 s; the faults are of the eleven, caught |
| 311 | 9.0 | 11 | `TestEveryValueIsInsideItsFact` | planted.Sample(40) ~2 s; the fault runs 120 programs with no stop at the first found ~7 s; still caught |
| 392 | 8.9 | 9 | `TestASignedSumIsTheGroupCompletions` | comment promises a planted fault the body does not plant; the two values could be two inputs of gauntlet/differential/cases/big-sign.oro, asked on 4 targets; ~8.9; no faults **Done: mended.** |
| 174 | 8.5 | 17 | `TestTwoSegmentsOfOneBuffer` | whether two parts are apart is decided before the triple: the 15 cases on windows, two on windows32, ~6 s; four faults in every run: planted.Due, ~2.5 s; all faults are on windows and still caught **Done: its faults ask now.** |
| 297 | 8.5 | 11 | `TestTheBitOperationsAboveTheWordRun` | four of five builds are the differential's cases, the same functions and inputs on four targets: keep the `mod` program, on go ~8.5 s; its faults are gone, none lost |
| 420 | 8.3 | 8 | `TestAMapsLengthIsReadWhereItIsWritten` | the faults its comment names are no longer planted (an empty tail after Due): add size(m) and the last length to map-len-order.oro and delete; ~8.3; no fault lost **Done: mended.** |
| 46 | 8.0 | 58 | `TestAListIsReversedInPlace` | the control under no fault is the first compile again, ~8 s; the faults are untouched |
| 96 | 8.0 | 31 | `TestAFactIsKeptOnce` | compiles examples/native/dot.oro and throws it away, and loads every target for one: ~8 s; its fault is on the step it keeps |
| 190 | 8.0 | 16 | `TestTheRunWithStorageFindsTheFaultsOfOwnership` | two faulty compiles in every run: planted.Due, ~8 s **Done: its faults ask now.** |
| 192 | 8.0 | 16 | `TestAProgramOfFilesIsRefusedInAPage` | which target lacks files/host is one fact, and js is glued under browser: the four examples on browser alone, `alone` on all three, ~8 s; no fault here |
| 242 | 8.0 | 13 | `TestANegationOfADoubleIsOne` | five programs of one line each: one printing the five, 12 of 15 builds, ~8 s; the fault is of the first alone, asked apart, caught |
| 328 | 8.0 | 10 | `TestAWrittenDeclarationsRow` | eleven loads of a target: one module of eleven functions, one load ~8 s; no fault |
| 348 | 8.0 | 10 | `TestAPoolAnswersEachPieceOnce` | six library faults without planted.Due ~6 s, planted.Sample(12) ~2 s; still caught when due **Done: its faults ask now.** |
| 406 | 8.0 | 9 | `TestAProvenClaimGoesWithItsCall` | needs one declared call of the target, not all of windows: a small target, or beside others where the load is shared; ~8 (guess); fault still caught |
| 421 | 8.0 | 8 | `TestAParametersOneEndIsAssumed` | as 406: a small target or a shared load; ~8 (guess); still caught |
| 197 | 7.5 | 16 | `TestTheCountriesAreTheRegistrys` | two faults in every run, each a copy and reload of all targets: planted.Due, ~7.5 s **Done: its faults ask now.** |
| 201 | 7.5 | 16 | `TestEveryNodeHasItsLine` | the fault reads the whole corpus a second time, in every run: planted.Due, or ten files, ~7.5 s; caught by the first file **Done: its faults ask now.** |
| 438 | 7.5 | 8 | `TestASlotReadBackHoldsAllItsUses` | as 406: a small target or a shared load; ~7.5 (guess); still caught |
| 469 | 7.3 | 7 | `TestPrintingIsATreeOfDivisions` | return where the fault is not due; ~7.3 in a merge that does not edit it; still caught at night |
| 81 | 7.0 | 36 | `TestAStructsLayoutIsTheCCompilers` | the fault in every merge: planted.Due, ~7 s; still caught when due **Done: its faults ask now.** |
| 127 | 7.0 | 24 | `TestRandomTermsAnswerOnGoAndWindows` | the 8 fixed serve no fault any more: ~7 s **Done: its draw cut.** |
| 161 | 7.0 | 18 | `TestTheHostsSystemPackagesDoWhatTheyAreSaidTo` | guess: the 8 accepted programs as two (one per head) save 6 go builds, ~7 s; no fault here |
| 200 | 7.0 | 16 | `TestABlockAnswersFunctionsOverItsCell` | staging answers this before the target: all 12 on go, three on browser and windows, 18 of 37 builds, ~7 s; the fault is on go, caught |
| 202 | 7.0 | 16 | `TestWhoIsAllowedIsIcaclss` | allowed.oro is built a third time unchanged to ask of a missing file: use the first, ~3 s; the fault in every run: planted.Due, ~4 s **Done: its faults ask now.** |
| 221 | 7.0 | 15 | `TestNarrowIsSound` | TestARuleHoldsAtItsCorners asks narrowIV's law of the same six relations (ir/corners_test.go:124, cornerRels) at the words' ends: small intervals [-4,4] here, ~7 s |
| 229 | 7.0 | 14 | `TestAWindowProcedureReadsWhatItIsLent` | the 8 refusals on windows alone, one on windows32, ~4 s; the faults, two with a linked cmd/oro, in every run: planted.Due, ~3 s **Done: its faults ask now.** |
| 257 | 7.0 | 13 | `TestWhatAHostKeepsIsAliveAtTheEnd` | each fault runs 12 seeds with no stop at the first found: stop there ~7 s; both still caught |
| 375 | 7.0 | 9 | `TestATermPastItsHostDomainIsCaught` | guess: its own load and instance; joined to 351 ~7 s; still caught |
| 379 | 7.0 | 9 | `TestACheckedFormTrappingTheWrongWayIsCaught` | guess: joined to 366 ~7 s; still caught |
| 391 | 7.0 | 9 | `TestADefinitionsHeaderIsItsOwn` | a small target of two layers in place of all of windows; ~7 (guess); fault still caught |
| 479 | 7.0 | 7 | `TestCorpusLowersAndVerifies` | ask `any` in the ir step, of every program, keep the 5 the sweep lacks in TestRoundTrip, and delete; ~7; no faults |
| 488 | 7.0 | 7 | `TestAChainIsItsPoints` | BY DAY IT ASKS NOTHING: with the faults off it compiles both programs once and `continue`s before comparing (chain_test.go), so its 7 s buy only that a function reached ownership. Put planted.Due at the top and skip, or planted.Nightly(ir/release.go): 7 s; the comparison is unchanged at night. Both compiles are also made by others (roundtrip by the emission step) **Done: mended.** |
| 210 | 6.5 | 15 | `TestTheFileIsItsTextsPrint` | three of four faults are in every run: planted.Due, ~6.5 s **Done: its faults ask now.** |
| 296 | 6.5 | 11 | `TestTheSecondStagingDecidesNothing` | jsonfmt factored unplanted twice ~1.5 s; faults unconditional: planted.Due ~5 s; still caught when due **Done: its faults ask now.** |
| 506 | 6.5 | 7 | `TestTheLimbsHoldASignedSetByTheGroupCompletion` | the answers are TestASignedSumIsTheGroupCompletions' and the differential's, by its own comment (emit/decision_ir_test.go:264); what it alone asks is the printed type, which the emission baseline of examples/big holds byte for byte. Could go into that test: 6.7 s |
| 531 | 6.3 | 6 | `TestADroppedValuesRangeIsDecidedOnTheIR` | its fault is gone: the block after planted.Due is empty (setclaim_test.go), so nothing shows it can fail, and what is left, a dropped host result, is in many programs of the sweep: restore a fault or delete, 6.3 s **Done: mended.** |
| 140 | 6.0 | 21 | `TestTheTasksAreTasklists` | the fault in every merge: planted.Due, ~6 s; a busy loop of 3 s that a shorter one would do **Done: its faults ask now.** |
| 195 | 6.0 | 16 | `TestAFunctionGivenToAHostAnswersSeveral` | 8 go builds of one-line programs: one program printing the eight, ~6 s; fault caught as before |
| 217 | 6.0 | 15 | `TestTheUnsignedTransfersAreTheResidueMap` | TestARuleHoldsAtItsCorners (ir/corners_test.go:124, "u64+" to "u64%", u64-of, int-of-u64) asks the same law at the words' ends: small intervals [-4,4] here, ~6 s |
| 225 | 6.0 | 14 | `TestAConstantInAClaimsCopyIsItsValue` | staging answers it before the target: 6 on go, one on each other, 10 of 20 builds, ~6 s; it plants no fault though its comment names one **Done: mended.** |
| 234 | 6.0 | 13 | `TestGuardsOverTheIntegers` | nine faults and two more are in every run: planted.Due, ~6 s **Done: its faults ask now.** |
| 282 | 6.0 | 12 | `TestAnEnsureNamesAComponent` | four true programs in one per target, 16 builds to 4 ~5 s; false ones on go alone ~1 s; still caught |
| 287 | 6.0 | 11 | `TestUUIDsAreMadeAndRead` | winRun/winRunWith build at each call, 6 builds of 2 programs: build once, run thrice ~6 s; no fault |
| 292 | 6.0 | 11 | `TestAnEntryIsOfItsTablesKind` | the rule comes before any target: all on go, two on the others ~6 s; still caught on go |
| 317 | 6.0 | 11 | `TestATableOfNumerals` | 5 of 6 faults unconditional: planted.Due ~6 s; still caught when due **Done: its faults ask now.** |
| 323 | 6.0 | 10 | `TestAListSaysHowItEnded` | faults unconditional, 2 target copies and 4 builds: planted.Due ~6 s; still caught when due **Done: its faults ask now.** |
| 353 | 6.0 | 10 | `TestWhichTextsAreWrittenInPlace` | each form its own compile, by a process: all forms as exports of one file ~6 s; still caught |
| 472 | 6.0 | 7 | `TestATableIsNamedBeforeItIsRead` | the fault its comment names is no longer planted (empty tail after Due); the program could be a differential case; ~6; no fault lost **Done: mended.** |
| 476 | 6.0 | 7 | `TestAWrapIsTheTargetsWidth` | the loads are the whole time: beside others that share them; ~6 (guess); still caught |
| 443 | 5.8 | 8 | `TestAReadIsPrintedBeforeTheStoreThatFollowsIt` | put the loop in read-order.oro, keep the browser alone here for the fault: 4 builds to 1; ~5.8; still caught (browser) |
| 573 | 5.7 | 6 | `TestALengthIsNotReadAfterItsTable` | its own comment says the fault it was written for is now witnessed in ir's TestALengthIsMadeAgainOnlyWhereItsTableLives, and it plants nothing (t.Parallel): delete, 5.7 s; nothing uncaught |
| 171 | 5.5 | 18 | `TestACallbackOverATable` | the js program is compiled twice, the second for `lastCode` alone: read it in the loop, ~1.5 s; four faults in every run: behind planted.Due, ~4 s **Done: its faults ask now.** |
| 450 | 5.5 | 8 | `TestAnInlineArrayIsTheStructsOwn` | three programs are one main (6 builds to 2) and faults planted without planted.Due, so every merge pays them: ~3 + ~2.5; faults use the font part, still caught at night **Done: its faults ask now.** |
| 470 | 5.5 | 7 | `TestTheTreesScanIsOneSwitch` | faults planted without planted.Due, so every merge pays them (3 of 4 compiles of tree.oro): behind Due; ~5.5; still caught at night **Done: its faults ask now.** |
| 137 | 5.0 | 22 | `TestWhoADirectoryHasIsWritten` | the fault in every merge: planted.Due, ~5 s; still caught when due **Done: its faults ask now.** |
| 219 | 5.0 | 15 | `TestASignedQuotientOfEIsTheMagnitudes` | the fault is in every run, on all three programs: planted.Due and one program, ~5 s; caught **Done: its faults ask now.** |
| 228 | 5.0 | 14 | `TestAVariantsTagIsNoOthers` | a clash of two variants is refused while staging: 10 on go, one on each other, 36 compiles, ~5 s; its faults are on go, caught |
| 232 | 5.0 | 14 | `TestAQuestionIsLeft` | the pursued half is in every run: planted.Due, ~5 s **Done: its faults ask now.** |
| 268 | 5.0 | 12 | `TestACellWrittenInACallbackOnEveryTarget` | 4 faults unconditional: planted.Due ~5 s; still caught when due **Done: its faults ask now.** |
| 284 | 5.0 | 12 | `TestAnExitsComponentIsEvaluated` | the rule is the evaluator's, before any target: nine on go, one each on java and browser ~5 s; no fault |
| 291 | 5.0 | 11 | `TestAGoalDisequalityIsItsAtom` | fault unconditional: planted.Due ~5 s; still caught when due **Done: its faults ask now.** |
| 303 | 5.0 | 11 | `TestATargetIsFreed` | fault unconditional: planted.Due ~5 s; still caught when due **Done: its faults ask now.** |
| 335 | 5.0 | 10 | `TestATableAClaimNamesIsTheCalls` | the claims on go, one true one on the others ~5 s; still caught on go |
| 336 | 5.0 | 10 | `TestATableOfTablesIsReadAtItsRowsWidth` | four programs in one per target, 16 builds to 4 ~5 s; still caught |
| 341 | 5.0 | 10 | `TestAFormatIsAsked` | seven programs built one by one: one program ~5 s; the faults use others, still caught |
| 343 | 5.0 | 10 | `TestAConstantsNumeralIsAConstant` | 13 compiles: four expressions as four exports of one file ~5 s; fault unconditional; still caught **Done: its faults ask now.** |
| 384 | 5.0 | 9 | `TestASearchSaysHowItEnded` | five programs that differ in a string: one program, 5 builds to 1 ~5 s; no fault |
| 388 | 5.0 | 9 | `TestTheSignedReadingOfAnUnsignedWordCompiles` | three programs on three targets are one main with three loops: 9 builds to 3; ~5; the fault (compiled on go) is still caught, its program part of the same source |
| 389 | 5.0 | 9 | `TestATableALoopCarriesIsKnown` | its comment says the residual program is two prints, so the target is not asked: go and browser are enough (5 builds to 2); ~5; no faults |
| 444 | 5.0 | 8 | `TestAReadNamedBeforeAStore` | three programs are one main: 12 builds to 4; ~5; no faults |
| 446 | 5.0 | 8 | `TestAJoinOfTwoHostTypesIsAboveBoth` | 8 programs built and run: the seven that share a head are one main; ~5; the faults compile four sources, unchanged |
| 486 | 5.0 | 7 | `TestAStructsSizeIsItsLayouts` | compiles all of examples/native/listview-win.oro four times for one number: a ten-line program with one copy of NMHDR, and the fault on one triple behind planted.Due, ~5 s; caught. The unplanted x86_64 half is also held by the emission baseline **Done: its faults ask now.** |
| 559 | 5.0 | 6 | `TestALengthIsMadeAgainOnlyWhereItsTableLives` | no program compiled: the 5.8 s are loading windows whole (guess); a target of a few operations would do, ~5 s |
| 494 | 4.9 | 7 | `TestAPolynomialIdentityIsDecided` | the wrong cube is refused five times (once in the table, `rows` twice, `asked` twice): rows(nil) and asked(nil) are one run read twice, ~1.2 s; the table's case is that run too, ~1.2 s; the two counters' faults are not behind planted.Due, ~2.5 s; all caught **Done: its faults ask now.** |
| 467 | 4.7 | 7 | `TestRoundTrip` | keep the 5 the sweep does not have; ~4.7; no fault planted here |
| 267 | 4.5 | 12 | `TestAnIntermediatePastEIsTheIntegersOwn` | `volume` on go compiled twice ~1 s; 4 faults unconditional: planted.Due ~3.5 s; still caught when due **Done: its faults ask now.** |
| 290 | 4.5 | 11 | `TestACaseOverAChoiceIsDecidedInItsArms` | 9 faults unconditional: planted.Due ~4.5 s; still caught when due **Done: its faults ask now.** |
| 305 | 4.5 | 11 | `TestALentBuffersEnsure` | the true bodies in one program per target, 8 builds to 2 ~4 s; `after` built twice ~0.5 s; an empty `if`; no fault |
| 312 | 4.5 | 11 | `TestAWindowsExportsIntegersAreCs` | 4 plants of one switch, unconditional: one, under planted.Due ~2.5 s; windows32 on one of each ~2 s; still caught **Done: its faults ask now.** |
| 473 | 4.5 | 7 | `TestASequenceOfKeptCallsTakesTheMaximumDepth` | comment promises a cost measured and a fault, neither in the body: roundtrip.oro run by TestEveryPortableNameRunsOnEveryHost (cmd/build/portable_test.go:18) covers most of the first program; ~4.5 for it (guess) **Done: mended.** |
| 489 | 4.5 | 7 | `TestAnAnswerIsMovedToTheCaller` | two faults not behind planted.Due, ~4.5 s; caught **Done: its faults ask now.** |
| 511 | 4.3 | 7 | `TestAPairLeavesForTheIntegers` | eight faults, each a JS compile and a run, not behind planted.Due: ~3.5 s; the main program on Java too, whose pair this is not, ~0.8 s; caught **Done: its faults ask now.** |
| 143 | 4.0 | 21 | `TestTheSchedulerPlansAFile` | the browser's program is compiled once a file: once, ~4 s |
| 196 | 4.0 | 16 | `TestTheRecordsAreNslookups` | the fault in every run copies and reloads all targets: planted.Due, ~4 s **Done: its faults ask now.** |
| 224 | 4.0 | 14 | `TestTheHopsAreTracerts` | the fault in every run copies and reloads all targets: planted.Due, ~4 s **Done: its faults ask now.** |
| 254 | 4.0 | 13 | `TestAStructsFieldsAreClaimed` | the 7 true uses in one program ~4 s; no fault |
| 256 | 4.0 | 13 | `TestAVoiceIsG711s` | fault unconditional (targets copied, a third build): planted.Due ~4 s; still caught when due **Done: its faults ask now.** |
| 262 | 4.0 | 12 | `TestATableOfWordsIsTheTableOfTheirSegments` | segWordsSrc built on Go twice ~1 s; two faults unconditional: planted.Due ~3 s; still caught when due **Done: its faults ask now.** |
| 275 | 4.0 | 12 | `TestAQuotientIsExact` | 4 faults unconditional: planted.Due ~4 s; still caught when due **Done: its faults ask now.** |
| 333 | 4.0 | 10 | `TestTheParallelDifferentialStillFails` | guess: go and js alone instead of four targets ~4 s; still caught |
| 367 | 4.0 | 9 | `TestAWindowEnds` | 7 faults unconditional and linked by Go: gen and planted.Due ~4 s; still caught when due **Done: its faults ask now.** |
| 402 | 4.0 | 9 | `TestAFlowNoRunTakesIsNoDenial` | the fault is the judge's and not the compiler's, yet the program is compiled a second time: judge the same .ir twice; ~4; still caught |
| 410 | 4.0 | 9 | `TestACallThatMayOverlapHoldsWhatIsShared` | 31 compiles each start the compiler as a process that loads Go's target anew (genOut, shared_test.go:35): compile in this process as cmd/gen's surfaceGen does; ~4; faults set by variable, still caught |
| 418 | 4.0 | 8 | `TestACallIntoTheEmptySetNeverReturns` | faults planted without planted.Due, so every merge pays them: behind Due; ~4; still caught at night **Done: its faults ask now.** |
| 426 | 4.0 | 8 | `TestABufferHoldingACStringIsOne` | faults planted without planted.Due, so every merge pays them (4 compiles): behind Due; ~4; still caught at night **Done: its faults ask now.** |
| 430 | 4.0 | 8 | `TestAWordIsReadThroughItsText` | faults planted without planted.Due, so every merge pays them (2 builds of windows): behind Due; ~4; still caught at night **Done: its faults ask now.** |
| 436 | 4.0 | 8 | `TestAConstantPastTheWordIsRounded` | 4 constants are 4 programs built and run: one program of four prints; ~4; fault asked of 2^70 alone, still caught |
| 483 | 4.0 | 7 | `TestTheCacheIsFoldedToItsEnd` | the unchanged program is built a third time for x86_64 only to see whether the cache holds something (the loop already ran it: keep its answer), ~1.5 s; and the fault (a copy of all targets) is not behind planted.Due, ~2.5 s more by day; fault still caught **Done: its faults ask now.** |
| 485 | 4.0 | 7 | `TestEqualityIsTheDiagonal` | its five faults (four builds) are not behind planted.Due, ~3 s; PlantDiagonalDerivedEverywhere on Java asks what Go's already does (guess: the derived term is one for both), ~1 s; caught **Done: its faults ask now.** |
| 499 | 4.0 | 7 | `TestANumeralReadIsAWordsHoweverItsSumIsWritten` | five spellings built and run on Go and windows: what is asked is a proof, the same on both. One built and run on each, the other four compiled only (no host build): ~4 s; both faults are asked on Go by compiling, still caught |
| 532 | 4.0 | 6 | `TestAPiIsJustifiedByItsBranch` | dot is compiled five times (plant compiles anew each time, by cmd/oro as a program): compile once and clone, ~4 s; all five still caught |
| 571 | 4.0 | 6 | `TestTheSizeDialKeepsTheVerdict` | the fault is not behind planted.Due; the whole ledger for one call of num.decimal(x, 2): a small program, ~4 s; caught (guess) **Done: its faults ask now.** |
| 589 | 4.0 | 6 | `TestLoopsInsideLoopsAreNotAPower` | only the count at eight is asserted: the depths two to seven are logged, fourteen compiles where two do: ~4 s; the fault (five deep) still caught |
| 441 | 3.9 | 8 | `TestATermsHostWhereIsDecided` | faults planted without planted.Due, so every merge pays them: behind Due; ~3.9; still caught at night **Done: its faults ask now.** |
| 456 | 3.7 | 7 | `TestATablesPointerIsARegions` | faults planted without planted.Due, so every merge pays them: behind Due; ~3.7; still caught at night **Done: its faults ask now.** |
| 463 | 3.7 | 7 | `TestAModeIsKept` | the 4 accepted programs are one main (12 builds to 3), and 2 faults without Due; ~3 + ~0.7; still caught at night **Done: its faults ask now.** |
| 154 | 3.5 | 19 | `TestTheStoreAnswersAsACompileFromNothing` | the unedited text is compiled fresh 7 times (`answer(text, false)` in the loop, edited_test.go:11 on): once, ~3.5 s of 34 compiles; the fault still caught |
| 158 | 3.5 | 18 | `TestWhatAHostWroteIsNoZero` | the Go build asks nothing of a rule about windows' buffer: drop it, ~3.5 s; fault caught (windows) |
| 160 | 3.5 | 18 | `TestTheStepRunsWhatReadsTheEdit` | the faulty run asks one edit of the test that hides alone, but first runs all three again: only TestHides, ~3.5 s; fault caught |
| 249 | 3.5 | 13 | `TestABufferWrittenInAnOrderedHost` | the js program is built twice, the second for `lastCode` alone: read it in the loop, ~1.5 s; two faults in every run: planted.Due, ~2 s **Done: its faults ask now.** |
| 394 | 3.5 | 9 | `TestAFamilyIsOneDeclarationPerMember` | faults planted without planted.Due, so every merge pays them: behind Due; ~3.5; caught at night or when the file is edited **Done: its faults ask now.** |
| 435 | 3.5 | 8 | `TestACallbacksOptionIsItsHostsPoint` | faults planted without planted.Due, so every merge pays them (5 compiles): behind Due; ~3.5; still caught at night **Done: its faults ask now.** |
| 482 | 3.5 | 7 | `TestALatentEffectKeepsTheCall` | fault planted in every run, not behind planted.Due: gate it; ~3.5 s; still caught at night **Done: its faults ask now.** |
| 503 | 3.5 | 7 | `TestAMapsTableGrowsWithItsContents` | two faults not behind planted.Due, two windows compiles, one of them linked and run, ~3.5 s; caught **Done: its faults ask now.** |
| 159 | 3.0 | 18 | `TestARegionLeavesWhatIsOutsideAsItWas` | the 25 random programs are the same seeds 0..24 each run, not drawn by planted.Sample: 6 fresh ones in a merge, ~3 s; the fault keeps its 25 |
| 206 | 3.0 | 15 | `TestAProductStandsWhereARecordDoes` | guess: the 6 rewritten for the browser are asked by staging; two of them there, ~3 s |
| 251 | 3.0 | 13 | `TestATableAnObjectKeepsIsWrittenThroughIt` | the true programs each their own Go build: one program ~3 s; faults still caught |
| 252 | 3.0 | 13 | `TestAProgramIsRunInAnotherOrder` | guess: program `two` compiled 5 times, a new oro run each; build once ~3 s; no fault |
| 293 | 3.0 | 11 | `TestAWordReadOutlivesItsPlace` | guess: the programs joined in one per target, 12 builds to 2 ~3 s; still caught |
| 300 | 3.0 | 11 | `TestWhatAHostSaysOfADoubleIsKnown` | four programs in one, 4 builds to 1 ~3 s; the fault then by a compile a case, still caught |
| 306 | 3.0 | 11 | `TestAnAbsentPointIsTheZero` | two faults unconditional: planted.Due ~3 s; still caught when due **Done: its faults ask now.** |
| 326 | 3.0 | 10 | `TestAnObjectsFactOutlivesACallThatCannotReachIt` | the true cases are linked by Go and never run, 7 links: gen ~3 s; the targets copied whole for one file; still caught |
| 339 | 3.0 | 10 | `TestAClaimComputesNothing` | the fault asked six times, once is enough ~3 s; still caught |
| 400 | 3.0 | 9 | `TestASharedPlaceIsTouchedByItsSteps` | the kept-lock fault waits its whole patience of 4s to be called stuck: 1s; ~3; still caught (guess: the healthy run ends inside it, else use 2s) |
| 415 | 3.0 | 8 | `TestAComponentsWriteIsItsOwn` | faults planted without planted.Due, so every merge pays them (8 of 23 compiles): behind Due; ~3; caught at night or when edited **Done: its faults ask now.** |
| 419 | 3.0 | 8 | `TestATableANameHoldsIsCopied` | three programs are one main: 6 builds to 2; ~3; faults are compiled on go, each on its own source, still caught |
| 424 | 3.0 | 8 | `TestATablesPropertyIsDecided` | leave js and windows to the other: 16 builds to 10; ~3; no faults are planted, though its comment says so **Done: mended.** |
| 425 | 3.0 | 8 | `TestALengthAskedInAnAndIsKnown` | the claim is proven before any target matters: go alone; ~3; fault still caught (go) |
| 445 | 3.0 | 8 | `TestASkipIsACheckedClaim` | 4 cases on all 4 targets, 16 builds: the wrong skips need the skipped target and one other (run.go -targets, if it allows it); ~3 (guess); each still caught |
| 461 | 3.0 | 7 | `TestATableFieldsCopyIsReleased` | faults planted without planted.Due, so every merge pays them (one whole compile): behind Due; ~3; still caught at night **Done: its faults ask now.** |
| 493 | 3.0 | 7 | `TestAQuestionsAnswerIsItsRows` | where no driver is installed the test builds both programs and then skips (guess: it is here for one word size only); ask for the driver first, ~3 s |
| 524 | 3.0 | 6 | `TestTheCounterInABrowser` | one page with the three click lists in one start of Chrome, and the half second's sleep: ~3 s; TestAKeptFunctionsStateIsTheEntryPoints asks the state in Node |
| 530 | 3.0 | 6 | `TestABufferLentToAStatementIsGivenBack` | both triples: the rule is ir/modes.go's, one for both; i686 asks the same, ~3 s; the fault is on x86_64 |
| 539 | 3.0 | 6 | `TestAModOfTheUnsignedWordIsItsRemainder` | two faults on two targets not behind planted.Due, ~3 s; caught **Done: its faults ask now.** |
| 544 | 3.0 | 6 | `TestAComparisonTheFactsDecideIsItsValue` | two faults not behind planted.Due, ~3 s; caught **Done: its faults ask now.** |
| 547 | 3.0 | 6 | `TestARoundingsObligationsAreDecided` | - (18 compiles by a program started each time; one instance of cmd/oro asked of all would save ~3 s, guess) |
| 560 | 3.0 | 6 | `TestAGenericTypeIsGos` | two programs of go/types, this and TestTypesMadeAreGos, one file, one library: one program of both, ~3 s (guess; the build is the cost) |
| 561 | 3.0 | 6 | `TestReflectWritesNoTable` | the fault copies all of targets/go and builds again in every run, not behind planted.Due: ~3 s; caught at night **Done: its faults ask now.** |
| 581 | 3.0 | 6 | `TestAFileReadIsReleasedByItsOwnLayout` | two faults not behind planted.Due, one built, linked and run again: ~3 s; the second (PlantReleaseWidthUnread) shows the program still answers, so it is no fault caught but a claim that the rule is not needed: could go **Done: its faults ask now.** |
| 586 | 3.0 | 6 | `TestALentBufferIsNoalias` | emittedLL starts `go run ./cmd/oro` (a link of the compiler) for text cmd/build can keep (lastCode, run_test.go): ~3 s; caught |
| 593 | 3.0 | 6 | `TestTypesMadeAreGos` | see TestAGenericTypeIsGos: one program of both, ~3 s, counted there |
| 404 | 2.8 | 9 | `TestACallHasASortsPromise` | the third compile (PlantPairsSearched) asks only that a slower search is still right: night; ~2.8; it is the one fault that is not required to be seen |
| 563 | 2.8 | 6 | `TestTheLogicIsErased` | two faults not behind planted.Due, two proofs of msort again, ~2.8 s; caught. The unplanted shape is the emission baseline's of examples/logic/msort.oro **Done: its faults ask now.** |
| 169 | 2.7 | 18 | `TestAMapValueIntoAVarIsACopy` | the three faults are planted in every run: behind planted.Due, ~2.7 s **Done: its faults ask now.** |
| 574 | 2.7 | 6 | `TestRandomBitTermsAnswer` | draw planted.Sample(24) by day, 18 fewer, ~1.7 s; the fault recompiles all sixteen fixed though the comment names five that see it (33, 73, 104, 106, 107), and is not behind planted.Due, ~1 s; caught **Done: its faults ask now, its draw cut.** |
| 295 | 2.5 | 11 | `TestATextOfAutomationsIsGivenBack` | fault unconditional (targets copied, built, run): planted.Due ~2.5 s; still caught when due **Done: its faults ask now.** |
| 355 | 2.5 | 10 | `TestAnInstallersDatabaseKeepsWhatItIsGiven` | catalog built for windows twice: one binary run twice ~2.5 s; no fault |
| 372 | 2.5 | 9 | `TestARawRegionsZeroByteIsAtItsLayout` | fault unconditional: planted.Due ~2.5 s; still caught when due **Done: its faults ask now.** |
| 433 | 2.5 | 8 | `TestAParametersSetIsOwedAtTheCall` | the refusal is the evaluator's logic: on go alone (8 refused compiles to 2); ~2.5; fault (go) still caught |
| 495 | 2.5 | 7 | `TestATableLentIsWrittenWhole` | five bodies on three hosts, 15 builds: the rule is the evaluator's (eval/object.go), before any target. All five on Go, two on the other two: ~2.5 s; both faults are Go's and stay caught |
| 513 | 2.5 | 7 | `TestAPowersClaimAboveTheWordIsDecided` | the rule is an interval's, one for every target: Go alone for both, JS for one: three of seven compiles, ~2.5 s |
| 541 | 2.5 | 6 | `TestATargetsDefinitionNamesItsSiblingBare` | the program is built three times for three patterns: take the pattern from the command line or run three searches in one, ~2.5 s; fault caught |
| 546 | 2.5 | 6 | `TestWhatIsKnownAfterAnArmThatEnds` | seven programs on three targets: the rule is eval/join.go's, before any target: all on Go, one on each other: 12 compiles fewer, ~2.5 s; faults are Go's, caught |
| 548 | 2.5 | 6 | `TestAProductIntoItsSum` | compiled twice, once to count the calls and once to run (ownedOf keeps every function): count in the one, ~2.5 s; the fault still caught |
| 557 | 2.5 | 6 | `TestTheReportNamesEveryOperation` | two faults not behind planted.Due, ~2.5 s; caught **Done: its faults ask now.** |
| 440 | 2.3 | 8 | `TestTheRungsRemainderIsKnown` | faults planted without planted.Due, so every merge pays them (2 compiles): behind Due; ~2.3; still caught at night **Done: its faults ask now.** |
| 166 | 2.2 | 18 | `TestTheRowIsTwoCarryChains` | the skip probe compiles and runs `rowProducts` on "adx" and the loop does it again (rowasm_test.go:148): keep the first answer, ~2.2 s; faults still caught |
| 337 | 2.2 | 10 | `TestAKeptFunctionsStateIsTheEntryPoints` | counter and loop programs built twice, only the clicks differ ~1.5 s; a fault unconditional ~0.7 s; still caught **Done: its faults ask now.** |
| 468 | 2.2 | 7 | `TestATheoryInstanceIsStagedByTheEvaluator` | the fault is a sum without its carry, yet all 16 operations are staged and run under it: `add` alone (and behind Due); ~2.2; still caught |
| 189 | 2.0 | 16 | `TestANumeralIsMadeAtItsLength` | the fault copies all of targets/ and loads it again for one line: behind Due already; guess: a layer of one file in front, as TestAHostsWalkGivesItsBufferBack does, ~2 s |
| 271 | 2.0 | 12 | `TestTheDoubleWordsTheoryIsTheIntegers` | guess: java on the edges alone, it is one theory ~2 s; both faults are asked on go, still caught |
| 321 | 2.0 | 10 | `TestAClaimWithQuantifiersIsDecided` | the accepted are linked by Go though only the verdict is asked: gen ~2 s; still caught |
| 369 | 2.0 | 9 | `TestPlayerInABrowser` | inMedia builds at each call, 3 builds: one ~2 s; no fault |
| 385 | 2.0 | 9 | `TestADialogIsAValue` | print both forms from one program: 4 builds to 2; ~2; no faults |
| 455 | 2.0 | 7 | `TestRoundingIsTheSpecifications` | the grid -2000..2000 is 20 tie periods of 100 on each side: -300..300 has every tie and sign; ~2 (guess); no fault planted |
| 487 | 2.0 | 7 | `TestAStatementThatWritesIsAJoin` | 2, 4 and 8 in place of 16 show the same line law; guess: ~2 s |
| 518 | 2.0 | 6 | `TestCmpComparesOnEveryHost` | the witness on Go is built with the host twice (`go build`) though only the compile is asked, and is not behind planted.Due: ~2 s; caught **Done: its faults ask now.** |
| 520 | 2.0 | 6 | `TestAnEmptySlotsStorageIsItsOwn` | Go is run only for the answer to compare: the sums could be written down, ~2 s |
| 564 | 2.0 | 6 | `TestADivisorKnownNotToBeZero` | three are built and run on Go though only acceptance is read: compile alone, ~2 s |
| 567 | 2.0 | 6 | `TestAProgramHasNoAddresses` | thirteen programs refused on both triples: the rule is core's, before any triple: x86_64 for all, i686 for two, ~2 s; both faults on x86_64, caught |
| 569 | 2.0 | 6 | `TestWhatACallTakes` | each `probe` copies the whole of targets/ (five times): a target folder of the test's own in front, as bothTriples does (segments_test.go:16), ~2 s; four faults caught |
| 459 | 1.9 | 7 | `TestAListOfCStringsIsAPrefixCode` | faults planted without planted.Due, so every merge pays them (2 builds): behind Due; ~1.9; still caught at night **Done: its faults ask now.** |
| 497 | 1.7 | 7 | `TestAHandleIsAHostTypeAndItsFailureANiche` | three faults not behind planted.Due, ~1.7 s; caught **Done: its faults ask now.** |
| 551 | 1.7 | 6 | `TestAClaimAboveTheWordIsDecided` | the two faults not behind planted.Due, ~1 s; `50! under 2^300` is built and run beside `50! exactly`, one program under two claims, compile alone, ~0.7 s; the comment names three faults the test no longer plants **Done: its faults ask now, mended.** |
| 590 | 1.7 | 6 | `TestTheTriplesRuntimeDivides` | the fault is not behind planted.Due, a compile and a failed link: ~1.7 s; caught **Done: its faults ask now.** |
| 198 | 1.5 | 16 | `TestACheckedFormIsATerm` | two faults in every run: planted.Due, ~1.5 s **Done: its faults ask now.** |
| 273 | 1.5 | 12 | `TestATablePutInATableStaysWhatItWas` | the refusal asked on 3 targets, go is enough ~1.5 s; still caught |
| 344 | 1.5 | 10 | `TestMirrorInABrowser` | inMedia builds at each call: one build ~1.5 s; no fault |
| 405 | 1.5 | 9 | `TestAProductGrowsWithItsFactor` | 4 faults are planted on 9 claims: one claim a fault; ~1.5; each still caught |
| 478 | 1.5 | 7 | `TestALoopsInvariantIsHoaresRule` | its comment lists 4 planted faults and none is planted (PlantInvariantUnchecked is not in the tree); refusals are the prover's, on go alone; ~1.5; no fault lost **Done: mended.** |
| 498 | 1.5 | 7 | `TestATableKeepsAWordOfARoundsTable` | run on Go too, where the collector owns every table and the question does not arise: `want` is written, so windows alone would do, ~1.5 s; caught |
| 509 | 1.5 | 7 | `TestANotationSaysWhatItsGrammarExpected` | four texts, each compiling the grammar again; the end-of-text case and `1 2` ask one thing (guess), ~1.5 s |
| 442 | 1.3 | 8 | `TestADefinitionIsNotTheTargetsRealization` | faults planted without planted.Due, so every merge pays them: behind Due; ~1.3; still caught at night **Done: its faults ask now.** |
| 538 | 1.3 | 6 | `TestASegmentIsLentToADefinition` | eval.PlantSegmentUnowed not behind planted.Due, ~0.3 s; three `runOnMayFail` on Go that print what the assert already proves could be compiles only, ~1 s **Done: its faults ask now.** |
| 471 | 1.2 | 7 | `TestATableOwnsWhatWasMovedIn` | faults planted without planted.Due, so every merge pays them (1 compile): behind Due; ~1.2; still caught at night **Done: its faults ask now.** |
| 173 | 1.0 | 17 | `TestANumeralInABase` | the fault in every run: planted.Due, ~1 s **Done: its faults ask now.** |
| 182 | 1.0 | 17 | `TestAPrinterAWatchAndASpoolFileAreGivenUp` | the three accepted go on to clang and a link nobody runs: guess ~1 s |
| 255 | 1.0 | 13 | `TestAWindowsClassIsAKind` | fault unconditional: behind planted.Due ~1 s; still caught when due **Done: its faults ask now.** |
| 298 | 1.0 | 11 | `TestAFunctionAnswersANegation` | guess: genOut starts a process a compile, in process ~1 s; still caught |
| 324 | 1.0 | 10 | `TestAMapOfEveryKeyWithAnEquality` | the refusal on four targets, two are enough ~1 s; still caught |
| 360 | 1.0 | 10 | `TestWhatFollowsALoopThatNeverExitsIsUnreachable` | genGo runs `go run ../oro`: in process ~1 s; an empty planted.Due at its end, no fault left **Done: mended.** |
| 363 | 1.0 | 10 | `TestACellWrittenInACallbackIsThreadedInTheHostsOrder` | fault unconditional: planted.Due ~1 s; still caught when due **Done: its faults ask now.** |
| 399 | 1.0 | 9 | `TestADLLIsAskedForWhatIsCalledInIt` | one DLL a triple in place of one a case (5 clang + link runs to 2); ~1; fault still caught |
| 401 | 1.0 | 9 | `TestARuleThatIsNoneIsRefusedWhereItIsWrong` | the cases without `if`, `a(x)`, `a(x) when b(x)` ask one refusal, "expected `if`": drop one; ~1; no faults |
| 517 | 1.0 | 7 | `TestASignatureIsWhatPowerShellSays` | PowerShell is started three times for three files: one start for all, ~1 s (guess) |
| 529 | 1.0 | 6 | `TestATraversalAndAStackFoldOneTree` | tree.oro is built twice for two arguments (the helper `out` builds and runs): build once, ~1 s; the two are kept byte for byte by the emission step |
| 537 | 1.0 | 6 | `TestARefusalNamesWhatEndedItsFact` | refusal texts only; the eight named writes include four plain stores; two would do, ~1 s |
| 585 | 1.0 | 6 | `TestTheLanguagesSortTakesATableOfAnyLength` | JavaScript's compile is made twice (the loop's text thrown away, then asked again): keep it, ~1 s; caught |
| 584 | 0.8 | 6 | `TestAMapsCapacityIsAClaimOnLen` | its comment names four planted faults and the test plants none (t.Parallel); PlantMapNotEmpty and PlantNoMapTemplate are in no Go file but this comment: the rule has no witness by them, and the comment is stale. The refusal is one rule for both targets: two compiles fewer, ~0.8 s **Done: mended.** |
| 272 | 0.5 | 12 | `TestAValueGivenAndKeptIsCopied` | one source compiled a third time for a count ~0.5 s; still caught |
| 540 | 0.5 | 6 | `TestAMapIsReadAtAnyKey` | fault not behind planted.Due but only a refusal, ~0.5 s **Done: its faults ask now.** |
| 592 | 0.4 | 6 | `TestARoundedQuotientIsEveryTargets` | the fault not behind planted.Due but only a refusal, ~0.4 s **Done: its faults ask now.** |

**Noted, with no seconds to give**

- 3, `TestPrologAnswersWhatItsRulesDo`: the six are behind planted.Due, and were planted since the branch edits the file; in another merge they are left out, and the test is 3 builds
- 18, `TestAKeyedHeapThatBrokeItsWordIsRefused`: the whole test is behind planted.Due
- 32, `TestTheTheoriesAreCheckedOnceOnTheirTargets`: its half about integers of any size is asked whole by test 58 at night
- 43, `TestNamesByModuleIsNamesUnder`: what is asked depends on the process number (`os.Getpid()`), so the verdict is not a function of its key, and it plants no fault: planted.Sample with planted.Seed; no seconds **Done: mended.**
- 44, `TestEachRowHoldsAtItsCorners`: its failure in this run was the test asking too much (mended since)
- 52, `TestARowFindsTheWrongAnswers`: behind planted.Due
- 53, `TestASortsProofReadsItsElements`: behind planted.Due; redundant-2026-12-20 names a quicker witness for its neighbour, test 73, not for this one
- 58, `TestTheLibraryIsDecidedOnEveryTargetItServes`: see test 21, which builds the same steps
- 63, `TestAnImportLibraryIsAFunctionOfTheProgram`: mostly the wait for a target five tests share
- 73, `TestASortsProofSearchesDeep`: behind planted.Due; redundant-2026-12-20 names a quicker test that sees the same fault, `TestAClaimCallsWhatEnds`
- 80, `TestNoFalseClaimIsProven`: a merge that changes the prover must keep it
- 90, `TestAValueOfTheWrongSetIsRefused`: it FAILED in this run
- 112, `TestAnUnsupportedLimbOperationIsRefusedByName`: redundant-2026-12-20 found a quicker test for its fault, `TestAnIntermediateOnLimbsIsTheIntegers`; without the fault, one refusal after a load
- 116, `TestTheBaseIsItsParameter`: two loads of targets to read three constants
- 135, `TestATableALoopCarriesLeavesTheWord`: the whole test, the five right answers too, is behind planted.Due: guess, more than was meant
- 155, `TestAHostSaysNoMore`: (an ordinary merge that touches neither already skips it)
- 162, `TestEveryTargetProvidesTheLanguageOperators`: its time is waiting for one shared load of four targets (six such tests ran at once, group 27: 16.1, 15.2, 15.2, 16.1, 18.2, 18.1 s): about 80 of the 99 s are counted six times and cost nothing; merging the tests would only mend the table
- 164, `TestTargetCannotDeclareTheConditional`: as 162: the shared load, counted again
- 168, `TestEveryFaultOfATextIsTold`: (the time is one compile of the grammar library)
- 179, `TestAKeptParameterIsNoSink`: the fault its comment names, PlantKeptCallSink, exists nowhere in the tree (checked_test.go:203): the witness was lost, no time **Done: mended.**
- 191, `TestADeclarationsLibraryNamesAreTheLibrarys`: as 162, mostly the shared load
- 193, `TestTheLanguagesArithmeticIsTypedByTheLanguage`: as 162: the shared load, counted again
- 194, `TestNoTargetDeclaresTheAscription`: as 162: the shared load, counted again
- 208, `TestTheOperatorSearchRespectsTheResultKind`: as 162: the shared load, counted again
- 209, `TestTheBitOperationsAreTheLanguagesOnEveryTarget`: as 162: the shared load, counted again
- 218, `TestTheBrowserStatesItsRealizations`: the search it is compared with is left for the plain JVM alone (CLAUDE.md): with that target archived the comparison goes too
- 231, `TestMatchReachesEveryBackend`: the time is loading four targets
- 237, `TestEveryNameAPromiseSaysIsBound`: as 162, partly the shared load
- 247, `TestSumCrossesEveryBoundary`: the time is loading four targets
- 264, `TestTheTargetSaysWhichBackendCompilesIt`: see 258
- 269, `TestAPrimeIsDecidedAndANumberParted`: none in time; relateHolds asks planted.Due of its own file, so an edit of nextnumbers_test.go plants nothing: use DueAt **Done: mended.**
- 289, `TestATargetWithNoAllocatorIsTold`: see 258
- 334, `TestWeblogIsItsFold`: none in time; the seed is fixed at 1, so a merge asks the same two each time: planted.Seed
- 345, `TestTheTargetChoosesTheRepresentation`: see 258
- 351, `TestTheInterpretationAgreesWithTheLanguage`: with 375 one test, one load and instance; see 375
- 366, `TestACheckedFormTrapsExactlyOutsideTheWord`: with 379 one test; see 379
- 377, `TestEveryTargetDeclaresTheCarryTrap`: see 258
- 378, `TestRandomTextsThatGrow`: one program a target, so sampling saves little
- 387, `TestADateIsReadAsGoReadsIt`: reading a date does not depend on the target: random dates on go, a short fixed list on the other two; ~0 (time is the 3 builds, guess); the 5 faults are asked on go only
- 414, `TestAFunctionSaysWhatItGives`: 6 cases refuse with one reason, "a part of what the function is given", by 6 ways: guess: each is its own path in given.go, so keep
- 490, `TestWindowsSizesABooleanTableByTheByte`: small program; the time is the first load of windows and its instances (guess). The emission baseline of examples/table/ holds the same bytes, so its own files are enough
- 491, `TestTheSplitCompilerStepRunsEveryTest`: nothing of the compiler is in it: only a change in cmd/check can turn it red (or Go itself)
- 496, `TestAStatingTargetsFormsAreStated`: the time is loading windows and Go whole (guess); nothing to cut
- 502, `TestRandomGuards`: already sampled; cmd/gen's TestGuardsOverTheIntegers asks the rules by programs of their own
- 505, `TestAnInstanceItsContractDoesNotProveIsInlined`: nothing of the shipping library reaches the path any more (its own comment), so it is a test of a fallback: guess: could be the night's
- 507, `TestAZeroMadeIsFreed`: a regression of one seed, no fault: put it among the fixed seeds of the random loops run with storage, ~0–5 s (guess: the time is one windows compile with numerals)
- 512, `TestACrashInABodyEndsItsProcess`: the program is a book's/sweep's example compiled again under CloseFrom = 1, which nothing else does: keep
- 521, `TestTheFewestParentheses`: one build; the cases cost little. A change that is not in lib/grammar.oro and leaves the program's code as it was cannot change the answer. At night each of five faults copies the whole library and builds again
- 522, `TestHashInABrowser`: the emission step holds the page's code on the browser; only a changed page, declaration or Chrome matters
- 523, `TestAQuestionOfTwoWordsIsNotSearchedFor`: the question is of cost, so only its own files; the fault is not behind planted.Due (cheap, guess: the time is loading windows) **Done: its faults ask now.**
- 534, `TestACellsTableIsItsOwn`: a third fault is ir/'s; nothing to cut
- 556, `TestTheRunWithStorageFindsWhoHasAWord`: a test of the test's instrument, so only its own files matter
- 576, `TestABodyIsGivenAPartOfAKnownLength`: two of the faults start cmd/oro, built for it (`go build` once a run of cmd/build)
- 587, `TestWhatIsUncoveredIsAskedOfEachPoint`: a fixed seed draws the same 24 each run; the cost is the two builds

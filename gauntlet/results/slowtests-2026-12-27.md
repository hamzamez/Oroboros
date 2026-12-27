# The slowest tests: one tried, none made shorter

2026-12-27. The task was to make the 25 heaviest tests of `cmd/build`, `cmd/gen`, `eval`, `ir` and `emit` cost less with nothing lost of what they ask. It was ended after one test, since the batch's full check was to start. **No test is changed and no time is saved.** What is here is what was measured, so that the next one begins further on.

## The one tried: `TestADefinitionCalledOnceStandsAlone`

It asks that a definition called once, whose proof is lost among its caller's facts, is asked by itself before the program is refused. Its cost is three proofs of `reach.traced`: refused among the caller's facts, proven alone, and refused again under `PlantOnceCalledUnasked`.

| | wall | processor | |
|---|---:|---:|---|
| as it is, 11:46 | 126 s | 227 s | first compile 81 s, the fault's 45 s; passes, so the fault is refused in the test as asked |
| a program of five lines, 12:06 | 133 s | 204 s | first compile 71 s, the fault's 62 s; passes too |

Each once, alone in its process, its instance store empty, on a machine others used, 20 minutes apart. The five lines take the graph's tables as parameters and call `reach.traced` once. They are refused among their caller's facts and accepted alone, as the program of 40 lines is, and cost the same: the time is `traced`'s, not the program's. The test is left as it was.

**What is smaller is proven at the first attempt**, so its fault is seen by nothing. Each was compiled with the fault on:

| program | |
|---|---|
| the least of a table, for a caller that says little of it; a table of starts; a permutation and its inverse kept by a swap; the same with the step each place was come to by | accepted, 0.2 to 1 s |
| `traced` written flat, without its record of functions | accepted, 4 to 13 s |
| the same, its caller making its own graph, or saying three to some 80 more facts of its tables | accepted, 6 to 11 s |
| the five lines, for 2, 3 or 4 places, or for n of them | accepted, 7 to 12 s |
| the five lines, for 10 places | refused after 41 s |
| for 100 places | ended at 36 s with no answer |
| the prover given fewer counterexamples (`presburger.LazyRounds`), and the small ones above | what is refused in a crowd is refused alone, at the same bound |

So the refusal depends on a constant and on how the function is written. It is near a limit of the prover, and a change of the prover may have it accepted at the first attempt: the test then says "the test sees nothing". A cheap witness needs a limit that a test may set, for instance the 400 facts of `ir/prove.go`, a constant today. That is a change of the compiler, not made here.

## The 25 heaviest

Seconds from the last run from scratch of the worktree `lib-owed`, taken under load. They are 3,567 of the 15,610 s of all the tests. The table in this tree, `gauntlet/check/testtimes.txt`, is another run's, and many of these are not at its top. None but the test above was measured here, so what the last column says is read from the tests' source and is a place to look, no result.

| test | s | what it compiles |
|---|---:|---|
| `TestARadixSortIsProven` | 270 | one program proven and four refused. With the first one's answers stored it is accepted in 0.6 s; the refusals had not ended after 4 minutes |
| `TestABrokenContainerIsRefused` | 258 | six refused, four accepted; each use is a loop of 200 rounds where one call might do |
| `TestAWalkComesToAPlaceByTheFewestSteps` | 211 | `reach.traced` on three targets, and once broken |
| `TestPrologAnswersWhatItsRulesDo` | 208 | three targets and six faults, a build each |
| `TestATreesEffectIsNoLessThanItsCodes` | 203 | every example, for Go |
| `TestTheStorageOfALoopsIntegers` | 199 | 12 random programs: the number stays |
| `TestASortOwesAnOrderOfItsElements` | 156 | 16 programs with the faults, each with the sort's proof |
| `TestCompilesBesideEachOther` | 148 | nine compiles, twice; at night the race detector's |
| `TestTheExamplesAnswerAlike` | 146 | every example that prints, three targets |
| `TestAHeldTableIsGivenBackAfterItsHolder` | 135 | five builds over a changed copy of the targets |
| `TestAPageOfTheWebIsOneOnEveryHost` | 133 | three targets and 13 faults, a build each |
| `TestTheStatisticsAreExact` | 129 | three targets, three refused |
| `TestTheLibraryIsDecidedOnEveryTargetItServes` | 128 | every instance of K(ℕ\*), on each target that has them |
| `TestWhatALibrarysFitTakesIsSo` | 125 | the same instances, run |
| `TestAFactIsSoWhereTheRungReadsIt` | 121 | 25 programs on three whole targets |
| `TestEachFaultFailsItsWitness` | 119 | a `go test` a witness |
| `TestATableOfTextsReadsBackAsItWasWritten` | 105 | three targets, two faults |
| `TestTheContainersAreWhatTheyAreSaidToBe` | 103 | three targets, one broken |
| `TestAResidueIsNoValueToRelate` | 102 | one program of 25 terms, three times |
| `TestWhatAMessageHoldsIsGivenBack` | 98 | a build for each case and each fault |
| `TestARunThatCostsTooMuchIsCode` | 98 | two programs, and two run to staging's limit |
| `TestTheBodyMemoChangesNoFact` | 96 | a corpus analysed many times over |
| `TestAnOpenClaimIsRun` | 94 | 11 claims refused, a program for each |
| `TestTheSieveIsProven` | 92 | one proven, four refused |
| `TestATokenVariantIsItsResultsStorage` | 90 | five instances, on each target that has them |

Where a function was refused it took longer than where it was proven, since a refusal comes when every search has ended. So the first place to look is the tests of proofs refused, two of them the two heaviest.

## Found wrong in a test

- **`TestARadixSortIsProven` takes any refusal of its four mistakes** (`err == nil` is all it asks), so one refused for another reason, a name misspelled among them, passes. The working rule is that a refusal's reason is checked. Not mended here: each reason must be read off a run of some minutes.
- `TestAnOpenClaimIsRun` does the same for its eleven claims without the flag.

## Paid and bought

| | |
|---|---|
| the check's time | nothing saved |
| tests changed, faults | none. Only the one test was run, and it passes as it was |
| compiler, language, emitted text, proofs, refusals | none |
| owed | 24 tests not looked into by measurement |

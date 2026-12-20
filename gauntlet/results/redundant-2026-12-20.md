# Which slow tests are redundant, 2026-12-20

hamza asked for the dead and redundant tests. The dead ones went on 2026-12-18 ([checktrim](checktrim-2026-12-18.md)). This is the search for the redundant: **for each of the 73 tests of 20 s or more, is every fault it
plants caught by a quicker test too?** Each of their 79 faults was switched on from outside, and the 1,045 tests under 5 s were run with it.

**Nothing is deleted. The recommendation is to delete nothing**: what could go is 7% of a night run's testing and about 100 s of the day's, shared by a dozen processes.

| | tests | seconds at night | |
|---|---|---|---|
| alone in catching a fault | 26 | 1,263 | needed |
| plant no fault | 27 | 2,033 | the search says nothing of them; most are random searches and whole-corpus properties |
| every fault caught by a quicker test | 20 | 969 | below |

## The 20, by what else they do

**One rule, by one example: 8 tests, 478 s.** These are redundant in the search's sense. Without their faults, as a run by day has them, they take about 100 s together, most of it the first building of a target's library.

| test | package | seconds, with its faults | a quicker test that fails for the same faults |
|---|---|---|---|
| `TestADeadRegionCrossesACall` | ir | 206 | `TestADeadRegionServesARequestItFits`, `TestATableIsReleasedAtItsDeath`, `TestAnExportsNumeralIsANumeralsTable` |
| `TestASortsProofSearchesDeep` | cmd/gen | 70 | `TestAClaimCallsWhatEnds` |
| `TestALibrarysFactsGoWithItsCopy` | cmd/gen | 56 | `TestALibrarysFactsAreOfItsSets` |
| `TestAnUnsupportedLimbOperationIsRefusedByName` | emit | 32 | `TestAnIntermediateOnLimbsIsTheIntegers` |
| `TestACallsResultIsReleasedByItsCaller` | ir | 32 | `TestAnIntermediateOnLimbsIsTheIntegers` |
| `TestAProductIsBoundedByItsFactors` | cmd/gen | 29 | `TestAGuardedValueHandedOutIsAskedOfTheSignedWord` |
| `TestTheWordsAreChosenOnTheRealizationsImage` | ir | 28 | `TestATextUsedAfterALoopTookIt` |
| `TestATableOfNumerals` | cmd/gen | 25 | `TestAMapLiteralsValuesAreItsEntries` |

**Random searches: 6 tests, 185 s.** They look for faults nobody has thought to plant, and a planted fault only shows that they can see one.

| test | package | seconds, with its faults | a quicker test that fails for the same faults |
|---|---|---|---|
| `TestARegionLeavesWhatIsOutsideAsItWas` | ir | 45 | `TestAnInvariantIsNotItsOwnEntry` |
| `TestRandomResiduesAnswer` | cmd/build | 39 | `TestTheDoubleWordsRing` |
| `TestRandomTablesOwnTheirWords` | cmd/build | 34 | `TestATableOfTextsFreesThem` |
| `TestATermOfTheRingIsItsValue` | cmd/build | 23 | `TestADoubleWordIntermediateIsComputedThere` |
| `TestEveryValueIsInsideItsFact` | ir | 22 | `TestAnInvariantIsNotItsOwnEntry` |
| `TestRandomGuards` | cmd/build | 22 | `TestAValuePastTheWordsDecides` |

**The library's own proof: 2 tests, 145 s.** Each decides the library of integers of any size on every target, once. The test is the proof.

| test | package | seconds, with its faults | a quicker test that fails for the same faults |
|---|---|---|---|
| `TestTheLibraryIsDecidedOnEveryTargetItServes` | ir | 99 | `TestADigitOfALongDivisionIsADigit`, `TestAProvenAscriptionConvertsItsOperand` |
| `TestTheTheoriesAreCheckedOnceOnTheirTargets` | eval | 46 | `TestADigitOfALongDivisionIsADigit`, `TestALibrarysFactsAreOfItsSets`, `TestAProvenAscriptionConvertsItsOperand` |

**Programs' answers: 4 tests, 161 s.** Each runs programs no other test runs, against answers computed apart.

| test | package | seconds, with its faults | a quicker test that fails for the same faults |
|---|---|---|---|
| `TestAMapsValuesAreAnyIntegers` | ir | 64 | `TestAMapLiteralsValuesAreItsEntries` |
| `TestARunWithStorageReachesItsHostsCalls` | ir | 45 | `TestATextUsedAfterALoopTookIt` |
| `TestPegIsTheCombinatorsGrammar` | cmd/build | 29 | `TestAProgramsLimitIsItsRun` |
| `TestATableIsRepresentedPositionByPosition` | cmd/build | 23 | `TestATableOfNumeralsStaysInside` |

## What went wrong first

- `TestAnInstanceIsAFunctionOfItsTargetsValue` fails whatever fault is on, since a planted fault changes what it compares. It had answered for 30 faults, and 30 were asked again without it. A control, the same tests under a fault that has nothing to do with them, found it.
- A test that catches a fault by failing for another reason is still counted, so the list is an upper bound of what is redundant.

## Not done

The 27 tests that plant nothing have not been read one by one.

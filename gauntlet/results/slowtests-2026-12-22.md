# The slowest tests, made shorter: 2026-12-22

The plan's item 1, after hamza's "I agree on the recommendations for cutting the test times". Each test keeps what it checks: the same cases from the same seed, the same faults, the same guards against vacuity.

## What was slow

A property test of `ir` asks one thing of hundreds of generated programs, and started the compiler for each, 0.3 to 0.6 s a process. Three causes, by what they cost:

1. **A process a program.** The programs of one property are now the functions of one module, compiled once (`ir/together_test.go`). A function is staged by itself, so what is asked of it is what was asked of it alone.
   A refused program stopped its module, and asking halves again made `TestTheLoopRulesAreSound` slower than before, so the compiler has a switch for tests, `ORO_STAGE_ONLY`: every entry is staged, a refused one leaves no
   file, and nothing after staging runs. Above the word a program has one set for all of it (ADR 0029), so there a module is made for each set.
2. **A store nothing read.** The instances stored on disk were keyed by every `ORO_` variable, and a test hands the compiler a fresh directory in three of them. So no compile of `ir`'s tests ever read what the one before it had
   built. The variables that say where a file is written, or how much of a test runs, are out of the key; any other is in it, one added tomorrow among them (`TestTheKeyHoldsWhatChangesAnInstance`).
3. **Processes in a row that share nothing**: the four compiles of `TestADeadRegionCrossesACall`, each under its own fault, and those of `TestEachFaultChangesItsCorpusWitness`, now two at a time: at four, 0.8 GB each, the check met its memory limit and put a group off, for the first time.

## Measured

Seconds, each on the same seed before and after. The rows marked * ran beside others in the same command, so they are not exact.

| test | before | after | what it counted, before and after |
|---|---|---|---|
| `TestTheLoopRulesAreSound`, 396 cases | 132 | 16* | 329 compiled, then 332 (below) |
| `TestTheShiftRewriteKeepsEveryAnswer` | 71 | 6 | 132 rewrites now; the count before was not noted |
| `TestTheWordSelectionKeepsEveryAnswer`, 37 cases | 29* | 4* | 29 and 29 |
| `TestTheBigSelectionKeepsEveryAnswer`, 55 cases | 42* | 8* | 55 programs, 76 destinations, both |
| `TestTheLimbRungKeepsEveryAnswer`, 10 cases | 43* | 22* cold, 15* warm | 20 and 20 |
| `TestATokenReachesTheRoundsPrefix` | 34 | 29* cold, 6* warm | |
| `TestAProductTakesADeadRegion` | not measured before | 27* cold, 5* warm | |
| `TestADeadRegionCrossesACall` | 82* | 46 cold | |
| `TestEachFaultChangesItsCorpusWitness` | 38 | 16 | every fault |

Cold is a compiler just built, whose store is empty; a check meets each compiler cold once.

## Found

- **A shape of the loop generator was never J.** One of its ten conditions was still `(< i m)`, the notation J replaced: the program did not read, and the test counted it as refused. The rule it is there for, a guard over a second
  variable, was asked by one other condition. It is `i < m` now, and three more of the 396 compile. A module cannot be read with a part that does not parse, which is how it showed.

## Paid and bought

- **Compile time, run time, code size, proofs, refusals, emitted text**: nothing of a program's. The key is computed over fewer variables; a user's compile sets none of them.
- **Compiler**: about 40 lines, `stageOnly` and the key's list. **Language**: none.
- **Less general**: `ORO_STAGE_ONLY` decides nothing after staging, so only a test that asks for the staged function may use it; the two above the word compile whole.

## Not done

`TestTheExamplesAnswerAlike`, `TestRandomTablesOwnTheirNumerals`, `TestKNStarIsInTheTriplesDigit`, `TestALoopsIntegersGoRound` and `TestARadixSortIsProven` compile in the test's own process, whose state the compiles share, so
they are in order. Running them side by side needs that state gone, or a process each. The saving in a whole check is not measured: the next one says it.

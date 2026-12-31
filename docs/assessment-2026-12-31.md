# Assessment: less machinery, and what the check sees that sweeps do not (2026-12-31)

Two batches since [assessment-2026-12-30](assessment-2026-12-30.md), about 140 commits, five new ADRs ([0321 to 0325](decisions/README.md)).

## 1. The plan, scored

| item | where it is |
|---|---|
| a loop solved, computed or said | A loop's bounds come from one of its turns and its guard ([guardbounds](../gauntlet/results/guardbounds-2026-12-30.md)). Left: a turn recorded once, bounds of differences, closed forms |
| reading a variant from JSON | done ([jsonvariants](../gauntlet/results/jsonvariants-2026-12-30.md)); then its text was held to the standard for JSON and was wrong on 27 control characters, letters of two halves, and an `Option` of an `Option` ([leavingnext](../gauntlet/results/leavingnext-2026-12-31.md)) |
| the library's names leave `next` | what each module lacks is written down, seven questions answered by hamza, and the move is made on the next branch |
| the check's memory | a group of tests is granted what it is expected to hold and not the most it may ([roomclaims](../gauntlet/results/roomclaims-2026-12-31.md)); a target loaded once, whoever asks |
| a definition decided once | Windows' second way of sharing a body is gone, 1,768 lines with its tests; one rule on every target, from an entry of 100 statements ([onceonly](../gauntlet/results/onceonly-2026-12-31.md), ADR 0325) |
| a target told which loops are folds | not asked for yet |
| **asked by hamza**: `-draft` | a program still being written runs with what is not proven asked while it runs (ADR 0321) |
| **asked by hamza**: a table of C's floats | what C may write there is checked at the door (ADR 0322) |

## 2. What this round established

- **Storage that is given back is worth keeping.** On Windows a dead region of 32 KB or less serves the next of its size, and what is given back stays in the heap: a short text made and dropped costs 5 to 10 ns for 50, and a loop that makes a table a turn takes a quarter of the time. No program says anything for it.
- **A sweep that compiles by `gen` does not see what a build sees.** 488 programs compiled alike, and one of them was refused by `oro build`, whose entry calls `main` where `gen`'s is `main` itself. The check found it. A change to how bodies are shared is swept by building too.
- **The same promise broken twice in two days**: an address that means the process that asks was given a meaning in a function that no process runs. What a body compiled once may not know is now one list, of three words.
- **A witness goes blind when the compiler gets better.** Eleven did in this batch, some found by the check and some only by running every test with its faults on, which the check before a merge does not do. Each blind witness found so far had its rule still right.
- **What a host forgave is not what the host allows.** The length of a text was read before it was asked whether the text is anywhere. Windows' heap had no use for a length, so the read was left out; the lists of dead regions use it, and one program stopped ([wordnowhere](../gauntlet/results/wordnowhere-2026-12-31.md)). A heap also stops a program that gives a region back twice, and a list does not: W11 and the judge of runs hold that alone now.
- **An asked-for amount is not a held one.** Windows counts a refused request in a job's peak, and the check ended itself over 2,400 GB that nobody had.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **7.2 → 7.3 : 1**. The compiler 239,229 lines, 49,421 of them tests; the language's programs 32,908; the declarations of hosts 140,082. The second batch took 1,066 lines out of the compiler's own packages and put 715 into tests.
- **Proofs**: 32,552 of 32,554 operations inside their word, from 32,627 of 32,629; 10,807 of 11,063 loops proven to end, from 10,701 of 10,957. The unproven are the same in number, 2 and 256.
- **Languages against their references**: geometric means Go 1.007, JavaScript 0.981, Java 1.004, windows 0.998 ([gauntlet-2026-12-31](../gauntlet/results/gauntlet-2026-12-31.md)), before the lists.
- **The check**: the merge of the second batch took 53 minutes, with every step that reads the compiler to run: 9 h 29 min of work on 67% of the processors. The first's took 49, with 8 h 7 min. 75 tests, 21 minutes of their own, were left to the night. How much memory it held is not known: past Windows' limit it says what is held at the end, 0.4 GB, and not the most.

## 4. Process

- **The first batch's check was started twice, the second's three times.** The first stopped at the `ir` step; the second at a witness gone blind, at the 2,400 GB, and at five tests, two of them faults of the batch. What mended them changed the compiler, so every step ran again: about an hour each time.
- **A failure was explained and not shown.** One of those five had failed in a run by hand and was put down to how it was run. It was Go refusing the program.
- **A tool was run without being read.** `cmd/pubmark`, a migration that is over, wrote `pub` into 153 files of a branch not yet committed. All of it was undone from the last commit. What is large and uncommitted is committed first, and a tool of the repository is read before it is run.

## 5. The next plan

1. **The library**: the move out of `next` merged; then `show`, `json` and `csv`; then a program each for what has one.
2. **A definition decided once**: a handle that a body answers, a body opened for the proof alone, the verdicts on disk.
3. **Loops**: a turn recorded once, bounds of differences, closed forms ([solve-research](solve-research.md)).
4. **The check**: the gate and both judges in the rounds before it; the test that holds the memory named when it ends itself.
5. **Tables of records given to C**: several types in a record, what C writes, side by side from birth.
6. **On a quiet machine**: what is owed since 2026-12-28, the lists' compile time and the sharing's among them.

**Deliberately not next**: CLAUDE.md's list.

## 6. For hamza

1. The push of main, and `go -C C:\d\oroboros install ./cmd/oro` for the new compiler.
2. The name `web`: the one module held back for a name.
3. What evidence would do that `Polygon` and 21 like it keep no table: today a copy of each call's points is never given back.

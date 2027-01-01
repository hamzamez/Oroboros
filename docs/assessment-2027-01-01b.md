# Assessment: has the compiler got simpler? (2027-01-01, the second of the day)

The batch merged since [assessment-2027-01-01](assessment-2027-01-01.md), and the one this is written in: 35 commits, one new ADR ([0330](decisions/0330-android-gets-class-files-from-a-printer-in-the-language.md)). hamza asked today whether it is time to write the compiler again. The answer given was *not the whole, and the three steps left of [middle-research](middle-research.md) before more speed on single programs*, and that this assessment would count whether those steps are needed and whether the compiler shrinks.

## 1. The plan, scored

| item | where it is |
|---|---|
| a definition decided once | its verdict and whether its loops end are kept on disk ([verdicts](../gauntlet/results/verdicts-2027-01-01.md)). The printed functions are not |
| the table of compile times | written, on a quiet machine |
| loops | nothing |
| the library | `web` is `http`. A grammar that looks ahead reads JSON in 2.8 ms for 3.6 on Go ([ahead](../gauntlet/results/ahead-2027-01-01.md)) |
| the check | nothing |
| tables of records given to C | nothing |
| **not planned**: a question is run before it is asked of the prover ([runends](../gauntlet/results/runends-2027-01-01.md)) | the batch before had made the first compile of `num/period` twice as slow; 11.6 s is 6.2 again |
| **from the raylib session**: a library's `window` line ([libwindow](../gauntlet/results/libwindow-2027-01-01.md)) | built, and what stood outside a library's braces is refused, where it was forgotten |
| **begun**: step 5 of the redesign ([fate](../gauntlet/results/fate-2027-01-01.md)) | the row that says who has a thing after a call |

## 2. Is the redesign needed: counted

| the same question, asked in several places | places | what it cost |
|---|---:|---|
| who has a thing after a call | 18 | two wrong answers found today by reading the places side by side, both in main and pushed |
| what the whole decision of a function is | 38 calls of `Decide`, by 11 files | below |

**How often a function is analysed in one compile** (every sixth example, the store off, beside other work, so the shares and not the times):

| | Go, 47 programs | Windows, 41 |
|---|---:|---:|
| analyses a function, the median; one in ten; most | 3.0; 6.0; 7.9 | 2.1; 2.8; 4.0 |
| of the compile, the median; one in ten; most | 0.9%; 6.1%; 18.7% | 4.6%; 15.9%; 26.0% |
| of all of them together | 2.3% | 7.5% |

- **Step 5, ownership, is needed for right answers**: its places disagreed, and the disagreements were programs.
- **Step 7, facts carried, buys little speed**: at most 7.5% on Windows and 2.3% on Go. Its goal, "Windows' one in ten under 5%", is a third of what it is today. What it buys is that a fact is not lost or stale between two analyses, and it is to be judged by that.
- **Step 8, a definition decided once, buys little more speed as it was meant.** I had written here that most of a compile is the prover's, asked again for each copy of a body, and then that putting a question together costs more than answering it. Neither is true. A first compile of 80 programs on each target, the store on and empty, profiled, in parts of the processor's time (the collector's own threads are the second row, and the parts overlap where one calls another):

| | Go | Windows |
|---|---:|---:|
| proving, whole | 40% | 27% |
| the garbage collector | 28% | 28% |
| the solver itself | 26% | 18% |
| the target loaded, its own terms checked for the first time | 15% | 20% |
| answers read and written on disk | 10% | 4% |
| what is known gathered for a question | 7% | 5% |
| analyses | 1% | 5% |
| the evaluator | 4% | 3% |

A question the solver had answered already, under any naming, is 7 to 8% of the solver's time, by a count made apart. Of the time spent asking for memory, two thirds on Go and half on Windows is the prover's.

**So no step of the redesign buys speed.** They are for right answers and for less code, and are to be judged by those. Speed is in three places that are not design: a solver that makes less garbage, the store's small files, and the first loading of a target.

So the order is 5, 7, and what is left of 8, the printed functions on disk, which a second compile would read.

## 3. Has it shrunk

**No.** Without tests and generated tables, the lines of the compiler (`core`, `eval`, `ir`, `emit`, `presburger`) went from 190,376 to 190,702 in them. Each step added a rule and few took one away. Step 5's next part is to take away: 16 of its 18 places read the one row in a tree already, and the conditions they repeat go after.

If at the end of the three steps the compiler is not smaller, a redesign of the analysis alone is to be discussed with hamza. That was said today and is written here so that it is kept.

## 4. What this round established

- **A mend for speed was missing in a third place.** The claims and the relations were each run before they were proven, since December. The question whether a loop ends came later and was not, and cost half of two programs' compile. One door for every question would have had it from the start.
- **Two conditions that say the same today differ tomorrow.** All 18 places were right when written. What was added since, a body compiled apart, a statement that answers nothing, reached some of them.
- **A line that does nothing is worse than one that is refused.** The raylib session wrote `window` where our own refusal had sent it, and it was read and dropped.

## 5. Process

- **The plan for Android was told wrongly**: hamza had to ask whether class files had not been agreed on. The research recommended them and no decision had been written. It is ADR 0330 now.
- **The last round before the merge was begun three times**, for a refusal that three tests had not heard of, and then for the two wrong answers. Each was the right reason; the first could have been seen by running the loader's own tests before the round.

## 6. The measures

- **The balance**, `python gauntlet/balance.py`: **7.3 → 7.4 : 1**.
- **Proofs**: 33,184 of 33,186 operations inside their word → **33,268 of 33,270**; loops proven to end **11,061 of 11,253**, the same. What is new is the grammars that look ahead.
- **Languages against their references**: not run again since [gauntlet-2026-12-31](../gauntlet/results/gauntlet-2026-12-31.md).

## 7. The next plan

By dependence, agreed with hamza today:

1. **Ownership**: one row read by every place, and the conditions that repeat it gone (step 5).
2. **Speed where it was found** (§2), beside the steps and not in place of them: the solver's garbage, and the store's small files.
3. **Steps 7 and 8**: a fact said once and carried, the printers' last analysis with it; the printed functions on disk.
4. **Objects whose methods the system calls** ([methods-research](methods-research.md)), which Android and later WinUI need.
5. **Android**: the class-file prototype, and then the first application (ADR 0330).
6. **Beside it, by workers**: DXGI, Direct3D 11, Direct2D with DirectWrite, a program first.
7. After a week unchanged, `show`, `json` and `csv` out of `next`; `json.read` says why it refused.

**Deliberately not next**: CLAUDE.md's list; speed of single programs, before 1 to 3; WinUI, before 4.

## 8. For hamza

1. The push of main.
2. How a target may say how near an operation is (raylib's wall 23): a design first.

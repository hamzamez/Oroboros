# Assessment: what a call does with memory, and seven wrong answers (2026-12-22)

Taken as the plan set by [assessment-2026-12-21f](assessment-2026-12-21f.md) ends: 21 commits on `rewrite` since main's d164e9ea, the book's among them.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| 1, the frame | **Done**: one frame read by windows, objects and moved reads, a program's own buffer by ranges ([frame](../gauntlet/results/frame-2026-12-22.md)); its programs are `occur` and `packet` |
| 2, `x ↦ _` a claim of any function | **Done**, decided at its body ([given](../gauntlet/results/given-2026-12-22.md)) |
| 3, a refusal names what ended the fact | **Done** ([ended](../gauntlet/results/ended-2026-12-22.md)) |
| 4, `GlobalLock` to `GlobalUnlock` | **Done**, by the formulas and no new word, as hamza decided ([lock](../gauntlet/results/lock-2026-12-22.md)); `paste` reads the clipboard |
| 5, sets defined by induction | **Researched and closed**: none, and no `∗` (hamza) |
| 6, what sorting means | **Done** ([postings](../gauntlet/results/postings-2026-12-22.md)): `sort.Ints` promises an order and a permutation |
| 7, math/bits | **Done** ([nearbits](../gauntlet/results/nearbits-2026-12-22.md)): near duplicates, proven to miss none by the triangle's law |
| 8, the book's findings | as they came; B44's console waits for hamza (§6) |
| added, a failure held and lost | **Done**, ADR 0262 ([heldfailure](../gauntlet/results/heldfailure-2026-12-22.md)) |
| added, two refusals in the program's words | **Done** ([twoways](../gauntlet/results/twoways-2026-12-22.md)), and an entry's parameter called by its header's name |
| added, the slowest tests | **Nine made shorter**, five left ([slowtests](../gauntlet/results/slowtests-2026-12-22.md)) |

## 2. What this round established

- **A property is of the value, not of the place it was written.** Four of the seven wrong answers are one mistake: a failure's debt kept by its set's name, then by its binder and not by what holds it; a quotient's fact left on
  the value beside it; a rule's effect run where the table is read and not where it is made.
- **A claim is owed by someone, once.** Two more are a claim nobody was asked for: an export's, and a promise resting on the body's own unproven one. A half character is the third of the kind: a claim of a whole table read of its segment.
- **The formulas were enough.** `ensure p ↦ _` and `where p ↦ _` say a lock is given and taken, where a mode or a marker had been proposed. That a lock is given up is derived from another call's taking it.
- **A test that cannot read its case counts it as refused.** One loop shape was still an s-expression, and had been asked of nothing since J.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py main HEAD`: **22.5 → 22.1 : 1**. The compiler 165,077 to 169,145 lines, the language's programs 7,348 to 7,641. The largest is `examples/codec/base32law.oro`, 209 lines.

### 3.2 Precision and performance

- **Proofs**: 8,097 of 8,099 operations, 1,638 of 1,672 loops, of 892 emitted programs.
- **Compile time**: accepted at 0.68 times the old baseline early in the round (b69b6ff9). **The walks added since are not measured**: a var's versions, a rule's deeds, what is taken. Owed (§6).
- **The tests**: 132 s to 16 for the loop rules' 396 cases, and the rest by the table in slowtests. The saving in a whole check is not measured.

### 3.3 Soundness

Seven wrong answers found and fixed ([wrong-answers](wrong-answers.md)): an export's false claim compiled; half a character decoded as text; windows printed 0 for 7; a failure dropped where its result was said to be in a range, and
where it was held; a table's rule run twice or never; and a claim resting on an unproven promise. **The first six are in main**, which this branch is not merged into.

The tests that plant a fault passed with every fault planted, 767 of them, at d7e1a007; the last step's own tests and the book's 2,030 blocks passed after it. The merge's first check from scratch refused it for two tests: `emit`'s of a table held in two ways asked for the old words, which I had looked for in three packages of four, and the clipboard's, in a window station of its own, was refused its clipboard by Windows, there and in the second check; it runs the same program over a DLL of the test's own now ([lock](../gauntlet/results/lock-2026-12-22.md)).

### 3.4 Process failures

1. **An estimate said without reading it.** I told hamza a merge takes 45 minutes; the log said about 25. A time is read from the last run.
2. **A cost nobody read the cause of.** The store of instances was built to spare a compile what the last one derived, and the tests that compile most never hit it, for the key held their own output directory. It was measured
   once, on programs, and never on the tests it was for. `CacheStats` counts hits; a test could have asked it.
3. **A batch tried on a sample alone.** The loop rules passed as one module on 99 cases and failed on 396, by the shape that does not parse. A change to a random test is run whole before it is committed.

4. **A test's memory changed and its account not.** Four large compiles at once in one test met the check's limit, and a group was put off for the first time. Two at a time takes no longer.

### 3.5 Direction

The round was memory and what is owed, and its programs were small. The largest program is still a codec's laws. The next plan starts from programs again.

## 4. The decisions

[ADR 0261](decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md), built whole; [ADR 0262](decisions/0262-what-is-held-is-used.md). No sets defined by induction (hamza, 2026-12-22).

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **The other pairs of Win32 as given and taken**, the rows ADR 0261's step left: `GetDC` and `ReleaseDC`, `BeginPaint` and `EndPaint`, `OpenClipboard` and `CloseClipboard`, a handle and `CloseHandle`. Each is a row of a
   declaration; a pair that does not fit the formulas is a wall. Programs: those of the corpus that call them.
2. **A text given to a host has no row in the signature**, and the rows are tested from written declarations.
3. **A table made by a rule with an `if`**, copied by another rule, is not known equal to it.
4. **A larger program of the standing goal**, of Go's packages, chosen from the names not yet declared: over 250 lines, since none in the corpus is.
5. **The five slow tests that share a process's state.**
6. **The book's findings** as they come.

**Deliberately not next**: the list of CLAUDE.md's plan, unchanged, and sets defined by induction.

## 6. For hamza

1. **The merge of `rewrite`**: six wrong answers are still in main. About 25 minutes, or about 4 after a nightly passed on the same commit. The order for the next push, as the book's session was told: this batch, one update of the book, then the push.
2. **The push of main**, after that merge.
3. **The console that opens with a window** ([not-built](decisions/not-built.md)): how it is decided. Recommended: derived from what the program calls, the two calls marked in the target's files.
4. **A quiet machine for `check -timing`**: the new walks' compile time.

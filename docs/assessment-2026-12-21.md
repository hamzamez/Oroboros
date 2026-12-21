# Assessment: two programs of Go's packages, one relation of equality, and a parse's promise (2026-12-21)

Taken as the plan set on the evening of 2026-12-20 ends: 21 commits since c0bb17bc ([assessment-2026-12-20b](assessment-2026-12-20b.md)), the
round's first eight hamza's command and its witnesses, its last four this plan's.

## 1. What the plan asked for, scored

| item | where it is |
|---|---|
| the unsigned word as a reading (step 4) | **Closed as measured** (hamza): for a value in both sets Go needs a choice of representation, so the unsigned word stays one ([demand-research](demand-research.md) §7) |
| the witnesses a change may blind | **Done** ([witnesses](../gauntlet/results/witnesses-2026-12-20.md)): `check -witnesses`, 709 tests in ten minutes, every one of five blinded witnesses found when replayed; a step that changes an analysis runs it first, and three steps did |
| added by hamza: one command | **Done** (ADR 0259, [oneoro](../gauntlet/results/oneoro-2026-12-20.md)): `oro`, its library in it, installed by `go install` |
| Go's packages, two programs | **Done**: `dups` and `feed`, each level with Go by hand ([dups](../gauntlet/results/dups-2026-12-20.md), [feed](../gauntlet/results/feed-2026-12-21.md)); `dups` needed a λ to write two buffers (ADR 0260) |
| one relation of equality | **Done** ([equality](../gauntlet/results/equality-2026-12-21.md), [equality-research](equality-research.md)): defined once; the numbering exactly its part; the guards' equalities measured to add nothing |
| what a parse promises | **Done in half** ([parsepromise](../gauntlet/results/parsepromise-2026-12-21.md)): count and positions proven; that a token's bytes are its rule's is not |

## 2. What this round established

- **A program finds what a check of the IR cannot.** Lending two buffers was built by following one buffer's rule through twenty places; the
  judge, reading only the text, found the twenty-first: a λ's lent parameters left to their class only when there was one. No answer was
  wrong, and nothing else saw that a range was lost.
- **Where a relation is one, measure where its procedures differ before unifying them.** Three analyses each wrote equality, and the
  difference was one operation: a table's length. The guards' 8,961 equalities, the obvious candidate, made nothing one. One definition
  and a specification test bought more than a shared procedure would have.
- **A state's invariant over a whole buffer is simpler than over its written part** where the fill is in the set: the parse's machine
  needed no relation between its saved counts and its current one.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py c0bb17bc HEAD`: **23.0 → 22.4 : 1**. The compiler 163,399 to 163,929 lines (`ir` +428), the tests +259. The
language's programs 7,093 to 7,303. The largest is `trp/window.oro`, 224 lines.

### 3.2 Precision and performance

- **Proofs**: 6,926 of 6,928 operations before the last step, the two a host map's count; 1,573 of 1,605 loops, the new ones `dups`' and `feed`'s, all proven.
  Of the ranges the texts say, 1,483 have no reason in the text, where 1,476 had none: seven narrower ranges the intervals now say.
  6,922 of 6,924 since `peg`'s fold dropped a test the parse's promise made needless.
- **Run time**: `dups` 51 ms against Go's 50 on 2,426 files, and level on 16,000; `feed` 785 to 791 ms against 767 to 780 on 49 MB, the 1–3%
  a copy of each text the decoder lends, classified not built. The gauntlet's G3 level after its one file's names changed.
- **Compile time**: a program that parses up to 0.3 s dearer, the machine's invariant proven again in each.

### 3.3 Soundness

No wrong answer found or shipped. A lent statement's value was taken for its first result, a buffer given the length of the table being
walked; no program read past it, and with two buffers the second had no fact at all, which is how it was found (`PlantLentStatementFirst`).

### 3.4 Process failures

1. **The first check from scratch of `dups` failed** on the judge's owed ranges, eight of them, after a plain run of the touched tests
   passed. The judge reads every program's text and is part of no test a step runs: the step that adds a program to the corpus runs the IR
   step on it before the check from scratch.
2. **My own specification was wrong twice before it was right**: a closure that walked no `branch` terminator, and one that left a π out of
   the classes it compared, which read the numbering as unsound 39 times. Each was found by reading the members before believing the count,
   which is the rule; it was followed.
3. **A judge change passed its own witness with its fault planted**: the judge already related lengths another way. Taken away before it
   shipped; a witness is planted before the change is believed, as the rule says.

### 3.5 Direction

The programs were half the round, and each asked for one thing of the language (a λ writing two buffers) or none (`feed`). The standing
goal goes first again, and the survey that measures it is read before it is used: two of its labels are stale.

## 4. The decisions

ADR 0259 (one command, hamza's) and ADR 0260 (several buffers lent as one borrow).

## 5. The next plan

By dependence, a wrong answer first (none known):

1. **A refusal names the program, never the compiler's own function**: `feed`'s unbounded counter and a false `ensure` of a parse were
   refused as `intervals-main` and `intervals-parse`, and the first named the double word's theory and its shifts.
2. **The survey's walls read against what is built**: its category A (27 names, "a callback, not built") and H (31, "variadic over
   any") describe what is built since; each name re-read, the labels made true, the numbers that move moved in every document.
3. **Go's packages, two programs**: `gz`, a file compressed and expanded by `compress/gzip`, its law gunzip ∘ gzip = id; and an archive
   written by `archive/tar`, the inverse of `unzip`'s reading. hamza may name others.

### Deliberately not next

As before: notations producing code, a regular-expression notation; reader macros, a replaceable reader, productions added to J's grammar;
MLIR; J's reader, the IR's text and the passes as grammars or deltas, and Datalog for the analyses; selection of tests by dependencies, a
structural conversion memo, lazy congruence and `GOGC` (each measured); the plain JVM; a union of two sorts; `float`; concurrency;
Android's toolkit; ARM, Linux and macOS; overloading (ADR 0235); the product by 2ᵉ as a window and the multiply-accumulate of two
numerals (each measured); Karatsuba in place until a program reaches it; deleting slow tests; what a call leaves as it was of a host's
object, and the two allocations of π's round. And now: the guards' equalities in the numbering, and a procedure of equality shared
(each measured); a memo of a library definition's proof across programs (its trigger a proof past a second); the propagator network.

## 6. For hamza

1. **Push**: local main, the round's commits; the book has L155 and L156 to read (chapter 23's folds may drop two tests).
2. **A borrow a later call ends** (the survey's C, six names, and now `xml.CharData`, read as a copy at 1–3% of `feed`): the memory model,
   which is yours to discuss before anything is built.
3. **The compile-time accept**: `check -timing -accept` on a machine not in use, owed since 2026-12-19.
4. **The editor's extension**: committed, not published.

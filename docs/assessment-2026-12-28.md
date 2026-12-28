# Assessment: what a check asks twice (2026-12-28)

51 commits since the merge that carried [assessment-2026-12-27](assessment-2026-12-27.md), one batch, for a rule of 30. ADR 0307 and 0308. *Written before the batch's full check; its verdict is in the merge.*

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, a definition decided once | **Carried on.** Two bodies of one text are one, a body no more called is forgotten, and a function is written once in the program's text ([onebody](../gauntlet/results/onebody-2026-12-28.md)). A run goes into the body it calls. Left: a handle a body answers, windows' factoring taken out, a body opened for the proof alone, verdicts on disk |
| 2, what the library asks of the language | **Two things it asked for, not in the plan, are built**: a block's cell lives with what reaches it ([ADR 0307](decisions/0307-a-blocks-cell-lives-with-what-reaches-it.md)), and the operators on sets are membership on every kind of set ([ADR 0308](decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md), its items 1 to 3). A law said once waits for its form. A part of a record lent, a set as a header's parameter, several bodies chosen by proof: not begun |
| 3, what a quiet machine is owed | **Compile time is read** ([timing](../gauntlet/results/timing-2026-12-28.md)): the corpus 0.988 of `main`'s, the median program 0.965, none half as long again. Processes and the library are timed beside programs by hand ([processes-byhand](../gauntlet/results/processes-byhand-2026-12-27.md), [library-byhand](../gauntlet/results/library-byhand-2026-12-27.md)). Left: the gauntlet's run time, and whole programs with their bodies apart |
| 4, beside it | the book's branch; no declarations of a host this round |
| **not in the plan**: the check's time | hamza: "why do something twice when you can do it once … why do it at all, when you shouldn't". [Five proposals](architecture/check.md), agreed to; the second is built, and parts of the first and the fourth |
| **not in the plan**: the compiler and the check written down | [docs/architecture/](architecture/) |
| **not in the plan**: one evaluator for computation and logic | tried on 50 programs, on a branch of its own. It takes 29, and is 45 times slower on a merge sort: it goes round each loop again and again. A second trial, where each body is walked once and a loop is solved, is under way |

## 2. What this round established

- **A slower check was mostly the check's own doing.** Six tests of 150 spent 1,772 s of processor where 291 do: their memory limit was below what lived in them, and Go's collector ran without end ([testroom](../gauntlet/results/testroom-2026-12-28.md)). A run that was stopped had written nothing down. An `-accept` timed what nobody read.
- **The check compiled 62 programs otherwise than their users do** ([judgeopens](../gauntlet/results/judgeopens-2026-12-28.md)). A judge's finding was taken for a refusal, the function was put at its calls, and nobody was told. *A judge that can change what it judges is part of the compiler.* It says so now and ends the compile.
- **Timing the library beside C bought more than any pass looked for**: a whole copy of a table is that table, a number's text is made once and of its length, a choice of two values is no branch. On Windows a count of letters takes 0.52 of its time, as fast as C ([choice](../gauntlet/results/choice-2026-12-28.md)), `format` 484 ms where it took 643 ([render](../gauntlet/results/render-2026-12-28.md)).
- **Half of a small compile was reading.** A program that prints a line compiles in 154 ms on Go, from 206 ([loadwalk](../gauntlet/results/loadwalk-2026-12-28.md)).
- **Two people reading a library page found what no test had.** hamza and the book's session read `next/algebra` and `next/fold`: the first program one writes with it was refused ([foldliteral](../gauntlet/results/foldliteral-2026-12-27.md)), the operators on sets held between ranges alone, and a failure was lost beside a record of functions ([wrong-answers](wrong-answers.md)), the round's one wrong answer.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **7.2 → 7.1 : 1**. The compiler 215,743 to 224,827 lines, 47,161 of them tests; the language's programs 30,103 to 31,842; the declarations of hosts 139,436.
- **Proofs**: 30,022 of 30,024 operations and 9,936 of 10,174 loops, of 2,828 runs, from 29,747 of 29,749 and 7,034 of 7,268. **The rise in loops is no new program**: a number's text on Windows is now made by its own few loops for each sign, and a loop of the compiler's own is counted at each place that prints a number, some 50 more in a program that prints many. All of them end. No program lost a proof. The loops not proven went from 234 to 238, the four in the new `examples/files/column.oro`; which the 234 are has still not been read.
- **Languages against their references**: the gauntlet not run this round.

## 4. Process

- **I told hamza a cause before I had it.** The rise in loops looked like a double count, since 40 and 52 make 92, and I said so. It was chance. *A sum that fits is no cause; the trace is.*
- **Two of the batch's own checks were first run late**: `schedule.oro` was refused by a mend of the evening before, found by the emission step and not by the quick rules. The premises of a constant's table had been said twice.
- **The first look at the memory limit said 871 s against 47, and I said many groups lose by it.** Six of 150 do. One example gives a size and no count.

## 5. The next plan

The plan of [assessment-2026-12-27](assessment-2026-12-27.md) stands, with the check's time before it, since every step pays for it:

1. **The check asks less** ([check.md §8](architecture/check.md)): a library's function proven once a run; the hundred slowest tests each put in one of three kinds, what a change can affect, a search, a test of the compiler's own stores; then the short check beside the full one for a few batches, until it has missed nothing.
2. **A definition decided once**, and what the one-walk trial says of it: a loop solved once, as a relation from what enters it to what leaves it, is the same thing asked of a loop.
3. **What the library asks of the language**, the law said once first.
4. **What a quiet machine is owed**, and beside it the hosts and the book.

**Deliberately not next**: CLAUDE.md's list; byte code for the evaluator, which is 1% of the first trial's time; a build that skips the proofs, as Rattle has, since a proof chooses the representation here.

## 6. For hamza

1. **The push of main** after the merge.
2. Four questions put on the 28th: whether `fold.joined` is two functions; whether `most` and `least` answer an `Option`; the form of a law said once; and the first evaluator on the programs of large numbers, which the second trial has overtaken.
3. To read: [docs/architecture/](architecture/), ADR 0307 and 0308.

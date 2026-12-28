# Assessment: a law said once, and what a short check would save (2026-12-28, the day's second)

40 commits since the merge that carried [assessment-2026-12-28](assessment-2026-12-28.md), one batch, for a rule of 30. No new ADR: 0308's fourth item is built. *The batch's full check passed, in four runs of about 68, 25, 59 and 23 minutes, each continuing the one before. The first and the third were ended for the memory one test process held; between the second and the third the compiler was mended, which began most of it again (§4).*

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, the check asks less | **The short check stands beside the full one**, at no cost: a full check says what the short one would have left out, and what it would have missed ([short](../gauntlet/results/short-2026-12-28.md)). The 593 slowest tests are each put in a kind ([testkinds](../gauntlet/results/testkinds-2026-12-28.md)). **For this batch it would leave out 11% of the tests' time.** That is less than hoped |
| 2, a definition decided once | not touched |
| 3, what the library asks of the language | **A law is said once and asked by its name** ([laws](../gauntlet/results/laws-2026-12-28.md)), with several names under one quantifier. Two folds that put parts together ask the law each needs. Seven gaps of the prover and the logic, each found by a right program refused, are closed. Left: a part of a record lent, a set as a header's parameter, several bodies chosen by proof |
| 4, what a quiet machine is owed | nothing; the day was hamza's |
| 5, beside it | VARIANT and SAFEARRAY on Windows by hand ([winvar](../gauntlet/results/winvar-2026-12-28.md)); Huffman's code, and orders by laws in ten programs ([libmore](../gauntlet/results/libmore-2026-12-28.md)) |
| **not in the plan**: one walk for computation and logic | The trial on small programs ended well (its result is on the branch `onewalk`): it takes 31 of 75 programs, its code is as fast as today's but where tables are passed about (up to 4 times slower), and what sank the first trial's time is gone. **Numbers past the word did not end the idea**: the second trial takes all 15 programs that hold one, each body walked once, no false proof found. What it lacks is the ways of holding a number that make them fast: where today's compiler has a `uint64` or two words, its code is 59 to 120 times slower. hamza has the third trial ask for those; it runs now |

## 2. What this round established

- **Windows was asked harder questions than Go for the same program** ([marks](../gauntlet/results/marks-2026-12-28.md)). Marks in its code were each taken for a fact, 743 where Go had 555, and a claim proven on Go was refused there.
- **A right program refused is the best test of the prover.** Each of the seven gaps came from one of the library's programs, and closing them changed no other program: 2,791 outcomes are the same bytes.
- **Seven kinds of right programs were refused where a number passes the word** ([pastrung](../gauntlet/results/pastrung-2026-12-28.md)). 6,000 random programs, each on three targets, gave no wrong answer and seven refusals. The cause of most is one: what had been proven was asked again after the representation was chosen, and was forgotten by then. In one the prover had a false premise, `m − (−1)` read as `m − (2^64 − 1)`; no wrong answer could be had from it.
- **A general rule takes older ones away.** What flows into a choice lies in the choice's set: said once, it replaced two rules of the same day and one of December's, and hides the faults of five more, each to be tried off.
- **Most of the check is small tests.** 16 tests take a minute or more, 28 minutes together. 2,407 take under 20 seconds, and are 97 of 258. A short check chooses among the large ones; the rest is the speed of one small compile, 29% of which is loading the target.
- **An order put together by its law made a program shorter**: `weblog` ranks by one sort where it had two, is 2,154 lines of Go where it was 2,941, and compiles from nothing in 8.5 s where it took 11.1.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **7.1 → 7.0 : 1**. The compiler 224,827 to 225,766 lines, 47,385 of them tests; the language's programs 31,842 to 32,026; the declarations of hosts 139,675.
- **Proofs**: **30,581 of 30,583** integer operations, from 30,022 of 30,024, the two a host map's count as before; **10,152 of 10,390** loops, from 9,936 of 10,174. Three new programs bring 562 operations and 214 loops of the rise. 238 loops are left, as before.
- **Compile time**, from an empty store, both compilers at once, the programs both compile: 384 → 362 s on Go, 682 → 636 on Windows.
- **False claims**: 655 drawn, none proven.
- **Languages against their references**: the gauntlet not run this round.

## 4. Process

- **Four numbers were told too soon.** A path remembered looked like 30% of a compile and was 1%: a planted fault was on, and the store was missed. A look-up kept looked like 10% of a test and is noise there: the profile was taken beside the sweep. The previous batch's results were read as this one's, and hamza was told that 361 tests had passed which had not been run. A compile nine times shorter was the old compiler refusing the new program. *Before a file is read as a result, look at when it was written; before two times are compared, that both did the work.*
- **A worker's report left out that its program did not compile on Windows**, and another that eight promises had no evidence. The quick rules and the sweep found both. What a worker did not run is to be asked for, not waited for.
- **The first general rule was found third.** A program refused was mended by a rule for arms that never run, the next by another, and the third showed that neither was about such arms. *At the second rule for one place, look for the one.*
- **The gate was left out of what is asked before a full check.** It runs what was proven on drawn inputs, takes under two minutes a target, and needs only what a sweep has written. It found a function whose text says less than its proof used ([partsaid](../gauntlet/results/partsaid-2026-12-28.md)), after the sweep had stood ready for hours; the mend is the compiler's, so the check began again. *After a sweep, the gate.*
- **The page was wrong about a failed copy**, and so was my reading of it. A C program of thirty lines settled it.

## 5. The next plan

The [plan](assessment-2026-12-28.md) stands. Within its first item the order changes: what a small compile spends on loading the target, and the programs compiled a second time to be run, come before more rows in `when.txt`.

**Deliberately not next**: CLAUDE.md's list; deleting more tests than the three of this round, which hamza agreed to.

## 6. For hamza

1. **The push of main** after the merge.
2. **Whether to compare with Dafny and Verus** on five of the proven programs, timed on this machine. Both would be downloaded.
3. What the third trial says, when it ends: a plan to move the compiler to one walk, or an end of it.

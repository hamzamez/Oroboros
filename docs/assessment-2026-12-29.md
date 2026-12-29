# Assessment: two wrong answers found by asking the same thing another way (2026-12-29)

30 commits and more since the merge that carried [assessment-2026-12-28b](assessment-2026-12-28b.md), two batches. One new ADR, [0309](decisions/0309-two-words-are-divided-by-any-word.md). The full check ran twice: 2 h 17 m the first time, which found three failures, one a refusal that had been lost, mended in the compiler, and two texts that had become truer; and 1 h 55 m the second, which ran what those mends reach and passed. Beside it the short check would have run 2,555 of the 2,745 tests, 207 of 276 minutes, and missed no failure: the third batch so.

## 1. The plan, scored

| item | where it is |
|---|---|
| 1, the check asks less | A test process has the room it needs and no more ([roomcap](../gauntlet/results/roomcap-2026-12-28.md)). The short check has stood beside two merges and missed no failure |
| 2, a definition decided once | **A claim is run before its proof is sought** ([runfalse](../gauntlet/results/runfalse-2026-12-29.md)): the sieve with a wrong line is refused in 8.5 s where it took 102, a wrong century in 4 where it took 77, with values a run had. Two of seven wrong programs are refused a second later than before |
| 3, what the library asks of the language | Two words are divided by any word (ADR 0309); a law of `&`, `|` and `⊕` is decided on one bit ([onebit](../gauntlet/results/onebit-2026-12-28.md)). Left: a part of a record lent, a set as a header's parameter, several bodies chosen by proof |
| 4, what a quiet machine is owed | nothing: the gauntlet's run time, whole programs with their bodies apart, and the table of compile times written anew are owed |
| 5, beside it | the calendar covers the years 1 to 9999 |
| **asked by hamza**: the one walk | The fourth trial ended ([onewalk-host](../gauntlet/results/onewalk-host-2026-12-28.md)): 16 of 38 whole programs taken unchanged, 449 runs and none different, the code as fast as today's. It cannot take the compiler's place: `sort.by`'s proof does not end there, `weblog` takes twice as long to compile, and it writes Go alone. All five results are in `gauntlet/results/`, the code on the branch `onewalk` |
| **asked by hamza**: Dafny and Verus | five programs proven in each ([provers](../gauntlet/results/provers-2026-12-28.md)): ours and Verus' about equally fast on right programs, Dafny slower. On wrong ones ours was far behind, which is what set item 2's work |

## 2. What this round established

- **A second compiler finds what a first one's tests do not.** `total + n` with n past 2⁶³ printed a negative number, on Go, since 2026-12-02 ([unprovenresidue](../gauntlet/results/unprovenresidue-2026-12-29.md)). Every check had passed it: the count of proven operations said it was proven. The one walk refused a program of
  the corpus that ours took, and was right.
- **A verdict belongs to the numbers it was given on.** The operation was asked on ℤ, computed on residues, and nobody carried over the answer "not proven". The same fault had been mended for `^` alone a month before, and the rule was not looked for elsewhere then.
- **Values a run has are better than values a proof lacks.** The search's own counterexample was a model of what the prover knew, and could be one the program never meets.
- **The runs and the proof must agree**, or a right program is refused where the machine is slow. Asked over the corpus, they did not in seven programs and a lemma at first, each time for something the prover knew and the run did not. A run is now believed only where the prover has no proof that its values cannot be.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **7.0 → 7.1 : 1**. The compiler 225,766 to 227,715 lines, 47,662 of them tests; the language's programs 32,026 to 32,027; the declarations of hosts 139,702. **The compiler grew and no program was written**: the round was the prover's.
- **Proofs**: **30,591 of 30,593** integer operations, from 30,581 of 30,583 at the last assessment, the two a host map's count as before; **10,180 of 10,418** loops, from 10,152 of 10,390. The loops are the calendar's date, written with two pairs of digits on Windows. 238 loops are left, as before.
- **Languages against their references**: the gauntlet not run this round.

## 4. Process

- **The judge was made dearer without its cost being asked.** Every claim was proven twice in each compile of the sweep, and it showed as one compile past its ten minutes, 45 minutes in. A twenty-compile sample tells it in two minutes. *What is added to every compile of the check is timed on the sample first.*
- **A time was taken of the old compiler**, once more: the build had failed and what came after it was not chained to it. It was seen by the numbers being the same as before.
- **Which values a refusal says was changed four times**, each right for the program in hand and wrong for the next. The rule that held was the one that says what it is: the round of a loop the claim is computed from.

## 5. The next plan

The [plan](assessment-2026-12-28.md) stands. First in it: item 3, for no program was written in this round, and the library waits for a part of a record that can be lent.

**Deliberately not next**: CLAUDE.md's list; a fifth trial of the one walk. What it lacks first is a prover that makes fewer instances, and that is worth as much to today's compiler.

## 6. For hamza

1. **The push of main** after the merge.
2. ~~Whether the one walk rests here~~: it does (hamza, 2026-12-29).

# Assessment: what a judge says is read, and a loop's end is asked (2027-01-01)

Four batches merged since [assessment-2026-12-31](assessment-2026-12-31.md), and a fifth that this is written in: 103 commits, four new ADRs ([0326 to 0329](decisions/README.md)).

## 1. The plan, scored

| item | where it is |
|---|---|
| the library leaves `next` | twenty-three modules moved, their names bare (ADR 0326). They take 0.956 of the time of the same algorithms by hand on Go and 0.936 of C's on Windows ([library-byhand](../gauntlet/results/library-byhand-2026-12-31.md)). `web` waits for its name |
| a definition decided once | a handle that a body answers: done since [handleowner](../gauntlet/results/handleowner-2026-12-29.md), and the plan had not said so. A body opened for the proof alone: counted, 126 of them in 672 compiles, and left. The verdicts on disk: open |
| loops | not their bounds but their ends: where size-change fails the prover is asked ([ends](../gauntlet/results/ends-2027-01-01.md), ADR 0329). A turn recorded once, bounds of differences and closed forms are open |
| the check | its judges refuse now, where they only spoke ([judgeread](../gauntlet/results/judgeread-2027-01-01.md)). The gate and the judges are not yet in the rounds before it |
| tables of records given to C | what C writes is read back ([crows](../gauntlet/results/crows-2027-01-01.md)). Left: several types in one record |
| on a quiet machine | the library was timed. The table of compile times was measured and not written (§4) |
| **asked by hamza**: whether Windows keeps what it is given | settled by Microsoft's default and a test together (ADR 0327) |
| **asked by hamza**: what is made to draw with is deleted | built ([drawdelete](../gauntlet/results/drawdelete-2027-01-01.md)) |

## 2. What this round established

- **Four wrong answers on Windows, all of one family**: what a rule took as known was so somewhere else. A length was read of a table already given back; C's floats were read where the program had stored more; an end was asked of one kind and not of the wider one. Each is in [wrong-answers.md](wrong-answers.md), and three of them had been pushed: only the one about C's floats had not.
- **A complaint that refuses nothing is not read.** In two batches the check's baseline took lines in which one judge of the compiler disagreed with the other, 32 of them, and nobody saw it. They were harmless. A judge's complaint is now a refusal.
- **A second way of compiling hides what the first got wrong.** Where the compiler's own text failed its verifier, the next way was tried in silence. It is told now.
- **A fact proven in one place is asked again in each copy.** Most of the cost of asking a loop's end is that `gcd`'s is asked wherever `gcd` is written out, and union-find's cannot be answered there at all. This is the plan's second item seen from another side.
- **More can be deleted once more is proven.** A loop whose answer nobody reads may go only if it ends, so a better proof of ends changes code.

## 3. The measures

- **The balance**, `python gauntlet/balance.py`: **7.3 → 7.3 : 1**. The compiler 239,229 → 242,191 lines, its tests 49,421 → 49,728; the language's programs 32,908 → 32,972; the declarations of hosts 140,082 → 140,183.
- **Proofs**: 33,148 of 33,150 operations inside their word, from 32,552 of 32,554; 11,060 of 11,278 loops proven to end, from 10,807 of 11,063. The loops not proven are 218, from 256.
- **Languages against their references**: not run again since [gauntlet-2026-12-31](../gauntlet/results/gauntlet-2026-12-31.md).
- **The check**: the last merge took 57 minutes, 12 h of work on 79% of the processors, and failed on one test; the same command then finished in 3. This batch's took 50 minutes, 9 h 43 min of work on 72%, and passed at once. 134 tests, 65 minutes of their own, were left to the night.

## 4. Process

- **The table of compile times is still the old one.** The run that was to write it found the 32 lines instead, and refused. It is to be run again after this batch.
- **A run was stopped at its time limit twice, and how far it had come was not recorded**, so 50 minutes of the machine say nothing. What may be stopped writes down where it is.
- **Statements were written before they were asked**: why a count of loops fell, which was wrong; that a first example showed the rule, which it did not; that no loop left shrinks a range from both ends, which held of the 21 then read; how many of this round's wrong answers had been pushed, which was wrong here. All were mended before the merge.
- **Go's build cache was cleared while another session built**, and one of its runs failed.

## 5. The next plan

By dependence:

1. **A definition decided once**: whether its loops end kept with its proof, and so of every copy; then the verdicts on disk.
2. **The table of compile times**, and the programs that are slowest to compile read from it.
3. **Loops**: a turn recorded once, bounds of differences, closed forms ([solve-research](solve-research.md)).
4. **The library**: `show`, `json` and `csv` out of `next`. (This said that `json` and `csv` lack an `ensure` that a place is farther on. They have it, and the rule did not ask: [onceends](../gauntlet/results/onceends-2027-01-01.md).)
5. **The check**: the gate and both judges in the rounds before it.
6. **Tables of records given to C**: several types in a record.

**Deliberately not next**: CLAUDE.md's list, and a body opened for the proof alone.

## 6. For hamza

1. The push of main, and `go -C C:\d\oroboros install ./cmd/oro` for the new compiler.
2. The name of `web`; `http` is what I would call it.
3. How a target may say how near an operation is (raylib's wall 23): a design, when there is time for it.

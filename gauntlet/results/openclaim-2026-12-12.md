# A claim that is run: a sudoku that certifies its answer, 2026-12-12

**What it was.** The plan of 2026-12-12's item 5 ([ADR 0232](../../docs/decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)): ADR 0145's L6, decided and not built.

**The algebra.** A closed formula whose quantifiers range over finite sets is a computation of a truth value, so a claim not proven has a second decision procedure, the program's own
run at its point: complete, and late. `-checked` had it for arithmetic (Lemma C: every operation is proven, trapped or closed). The lemma is now of claims: each is
proven, run or refused.

## The program

`examples/table/certified.oro` is the sudoku with its answer's set said: `Solved`, a board in which each digit stands in each of the 27 lines, and `solve` gives an
`Option(Solved)`. Without `-checked` it is refused, saying what does not follow. With it there is one check, where `'some(b)` is given; `show` takes a `Solved` and is
given one, and nothing is checked there. With the boxes left out of the solver's rules, it stops, and shows no board.

Four targets, one answer. Ten kinds of claim asked each way on three of them, true and going on, false and stopping (`cmd/build/openclaim_test.go`).

## What failed first

- **A million facts for one claim.** The last attempt at a proof, let further the same day (preorderlaw-2026-12-12), took no more reads past 240 and compared in pairs all there were: a
  thousand here. It compares as many as it reads now. No program of the corpus had met it.
- **The board was checked twice**, where it was made and where it was shown: ∀ ∀ ∃, known, did not follow from itself, taken apart at one index and looked for at another. A quantified
  claim is a proposition too now.
- **On windows four false claims did not stop the program**, an index past its table's end among them: a program is staged there a second time, every claim taken for decided, and
  the checks were the first staging's. A program that runs claims is staged once, as one with a trap is. Asked of each kind of claim on each target, it was seen; of `assert`
  alone it was not.
- `claims.md` said that an index not proven was checked under `-checked`. It was refused.

## Paid and bought

| | |
|---|---|
| compile time | certified.oro 6.5 s, the proof that is not found; other programs as they were (freq 6.0 and 6.0 s, pe 6.9 and 6.9 s, the two compilers in turn) |
| run time | the check, once: 27 · 9 · 9 reads at most |
| emitted text | none of an existing program: none of the corpus is built with `-checked` |
| compiler | `eval/runclaim.go` 308 lines, about 130 elsewhere; five faults |
| language lines | the program, 75 |
| surface | none |

## Not built

- A `spec` run.
- A claim's parts run where the rest is proven: a conjunction open is run whole.

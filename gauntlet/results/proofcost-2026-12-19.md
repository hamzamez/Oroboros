# proofcost: where a proof's time goes, and two things it did twice (2026-12-19)

The plan's item after [csvcut](csvcut-2026-12-19.md): the prover's time, which the slowest tests and a proven program pay, a profile first.

## Where it goes

A claim is asked in four attempts, the first two of a few dozen facts, the last two of all that the claim reaches, hundreds to twenty thousand. Of the base64 law
([base64](base64-2026-12-19.md)), cold, 9.1 s:

| | times | time |
|---|---|---|
| the first two attempts | 456 and 183 | under 50 ms |
| the third, won | 91 | 2.7 s |
| the third, lost | 82 | 2.7 s |
| the fourth | 50, **none won** | 2.5 s |

- **The fourth attempt asked what the third had.** It gathers facts for twelve rounds where the third goes two, and in 97 of 107 cases over two proofs nothing more was to be reached: the same
  facts in another order, and the same answer.
- **A claim of a table that arms wrote was searched for where the arms meet**, among all the facts there are, at the greatest cost and in vain, and then asked at each arm, where it followed.

A third of the processor's time, up to a half, is Go's collector. Its setting is not the answer: at GOGC=400 the waiting falls 2 to 5% and the memory doubles, and the memory is what the check
is short of ([slots](slots-2026-12-19.md)).

## What was built

1. An attempt of the facts of the one before is not made; what only the last attempt does besides is done.
2. A claim of a table that arms ended with, and of which nothing is said after it, is asked at the arms before the join is searched. Where something is said there, a called function's promise or an
   invariant, the join is asked first, as before: asked the other way, the law's last claim took 5 s and the sort's 3.

## Measured

| cold | before | after |
|---|---|---|
| `codec/base64law` | 9.1 s, 2.3 GB | **4.2 s, 0.95 GB** |
| `logic/cards` | 5.4 s, 600 MB | 5.3 s, 570 MB |
| `logic/eratosthenes` | 1.9 s | 1.9 s |

Best of three, alternated, GOGC=400. The emitted code is the same.

## Paid and bought

| | |
|---|---|
| proofs, refusals | none changed: the order of asking, and a question not repeated |
| compiler lines | about 75 |
| a rule made less general | none |

## Witness

`TestAProofAsksWhereItIsKnown` counts the attempts, 46 where they were 52, 8 of them repeats (`PlantExitsAskedLast`, `PlantAskedTwice`).

## Not built

- `sort.places`' claim, that its places are in the comparator's order, 3.4 s of `cards`' 5.3 and of each program that sorts, once a machine: found by the search that brings facts in
  a few at a time, among 11,441. The next to look at.

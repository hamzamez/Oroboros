# askedagain: four mends found by using the batch

2026-12-29. Each was found by a worker's program or by the sweep of every example, and none is a wrong answer of main's.

## What was wrong

- **A claim found false was believed by the next who asked.** A loop that is run to see whether its state stays known takes any refusal in a round for "it does not", and the definition refused there was marked as decided. So a `push`
  whose header is false was accepted when its first call stood in a loop. Every one who catches a refusal could do it. Now the answer is kept: a claim found false is false to whoever asks again (`claim`, `eval/define.go`). What the
  call did was still asked, so no program answered wrong.
- **A record that is lent did not say its sets**: `pop(q)` of `fn pop(S, q ∈ Sequence(S) inout)` asked for `pop(Int, q)` (`match`, `eval/leftout.go`).
- **A member of a family was asked twice** where a program is compiled a second time, as one of its own definitions: `sort.places` at every call, 1.6 s of `copy.oro` on Windows (`isMember`, `eval/family.go`).
- **A table a function answers did not have its words for its own.** A growing list gives its words back since this batch, and a table answered from an arm of an `if`, filled out of that list, kept words that were gone. The verifier's W11
  refused the body, and the program was compiled the longer way: right, and twice as slow. An export that answers so was refused. **A table that is answered outlives all that is made in the function**, so its words are shared
  (`holdsPast`, `ir/share.go`); and the three rules that add a share are asked together until none adds one, since each may make a table one that owns its words.

## Measured

`oro gen -target=windows examples/files/du.oro`, alone, an empty store and then a warm one:

| | empty | warm |
|---|---|---|
| main | 7.1 s | 2.7 s |
| the batch | 12.8 | 5.6 |
| with the last mend | 6.5 | 2.7 |

In the sweep of every example at once: `ls` 49 s to 16, `copy` 28 to 12, `photos` 14 to 8, `du` 31 to 7. No other example's text changed by it.

**It was found by the time of a compile, and by nothing else.** A body that W11 refuses is opened and says so only under `ORO_FACTOR_TRACE`. A test that counts the bodies opened over the corpus would have said it at once: owed.

## Paid and bought

| | |
|---|---|
| bought | above |
| compiler | +38 −11 the first three, +33 −9 the last |
| proofs, language | none changed |
| emitted text | `copy`, `du`, `ls` and `photos` on Windows |
| run time | a share for each word of a table answered; not measured |
| rules made less general | none |

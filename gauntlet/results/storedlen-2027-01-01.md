# A table is as long after a store as before it

*2027-01-01. Found while building [kepttable](kepttable-2027-01-01.md): a rule taken out as needless put a dead loop into `files/du.oro`, and the reason it was needed was said of one loop where it is true of all.*

```oro
var b := array { 1 : _ ∈ 0..15 }
var n := 0
push(b, n, a)
push(b, n, 2)
```

`push` makes a longer table where there is no room. The first asked nothing, since the length was known to be 16. The second asked `1 >= len(b)`, and the emitted program held a new table of 18 and a loop to copy it, which no run reaches: 30 lines, where two stores were meant.

## The law

`|store(t, i, v)| = |t|`. Staging knew it of one store, and of the loop that fills a table by a rule, and lost it at every other loop and at every test. So it is said once, where a statement's result is given its length (`sizes`, `eval/eval.go`):

- a loop's result is as long as the state it is, where that state is stored into and never exchanged: every end hands it out and every round hands it on, through a test or an inner loop too (`ir.KeptStates`);
- what a test gives is as long as what its arms give, where they agree.

A loop that gives a state another table, as `push` in a loop may, says nothing. The rule at the filling loop is gone, and so is the walk over what is staged that a kept table's length was found by.

## What knowing more broke

1. **A right program was refused**, `codec/utf16law`. `i < n - 1 && u[i + 1] >= 0xDC00` of a table one long: `n` is a part's length, which staging does not know and the prover bounds by 1. The index 1 was now seen to be outside, and was refused at sight, though no run comes there. Main refuses such a program wherever the length is a constant it knows. **An index that no entry has is now owed like any other**, and proven where its place cannot be reached. Where it can, the refusal says the run: `t[4] is an indexing, and 4 < len(t) is false here, false at: k = 3`. A table that staging holds as written has no entry to go on with, and is refused at once as before.
2. **Three programs grew.** `t = alloc(b)` is `b` itself where the copy is whole, and "whole" compared two lengths by their names; the constant 80 was now written in two places. Two constants of one number are one length.

Neither was seen by a refusal or a wrong answer in the tests. The comparison of the corpus's text before and after said both.

## Measured

41 of 954 rows of the corpus change, Go and Windows. By the text before and after, in lines:

| | before | after |
|---|---|---|
| `logic/cards`, Windows | 3,908 | 3,021 |
| `native/report-win`, Windows | 1,986 | 1,641 |
| `big/stein`, Windows | 90,104 | 89,269 |
| `callbacks/csort`, Windows | 1,831 | 1,789 |
| `files/column`, Windows | 11,579 | 11,683: a body two calls shared is now written for one of them |

`len(v)` is often printed as its number. **Go removes its own bounds checks by reading `len(v)`**, so the number could have cost one: counted with `-d=ssa/check_bce` over the 17 programs of Go's that changed, none has more, and `types/infer` has 88 where it had 90.

## Checked

`TestAStoredTableIsAsLong`: the two pushes make one table; forty pushes into sixteen places give 48, on Go and Windows. Planted: no length from a loop; an exchanged state taken for one stored into, which answers wrongly. `TestAnIndexNeverReachedIsNone` and `TestACopyOfAConstantLengthIsWhole`, each with its fault.

## Paid and bought

| | |
|---|---|
| bought | growth that cannot happen is not emitted; a class of right programs is accepted |
| compiler | +150 −45 lines |
| proofs, the whole batch's | operations inside their word 33,268 of 33,270 → **33,459 of 33,461**; loops proven to end 11,061 of 11,253 → **11,224 of 11,417**, the one more that is not being of a new program, `examples/os/without.oro`, which reads until its input is over |
| compile time | of six first compiles, the processor's time, beside other work: 62.7 s before and 63.6 after; `big/stein` 14.5 and 15.7. A first look |
| run time | not measured; of the gauntlet's files two change, a length printed as its number and the names and order of two functions |
| language | none |
| refusals | an index outside a table of a known length may say the run that reaches it |
| a rule made less general | none; two special rules are gone |

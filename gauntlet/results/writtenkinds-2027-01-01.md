# What is written is asked its kind, read or not

*2027-01-01. Found by the merge check of this batch: a false claim accepted, and older ones beside it.*

```oro
var b := array { k : k ∈ 0..3 }
b[1] := "a"
io.print_int(len(b))               // 4, and it was refused before this batch

fn g(x ∈ Array(Bool)) (Int) { len(x) }
g(b)                               // a table of integers, taken
```

**Cause.** What is in a table is typed on the IR, once the whole is staged, and the kinds were asked after what nothing reads was thrown away. A table is now known to be as long after a store as before it, so `len(b)` is 4 and nothing reads `b`: the store went, and its question with it.

Main has the same fault wherever nothing reads the thing at all: a store of a text in a table of integers, a key of another kind in a map, a text for an index. All were accepted. None gave a wrong answer, since what was wrong was never read.

**Mend.** A kind is asked of what was written. The body is kept as it was staged, and where a store, a read or a claimed table is gone from it, its kinds are asked there, by the same rules. Where nothing is gone nothing is asked twice.

## Also in the merge check

- The gate gave a table that a kept function holds a length of its own choosing. `examples/os/without.oro` was *proven, and false: an index 4 of a table of 4*; the table is always 32 long. The gate now answers with the length the place was laid down with.
- `Element.insertAdjacentText` throws `HierarchyRequestError` beside the root. Its two siblings' error is on the list of what is left unsaid, and it was missed: a row.
- Three tests quoted sentences that an index now owed, and no longer refused at sight, has changed.

## Checked

`TestWhatATableHoldsIsOfOneKind`, four wrong programs more and one right; the fault, `PlantKindsOfTheReadAlone`, was seen. 954 compiles of the corpus give the text and the messages they gave.

## Paid and bought

| | |
|---|---|
| bought | four wrong programs refused, three of them accepted in main |
| compiler | about 55 lines |
| compile time | a body is typed twice where something of a kind is thrown away; none of it seen: the processor's time of a first compile, the least of three, `weblog.oro` 6.41 s before and 6.33 after, `card.oro` for windows 4.44 and 4.36 |
| emitted text | none changed |
| refusals of right programs | none in the corpus |

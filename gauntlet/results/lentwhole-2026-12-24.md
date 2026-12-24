# A table lent to a function a host calls is written whole

2026-12-24. A wrong answer, in main, found while `Shuffle` was told what its places are ([picture](picture-2026-12-24.md)):

```oro
var t := array { 5, 6 }
rand.Shuffle(2, fn(i, j) { t := array { 1, 2 } })
io.print_int(t[0])
```

printed 5, and 1 is right. `x = t; t := u; u := x` of two tables in such a function left both as they were. The browser's `forEach`, Windows' `InitOnceExecuteOnce` and the table a host lends a method (`p` of a `Read`) lost it too.

## The cause

A table is lent to a call as a borrow: the function's region takes the buffer and hands its next version back (ADR 0171), b ↦ b′. A host carries no value of the program's from one call of the function to the next, so what is handed back is read from **the storage** when the call has ended. That is sound where b′ is a version of b, the same
storage by stores, joins and loops. `t := array { 1, 2 }` makes b′ another table: a variable of the function's own, which ended with it. An export and a definition hand b′ to their caller as a value, and were right.

## What was done

`ir/version.go` says of a function as staged which values are versions of which buffer: through stores, both arms of a choice, a loop's variables (supposed of themselves, a greatest fixed point), and a call lent the buffer. Where what a function leaves is not one, `giveBack` (`eval/object.go`) writes it in:

- its length is the lent table's, owed: *"a function writes in the table it is lent, whose length stays, and what it leaves in t is of another length"*;
- all that are left are taken before one is written, so two tables exchanged are exchanged.

Since the length now stays, the prover may know it: a table lent to a function is as long inside as outside, which it knew of constant lengths alone.

Test: `TestATableLentIsWrittenWhole`, five programs on Go, JavaScript and Windows, a reader's table, and a refusal. Faults: `PlantLentWholeLost` (56 for 12), `PlantLentWrittenAtOnce` (77 for 75).

## Paid and bought

| | |
|---|---|
| wrong answers | one, of every ordered host and every table a host lends |
| refusals | a table of another length left in one lent, which was accepted and lost |
| proofs | an index below the length of a table lent, where that length is known only at run time |
| run time | a copy of the table at each such call; none where the function stores in it |
| compiler | about 170 lines, 115 of them `ir/version.go` |
| compile time | one walk of each function given to a host that is lent a table. Not measured: owed |

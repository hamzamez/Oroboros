# A constant's table is the program's

2026-12-28. **A program that reads or writes a number with places compiles in 284 ms on Go where it took 536, and in 392 on Windows where it took 667.** It had computed the powers of ten that a double is written by, 1,234 numbers of 64 bits, seven times over, and it wrote no double.

## What it is

`lib/num` uses the doubles' module, one of whose definitions promises the length of a text it makes by those powers, and a definition's promise is decided in every program that uses its module. A static table's graph was kept by the evaluator that computed it ([call by need](peg-2026-12-19.md)); but an evaluator is made for each definition decided and for each attempt at an entry.

A constant's rule stands in no environment. What it is depends on nothing of whoever reads it, so it is the program's, and is computed once.

## What was looked at first

**The verdict itself kept on disk**, so that a library's definition is proven once a machine ([modular-research](../../docs/modular-research.md) §4 item 5). With the arithmetic's answers stored, the 35 definitions that program decides took some 35 ms together, beside other work, but for the one that computes the table, 225. So the table was the cost and not the proof. The verdicts stay as they are.

## Measured

`num.scaled` of a text, the median of nine, ms: Go 536 → 284, browser 191 → 177, Windows 667 → 392. The corpus emits the same, 481 programs on four targets.

## Paid and bought

| | |
|---|---|
| compile time | above; a program with no constant table, none |
| compiler | +20 lines |
| emitted text, proofs | none changed |
| witness | `TestAConstantsTableIsComputedOnce`, with its fault |

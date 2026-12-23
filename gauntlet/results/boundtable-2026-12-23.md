# A table bound before a loop is made before it

2026-12-23. Found by the worker of Go's http packages ([golib-http](golib-http-2026-12-22.md) item 2, [stdmerge](stdmerge-2026-12-22.md)'s list): a table written before a loop and wanted whole inside it was made at every turn.

```oro
data = array { k mod 251 : k ∈ 0..65535 }
loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, crc32.ChecksumIEEE(data)) }
```

The answer was right and the work was not where it was written ([ADR 0071](../../docs/decisions/0071-work-stays-where-it-was-written.md)). The same cause had a worse case nobody had reported: a buffer that starts as a table, `var b := t`, is
filled by a loop that reads t at each index, so **the whole literal was made again for each element copied**.

**Why.** A static table is a value: read at an index it is its element, and nothing is made. Where a table is wanted whole, by a host or at an index known only at run time, it was made there. ADR 0071 counts evaluations for a term, and a value is copied freely;
making it is no evaluation of the term but is work all the same. Tables of constants had been given a place in front of the loop (`constTable`); the others had none.

**What.** Where a static table was written is noted, and it is made at the least place that has it once: in front of the outermost loop entered since ([eval/bound.go](../../eval/bound.go), `ahead`). It is no hoisting of invariant code, which the ADR refused: what is
written inside a loop stays inside. `alloc(t)` asks for a table of its own, at each turn, and has it.

**What must not move.** In front of a loop, what its guards say is not known. So a table by a rule stays where it is read if it owes a claim, if its arithmetic is of a value a guard spoke of (`(a * 100 + k) mod 256` behind `a >= 1000 -> …`, refused as unproven when moved; `PlantGuardForgotten`), or if it needs a
value the loop makes. A function given to a host makes its own.

**What failed first.** Everything known of conditions was dropped for the table's making, where only what the loop had learned should be: `examples/text/uses.oro` gained a test of nil it had passed already.

| | before | after |
|---|---|---|
| CRC-32 of a table of 65,536 by a rule, 100 times | 4,840–5,190 µs | 243–244 µs |
| a buffer started as a table of 16, 1,000 times | 12.7–13.7 µs | 3.1–4.4 µs |

`TestATableIsMadeWhereItWasWritten`, with `PlantTableMadeEachTurn` and `PlantGuardForgotten`: six functions, the tables counted before each loop and in it.

**Left**: a table written outside a function given to a host and wanted in it is made at each of its calls, as a table of constants is: the function's captures would hold it. And a rule that reads a place is made where it is read.

## Paid and bought

| | |
|---|---|
| run time | above, 20 and 3 to 4 times faster; no program slower |
| emitted text | `examples/text/uses.oro` (Go) and the differential case `lexorder` (four targets), each a literal made once where it was made for each element |
| compile time | not measured apart; one map written for each static table |
| code size | the same number of lines |
| proofs | the same: 8,479 of 8,481 operations, 1,777 of 1,826 loops |
| refusals changed | none |
| compiler lines | 190 |

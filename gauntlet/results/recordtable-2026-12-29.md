# A table in a record is written where it lies

2026-12-29. A list is a table and a count. `l.t[i] := v`, a table in a record written by element, was refused; `put(l.t, i, v)`, which was taken, copied the table at each round of a loop. Both are the store at a compound selector ([ADR 0310](../../docs/decisions/0310-a-table-in-a-record-is-written-where-it-lies.md)).

## What was built

- **`p.t[i] := v`**, through as many records as there are, in a cell of one's own, in one lent, and beside other places in one assignment (`core/jparse.go`, `core/desugar.go`).
- **What its scope writes by element, a `var` holds in a buffer from its first value** (`eval/ownfirst.go`), read off the scope's text, a function's through the places it is lent. A table written on one way of an `if` was copied at every later store: the ways joined as a value.
- **A `var` of a `var` is its own**, which [local.md](../../docs/spec/local.md) §1 said and the compiler refused at the first store.

## What it is worth

A loop of 100,000 rounds that writes a record's table of 100,000 entries, through two functions, at every second round. Whole processes, three runs each, among which a program that does nothing takes 0.14 to 0.15 s:

| | before | now |
|---|---|---|
| Go | 4.01 to 4.10 s | 0.15 to 0.16 s |
| Windows | 0.39 to 0.40 s | 0.14 to 0.15 s |

The five pairs of programs written once with a record and once with a plain table and a count come to the same Go, but for the names.

## What failed first

- **A test passed for another reason.** A function that only lends on what it is lent, `fn put(l) { … put1(l.t, …) … }`, was not read, and the count of tables made was right all the same on Go, by the loop's older rule. Timing the program on Windows showed it: no quicker than before. The test asks the case now.
- **A window's table was refused.** What a window procedure keeps is static, and that is found by staging the procedure once for what it touches. The trial read the `var` as the buffer it now is, and `was = s.name; s.name[i] := v; was[i]` was a read of what is written over. The trial reads values, as the slot will.
- **A buffer filled by a rule had forgotten its length**, so the same window's state was a table "of no known length". A store changes no length, and neither does a loop of them.

## Paid and bought

| | |
|---|---|
| bought | a list, a queue or a machine kept as one record, written in place: 4.0 s to 0.15 on Go, 0.4 to 0.15 on Windows |
| compiler | 353 lines added, 53 taken out |
| language | `p.t[i] := v`, which was refused |
| compile time, emitted text | of the batch together: [corpus](corpus-2026-12-29.md) |
| refusals changed | the one of `p.t[i] := v`, gone |
| rules made less general | none |

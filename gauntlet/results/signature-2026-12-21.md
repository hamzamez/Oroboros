# One signature a call: 2026-12-21

[ADR 0261](../../docs/decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) item 1, the first of the plan hamza approved this day.

## What it was

What a call does with a table it is given was read off the declaration's flags in four places. The window's rule took a declaration that says nothing for one that may write the table and keep it; release took it for one that keeps
nothing, wherever the call answers no table. So the storage of a table a host may still hold was given back and could be the next table's.

**No wrong answer is known of it.** Every declaration of Win32's says what it does with a table it is given (a script read them: none silent), and the one address a call answers of a table it was lent, `lstrcpynA`'s, is taken by no call
(`cmd/build/address_test.go`). A declaration of a program's own (book §24.4) could reach it: `held.keep` in the test, whose table was freed after the call.

## What was built

`emit/signature.go`: of each parameter, whether the call may write it and whether it may keep it, unsaid the top of both; of each answer, whether its memory is new. `linear` and `inout` are the row (written, not kept). It is read by the window's
rule, the observer's, the table a call may write, the segment a host reads, and release, which now keeps what a host's call may keep: a leak, where it was a use after free.

## Witnesses

- `TestACallsSignatureIsItsDeclarations`, the ADR's table row by row; `PlantUnsaidIsNothing`.
- `TestATableTheHostMayKeepIsNotReleased`, two calls that differ by the claim alone, one table freed and the other not; `PlantHostKeepsNothing`, release as it was, under which both are.

## Not built

- The test's rows are made as the loader makes them, not read from a declaration's text.
- What is known of an object, and a read a printer moves, still ask `pure` alone: item 2.
- A text a host's call is given has no row: it has no memory another name may write, and whether a host keeps its address is not asked.
- Pure calls on release's side are as they were.

## Paid and bought

| | |
|---|---|
| bought | one answer to what a call does with a table, where there were two; a latent use after free gone |
| emitted text | none changed by it: the corpus differs from the baseline by the last batch's ten, as before the step (`check -only emission`, 1,232 runs) |
| proofs, refusals | none changed, by the same run |
| language, declarations | none |
| compiler | 61 lines new, 26 added and 32 removed elsewhere, generated files aside |
| tests run | `emit` whole; `ir`'s of release, windows, texts and numerals; `cmd/build`'s of windows, segments and lent tables. Not the whole check, nor `-witnesses`, owed at the end of the changes to this analysis |
| compile time | not measured apart; the step's sweep read 1.48 times the baseline, unjudged on a machine in use, and the accept is owed since before it |

# A struct's table field is moved into its cell and out at its read

Date: 2026-11-25. Item 4 of [assessment-2026-11-24b](../../docs/assessment-2026-11-24b.md)'s plan
(hamza, 2026-11-24: "plan approved, go ahead"): the copy a table field makes for its call
([tablefield](tablefield-2026-11-24.md), ADR 0136 item 1) was never released, one region a call.

## The law

The release pass reads ownership as counted fractions (ADR 0096): a table is owned when its storage
has one reference at a time, and a move passes that reference on. A struct's reference is a product
of its leaves, so writing the copy into it is a move of the copy into the product, and the host's
call borrows the product. Reading the leaf back is the product's projection, and the projection
returns the same storage (the printer reads the copy back, not the field's pointer). So
`ref(…, c, …)` then `g = get(ref, j)` is the move c ⊸ g across a borrow, exactly as a π renames
a value, provided the projection happens once and the product goes nowhere else: then g is the
storage's one reference after the read. Any other use of the cell (a second read of the leaf, the
cell yielded, carried into a loop or passed to a program function) leaves the copy escaping: a leak,
never a use after free.

## What was built

1. **`ir/release.go`**: `cell-ref` records, for each table leaf with exactly one `cell-get` after it in
   the same region where the cell meets nothing but host calls and its reads, a move to that read
   and the edge from it to the copy (`fieldRead`); every other argument escapes, as every argument
   of the statement did before. W11 re-derives ownership through the same moves and edges.
2. **`ir/fieldrelease_test.go`**, `TestATableFieldsCopyIsReleased`: the menu program's export has
   one free more than with the copy escaping (THE PLANTED FAULT `PlantFieldCopyEscapes`), W11
   accepting it; `fieldRead` on functions built by hand, a leaf read once owned, read twice not, the
   cell yielded not, and `PlantFieldReadTwice`, the condition removed, moving the twice-read leaf:
   its second read would own the storage the first still reads.
3. **The documents**: llvm.md §6b, ir.md's W11, ADR 0136's built items.

## Measured

A loop of 100,000 GetMenuItemInfoA calls, each lending a 4 KiB `dwTypeData` and reading its first
byte, on windows, warm and serial, in one window, the binary of 18d4508e against this one:

| | peak working set (sampled every 5 ms) | run time (five runs) |
|---|---|---|
| the copy escaping | 771,764 and 772,664 KiB | 278, 278, 279, 280, 288 ms |
| moved into the cell and out | 4,272 and 5,788 KiB | 33, 33, 33, 34, 41 ms |

The time is the allocator's: a dead region serves the next request of its class (ADR 0100), so each
iteration's copy reuses the last one's pages where every copy took fresh ones.

## What failed first

Nothing in the rule: the menu program and the loop compiled and ran first time. The loop's first
form put the `var` around the loop's `again` (*local state around a jump*), a program written
wrong; its cell is in a block of its own.

## What was not built

- A leaf read twice, or a cell crossing a region: the copy leaks there, as before.
- A table field of a struct passed to a program function (none: a struct cell reaches only a host).
- The other leaves' copies, a list of C strings (ADR 0163) and an Option's string, which are
  encoded per call: they are not table leaves of the reference read back, and nothing reads them
  after the call, so their storage is the encoding's (a table the call reads, released as any).

## Paid and bought

| | |
|---|---|
| compile time | one scan of the region after each struct reference; not measured apart; the full check noted 1.20× the baseline's median, not judged |
| run time | the loop above 278 → 33 ms; one free per call in every program that lends a table field |
| memory | the loop above 772 MB → 4–6 MB |
| code size, emitted text changed | none in the emission corpus, byte-identical on 864 runs: no program there lends a table field (`examples/trp/dialogs.oro` emits no function alone); the book's menu program gains one `HeapFree` |
| proofs, refusals | none changed |
| compiler lines | `ir/release.go` +85, `ir/fieldrelease_test.go` 78 |
| a rule made less general | none: one more move the release pass follows |

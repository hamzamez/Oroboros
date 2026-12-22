# A large program's compile: what was quadratic: 2026-12-22

The plan's item 2, its first part ([modular-research.md](../../docs/modular-research.md)). hamza's brother rewrote a tool in the language: 156 KB of source, 4.4 GB and 2 min 38 s to rebuild. The largest program of the corpus is 209 lines, so programs were made for it: `l` one function of n plain statements, `p` n definitions called once each, `d` layers that each call the one below twice.

## What was found

| program | | memory, before | after | time, before | after |
|---|---|---:|---:|---:|---:|
| `l1600` | one function, 1,600 statements | 1,544 MB | **178 MB** | 3.5 s | 1.0 s |
| `l800` | | 435 MB | 143 MB | 1.1 s | 0.6 s |
| `p400` | 400 definitions, 2,007 lines | 389 MB | 248 MB | 2.0 s | 1.0 s |
| `d10` | 10 layers, 63,495 lines of IR | 387 MB | 393 MB | 7.3 s | 2.2 s |

The times are one run each, some beside the night's check: the memory is what is claimed, and the times' direction.

Three causes, each a cost of the compiler's and none of the program's:

1. **A block is a λ under each of its bindings, over all the rest**, and closing, opening or shifting one copied all the rest: n² nodes, 4 GB allocated for `l1600`, 0.5 GB of it held at once. A rewrite that changes nothing under a node is that node now (`core/term.go`), and a variable is in the few statements that use it.
2. **A named copy of each λ was made as it was read**, for one message to quote: n² again, 56% of `p400`'s heap. It is made where the message is written (`eval/syn.go`).
3. **What a host type inverts to was searched for each value** among every type the target declares, which Go's library made thousands: a quarter of `d10`'s compile. The inverse is an index of the target, made once (`ir/typing.go`).

Whether the tool's 4.4 GB is these is not known until its source is here. `d` is the other cost, the copies themselves, and its memory did not move: that is modular-research's.

## Witnesses

The IR, the emitted text and the messages the same with and without, 285 compiles of the corpus drawn at random over Go, windows and the browser, and 78 before them; and the whole corpus by the check's sweep, 1,540 compiles, whose one change is [ruleobject](ruleobject-2026-12-22.md)'s. `TestALongFunctionsTermsAreShared`: what a block makes is in proportion to its length, and `PlantRewriteCopies` makes it four times for twice.

## Paid and bought

- **Bought**: as above. **Compiler**: about 90 lines. **Language, refusals, emitted text**: none.
- **Owed**: `d10`'s memory; a corpus program long enough to have shown this; and **Go's compiles, 0.2 to 0.3 s slower since Go's library was joined**: `check -timing` on b6b40dd3 asked for a review, which was not accepted (`sum` 199 ms to 501, `hailstone` 192 to 373, `hello` 152 to 333; the browser, Java and windows as they were).
  Every compile reads the whole library, and the plan's item 3 is to read what the program names.

# tokenpath: a product takes a dead region, and Catalan's numbers pass Go (2026-12-20)

The plan's item 4, Catalan's numbers at C(1500), recorded at 1.17 times Go by hand ([rowasm](rowasm-2026-12-19.md)): a profile first. [ADR 0255](../../docs/decisions/0255-a-token-is-consumed-once-on-every-path-of-its-callee.md).

## What the gap was

**Part of it was the reference.** The program keeps its numbers in a map and the Go it was compared with kept them in a slice. Like for like, on a quiet machine, milliseconds, best of 30 interleaved:

| numbers kept in | ours | Go by hand |
|---|---|---|
| a map | 147 | 146 |
| a table, a slice | 144 | 128 |

**The rest was one allocation a step.** A round of s + a·b has two regions die, the old sum and the product, and asks for two. ADR 0100's token took one round; the product's operation had no token variant, since it makes its result by a
different allocation for each algorithm it chooses, so its region was freed and asked for again: 1,159,634 requests of the heap. An emulation by hand, a block kept from one step to the next, left 3,022 and took 117 ms.

## What was built

A token variant consumes its token once **on every path**, where it was one allocation for all of them. `mul`, `sqr`, `div` and `rem` have one now. W12 counts the uses on each path of the variant, from its text.

## Measured

Windows, milliseconds, best of 7 to 18, interleaved, the machine quiet, every build printing Go's digits:

| | before | after | Go by hand | |
|---|---|---|---|---|
| C(1500), numbers in a map | 148 | **122** | 146 | 0.84 |
| C(1500), in a table, Go's a slice | 143 | **117** | 128 | 0.91 |
| C(3000), in a map | 1,480 | **1,346** | 1,602 | 0.84 |
| C(3000), in a table | 1,463 | **1,321** | 1,530 | 0.86 |

The emulation took 117 at C(1500), as the rule does. The other programs whose text changed, each answering the same: `popcount` 6.73 and 6.68, `stein` 6.54 and 6.43, `horner` 6.52 and 6.48, `pidigits` 15.15 and 14.83, `catalan` to 200 7.67 and
7.22; π at 6,000 digits 406 and 406.

## Paid and bought

| | |
|---|---|
| run time | 18% less of a sum of products at C(1500), 9 to 10 at C(3000) |
| code size | 2.5 and 1.5 kB of 59 and 57 for Catalan, 7.7 of 69 for the digits of π: a second copy of an operation where both forms are called |
| compile time | a variant more of each operation used so, once a machine (the instance store) |
| proofs, refusals | none changed |
| emitted text | 11 programs of large numbers on windows |
| compiler lines | the same: the pass 15 more, its check 15 fewer by one rule for both |

## Witnesses

`TestAProductTakesADeadRegion` (`PlantTokenOneAllocation`), `TestAVariantNeedsEveryPath` (`PlantTokenAnyBuild`, which W12 refuses), `TestAVariantsTokenIsConsumedOnceOnEveryPath`, W12 on twelve functions written out, four right and
eight wrong; and 360 random loops over integers with every region tracked, 1,789 runs: none lost, none used after, none freed twice.

## Found on the way

- **A correct program refused on windows**, two of those 360, and one of the two by the compiler itself: *IR_P does not verify: %2214 is int and flows into HeapAlloc's argument 3*. It is refused by the code before this too, and mended by [novalue](novalue-2026-12-20.md).
- The giving back of a token on a path that makes no result was built first. No instance has such a path, so nothing ran it, and it was taken out.

## Not built

Two requests of π's round still go without, and two regions are freed in the same stretch of the round, before its last branch: a token handed on from there would serve the next round, as an arm's does.

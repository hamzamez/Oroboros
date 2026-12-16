# 0242 — A loop's numerals go round with it on the LLVM layer, and a region records its capacity

Date: 2026-12-16
Status: **Item 3 reversed by [ADR 0245](0245-one-allocator-subsumes-the-frame-and-the-record.md)**; items 1, 2 and 4 wait for a program that measures a need. Accepted (hamza, 2026-12-16: "I agree to all 4", on [frame-research.md](../frame-research.md) §9's questions 1 to 4). **Extends
[ADR 0238](0238-a-loops-integers-live-in-objects-that-go-round-with-it.md)** from Go's objects to the LLVM layer's regions, and **reverses
[ADR 0100](0100-a-dead-region-serves-a-request-it-fits.md)'s "Why not" on recording a region's capacity**. Item 3 built, the record naming the region's allocator too: the heap's, the pages' or the frame's ([record](../../gauntlet/results/record-2026-12-16.md)).

## Context

A program's values have two shapes of lifetime ([frame-research.md](../frame-research.md) §6). Those nested in a call are the frame's (ADR 0241). Those a
loop carries cross calls, and their least storage is a colouring of the loop's interference graph, the most values alive at once (Chaitin 1982; Hack, Grund
and Goos 2006). ADR 0238 built that colouring on Go, where `math/big` writes into an object it is given, and took the digits of π on Go to 1.08 times Go by
hand.

On windows a dead region reaches a result only where ADR 0125's token meets the call. The digits of π make some 130,000 allocations no token met: `add`,
`mul` and `mul_small` called with none, a token of the wrong class, the quotient. Go by hand and GMP write every result into an object the caller owns,
grown in place.

## Decision

1. **ADR 0238's colouring on the LLVM layer.** A loop's round begins with the regions of its owned variables and K spare ones, K the most any path asks for
   at once; an operation writes its result into a spare one; a name that dies gives its region back; a continue hands them all to the next round. The spare
   ones are K more variables of the loop.
2. **An instance writes into a destination.** Its result's storage is a region handed to it, the general form of ADR 0125's token: the token is a spare
   region and its capacity. A region too small for the result is released and one of the result's class is allocated, as `reuse_fit` does.
3. **A region records its capacity**, in the word before its table, so a table's length and elements stay where every reader finds them. A release frees
   by the capacity's class, not the length's: a numeral that shrinks across 64 KB in a region it reuses is still freed by the rule that made it.
4. **W12 checks a destination** as it checks a token: owned and spare at the call, consumed once on every path, its capacity its own word.

## Why not

- **Token variants of `div` and `mul`** (the plan of 2026-12-15). They are the colouring's local form, one dead region met at one call; the colouring
  carries the spare regions round the loop so every operation finds one. They are superseded.
- **The class of the length**, as now. A region reused for a shorter numeral would be released by a smaller class, and across 64 KB by the wrong
  allocator, VirtualFree against HeapFree.
- **The capacity in the table's own header**, after the length. Every reader of a table, a host's buffer among them, would find the elements a word later.
- **Growing by the host's `HeapReAlloc`.** It copies what the destination held, which is dead.

## Consequences

- The digits of π on windows reach Go by hand's model: no allocation once the loop runs, with ADR 0241.
- Every region on the LLVM layer is a word longer, and `region` and `release` read and write it.
- ADR 0125's tokens stay where no loop carries the regions.
- No change to the surface.

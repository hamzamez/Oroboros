# 0245 — One allocator subsumes the frame and the record

Date: 2026-12-16
Status: Accepted (hamza, 2026-12-16: "yes, follow that path and see where it lands", on reversing both once one allocator was built;
"simpler is usually better … we always take the better design even if it means rewriting everything"). **Reverses
[ADR 0241](0241-a-region-that-dies-in-the-call-that-made-it-is-the-frames.md)** and **[ADR 0242](0242-a-loops-numerals-go-round-with-it-on-the-llvm-layer.md)
item 3**. Built with [heapone](../../gauntlet/results/heapone-2026-12-16.md).

## Context

ADR 0241 put a region that dies in the call that made it in the frame: the regions of one activation form a laminar family, which a
stack serves, the next call taking the addresses the last gave back. ADR 0242 item 3 put a record before every table, its block's
request and allocator, so that a release need not read the table's length and a frame's region and a heap's could share a class.

[ADR 0244](0244-one-allocator-the-heap-by-classes.md) made every region the process heap's, by one class. Then:
- **the heap is already that stack.** Its free list for a class is last in, first out: a block freed in a call is the block the next
  request of its class receives, as the frame's addresses were. The frame saved only the call, and measured with code placed alike it
  bought the digits of π nothing distinguishable from noise and the JSON tokenizer 1.5%;
- **HeapFree needs neither the size nor the allocator**: it gives any block back whole by its address. A token's fit can read its
  table's length: a block that once held a longer table is then underestimated, a reuse missed, never a block freed by the wrong rule.

What the frame cost: a pass, W11's frame rule and five planted faults, a rule keeping a frame inside its definition's block, the
outliner's exception for the frame's own term, fixed slots, the stack's reserve given to the linker, ntdll's `memset`, and six tests
that switched it off; and the record, 8 bytes a table, its encoding twice rewritten, and TinyRetroPad 3 KB.

## Decision

1. **No frame.** The frame pass, W11's frame rule, the frame's terms, `os.frame_max`, the stack's reserve and `memset`'s runtime are
   removed.
2. **No record.** A table begins its block again; `release(t, n, w)` is `HeapFree(t)`, and a release the OS refuses stops the run.
3. **A token fits where the request's class is at most its table's**, `class(b(n, w)) ≤ class(b(k, w))`: one allocator gives a longer
   block back whole, so a shorter table may take it.

## Why not

- **Keep the frame for its 1.5%**: everything above, for a gain the heap's free list nearly gives.
- **Move the frame after outlining**, which would remove its block rule and the outliner's exception: still a pass, a rule and a
  stack's reserve for the call's cost alone.
- **Keep the record for capacity**: its one use left is a fit a little more often, which no measurement asks for.

## Consequences

- The LLVM layer's storage is one allocator, one class and R1b/R1d's tokens.
- ADR 0242's items 1, 2 and 4, objects going round with a loop, wait for a program that measures a need; [heapone](../../gauntlet/results/heapone-2026-12-16.md)
  found none at 6,000 digits of π.
- What stays from the frame step: a table's zero is the empty table (a wrong answer fixed), and code is placed alike when timed.

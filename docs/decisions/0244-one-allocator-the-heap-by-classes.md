# 0244 — One allocator: the heap, by classes

Date: 2026-12-16
Status: Accepted (hamza, 2026-12-16: "follow the algebra … if the results or the algebra points to something simpler, let me know about
it"). **Amends [ADR 0092](0092-a-tables-storage-is-an-operation-and-the-allocator-a-term.md)'s term and
[ADR 0107](0107-a-region-is-answered-by-its-capacity-class.md)'s classes**: the 2¹⁶ threshold to VirtualAlloc is gone. Built with
[heapone](../../gauntlet/results/heapone-2026-12-16.md).

## Context

Since ADR 0092 a region of 2¹⁶ bytes or more was VirtualAlloc's and smaller ones the process heap's, and ADR 0107's classes were the
heap's powers of two and VirtualAlloc's pages, negated so that the two were apart. The threshold came with the allocator template
ADR 0092 replaced. One measurement kept it (llvm-2026-11-02): the sieve's 200 KB zero-filled table 10% slower when the heap cleared it,
where VirtualAlloc's pages come zero.

Measured again with code placed alike ([heapone](../../gauntlet/results/heapone-2026-12-16.md)):
- the digits of π grow further behind Go by hand as their numerals grow, 0.92 times at 1,000 digits, 1.57 at 12,000: past 2¹⁶ bytes
  every numeral an operation makes is a VirtualAlloc, its page faults and a VirtualFree;
- the sieve at 200 KB and at 33 million elements runs alike either way.

## Decision

1. **Every region is the process heap's**, HEAP_ZERO_MEMORY where the region reads its fill. The heap takes its largest blocks from
   VirtualAlloc itself and keeps what it frees.
2. **One class**: powers of two from 64 up to a mebibyte, and past it the request's pages, ⌈b/4096⌉·4096, so a huge table wastes a
   page and not half itself. Monotone and idempotent, as ADR 0107 asks; a class is now a number of bytes, never negative.
3. **A release is HeapFree**, whatever the class.

**Amended 2026-12-31** ([heapkept](../../gauntlet/results/heapkept-2026-12-31.md)): the largest class is the largest block the heap keeps, 1,008 KB in 64 bits and 504 in 32, and no power of two, since a
mebibyte is asked of the system at each request; and a program's image says that what is given back stays in the heap, 64 MB of it. "Keeps what it frees" above was true of a block that stands before another, and
not of one at the end of what the heap has committed.

## Why not

- **Keep the threshold**: the scaling it costs, measured; the zeroing it saved is not measurable.
- **VirtualAlloc for a zeroed region and the heap for a raw one**: two allocators chosen by need, the record naming which. It is
  more machinery for a gain no measurement shows.
- **Powers of two at every size**: a table of a little more than 2ᵏ bytes takes twice its size, which past a mebibyte is memory,
  not slack.

## Consequences

- π at 12,000 digits on windows 1.57 → 1.15 times Go by hand; at 6,000, unchanged.
- The OS layer's `region`, `region_raw`, `release` and `class` lose a branch each; the record's `holds` reads one class.
- The capacity law's witness checks the class from 2¹⁶ to 2²⁴ against the heap's own block sizes.

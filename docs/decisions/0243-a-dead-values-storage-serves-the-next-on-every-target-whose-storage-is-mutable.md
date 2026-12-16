# 0243 — A dead value's storage serves the next on every target whose storage is mutable

Date: 2026-12-16
Status: Accepted (hamza, 2026-12-16: "the 5 not our numerals we don't do it for now, but we generalize the model for everything else that is not
immutable"). **Generalizes [ADR 0100](0100-a-dead-region-serves-a-request-it-fits.md), [0125](0125-a-dead-region-crosses-a-call-as-the-callees-token.md),
[0241](0241-a-region-that-dies-in-the-call-that-made-it-is-the-frames.md) and [0242](0242-a-loops-numerals-go-round-with-it-on-the-llvm-layer.md)** from the
LLVM layer to every target.

## Context

The equation `release(p) ; q ← region(b′) ≡ q ← p` and ownership's fixed point are properties of the IR, computed on every target. Only the LLVM layer
realizes `reuse` and `discard` (`ir/reuse.go`), so on Go and the browser every table the program makes is a fresh allocation, zeroed, and the collector's
work. A collector makes reuse needless for correctness, not for speed ([frame-research.md](../frame-research.md) §7).

## Decision

1. **Wherever a host's storage is mutable, a dead value's storage serves the next request it fits**, by each host's own construct:
   - Go: a slice's capacity is its region's, `t = old[:n]` when `cap(old) >= n`, no clearing for a table born full (ADR 0097); `math/big`'s objects go round
     with their loop (ADR 0238, built);
   - the browser: a typed array at equal length, or with its length kept beside it.
2. **A host's immutable values are the host's**: `BigInt`, `BigInteger`, a host's strings. Our numerals are not put in their place.
3. **Each realization is kept where it is measured faster** than the fresh allocation it replaces (ADR 0008), and its tokens are checked as W12 checks them
   on the LLVM layer.

## Why not

- **K(ℕ\*) in place of `BigInt` on the browser.** hamza, 2026-12-16: "not our numerals, we don't do it for now". π on the browser takes 1.88 s, 4.4 times
  Go by hand (frame-research.md §7), and stays the host's.
- **Leave every target but LLVM to its collector.** Allocation, zeroing and collection are costs a hand-written program avoids by keeping its buffers.
- **The plain JVM**: kept only until Android's first program runs ([ADR 0039](0039-the-targets-are-go-windows-android-and-the-browser.md)), so no work only it would use. Android's ART has the same arrays,
  and takes this when it is a target.

## Consequences

- `reuse` and `discard` are realized in Go's and the browser's targets, and the reuse pass runs there.
- Go's and the browser's emission change wherever a dead table meets a request it fits.
- No change to the surface.

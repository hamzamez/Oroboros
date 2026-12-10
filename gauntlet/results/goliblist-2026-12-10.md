# container/list: a word of the free monoid, its operations acting on it, 2026-12-10

**What it was.** A package new to the coverage list, after container/ring, chosen by its algebra.

**The algebra** (list.oro's header).
- **A list is a word of the free monoid** over its elements, read front to back.
- **Building it.** PushBack appends and PushFront prepends, so pushing front reverses the pushes. PushBackList is
  concatenation, l ++ m, with m left as it was. Reading back to front is the word reversed.
- **Acting on it.** MoveToFront and its kin permute positions, keeping the multiset; Remove deletes a position and answers its
  value; InsertBefore and InsertAfter insert at one.
- **The ends.** An element's Next past the back and Prev before the front are nil, the niche of `Option(Element)` (`repr
  Element niche`, as pem's Block). A program walks a list as a loop over an `Option`.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/list.oro`, and `listReference` in golib_test.go. A list is read by walking Next from Front, or
Prev from Back, comparing each element's label (its `any`, read back by `go.as(go.Value, Int)`) with a table.

| law | printed |
|---|---|
| PushBack 0..4 reads 0..4 forward and 4..0 backward; PushFront 0..4 reads 4..0; Len 5 | true true true 5 |
| [0, 1, 2] PushBackList [3, 4] reads 0..4, Len 5, the argument unchanged | true 5 true |
| MoveToFront(3) gives [3, 0, 1, 2, 4]; Remove(Front) answers 3 and leaves [0, 1, 2, 4]; InsertBefore(9, 2) gives [0, 1, 9, 2, 4] | true 3 true true |

The program's 12 operations and 11 loops are all proven, the walks bounded by a fuel of 64.

## What failed first

- **The host check knows no method over Go's `any`.** The survey generates none, so PushBack, PushFront, InsertBefore,
  InsertAfter and Remove are exempted with that reason, declared over `go.Value` (ADR 0045).

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | container/list: `List`, `Element` and its niche, `New`, and the 17 methods |
| coverage | 1,774 of 2,316 → 1,794 of 2,336 (container/list joins, 20 of 20) |

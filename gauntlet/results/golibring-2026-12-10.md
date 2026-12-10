# container/ring: the cyclic group ℤ/n acting on itself, 2026-12-10

**What it was.** A package new to the coverage list, chosen by its algebra: a ring is a group's regular action.

**The algebra** (ring.oro's header).
- **The action.** A ring of n elements is ℤ/n acting on itself: Move(k) is the action of k, so Move(k) after Move(j) is
  Move(j + k), Move(n) is the identity, and Move(k) depends on k mod n.
- **The generators.** Next is Move(1) and Prev is Move(−1). Len is n.
- **Link and Unlink.** Link joins two disjoint rings into one whose length is the sum. Unlink(k) takes k elements out as a ring
  of their own, the inverse on lengths.
- **The labels.** Each element holds a Value, Go's `any`, which the program writes as its position and reads back by
  `go.as(go.Value, Int)` (golibmodel's assertion; langset's `Int` as a static argument).

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/ring.oro`, and `ringReference` in golib_test.go.

| law | printed |
|---|---|
| on a ring of 7 labelled by position: Move(k) after Move(j) is at (j + k) mod 7 for every j, k in 0..13; Move(7) at 0; Prev = Move(−1); Next at 1; Len 7 | 196 0 true 1 7 |
| a ring of 3 linked in gives a ring of 10; Unlink(3) gives back a ring of 3 and leaves 7 | 10 3 7 |

## What failed first

- **A narrowed argument.** `New(n ∈ 1..2^31)` was refused by the host check, which accepts a narrowing of a result's range but
  wants an argument's stated by `where`. It is written `n ∈ Word where n >= 1`, since New(0) is nil, no ring.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program; no corpus program changed |
| compiler, language lines | none |
| declarations | container/ring: `Ring`, `New`, Len, Move, Next, Prev, Link, Unlink, Value, SetValue (the field's projection and write, exempted) |
| coverage | 1,766 of 2,307 → 1,774 of 2,316 (container/ring joins, 8 of 9) |

## Not built

- Do, a callback over a host's `any`; container/list and container/heap (heap's Interface is the host calling the program's
  methods, cause B).

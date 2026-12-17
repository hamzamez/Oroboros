# A loop's token at every node of its round (2026-12-16)

**Reversed the same day and restored the next night** (tokenarm-2026-12-16): a random loop run with storage lost a cell at seed
597402347302. The cause was a stale pointer in the rewrite that hands an allocation its token, present under the arms' rule
too, and not this rule's algebra. With it fixed, the rule stands.

ADR 0242's remaining items 1, 2 and 4 (reuse round a loop on the LLVM layer), first step: R1d (`ir/reuse.go`) handed a loop's
back-edge token to an allocation in a terminal arm of the round alone. The digits of π make most of a round's numerals before
its last branch, so those took none and drew a fresh region each round.

## What changed

- **R1d at every node of the terminator tree.** An allocation at any node may take the token, which it consumes on every path
  below that node and gives back on every other path. W12 (`CheckReuse`) was unchanged: it already walks each arm's ancestors.
  π's round now calls `nat.add~tok` ×3, `nat.mul_small~tok` ×8 and `nat.sub~tok` ×2. Before, it made one call each to plain
  `add` and `mul_small`.
- **The planted fault** `PlantTokenLeavesOnly` puts the old rule back. Its witness is `TestATokenReachesTheRoundsPrefix`
  (`ir/tokcall_test.go`), on `examples/big/pidigits.oro`.
- **`cmd/build` reads `ORO_PLANTS`**, as `gen` does. Without it, a comparison built with the fault on was built without it,
  so it compared two identical builds.

## Measured

π at 6,000 digits on windows, code placed alike (`layouts.py`, 3 function orders × 7 runs, plain and 64-byte aligned):

| build | plain, median of bests | aligned, median of bests |
|---|---|---|
| tokens at terminal arms | 565.3 ms | 563.4 ms |
| tokens at every node | 552.7 ms | 557.1 ms |

That is about 1–2%, inside the laptop's noise floor, but the same sign across six layouts.

**What carries the gap, per operation** (20,000 operations on a 40,000-trit numeral, ours against Go's `math/big`, best of 7):

| operation | ours | Go | ratio |
|---|---|---|---|
| add | 91.0 | 145.1 | 0.63 |
| sub | 99.3 | 145.5 | 0.68 |
| product by a word | 91.4 | 157.0 | 0.58 |
| quotient by a 500-digit numeral | 4,174 | 1,991 | 2.10 |

Only the division is slower than Go, and it alone accounts for π's 1.23–1.30. The profile puts 98.7% in `nat.div`: one table
per quotient digit (`msub`, then `addv` for each correction), each a heap allocation and a copy of the remainder. The
classification is **compiler** (the library's algorithm), not the memory model: the rendering's Algorithm D (`kdlevel`)
already runs in place.

## Paid and bought

- **Compile time:** one more walk of a loop body's terminator tree, not measured apart; the check's compile times are noted, not judged.
- **Run time:** π 1–2% faster.
- **Code size:** unchanged in count; 2 emitted modules changed (π, and the render case's give-backs 5 → 3).
- **Proofs, refusals:** unchanged (6,035 of 6,037; 1,349 of 1,467).
- **Lines:** `ir/reuse.go` +15, the test +30, `cmd/build` +3.
- **Rule made less general:** none; R1d's rule is more general.
- **Owed, found on the way:** `TestRandomGuards` seed 655399202 refuses a program on Go at the commit before this step too
  (not-built.md).

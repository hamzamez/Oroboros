# K(ℕ*) into the LLVM layer, its parameter the members' (plan item 4, step 2), 2026-12-11

## What was measured

[theorylibs-research](../../docs/theorylibs-research.md) §4 step 2. K(ℕ\*), the integers on a target with no bignum (ADR
0099), was embedded in the compiler (`//go:embed natnum.oro`), and on i686 its base block was swapped for a 32-bit copy
in its text (ADR 0124, `natSource`). Now:

- **`targets/llvm/nat.oro`** (`git mv` of `emit/natnum.oro`), `module big/nat`, in the layer only the windows family glues.
- **Its parameter is three definitions**: `dbits`, `kd`, `kdd`, each windows member's own `module big/nat`
  (`targets/windows/model.oro` 64, 18, 20; `targets/windows32/model.oro` 32, 9, 10), glued onto the layer's. The rest of
  the base is computed from them in the theory: `dm = 2^dbits - 1`, `bq = 2^(dbits - 2)`, `bh1 = 2^(dbits - 1) - 1`,
  `kb = 10^kd`, where both 64- and 32-bit blocks were literals. The constants fold exactly while staging (ADR 0156, 0185):
  **0 of 1,080 compiles differ**.
- **The compiler's entry** is `use big/nat`, as the limbs' is.
- **The planted faults are edits of the target file** where `llvm/nat.oro` is read (`natFaults`, from `loadTargetFile`):
  a fault is a different theory. Each edit must find its text exactly once, or the theory is refused. `PlantNatBase64`, the
  64-bit base on windows32, is now windows32's own definitions read as the 64-bit member's. Every witness fails with its
  fault, run with the faults due (`kara`, `sqr`, `radix`, `sign`, `runtime`).
- **The base's test** (`TestTheBaseIsItsParameter`, was `TestTheBaseBlockIsItsBase`): each member's three definitions,
  kd the largest k with 10^k below min(B, 2^62) and kdd = ⌊dbits·log₁₀ 2⌋ + 1; a 32-bit member with β = 10^18 reported.

## What failed first

My mechanical rewrite of the fault edits turned `, 1)` into `)` everywhere, and so also inside one edit's pattern,
`again(j, sb, jq, 1)`: found reading the result, and the exactly-once check would have refused it at load.

## Paid and bought

| | |
|---|---|
| run time, code size, emitted text, proofs, refusals | none: 0 of 1,080 differ |
| compiler lines | emit: the embed, the two base blocks and `natSource` deleted; `natFaults` the edits, checked |
| target lines | targets/llvm/nat.oro (the theory, its base computed), two members' three definitions |
| a rule made less general | none |

## Not built

Step 3: E into the layer of theories, its `width` and `kernel` each target's.

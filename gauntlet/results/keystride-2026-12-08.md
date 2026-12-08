# A map's probe reads what it proves: a realization at its static arguments, G4 1.11× → 1.04–1.08×

Assessment-2026-12-08's item 4, G4 to its C. zerofill-2026-12-07 classified G4's gap as compiler, a proof not used: the
language's map on the LLVM layer (`targets/llvm/lang.oro`) read each slot's cells through a clamp, `map_at(t, x)`, which is
`if x < 0 || x >= len(t) { 0 } else { t[x] }`. That is "the slot's mask is not linear, so the guard is the read's proof". C
reads them plainly.

## What the algebra says

A probe reads cell s·slot + j of a slot, with s = 2 + w the stride (w the value's cells), j ∈ {0, 1} the flag and the key,
slot = ((k & (n − 1)) + i) & (n − 1) and n = ⌊len(t) / s⌋, n ≥ 1 on the arm. Two facts give the read its domain:

- a & m ∈ [0, m] for m ≥ 0 (ADR 0082's bit operators are ℤ's), so slot ≤ n − 1;
- s·n ≤ len(t), the quotient's definition, exact in Presburger at a constant divisor (ADR 0148).

Then s·slot + j ≤ s·(n − 1) + 1 < s·n ≤ len(t). Two things kept the prover from it:

1. **The host's operations said nothing.** The realization spells the quotient and the mask `llvm.sdiv` and `llvm.and` (inside a
   realization `/` is itself realized by a term, ι maps into the host's terms), and the prover reads a host call as an opaque
   symbol. A host operation is declared as it is: `sdiv` is truncating division, ℤ's `/`, and `and` is ℤ's `&`. The
   declarations now say so, `(r ∈ Word) pure ensure r == a / b` and `ensure r == a & b`, and the prover reads each `ensure`
   as a term at the call.
2. **The stride was an unknown.** The realization was staged once, at its header's sets, w ∈ 1..2⁸, so s·slot was a product
   of two unknowns, outside every procedure the prover has. But the compiler passes w as a constant it makes
   (`ir/maps.go`'s `konst`, the map's value count), and a realization is a function of its arguments: f(…, w, …) = f_w(…),
   the partial evaluation at a static argument, staging's own law (ADR 0203).

## What was built

- `ir.InstanceAt(tg, def, fixed)`: a realization staged with the parameters in `fixed` given their constants
  (`ir.StageEntryAt`, the evaluator's `stageEntryAt`, which gives a fixed parameter its integer in place of an unknown), its
  claims decided there, cached per definition and constants; its function's parameters are the others, in order.
- `ir/maps.go`: each constant the pass made is a static argument (`konstOf`), and `inline` and `call` take the instance at
  them, the remaining arguments its parameters.
- `lang.oro`: the probes of `map_find`, `map_put`, `mapw_find`, `mapw_claim`, `mapw_upsert`, `maps_find`, `maps_claim` and
  `maps_upsert` read `t[s·slot]` and `t[s·slot + 1]` plainly, each an indexing whose obligation is decided as any other's.
  `map_at`, the clamp, stays where no fact places a read (a component's load where no slot was found, the keys' walk).

Its plant is `ir.PlantInstanceUnfixed`, which stages every term at its header. The witness is `cmd/gen`'s
`TestARealizationAtItsStaticArgumentsIsItsInstance`: a map keyed by strings compiles for windows, and under the plant the
probe's read is refused, "is an indexing … does not follow", its `known:` line showing why.

## What was measured

- **G4** (`g4-wc-gen` against `wordcount_hand`, three runs each, the same window, the machine quiet): **1.11× → 1.04×** in
  the experiment's build (1.106–1.13 before; 1.040, 1.043, 1.044 after; ours 1.57–1.60 → 1.49 ms), and **1.06–1.08×** in the
  tree's build (1.058, 1.081, 1.077). The two builds differ only in what else is linked into the harness; the C's own time moves
  about ±3% with a binary's layout (zerofill-2026-12-07). Hard-coding w = 1 first, the bound this build reaches, gave 1.02–1.04×.
- **G3's tally**: **0.98–0.99× → 0.94–0.96×** its C (0.954, 0.940, 0.961).
- **The corpus**: five texts changed, all windows' map programs (`collatz`, `twosum`, `words`, `generic-win`, `wordcount-win`);
  no outcome, refusal or count changed, 5,285 of 5,287 and 1,212 of 1,296. All 26 cases of the windows harness agree with Go.
- What is left of G4's gap: the slot count `len(t) / s` computed at each operation (a multiply-high), where C holds its
  capacity in a field; measured at about 1.3% (zerofill) for a third more memory a map, not taken.

## Paid and bought

- **Run time**: G4 0.93–0.96× of what it was, G3 0.96–0.97×; every windows map program reads its probe without a branch a cell.
- **Compile time**: one staged instance a constant w used, cached per target. Not measured alone; the check's sweep noted.
- **Proofs**: the probe's reads are obligations now, proven; no count moved (they are the realization's, counted once by
  their staging, as ι's are).
- **Emitted text**: five windows programs, and the gauntlet's `gen_wordcount.ll` and `gen_generic_native.ll`.
- **Compiler lines**: `ir/realize.go` +66, `ir/maps.go` +20, `eval/theory.go` +22, `eval/entry.go` +6, `ir/doubletheory.go` +3;
  `lang.oro` 12 lines rewritten, `instructions.oro` 2 `ensure`s; the witness, 30.
- **Rules made less general**: none.
- **On the way**: `TestEveryTestedPackageIsChecked` takes its listing again when it sees under ten tested packages, since
  other tests' temporary directories inside the tree raced its walk twice under load.

## Not built

- The slot count held in a cell, 1.3% for a third more memory: not taken.
- `map_at`'s remaining uses, a component's load after a find and the keys' walk, whose facts are the find's −1 and a loop
  over slots: each a proof to read when a measurement asks.

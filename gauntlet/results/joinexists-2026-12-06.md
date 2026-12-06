# ∃ over a join: a constant arm read at its indices (assessment-2026-12-06b §5 item 1)

Date: 2026-12-06. A correct program refused, found in step 4c (reducerdel-2026-12-06) looking for a second witness of the schema
rule:

    p = case dialogs.pick_open('none) { 'some(q) -> q; 'none -> array { 65, 0 } }
    case fileapi.CreateFileA(p, 2^31, 1, 'none, 3, 128, 'none) { … }

CreateFileA's C-string parameter owes ∃ i ∈ 0..len(p) − 1 : p(i) == 0 (ADR 0168). It holds on each arm: the dialog's table by
its host's `ensure`, the literal at index 1. It was refused "does not follow".

## What it is

The prover refutes the goal's negation, ∀ i : ¬(0 ≤ i < len(p) ∧ p(i) = 0), a ∀ over a table's reads, by instantiating it at
an index set (the array property fragment, Bradley, Manna and Sipma 2006, Theorem A). The read p(i) at a join is the arm's
read at i, so the index set of a ∀ over a join's table is the union over its arms: the first arm gives the Skolem constant of
the host's ∃, and a constant arm gives each of its indices 0..n − 1 (consttables' rule, ADR 0168's witness). The code took the
constants' indices from the tables the schema named before it found the join's arms (`from`), so the literal's index 1 was never
an instance, and on the second exit nothing contradicted the negation. The constants are now taken after the arms
(`ir/content.go`).

## What it proves (`TestAJoinsConstantArmIsReadAtItsIndices`, windows and windows32)

- the program above: compiles;
- its twin, `array { 65, 66 }` on the second arm: refused naming the ∃;
- THE PLANTED FAULT, `PlantArmConstantsUnread`, takes the constants before the arms, and the correct program is refused.

## Paid and bought

- Compiler: `ir/content.go` +17 −13 (the loop a closure, called after the arms); one fault.
- Proofs: the program above; on the corpus none moved, emission byte-identical (the full check, 2026-12-06).
- Compile time: the index set of a schema over a join grows by a constant arm's indices (at most 32), only where a join's arm is
  a table of constants.

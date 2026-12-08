# A region left by a refusal leaves no state (2026-12-08)

Found writing the merge sort's proof (assessment-2026-12-07 item 6): a ∀ under `||` in a loop's invariant crashed the
compile, `index out of range` in `ir.needsDoubles` while the definition's claim was proven. Present since at least the
assessment's commit (8d1645b8); no program in the corpus had the shape. The smallest program:

    fn f(t ∈ Array(Int)) (r ∈ Int) ensure r == len(t) {
        n = len(t)
        loop lo = 0 invariant 0 <= lo && lo <= n && (lo == n || (∀ i ∈ 0..lo - 1 : i < lo)) {
            lo >= n -> lo
            else -> again(lo + 1)
        }
    }

## The cause

At a loop's head a proven invariant's conjuncts are assumed (Hoare's rule), each evaluated as computation and its value
assumed (`eval.assumed`); a conjunct that is no computation is refused there and the refusal recovered, the statements made
for it taken back. `lo == n || ∀ …` is D's choice `if lo == n { true } else { ∀ … }`: its second arm begins with what its
condition says, a π of `lo` (lo ≠ n), the arm's renaming mapping `lo` to it, and then the ∀ refuses. `within`, which stages an
arm and restores the state after it, restored it only on a normal return, so the arm's renaming stayed: what was staged next,
the loop's own `lo >= n`, read `lo` as the abandoned arm's π, a value of a region never kept, and the claim's function read a
value it did not have.

A region's evaluation leaves the state as it was found whether or not it ends: `within` restores the region, the store, the
renaming and the outer chain by a deferred function, and L6's re-entry of a choice's arms does the same.

## Witness and planted fault

`eval/regionleft_test.go`, **TestARegionLeftLeavesNoState**, on `eval/testdata/logic/orall.oro` (the program above): it
compiles (a false `ensure` on it is refused, the claim decided); under **`eval.PlantRegionStateLeaks`** (the state restored
on a normal return alone) the compile panics as it did.

## Paid and bought

- **Emitted text, proofs, refusals, compile time**: none changed; the corpus byte-identical (no program had the shape).
- **Compiler lines**: 30 in `eval/join.go`; the test, 33.
- **Language**: none; a correct program that crashed the compiler compiles.

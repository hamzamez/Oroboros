# A double against an integer: 2026-11-30

The book's findings 148 and 149, refused in the verifier's words on every target since they were found.

**148, `x == n` of a double and a variable integer.** F64 ⊂ ℤ[1/2] and ℤ ∩ [−2⁵³, 2⁵³] ⊂ F64, so the comparison is ℤ[1/2]'s and
is computed between doubles through ι : n ↦ n as a double, exact where |n| ≤ 2⁵³, which is the conversion's obligation (2⁶⁰ + i is
refused by it). The guard then relates x to ι(n), and the branch's π, which states x ~ n, is no literal of it (Theorem E).
It is dropped, as one relating a double to an exact term is: it narrows nothing.

**149, `round(Int, x)` of a double known at run time** is an exact interior, numbers.md §9's step 2, and is not built. It is refused
so, where it is met, and not by W5.

Faults: `ir.PlantPiOfAnInteger` (W6), `ir.PlantRoundOfADouble` (refused for another reason), `cmd/build/doubleint_test.go`, run on
four targets.

## Paid and bought

| | |
|---|---|
| bought | a double compared with a variable integer |
| refusals | one fewer, one said |
| emitted text | none of the corpus's |
| compiler | 30 lines |

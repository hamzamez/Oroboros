# 0209 — A table of constants is static data

Date: 2026-12-02
Status: Accepted (assessment-2026-12-02b §5 item 1; [consttables-research.md](../consttables-research.md))

## Context

A table whose every element is an integer constant is a closed value, a constant of the program as an integer literal is; tables
are immutable values (ADR 0018), a write happening only to a buffer, which is fresh. It was made where it was used: allocated,
filled by n stores and released at its death, once per run of that point. On windows that is an allocator's call, n stores and a
release per table per message in TinyRetroPad's window procedure, which reads 44.

## Decision

1. **A table of integer constants, each within ±(2⁵³ − 1)** (every target's word), is the program's one copy in its read-only data:
   `(global NAME (array c₀ … cₙ₋₁))`, named by its integers. It is made never and released never; every read borrows it (the
   frame rule, as ADR 0157 holds a constant of ℤ); a buffer made from it is a copy (`adopt` copies what it does not own).
2. **Its facts are its literal's**: its length and elements in the interval analysis, its read's disjunction over its entries in
   the content facts, its bytes' validity as UTF-8, and its length in the evaluator's static sizes, each what the `array` of
   those constants had. No proof changes.
3. **Each printer writes it once at module level**, beside the host's constants of ℤ: Go a package-level slice, the JVM a static
   array, JavaScript a module constant (a typed array where the table's elements are one), LLVM a private constant in the table's
   layout (its length, then its elements at their width).
4. **It is read where it is read**, a loop's body included, as an integer literal is: its read costs nothing. And **it is lifted
   like one**: blocks that differ only in which table they read are one function with the table its parameter, the outliner's
   anti-unification taking a global read as a constant (`blockConst`).
5. **It is never a result a caller releases**: release is decided on the program inlined, before the evaluator's blocks become
   functions, so a global is no birth anywhere and nothing frees it.

## Why not

- **Made where read, once in front of a loop** (getput-2026-12-02): an allocation and n stores at each run of the point. The
  algebra gives a closed value one representation, made once for the program.
- **The program's list of globals (spec §2.4)**: a function read alone (the analysis, a printer) would need the list beside it; a
  read carries its literal, so each function stays self-contained.
- **Every constant table, of any element**: a string's table on LLVM, an element of ℤ, a record's columns. Integers within every
  word first; the rest when a measurement asks.

## Consequences

`trp.exe` by the evaluator 36,352 → 34,816 bytes (`evalsize.txt` lowered); the windows JSON tree 1.10× the old compiler's, as
before (read inside each block and not lifted, `parse` was four functions and the tree 1.18×); the old compiler's emission unchanged (it makes no
global); the eval gate's verdicts the same on four targets. `PlantGlobalFactsDeclared` (a global with only its declared type's
facts refuses the book's `claims/max.oro`), `PlantGlobalNotLifted`, `PlantNoStaticTables`; `TestATableOfConstantsIsStaticData` and
`TestATableReadIsLiftedLikeAConstant` (`eval`),
`TestTablesOfConstantsAreNeverReleased` (`cmd/build`).

# cellprime: a cell's x' is what the body leaves in it (the plan's item 5)

Date: 2026-12-07. The plan's item 5, "a cell's `x'`, finding 137" (assessment-2026-12-01 §5 item 4, carried since).
`x'` in an `ensure` names what a definition leaves in a place it is lent, beside `x`, what it was given (j.md §2.4,
ADR 0066 item 7). It was drafted on the old compiler (branch `cell-prime`, d549d6b4, `core/slot.go`'s value variant,
not finished) and never merged; that compiler is deleted (reducerdel-2026-12-06).

## What was measured

The evaluator decides it already: `ofResult` (`eval/define.go`) binds each lent place's `x'` to what the place holds
after the body, and owes the `ensure` at the definition, as every claim (spec/eval.md §5). On Go and windows:

- `fn bump(x ∈ 0..99 inout) where x < 99 ensure x' == x + 1 { x := x + 1 }` compiles;
- `ensure x' == x + 2` is refused: *the body does not establish its `ensure`, `x'` == x + 2*;
- without the `where`, *the body does not establish that what it leaves in the cell it is lent is in 0..99; it leaves
  [1, 100]*: a cell's set holds on the way out as on the way in;
- after the call the caller's cell holds the new value: `t[c]` past a table of 7 is refused for `c` from 6.

Finding 137, the item's other half, is gone too: the windows builds it refused (csort, the book's histogram through
`each` and as a loop) compile and run; cmd/build's `TestADefinitionIsABuffersHost` runs csort on windows beside Go.

What was missing was the rule's planted fault. `PlantPrimeIsBefore` binds `x'` to the value before the body: the true
claim is then refused and the false `x' == x` proven. Witness: cmd/gen's `TestACellsPrimeIsWhatTheBodyLeaves`.

## Paid and bought

- **Compile time, run time, code size, proofs, refusals, emitted text**: none changed; a fault and its witness only.
- **Compiler lines**: `eval/define.go` +7 (the fault's switch); the test 45 lines.
- **Rule made less general**: none.

## Not built

- The branch `cell-prime` is the old compiler's and is obsolete; it is left for hamza to delete.

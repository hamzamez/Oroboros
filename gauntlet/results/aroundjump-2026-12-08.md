# A `var` stands around a jump (ADR 0205 item 4) (2026-12-08)

[assessment-2026-12-07](../../docs/assessment-2026-12-07.md) item 5, the book's finding 314: a `var` in a loop's arm before its
`again` was refused as "local state around a jump", four words with no line and no decision, where ADR 0205 item 4 (hamza,
2026-12-01) says a `var` may stand around a jump.

## The algebra

The refusal was the old translation's: S, the state-passing translation, threaded a cell through a scope's value, and a
jump has none (it leaves the scope by the loop's back edge), so S had nowhere to put it. The evaluator has the store beside
it (ADR 0205): a place is a static value, and the block

    { var x := e; s₁; …; again(ā) }

means one pass of its arm with x a place of that pass, P1 (a place does not leave its scope) holding because `again`'s
arguments are values, read from x before the pass ends. Nothing of x crosses the back edge, so it is no loop variable: each
pass starts it from e. A block that ends in a value and one that ends in a jump differ only in their last statement, so the
`var`'s meaning is the one `Local` has, with a tail for its body; the core term D makes is the same.

What stays refused is what P1 refuses elsewhere: a kept function that captures such a `var` would need one place per pass, a
number only the run knows (L37's rule, `cmd/gen/keptonce_test.go`, now refused by it and its reason).

## What was built

- **`core.TLocal`**, a local whose body is a tail; the reader makes it where the block ends in a jump, and D reads it as
  `Local`. The walkers of a tail (binders, uses, usage 𝒰, the tail check) each given its case.
- **The witnesses**: `cmd/gen/aroundjump_test.go` (a cell written under an `if` and read by `again`) and the differential's
  `var-around-jump` (two cells, opaque inputs, proven and agreeing on go, java, browser and windows); `keptonce_test.go`'s third
  case, a kept listener capturing such a `var`, refused by its reason. **The planted fault**, `core.PlantLocalAroundJump`,
  refuses it again.
- **The book**: chapter 15 §15.2 shows a cell bound in an arm (`trip.oro`).

## What failed first

The differential case first used a buffer, `var b := array { over, 0 }`, inlined into the harness's driver loop: `b[0] + 1`
was unproven, since a table's element keeps an interval and loses the relation `over ≤ i` a scalar keeps (the same loop with
`=` bindings proved). A table's precision, not this step's; the case uses cells.

## Paid and bought

- **Language**: a `var` around a jump, decided by ADR 0205 and now accepted.
- **Emitted text, proofs, run and compile time**: none for any program that compiled before; no refusal of a correct program
  but this one changed.
- **Compiler lines**: about 60 in `core` (a node, the reader, D and four walkers); tests 35, the differential case 19.

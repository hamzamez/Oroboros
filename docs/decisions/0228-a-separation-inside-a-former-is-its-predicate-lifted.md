# 0228. A separation inside a former is its predicate lifted; completes 0061 item 1

Date: 2026-12-12
Status: Accepted (hamza, 2026-12-12: "let the algebra decide what to build next", "I agree, that is the plan", its item 1; the "not now"
of 2026-12-08 on a set of tables of a fixed length lifted). Item 4's refusal in a variant's own constructor amended by
[ADR 0247](0247-a-payloads-set-is-the-variants-parameter.md): that constructor's set is the variant's parameter, applied

## Context

ADR 0061 decided `set { x ∈ S : φ }`, the elements of S for which φ holds, and it was built where it is a binder's whole set: a
parameter's φ is a `where`, a result's an `ensure`. Inside a former it was refused, *it would claim φ of every element, a ∀ the claims
do not state yet*. The claims state a ∀ since ADR 0145's stage 3, and a payload's claim under its tag since ADR 0227.

Two programs need it. Go's `uuid.Parse` answers an element of {t ∈ Array(0..255) : len(t) = 16} or an error. A sudoku's solver answers a
board or none, and a board is 81 cells:

```oro
set Board = set { b ∈ Array(0..9) : len(b) == 81 }
fn solve(given ∈ Board) (Option(Board)) { … }
```

## Decision

1. **F({x ∈ S : φ}) = {y ∈ F(S) : F̂(φ)(y)}** for a former F built of products, sums and tables: the predicate lifting of a polynomial
   functor (Hermida and Jacobs 1998). F̂ of
   - a tuple or a record is φ at each component that holds it;
   - a variant is tag(y) ∈ C_j ⇒ φ(slot_j(y)), ADR 0227's formula, constructor by constructor, since two payloads of one base share one
     slot and may claim different things of it;
   - a table is ∀ k ∈ [0, len(y)) : φ(y(k)).
2. **The base set is what a representation is chosen from, and the claim is a conjunct** of the header's `where` or `ensure`, or owed
   at the binder. So nothing that represents a value sees a separation, and no target's text changes.
3. D writes the claim `(#member "T" x "S₀" φ₀ …)`, T the set with each separation an atom, and the evaluator computes F̂ over T, where a
   variant's constructors are known. A refusal shows the set as the header wrote it.
4. **Refused, each saying why**: a separation among a map's keys or values, of which the logic has no formula (ADR 0197 claims them of
   each value put in); and in a variant's own constructor, whose payload is a set's name with no contract (data.md §5.5.3). The second has
   a form that works, the payload the variant's parameter: `set R(T) = 'ok(T) ∪ 'no`, then `R(Board)`.

## Why not

- **A type with the length in it**, `Array(0..9, 81)`: a second notation for one separation, a dependent index the sorts would carry
  everywhere, and silent on every other φ (the even numbers, a sorted table, two lengths equal).
- **The lifting written in D, on the trees**: the constructors of an imported variant are not known there, and their slots are chosen
  after. D writes the set, and the evaluator reads it.
- **Keep the host type and its bijection**, as uuid is declared: right where the host has a type, and nothing for a program's own set.

## Consequences

- A set named once says what it is wherever it is used, which ADR 0061 item 2's replacement, and a set defined in the library by a
  formula, need (the plan's item 2).
- **Surface (ADR 0159's symbols unchanged)**: no new notation; `set { x ∈ S : φ }` is accepted in more places.
- **Owed**: a table inside a table keeps no range of its inner elements in the intervals, so `p[0][3] <= 255` of p ∈ Array(Array(0..255)) does
  not follow, separation or not.
- **Deferred**: a map's; a constructor's own; a host declaration's header.

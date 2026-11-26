# rankrange: a comparator's rank over a range, guarded by membership (ADR 0181 item 2)

2026-11-26. ADR 0181's first step, after hamza's decisions on
[sortensure-research.md](../../docs/sortensure-research.md) ("(A) Law at parameter", "Both"). Time
limit: one hour, met.

## What was built

1. **The domain of a comparator** (`emit/refine.go`'s `ArrowRankable`): a pure two-argument arrow
   whose two parameter sets are one set S, mapped to S where S is a range (as `lo..hi`, an omitted
   end ∓inf, the form the logic's quantifiers and `memberTerm` read exactly) and to nil where S is
   ℤ, the reading unchanged there. A set the guard cannot state is not read.
2. **The license over S** (`rankLicensed`): (A′) and (T) quantified over S, proven from c's laws.
3. **The guarded reading** (`rankTerm`, by polarity): an atom assumed (a hypothesis's positive
   place, the goal's negative) reads (s ∈ S ∧ t ∈ S) ⇒ ρ(s) ⋈ ρ(t), one owed s ∈ S ∧ t ∈ S ∧
   ρ(s) ⋈ ρ(t); each replacement weakens Γ or strengthens the goal, so a sequent proven after it was
   valid before. The polarity of a place: kept by ∧, ∨ and the quantifiers, turned by ¬ and an
   implication's antecedent, both at an `if`'s condition and anywhere else, where on S there is no
   reading.
4. The book's §17.7 ("Naming a set of functions"): `order.Preorder(0..9)` and a chain through a
   value outside it, refused, the sentence "used when c's arguments range over `Int`" made true
   again.

## What was measured

- A chain of sixteen comparisons over `order.Preorder(0..9)`, each parameter in 0..9: proven,
  187–198 ms warm (1,045 ms cold); with the rank over ℤ only (`PlantRankOverZOnly`), refused,
  (T)'s instances past the budget.
- `through(x ∈ 0..9, y ∈ Int, z ∈ 0..9, c ∈ order.Preorder(0..9))` with c(x, y) ≤ 0 ∧ c(y, z) ≤ 0
  claiming c(x, z) ≤ 0, false of a comparator that is a preorder on 0..9 and anything outside it:
  refused; with no guard (`PlantRankUnguarded`), believed.
- The emission corpus byte-identical (no program in it states a comparator over a range).

## What failed first

- **The domain as the arrow's own set term**, `int(0, 9)`: neither the license's ∀ nor
  `memberTerm` reads it, and `memberTerm`'s fallback for a set it cannot read is `true`, right for
  an ∃'s witness and unsound as a guard. The domain is now built as `lo..hi` from the range's ends,
  and only where they are integers.
- **A program outside the repository using two library modules** fails to load ("io.print-line is
  declared twice"), at 79c85ee5 too, so no part of this step: found checking the book's sentence,
  flagged as its own task.

## Paid and bought

| | |
|---|---|
| compile time | the corpus byte-identical, its sweep 2m51s under load, noted; a chain over 0..9 about 0.2 s |
| run time | none |
| code size | none |
| proofs | unchanged on the corpus; new: the chain over 0..9, the book's `before3` over 0..9 |
| refusals changed | none in the corpus; new: the chain through a value outside S (the test's and the book's) |
| compiler lines | +189, −38 in `emit` and `cmd/build` (`git diff --stat`), the test 43 of them |
| language lines | none |
| emitted text changed | none |
| rules made less general | none; the rank reading more general (a range domain), two faults planted |
| owed | a domain that is no range (a separation, a variant) has no guard and no reading |

## What was not built

- **A guard for a set that is no range**: a separation's predicate or a table's element set, owed
  where a program's comparator ranges over one.
- **`sort.by`'s `ensure`** (ADR 0181's order: plan items 3–5 first, the order on strings with
  item 5, then the `ensure` with the run table).

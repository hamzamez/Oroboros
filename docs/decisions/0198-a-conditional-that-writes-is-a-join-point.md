# 0198 — A conditional that writes is a join point

Date: 2026-11-30
Status: Accepted: the algebra decides it, and programs do not compile without it (hamza, 2026-11-30: "keep going, always
mathematical and algebraic, follow the algebra where it leads"). Extends
[0139](0139-a-tuple-pattern-over-a-loop-is-a-let-of-several-names.md) from a loop to a conditional. **Built**:
[unitjoin](../../gauntlet/results/unitjoin-2026-11-30.md), [joins](../../gauntlet/results/joins-2026-11-30.md).

## Context

A statement `if c { a } else { b }` followed by K means S⟦a⟧ or S⟦b⟧, then K, on a product: the statement's value and each cell.
The reducer pushed K into both arms (case-of-case), so n statements in a row were 2ⁿ copies of what follows them, and sixteen did
not compile. One case was not pushed: an `if` that writes exactly one cell and whose arms are syntactically the unit, S's φ
(storeorder-2026-10-15).

Case-of-case is a *reduction* where K's eliminator meets the arm's constructor: a sum's, a tuple's, a function's. Where the
component is data there is no constructor, and the rule only copies.

## Decision

1. **A conditional that writes m state binders is a φ of m names**, whatever m: `(x̄) = if c { … ā } else { … b̄ }`, and K stands
   once after it. S marks it, and the reducer reads the mark where V is still a conditional and each component is data.
2. **Its components are the product's, flattened**: the unit is none (1 × A ≅ A), a record and a tuple are theirs
   (associativity). A component that is a sum's value, or a function, is why a copy is made, and K is pushed as before.
3. **After a join a program knows what both arms know**: the refinement layer's join of templates, the intervals' hull, a map's
   size between the arms' (emit/mapsize.go). A proof by cases on c is not free after the join, as it was not for one cell.
4. **On IR_P a join before a jump is its arms' jumps** (ir/sink.go), after every decision.
5. **A loop hands a record back by its fields**, the same associativity at a loop's and a scope's exits, and a literal, or a
   record or sum no exit changes, as what it is (the book's finding 196).
6. **And carries one by them** (2026-12-01, [loopcarry](../../gauntlet/results/loopcarry-2026-12-01.md)): a loop's variable that is a
   product, a sum among them, is its components, and a product a name holds is a φ's components where what follows hands it on
   whole, to a φ or a loop, or reads it nowhere.

## Why not

- **Copy where K is small** (GHC's rule): what a program proves would depend on how long what follows is, against ADR 0102. The
  text is another matter, and item 4 is that rule where nothing is decided by it.
- **A loop of no variables as the join**: every walker reads it already, and linearity refuses a buffer used in it, since a loop's
  body may run twice.
- **A join point named in the core** (`join j x̄ = K in …`): K's one use stands where the pattern's continuation already does.
  It is needed where two jumps reach one K and neither is a conditional's arm, which no construct of the language makes.
- **Every product a φ, what takes it apart later included** (tried 2026-12-01): nothing is copied, and the cases a consumer would have
  reduced by are tests. `roundtrip` went from 223 lines of Go to 325, `cmp` from 309 to 337.
- **Path sensitivity at the join** (a disjunction of facts): what an arm knew of c is gone after it. No program of the corpus
  lost a proof; one that does says which fact it needs.

## Consequences

- A block's statements cost what they are. Fewer copies are fewer operations counted and fewer lines.
- A value-position `if` that writes (`x = if c { k := 1; 2 } else { 3 }`) is pushed as before: its value is a component too, and a
  program has not asked.

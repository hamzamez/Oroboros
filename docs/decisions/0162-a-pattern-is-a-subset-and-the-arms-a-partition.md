# 0162 — A pattern is a subset, the arms a partition, and the last arm is earned

Date: 2026-11-23
Status: Accepted (hamza, 2026-11-23: "go ahead. always mathematical and algebraic", on building ADR
0056's patterns as one step). Builds ADR 0056 item 2's `p ⟨if φ⟩ → body` for `case`. Built the same day
([patterns](../../gauntlet/results/patterns-2026-11-23.md)).

## Context

j.md's grammar has had `_`, a literal, `x ∈ S` and a guard since 2026-10-16, and the compiler refused
all four: a pattern was a tag with one binder. Measuring them found a wrong answer:

```oro
set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing
fn f(x) { case x { 'full('a) -> 1; 'nothing -> 2 } }
… f('full('b))                                          // printed 1
```

D spells a tag and a name alike, so the inner `'a` was a **binder named `a`** and the arm matched every
`'full`.

## The law

Types are sets (ADR 0049), so a pattern denotes a subset of the scrutinee's set S:

    ⟦_⟧ = ⟦x⟧ = S    ⟦c⟧ = {c}    ⟦x ∈ T⟧ = S ∩ T    ⟦'c(p)⟧ = ι_c(⟦p⟧)    ⟦p if φ⟧ = {v ∈ ⟦p⟧ : φ(v)}

the last being Zermelo's separation. Arms are tried in order, so arm i receives

    Dᵢ = Pᵢ ∖ (P₁ ∪ … ∪ Pᵢ₋₁).

The Dᵢ are pairwise disjoint by construction, and the `case` is a total function on S exactly when
they cover it. An arm means something exactly when Dᵢ ≠ ∅. These are Maranget's *exhaustiveness* and
*usefulness* (*Warnings for pattern matching*, JFP 2007), here in the Boolean algebra the types are.

**The last arm carries no test**, as a variant's always has (`expandCase`). What earns it is

    Dₙ ⊆ Pₙ,   equivalently   P₁ ∪ … ∪ Pₙ ⊇ S,

and that is a sequent the logic already decides: Pₙ, under the path's facts, which are the negations
of the arms above it (ADR 0145).

## Decision

1. **The forms**: `_`, a name, an integer or Boolean literal, `x ∈ S` for S a range or a ∪, ∩ or ∖ of
   ranges, a tag with one of those on its payload, and any of them under `if φ`. Each test is χ, the
   set's characteristic function, χ_{a..b}(v) = a ≤ v ∧ v ≤ b, so a backend sees `if` and comparisons
   and nothing new. A case with none of these keeps its elimination and its emitted text.
2. **Coverage where the patterns decide it** (`decideArms`): the patterns with constant ends are
   regions, finite unions of intervals of ℤ per variant, and P ⊆ Q is decided on them.
3. **Coverage where they do not is an obligation at the last arm**, `(#reqw CaseCoverDef Pₙ body)`,
   an assertion: proven from the facts there or the program is refused, and in Γ after it. On a
   variant it is (⋁ⱼ t = j) ⇒ Pₙ, the tag being one of the declaration's because a variant is closed.
   So `case n % 7 { 0 -> … 6 -> … }` needs no `else`, and six comparisons are emitted for seven arms.
   `PlantCaseCoverDropped` is its fault: a value no arm matches runs the last arm.
   *Since 2026-12-29 of a constructor too* ([leftout](../../gauntlet/results/leftout-2026-12-29.md)): a constructor no arm names was refused where the arms are counted, no fact being
   able to say that a value is not of it. A set leaves one out since ADR 0308, `Colour ∖ 'blue`, and a guard or a `where` says it.
4. **An arm whose values are all taken above it is refused** (Dᵢ = ∅ on the regions).
5. **A tag inside a tag's pattern is refused**, by the tokens, which still tell a tag from a name.
   `PlantNestedTagBinds` restores the wrong answer.
6. **A name in a variant's case binds the whole value**, rebuilt from its tag and slots by the
   product's η.

7. **A tuple pattern is a product** (amended 2026-11-24, hamza: "go ahead always mathematical and
   algebraic"): ⟦(p₁, …, pₙ)⟧ = ⟦p₁⟧ × … × ⟦pₙ⟧, each part one of item 1's forms but a tag. A union of
   them is a finite union of boxes in ℤⁿ, a Boolean part's coordinate in {0, 1}, and what the arms
   leave is kept as one: a box minus a box is at most 2n boxes, the parts below and above in each
   coordinate, so items 2 and 4 stay exact (`box.minus`). The tuple is eliminated by application to a
   function of its parts, the product's own eliminator, and a name for the whole is rebuilt by η.
   `PlantBoxDifferenceLosesAnEdge` is its fault: one value lost from a difference is then covered.

8. **A tag inside a tag's or a tuple's pattern, decided by usefulness** (amended 2026-11-24, hamza: "go
   ahead. always mathematical and algebraic"): ⟦'c(p)⟧ = ι_c(⟦p⟧) whatever p is, and below the root a
   tag's value and a tuple's are taken apart by application, their own eliminators. Items 2 and 4 are
   then Maranget's usefulness on the arms as a pattern matrix (*Warnings for pattern matching*, 2007):
   a row is useful after rows P when a value matches it and no row of P; a column is split by its tags,
   its tuple's parts, or the pieces its integer patterns' ends cut ℤ into, finitely many, each inside or
   outside every pattern. Item 7's boxes are the case of a flat tuple. Where every arm is decided there
   and the case is not complete, Maranget's algorithm I names a value no arm matches; one that differs
   in its tags alone is refused with it (*'full('b) is matched by no arm*), one that differs in an
   integer is left to the obligation. `PlantSinglePieceDropped` is the cut's fault, and
   `PlantNestedTagBinds` restores the inner tag read as a binder.

9. **A string literal is a pattern** (amended 2026-12-12, by the algebra, specj-2026-12-12): ⟦"a"⟧ = {"a"} ⊆ Σ*, its test
   Δ_{Σ*}'s, `s == "a"` ([ADR 0186](0186-equality-is-the-diagonal.md)). Σ* is an infinite discrete set, as ℤ is, so items 2 and 4 decide it as
   they decide integers: s ↦ the integer the bytes 1·utf8(s) spell in base 256 is injective, and an arm's region is that point. No
   finite set of literals covers Σ*, so a case on a string ends in `_`, a name or `else`, or its last arm is an obligation no path proves.
   `PlantStringPointNoLead` is the injection's fault: without the leading 1, "" and "\u{0}" are one point and the second is called dead.

## Why not

- **Require `else` on every case with a literal** (C's `default`, Go's `switch`). It would leave a
  missing arm invisible and the last comparison paid. `else` is what a programmer writes when the
  remainder is meant; a proof is what says the remainder is empty.
- **Keep the last arm's test and trap when it fails.** A residual test for a case proven impossible,
  and a run-time failure where a compile-time refusal is available (ADR 0019's bounded default).
- **Decide coverage in the patterns alone.** Whether 0..6 covers `n % 7` depends on the scrutinee's
  facts, which Load does not have and the logic does.
- **Refuse an arm unreachable under the scrutinee's facts.** A definition is inlined at each call, and
  at a literal argument every arm but one is unreachable. Only P ⊆ ∪Pⱼ, true of every call, is refused.
- **A decision tree by tag** (Maranget 2008). It copies a catch-all's body into each tag's branch for a
  saving no measurement has asked for. The arms stay a chain in written order.
- **Literal patterns on numbers with a fraction.** A number is compared after a rounding or not at all, and a guard says which
  comparison is meant. (Strings were here too, the language having equality on integers and Booleans alone when this was written; since
  ADR 0186 equality is every first-order sort's, and item 9 has them.)
## Consequences

- The book's §11.8 teaches the law on `days`, ℤ/7, FizzBuzz and a payload's patterns; chapter 11's
  later sections move down one.
- **Not built**: an obligation before a
  jump, so a last arm that jumps and needs a proof is written `else`. (A loop's body is a `case` by patterns since 2026-12-24.)

# 0180 — A preorder is read through its rank, licensed by a proof; a set-valued function is an abbreviation

Date: 2026-11-26
Status: Accepted (hamza, 2026-11-26: "Preorder(S) named", then "Agreed to all three" on
[preorder-research.md](../preorder-research.md) §4; "plan approved, go ahead"). Builds ADR 0064 item
7's set-valued function; extends [ADR 0178](0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md)
and [ADR 0177](0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md) decision 2.

## Context

The merge's proof needed transitivity at |V|³ triples, past the budget (sorted-research §3.2).
A total preorder is the pullback of ℤ's order along a rank, which reads c(s, t) ⋈ 0 as ρ(s) ⋈ ρ(t)
and needs no law; its trigger was the decision: knowing c is a preorder. hamza chose the named set
`Preorder(S)`; the note showed its license is a theorem, not the name.

## The derivation

1. **The rank** (preorder-research §1, sorted-research §3.1's lemma): on the finitely many values a
   ground sequent holds, c obeys (A′) and (T) iff sgn c(s, t) = sgn(ρ(s) − ρ(t)) for some ρ. A goal
   using c only against 0 is decided by ρ, the laws being ℤ's order's own.
2. **The license, φ ⊨ T≲**: (A′) ∀ u, v : c(u, v) ≤ 0 ⇔ c(v, u) ≥ 0 and (T) proven from c's
   quantified claims, c a symbol, once per definition. The laws are the quantified hypotheses alone:
   a ground fact about particular arguments says nothing of whether c is a preorder, and with every
   fact in scope a chain's arguments put (T)'s own instances past the budget.
3. **Only over ℤ**: on a narrower domain a value the sequent applies c to may lie outside it, where
   the laws promise nothing; the reading applies where every parameter of c's arrow is unbounded.
4. **A set-valued function** `set F(x̄) = e` is an abbreviation over parameters, unfolded at F(ā) by
   capture-avoiding substitution (Padoa: a definition is eliminable), as `set Head = S` is; a `pub`
   one is read from the source of a module that uses it, as its variants' names are.
5. **A separation over an arrow** is the arrow restricted, `set { c ∈ fn(…) pure : φ }`.

## Decision

1. `set F(x̄) = e` with e no union of tags is a set-valued function, `pub` across modules.
2. A separation may range over an arrow.
3. `lib/order.oro`: `pub set Preorder(S)`, the comparators obeying (A) and (T) on S.
4. A pure comparator over ℤ whose laws are proven to imply (A′) and (T) is read through a rank where
   the goal uses it only against 0; a hypothesis using it otherwise, and a schema over its
   arguments, are dropped (sound, a weaker Γ).
5. The reader reads `use P` from lib/P.oro under the source's root, then P.oro beside the source,
   and, for a source outside every repository, last from lib/P.oro under the working directory's
   repository, where the drivers' `lib` finds it, so the reader and the loader agree on the file.

## Why not

- **The name as the trigger**: a name is a promise the compiler cannot check unless it proves what
  the name means; a library defining `Preorder` with a law missing would make the reading unsound.
- **The laws recognized by their shape**: a list of patterns in place of a proof; the license is the
  derivation, whatever the laws' spelling.
- **A larger budget for (T)**: 17,576 instances per sequent; the rank needs none.
- **The license from every fact in scope**: a chain's arguments put (T)'s own instances past the
  budget, and the license failed on the programs that need it.

## Consequences

- `max3` over `order.Preorder(Int)` is proven once and runs on four targets; a chain of sixteen
  comparisons, (T) at 17³ triples, is proven in about a second.
- The merge is proven once at its definition, in 1,685 s: the index sort's |I|² instances with
  McCarthy's conditionals are now its cost, not the laws (preorder-2026-11-26). Its instance in
  `main` is refused on its index `i + j`, two tables' lengths summing past the word. Since
  merge-2026-11-26, 15 s: the cost was the search's checks against its whole branch, each now
  decided by its factor, and the index a widening that a threshold at the table's length stops.

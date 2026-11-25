# 0178 — A function parameter's set is an arrow, and a pure one is a symbol of the logic

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "Go ahead, always mathematical and algebraic, follow the
algebra", on ADR 0177's items 1 and 2: the comparator parameter written as j.md §2.4's arrow, and
stage 4's procedure). Builds [ADR 0177](0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md)
decisions 1 and 2 at their first program; amends [ADR 0053](0053-the-arrow-is-a-claim-on-a-host-parameter.md)
(the arrow at a program's own definition).

## Context

j.md §2.4 specifies the arrow as a binder's set and built it only at a host's callback parameter
(ADR 0175). sorted-research §2 decided that the sort's `ensure` is proven once, at the definition,
with the comparator c an uninterpreted symbol and its laws the hypotheses. Probing it: a program's
definition already decides its `ensure` with an unclaimed function parameter free. What failed was
the logic: a ∀ over c's arguments was no schema (the array procedure took only one-argument reads),
c(x, y) was an atom of its text with no congruence, and a let over c(x, y) was no definition the
translation unfolds. Extending those to every application of a free function is unsound: a λ that
writes a cell (ADR 0144) answers twice differently at one argument.

## The derivation

1. A set of functions is Π(ū ∈ S̄). R, and membership in it is the sentence ∀ ū ∈ S̄ : c(ū) ∈ R.
   So the arrow's codomain is a conjunct of the `where`: assumed at the definition, a schema
   guarded by S̄, and owed at each call with c the argument, decided by the logic (ADR 0158: a
   codomain is decided for every argument, not at the ones a call meets).
2. Its domain is the codomain schema's guard. Every instance is inlined, so the λ's own obligations
   are checked at each application it meets; the domain needs no mark of its own.
3. `pure` restricts the set to the functions of the logic: those with c(x̄) = c(ȳ) whenever x̄ = ȳ.
   For those alone congruence is sound. A table is a function symbol of arity one, so a pure
   arrow's parameter is the same algebra: Ackermann's congruence over every arity, the schemas
   instantiated at every tuple of the sequent's argument terms (Ψ-locality, complete for the
   comparator's laws, sorted-research §3.1), and a let of its application the name's meaning, a
   ground equation of Γ.
4. A call owes the purity: a λ writing a captured cell (seen before the state translation, where
   ADR 0144 would expand it) or running an effect (the effect discipline, at β) is refused.
5. An unclaimed function parameter, or an arrow without `pure`, is none of this: its applications
   stay atoms, and a result claim over it stays refused (ADR 0053's reason, now true only of it).

## Decision

1. **A definition's parameter may take an arrow as its set**: `c ∈ fn(u ∈ S, …) (R) pure`, read as
   `(#arrow (#params S…) R pure (#names "u"…))`; as a value its type is `any`, as before.
2. **Its codomain is a `where` sentence**, ∀ ū ∈ S̄ : c(ū) ∈ R, the quantifier named by the
   arrow's own parameters; R that bounds nothing adds none.
3. **A pure arrow's parameter is a function symbol of the logic**: congruence over its
   applications, every ∀ over its arguments instantiated at the sequent's argument terms, a let of
   its application a ground equation. A result claim over it is the logic's (DecideRangeClaim).
4. **A call owes its argument's purity**, refused where the λ writes a captured cell or runs an
   effect.
5. A fact over the symbol is shown as J writes the application, `c(x, y)`.

## Why not

- **Congruence for every application of a free function**: unsound for a λ writing a cell; the
  first build did this, and `pure` is where the license comes from.
- **The domain as a mark at each application in the body**: every instance is inlined, so the λ's
  own obligations already meet every application; the guard of the codomain is the domain's only
  use in the definition's proof.
- **The codomain decided at each application of the λ**: ADR 0158's "Why not": a claim proven at
  the arguments it meets is not the claim.
- **A type string for the arrow**: a set of functions is no value's representation; the arrow
  lives beside the type (`SigParam.Arrow`), which stays `any`, so no consumer of types changes.
- **Instantiation at the c-terms present only**: incomplete, the three-point cycle (sorted-research
  §3.1), which is now a test.

## Consequences

- max3 under (A) and (T) is proven once and runs on four targets; the three-point cycle is refuted
  only through (T)'s instance at an absent pair.
- The sort's `ensure` (ADR 0177 item 1) can now be stated on `sort.by`'s comparator; what remains
  is the merge's proof itself, its run table, and the law owed at a call by a comparator whose law
  needs induction (freq's `wcmp`, stage 5).

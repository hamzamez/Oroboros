# A sorted copy is proven once; the merge waits on the rank (ADR 0177 item 1)

Date: 2026-11-26. ADR 0177's item 1, one merge's contract proven once (hamza, 2026-11-26: "Go
ahead, always mathematical and algebraic, follow the algebra").

## What was measured

The merge first: `merge(x, y, c)`, two sorted tables into a sorted one, c a pure arrow under (A)
and (T), its invariant the classic one (the written prefix sorted, and below both remainders). It
was refused, and three causes were found in turn:
1. **The entry, vacuous, was refused, in 3 min 18 s.** The index set held every read's index and
   every argument of c, so a 3-binder law's |I|³ passed the budget, and a schema past the budget
   failed the whole sequent before its goal was read.
2. **Then the entry still failed**, ∀ over `0..0 + 0 - 1` with c(b(p), b(q)) over a zero-filled
   buffer, whose reads McCarthy's base case makes conditionals; purifying c's arguments made it
   hold. Why it failed without is not isolated: a smaller witness, the same claim over a
   zero-filled buffer with one law, is proven with and without purification (c over a
   conditional is an atom of its text, which the translation reads), so the fault's witness is
   the copy, refused under it in 3 min 6 s.
3. **Then every step failed**: each `again` holds 17 to 26 of c's argument terms, (T)'s |V|³ is
   4,913 to 17,576 instances, past the budget in 44 sequents, so transitivity is never assumed.

The first two are fixed; the third is a decision (sorted-research §3.2). The merge's other half,
a sorted copy (the prefix sorted and below the rest, no (T) needed), is the step's program.

## What was built

- **Two sorts, in the hierarchy's order** (emit/arrays.go): a schema's binder used as a symbol's
  argument ranges over the symbol's ground arguments, every other over the index set; the index
  schemas first, their reads then c's arguments for the element schemas (Bradley, Manna and
  Sipma's sorts; Sofronie-Stokkermans' hierarchy). A schema past the budget is not assumed instead
  of failing the sequent: a hypothesis dropped is sound.
- **Purification** (Nelson and Oppen 1979): each argument of a symbol's application that is no name
  or integer is a fresh constant with its equation in Γ.
- **Hoare's procedure rule** (core/reduce.go, emit/requires.go): a definition over a pure arrow is
  decided at the definition whatever it states of its result, and its instances carry its loop
  invariants proven and its assertions as facts, true of every c the `where` admits by
  substitution; the instance owes the `where`. A proven invariant on the logic's route is assumed
  and owes nothing, as on the linear route.
- **Tests**: `TestASortedCopyIsProvenOnce`: the copy proven once and run, **1 4 9**; an unsorted
  literal refused at the call; the invariant without its dominance clause refused at the
  definition, with and without an `ensure`. **THE PLANTED FAULTS**: the instance re-decided, the
  arguments left impure, one sort, each refusing the copy; the definition decided only where it
  states an `ensure`, accepting a false invariant where it states none.

## What failed first

- the three causes above, in that order;
- **the instance re-decided the definition's invariant**, c the λ unreduced under its binder,
  `(fn(u, v) { u - v })(b(p), b(q))`, a read being no value β substitutes there; the generic proof
  had passed;
- **a false claim compiled, introduced by this step and caught by the full check**: deciding a pure
  arrow's definition whatever it states left its constant-bound `ensure` to the interval route,
  which its caller then never handed it, so `ensure r > 0` over the cycle's c(d, a) compiled and
  printed −8. Over a pure arrow every claim of the result is the logic's; the false bound is now
  a refused case, its fault (`PlantArrowBoundsToIntervals`) accepting it. The IR's own route for
  an arrow's claim, which the cycle had witnessed, is reached now only by an arrow without `pure`
  (`pick`, a guard on f(x, x), refused before ADR 0178 for having no set);
- **purification's small witness witnessed nothing**: proven with the fault too, so removed (above);
- **an `assert` with a ∀ over a buffer its scope later writes** is refused by the state translation,
  the quantifier's λ read as a closure over the cell: a gap of its own, met on the way, not this
  step's;
- **the per-instance fault was first witnessed by nothing**: the copy has an `ensure`, so its body
  was decided anyway; the fault's real effect is on a definition stating none, now its witness.

## Paid and bought

| | |
|---|---|
| compile time | the copy compiles in 28 s, its sequents the index sort's 2-binder instances; under the faults 32 s, 3 min 6 s and 1 min 13 s; the test about 14 min, the compiler step's heaviest; every program in the corpus byte-identical (none has an arrow); the merge's refusal 39 s |
| run time, code size | none: the claims are erased |
| proofs | unchanged in the corpus: 13,033 of 13,087 operations, 1,672 of 1,976 loops |
| refusals changed | a definition over a pure arrow with no `ensure` is now decided at the definition; its instances owe only the `where` |
| compiler lines | core +40, emit +203 −25; tests 90 |
| documents | sorted-research §3.2, the merge's measurement and the rank; ADR 0177's status |
| a rule made less general | none |

## Not built

- **The merge**: (T) past the budget. The rank (sorted-research §3.2): where c occurs only compared
  with 0, a total preorder is ρ's pullback of ℤ's order, so c(s, t) ⋈ 0 is ρ(s) ⋈ ρ(t) and no law
  is instantiated. Its trigger is the decision for hamza: `Preorder(S)` named (the algebra of sorts
  first), or the laws recognized in a `where`.
- The copy's 28 s: the index sort's instances at every index pair, of which the step reads a few.

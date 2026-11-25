# 0170 — A table's set is a formula, at a call and in a body

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "go ahead. always mathematical and algebraic, if the algebra
points to something better follow it", on [callbacks-buffer-research](../callbacks-buffer-research.md)
§7 step 1, whose §2 found the first half; the second half is the book's finding 135, a false claim
accepted, found building it, which goes ahead of the plan). Amends
[ADR 0154](0154-a-calls-sort-claim-is-decided-at-the-call.md) for a table of an integer range.
**Built** ([tableset](../../gauntlet/results/tableset-2026-11-25.md),
[elemclaim](../../gauntlet/results/elemclaim-2026-11-25.md)).

## Context

A header `fn f(t ∈ Array(lo..hi))` says f's argument is a table whose every element lies in lo..hi.
Two procedures read that set, and each read half of it:
- **the IR's intervals** read the element set off the parameter's type, so `s + t[i]` was proven;
  the **refinement layer**, which alone decides a read's and a store's domain (ADR 0119), had no
  fact about the atom t(i), so `h[t[i]] := …` into a table of hi + 1 elements was refused on every
  target, and the book's histogram carried a guard arm for it;
- **at a call** ADR 0154 gave the whole claim to the type checker, which compares sorts and reads a
  literal's or a rule's elements as an unranged `int`, so `g(array { 3, 10 })`,
  `g(alloc(array { 3, 10 }))` and `g(alloc(array { k + 10 : k ∈ 0..n - 1 }))` compiled against
  `fn g(t ∈ Array(0..9))`, while an argument declared `Array(0..20)` was refused by containment.

## The derivation

1. **t ∈ Array(S) is a formula.** A table is the function t on [0, len t) (tables.md §1), and its
   set is the image's containment: t ∈ Array(S) ⇔ ∀ k ∈ 0..len(t) − 1 : t(k) ∈ S. For S = lo..hi
   that is the array property fragment's universal (Bradley, Manna and Sipma 2006), which stage 3 of
   the logic instantiates over the index set (ADR 0145).
2. **In a body it is assumed**, where the header's `where` is: at an entry point, whose sets are
   its caller's (ADR 0028), and at a definition kept as a function, whose calls are decided on the
   IR (ir.md §2.5). A literal table's image is the finite set of its entries, so a let-bound
   literal's set is their hull [min, max], assumed the same way.
3. **At a call it is owed**, of the argument a: the same formula with a for t, an obligation where
   it was an assumption. It is logic (ADR 0049): a where-mark, decided and erased, so a costs no
   copy at run time and a rule given as a is not kept from fusing.
4. **It is decided where a's element facts are.** The IR's interval analysis keeps, for every table
   value, an interval containing every element (array smashing): a literal's entries, a rule's
   body, a build's fill and stores, a host's in-place writes by its declared set. el(a) ⊆ [lo, hi]
   implies the formula. So the claim is decided first on the IR, by lowering a in the decision's own
   lowering (thrown away after it decides, so a rule there is lowered as its allocation), then by
   the logic. A residual that lowers only after FlattenProducts (a store of a pair) has its claims
   decided on the flattened residual, each handed back to its mark by the order a walk meets them.
5. **The type checker keeps the sort.** The claim's range part is the formula; its sort part, a
   table of integers and not a string, stays ADR 0154's typing mark.

## Decision

1. A parameter `t ∈ Array(lo..hi)` (an end in int64) is assumed as ∀ k ∈ 0..len(t) − 1 : lo <= t(k)
   <= hi by the refinement layer at its definition's root; a let-bound literal table of integers,
   as its entries' hull.
2. A call's sort claim `(#in "array int lo hi" a i)` carries, beside its typing mark, the where-mark
   `(#reqw f φ(a) body)` with φ the formula of a; decided by the IR's element intervals, on the
   flattened residual where only that lowers, then by the logic; refused as *f takes a table in
   Array(lo..hi), and an element of a is not proven in lo..hi at a call*.

## Why not

- **The type checker ranges a literal's elements.** It would decide `array { 3, 10 }` and miss a
  rule's, a build's and a host's, whose elements are the IR's facts; and the checker's integer sort
  is ℤ by design (ADR 0033), a range an obligation, not a type.
- **A range mark `(#req f t S a)` on the argument in place**, as a scalar's. A mark around a table
  in operator position stops `betaTab` from fusing a rule, and every walker that reads a table's
  form through its marks would need to learn it; and a rule never becomes a value the IR could
  decide. The where-mark is beside the value, not around it.
- **The refinement layer alone.** It knows a parameter's set and a literal's entries, and nothing of
  a build's stores or a host's writes: crc32's table, cmp's buffers and the windows command line
  would be refused, correct programs.
- **An ascription `(the S a)` lowered into the printed IR.** It copies a non-name argument, a
  literal or a rule, into the program that runs, and allocates a rule.
- **Deciding the claim on the printed lowering, after flattening.** The marks are decided before
  anything else reads the residual (ADR 0037); the flattened residual is lowered for the decision
  only, where it is needed, and the program's own path is unchanged.

## Consequences

- The book's histogram needs no guard arm; §15.3 teaches the header's set, and a 10 is refused at
  the call that writes it.
- A dropped argument's marks are kept (the same step's defect, the IR's L7 at β), so an element
  claim on a parameter nothing reads is decided too.
- The decision lowers each claimed argument once more, and a residual with a product store twice;
  measured in elemclaim-2026-11-25.

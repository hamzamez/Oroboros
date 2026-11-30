# Claims that are facts, and results that are products

2026-11-29, the night after two segments (hamza: "don't stop working this night … follow the algebra where it leads"). The
program of the step before met three refusals of true claims (the book's 150, 151, 152), and each led to the next. Nine
gaps, one algebra: **a claim proven is a fact wherever it stands, and a definition's results are a product, whatever its
factors and whatever it is lent.**

## The algebra

**1. A mark is the identity on its value.** An obligation's mark, an invariant's, a claim's: `(#reqw def φ e)` is e, with φ
decided. So a loop under one is the loop, and a name bound to it has the loop's summary. Read as no loop, stating a true
invariant took the result's facts away (151), and so did a definition's true claim on a parameter.

**2. A fact under Γ is a fact under Γ′ ⊇ Γ.** A tuple from a loop is taken apart by its projections, each a loop differing in
its exits alone, so each finds the producer's head facts. They were looked up under the facts the earlier components had
added, where they were not, and the second component of every loop had none.

**3. A claim inside the word is a fact beside ℤ.** A binder's claim is proven or the program is refused (ADR 0069). The
pipeline erased it where the program held anything exactly, for a reason that had ended when claims became obligations; and
`print_int`'s renderer is ℤ's, so every program that prints an integer lost its claims (152).

**4. A component of a claim is a projection.** `ensure a <= b` over f : A → B₁ × B₂ is of π₁ and π₂ of each value the body gives. It
had named the last result the whole tuple (150). A component's declared set is a claim like a result's, and the logic
decides it where the intervals forget a relation (157). And x ≐ (c ? a : b) is a hypothesis of a formula, 𝒪's let clause, where
the translation unfolded linear definitions only (158).

**5. The results are a product, and the isomorphism is at the product.** ADR 0128's currying of a record is
Π S_l → R ≅ S₁ → … → R at a parameter and the product of the leaves at a result. It was written for a result that **is** a
record. At B₁ × … × R × … it is the leaves in place, by associativity; a claim's components are counted as they are. Where the
definition is lent a buffer the isomorphism is **inside the scope it borrows**, where its value is its own results, since the
state translation that hands the buffer back runs after; and where it is lent a cell, its view is opened at the call, where
the mode is read. A cell's write-back is before the continuation of a call whose product is taken apart, the commuting
conversion (E e) k = E (e k); and the buffers a value variant borrows are its outermost scope.

## What was built

`core.IsLoopInvariant` and the peeling in `let`; `letInnerAt`; `EraseWordAscriptions` keeping a claim in the word;
`ResultComponent` for a program's `ensure`, through the flattening of a sum and a record; `DecideComponentSet`;
`conditionalLetsHold`, tried where the three tiers fail; `recordResults`, `curryResults`, `openViews`; `CellParamsAsRefs`;
`leafAt`. Two chapters: §17.7 on several results, §12.8 on a claim over a record's parts.

## What failed first

- **Reading a kept definition's stated `ensure` at its calls** (a candidate of its postcondition): built, and no program of
  mine witnessed it, so it was taken out. What it was for is real: a definition's `ensure` is not a fact of its caller where
  the inlined body does not show it again (159). The book said it was. The sentence is corrected, and the fact belongs with
  the order's item 7, where `x'` in a program's `ensure` needs the same carrier.
- **The isomorphism outside the borrow**: the state translation then pairs the buffer with the curried product, and the caller
  reads the pair as the record.
- **The buffers as the variant's product**: the state translation wants each tail a tuple written out, and the variant's is a
  cell's scope. Its value is bound whole instead.
- **My own test** claimed p.l <= p.h of {1, n} for n in 0..10. The compiler was right at n = 0.

## The faults

Thirteen, each seen: the mark read as no loop; the later component's lookup; the claim erased; the component the whole; the
component's set by the intervals; the conditional's name unconstrained; the isomorphism outside the borrow; a cell's operations
unread; the write-back inside the product; the view a function of the cell; the leaf a redex; the buffer's scope inside the
variant; a leaf's set no premise.

## Not built

- 159, above. A claim on a result that is a **variant** is refused, naming it.
- A definition with a cell decided alone reads the cell as its set: `s := n; s + n` in 0..20 is refused as 0..1010. The state
  passed, it would be exact.

## Paid and bought

| | |
|---|---|
| bought | nine refusals of correct programs, seven of them in the compiler's words |
| emitted text | unchanged, 944 runs byte for byte |
| proofs | unchanged on the corpus |
| refusals | fewer, and none added but a claim on a variant among several results |
| compiler | about 520 lines, 420 of tests |
| compile time | 1.00× the baseline over 162 compiles, noted and not judged |
| run time | none |
| less general | nothing |

# 0177 — The sort's `ensure` is a theorem in the theory of a preorder

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "I agree in principle", then "Go ahead, always mathematical and
algebraic, follow the algebra", on [sorted-research.md](../sorted-research.md) §6, decisions 1–4;
decision 4 as amended by the words audit, no `ghost` keyword). Extends [ADR 0173](0173-a-sort-by-a-comparator-is-the-languages-and-stable.md)
items 2 and 4. **Built**: item 3 ([bufinv](../../gauntlet/results/bufinv-2026-11-25.md)); item 2's procedure and
item 1's arrow (ADR 0178, [puresym](../../gauntlet/results/puresym-2026-11-25.md)); item 1's proof
once, an instance owing the `where`, on a sorted copy ([sortedcopy](../../gauntlet/results/sortedcopy-2026-11-26.md));
the rank built (ADR 0180, [preorder](../../gauntlet/results/preorder-2026-11-26.md)), the merge proven once
in 15 s ([merge](../../gauntlet/results/merge-2026-11-26.md), `examples/logic/merge.oro`), then the run table (item 4).

## Context

ADR 0173 made the sort the language's and the comparator's law the premise of its postcondition.
sorted-research asked where the proof is done, what the logic needs for it, and how the merge's
runs are stated.

## The derivation

1. Per call, the law never helps: an arithmetic comparator's order facts follow from its body, and
   an opaque one's (freq's `wcmp`) cannot be proven; and every call proves the sort's loops again.
   Once, in the theory T≲ of a total preorder (c a binary symbol into ℤ, its laws (A), (T), (E) the
   axioms), the law is the interface between the theorem and its uses (ADR 0035's theory checked
   once, for a theorem).
2. The theorem's sequents speak of c(a[i], a[j]): congruence over c's applications and the axioms
   instantiated at the ground terms present, complete where the extension is local
   (Sofronie-Stokkermans 2005), then the Omega test.
3. A merge writes a buffer, and after the state translation the buffer is a loop variable, its
   version at the head; a store is the function update b′ = b{k ← v}, read by McCarthy's axiom.
4. The runs at multiples of w are outside Presburger arithmetic; a table of run starts, written
   beside the merge and read only by formulas, makes them linear, and is erased because nothing
   computes with it.

## Decision

1. `sort.by`'s `ensure` is proven at its definition with c a symbol of the logic, a call owing c's
   three laws and gaining sorted(r); the comparator parameter written as j.md §2.4's arrow.
2. Stage 4's procedure is congruence and the axioms' instances at every triple of c's ground
   arguments, c(x, y) an unknown for each pair, complete by Ψ-locality (proven, sorted-research
   §3.1; at the c-terms present alone it is not); Nelson–Oppen is not built.
3. **An invariant may read a buffer the loop writes** (built): its λ takes the buffer's threaded
   name as a parameter before its own, and is the array theory's formula, quantified or not; a read
   of a store is McCarthy's case split, its base a `build`'s zero fill, 0 inside the table; a product of
   variables is congruent (Ackermann's constraint for `*`, commutative); a claim on a table a loop
   fills is placed at the loop's exits through the buffer's scope.
4. The run table is an ordinary `var`; dead-buffer elimination erases it, built with it.

## Why not

- **The proof per call**: decision 1's derivation; the law idle, the loops proven at every call.
- **Nelson–Oppen**: Ackermann's reduction is the combination for these theories, done by translation.
- **The run structure by `mod w`**: undecidable arithmetic.
- **The run table kept**, or **insertion sort**: a store per element per pass for a proof, or O(n²).
- **A `ghost` keyword**: a usage, computed (the words audit's second pass).

## Consequences

- A buffer's elements in an invariant, owed since ADR 0145's stage 3 ("reads over writes under a
  ∀"), are built, and with them a definition's `ensure` over the table its loop fills.
- An invariant that reads a buffer only through `len` is kept as written, every version's length
  being one.
- The product's congruence is stage 4's first piece; the rest, for an uninterpreted comparator, is
  decision 2's build.

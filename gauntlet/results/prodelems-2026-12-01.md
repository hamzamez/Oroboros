# A table of products owes its elements: 2026-12-01

A false proof, ahead of everything (the book's finding 212), since a table of tuples was a parameter:

    fn f(t ∈ Array((0..9, 0..9))) (r ∈ 0..9) ensure 0 <= r && r <= 9 { if len(t) > 0 { t[0][0] } else { 0 } }
    export fn g(n ∈ 0..1000) (Int) {
        u = array { 1, 2, 3, 4, 5, 6, 7, 8, 9, 10 }
        k = f(mk(n))            // a table whose first element is (n, 1)
        u[k]                    // compiled: 991 places past u's end
    }

It was found writing the plan's item 4, finding 180: a claim over a sum, decided case by case, assumes a payload's set, so the first question was whether a call
owes it. Finding 180's own last sentence said a table of tuples' elements are owed at no call, and nobody asked what believed them.

## 1. The algebra

**A header's set is a claim, whatever it is of** (ADR 0197): t ∈ Array(S₁ × … × Sₙ) is ∀ k : t(k) ∈ S₁ × … × Sₙ. A body reads the table flat, f(i, j) = t(i)(j)
in one table of i·n + j (Theorem P), whose element set is the hull of the Sⱼ. So the hull is what a body assumes, what a definition establishes of what it answers or
leaves in a buffer it is lent, and what a call owes: one set on the three sides. A literal's components are columns, [0, n) → A × B ≅ ([0, n) → A) × ([0, n) →
B), each owed in its own set. A table of records is one of their leaves.

**A claim acts on its set's components** (id_{F(S)} = F(id_S)): a table that a variant, a tuple or a record holds owes its elements where it is taken apart.

**The proof is the element interval's.** `∀ k : lo <= a(e(k)) <= hi` holds when every element of a lies in [lo, hi], whatever indices e reads, so the IR proves the
flat reading of a claim it could not parse as a's set. It reads such a formula to prove it, and never to assume it (`emit.ElementsRead`).

## 2. A claim over a sum (finding 180)

∀ m ∈ 1 + X : R(f(m)) is R(f('none)) ∧ ∀ p ∈ X : R(f('some(p))): a variant's set is finite and not recursive, so a definition over one is decided as many times as it
has cases, its parameter the case's value and the payload a parameter of its own. A sum inside a sum, and two beside each other, are their products. It was refused as
a claim over a function, since a sum is taken apart by applying it. A variant the program declares is a set of a header too, which it was not beside a claim.

## 3. What it met

- **A definition lent a table of records that writes a component** reduced alone to an override of no known labels, and its claims were decided nowhere, in
  silence: the header has the labels (`NormalizeUnder`). So has an entry point's, and `export fn f(t ∈ Array(record { … }))` compiles now.
- **What a definition answers, where it is a table of products**, was lowered against its unflattened set and refused once it was asked.
- The exact claim, each component in its own set, refuses a table that a definition with the same set has just built, since neither the IR's nor the logic's facts
  of a built table are by component. The hull is what the facts are of.

## 4. What failed first

- The first claim, by component, was given to the logic, which knows nothing of a built table's elements: every true program was refused.
- `literalColumn` took an entry apart by `Body`, which lowers no index, and the column named another variable.

## 5. Faults

`emit.PlantProductElementsUnowed`, `ir.PlantProductResultUnclaimed`, `core.PlantPayloadElementsUnowed`, `PlantHeaderUnshaped`: nine programs, each accepted in its set,
refused past it, and accepted past it under its fault (`TestATableOfProductsOwesItsElements`). `emit.PlantRecordTableKept`, `PlantResultUnflattened`,
`PlantSumClaimRefused`, `PlantVariantNoSet` (`TestAClaimOverASumIsItsCases`).

## Not built

A component's own set where the table is not a literal (a strided element interval on the IR); a table of tables', which has no representation; a formula of a header that
names a parameter that is a sum.

## Paid and bought

| | |
|---|---|
| bought | a read past a table's end refused; a claim over a sum; an entry point's table of records |
| emitted text, proofs | the corpus's unchanged, 14,881 of 14,933 and 2,150 of 2,463 |
| refusals | a table of products whose elements are not proven in their hull |
| compiler | about 260 lines |
| made less general | nothing |

# 0233. A spec has a frame, read off its equation, and a sort promises its elements; completes 0231

Date: 2026-12-13
Status: Accepted (assessment-2026-12-12 §5 item 4; the notation ADR 0230's, nothing new in it)

## Context

`sort.by` promised an order and not that its result is the table in another order. ADR 0231 left it as a statement of counts, a multiset's, outside the fragment. By ADR 0230 a
count is a spec in ℤ,

```oro
spec count(t ∈ Array(Int), n ∈ Nat, x ∈ Int) (Int) { if n == 0 { 0 } else { count(t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }
```

and the statement is `∀ x ∈ Int : count(r, len(r), x) == count(t, len(t), x)`: two bags are equal where their multiplicities are. What the proof of a merge needs is one linear
equation, count(b, i + (j − mid), x) = count(a, i, x) + count(a, j, x) − count(a, mid, x), kept as one element goes over. It did not follow for two reasons, neither about sorting.

## Decision

1. **A spec has a frame, and it is read off its equation.** f(t, n, x̄) *reads t below n* where each read in its equation is t(n − c) with c > 0, and t goes on only to f itself at
   n − c with c ≥ 0. By induction on n, which the spec's descent has proven to end, two tables that agree below n give f one value. So a store at k ≥ n changes no f(t, n, x̄),
   and the prover has the equation under that premise, k ≥ n being owed as any fact is. Nothing is declared: a spec that reads at n has no frame, and none is taken.
2. **And its value at a choice's or a loop's answer is its value at what the exit taken gives**, as a read's is.
3. **A ∀ is asked at each x a spec is applied to**, its tables aside: count of a and count of b are one function of x for each table (ADR 0230's congruence), and a fact about every
   x of the one is wanted at the x of the other.
4. **What an arm showed is known where its answer is**: after `if c { … } else { … }` holds (c ∧ Q₁) ∨ (¬c ∧ Q₂), Dijkstra's strongest postcondition, whatever the choice answers.
   A truth value's had brought its value alone.
5. **`sort.by` promises it**, beside the order, and the library gives the two words it is said with: `sort.count`, and `sort.alike`, that two tables alike below n hold each x as often
   there.

## Why not

- **A permutation as a table of indices**, r[p] = t[π[p]] with π injective: in the array property fragment, with no spec, and a ghost table carried beside the runs. It proves the
  same and says it worse: a caller who wants to know that nothing is lost is told that a table exists, and has the bag's equation still to prove.
- **A multiset as a sort of the logic** (Leino's, Boogie's `MultiSet`): its theory is this count, with the frame as an axiom. Here the frame is a theorem of each spec.
- **A `reads` clause** (Dafny): the author says what the equation says already.
- **The lemma by hand**, a store's two tables and what they agree on: a loop's body has no name for the table before its store, and would need a copy made to be proven with.

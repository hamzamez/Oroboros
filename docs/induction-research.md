# Sets defined by induction: what a list in a table needs

2026-12-22. The plan's item 5: "a list in a table, a free list, where `∗` would be written; hamza decides after". **The answer: nothing is to be added to the language.** The programs below run through the compiler, each proven; the one wall met was the prover's, and is gone.

## 1. What the literature has, and what it is for

Separation logic defines a list by induction on the heap (Reynolds 2002):

    lseg(x, y)  :=  (x = y ∧ emp)  ∨  ∃z. x ↦ z ∗ lseg(z, y)

The definition says three things at once: which cells there are, that the links go from one to the next, and, by `∗`, that no cell is met twice. Deciding entailment between such predicates is a procedure for each shape (Berdine, Calcagno and O'Hearn 2005, for lists), and is undecidable of inductive predicates in general; [pointers-research](pointers-research.md) §13.7 drew the line there:
views are ranges, and **a shape is a fact of the contents**.

## 2. A list in an arena is a function of ℕ

With the cells in one table, links are integers, and a list from h is the orbit of h under `next`:

    at(0) = h        at(k + 1) = next[at(k)]

A recursive `spec` ([ADR 0230](decisions/0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md)) is that function. Then each part of `lseg` is a formula there is:

| separation logic | in the contents |
|---|---|
| lseg(h, nil) with m cells | `at(next, h, m) == nil && (∀ k ∈ 0..m-1 : at(next, h, k) != nil)` |
| no cell twice, the `∗` inside it | `∀ i, j < m : i < j ⇒ at(next, h, i) != at(next, h, j)` |
| two lists apart, `lseg(h, nil) ∗ lseg(r, nil)` | `∀ i < m, j < n : at(next, h, i) != at(next, r, j)` |
| the frame, a store off the list | a lemma, by induction on k |

The least fixed point is not needed, because **m is given**: a list of m cells is finite by its length, and "there is such an m" is what an inductive definition would add. A program that keeps lists keeps their counts, or the bound on them, its table's length.

`∗` is written nowhere. It says that two footprints are apart, and here a footprint is a set of integers.

## 3. The programs, run

8 cells, 8 the end of a list; `at` the spec above.

| program | what came back |
|---|---|
| `length`, following the links, `where` the list has m cells, `ensure r == m` | **proven, and proven to end**: `n ≤ m` is the invariant, which memory-state §5 had as the wall |
| the same without the end's premise | refused at a call where it is false, accepted at one where it is true |
| `frame`, a lemma: a store at a cell the list does not pass leaves it | **proven**, `if k > 0 { assert frame(…, k - 1) }` |
| the same without "does not pass" | refused |
| `reverse`, and the first cell is now the last | **proven**, 15 s, with two steps written in the loop, that the cell met is none of those before it: `assert ∀ j ∈ 0..n-1 : at(a, h, j) != at(a, h, n)`, and the same of the first |
| a lemma, that such a table's links, all turned, are the list backwards: `at(b, last, k) == at(a, h, m - 1 - k)` | **proven**, by induction on k |
| a free list: `take`, whose answer begins a list one shorter; and a cell given back, the list one longer | **proven**, 0.3 s, by two lemmas, the frame's and `at(next, next[h], k) == at(next, h, k + 1)`; without "the cell is not on it", refused |
| `reverse`, and **every** link turned: `∀ j ∈ 1..m-1 : next'[at(a, h, j)] == at(a, h, j - 1)` | **proven**, 10 s, and in the corpus: `examples/logic/linkrev.oro` ([reversal](../gauntlet/results/reversal-2026-12-22.md)) |

## 4. The wall, and what it was

The last was refused when this was first written, after 66 to 128 s, and this note said a ∀ of two variables wanted a pattern of two applications (Detlefs, Nelson and Saxe 2005). **It did not.** The pattern of one variable that is built (Bradley, Manna and Sipma 2006) was not solving for an application's argument, took a read at at(j) for one at j, and gave what each instance made its allowance over again. With those three put right each variable is found by its own application, one after the other ([reversal](../gauntlet/results/reversal-2026-12-22.md)).

## 5. Decided

hamza, 2026-12-22: the first, no inductive sets and no `∗`.

1. **No inductive sets, and no `∗` in a claim.** Recommended: they would add a procedure for each shape, and say nothing the contents do not.
2. A sugar for §2's first two rows, if programs ask: `set List(next, h, m)`, a set definition as any, in a library.

# Sets defined by induction: what a list in a table needs

2026-12-22. The plan's item 5: "a list in a table, a free list, where `∗` would be written; hamza decides after". **The answer: nothing is to be added to the language.** The programs below run through the compiler as it is, and one wall is met, in the prover and not in what can be said.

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
| `reverse` in place, the cells not yet turned as they were, and its end | **not proven**, 27 s; **proven** as part of the next row, which claims more, 7 s |
| `reverse`, and the first cell is now the last | **proven**, 15 s, with two steps written in the loop, that the cell met is none of those before it: `assert ∀ j ∈ 0..n-1 : at(a, h, j) != at(a, h, n)`, and the same of the first |
| a lemma, that such a table's links, all turned, are the list backwards: `at(b, last, k) == at(a, h, m - 1 - k)` | **proven**, by induction on k |
| a free list: `take`, whose answer begins a list one shorter; and a cell given back, the list one longer | **proven**, 0.3 s, by two lemmas, the frame's and `at(next, next[h], k) == at(next, h, k + 1)`; without "the cell is not on it", refused |
| `reverse`, and **every** link turned: `∀ j ∈ 1..m-1 : next'[at(a, h, j)] == at(a, h, j - 1)` | **not proven**, 66 to 80 s before it says so |

## 4. The wall

The one not proven needs that at(j) ≠ at(n) for each j < n, an instance of a ∀ of two variables, and then the read `next[at(j)]` past the store at `at(n)`. Written as a step in the loop, `assert ∀ j ∈ 0..n-1 : at(a, h, j) != at(a, h, n)`, it is proven where the invariant has one ∀ and not where it has two, from the same premises. And the plain reversal is refused where the same with one more claim is proven. So it can be said, it follows, and **the prover's allowance runs out**, sooner or later by what else is there: a ∀ is instantiated at every term
of its sort, and each `at(…)` is a term of the index sort and an index itself.

The literature's answer is a trigger, a pattern saying at which terms a ∀ is asked (Detlefs, Nelson and Saxe, "Simplify", 2005), and for a ∀ over a table's index the reads of that table are the pattern (Bradley, Manna and Sipma 2006), which is what is built; for `∀ i, j : i < j ⇒ f(i) ≠ f(j)` it is **the pair of applications of f**. The plan holds "a ∀'s instances by a pattern of several variables" as not next, for want of a
program. This is one.

## 5. For hamza

1. **No inductive sets, and no `∗` in a claim.** Recommended: they would add a procedure for each shape, and say nothing the contents do not.
2. **The pattern of several variables moves into the plan**, `reverse` its program: an instance of `∀ i, j : φ` at the pairs of terms f is applied to. It is the prover's, with no surface.
3. A sugar for §2's first two rows, if programs ask: `set List(next, h, m)`, a set definition as any, in a library.

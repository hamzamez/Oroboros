# 0231. A sort owes an order of its table's own elements, and a body is proven once; completes 0177 and 0181

Date: 2026-12-12
Status: Accepted (the plan of 2026-12-12, its item 4; ADR 0181's decision 1, hamza 2026-11-26)

## Context

ADR 0181 decided that `sort.by` asks its comparator to be a total preorder of t's elements, and promises them in its order. It waited for `freq`, whose comparator is a
loop over the bytes of two words: the law would need induction, the decision said, or the order on strings as an operation with its laws.

Asked, neither was so. What was missing is that a claim could say nothing of a call whose function has a loop.

## Decision

1. **`elems(t)` is a set**, t's image {t[k] : k ∈ 0..len(t) − 1}, in a definition's arrow, a set given to another, a quantifier and `e ∈ elems(t)`, as it was in a host's
   declaration (ADR 0175). `sort.by(t ∈ Array(Int), c ∈ order.Preorder(elems(t)))`.
2. **It is read two ways, which are one.** Owed, ∀ u ∈ elems(t) : φ(u) is ∀ k ∈ 0..len(t) − 1 : φ(t[k]), the quantifier along t. Assumed, u ∈ elems(t) is a predicate of which
   the logic knows that each t[k] has it: what is proven of every set holding t's elements is proven of the least.
3. **A claim that calls a function with a loop is proven at its elements.** ∀ x ∈ S : φ(x) is φ at an x of S of which nothing more is known, so φ's calls are run there as
   code, in a region of the proof's own, their claims owed and their promises gained as anywhere. The region is erased with the claims. What a claim has of such a call
   is what the definition says of itself, its `ensure`, and no more. **And it calls what ends**: each loop of the region is proven to end, or the claim is refused. An
   `ensure` is proven of every end a function has (partial correctness), which a program that is past the call has seen, and a claim, whose call is not run, has not: of a
   function with no end every promise is proven. (Added the same day: `assert bad(n) <= 100 && n < 0` had been accepted of an n in 0..9.)
4. **`order.compare` says where two tables first differ**, and the order's laws follow without induction: u before v at i, v before w at j, so u before w at the
   lesser of i and j.
5. **A body is proven once** (Hoare's rule of a procedure), where a definition takes a function its header states a law of, or promises something and states a loop's invariant: its
   invariants, assertions, indices and stores with its `ensure`, at unknowns. A call owes the header, and the claims of the function it gives, and takes the rest. That
   proof is a function of the compiler, the target and the text it reads, so it is stored once a machine.
6. **The prover chooses its facts by counterexample.** Asked of the claim alone, it takes the facts the values it finds break, and asks again: a few dozen of a
   thousand. And it branches only on a choice those values do not satisfy.

## Why not

- **The law over ℤ** (`Preorder(Int)`): freq's comparator reads a table at its arguments, and is defined on the words there are.
- **The law as a premise of the `ensure`** (ADR 0181's derivation, 3): two proofs of one body.
- **A type parameter S, and parametricity**: the sort only moves what it is given, so an order of S is enough by a free theorem (Reynolds 1983). It is the better
  reason and needs a checker of it; the predicate says the same in the logic there is.
- **Laws of the order on strings as axioms**: they are proven, in a second.
- **The body's claims at each call**: of freq's comparator they are formulas with a loop in them.
- **Every fact to the solver at once**: the sort's proof was past its budget, or six times slower.

## Consequences

- A comparator not proven an order is refused at `sort.by`, saying the law and what is known. No notation is new.
- A caller has the order: `find(sort.by(t, …), x)` gives a binary search the premise it asks (`examples/logic/lookup.oro`).
- **Not promised**: that the result is a permutation of t, each element as often as in t, which is a statement of counts (promised since 2026-12-13, [0233](0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md)); and stability.
- `sort.by` on a table of other than integers waits for a program, as before.

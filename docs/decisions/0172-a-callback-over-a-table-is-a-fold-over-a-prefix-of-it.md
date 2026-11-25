# 0172 — A callback over a table is a fold over a prefix of it

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "Go ahead, always mathematical and algebraic, if the algebra
points somewhere better follow it", step 5 of [callbacks-buffer-research](../callbacks-buffer-research.md)
§7, whose decision 3, `calls 0..len(a)` and `elems(a)`, this replaces by the one promise both are
consequences of). Amends ADR 0143's markers. **Built** ([over](../../gauntlet/results/over-2026-11-25.md)).
**Its spelling reversed by [ADR 0175](0175-a-callbacks-tables-are-its-arrows-sets.md)**: `over a` restated
j.md §2.4's arrow, `f ∈ fn(x ∈ elems(a)) (…) calls 0..len(a)`; the derivation and the analysis stand.

## Context

ADR 0143 gave a callback claim two promises of its host, `ordered` and `calls K`, K a range of
constants. A histogram through forEach then needed two clamps: one for the λ's parameter, of which
the claim `NumAct = fn(x ∈ Int)` says only that it is an integer, and one for each count, which the
λ's activations increment an unknown number of times. The note's §3.5 proposed a count bounded by a
term of the arguments, `calls 0..len(a)`, and the elements as the claim's domain, `elems(a)`.

## The derivation

1. What ECMA-262 says of forEach, what `LongStream.forEachOrdered` over `Arrays.stream(a)` says,
   and what `go doc slices.EqualFunc` says, is one statement: the host's j-th call of f is on a(j),
   for j in a prefix 0..n − 1 of a's domain, n ≤ len(a) chosen by the host (all of it for
   forEach; until a result for some, every, findIndex and EqualFunc). So F(a, f) is a left fold of
   f over take(n, a) (Bird and Meertens' `foldl` over the list a), and under `ordered` it is the
   state monad's lift of that traversal, the fold ADR 0171 lends a buffer to.
2. Both of the note's markers are projections of it. The count: the activations inject into
   0..n − 1, so there are at most len(a) of them (bounded linear logic's grade, Girard, Scedrov
   and Scott 1992, a term of the arguments). The domain: each activation's parameter is some a(j),
   so a's set, ∀ k ∈ 0..len(a) − 1 : a(k) ∈ S, a formula in Γ (ADR 0170), holds of it by
   instantiating the universal at the j the host chose.
3. The promise names a parameter of the declaration, so it sits on the declaration's parameter,
   not on the claim: `NumAct` is one set shared by four hosts and its λ cannot name their `a`.
   This is a dependent function type, f ∈ Π over a, written where a is in scope.
4. For two tables, EqualFunc's `over (a, b)`, the j-th call is on (a(j), b(j)) and n ≤ min(len(a),
   len(b)): each parameter an element of its own table, the bound the least length.
5. Activation k reads the buffer after k − 1 activations. By Theorem 1 on the activations (trip.go,
   Theorem 3's bounded increments), a cell the λ increments by at most Δ is at most z + (B − 1)·Δ
   when read and z + B·Δ after the call, B the bound of item 2. The B − 1 is what lets a count of a
   table of any length be incremented on JavaScript, its word 2⁵³ − 1 and a table's length at most
   that.

## Decision

1. A host declaration's callback parameter may be followed by `over a`, or `over (a, b)`, naming
   parameters of the same declaration that are tables: the host's j-th call is on a(j) (on
   (a(j), b(j))), j in a prefix of the domain. Read as the sig's clause `(over i k…)`, carried by
   the host body (`core.HostBody.Over`), and the target's `Prim.Over`. A name that is no parameter
   is refused.
2. The refinement layer, at the call, assumes of each claim parameter the bounds of every element
   claim in Γ on its table (`lendCall`).
3. The interval analysis meets each claim parameter's interval with its table's element interval,
   and bounds a lent region's activations by B, the least proven length of the tables: the region's
   buffer within B − 1 increments of the operand, b′ within B, the region analysed again under the
   bound.
4. Every `over` has its host's sentence in `gauntlet/stdlib/callbacks-hosts-evidence.txt`, checked
   both ways with the other markers: ECMA-262's kept from 2026-11-20, the JDK's against src.zip,
   Go's against `go doc`.
5. Declared on JavaScript's forEach, some, every and findIndex, the JVM's forEachOrdered, and Go's
   slices.EqualFunc.

## Why not

- **`calls 0..len(a)` and `elems(a)`, the note's two markers** (its decision 3, approved): two
  statements of one promise, which can be written to disagree (`calls 0..len(a)` with `elems(b)`);
  `elems(a)` belongs to the claim's domain, and the claim cannot name the declaration's a; and
  neither says the pairing that EqualFunc's two tables need. The count's lower end, n = len(a)
  exactly for forEach, which §3.7's middle strength would need, is not implied by either and not
  needed here.
- **The count as `calls K` with K a term**: a usage in 𝕌 whose ends are terms of the arguments is
  the general form, and `over` gives the one term any host here promises; a host that promises a
  count not tied to a table's traversal, none yet, would ask for it.
- **The bound B on reads, not B − 1**: sound, and it refuses the count's + 1 of a table of any
  length on JavaScript (the planted fault `PlantRegionTripsLoose`).
- **A clamp in the program**: each guard names a missing proof.

## Consequences

- The histogram through forEach, forEachOrdered and EqualFunc has no guard: `h[x] := h[x] + 1`
  under `t ∈ Array(Int) where ∀ k ∈ 0..len(t) - 1 : 0 <= t[k] && t[k] <= 15`, on every target that
  has the host.
- The counts' representation follows from B: a literal of eleven elements gives a Uint8Array.
- A host's table parameter fixes its element representation, so `t ∈ Array(0..15)` at forEach's
  `Array(Int)` is refused, and the program states the elements by a `where`: a host table
  polymorphic in its element set is not built ([not-built.md](not-built.md)).

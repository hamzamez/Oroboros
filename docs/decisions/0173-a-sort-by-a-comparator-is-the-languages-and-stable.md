# 0173 — A sort by a comparator is the language's, and stable

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "Agreed. Always mathematical and algebraic. If the algebra
points somewhere better, follow it", on [sort-research.md](../sort-research.md) §7, decisions 1–5;
decision 6, reading ECMA-262's sort, not needed under them). Replaces the plan's stage 4 program,
"a comparator's law through a host's sort". **Built**: item 1 ([sortby](../../gauntlet/results/sortby-2026-11-25.md));
items 2–4 are the steps after it.

## Context

The plan's item 4 began with congruence closure and a host's sort under its comparator's law, for
one answer on every target. The research measured otherwise: the law is decided by what is built,
congruence closure has no program, and one answer is a property of the sort, not of the law.

## The derivation

1. A comparator c : X × X → ℤ, read through its sign, is a total preorder exactly when it obeys
   the hosts' three laws, sgn c(x, y) = −sgn c(y, x), transitivity, and c(x, y) = 0 ⇒ sgn c(x, z)
   = sgn c(y, z) (Go's "strict weak ordering", the JDK's `Comparator.compare`). A total preorder is
   the pullback of a total order along its quotient (Roberts 1979, §3.1).
2. Under a total order a sort factors through the bag, sort = rep ∘ bag, so every correct sort
   gives one table. Under ties only a stable sort is a function of the list: Go's unstable
   `SortFunc` puts 34 of 40 keys elsewhere than its stable sort (sort-research §4).
3. A sort written in the language is one program on every target, so one function for **every**
   comparator. Measured with a total comparator on 10⁶ integers, a stable merge sort is the fastest
   stable comparator sort on Go, the JVM and JavaScript, 1.7–2.9× each host's (§5.2); the JVM has
   none for a `long[]` without boxing.
4. So the law is no longer the host's precondition for determinism: it is the premise of the
   sort's postcondition, "sorted".
5. A comparator whose sign is sgn(x − y) is ℤ's order, and the sort by it is each host's plain
   sort, faster still (§5.3): a realization chosen by proof (ADR 0088).

## Decision

1. **`lib/sort.oro`'s `sort.by(t, c)`**: t sorted by c, stably, a new table, t unchanged; a
   bottom-up merge sort, the comparator a λ expanded at each call by staging, on every target.
2. **The law is a separation of a set of functions** (ADR 0061's `set { x ∈ S : P }`): a library
   `Preorder(S)`, and `Order(S)` adding c(x, y) = 0 ⇒ x = y, the comparator's membership owed at
   the call and decided by β and the logic.
3. **The host's plain sort is `sort.by`'s realization** where c is proven ℤ's order or its reverse.
4. **The `ensure` in stages**: sorted first, by an invariant over a buffer written in a loop; then
   stable and a permutation, multisets, a research note of their own.
5. **Congruence closure deferred**: its trigger a law needing x = y ⇒ f(x) = f(y) for an f that is
   no table, built then as Ackermann's reduction over every uninterpreted application, not
   Nelson–Oppen.

## Why not

- **The host's comparator sort with the law on its claim** (the plan's): the JVM boxes every
  element (2.6–2.9× the merge sort), Go's stable sort is 2.0× and JavaScript's 1.7–2.0×; an
  unstable host needs c's zero to be equality for one answer; a comparator that is no order is the
  host's behaviour (the JDK's optional exception); and the law guards the host while promising the
  program nothing.
- **Both, the host's beside the language's**: no program asks for a host's own answer.
- **A marker per law** (`preorder`, `order` after a claim's arrow): cases of a predicate the logic
  states, where separation states any.
- **Congruence closure and Nelson–Oppen now**: a key comparator obeys the laws over its atoms
  whatever the key, and table reads have Ackermann's congruence already; no program needs more.
- **Writing the merge as the textbook does**, `min(n, lo + 2w)` and a third counter k: `lo + 2w`
  and `k` reach 2n, past the word for a table past 2⁶² (2⁵² on JavaScript), the hand-written
  sort's overflow; the bounds are computed so that none passes n (sortby-2026-11-25).

## Consequences

- `freq`'s own merge sort is `sort.by` (its output byte-identical, its run time the same), and its
  comparator's guard, a clamp, is gone.
- Two rules of the decision built with it: a guard's other side unfolded to its atoms in `relate`,
  and a difference compared with 0 as its terms compared, ℤ an ordered group, in the reducer.
- The comparator's law, the plain-sort realization and the `ensure` are the next three steps.

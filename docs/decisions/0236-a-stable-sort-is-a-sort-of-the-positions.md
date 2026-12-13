# 0236 — A stable sort is a sort of the positions

Date: 2026-12-13
Status: Accepted (hamza, 2026-12-13: "let the algebra pick what is next … recreate a famous program or a famous algorithm", "carry on, follow the algebra where it leads"). Completes
[ADR 0231](0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md) and [ADR 0233](0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md), and ADR 0056's obligation before a jump.

## Context

`sort.by` promises its result in order and its table's own elements, and said nothing of ties, which it keeps as they stood. Two cards a comparison calls beside each other are told apart by where they were, and a
table of integers does not say where its elements were.

## What it is

**The positions do.** Let c be a total preorder on t's elements, and compare positions by i ⊑ j ⇔ c(t(i), t(j)) < 0 ∨ (c(t(i), t(j)) = 0 ∧ i ≤ j), c's order and then their own. It is a total order, the lexicographic
product of a pullback of c and of ≤, with no ties at all. A sort by it has one answer, and that answer is the stable sort by c. So stability is no new promise: it is `by`'s, of another table.

**A run of a radix sort is that product, computed.** Cards in order by a key k, dropped into pockets by d and picked up, are in order by (d, k). So runs by the digits from the last to the first order the cards by
the first, then the next, and that is the order of the numbers (positional notation).

## Decision

1. **`sort.places(t, c)`** gives the positions of t in c's order, ties as they stood, and promises it. It is `by` at the positions, proven from `by`'s promises.
2. **The program is Hollerith's card sorter**, `examples/logic/cards.oro`. One run is proven once, for any pocket and any key; a deck's sort is three calls of it, proven sorted, and the same cards.
3. **An `assert` stands before a jump**, the statement before it. A claim is a statement (ADR 0203); it was refused there as long as it was a mark around the rest of its block.
4. **A claimed binder's computed end is known to the intervals**, as a constant one is: after `at ∈ 0..n - 1 = m`, at is below n, so `at + 1` fits the word.

## Why not

- **Stability in `by`'s own `ensure`**, over values. A table of integers holds no two things that are equal and different, so the sentence would be of counts in prefixes, and no caller could use it.
- **Positions returned by every sort.** They cost a table the size of the sorted one, and a caller with no ties has no use for them.
- **What an `assert` proves, told to the intervals of the value itself.** Built and taken out the same hour: a fact of a value has no beginning, so the assertion was known before its own proof. **`assert i == 5` passed, and any
  other comparison.** A test that asserts something false found it. A fact that begins somewhere belongs to a name that begins there, which is what item 4's binder makes, and an arm's renaming.

## Consequences

- A table made by a rule is the rule at every index, whatever operations it has: `h = alloc(array { a[i] % 10 : … })` gives h[i] = a[i] % 10. It was so of sums alone.
- A rule with a choice in it, `if a[i] > 5 { 1 } else { 0 }`, is not known so yet.

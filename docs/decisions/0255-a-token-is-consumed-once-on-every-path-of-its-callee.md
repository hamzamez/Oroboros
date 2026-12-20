# 0255 — A token is consumed once on every path of its callee

Date: 2026-12-20
Status: Accepted (hamza, 2026-12-16, on [ADR 0242](0242-a-loops-numerals-go-round-with-it-on-the-llvm-layer.md), whose items 1, 2 and 4 waited for a program that measures a need; 2026-12-19: "go ahead with the plan, follow the algebra").
Replaces item 2 of [ADR 0125](0125-a-dead-region-crosses-a-call-as-the-callees-token.md). Built with [tokenpath-2026-12-20](../../gauntlet/results/tokenpath-2026-12-20.md).

## Context

A dead region crosses a call as a token its callee takes for its result (ADR 0125), and goes round a loop so that a round's dead regions serve the next one's requests (ADR 0100). A callee had a token variant only where *one allocation's table is
what every return yields*. A product chooses its algorithm, Karatsuba's or the rows with either operand outside, and makes its result on each way by an allocation of that way: it had none. So `s = s + a * b`, in Catalan's numbers and in any sum
of products, freed its product and asked for the next at every step, 1,159,634 requests for C(1500), and was 1.12 times Go by hand, which keeps one scratch number.

## Decision

1. **The token variant f~tok consumes its token once on every path that returns**: each path makes its result's table by an allocation outside any loop, and that allocation takes the token by fit. An instance with a path that makes none so,
   a result made in a loop or an argument answered, has no variant.
2. **W12 checks the variant by path, from its text**: the uses on the two ways of a branch, and on an `if`'s arms, are equal in number, and one in all; none stands in a loop; each is a reuse by fit or a discard with the token's own count. A
   way into ∅ returns nothing and owes nothing.

It is the rule a loop's token obeys already (ADR 0100, heapone), the token a linear resource and the paths a sum of which each summand consumes it, so one statement serves the loop and the callee. That the taker stores the *result* is the pass's
choice and no premise of soundness, which is only that the region is dead, is taken once, and fits.

## Why not

- **ADR 0242's colouring with capacities**, K spare regions and every operation writing into a destination. On this loop it is this rule: two regions die in a round and two are asked for, K = 2 tokens, and 3,022 requests are left of 1,159,634.
  What it adds, a region's capacity beside its length, serves a numeral that shrinks and grows again; it waits for a program that does.
- **The token given back on a path that makes no result**, so that every instance has a variant. Built first, and no instance there is has such a path, so nothing ran it: it waits for one that does.
- **A free list in the allocator**, which the emulation that measured this was: ADR 0125's "Why not" stands, hidden state no check can see. The emulation and the rule measured the same, 117 and 118 ms.
- **A multiply-accumulate of two numerals**, s + a·b in one kernel with no product at all. Measured before and not next (assessment-2026-12-19): the rows would add into s at each of its lengths.

## Consequences

- `mul`, `sqr` and `div` have token variants on every target K(ℕ\*) serves; a remainder by a word, made in a loop, has none.
- A round's requests take its tokens in the order they are written, so a later request may go without where an earlier one takes the region it took before: the digits of π hand theirs to the quotient and the product, and are as fast.

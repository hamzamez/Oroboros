# 0230. A spec is a symbol with its equation, and a lemma a definition never run; builds 0145 L3 and L4

Date: 2026-12-12
Status: Accepted; amended by [ADR 0320](0320-a-function-of-the-logic-says-the-set-of-its-values.md): its values may be said to lie in a set (the plan of 2026-12-12, its item 3; the notation ADR 0062's and 0145's)

## Context

ADR 0145 decided that a `spec` and a `lemma` may be recursive, each checked to terminate, and that a lemma's proof is its steps, with no axioms. Neither was built, so
a fact that needs induction was a loop's invariant or was not had: that a table's elements in 0..100 sum to at most 100·n, that a loop of products and
sums is the polynomial its powers mean, that a sort's law holds (the plan's item 4).

```oro
spec sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

lemma bounded(t ∈ Array(0..100), n ∈ Nat) where n <= len(t) ensure sum(t, n) <= 100 * n {
    if n > 0 { assert bounded(t, n - 1) }
}
```

## Decision

1. **A spec is a function symbol of the logic with its defining equation.** In a claim f(ā) is one value for each ā, by congruence, as a host's pure function is, a
   table among the arguments naming a function of the rest. Its equation f(ā) = e[ā] is a hypothesis of the applications a decision meets and of those e makes,
   two deep along a chain (limited functions, Amin, Leino and Rompf 2014). Following a chain as long as an argument is a lemma's work.
2. **A lemma is a definition that is never run.** Proven once, at unknowns of its parameters' sets, by what proves any definition's claim (ADR 0072). `assert L(ā)` is the
   rule of a call (ADR 0028): its sets and premise are owed at ā and its conclusion is a fact after. Every lemma of a program is proven, used or not.
   **Its proof ends and does nothing**: each loop in it, a called function's included, is proven to end, and it calls nothing with an effect. What is known after a loop or a
   call is so where they ended, and a lemma is never run. (Added the same day: a lemma with an endless loop proved `n < 0` of every n,
   [unrun](../../gauntlet/results/unrun-2026-12-12.md).)
3. **A proof is steps, and a choice of steps at its end.** A step is `assert φ` or a lemma used. What an arm of a choice shows is known in that arm, so the conclusion is
   owed **at the end of each arm**, a proof by cases, and a choice before the end is refused.
4. **One order makes both sound.** A spec's application of itself, and a lemma's use of itself, is at a smaller argument: below its parameter, for the first integer
   parameter whose set has a least element and whose argument there is another term at every mention. Owed as a claim, on the way the mention is reached. A
   descending chain of integers above a least one ends (ℕ is well-founded), so a spec's equation defines one function, which makes it a conservative
   extension and no axiom, and a lemma is an induction. Two that rest on each other are refused.
5. **The logic computes in ℤ[v̄].** An induction over products needs the ring's identities, so a product of sums is the sum of its monomials, each with its factors in one
   order, as an equation beside the product; 0·x = 0 and 1·x = x; two products are compared by the factor they share; and, where a program has specs, an
   equation known of a factor is multiplied by the rest of its product, 48 times at most. With these, linear arithmetic decides every polynomial
   identity, and proves Horner's rule against the powers.

## Why not

- **Size-change termination over the calls**, which ADR 0145 named: it decides lexicographic and permuted descents, which no program here has, and needs a graph
  for each mention where this needs one inequality. One parameter falling is its simplest case; the rest when a spec asks.
- **Unfolding until it stops**: it does not, where the argument is a variable.
- **The equation as an axiom of the target's**, as a host's `ensure` is: a wrong one would be believed. Here it is owed.
- **Facts of an arm kept after the choice**, φ ⇒ ψ: one more shape for the prover to split on at every claim after, for a proof that can put its claim in the arm.
- **A decision of ℤ[v̄]'s ideals** (Gröbner bases): complete for equations, exponential, and no program here needs more than one equation multiplied.

## Consequences

- A loop's invariant may say how much of a spec is done, and its exit that all of it is: the program's function and its meaning are two texts, one run.
- **Refused, each saying why**: a spec run, a lemma as a value or an entry point, a spec with a premise, a spec of another sort than ℤ (not built), one said to lie in a
  smaller set (a lemma's to prove).
- **Built since** (2026-12-29, [truthspec](../../gauntlet/results/truthspec-2026-12-29.md)): a spec of truth values, its equation that of its characteristic function.
- **Not built**: a spec of texts or of a given set's elements; mutual recursion; a spec's equation where it is applied under a
  quantifier to its variable.
- **Surface**: no new notation; what ADR 0062 wrote is accepted.

# What a definition promises, where a claim applies it: 2026-12-22

`far` counts the digits in which two numbers differ, by the host's popcount, and `ensure`s that it is their distance. A program that sorts by `far` is told of its order in terms of `far`. In a claim `far(p, t[q])` was unfolded to its body, OnesCount64(p ⊕ t[q]), and the `ensure` stayed behind with the name, so `near` proved by a lemma of its own what `far` says of itself ([nearbits](nearbits-2026-12-22.md)).

**The rule** (`eval/logic.go`, promised). F(x̄) in a claim is a symbol with a law, F(x̄) = its body and ψ(x̄, F(x̄)), at arguments of F's sets and its `where`. It is the law a host's function has already, and a theorem and no axiom, because it is taken only of a definition whose claim is proven once, for every argument.

**Where.** Of a definition of integers whose body applies something opaque, a host's function. Where the body is arithmetic, unfolding says all there is, and it is unfolded as before.

Not taken: the promise of a definition whose claim is each call's, which under `-checked` is one not proven. Believed, `few(x, 3) <= 3` followed from an `ensure r <= k` that nothing had shown.

**What it did to a slow refusal.** A claim about the distances of a table sorted by `far`, false, was refused in 122 seconds with the body unfolded and in 3.8 with the promise: the two facts it needs were each a search away, and are now each said of the symbol the order is of.

## Witnesses

`TestADefinitionInAClaimKeepsItsPromise`: four claims that follow and three that do not. `PlantDefinitionLawUnsaid`, `PlantOpenDefinitionLaw`.

## Paid and bought

| | |
|---|---|
| bought | `near` without its lemma, 7 lines; a function's header is enough to reason about it, in a claim as at a call |
| compile time | thirteen programs within 5% either way; a refusal that searched for 122 s takes 3.8 s |
| run time, code size | none: a claim prints nothing |
| emitted text, proofs | none changed of the corpus but the new sources' own |
| refusals | none |
| compiler | 75 lines |
| language | no word new |

Not built: a definition of tables, whose law would be of a table's symbol; it is unfolded and its promise left, as before.

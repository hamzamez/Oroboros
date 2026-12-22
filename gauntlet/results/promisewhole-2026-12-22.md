# A promise on its body's own word: 2026-12-22

A false claim, proven. On this branch since 9c416bae, of today, and never in main:

```oro
use go/math/bits
fn g(n ∈ 0..9) (r ∈ Int) ensure r == 5 { c = bits.OnesCount64(n); assert c == 5
 c }
export fn f(k ∈ 0..3) (Int) { assert g(k) == 5
 k }
```

No count of a number under 10 is 5, and this compiled.

## The cause

A definition is decided once, at unknowns of its header's sets. What its body claims, an `assert` or a loop's invariant, is not decided there: it is owed at each call, where the body is inlined, and the definition's `ensure` is proven from it. That is sound of a call. But since [defpromise](defpromise-2026-12-22.md) a claim that applies a definition may take its `ensure`, and **a claim makes no call**: `assert g(k) == 5` runs no g, so nobody owed `c == 5`.

Two senses of proven were one word. `claim` says that the `ensure` follows from the body with its claims; `proveWhole` says that the claims follow too, and it was there already, for definitions that take functions.

**The rule: a claim takes a definition's promise only where the body's own claims are proven with it**, and of every definition it calls. Where they are not, the definition is unfolded in the claim, as before defpromise. `PlantPromiseOnItsBodysWord`.

The other readers of a definition's proof were read, each: a call's inlining owes the body's claims, an export owes its own, and a lemma's steps are its proof and are decided with it.

## Found by

A false variant of [the reversal](reversal-2026-12-22.md), accepted with the definition called by no one. That was right, and asking who else would believe it was not.

## Witnesses

`TestADefinitionInAClaimKeepsItsPromise`: the body's claim proven, not proven, and not proven one definition further; and the fault, which accepts the false one.

## Paid and bought

| | |
|---|---|
| bought | a false claim refused, before it reached main |
| emitted text, proof counts | none changed |
| refusals changed | a claim resting on a promise whose body is not proven whole is refused; none in the corpus |
| compile time | the body proven once more where a claim applies its definition, stored as any theorem is |
| compiler | about 20 lines of `eval/logic.go` |
| language | none |

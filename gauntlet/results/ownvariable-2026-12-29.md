# A parameter named as a quantifier's variable is

2026-12-29. A wrong proof, found by reading, while functions of the logic that are true or false were being built.

```oro
fn f(x1 ∈ Nat) (Int) { if x1 == 0 { 0 } else if (∀ k ∈ 0..3 : k < x1) { 1 } else { f(x1 - 1) } }
export fn g() (Int) { assert f(4) == 0; 1 }
```

f(4) is 1, and `f(4) == 0` was proven; `f(4) == 1` was refused as false. With the parameter named `n` both were right.

**The cause.** The compiler names a quantifier's variable x1, x2 … as it meets them. The equation of a function that calls itself keeps its parameters by the names the program gave them, so `∀ k ∈ 0..3 : k < x1` became ∀ x1 ∈ 0..3 : x1 < x1: a free variable captured by a binder. The same held of what a host's function says of itself in its `ensure`. What a definition is given anywhere else is a value and no name, and could not be captured.

**The rule.** The two are of two alphabets: a parameter's name in an equation or a host's law ends in `~0`, which no quantifier's does, and a message shows it without (`ownVariable`, eval/lemma.go). No parameter of the library, the corpus or a target is named so, so no proof of theirs rested on it.

## Paid and bought

| | |
|---|---|
| compiler | 12 lines |
| language, emitted text, counts | none changed |
| refused now | a false claim of such a function |
| compile time | none: a name is two bytes longer |
| witness | `TestAParameterNamedAsAQuantifiersVariable`, the fault planted for a function and for a host's law |

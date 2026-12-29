# A function of the logic may be a truth

2026-12-29. What ADR 0230 left: a function that calls itself answers `(Bool)`.

```oro
fn sorted(t ∈ Array(Int), n ∈ Nat) (Bool) { if n <= 1 { true } else { sorted(t, n - 1) && t[n - 2] <= t[n - 1] } }
```

**What it is.** A predicate is its characteristic function χ, 1 where it holds and 0 where not, so its equation is one of numbers and the prover needs nothing new; a claim `sorted(t, n)` is χ = 1. A program may not count with it: `sorted(t, n) + 1` and `sorted(t, n) < 2` are refused, by name.

**What had to be true for it to be sound.** An equation is admitted where every use inside it is at a smaller argument. In a truth the uses stand in conditions, so conditions are read left to right, ψ of `φ && ψ` where φ holds, and under a quantifier at each of its values.

**Its first user** is `next/keyed`, whose `sound` said `{ 1 } else { 0 }` and `== 1` in thirteen places, and says now what it means. `examples/graph/hills.oro` is emitted byte for byte as before; its proof took 26 s where it took 42 (one run each, beside a check: a hint, not a measurement).

## Paid and bought

| | |
|---|---|
| language | `(Bool)` in the header of a function that calls itself |
| compiler | about 90 lines |
| library | 13 `== 1` fewer |
| emitted text | none changed |
| witness | `TestAFunctionOfTheLogicIsATruth`, three faults |
| not built | one whose values are texts, or elements of a set it is given; mutual recursion |

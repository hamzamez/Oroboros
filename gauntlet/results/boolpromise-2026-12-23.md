# What a call promises of a truth value, and Go's panic (2026-12-23)

Two faults met writing `reflect`'s programs ([golib3-refl](golib3-refl-2026-12-23.md)).

**A right program refused.** `if Value.Kind(v) == 2 && Value.CanInterface(v) { Value.Interface(v) }` was refused, and with the two tests the other way round it was accepted. `c && d` is `if c { d } else { false }`, so d's call
stands in an arm, and what it promises holds there: from d the claim follows, (c ∧ d ∧ Q_d) ∨ (¬c ∧ false). An arm's promises are looked for by the variables the question is of (`stated`, since golib-encoding-2026-12-22), and a truth
value is no variable but a proposition. The proposition now names the regions its calls are made in, and those are asked. `||` of the two is refused as it must be, and `&& !` of it.

**Go that did not compile.** `go.panic` was declared as answering `Any`, so an arm that ends in it gave the join a value, `v3 = "none"`. It answers nothing: its result is ∅ (ADR 0090), and the arm has none.

**Not done**: a generic host function with a buffer it is lent is refused, in words that are not its cause ([not-built](../../docs/decisions/not-built.md)); no name of Go's needs it.

| paid and bought | |
|---|---|
| compile time | the three heaviest proofs 2.3, 1.1, 2.2 s before and 2.8, 0.7, 2.1 after, on a busy machine: noise |
| emitted text, refusals | none changed in `examples`, `conformance` and `differential` on Go |
| compiler lines | 20 |

Witnesses: `TestWhatASecondOperandSaidIsKnown` (`PlantTruthPromiseUnseen`), `TestAPanicIsAnArmOfAnything`.

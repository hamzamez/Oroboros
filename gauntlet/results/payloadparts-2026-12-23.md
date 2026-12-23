# A constructor carries a pair, a record or a table, 2026-12-23

Half of the plan's second item, what a message holds ([ADR 0270](../../docs/decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md)).

```oro
set Request = 'get(record { key ∈ String, from ∈ Int }) ∪ 'data(Array(0..255)) ∪ 'stop
```

was refused: *a payload of several parts is not built*, and of the table, *a constructor has no contract to decide it*.

## The algebra

A variant is a polynomial functor, and a payload written as a set of its own is the variant's parameter, applied
([ADR 0247](../../docs/decisions/0247-a-payloads-set-is-the-variants-parameter.md)): `'call(0..5)` is `'call(P)` at P = 0..5. **Nothing in that says the set is a
range.** `Option((Int, Int))` and `Option(Array(Int))` were already built, on every target. So the reader's rule was widened and the
evaluator given nothing new: a product, a record, a table, a map, `()` and another variant's instance are each a parameter, applied.

A set that mentions itself in such a payload is refused still, directly or through another: a value of it would have no size known while compiling. An address
is the way through, and is the item's other half.

Witness: `gauntlet/differential/cases/payload-parts.oro` on the four targets, and `TestAPayloadOfSeveralPartsIsTheVariantsParameter`, 18 programs, a false one beside each true one; `core.PlantPayloadPartsRefused` its fault.

## Paid and bought

| | |
|---|---|
| emitted text | none changed |
| refusals | two lifted |
| compiler | about 40 lines of the reader, 30 of the evaluator |
| language | no word and no form new |

**Not built**: `'point(Int, Int)`, a constructor of two arguments, written without the pair's own parentheses; and a `pub` variant with such a payload.

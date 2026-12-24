# A plain value is `'some` of itself, and a host's text is compared with ours

The browser's review, its items on `null` and on `==`, as hamza decided them on 2026-12-24 ([ADR 0282](../../docs/decisions/0282-a-plain-value-given-where-an-option-is-taken-is-some-of-it.md), [ADR 0283](../../docs/decisions/0283-two-values-are-compared-over-the-set-both-lie-in.md)).

```oro
Node.set_textContent(e, "hello")          // was the same, and set_textContent_null(e) beside it
Node.set_textContent(e, 'none)
Node.insertBefore(list, item, Node.firstChild(list))   // an answer that may be absent, passed straight on
if KeyboardEvent.key(e) == "Enter" { … }   // was js.text(KeyboardEvent.key(e)) == "Enter"
if document.readyState() == "loading" { … }
```

## What is built

- `eval/embed.go`: the injection T ↪ Option(T), at a definition's parameter and at a host's, whose loader makes a definition over its raw call.
- `emit.DiagonalOver`: the equality of two sets, over one both lie in. The evaluator asks it before it refuses, and the IR's `==` becomes its call.
- The browser's declarations: 400 `…_null` functions fewer, 233 `eq_…` fewer, the generator with them.

## Found

- **A wrong answer**: a pair chosen by an `if`, a loop or a cell, and a host's several answers, passed for an `Option(Int)`, the first number read as the tag. `if n > 90 { (n, 7) } else { (n - 1, 5) }` printed 5. A joined product is now of what its arms are of, and a host's answers are a product.
- `'some(())` was refused at `Option(())`: the unit's slot is a word, and the unit given was asked to be one.
- `h == h` of a host's text did not verify (W6). A text beside itself is true.
- Two of the host's sets with nothing in common, compared, reached the IR's verifier; refused in words.

## Paid and bought

| | |
|---|---|
| the page programs | 38 compiled; 37 byte for byte as they were but for two parentheses in one, one changed in one line of its source |
| the browser's declarations | 633 fewer |
| the language | one rule at an argument, one of `==`; no word |
| refusals | `==` of a `String` and a host's text no longer refused; two of the host's sets with nothing in common are |
| faults planted | `PlantPlainNoOption`, `PlantPlainInAnyOption`, `PlantJoinedPairOfNothing`, `PlantHostPairOfNothing`, `PlantAnyTwoCompared`, `PlantTwoHostSetsUnsaid`, `PlantSelfCompared`: each seen by its test |
| compile time | not measured |

## Left

- Windows' drafted functions have `…_null` too: the same fold, after the third stage's branch.
- `js.text(x) == "…"` in our own programs is right and longer than it need be.

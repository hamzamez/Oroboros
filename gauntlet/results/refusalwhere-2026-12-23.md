# A refusal names the function its line is in (2026-12-23)

The book's findings 354, 355 and 356, each a refusal that was right and said in the wrong words.

**What it is.** Staging inlines: a definition's mistake is met in the entry point that calls it. A line is an attribute of the term, carried through every rule, so it survives; the function's name was the entry's, the one
the evaluator was compiling. The name is a function of the line: the last definition of the root module that begins at or before it (`core.Resolved.Within`). Nothing new is carried.

| finding | was | is |
|---|---|---|
| 354, `'rect(w, h, d)` of a pair, in `area` | `main, line 4` (the `case`) | `area, line 7` (the arm) |
| 355, `shapes.Side` without `pub`, in a header or a binder | "no set: not one of the language's" | `line 3: module shapes defines the set Side and does not make it pub` |
| 356, a header over no set | refused, and its result's claim after it | refused; what rests on it is not asked |

**Found on the way.** Another module's private *variant* was accepted: `n ∈ shapes.Colour` compiled where `shapes.f` private is refused (ADR 0078). It is refused with the rest. No program of the corpus named one.

**Two definitions on one line** are told apart by nothing, and the entry is named as before. A line of another module says its module, as before.

**What failed first**: a pattern's line was lost twice, in the tree (`casePattern` marked none) and in D (`armApart` rebuilt the pattern without it). `surfaceGen` asks for the first refusal alone, so finding 356's
witness is in `TestEveryRefusalOfAProgram`, which asks for all.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, proofs | not measured apart; the name is looked for where a program is refused, and a module's private sets are read where it has no `pub` one too |
| emitted text | none changed: every program of `examples`, `conformance` and `differential` on Go, byte for byte with its notes |
| refusals changed | 9 quoted in 8 chapters, each now naming the function written; a private variant is a new refusal |
| compiler lines | about 75 |
| rule made less general | none |

Witnesses: `TestARefusalNamesTheFunctionItsLineIsIn` (`PlantRefusalEntryNamed`, `PlantArmLineLost`), `TestAPrivateSetIsSaidPrivate` (`PlantPrivateSetUnsaid`), `TestEveryRefusalOfAProgram` (`PlantHeaderRefusedAsked`).

**Left**: a refused header says its definition and no line.

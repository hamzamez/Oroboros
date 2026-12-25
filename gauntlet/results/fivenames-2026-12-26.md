# `concat`, `insert`, `build`, `table` and `let` are the program's (2026-12-26)

[ADR 0296](../../docs/decisions/0296-four-operations-give-their-names-back.md). The language's own symbols for `++`, `m[k] := v`, `var b := array {…}` and `array { e : k ∈ … }` are `#concat`, `#insert`, `#build` and `#table`, which no program can write, and `let` is no symbol, since nothing wrote it.

One program defines the five and uses the five constructs beside them; it answers the same on Go, the browser and windows (`TestAProgramDefinesTheFiveNames`, where `++` written under the plain name is concat again in concat's own body, and refused: `PlantOperatorBare`).

**Messages.** An operator is named as it is written, *in argument 2 of `++`*, not *of concat* (the book's finding 51; chapters 10 and 23 show it). A definition named `map` is told that `map(cap)` makes an empty map, that a function of each entry is a table's rule, and that a fold's step is `mapping`.

**A target's file** states `` realize `++` = go.`concat` ``, as every other operator's; a map's insertion keeps the word, `realize insert = …`.

**Paid and bought.** Compiler: 45 lines, 5 names out of Σ_L and 4 in. Emitted text, proofs, compile time: owed at the next full check, which must show no difference beyond the messages. Refusals: a program that defined one of the five was refused, and is not. Language: five names given back and no word added.

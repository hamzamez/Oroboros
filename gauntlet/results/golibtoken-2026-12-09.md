# encoding/json's Token: a Dyck word's lexer, its kinds taken apart by go.as, 2026-12-09

**What it was.** json.oro set `Decoder.Token` aside: "a Token is `any` …, an interface value the program cannot take apart".
That stopped being true with golibmodel-2026-12-09's `go.as(I, T ⊆ I)`, the retraction of an inclusion, so the step is the
declaration and a program.

**The algebra** (json.oro's header).
- **Token is the lexer of a Dyck word.** A JSON text is a word of a Dyck language over the delimiters { } and [ ], with its
  scalars between. So the Delims a Decoder's Tokens give are well-bracketed: as many open as close, the depth never below 0,
  and 0 at the end. io.EOF ends the stream.
- **A Token is Go's `any` by another name** (`json.Token`), so it is the top of the host's interface order, as `go.Value` is:
  `axiom Any ⊆ json.Token`, the empty interface's edge. Each kind is taken apart by `go.as(json.Token, K)`.

## Measured: the program's law, Go the oracle

`gauntlet/stdlib/acceptance/json-mime.oro` gains the section `tokens`, over `{"a": [1, 2, {"b": true}], "c": "x", "d": null}`.
`jsonMimeReference` gains the same in Go, by a type switch.

| law | printed |
|---|---|
| opens, closes, the lowest depth, the final depth, the strings, the other scalars (numbers, bools, null) | 3 3 0 0 5 4 |

## What failed first

- **The result's set.** Declared `go.Value`, Token was refused by the host check, since Go types it `json.Token`. It is now a
  set of its own, with the empty interface's axiom.
- **The axiom's place.** Written inside the json module, `Any` named a set of that module, and `go.as(json.Token, json.Delim)`
  was refused (no `Delim ⊆ Token`). The axiom is now at the file's root, as go.oro's is.
- **The language's F64 and Bool as static arguments.** `go.as(json.Token, F64)` was refused, "`F64` is not bound": the language's
  sets are not names a program passes to a function from sets. The Go target has no `float64` or `bool` set of its own, and a
  `bool` set in module `go` would be refused as the language's own word (ADR 0159).
  - Read since: this is **step 1's, not step 2's**. typevalues.md §1 makes the target's declared types static values, and
    `f64` and `bool` are among them on Go (`tg.Types`: `float64`, `bool`, each in `json.Token`). The evaluator would make
    `set{f64}` of the core word.
  - The gap is the term's spelling. J reads `F64` as the core word `f64` where a set is written (`setName`), but in a term the
    name stays `F64`. Core's resolver then refuses it as one of the target's own names hidden from programs (ADR 0161's
    `hidden`), before the evaluator sees it.
  - The fix is one point of name resolution, not the reader: mapping `Int` in the reader would break the logic's `Int` branch,
    while `round(F64, e)` already reads both spellings. It is owed with its spec line (typevalues.md §2, one namespace) and a
    witness, as the next step.
  - The program counts numbers, bools and null together.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program only; no corpus program changed |
| compiler, language lines | none |
| declarations | json: `Token`, `Decoder.Token`, `Any ⊆ Token` |
| coverage | 1,732 → 1,734 of 2,285 (encoding/json 27 → 29) |
| rule made less general | none |

## Not built

- The language's F64 and Bool in a term as the static sets they are (step 1's, owed above; ranges are static sets already, ADR 0213).
- Number.Float64, RawMessage, the error types whose fields are reflect.Type, the v2 options.

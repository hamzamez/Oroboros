# golib-json: encoding/json's byte-level half, mime, and the survey's one duplicate

2026-11-28. The Go library's fifteenth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `encoding/json` | 65 | 22 | JSON's texts a context-free language L, insignificant whitespace a congruence on it: Valid is χ_L, Compact the projection onto the class's least representative (idempotent, Compact ∘ Indent = Compact), Indent a section of it, HTMLEscape a homomorphism that stays in the class; a Number's parses are sums |
| `mime` | 13 | 10 | the type table a relation between extensions and media types; RFC 2047's encoded word an injective encoding, Decode its left inverse |

Not declared:
- **json's value half**: Marshal, Unmarshal, Encode and Decode are reflection (cause D); Token is
  an `any`.
- **json's v2 options**, whose type is internal.
- **mime's FormatMediaType and ParseMediaType**: a host map keyed by strings (§4.5).

## The survey's one duplicate

`json.RawMessage` is an alias of `jsontext.Value`. Its methods on the value and on the pointer both
landed in one module, `go/encoding/json/RawMessage`, which then declared MarshalJSON twice and did
not load, so json could not be checked at all. The survey now writes a method once per module, and
the first stands for both, as Go's method set of the pointer holds the value's. It counts the merge
in its report, "1 an alias's receiver merged".
- **The identity of `TestEveryDeclarableNameIsEmitted`** now subtracts it: 4,331 declarable − 20
  voids − 1 merged + 460 constructors + 509 constants = 5,279.
- **The published 5,280 is now 5,279.**

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `encoding/json.oro` 80, `mime.oro` 60 |
| programs | `acceptance/json-mime.oro`; its reference in `golib_test.go` |
| check lines | `survey.go` +10 (the merge and its count), `tooling_test.go`'s identity |
| emitted text changed | none |
| rules made less general | none |
| coverage | 53 packages, 1,718 names, 1,409 declared, 82.0% |
| owed | json's value half (reflection); the media-type parameters (a host map) |

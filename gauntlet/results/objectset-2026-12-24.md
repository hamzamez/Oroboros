# A header's set is asked of a host's object

2026-12-24. A wrong answer, found by the worker who writes programs of the browser's network, and mended ahead of the plan.

```oro
use browser/Blob
fn show(t ∈ Array(0..255)) () { console.log(decimal(len(t))) }
export fn main() { show(Blob.new()) }      // printed: undefined
```

## The rule

A header's set is a claim, t ∈ S, and a claim is asked where it is made. A host's own parameter asked it, by the relation the IR's verifier flows a value by (W5, `Target.Agrees`: a set, one above it, or `go.Value`, which is every one). A definition's header, an answer's set, a
payload's and an ascription's asked less: that the value is no number, text or truth value where the set is none. So an object passed for a table, a map, an `Option`, or another object. It is one question now, `ofKind`, by recursion on the set, and at its leaves the
relation is the verifier's own. What a table or a map *holds* is known once it is typed, so that half is asked of the IR (`ir/sorts.go`, `objectsApart`), beside the kinds of numbers and texts that were already asked there.

| given | at | |
|---|---|---|
| a `strings.Reader` | `Array(0..255)`, `bytes.Reader`, `Option(bytes.Reader)`, `Map(String, Int)` | refused |
| a table of them | `Array(bytes.Reader)` | refused |
| `strings.Fields(s)`, Go's texts | `Array(String)` | refused: a Go text may hold bytes that are no text (ADR 0030) |
| `strings.Repeat(s, 2)` | `s ∈ String` | refused, and said how: `go.text(…)` |
| a `strings.Reader` | itself, `io.Reader`, `go.Value` | taken |
| a table of them | `Array(io.Reader)` | taken |

Witness: `TestAHeadersSetIsAskedOfAnObject`, 13 cases; its fault, `ir.PlantHeaderTakesAnyObject`, takes the false ones again. No program of the corpus on Go or in the browser is refused by it, nor TinyRetroPad, nor ownkit; one test was, whose definition said `String` of a Go text.

## Found beside it

- **Four programs refused for a night**: the zero of `func(string) ([]fs.DirEntry, error)` was taken for the zero of a family's own T, a mend of [browserfaults](browserfaults-2026-12-24.md). Never in main; the emission step of the merge's check says it, "now REFUSED". The case is in `TestAFamilysZeroIsOfItsSet`.
- **Five modules of the browser were shut whole**, `Cache`, `CacheStorage`, `CookieStore`, `PushSubscriptionJSON`, `AudioBufferSourceOptions`: an operation named `keys`, `set` or `loop` which answers an `Option` or a promise is encoded by a definition the loader makes, and that was read as the program
  redefining a word of the language. A host's operation is reached by its module, so the name is the host's there; inside the module the bare word is still the language's (`TestAHostsOperationNamedAsAWord`).
- **The browser's checker compared no constructor of an `EventTarget`** with its line, taking each for `EventTarget.new`; it does now, and all agree.
- In the draft: `browser.bytes` takes an `ArrayBuffer` too, and what is given to a promise's `then` is `ordered`, being run in the order it was given.

## Paid and bought

| | |
|---|---|
| compiler | about 45 lines, two planted faults |
| refusals | false claims only |
| emitted text | none changed |
| compile time | one walk of a set at each call of a definition, unmeasured: owed with the next `-timing` |
| language | none: a claim of the specification that was asked of no one |

# 0281 — JavaScript's string is JavaScript's: `js.DOMString`, and `js.text` the way into ours

Date: 2026-12-24
Status: Accepted, built ([jsstring](../../gauntlet/results/jsstring-2026-12-24.md)). It is [ADR 0030](0030-a-hosts-string-is-the-hosts.md) on the browser, asked by the book session's review of the target (1.4), which hamza put in the plan.

## Context

A `String` is a word over the Unicode scalars, Σ\*. A string of JavaScript's is a word over the 16-bit units, U\* (ECMA-262 §6.1.4). UTF-16 is an injection Σ\* → U\*, and what it misses is every word with half of a surrogate pair on its own. The target said the two were one set, so a program could hold a `String` that is none:
`String.slice("😀", 0, 1)`, a character typed half, a `\ud83d` in a JSON text. Of two such, `==` was false and their `utf8_encode` equal, and `utf8_decode(utf8_encode(s)) == s` was false. Go's target has not had this since ADR 0030.

## Decision

1. **`js.DOMString` is U\***, a set of the host's, with `String ⊆ js.DOMString`: what is given to the host needs no word, and costs none.
2. **`js.text(s)` is the one way back**, total: each half on its own becomes U+FFFD, `s.toWellFormed()`, and a text is itself. `js.valid(s)` says whether it was one, `s.isWellFormed()`.
3. **A declaration says which it is by its standard**: WebIDL's `DOMString` and `CSSOMString`, and what ECMAScript's functions of a string answer, are `js.DOMString`; a `USVString` answered is a `String`, being converted by the standard itself, and so are `JSON.stringify`'s text and a number's digits. What is taken is always `js.DOMString`.
4. **Two of the host's strings compare by `==`**, unit by unit, their set's diagonal (ADR 0186). A `String` and one of them do not, as on Go: one says `js.text(k) == "Enter"`.

## Why not

- **Leave them one set, and be careful**: the declarations' comments said "cut only at what indexOf found". No care of the program's reaches what a page, a file or JSON holds.
- **Make every answer a text at the call**, `e.key.toWellFormed()` inside the declaration: it changes what the host answered without a word, a page that copies a text would not give back what it read, and it is paid where nothing asks.
- **The name `js.string`**: `string` is a word the target files keep for the language's own realization. `DOMString` is WebIDL's name for exactly this set.
- **`==` between a `String` and a `js.DOMString`**, since the one is among the other: it is as true here as on Go, where it is refused. Whether both should have it is hamza's (set aside).

## Consequences

- The page programs say where a text enters them: 25 of 38 changed, 60 calls of `js.text`.
- On a text in one-byte units the conversion is a test, about 8 ns whatever its length; of 1,000 units of two bytes, 0.2 to 0.3 µs.
- `toWellFormed` and `isWellFormed` are ECMAScript 2024's: Chrome 111, Firefox 119, Safari 16.4.

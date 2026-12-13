# go/version, text/template's escapers, net/textproto: three functions of a string and their laws, 2026-12-13

By golib's method. Nothing of the compiler, the language or the emitted text changes.

| | the algebra |
|---|---|
| `go/version` | Compare a total preorder: the tuple (major, minor, patch, kind, pre) in lexicographic order, everything that is no version one class below. So it is ℤ's order pulled back by a rank, and Lang is a retraction |
| `net/textproto` | CanonicalMIMEHeaderKey and TrimString retractions, f ∘ f = f |
| `text/template` | HTMLEscapeString and JSEscapeString homomorphisms of a free monoid, the bytes' and the scalars' |

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/textlaws.oro` against `textlawsReference`.

| law | printed |
|---|---|
| c(x, y) = −c(y, x) at 256 pairs; transitive at 4,096 triples; **the order of the rank #{z : z < x} at 256 pairs**; Lang a retraction below its argument at 16 | 256 4096 256 16 |
| the canonical key written in the language is the host's; idempotent; one on two spellings; a string that is no key itself | Content-Length true true true no key |
| HTMLEscapeString(x ++ y) is the images', is html.EscapeString's, and UnescapeString undoes it, at 36 pairs | 36 36 36 |
| JSEscapeString the same, undone by JavaScript's reading of it, written in the language | 36 36 |

## What the algebra says of the host

- **`HTMLEscapeString` loses a NUL.** It writes U+FFFD for it, where `html.EscapeString` keeps the byte, so the two are one function on the strings without one and it is injective there
  alone.
- **`JSEscapeString` is not injective.** A scalar that does not print is written `\u%04X`, at least four digits, and JavaScript reads exactly four: U+E0001 is written `\uE0001`, which is also
  the text of U+E000 followed by "1". The program compares the two and they are equal. Said at the declaration, so a program that escapes such text knows what comes back. It is Go's behaviour
  in 1.27, not this declaration's.

## Paid and bought

| | |
|---|---|
| declarations | 3 + 2 + 2 names, three packages |
| coverage | 2,103 of 2,945 → 2,110 of 3,041 in 88 packages, 69.4%: the share falls, since two of the three are mostly a connection's and reflection's |

## Not built

- `sort.by` over versions: the comparator is the host's, so its law is a promise of the host and not a theorem; a declaration could state it as one, `ensure`, when a program sorts by it.
- `TrimBytes`, a window of its argument (`ensure r ↦ _`).

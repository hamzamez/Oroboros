# Whether bytes are a text is asked eight at a time while they are ASCII, 2026-12-31

`text.lower(text.trimmed(s))` took 1.75 times C by hand on Windows ([library-byhand](library-byhand-2026-12-31.md)), the worst of the library there.

## What it was

The steps apart, 10,000 lines of 40 characters, 400 times, in ms:

| | the library | C by hand |
|---|---|---|
| reading each line | 12 | 13 |
| `trimmed` | 173 | 65 |
| `lower` | 116 | 112 |
| `trimmed`, with the check of its bytes made to say yes | 90 | |

A part of a text is cut from its bytes, and whether they are a text is asked (`utf8_valid`), byte after byte. It was half of `trimmed`.

## The rule

The question is an automaton's (Table 3-7 of Unicode, [ADR 0112](../../docs/decisions/0112-os-on-windows-is-a-library-over-kernel32-and-valid-utf-8-is-recognized-by-its-monoid.md)). A byte below 128 takes its first state to itself, so eight do, and eight are asked at once by the top bit of each in one word. The beginning of a table is passed over by eights, up to the first eight that are not all ASCII,
and the automaton begins there. Go's `utf8.Valid` begins the same way. It is in the target's own file, `targets/llvm/lang.oro`, and no part of the compiler knows of it.

Go was already so, by its library. JavaScript's is the host's too.

## What failed first

- **Eight at a time inside the automaton**, wherever a byte is ASCII: a text with an accent every sixth letter took 1.47 times as long, for it asks at each letter and is told no. Asked at every eighth place only, it was worse, 2.2 times, and Chinese lost too, 1.44.
- **A time of 4 ms for 200 MB, of Chinese as well**: the text did not change from round to round, so LLVM had asked once. The rounds write a byte first now.

## Paid and bought

| a text of 10,000 characters, 20,000 times | before | after |
|---|---|---|
| ASCII | 75.4 ms | 10.0 |
| Cyrillic | 206.0 | 205.9 |
| Chinese | 362.9 | 363.1 |
| an accent every sixth letter | 94.2 | 94.1 |

| the library's benchmarks on Windows | before | after | |
|---|---|---|---|
| `text` | 312 ms | 161 | C by hand 180 |
| `csv` | 303 | 254 | |
| `split` | 454 | 408 | |
| `utf16` | 297 | 273 | |
| `grammar`, `format` | | | the same |

| | |
|---|---|
| emitted text | 152 of 489 examples change on Windows and 147 on windows32, these with the change of [charwrite](charwrite-2026-12-31.md) (39 and 38), which is not in main either; none on Go, the browser and the JVM by this one |
| code size | those 152 programs' objects are 0.7% larger together, 93 larger and 52 smaller, charwrite's part included |
| proofs | one loop more in a program that asks whether bytes are a text, proven to end; nothing left unproven that was not |
| refusals, language, compiler | none; 5 lines in the target's file |
| compile time | not timed |
| made less general | nothing |

A text whose first character is not ASCII gains nothing, however much of the rest is.

`TestATextIsAskedEightBytesAtATime` asks 200,000 tables of up to 40 bytes, one or two of them not ASCII, and Windows' answers are Go's, on both triples. Its faults: the eighth byte's bit not asked, which gives other answers; and the length not asked first, which the compiler refuses.

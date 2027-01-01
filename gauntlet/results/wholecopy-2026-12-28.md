# A whole copy of a table is that table

2026-12-28. **On Windows the library's `texts` takes 28% less time and its `format` 20% less**, by one rule in the IR (`ir/wholecopy.go`). Found by timing the library beside C ([library-byhand](library-byhand-2026-12-27.md) §3).

## What it is

A table is a function on [0, len(b)), and `array { b[i] : i ∈ 0..len(b)-1 }` is b, by extensionality. On the LLVM layer a String is the table of its UTF-8 (ADR 0117), and `utf8_decode(b)` was written there as that copy, with b given back behind it. ADR 0112's comment said that the identity was owed. Each step of a library from a text to a text took two regions of the heap for one text, and two thirds of `texts`' time was the heap.

The rule is applied after the texts' operations are their terms and before any table has storage. There the copy takes b's name, and who owns the storage, who gives it back, and where a second one is needed after all is decided by the passes behind it (`ir/contract.go`, `ir/release.go`), as for any value with two uses.

- b is a table made in this function, or a buffer that nothing names again: the copy is then the buffer closed. A table that was given to the function is another's, and is copied as before.
- The width of an entry is chosen later, once for a table, so what a host's functions ask of the two has to be one width.

## What failed first

- The first form skipped the renaming, since it held pointers into a list that it was shortening. Finalizing the types refused the function, and `finalTableTypes` swallowed that, as it has before ([not-built](../../docs/decisions/not-built.md)); W11 then found the widths asked at and given back at two.
- **A condition taken out that was needed.** A buffer that is stored into later was at first left copied. Its planted fault could not be made to answer wrongly, so the condition was taken out: a closed buffer that is stored into again is copied by the rule of copying. That is so of a text. A table read as one was refused by W7, a right program, and none of the corpus, the differential suite and the storage judge has that shape. It was found by writing a buffer lent to a function, for another change. The condition is back, of every buffer: nothing names it behind the copy, in its block or in any that holds it (`TestABufferThatGoesOnIsCopied`). **A fault that cannot be witnessed says that a premise is not needed only for the shapes that were tried.**

## Paid and bought

| | |
|---|---|
| run time, Windows | `texts` 1,354 to 974 ms, `format` 725 to 580, the median of three each, one after another, on a machine with other work; `csv`, `chars` and `grammar` the same |
| other targets | nothing then: the rule was asked on the LLVM layer alone. Since 2027-01-01 a table, and no text, is asked on every target ([copyfree](copyfree-2027-01-01.md)) |
| emitted code | 44 of the 369 programs on Windows are other text; 42 ask for a region at fewer places, `utf16law` at one more (`hex.encode_by` is kept in two shapes, not one: a place more in the text, no request more in the run) and `hills` at as many |
| proofs, refusals | none changed |
| compiler | +226 lines |
| checked | the corpus compiled with both judges on; the storage judge over it; the differential suite on Go and Windows; `TestAWholeCopyIsTheTable`, with a part taken for the whole and with every copy made |
| compile time | of the whole batch, not of this alone: the corpus 0.988 of `main`'s, the median program 0.965 ([timing](timing-2026-12-28.md)) |

## Not built

- A part cut from a text (`texts.trimmed`) is a copy, and is asked whether it is UTF-8.

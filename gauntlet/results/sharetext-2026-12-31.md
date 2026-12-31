# sharetext: on Go a text made of a table that changes no more is that table's memory (2026-12-31)

`format` on Go was at 1.18 times Go by hand ([library-byhand](library-byhand-2026-12-31.md)). It writes its letters into a table and makes a text of it, and `string(b)` copies the table, which nobody uses again.

## The rule

Go's string and Go's `[]byte` are two types over the same bytes, and the copy between them is there because a `[]byte` may be written into later. In this language neither can be: a text is a value, and so is a table. No operation writes into one, and a function that may write into what it is given is refused a table
([ADR 0191](../../docs/decisions/0191-what-a-call-is-lent-is-a-formula.md)). So one memory serves both, as `strings.Builder` answers its own bytes:

```go
v671 := unsafe.String(unsafe.SliceData(v648), len(v648))
```

It is asked (`ir/sharetext.go`):
- **that the table is the program's own**: written out, a rule's, a buffer closed, or one that a host's function gives, `ensure r ↦ _`, which says that no other name has the memory. `os.ReadFile` says it. `bufio.Scanner.Bytes` does not, and its bytes are written over by the next line, so a text of them is a copy as before;
- **that a buffer is named nowhere after**. It is closed there, and the verifier (W7) refuses a use of a closed one, whoever closed it;
- **that the table is read whole**. A text of three letters would keep all of a large table.

A table written out may be on Go's stack, whose memory the next turn writes over. Go follows the memory through `unsafe.String` as through a slice (`cmd/compile/internal/escape`, call.go), so a table whose text outlives the turn is put on the heap: `-gcflags=-m` says so of a loop that keeps its last two texts, and they are right.

## What failed first

- It was asked of a buffer that its length be found back to where it was made, by the function that asks this of copies on Windows. That one does not look into a loop within a loop, and `format.grouped` has one. What matters is only that the buffer was made here, so its origins are followed instead.
- A condition was written that every other use of the table reads it, against a host's function that writes into it. The program written to show the need was refused: ADR 0191 had settled it. The condition is gone.

## Measured

Go, the least of 11 to 15, in ms:

| | before | after | Go by hand | |
|---|---|---|---|---|
| `text`, 10,000 lines | 134.1 | 94.1 | 164.6 | 0.57 of by hand |
| `format`, 20,000 numbers | 328.2 | 303.4 | 285.1 | 1.15 → 1.06 |
| `format`, 1,000 numbers | 344.5 | 307.4 | 293.6 | 1.17 → 1.05 |
| `calendar`, 20,000 moments | 143.8 | 139.2 | 125.4 | 1.15 → 1.11 |
| `split` | 83.7 | 83.1 | 97.4 | the same |

The other programs of the library's harness are the same Go.

**The other way round gains nothing.** `utf8_encode(s)` is `[]byte(s)`, a copy into a table that nobody writes. Read as the text's own memory by hand, `calendar`, `utf16` and `text` take the same time: where the bytes are only read, Go leaves that copy out itself.

## Paid and bought

| | |
|---|---|
| run time | the table above |
| emitted text | 21 of 489 examples on Go, 0.2% more lines in them; no other target, by its rule |
| built | 261 of 437 examples and cases on Go, the number that built before |
| proofs, refusals, language | none changed |
| compiler | 150 lines, a third of them comment; 3 in the target's files |
| compile time | not timed |
| made less general | nothing |

`TestATextSharesTheTableItIsMadeOf`: a buffer written into after its text is made, a part of a table, and the bytes a `bytes.Buffer` writes over. Each has its fault, and with it the program prints something else.

# golib-bufio: the rest of bufio's Reader and Writer, and the ReadWriter

2026-11-28. The Go library's sixth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

`bufio` from 14 to 61 of its 77 names:
- the Reader's Read, ReadByte, ReadRune, ReadBytes, the Unreads, Discard, Buffered, Size, Reset
  and WriteTo;
- the Writer's WriteByte, WriteRune, Available, Buffered, Size, Reset and ReadFrom;
- NewReaderSize, NewWriterSize and NewReadWriter;
- the ReadWriter's sixteen promoted methods;
- the nine error variables.

**The algebra.**
- **ReadBytes** is ReadString's factorization over the prefix code C_d, as a table, so it is
  lossless: its factors concatenate to the input.
- **On a writer, Buffered + Available = Size.**
- **Discard(n)** consumes min(n, what remains).
- **A ReadWriter is the product (Reader, Writer)** with each projection's methods. Go's embedding
  promotes them, and the three both components have (Buffered, Size, Reset) are not the pair's.

Set aside:
- **Scanner.Split and the four split functions.** The host keeps the split function and calls it at
  every later Scan, outside ADR 0143's region of the call. The split functions' one use is to be
  passed as values, and a host function as a value has no spelling (ADR 0053 item 5). This is a
  decision for hamza.
- **ReadSlice, ReadLine, Peek and AvailableBuffer**: lent results (cause C).
- **Scanner.Buffer**: scratch (cause J).

## What failed first

- **A writer's minimum size is not a reader's.** NewReaderSize raises a size below 16 to 16;
  NewWriterSize keeps any positive size and uses 4096 for one ≤ 0. The program printed 1 for a
  writer of size 1, and the comments were corrected.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none; the seven examples using bufio, io or bytes emit the same text |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `bufio.oro` +140 |
| programs | `acceptance/bufio-rest.oro`; its reference in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 1,125 names, 821 declared, 73.0% |
| owed | Split and a host function as a value (a decision); the lent results (cause C) |

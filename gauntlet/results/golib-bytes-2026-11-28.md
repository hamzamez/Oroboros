# golib-bytes: bytes whole, strings' last six

2026-11-28. The Go library's fourth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | not declared, and why |
|---|---:|---:|---|
| `bytes` | 99 | 90 | Buffer's lent results (Bytes, Next, Peek, AvailableBuffer: a borrow a later call ends, cause C); the five iterators; Title (deprecated) |
| `strings` | 82 | 77 | the five iterators: an iter.Seq is a function the program would call with its own yield, a range-over-func the language has no form for |

**bytes' algebra is strings' over B*.**
- **The searches** are least or greatest positions: −1 ≤ Index(s, t) ≤ |s| − |t|, with
  Index(s, ε) = 0 and LastIndex(s, ε) = |s|.
- **The factorizations**: Cut factors s = before · sep · after at the first occurrence;
  CutPrefix and CutSuffix are the free monoid's quotients; Join(Split(s, t), t) = s.
- **Map** is the homomorphism mapping each scalar, and the case maps are its instances.
- **The trims** each return a factor, |r| ≤ |s|.
- **Equal, EqualFold and Compare**: the free monoid's equality, equality after simple case
  folding, and the lexicographic sign.
- **A Buffer** is a byte queue whose law is FIFO.
- **A Reader** is a cursor over a fixed table.

**A result may share its argument's storage**: Trim's is a subslice. That is sound because a live
buffer reaches a host's table parameter only where every result is a scalar (an observer, ADR 0069);
elsewhere it is frozen first.

**NewBuffer takes ownership of its table and writes into it**, so its template copies first,
`bytes.NewBuffer(bytes.Clone(…))`: nothing the program holds is written.

**Truncate** panics past Len, a bound set by the buffer's state, so it is declared at n = 0 alone.

**strings** gained:
- FieldsFunc, TrimLeftFunc and TrimRightFunc. A callback whose arrow carries no marker is pure, and
  a pure λ is the deterministic f that FieldsFunc assumes.
- ToUpperSpecial, ToLowerSpecial and ToTitleSpecial, now that `unicode.SpecialCase` is declared.

## What failed first

- **ReadRune's 'ok carries a pair**, and printing it whole is refused, as a tuple is where one value
  is wanted (golib-codecs' fix). The program takes it apart with a nested pattern,
  `result.'ok((r, n))`.
- **`bytes.CutLast` is Go 1.27's, and the test module is go1.26**: the reference writes its
  definition, the factorization at the last occurrence.
- **Relevance**: each read's error must be used. The program prints whether each is nil.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none; the five examples that use `bytes` or `strings` emit the same text |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `bytes.oro` 47 → 330 lines, `strings.oro` +30 |
| programs | `acceptance/bytes.oro`; its reference in `golib_test.go` |
| check lines | `tooling_test.go`: bytes' three modules and its eight callbacks, strings' three |
| emitted text changed | none |
| rules made less general | none |
| coverage | 1,125 names, 754 declared, 67.0% |
| owed | the iterators (a decision: iter.Seq); Buffer's lent results (cause C); Repeat's overflow, a product of two unknowns |

# golib-records: encoding/csv, text/tabwriter, errors' Join

2026-11-28. The Go library's twelfth batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `encoding/csv` | 18 | 18 | the Writer is an injective encoding of a table of records ((B*)*)* → B*, its quoting a prefix code's escape; the Reader its left inverse (RFC 4180), Read one step of it (a partial success), ReadAll the whole (a sum) |
| `text/tabwriter` | 12 | 12 | elastic tabstops: in a block of lines, column j as wide as its widest cell plus padding, so the output is a function of the block and Flush ends one |
| `errors` | 7 | 5 | Join is the set of its non-nil causes, nil for none, an Option; errors.Is sees each |

Not declared: errors.As (a pointer to a type, reflection's; AsType is its typed form) and csv's
struct literals (a Reader literal has no input).

## What failed first

- **A comment in a declaration holding `"\n"` written through a heredoc** became a raw newline in a
  string the lexer reads. Corrected by hand, and the memory's rule holds: Write, not a heredoc.
- **`table` is the language's word**, not a binder's name.
- **The union of two host flag constants** is not proven non-negative where the refinement layer is
  asked alone (it does not read a host constant's value). It was asked alone because `back[1][1]`,
  a read of a table inside a table from the host, does not lower: "an application whose operator is
  an application". The program prints the table whole, and the flags are combined by their sum.
  They are disjoint bits, so the sum is their union. **A finding**: a table of tables from a host,
  read twice over, does not lower.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `encoding/csv.oro` 70, `text/tabwriter.oro` 45, `errors.oro` +6 |
| programs | `acceptance/records.oro`; its reference in `golib_test.go` |
| emitted text changed | none |
| rules made less general | none |
| coverage | 48 packages, 1,536 names, 1,281 declared, 83.4% (the tool's denominator grew with sort's 37 names, 26 of them set aside) |
| owed | a nested read of a host's table of tables |

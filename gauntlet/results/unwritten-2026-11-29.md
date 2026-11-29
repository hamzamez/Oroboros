# A table a host call is given may be written

2026-11-29. The order's item 1, first half: ADR 0191 item 2's second default, window-research.md §2 and §9. hamza: "agree
to A, always mathematical and algebraic", on the census.

## The algebra

A host call is a triple over memory, and a declaration that says nothing of a parameter's table says the weakest one,
that the call may write it. So a claim forgotten is a refusal. It was a wrong answer: `io.ReadFull` declared without
`linear` left 97 in an element of a table the program never writes, where the language says 46.

The claim is `ensure x' == x`, the diagonal under ADR 0140's prime. No word and no symbol are new.

## What was built

- **The claim** (`emit/unwritten.go`): read off the `ensure` at loading and refused where it can be none: of a name that
  is no parameter, of one that is no table, of a pure declaration.
- **The refusal** (`givenTables`, beside `bufferArgs`, whose premise it widens): a frozen table at a parameter the call may
  write. A buffer stays, and so does a table made where it stands.
- **Law 1, a law is inherited along a view**: X ⊆ I makes X's method one of I's, so I's claim is X's, by position. Two of
  Go's writers have no edge to say it, `sha3`'s SHAKE and `maphash`'s Hash, and state it.
- **Law 2, a variadic's list is the call's own**: a table made for the call is no other name's. A spread passes the
  program's table, so `fmt`'s printers state the claim.
- **Two more places a claim is derived**: a C string's buffer variant (ADR 0168: `const char *`), and a pure host's lending
  variant (what it writes is the buffer it is lent).
- **The claims**, 63 headers of `targets/` and `lib/` by a text count. Read in Go's source for this: `compress`'s
  dictionaries (copied or cloned; `zlib`'s Writer keeps its own and only reads it), `io.MultiReader` and `MultiWriter`
  (copied), `exec.Command` (appended to a new slice), `bytes.NewReader` (kept, and read), `crypto/subtle`, `sha3`, `ascii85`,
  `base32` and `base64`'s decoders, `hex.AppendDecode`, `csv.Writer.Write`, `json.Compact`, `regexp`'s Expand,
  `maphash`, `tabwriter`, `os.WriteFile`. The rest (`fmt`'s printers, the encoders, `json`'s other two, JavaScript's and
  the JVM's, Win32's two) are stated from their documentation and not reread. The census is then empty but for
  `fmt`'s nine scanners, whose list is places.

## What failed first

- The figures the decision rested on, 12 and 6, were a text script's; the compiler's are 88 and 20 (window-research §9).
- I had said C's `const` was checked by the prototypes' check. **It is not**: the survey strips `const`, so a C function that
  writes its buffer and is declared without `linear` agrees with its prototype. The two claims on Win32 are written by
  hand, and a check of `const` is owed.
- A parameter named `record`, a keyword: `ensure record' == record {` read a record value. Parenthesized.
- `linear` with `b' == b` is not refused: a lent parameter's `b'` is a result's component there, and the claim is a formula
  about contents nothing reads. Not built.

## Witness

`TestATableACallMayWrite`. Planted: every table read as left as it was, and 97 is printed; an interface's claim left at the
interface, and `bytes.Buffer.Write` of a table is refused.

## What it does not cover

- **A table at a parameter that is no table**, `go.Value` or JavaScript's `Any`: ADR 0190 item 4's question. `js/Array`'s
  methods over `Any` are there.
- **A host object**, which is mutable and shared by nature: the windows' half.
- **A table the call keeps** (`bytes.NewReader(b)`): nothing writes a frozen table, so keeping one is harmless.

## Paid and bought

| | |
|---|---|
| a wrong answer made a refusal | a table written by a call declared without `linear` |
| emitted text, proofs | unchanged, 928 runs byte-identical |
| refusals changed | a program passing a frozen table to a host function of its own that is neither pure nor claims it |
| compile time | not judged |
| compiler lines | `emit/unwritten.go`, and some 30 in `target.go`, `linearity.go`, `lend.go`, `cstrbuf.go` |
| a rule made less general | a generated declaration, which claims nothing (ADR 0023), takes only a buffer or a table made for the call |
| the book | chapter 18 §18.5, chapter 19 §19.2 |

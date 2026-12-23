# Go's library: the encodings and what was left beside them, 2026-12-23

Worker `data` of four, branch `lib2-data` from `next` (e00573a9), Go 1.27.5. The counts are `coverage.go`'s, a package's exported names and the methods of its types; `encoding` is not in its list and is
counted by hand (six interfaces and their methods).

| package | names | declared before | declared now | what is not, and why |
|---|---|---|---|---|
| encoding/xml | 55 | 12 | 55 | the field `Decoder.CharsetReader` (wall 1), and the methods a program's own type would have (wall 2) |
| encoding | 12 | 0 | 12 | |
| encoding/asn1 | 42 | 0 | 41 | `RawContent`, the first field of a Go struct (wall 3) |
| encoding/gob | 13 | 0 | 10 | `EncodeValue`, `DecodeValue` (wall 4), `CommonType`, not for clients by its own documentation |
| encoding/json/v2 | 35 | 21 | 29 | `MarshalFunc` (wall 1), `UnmarshalFunc` (wall 5), `GetOption` (wall 6); `Marshaler`, `Unmarshaler`, `Options` are declared in encoding/json and jsontext |
| encoding/json | 65 | 60 | 61 | `RawMessage` and its two methods, `Options`: declared in jsontext, one type by one name |
| encoding/binary | 22 | 19 | 22 | |
| archive/zip | 43 | 36 | 40 | `Compressor` and the two that register one (wall 1) |
| errors | 7 | 6 | 7 | |
| encoding/json/jsontext | 100 | 92 | 92 | the five methods of `Value` that write over their own bytes, `AvailableBuffer`, `Internal`; `Kind` is held as its integer |
| bufio | 77 | 76 | 76 | `Scanner.Buffer` (wall 7); a program's own `SplitFunc` (wall 1), which no name counts |
| compress/gzip, compress/lzw, archive/tar | 21, 13, 39 | one missing in each | the same | `Header`, `Order`, `Format` are types whose fields or values are declared, held as integers or read off a Reader |
| uuid | 13 | 12 | 12 | `MustParse`, which panics where `Parse` answers |
| fmt | 29 | 28 | 28 | `FormatString`, of a `State`, which no program obtains (wall 2) |

## The programs

- `examples/xml/sitemap.oro` (a site's map, what changed since a day) and `examples/xml/xmlmin.oro` (a document without its comments and blank text): the Decoder read token by token, and the Encoder.
- `examples/crypto/derdump.oro`: the values of a certificate or a key, DER or PEM, as `openssl asn1parse` shows them. The tree is walked with a stack of ends.
- `examples/crypto/growsum.oro`: the SHA-256 of a file that only grows, each byte read once, the digest's state kept by `encoding.BinaryAppender` and taken up by `BinaryUnmarshaler`.
- `examples/os/changed.oro`: what is new, gone or changed in a directory since the last time, the state a stream of four gobs that another Go program reads.
- `examples/os/zipcat.oro`: a zip's files to the output, bzip2's too, which Go's zip does not know, by a function of the program's that the archive keeps.

Each is compared with Go in `cmd/build` (`golib_xml_test.go`, `golib_asn1_test.go`, `golib_gob_test.go`, `golib_kept_data_test.go`), and a tour of each package's other names beside it
(`cmd/build/testdata/golib-data/`). `derdump`'s judge reads the DER by hand in the test; its lines were also read beside `openssl asn1parse`'s on one certificate.

| program | operations proven | loops proven to end |
|---|---|---|
| sitemap | 6 of 6 | 1 of 2 |
| xmlmin | 4 of 4 | 1 of 2 |
| derdump | 18 of 18 | 0 of 3 |
| growsum | 3 of 3 | none |
| changed | 19 of 19 | 3 of 3 |
| zipcat | 4 of 4 | 2 of 2 |

The loops not proven end where the input does: a token read, or a value whose length the host says.

## What failed first

- **`CharData.Text` was declared `pure`**, and the decoder's next `Token` writes over its bytes. A false claim, seen by reading and not by a wrong answer: it is impure now.
- **`TextUnmarshaler.UnmarshalText` changed a number.** Go's `*big.Int` has the method, and `go.as(go.Value, encoding.TextUnmarshaler)(x)` gave it an integer of the language's: `decimal(x)` was 42 and then 5. The
  fault was the new declaration's, not the compiler's. The method takes its value now, `where self ↦ _`, and the program is refused. `gob.GobDecoder` says the same.
- **`zipcat` lost what followed a damaged entry.** It wrote through a `bufio.Writer`, whose `ReadFrom` keeps the reader's error as its own and writes nothing after it. Its test found it.
- A type of functions, `zip.Decompressor`, declared as a set of functions was refused by the judge of hand declarations. It is the host's type with Go's conversion, `zip.DecompressorOf(f)`, now.
- **The judge was changed** (`internalalias_test.go`, and `goToHandIn` in `tooling_test.go`): it reads an alias of an instance a package keeps, `type Marshalers = typedArshalers[jsontext.Encoder]`, off Go's
  manifest. `TestAKeptInstanceIsItsAlias` shows it still refuses `Unmarshalers` there.

## Walls

1. **A function given to a host answers one value.** Stops `xml.Decoder.CharsetReader`, `zip.Compressor`, `RegisterCompressor`, `Writer.RegisterCompressor`, `json/v2.MarshalFunc`, and a `bufio.SplitFunc` of the
   program's. Declared over a `Result`: *"a value of result.Result is several values where one is wanted: take it apart with `case … { 'ok(x) -> …; 'err(x) -> … }`"*. Declared over three: *"a claim has one result,
   `(r ∈ R)`"*. Go's own form is `(T, error)`, so this is the widest of the walls met here.
2. **A method the host calls on the program's value**: xml's, json's, gob's and encoding's interfaces are declared and only the host's values are given to them; `fmt.State` and `ScanState`.
3. **A record of the program's is no Go struct**: *"a record is a record, but go.Value is required here"*, from `gob.Encode(record { a : 1, b : "x" })`. So Marshal and Encode take basic values, tables of
   them (`go.ints`, `go.strings`, `go.bytes`), `go.Fields` and the host's own types. A table of the program's enters by one of those names: *"a table is a table, but go.Value is required here"*.
4. **`reflect.Value` and `reflect.Type`** are no sets: gob's two, `xml.UnsupportedTypeError.Type`, `TagPathError.Struct`.
5. **A static set does not reach inside a function's own set.** `pub fn MarshalToFunc(T) { fn(f ∈ fn(enc ∈ Encoder, v ∈ T) (r ∈ Option(error))) (Marshalers) {…} }` at `time.Time`: *"in argument 1 of
   `go/time/Time`.Unix: t is the host's T, but `go/time`.Time is required here"*. It and `UnmarshalFromFunc` are declared at `any`, which `UnmarshalFunc` cannot be: it may decline no place. Near it, a declaration over
   sets does not take an `out` argument: `errors.As(strconv.NumError)(e, out strconv.NumError)` is *"`go/errors`.As takes 2 argument(s), given 1"*, so `As` is over `go.Value`.
6. `GetOption` asks which of the package's own functions it is given.
7. **Memory lent until a later call** (pointers-research): `Scanner.Buffer` keeps the table and writes it at each Scan. *"argument 2 of `go/bufio/Scanner`.Buffer is a table the call may write"*. `BufferOf` stays.

`pkix.oro` and `x509.oro` say they wait for encoding/asn1's types: they are declared now.

## Bugs of the compiler

**1. An `out` cell's narrow set is believed, and the host does not keep it: a wrong answer.** The claim `r <= 5` is proven of 85, and prints it:

```oro
use go
use go/encoding/json
use go/fmt
fn five(n ∈ 0..5) (r ∈ 0..5) ensure r <= 5 { n }
set digit = 0..5
export fn main() {
    (n, s) = json.Unmarshal(go.bytes_of_string("85"), out digit)
    ignore(s)
    ignore(fmt.Println(five(n)))
}
```

With `var t := array { 0 : _ ∈ 0..5 }; t[n] := 1` in its place the store is taken as proven and the program panics, index 85 of 6. The cell printed is `var v2c int`. What the host writes is a value of the cell's
Go type, so the fact is that type's range and not the set's. `out Array(-1..5)` is the same for the entries.

**2. An entry of an `out` table of narrow integers is printed without its conversion**, and Go refuses the program: *"cannot use v4[1] (variable of type byte) as int value in assignment"*.

```oro
use go
use go/encoding/json
use go/fmt
export fn main() {
    (l, s) = json.Unmarshal(go.bytes_of_string("[1,2]"), out Array(0..255))
    ignore(s)
    ignore(fmt.Println(if len(l) > 1 { l[1] } else { 0 }))
}
```

**3. `out go.Ints` given on as a `go.Value`** reaches the verifier: *"IR_P does not verify: main: W5: %4 is array int and flows into (array …)'s entry, which is go.Value"*, from
`(l, s) = json.Unmarshal(b, out go.Ints); ignore(s); ignore(fmt.Println(l))`. `out Array(-2^63..2^63-1)` works.

## Checked, and not

- Run once each after the last change they read, and passing: `TestEveryHandModuleIsListed`, `TestEveryNameIsDeclaredOrSaidNotToBe`, `TestEveryTemplateIsGos`, `TestAnAppendTakesItsBuffer`,
  `TestEveryOrderedCallbackIsItsHostsSentence`, `TestEveryKeptCallbackIsCalledLater`, `TestAnInternalTypeIsItsExportedAlias`, `TestAKeptInstanceIsItsAlias`, and the program tests above.
- **`TestHandDeclarationsAgreeWithTheHost` fails on one row, `go/database/sql`**: *"the survey declares nothing in go/database/sql/Null, so nothing is checked"*. Nothing here touches that package; it was not
  run at the base. Every other row passes.
- Not run: `cmd/check`, any whole package's suite, the emission baseline. No program of the baseline was changed by hand; whether its text moved was asked of `examples/xml/feed.oro` alone, whose text is
  the baseline's but for the package's and the function's names.

## Paid and bought

- **Bought**: 43 + 12 + 41 + 10 + 8 + 1 + 3 + 4 + 1 = 123 names, six programs.
- **Paid**: no line of the compiler, two small places of the judge. The compile time and the run time of the six programs were not measured.

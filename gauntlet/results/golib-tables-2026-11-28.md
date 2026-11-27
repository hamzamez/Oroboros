# golib-tables: byte orders, unicode's tables, and a package variable checked

2026-11-28. The Go library's third batch, by the method of [golib](golib-2026-11-28.md). Time
limit: the batch, met.

## What was declared

| package | names | declared | its algebra |
|---|---:|---:|---|
| `encoding/binary` | 22 | 16 | a byte order is a pair of mutually inverse bijections B^k ↔ [0, 2^(8k)): big-endian is positional notation in base 256, little-endian it composed with the reversal of B^k |
| `encoding/hex`, `strconv`, `math/bits` | 15, 40, 50 | 15, 38, 50 | ErrLength, IntSize, UintSize, the last constants |
| `unicode` | 312 | 219 | each table is a finite union of arithmetic progressions, a set of scalars; the predicates are its characteristic functions, a Boolean algebra; In is χ of a finite union; ToUpper and its kin are idempotent maps; SimpleFold is a permutation whose cycles are the case-folding classes |

**binary's variables have unexported types.** BigEndian, LittleEndian and NativeEndian each
implement both ByteOrder and AppendByteOrder, so their set is the meet of the two:
`Order = interface{ binary.ByteOrder; binary.AppendByteOrder }`, with the axiom
`Order ⊆ ByteOrder ∩ AppendByteOrder` and a companion including both method sets.

Not declared:
- binary's reflective half (Read, Write, Size, Append, Encode, Decode), which encodes `any` by its
  layout;
- unicode's maps from names to tables, a host map keyed by strings;
- CaseRanges, whose Delta is an unexported array;
- the table constructors, which need the address of a struct literal.

## A package variable is checked against Go's manifest

The survey generates no variable, so each of the packages' variables had been an exemption, its
reason written by hand. unicode has 273 of them. A variable is now checked against the manifest's
line, `pkg unicode, var Latin *RangeTable` (`agreeVariable`), as an interface's methods are:
- it takes no arguments;
- its template is the variable itself;
- its result is the manifest's type, a narrower range allowed for an integer.

Purity is the declaration's claim and is not required, since a read declared impure is weaker and
sound. A variable of an unexported type is declared at an interface it implements, which Go's
compiler checks at the program's assignment. Every existing exemption of a variable now passes the
rule as well.

Its planted fault, `PlantVariableAnyForm`, lets a wrong template and a wrong type through
(`TestAVariableIsCheckedAgainstTheManifest`).

## What failed first

- **NativeEndian's String is "NativeEndian"**, not one of the two names. The law is about bytes: its
  arrangement equals one of the two.
- **An axiom's bare interface name is stored unqualified** (`ByteOrder`, not
  `go/encoding/binary.ByteOrder`), so the edge matched nothing. hash.oro had the same defect,
  hidden by its `include`. Both are now written qualified, as os.oro writes `go/io`.Reader. **A
  finding for the loader**: a bare name in an axiom should resolve in its module.
- **The edge is a view, and a view is checked.** `Order` needs a companion holding its methods.
- **The checker's reader of Go's types** lacked a trailing issue number (`#50601`), a slice
  (`[]string`, `[]*RangeTable`) and J's spelling of `_` as `-` (`ASCII_Hex_Digit`). Each is the
  checker's vocabulary, and each is now read.
- **The predeclared `error` was taken for an unexported type.** Unexported now means a type the
  reader cannot read.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none; the os examples' emission unchanged (wc's IsSpace among them) |
| proofs, refusals changed | none in the corpus |
| compiler lines | none |
| language lines | `binary.oro` +80, `unicode.oro` 370 (262 tables, one claim), `hex.oro`, `strconv.oro`, `bits.oro` +3 each |
| programs | `acceptance/byte-order.oro`, `unicode.oro`; references in `golib_test.go` |
| check lines | `tooling_test.go`: the variable rule and its fault, the type reader's three forms |
| emitted text changed | none |
| rules made less general | none |
| coverage | the tool's packages 1,026 names, 658 declared, 64.1% |
| owed | a bare name in an axiom resolved in its module; the reflective half; a host map keyed by strings |

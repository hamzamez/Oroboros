# uuid: sixteen bytes, a section and its retraction, an order its texts keep, 2026-12-12

**What it was.** A package Go 1.27 added, chosen by its algebra; declared whole but Go's encoding interfaces, by golib's method.

**The algebra** (uuid.oro's header).
- **A UUID is an element of B¹⁶**, the integers below 2¹²⁸ by their big-endian digits. `UUIDOf` and `Bytes` are the bijection
  with the tables of length 16, as netip's `AddrFrom4` and `As4` are.
- **String is a section and Parse its retraction.** Parse reads three more spellings, so String ∘ Parse is the idempotent that
  gives a spelling's normal form.
- **Compare is the lexicographic order**, and String is monotone for it: the digits' codes ascend with the digits, and the dashes
  stand at fixed places.
- **A generated one carries two residues**, its version in byte 6 and its variant in byte 8; version 7's ascend.

## Measured: Go the oracle

`gauntlet/stdlib/acceptance/uuid.oro`, and `uuidReference` in golib127_test.go.

| law | printed |
|---|---|
| **bytes**, **section**: over 64 samples, Bytes ∘ UUIDOf = id; String's bytes are the text written in the language from its definition; Parse ∘ String = id | 64 64 64 |
| **spellings**: RFC 9562's example printed, and read braced and as a URN | f81d4fae-7dec-11d0-a765-00a0c91e6bf6 true true |
| bare, and in capitals | true true |
| a letter past f, a dash out of its place, a text one short: each fails | true true true |
| **order**: over 256 pairs that share all but one byte, Compare = `lib/order`'s `compare` on the bytes = `strings.Compare` on the texts; Nil and Max the ends | 256 256 256 |
| **generated**: 100 of version 4 with their residues, 100 of version 7 likewise, each above the one before | 100 100 100 -1 |

61 of 61 integer operations are proven, and 5 of 5 loops. It compiled and printed its lines the first time.

## What was asked of the language, and not built

**Go defines UUID as `[16]byte`, so it is the set {t ∈ Array(0..255) : len(t) = 16}**, and the language can name it: `set U =
set { t ∈ Array(0..255) : len(t) == 16 }` is a parameter's set and a result's, decided at each call and definition. But `Parse`
gives a UUID or an error, and a separation inside a former is refused: *inside a former it would claim φ of every element, a ∀ the
claims do not state yet* (j.md §2.9). The host type with its bijection serves here, so this is no wall, and nothing was built in
passing. What it would be is known, and the logic has since learned to state it. **A separation lifts through a former** (the
predicate lifting of a polynomial functor, Hermida and Jacobs 1998):

| former | {y ∈ F({x ∈ S : φ})} is {y ∈ F(S) : …} |
|---|---|
| a tuple, a record | φ(y.1) ∧ …, at each component |
| a variant | tag(y) ∈ C_j ⇒ φ(slot_j(y)), ADR 0227's formula |
| a table | ∀ k ∈ 0..len(y) − 1 : φ(y[k]) |
| a map | ∀ k ∈ dom(y) : φ(y(k)) |

So the base set alone reaches a representation, and φ goes to the `where` or the `ensure`, as a binder's does today. It is the
general form of finding 306's remainder (a table of a fixed length inside a record), and waits for a program whose set has no
host type to stand for it.

## What failed first

- The module's `go 1.26` refuses a name of 1.27's library in a test. The reference is in a file whose build line raises that
  file's version.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program alone; no corpus program changed |
| compiler, language lines | none |
| declarations | uuid: the type, UUIDOf, Parse, Nil, Max, New, NewV4, NewV7, Bytes, String, Compare |
| coverage | 1,932 of 2,749 → 1,941 of 2,762 (uuid joins, 9 of 13) |

## Not built

- MarshalText, AppendText, UnmarshalText, and MustParse (it panics where Parse answers its error).

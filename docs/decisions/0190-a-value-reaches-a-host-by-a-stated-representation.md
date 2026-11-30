# 0190 — A value reaches a host by a representation stated once

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29: "agree to B" on a segment, "agree to D" on an Option's point, "Agree C" on a
string's bytes, and, on reflection: "jsonMarshal is a go function, works on go's values, and we should be able to take
advantage of the target fully. we prefer when the targets accepts the languages sets, but when it does not, it refuses
or we find a way to convert it", then "agree to D"). Extends
[0083](0083-a-representation-is-an-abstraction-function-chosen-by-place.md),
[0074](0074-a-segment-is-its-function-restricted-wherever-its-table-is.md),
[0132](0132-a-c-functions-pointer-and-count-are-one-segment.md),
[0164](0164-an-option-at-a-pointer-field-is-a-niche-at-null.md). **Items 2 and 3 built** 2026-11-29
([absent](../../gauntlet/results/absent-2026-11-29.md)) and 1 2026-11-30
([segdef](../../gauntlet/results/segdef-2026-11-30.md)), and 4 ([boxes](../../gauntlet/results/boxes-2026-11-30.md))
but a record by a host struct.

## Context

A host operation is a function of its host's values. A set of ours reaches it by a representation (H, d), H the host's
type and d : H → S, and the call is right when it agrees through d. Four open questions were each a set without one, or
with one that ρ chose and nobody stated.

## Decision

1. **A segment at a host that writes it**, f(b[lo:hi]), is its representation on each host: Go's `b[lo:hi:hi]`,
   JavaScript's `subarray`, C's address and count, derived as ADR 0132 derives C's. On the JVM a bare `byte[]` has no
   slice, so **a declaration states its segment call** beside its whole one, `read(b, off, len)`; a host function with
   none refuses a segment. The text outside the segment is the host's own to leave (ADR 0074 item 5).
2. **An Option whose none is the host's absent point** writes the **zero of the host's type** there: s(none) = 0_E,
   typed (`error(nil)` on Go). The niche's test must hold at the zero, which is checked, so r ∘ s = id; where it does not
   the type is refused, and a stated point is the form to add. It serves a callback's result, an argument
   `Option(K)` on every target, and each type with a niche (`fs.DirEntry` needs its line).
3. **A host string is a table of bytes**, B\* ≅ `Array(0..255)`, and the isomorphism's laws are stated on its two
   declarations: bytes_of_string(string_of_bytes(b)) = b, and bytes_of_string(s) = utf8_encode(s) on Σ\*. A `where` over
   bytes_of_string(s) is then decided as one over a table is (`NewEncoding`'s 64 distinct bytes), and a refusal names
   the entries, `a[0] == a[1]`. JavaScript's `DOMString` is the host's string and `USVString` is Σ\*: ADR 0030 again.
4. **`any` is Σ_T T over the host's types**, so a value enters it at a stated T. A host value, a word, a `String`, a
   `Bool` and an `F64` have one; **a table does not and is refused there unconverted**, its Go type named by a
   declaration that fixes the class (`ints(t ∈ Array(go.Word))`). A record enters by a host struct whose layout a `repr`
   states, as a C struct's is. A sum, a function and an integer past the word are refused until a conversion is
   declared. `json.Marshal`, `Unmarshal(T)` and `binary.Read`/`Write` are declared as Go has them.

## Why not

- **A copy where the JVM has no slice**: an allocation nobody wrote, 4.4× at 4 KB and 5.7× at 64 KB (Java 17, memory to
  memory, machine not checked quiet). Bytecode and ART change nothing: `[B` has no part, and (array, int, int) is
  (offset, length) in `InputStream.read` and (from, to) in `Arrays.sort`, so no type says which.
- **A function returning the point** (`nil_error() (error)`): nil is not in `error`. `'some(nil_error())` sent through a
  host's identity came back `'none` (run 2026-11-29), so r ∘ s ≠ id.
- **The test derived from the point**: `e == error(nil)` calls `runtime.ifaceeq` where `e == nil` is one test.
- **`NewEncoding` over a table, or over `String`**: the first is not Go's signature, the second loses its domain.
- **`any` at ρ's choice** (today): `Marshal` of [97, 98, 99] answered `[97,98,99]` and `"YWJj"`, by which representation
  the compiler had picked (run).
- **Encoders of our own in Go's library**: they are a portable program's library, and not what Go's reflection is for.
- **An encoder derived from a set's syntax**: equal sets have several syntaxes, so it is sound only on a normal form; a
  note when a program asks.

## Consequences

- `fmt` prints a table the same at either representation in what was tried, but `%T` shows it; a table at `go.Value` is
  refused unconverted there too, and the corpus's uses are counted first.
- A type declared by a program's own file has no form yet: `provides` takes functions only.

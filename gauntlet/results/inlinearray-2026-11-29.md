# An array inside a struct is a table of its declarator's length

2026-11-29. ADR 0136 item 3, decided 2026-11-19: `repr PAINTSTRUCT c(…, rgbReserved[32])`, the record's field a
table. Built while the sort ℚ's check ran, by the agreed order: TinyRetroPad's struct forms before its modules.

## The algebra

An inline array is the isomorphism (BYTE[N]) ≅ ([0, N) → 0..255), the table's value with its length a constant of
the layout. A table field (item 1) differs in one thing: where its bytes lie. There the struct holds a pointer, and the
region is the copy's; here the N bytes are the struct's own, so the encoding is the copy's bytes and the decoding
writes them back into it. Everything else is item 1's, and is used: the copy's birth, its type by the field's set, its
length fact by the reference's term, its release. The length's claim is item 1's too, in the set {N}.

## What was built

- **The layout** (`emit/layout.go`, `core/jreadtarget.go`): `l[N]` in a `repr`, N bytes aligned 1; a field whose set is
  no table of bytes is refused. Checked against clang on both triples as every layout is
  (`TestAStructsLayoutIsTheCCompilers`).
- **The claim**: at a cell the program writes, the set {N} among the determined lengths' claims; at an `_In_` struct,
  a `where` of the call, `len(lfFaceName) == 32`, since the copy there is the printer's alone.
- **An `out` struct's arrays** are tables of zeros the host's bytes are read into: such a struct is a reference to its
  set's zero, not a bare region.
- **The printer**: N bytes as words, then halves, both ways. No loop and no memcpy.
- **Declarations**: FILETIME, WIN32_FIND_DATAA, FindFirstFileA, FindNextFileA and FindClose; PAINTSTRUCT, BeginPaint and
  EndPaint; LOGFONTA, CreateFontIndirectA, GetObjectA and its member for a font, DeleteObject; HFONT. 114 declarations
  agree with their prototypes.

## What failed first

- The zero of an `Option` leaf in an `out` struct was printed `ptr 0`: it is NULL by its kind's own primitive.
- The prototype check read a family's member (ADR 0141) as a declaration where it lies in its family's own header:
  SendMessageA's members are in richedit.h and the function in winuser.h, so no member had met it. A member is checked
  as a member wherever it is.
- A claim `strlen(t ∈ Array(0..255))` on a field of a struct with nested records was refused, the message printing the
  whole unreduced record: an element claim on a projection of a record of records. Older, not this form's
  (run 2026-11-29 on 776c053f, with two records of the language's own and no host), not fixed
  here; the program's `strlen` is unclaimed.
- The survey's published counts moved, and the check's tooling step said so.
- The planted layout does not corrupt memory as expected: a table field's pointer has no length, so the program is
  refused.

## Witness

`TestAnInlineArrayIsTheStructsOwn`, on both triples: a font made from a LOGFONTA and asked back (its face's name, its
weight, its strike-out), a file found, a paint begun and ended. Planted: the pointer layout, the bytes unwritten, the
bytes unread. `TestAnInlineArraysLengthIsClaimed`: 31 bytes refused naming the field; unclaimed, it builds.

## Not built

An inline array of anything but bytes (no declaration here needs one), a nested record by pointer (item 2).

## Paid and bought

| | |
|---|---|
| emitted text | none of the corpus changes (the check) |
| refusals | none added to any program before; a struct with an inline array declarable |
| host APIs | four structs declared make 22 more Win32 functions callable by the survey: 3,785 → 3,807 of 12,377 callable and linkable (30.6 → 30.8%), 4,416 → 4,438 callable (35.7 → 35.9%) |
| proofs | unchanged |
| run time | two copies of N bytes per call with such a struct |
| compile time | not judged |
| compiler lines | `core` +80, `emit` +49, `ir` +34; `targets/win32` +77 |
| language | none: a layout's notation, in a target file |
| the book | chapter 19 §19.5's program, §19.11 |

# A buffer inside a struct is a table field (ADR 0136 item 1)

Date: 2026-11-24. hamza, 2026-11-24: "go ahead. always mathematical and algebraic, if the algebra
points to some things better, always let me know", on the plan's item 2, TinyRetroPad's Open and
Save As dialogs first. TinyRetroPad's source read as data at 42f4c6c: `PickOpenFile` and
`PickSaveFile` fill an `OPENFILENAMEA` with the owner, the filter `"All Files",0,"*.*",0,0`, the
buffer `CmdFile` of `MAX_CMD_PATH` = 128 bytes and its size, and three flags.

## The law

ADR 0136 decided it: a record is a value and a place is not, so a buffer in a struct is a **table
field**, and the pointer to it is the layout's. A host writes a struct through a reference to a
fresh copy of its encoding (ADR 0048), and the table is part of that encoding. So:

- at the call the field is a copy of the table, c = alloc(table(n, k ↦ t[k])), extensionally t;
- the size beside it is **determined** (Theorem F), `cch = len(dwTypeData)`, n = len(t). The
  encoding E is defined only where n is in the field's C type, so n ∈ ⟦UINT⟧ is the call's
  obligation, a claim on the copy's length;
- after the call the field decodes to the region the layout chose, the copy, whatever the host
  left in the pointer: the pointer is representation (ADR 0130's test), never data;
- the copy's length is unchanged, len(read) = n, because the host writes the bytes the field
  points to and the length is the table's header, outside the struct.

## What was built

1. **The layout** (`emit/layout.go`): a field whose set is a table of bytes is C's `char *` (an
   `Elems` leaf); `= len(m)` folds, m a table field of the same struct (refused otherwise), a
   `LenLeaf` with the field's C type.
2. **The copy and its claim** (`core/outcell.go`, `tableCopy`): a struct cell's table leaf is the
   copy, its length `(#req #claim "len(m)" C-type (len t))`; the cells form carries each
   determined length's set (`lens`).
3. **Its storage** (`ir/typing.go`, `ir/final.go`): the copy is typed by the field's set, as a C
   parameter's table is, and the copy and the table read back are one class of Theorem D′, so both
   are bytes.
4. **The printer** (`ir/llvm/structcell.go`): the copy's bytes t + 8 stored at the field, its
   length loaded from its header and stored truncated at the determined field, the table read
   back as the reference's copy.
5. **The fact** (`emit/content.go`, `assumeTableField`): len(x) = n for a table leaf read back, or
   len(x) = len(c) where the copy is let-bound to c, read off the reference's term.
6. **Declarations**: `MENUITEMINFOA` and `GetMenuItemInfoA` (winuser.h), `OPENFILENAMEA`,
   `GetOpenFileNameA` and `GetSaveFileNameA` (commdlg.h, `pack(ILP32 : 1)`), their layouts checked
   against clang on both triples by `TestAStructsLayoutIsTheCCompilers`, which reads every declared
   struct.
7. **Tests** (`cmd/build/tablefield_test.go`):
   - `TestATableFieldIsCopiedWithItsStruct`: a menu item's text, `Open`, read back on both
     triples, 64 bytes long, and the program's own table still 0. Its faults: the table passed
     uncopied (the program's table changes), the copy laid out at the word (`Open` read as one
     element, 1852141647), `cch` unwritten (no text) and with it the table read through the field's
     pointer (a crash), the length forgotten at the read (refused).
   - `TestADeterminedLengthIsClaimed`: a table of 2·`GetLastError()` + 1 bytes refused naming
     `len(dwTypeData)`; unclaimed, it builds.
   - `TestOpenFileNameIsTheHosts`: with `OFN_ENABLETEMPLATEHANDLE` and no template,
     `GetOpenFileNameA` fails before any dialog and past the size check, CDERR_LOCKRESFAILURE (8),
     on both triples, the buffer back at 260; with `lStructSize` unwritten, CDERR_STRUCTSIZE (1).
     On ILP32 the struct's natural layout is its packed one, 76 bytes, its two WORDs filling one
     word, so the natural-layout fault is no witness for it. The dialog itself needs a person.
8. **The book**: §19.5 shows the refusal, then the menu item's text on both triples, and the
   declaration; "What is not here" names the filter, the optional strings and forms 2 and 3.

## What failed first

- **The text came back as one number**, 1852141647 = 0x6E65704F, `Open` read as a 64-bit element:
  the table read back was typed by its record's set as `Int`'s word, and nothing made the copy and
  the read one storage. A table field is now typed by its field and joined with its copy.
- **The table read back was unknown in length**, so `t[0]` was refused: the fact is the
  reference's, and was derived nowhere.
- **The table was read through the struct's pointer.** With `cch` 0 GetMenuItemInfoA rewrote
  `dwTypeData`, and the program indexed the host's address and crashed. The derivation said it
  before the build did: the pointer is the layout's, so the table is the copy.
- **A test helper stops on a failed build** (`numbers` is `Fatalf`), which left a planted fault set
  for the next test: every fault is now reset by `defer`.
- **The length fact first fired for any struct leaf** let-bound to a name, a pointer's included;
  it reads the struct's leaf sets now, and only a table's.

## What was not built

- **The filter's set.** The filter is a list of pairs (description, pattern) encoded
  d₁·0·p₁·0·…·0: the free monoid over pairs mapped into bytes by a homomorphism, injective exactly
  when every component is non-empty and NUL-free. Its image is a regular language (no NUL first, no
  two NULs together, a NUL last, their number even), recognized by a finite monoid, as `nulfree`
  is ν's kernel (ADR 0091) and valid UTF-8 its monoid's (ADR 0112). So the filter is one more
  string set decided by a homomorphism, not a list of C strings as ADR 0091 had it. Next.
- **`Option(String)`** (ADR 0136 item 4): `lpstrTitle`, `lpstrInitialDir`, `lpstrDefExt` are NULL,
  each `= 0`, until it is built; NULL is the API's default for each.
- **The copy's release.** OCellRef lets its arguments escape and OCellGet's result is owned by
  nobody, so the copy leaks, one region per call, never a use after free (ADR 0096). The rule is a
  move into the cell and back, the read the copy's one owner.
- **The path into a `String`.** `GetOpenFileNameA` writes the path in the ANSI code page, UTF-8
  under the program's manifest; taking it into a `String` is ADR 0091's C string into ours, with
  GetWindowTextA's, not built.
- **Forms 2 and 3**, a nested record by pointer and an inline array.

## Paid and bought

| | |
|---|---|
| compile time | §19.5's menu program 261–278 ms warm and serial on windows, 259–262 on windows32, beside PtInRect's 245–254: a struct cell and a copy, no measurable cost; the full check noted 1.16× the baseline's median (not judged; a `-timing` run on a quiet machine is owed, as after nested-2026-11-24; made: [timing-2026-11-25](timing-2026-11-25.md), 1.08×, nothing slower) |
| run time | one copy of the table per call, the bytes of its length (16 to 260 here); not measured against a hand-written C call, which writes the buffer in place |
| code size, emitted text changed | none: the emission step byte-identical on 852 runs (12,652 of 12,706 operations, 1,599 of 1,901 loops, unchanged); the menu program 2,915 lines of LLVM IR on windows |
| proofs | one obligation per determined length, decided at the call |
| refusals changed | `= len(m)`, refused at the layout since ADR 0128, now built; a table field, refused as no C scalar, now a field |
| compiler lines | 311 added, 23 removed in `core`, `emit`, `ir`; 167 of test |
| language lines | 51 in `targets/win32` (two structs, three functions) |
| a rule made less general | none |
| host surveys | Win32's lower bound, callable by structs the target declares, 4413 → 4414 and callable and linking 3782 → 3783 (MENUITEMINFOA), both still 35.7% and 30.6%; GetOpenFileNameA and GetSaveFileNameA declared `inout` from their page, their SDK prototype bare of SAL, named as the model's one exception (`TestTheSurveysModelCallsWhatTheTargetDeclares`) |
| owed | the copy's release; the refusal's message quotes the record literal's internal binder (the book's finding 129) |

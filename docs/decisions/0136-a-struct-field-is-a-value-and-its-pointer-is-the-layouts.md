# 0136 — A struct's field is a value, and a pointer in it is the layout's, written as C writes it

Date: 2026-11-19
Status: Accepted (hamza, 2026-11-19: "let's try to derive it from our memory model, see where it
lands"; the derivation decides it, CLAUDE.md's rule). Settles TinyRetroPad's four remaining struct
walls (assessment-2026-11-18 §4), extends [ADR 0128](0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md)'s
layout and [ADR 0131](0131-an-out-parameter-is-a-result.md)'s C notation to it. **Item 1 built**
(2026-11-24, [tablefield](../../gauntlet/results/tablefield-2026-11-24.md)); **item 4 built** by
[ADR 0164](0164-an-option-at-a-pointer-field-is-a-niche-at-null.md) (2026-11-24,
[optfield](../../gauntlet/results/optfield-2026-11-24.md)), a handle's Option with it; **item 3 built**
(2026-11-29, [inlinearray](../../gauntlet/results/inlinearray-2026-11-29.md)); **item 2 built** (2026-11-29,
[byaddress](../../gauntlet/results/byaddress-2026-11-29.md)).

## Context

Four struct shapes were open: a buffer and its length in a struct (OPENFILENAMEA's `lpstrFile`,
`nMaxFile`), a nested record by pointer (CHOOSEFONTW's `lpLogFont`), an inline array (PAINTSTRUCT's
`BYTE rgbReserved[32]`), and an optional C string (DOCINFOA's `lpszOutput`, NULL or a string).

## The derivation, from the memory model

- **A record is a value, and a place is not** (ADR 0049, 0084, 0135): a set ranges over values, and a
  cell or a buffer is a place. So no record field holds a linear buffer. A **table**, though, is a
  value, and a record may have a table field.
- **A host writes a struct through a reference to a fresh copy of its encoding** (ADR 0048, 0130): an
  `_Inout_` struct is a cell, `o ∈ T inout`, its whole encoding copied out and read back, every leaf
  and every region its pointers name included.
- **A pointer is representation** (ADR 0130's test): the program observes the value it points to,
  never the address. So where C's struct holds a pointer, the record holds the value and the layout
  holds the pointer, written as C writes it (ADR 0131).
- **NULL is the absent value** (pointers-research §15: no null address; `Option`, with a niche).

## Decision

1. **A buffer in a struct is a table field.** OPENFILENAMEA's record has
   `lpstrFile ∈ Array(0..255)`, and its layout `nMaxFile = len(lpstrFile)`, Theorem F's decided
   determined length. The call passes the struct `inout`, and the host's writes into the copy's table
   come back with the struct. The question "how is a record field holding a linear buffer spelled"
   dissolves: it holds a table, a value, copied as the struct's encoding is.
2. **A nested record by pointer is the nested record's value**, its pointer the layout's:
   `repr CHOOSEFONTW c(…, &lpLogFont, …)`, `&` as ADR 0131 writes an address. The layout points the
   field at a fresh copy of the nested record's encoding, which comes back with the struct when it is
   `inout`.
3. **An inline array is a table field of its length**, the layout writing C's declarator:
   `repr PAINTSTRUCT c(…, rgbReserved[32])`, and the record `rgbReserved ∈ {t ∈ Array(0..255) : len(t) = 32}`.
   Its 32 bytes are the struct's own leaves, carried by `BeginPaint`'s result to `EndPaint`'s `&ps`.
   Since 2027-01-01 of any C type's elements, and of records with a layout, as item 1's are ([inlinearray](../../gauntlet/results/inlinearray-2027-01-01.md)).
4. **An optional C string is `Option(String)`**, `'none` the null pointer, a niche, and `'some(s)`
   s's bytes under `nulfree(s)` (ADR 0091): DOCINFOA's `lpszOutput ∈ Option(String)`.

## Built (item 1, 2026-11-24)

What building it decided, each a consequence of the derivation above:
- **The copy is the language's own**, alloc(table(n, k ↦ t[k])), so the IR places its storage and
  its release is the release pass's; it is typed by the field's set, the copy and the table read
  back one class (Theorem D′), as a C parameter's table is.
- **The determined length is claimed in its C type**: the copy's n is (#req … "len(m)" DWORD
  (len t)), an obligation decided at the call. The encoding is defined only there.
- **The table read back is the copy, not the field's pointer.** The pointer is representation, so
  the program observes the region the layout chose; a host may rewrite the field (GetMenuItemInfoA
  with `cch` 0 does), and a read through it handed the program the host's address.
- **Its length is the copy's**, a fact derived from the reference's term: the host writes the
  bytes, and the length is the table's header, outside the struct.
- **The copy is released** (2026-11-25, [fieldfree](../../gauntlet/results/fieldfree-2026-11-25.md)):
  moved into the cell at the reference and out at the cell's one read of that leaf, so the read is the
  copy's one owner and the release pass frees it after its last use; a loop of 100,000 calls with a
  4 KiB field peaked at 772 MB, and now at 4–6 MB.

## Why not

- **A linear buffer as a record field** (`lpstrFile ∈ Array(0..255) linear` in a record): a place
  inside a value, which the memory model has no meaning for; ADR 0135's reason one level down.
- **The buffer as a separate parameter, the field filled by the call**: possible, and it avoids the
  copy. But the copy is the struct's own semantics (ADR 0048), MAX_PATH bytes, and this keeps one
  declaration form for every struct field. Measured if a program pays for the copy.
- **An opaque field for PAINTSTRUCT's bytes**: a new determined kind, where a table field is already
  a value the layout can carry.
- **`= 0` for an optional string**: makes the declaration less general. (OPENFILENAMEA declares its
  filter and optional strings `= 0` until items 4 and the filter's set are built, the first step
  of TinyRetroPad's dialogs: NULL is the API's own default for each.)
- **The table read back through the struct's pointer field** (built first, 2026-11-24): the
  pointer is the layout's, and the host may rewrite it; `PlantTableFieldPointerRead` restores it
  and the program crashes.

## Consequences

- Two layout notations from C, `&f` and `f[N]`, beside `= size`, `= 0` and `= len(m)`.
- FINDREPLACEA is not settled here: FindTextA keeps the struct past the call, which is P4's protocol
  of views (pointers-research §14.18), and waits on its own decision.

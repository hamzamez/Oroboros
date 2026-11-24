# 0164 — An Option at a pointer field is a niche at NULL: a section written, a retraction read

Date: 2026-11-24
Status: Accepted (hamza, 2026-11-24: "go ahead. always mathematical and algebraic, and where the algebra
points to something better, don't ignore it", on ADR 0136 item 4). Builds
[ADR 0136](0136-a-struct-field-is-a-value-and-its-pointer-is-the-layouts.md) item 4, `Option(String)`,
and with the same construction the struct field [ADR 0146](0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md)
left owed, `Option(K)`. Built ([optfield](../../gauntlet/results/optfield-2026-11-24.md)).

## Context

OPENFILENAMEA's owner window, starting folder, title and default extension may each be NULL, the
system's default. ADR 0136 decided `Option(String)` with NULL its niche, and ADR 0146 decided an
`Option(K)` at a C call's argument and result; a struct field of either was not built, and every
handle field so far was declared `ptr` "until ADR 0136's Option(K) fields".

## The derivation

1. **Option(X) = 1 + X**, and at a C pointer field X's encoding e : X → ptr is never NULL: a C
   string's bytes are s + 8 (llvm.md §4), a list of C strings is a string, and a handle's failure is
   NULL by its declaration's niche (ADR 0146). So e extends to 1 + X by the one point it misses.
2. **The section and the retraction.** s(none) = NULL, s(some(x)) = e(x); r(NULL) = none,
   r(p) = some(p). Then **r ∘ s = id** on 1 + X, exactly because NULL ∉ e(X): the niche is what
   makes the pair a section–retraction pair, as ADR 0040's retraction is at a result. One
   construction for every X with a non-null pointer encoding, a string or a handle alike.
3. **A `const char *` is never read back.** `LPCSTR` is the host's promise not to write through the
   pointer, so after an `inout` call an Option(String) field is the value written (ADR 0163's rule
   for a const field): s alone, no r, and no C string into ours needed.
4. **A handle field is read back by r.** The host may write it: SHELLEXECUTEINFOA's `hProcess` is
   "out, valid when SEE_MASK_NOCLOSEPROCESS specified", and NULL otherwise, none.
5. **A leaf's value in the region is its C value.** The record's set is 1 + X; the struct's bytes
   hold s's pointer. So the leaf the IR reads is typed X for a kind and `ptr` for a string, and r
   makes the record's value from it: the record set is the program's, the C type the layout's
   (ADR 0128's two statements of a struct, here at a leaf).
6. **The retraction is one value with a computed tag** (amended 2026-11-24, the sweep,
   [optsweep](../../gauntlet/results/optsweep-2026-11-24.md)). A variant is its tag and its slots
   (ADR 0042), so r(h) = ⟨if NULL?(h) then none's tag else some's tag, h⟩, a single tuple, and not
   `if NULL?(h) then none else some(h)`, a conditional whose value is a sum. Case-of-case pushes
   every elimination of the record into both branches of such a conditional, and MENUITEMINFOA's four
   handle fields took §19.5's menu program, everything inlined, from 102 thousand reduction steps
   to 1.31 million; with the tag computed, 102 thousand. The section is a conditional too, but of
   two pointers, which nothing eliminates.
7. **A record's component may be a sum.** `record { hwnd ∈ Option(windef.HWND) }` was refused: a
   component was read as a type name, and an applied sum is a type term. A record is a product, and
   a product of sets has any set as a factor; only a product factor is flattened (data.md §4).

## Decision

1. At a C struct's field, `Option(X)` with X `String` or a pointer kind is a pointer: written by
   the section, none NULL and some(x) x's pointer, an Option(String)'s string claimed `nulfree`;
   read back by the retraction, NULL none, where X is a kind; an Option(String) not read back.
2. The leaf the IR reads is the C value's type (`core.CLeafType`).
3. A record's component may be an applied sum.
4. OPENFILENAMEA's `hwndOwner ∈ Option(windef.HWND)`, `lpstrInitialDir`, `lpstrTitle`,
   `lpstrDefExt ∈ Option(String)`; SHELLEXECUTEINFOA and ShellExecuteExA, WaitForSingleObject and
   GetExitCodeProcess declared.

## Why not

- **`= 0` for an optional string** (ADR 0136's own Why not): the declaration less general, the
  title never settable.
- **The empty string as NULL**: `""` and NULL differ to the host (an empty title against the
  default one), and the language has no reason to identify them; 1 + X keeps both.
- **`ptr` for a handle field, as before**: a program then writes `llvm.null()`, a representation,
  where it means "no window", and reads back an address it can pass anywhere a pointer goes; the
  Option says what the program observes (ADR 0130's test).
- **Reading an Option(String) back**: a C string into ours, which a `const` field never needs.

## Consequences

- **Swept** (2026-11-24, [optsweep](../../gauntlet/results/optsweep-2026-11-24.md)): WNDCLASSA's
  instance, icon, cursor and brush, MSG's window, PRINTDLGA's owner, device mode and names and
  context, SHFILEOPSTRUCTA's window and MENUITEMINFOA's submenu and bitmaps are `Option(K)`, HBITMAP
  declared; an `_In_` struct's copy takes the section as a cell does.
- **Not built, the same construction's next cases**: an Option of a struct at a `const T*`
  argument (CreateFileA's security attributes, still `ptr`); a brush or a system colour,
  `(HBRUSH)(COLOR_WINDOW + 1)`, a sum whose encoding is injective because no handle lies in the
  first page; an Option of a table field. Each waits on a program.

# A struct inside a struct, by its address

2026-11-29, the order's item 5: ADR 0136 item 2, `repr HDLAYOUT c(&prc, &pwpos)`, decided 2026-11-19 and waiting for a program.
The program is the one found on 2026-11-29 when hamza asked for examples: `HDM_LAYOUT`, a header control asked for its place.

## The algebra

A record is a value and a pointer is representation (ADR 0136's derivation), so the record holds the nested record. What was
open is where the nested encoding lies. **In the same region.** An encoding of a struct is a function of the record into a
region of N bytes; a struct that holds another's address has an encoding into N + Σ Nᵢ bytes, the nested structs after it,
each at the first offset its alignment takes, with the pointer fields the addresses of those offsets. Then:

- a nested leaf is a leaf at an offset, so writing, reading back, a determined length and a table field inside it are the
  struct's own rules at another base, and nothing new is said of any of them;
- the pointer is the layout's: what comes back is read where the layout put it, never through the field, which a host may
  rewrite (a table field's rule, ADR 0136 item 1);
- the region is the call's, so a nested struct's lifetime is the struct's, and no address leaves.

A separate region per nested struct says the same with one more allocation, and a leaf of two kinds. `N` stays C's `sizeof`,
so `= size` and the layout's check against clang are of the struct alone.

## What was built

`&l` in a `repr`; `StructLayout.Extent` and `.Ptrs`; the printer's region and its pointers, in a fresh cell too. Declarations,
checked against their prototypes: `WINDOWPOS`, and `commctrl.h`'s `INITCOMMONCONTROLSEX`, `InitCommonControlsEx`, `HDLAYOUT`
and the member `HDM_LAYOUT`; their layouts against clang on both triples. `examples/native/header-win.oro`: 0 0 200 1 100 on
both triples, at the first run. Chapter 19 §19.5.

## What failed first

`InitCommonControls()`, a C function with no parameter and no result, is not callable by the survey's model, so the
hand declaration had no prototype to agree with; `InitCommonControlsEx` is the one the documentation recommends, and is.
The first build of the compiler's own `build` for this step was deleted from the scratchpad between two commands, by the
machine's antivirus I suppose; it was built again under another name.

## The faults

Laid out in the struct itself: clang refuses the size, and the host reads the rectangle's numbers as addresses. The pointers
left null: the host writes nothing that comes back.

## Not built

A nested struct whose pointer may be NULL (`CreateFileA`'s security attributes), an `Option` at the pointer, the niche it
already has. TinyRetroPad's `ChooseFontA` is a dialog a person answers, so it is not a test's program.

## Paid and bought

| | |
|---|---|
| bought | a C struct holding another's address, read and written by the host |
| emitted text | unchanged on every program; `header-win.oro` added, refused on three targets |
| proofs | 14,687 of 14,739 and 1,970 of 2,270: the program's 10 and 5, all proven |
| refusals | none of the corpus changed |
| host APIs | one more Win32 function callable by the survey: 3,807 → 3,808 of 12,377 callable and linkable (30.8%), 4,438 → 4,439 callable (35.9%) |
| compiler | 60 lines, 55 of tests |
| language | 45 lines, the program; 5 declarations |
| compile time | 0.94× the baseline, noted and not judged |
| run time | one store a pointer field |
| less general | nothing |

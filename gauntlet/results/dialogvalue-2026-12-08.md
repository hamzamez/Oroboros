# A dialog as a value (2026-12-08)

[assessment-2026-12-07](../../docs/assessment-2026-12-07.md) item 8, decided by hamza on 2026-12-07 on
[dialog-research](../../docs/dialog-research.md) §6: "B, with both recommendations". `windows/dialog`'s `box` over a record
whose controls the library's functions make, a font an `Option`, the encoder the target's, `DialogBoxIndirectParamA` the
target's own.

## The algebra

A dialog is a record and its controls a word in the free monoid over controls. What Windows reads is the template,
enc : DIALOG → 𝔹\*: DLGTEMPLATE, the title, the font where there is one, then each DLGITEMTEMPLATE from a multiple of four, so
enc(c₁ ⋯ cₙ) is the header's bytes then each enc(cᵢ) aligned, a homomorphism but for the alignment, the header saying n. Its
texts are UTF-16, each ended by a 0, whatever the A in the function's name says: a String's scalars, read from its UTF-8, one
unit below 2¹⁶ and a surrogate pair above. A program has the record, as it has a String; the target has enc and the bytes,
and Windows, which reads as many controls as the bytes promise, is handed none a program wrote.

The header's two traps are claims on `style`, decided at the call: DS_SETFONT (64) is the encoder's, set exactly where a font
is given, and 0xFFFF0001 is DLGTEMPLATEEX's mark. The encoder takes two passes, the length then the bytes; that the second ends
where the first said is a relation between two loops' sums the decision does not state, so the encoder checks it and stops
the program where they differ (it caught this step's own first defect, below), and a template past the longest table the
address space holds (`os.max_len`) stops it too.

## What was built

- `targets/win32/dialog.oro`, the module `windows/dialog`: the sets CONTROL, FONT and DIALOG; `button`, `default`, `check`,
  `edit`, `number`, `label` (the control's class by atom and its style from winuser.h, each a visible child); `modal(title, cx,
  cy, items)`, TinyRetroPad's style, a font given by `with { font : 'some(…) }`; `template(d)`, enc; `box(d, owner, proc)`.
- `DialogBoxIndirectParamA` no longer `pub` in `windows/winuser` (target-files.md §1d): `windows/dialog` calls it, a program
  naming it is refused.
- TinyRetroPad's Go To (`examples/trp/goto.oro`) is `dialog.modal("Go To", 150, 46, array { dialog.number(id_line, …),
  dialog.default(id_ok, "OK", …) })`, its 48 hand-written words gone; `examples/trp/dialogbytes.oro` shows they are the same.

## What failed first

The first template was 92 bytes where TinyRetroPad's is 96: the header's fixed part is 22 bytes (the menu and class words
included) and the length pass said 18, so the buffer was four bytes short and the guarded writes dropped the last control's
end silently. The bytes witness found it; the end-of-encoding check now stops a program where the two passes differ. Then the
allocation's size was unbounded on windows32 (texts of any length), the research's §4.3: bounded by `os.max_len`.

## Witness

`cmd/build/dialog_test.go`, **TestADialogIsAValue**, on both triples: Go To's template is TinyRetroPad's 96 bytes; a font and a
title of `Ä 😀` encode as style | 64, the units 0xC4, 0x20, 0xD83D, 0xDE00, 0, the size 9 and the face; a style setting
DS_SETFONT and DLGTEMPLATEEX's mark are refused by their claims; a program naming the raw call is refused. The dialog run is
`TestTinyRetroPadsGoTo`, now through `box`, its answers as before (37, 0, 0), and its changed text a height past a SHORT.
No planted fault in Go: the encoder is J in the target, and its two defects above are what the bytes witness refuses.

## Paid and bought

- **Code size**: TinyRetroPad 30,208 → **33,280** bytes on windows: the encoder runs when the dialog opens, where the
  hand-written template was 96 bytes of data; `evalsize.txt` raised to it, this the result that says why. enc of a constant
  dialog is a constant, as a literal list of C strings was (cstringconst); staging runs no loop, so it is computed at run time.
  The general question, a loop whose state stays static run by staging, is set aside for hamza (set-aside-2026-12-08 §4).
- **Run time**: one encoding per dialog opened, a few hundred operations; not measured.
- **Emitted text**: TinyRetroPad's on both windows triples; `dialogbytes` new.
- **Proofs**: the encoder's operations and loops proven where it is compiled; the corpus 5,613 of 5,615 operations and 1,221 of 1,308 loops (dialogbytes new, TinyRetroPad with the encoder).
- **Language**: none; a target module. Win32's surface: one function less in a program's reach, a module more.
- **Lines**: the module 190; the test 75; goto.oro 13 fewer.

## Not built

- The two passes' agreement as a proof instead of a check: a relational invariant between two loops (a product program).
- Controls of other classes by atom (a list box, a combo box) have no function yet; a CONTROL record written whole reaches them.
- The research's form D, a block that adds controls, waits for formers.

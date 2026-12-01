# Six more of TinyRetroPad's modules in J: 2026-12-01

The plan's item 3 (assessment-2026-11-30 §5): `examples/trp/document.oro` (ParseStartupFile, NewFile, SaveFile, MaybeSaveChanges, InsertTimeDate,
ToggleWrap; trpad.asm 449–560, 619–741, 1708–1790), `status.oro` (UpdateStatus, 1110–1167), `font.oro` (ChooseFontDlg, 745–827) and `printing.oro`
(PrintDoc, 982–1108), `menus.oro` (CreateNotepadMenus and ShowContextMenu, 1325–1611) and `goto.oro` (GoToProc and GoToDlg, 1231–1320). With dialogs, file, find and title,
ten of its modules. What is left is Page Setup, and the window procedure over all of them.

## 1. The algebra

- **A document is (path, dirty), and a command is an arrow of 1 + _'s Kleisli category**: what it answers is the next document or none, and none
  leaves the caller's as it was. TinyRetroPad's are procedures over two globals, and its MaybeSaveChanges goes on to drop the text when the
  save failed; here a save that does not write every byte is none.
- **A caret is an index, a line a block of the indices' partition**, so (line, column) = (ℓ(k), k − first(ℓ(k))). The text is a word of the free
  monoid, its numbers numerals, where TinyRetroPad's is a format nothing checks.
- **A font is a map** LOGFONTA × points → CHARFORMATA, pure, so it is said once and tested without its dialog.
- **A document's pages are the orbit of `next`**, 0, next(0), …, and it ends where `next` is above its argument. No host promises that, so
  the module asks it of each page; TinyRetroPad's loop does not end where a page takes nothing.
- **A dialog is a function 1 → 1 + ℕ that Windows runs**: its procedure a λ the call applies (`ordered`, ADR 0192), EndDialog's value its answer, its
  template a table of bytes. The test's own λ types into it and presses OK as it begins, so no person is asked; it ran at the first run on both triples.
- **A menu is data**, a table of (command, text), and Windows' object its image under one fold. TinyRetroPad's is 190 lines of calls, one an entry.

## 2. What it met, and each law

| refused | the law |
|---|---|
| a path that a definition with a `where` answers, at CreateFileA: "a `String` is text" | **a mark's value is its body's** (ADR 0028), for the type checker too: it read nothing inside one, so a value under an obligation had no type, and a C parameter took it for a string (the book's 203) |
| `"Ln " ++ decimal(l)` at SetWindowTextA | **ν and λ of a numeral**: `decimal(n)` is a word of {−, 0, …, 9}⁺, so it holds no NUL and is not empty, whatever n is (the book's 204) |
| `where len(lf.lfFaceName) == 32` of a record parameter, at every call | **the binder decides what a.b is** (ADR 0128 item 3), in a claim as in a body: a header's `p.t` was a free name, owed by every call and proven by none, and assumed in the body of nothing (the book's 202) |
| a claim of a nested field, `p.q.y > p.x` | a projection of a record written out is its component, in a mark's condition too |
| a loop over a table of (command, text): "an operand is [−∞, +∞]" | **Π preserves products**, [0, n) → A × B ≅ ([0, n) → A) × ([0, n) → B): a literal table of tuples of two sorts is two tables. It was interleaved into one, a string beside an integer, which no host has (products.md §4 had the theorem, and only the other form built; the book's 205) |
| an entry of it at a host's parameter, 0..2^64−1 | **a mark is decided on the flattened residual**, an isomorphic term, ranges as element claims already were (ADR 0170): where only that lowers, the IR had decided nothing |
| a record that a definition with a `where` answers, given to a host's struct | **an obligation at an argument stands around the call**, p(φ ⊢ v) = φ ⊢ p(v) |

## 3. What failed first

- `case answer { id_cancel -> …; id_no -> … }`: a name in a pattern binds, so the second arm is dead, and the compiler says so.
- The page of no width printed thirteen pages of one line each, and the module's comment said none: the test was written from the comment.
- The module's first status line held numerals of any size on x86_64, EM_EXLINEFROMCHAR's LRESULT being 64 bits: it is asked to be a line.
- A control that widened a loop's bound past its buffer was accepted, rightly: inlined at that call, the line's length bounds it.

- **A false control was accepted**, a line's index past a LONG at ExSetSel: no field of a struct was claimed
  ([structleaf](structleaf-2026-12-01.md)), and one of that step's refusals was then proven, falsely ([exactcomb](exactcomb-2026-12-01.md)).

## 4. Open

**A refusal inside a program with formulas in scope takes tens of seconds**, two of the module's controls among them (40 s and more, against 2 s for the
program itself): the logic's search runs to its bound for each obligation it cannot prove, with every `ensure` of the program a conjunct. They
are left out of the test. The proven programs do not pay it.

## 5. Faults

`emit.PlantMarkUntyped` (`TestTinyRetroPadsDocument`), `emit.PlantNumeralOpaque` (`TestTinyRetroPadsStatusLine`), `core.PlantProductsMarkKept`
(`TestTinyRetroPadsFont`), `emit.PlantMixedTupleInterleaved` and `ir.PlantRangesUnflattened` (`TestTinyRetroPadsMenus`), `core.PlantClaimsFieldName` and `core.PlantClaimsFieldStuck` (`TestAClaimReadsARecordsField`, six positions, each true claim
with the false one beside it). The modules' claims, each falsified and refused, and their answers on both triples.

## 6. Declarations

`GetDateDefaultA` and `GetTimeDefaultA` (members of GetDateFormatA and GetTimeFormatA at a NULL format, ADR 0141), `SetTargetWidth`, `SetCharFormat`,
`GetCharFormat`, `FormatRange` and `FormatRangeDone` (members of SendMessageA), `StartDocA`, `ChooseFontA`, `GetDC`, `ReleaseDC`, `AppendPopupA` (AppendMenuA's member at MF_POPUP), `DialogBoxIndirectParamA` with `DLGPROC`; `CHARFORMATA`,
`DOCINFOA` and `CHOOSEFONTA`.

## Not built

The font and the print dialogs are not opened by a test: a person answers them. `lpszOutput` names a file where a program gives one, and no printer is asked.

## Paid and bought

| | |
|---|---|
| bought | six modules, 520 lines of the language; three laws a claim was missing, one of tables |
| refusals | fewer; none added but a false claim on a record's field, which was assumed of nothing |
| proofs | the corpus's unchanged, 14,770 of 14,822 operations and 2,119 of 2,431 loops; 24 runs new |
| emitted text | the corpus's unchanged |
| compiler | about 260 lines |

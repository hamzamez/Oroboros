# TinyRetroPad in J: 2026-12-01

The plan's item 3 (assessment-2026-11-30 §5): `examples/trp/window.oro`, the window's procedure over the ten modules, Page Setup and the relayout, and
`examples/trp/trp.oro`, MainEntry and the messages' loop (trpad.asm 1172–1230, 1793–2660). **The whole program is in the language**, twelve modules
and 1,095 lines, on both triples: it opens the file its command line names, edits it, saves it, and ends at code 0.

## 1. The algebra

- **A window is a Mealy machine over its messages**, M × State → State × LRESULT, `step` its transition, the state a cell the procedure writes in
  place ([ADR 0199](../../docs/decisions/0199-a-window-keeps-what-its-scope-could-and-a-definition-lent-it-is-specialized.md)).
- **The state is a product**: the edit control, the bar and the find dialog, `Option`s, since each is there only between two messages; the document
  (path, dirty); two flags. TinyRetroPad's is twenty globals, each read whether it is set or not.
- **A command is an arrow of 1 + _'s Kleisli category** over the document, so a save that fails, or a dialog cancelled, leaves it.
- **A key is a partial function to commands**, and a command one message, whoever sends it: a menu, a key, the system menu.

## 2. What it met, and each law

| refused | the law |
|---|---|
| a state holding an Option, and a table | items 1 and 2 of ADR 0199: the section and the retraction at NULL; [0, N) → V ≅ Vᴺ |
| the whole procedure, past the reduction's limit | item 4: a slot is a static value, so a definition lent it is specialized to it and kept |
| `if f(x) { … }`, f kept and with a `where`: no normal form | **a kept call is marked once** (the book's 211). Reduced again it was marked again, and `if`, and an application's operator, peel a mark and reduce what stood under it. Every such program was inlined whole, in silence, since ADR 0113 |
| a kept call of an argument with an effect | bound, f(e) = let x = e in f(x): its mark read no name, so it was false, and the definition inlined |
| `where len(t) == cap` of a kept definition | a formula's constant is its value: no reduction reads a header's formula, so `cap` was an atom |
| a definition that gives its byte table to a host and reads none of it | a parameter's sort is its declared set's, and it chooses a C string's variant |
| `if c { f() } else { () }`, f kept and answering `()` | a kept definition's unit is the unit, where its call was typed by the IR's 0 |
| a rule at a host's argument, in a kept definition, a callback's body, a claim | its extension (ADR 0176), as in the program: three paths lowered it as it was |
| (rc.bottom & 65535)·65536 at an LPARAM on i686 | refused, rightly: a word of 2³² − 1 is no LONG. 15 bits are the height |

## 3. What failed first

- `l % 65536` of a message's lParam was refused, rightly: `%` is the remainder, and an LPARAM has a sign. `l & 65535` is what a client's width is.
- `fn path_of(s ∈ State inout) … ensure …`: an `ensure` decided on a body that reads a place's component does not know its labels. The module's takes the
  table. (Open.)
- The first patch made `if` keep its condition, and the same loop was found at an application's operator: the law is the call's, and is stated there once.
- A state written by a definition inlined was read and written whole: the place's read had become a `let` before the place was known, and the
  component's write was not seen in it.
- The first run of the whole program showed no title: the harness asked before the window was there.

## 4. What is not built, and the wall

**A notification's lParam is a pointer to the sender's memory**, lent to the message: `NMHDR* ↦ nm`. ADR 0191 states what a *call* is lent; a callback's own
arguments have no such formula, and the language has no read of it. TinyRetroPad reads two fields there. The module does without: a right click is
WM_PARENTNOTIFY's, and a moved caret is any WM_NOTIFY, which the mask it sets makes EN_SELCHANGE's alone. For hamza, with its program when one needs it.

An `ensure` of a definition lent a record (§3); a definition whose formula names its place is not specialized.

Where it differs from TinyRetroPad is in the module's header. Its two optional features, off in TinyRetroPad's own build, are not written.

## 5. Faults

`core.PlantSlotNoTable`, `PlantKeptTableShared` (a table read as the state's own memory: wrong answers), `PlantSlotReadWhole`, `PlantSlotInlined`;
`PlantKeptMarkedAgain`, `PlantKeptImpureRefused`, `emit.PlantKeptUnitIsZero`, `PlantCStrParamUnread`, `ir.PlantKeptConstantUnread`,
`PlantClaimRuleLeft`. The tests are `TestAWindowKeepsATable`, `TestAStatesComponentIsReadAlone`, `TestAKeptCallIsTested`, and
`TestTinyRetroPadsWindow`: twenty answers of the window's commands on both triples, and the program itself, run on a file and closed.

## Paid and bought

| | |
|---|---|
| bought | TinyRetroPad, whole, in the language; a window's state of Options and tables; definitions kept that were inlined |
| compile time | `trp.oro` 5.7 s, 28 s inlined |
| code size | trp.exe 78 KB; TinyRetroPad's own, packed by Crinkler, is 2,476 bytes (its README) and loads the same DLLs |
| proofs | 14,881 of 14,933 operations (14,770 of 14,822 before) and 2,150 of 2,463 loops (2,119 of 2,431): `trp.oro`'s, all its operations and all its loops but the one over its messages, whose end is Windows' |
| emitted text | `wndproc-win` and `find-win`: a component of the state read and written alone, the step a function of its own, its calls' labels. Every other program's unchanged |
| refusals | none new |
| compiler | about 420 lines |
| made less general | a kept call copied without its head's node is marked again, so a pass that rebuilds names costs a mark, never a proof |

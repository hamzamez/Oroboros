# TinyRetroPad's file dialogs in J, and a definition takes a sum (ADR 0165)

Date: 2026-11-24. hamza, 2026-11-24: "go ahead. always mathematical and algebraic, and where the
algebra points to something better, don't ignore it", on PickOpenFile and PickSaveFile
(TinyRetroPad 42f4c6c, trpad.asm 563–613), the first module of plan item 5, after
[optsweep](optsweep-2026-11-24.md).

## The law

Each procedure zeroes an OPENFILENAMEA (19 dwords, 76 bytes: ILP32's size, which our layout derives
for windows32), sets the owner, the filter, the buffer `CmdFile` of MAX_CMD_PATH = 128 bytes and
its size, three flags, and calls the dialog, answering its BOOL. Two points of the algebra:

1. **A dialog is a function into 1 + Path.** The host's answer is (BOOL, buffer), a fallible
   product; composed with ADR 0040's retraction, r(FALSE, _) = none and r(TRUE, b) = some(b):
   `pick_open : 1 → 1 + Path`, `pick_save : Path → 1 + Path`, the argument the initial name.
   **The algebra pointed past TinyRetroPad here.** It keeps the path in one global buffer and
   PickOpenFile clears it before the dialog, so a cancelled Open leaves the open document with no
   file name: CmdFileOpen jumps to CommandDone with `CmdFile` empty, and the next Save asks for a
   name. As a function the old path is never written over, and the caller keeps it on 'none. The
   J module is that function, not the bug.
2. **A sum at a definition's parameter needs no representation** (ADR 0165). The owner is an
   `Option(HWND)`, and the loader refused every definition whose header named a sum parameter, as if
   each were a boundary. A definition is reduced away with its sum; only an entry point is a
   boundary, where a sum parameter would be its tag and slots curried, an ABI not asked for.

## What was built

1. **`examples/trp/dialogs.oro`**: `ofn` builds the record (owner, the one-pair filter, the buffer,
   the flags, every optional string 'none); `open_with` and `save_with` call the dialog on a cell of
   it and answer `'some(o.lpstrFile)` or `'none`; `pick_open` and `pick_save` are TinyRetroPad's,
   at its flags (6148 and 2054), the open one on a fresh 128-byte table of zeros, CmdFile[0] = 0.
2. **A sum parameter** (`core/reduce.go`): refused at an entry point only, saying so; `Option(X)` a
   set where X is (`emit/setname.go`).
3. **Tests**:
   - `TestTinyRetroPadsDialogs` (cmd/build): `open_with` and `save_with`, asked for a template they
     are not given, fail before any window, past the size check (CDERR_LOCKRESFAILURE, 8), and
     answer 'none, on both triples; `pick_open` and `pick_save` build on windows32.
   - `TestADefinitionTakesAnOption`: `f(x ∈ Option(Int), d)` on four targets, 1 31 1 1; the fault
     refusing every sum parameter refuses it; an entry point taking an Option refused naming the
     entry point.
   - `TestTypeArgumentsAreWrittenAndCounted` (core) pinned the old refusal on a definition that is
     no entry point; it now requires that one loaded and the exported one refused.
4. **The book**: §11.10 shows the refusal at an export and the definition inside.

## What failed first

- **`open_with` was refused for its Option parameter**, though no caller outside the program sees
  it; then **`option` was "no set"**, the set-name check reading the language's own sum as a type
  constructor a program declares.
- **The refusal named `first-or` and `option(int)`**, the internal spellings: it now says
  `first_or's parameter x ∈ Option(Int)`.
- **A test pinned the stale refusal** (CLAUDE.md's lesson: read what a test asserts).

## What was not built

- The dialogs shown: they need a person. The module's other half, LoadStartupFile's opening of the
  chosen path, takes the buffer's C string to CreateFileA; GetOpenFileNameA's promise that the
  buffer holds a NUL-terminated path is a host `ensure` not stated yet (ADR 0145's L5, with
  GetWindowTextA's).
- An entry point taking a sum.
- The rest of TinyRetroPad's modules.

## Paid and bought

| | |
|---|---|
| compile time | a program calling `pick_open` then `pick_save` 364–383 ms warm and serial on windows32, beside §19.5's filter program's 301–329 in the same window: two dialogs, each with its struct and its list; the full check noted 1.07× the baseline's median, not judged |
| run time | as TinyRetroPad's: one struct written, one call; the filter's encoding loop, one pair |
| code size, emitted text changed | none for an existing program; the new module on four targets accepted (windows emits no function, no entry point); the two-dialog program 5,390 lines of LLVM IR on windows32 |
| proofs | `len(file) == cap` at each call, the determined `nMaxFile` claimed in its DWORD |
| refusals changed | a definition's sum parameter, refused, now taken; an entry point's refused with its parameter named |
| compiler lines | 20 added, 5 removed in `core`, `emit`; 136 of test |
| language lines | `examples/trp/dialogs.oro`, 59 lines of J for TinyRetroPad's 51 of assembly |
| a rule made less general | none: a rule made more general, a definition's parameter any set |

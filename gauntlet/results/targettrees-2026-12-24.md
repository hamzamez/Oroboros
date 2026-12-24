# A target file's forms are trees

2026-12-24. The rest of [ADR 0220](../../docs/decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md)'s fourth step, after [hostdecl](hostdecl-2026-12-24.md): the model's own forms, `repr`, `realize`, `axiom`, `underlying`, a callback's claim, a layout, and the words of its record.

## What it was

J's reader wrote each such form as a list in the old notation, `(repr (int 0 255) (host "uint8"))`, and the loader took the list apart by its shape. What a form may hold was said twice: by the reader, loosely, and by the loader, whose 43 refusals began "want (repr …)" in a notation nobody writes.

## What it is

A target file is a list of `core.TargetForm`, one constructor a form (`core/targetforms.go`): `ReprForm`, `RealizeForm`, `InclusionForm`, `LengthForm`, `UnderlyingForm`, `LayoutForm`, `SettingForm`, `UseForm`, `PubForm`, beside `HostDecl`, `SetForm` and `ModuleForm`. The reader fills it and refuses what is no such form, at its line and in J; the loader is the homomorphism ADR 0050 says, one arm a constructor.
**The old notation has no reader left in a target file.** What is still a term in one is a set and a formula, which are the language's.

## What changed for a person who writes a target

- A refusal is said in J, with its line: `` `repr shift N`, N from 1 to 63 ``, where it was `want (repr shift N), 1 <= N <= 63`.
- The five words of the old notation that the loader kept to refuse (`int_repr`, `max_len` and the rest) begin no form, and are told so as any other word is. [inventory.md](../../docs/spec/inventory.md) lists four refused words where it had nine.
- `repr 0..255` with a wrong choice says the range it was given.

## Checked

Each of the 12 targets, every primitive, definition and field of its model written out before and after: the same. The 61 tests that write such a form; the inventory's test now reads the reader's own words, its table of settings and its choices of one of several, and found seven words of target files that no table had (`c`, `pack`, `stdcall`, `inout`, `cdecl`, `jump`, `over`; the last three refused).

## What failed first

- Two messages got worse: an empty range `5..1` was "none", and `` repr `map` `` lost the sentence that says what replaced it. The refusals' test, which asks for a reason and not for a refusal, saw both.

## Paid and bought

| | |
|---|---|
| compiler | 200 lines fewer, and 515 with hostdecl: the loader 6,026 lines of 6,690, the reader and its trees 2,277 of 2,128 |
| emitted text, proofs, refused programs | none changed |
| compile time | not measured |
| owed | a target's set names are resolved by `emit/names.go`, 203 lines, and a program's by the trees' rule: one rule, written twice ([not-built](../../docs/decisions/not-built.md)) |

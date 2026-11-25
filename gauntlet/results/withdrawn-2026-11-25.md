# `cdecl` and `jump` withdrawn; `underlying` found in use (ADR 0174)

Date: 2026-11-25. The words audit's second pass, its item 6 (hamza, 2026-11-25: "Agreed to all, go
ahead, always mathematical and algebraic").

## The law

A word is unnecessary when a form already decided states its meaning, or when nothing has its
meaning to state (words-audit.md §6.1). `cdecl` is C's default convention, which every printer
already gives the absence of a word; `jump` was MASM's, and MASM retired.

## What was built

- **`cdecl`** refused at a C call (`call F(…) cdecl`) and at a callback's C signature (`repr Q c(…)
  cdecl`), each message naming the form without it. A callback's signature and a struct's layout
  are both `repr N c(…)`, and the convention's presence had told them apart; now N's kind does: the
  reader remembers each claim `set Q = fn(…)` it reads, and `repr Q c(…)` with no convention is
  Q's C signature at C's default. The Win32 survey writes no convention for a `WINAPIV` function.
- **`jump`** refused in a host clause, naming its retirement; `Prim.Jump`, `JumpForm` and their
  loader removed.
- **`underlying` kept**: the audit's count read `.oro` files, and the Go survey generator writes the
  word into the declarations it generates, which the declaration checker's fourth justified
  difference reads (`fs.FileMode`, `du.oro`). The audit is corrected.
- **Tests**: `TestTwoWordsAreWithdrawn` (emit): the three refusals, each checked for its message,
  and a claim's `repr Q c(x)` read as its signature at C's default.

## What failed first

- **The audit's count**: `underlying` had 0 uses in `.oro` files and is written by a generator. A
  word's uses include the text a generator writes.
- **`cdecl`'s second job**: at a callback's C signature its presence said "signature, not layout".
  Withdrawn alone, `repr Q c(x)` would have been read as a struct's layout.

## Paid and bought

| | |
|---|---|
| compile time, run time | none: no file wrote either word |
| code size, emitted text, proofs | every program byte-identical (876 runs); 12,754 of 12,808 operations, 1,654 of 1,956 loops |
| refusals changed | `cdecl` and `jump` refused, naming what replaced them |
| compiler lines | core +20 (the refusals, the claims remembered), emit −30 (`jump`'s fields and loader); tests 25 |
| documents | ADR 0174; j.md §1.4 and the C call's grammar; llvm.md §6a, §6c; inventory.md; the audit corrected |
| a rule made less general | none |

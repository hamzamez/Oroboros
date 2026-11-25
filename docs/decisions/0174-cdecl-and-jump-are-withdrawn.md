# 0174 — `cdecl` and `jump` are withdrawn; `underlying` is in use

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-25: "Agreed to all, go ahead", on the words audit's second pass,
[words-audit.md](../words-audit.md) §6.5 item 6). Reverses the 2026-11-19 "keep them for now" for two
of its three words. **Built** ([withdrawn](../../gauntlet/results/withdrawn-2026-11-25.md)).

## Context

The words audit's first pass found three words nothing wrote: `cdecl`, `jump` and `underlying`, kept
then (hamza, 2026-11-19). Its second pass found them still unwritten in any `.oro` file and proposed
withdrawing them.

## The derivation

- **`cdecl` is a synonym of its absence.** Every convention but `stdcall` prints as C's default, so
  `call F cdecl` and `call F` are one declaration. At a callback's C signature, `repr Q c(…)
  cdecl`, the convention did one more thing: its presence told a signature from a struct's layout,
  both `repr N c(…)`. But that is decided by N's kind: a claim `set Q = fn(…)` has a signature, a
  record set a layout. So Q's kind says it, and the convention is again only the convention.
- **`jump` has no subject.** It was MASM's branching predicate, and MASM retired (ADR 0080).
- **`underlying` is in use**, which the audit's count missed: it read `.oro` files, and the Go
  survey generator writes `underlying` into the declarations it generates (`jdecl.Underlying`), which
  the declaration checker reads as its fourth justified difference, a hand declaration converting an
  integer to a named host type (`fs.FileMode`, `du.oro`). A word's uses include generated text.

## Decision

1. `cdecl` is refused at a C call and at a callback's C signature, each message naming the form
   without it; a callback claim's `repr Q c(…)` with no convention is its C signature at C's
   default; the Win32 survey writes none for a `WINAPIV` function.
2. `jump` is refused in a host clause, naming its retirement; `Prim.Jump` and its loader go.
3. `underlying` stays.

## Why not

- **Keep them** (2026-11-19): two words a program cannot use for anything, one a second spelling of
  silence and one of a retired backend.
- **Withdraw `underlying` with them** (the audit's proposal): its job, the checker's fourth
  justified difference, is live.

## Consequences

- j.md §1.4 lists `cdecl` and `jump` as read and refused; inventory.md drops `jump`.
- The emitted text is unchanged: no file wrote either word.

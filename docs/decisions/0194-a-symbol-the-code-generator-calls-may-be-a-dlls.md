# 0194 — A symbol the code generator calls may be a DLL's

Date: 2026-11-29
Status: Accepted (hamza, 2026-11-29: "A"). Amends
[0123](0123-a-triples-runtime-is-a-library-in-the-language.md). **Built** 2026-11-29
([sigmart](../../gauntlet/results/sigmart-2026-11-29.md)), with a second symbol computed, `_fltused`, named by every object
that computes with doubles: `ntdll`'s too, and until then no such program linked.

## Context

A function whose frame passes a page calls `__chkstk`, which touches the stack's pages in order, and our programs link no
C runtime. It was recorded as a wall, an assembly routine: it takes its argument in a register and preserves the others,
which no function of the language's can promise.

## Decision

1. **What a triple's code generator calls is the triple's data, and its definition the language's or a DLL's.**
   `__chkstk` is `ntdll`'s on x86-64 and `_chkstk` on i686, named in the import library ADR 0169 already makes.
2. It is in every program's import library, and the linker takes it where a frame needs it.

## Why not

- **Assembly** (`module asm`): ten instructions a triple and the first assembly here, for what the system has. It is the
  fallback if the export fails: as far as I know Microsoft documents the routine and not `ntdll`'s export of it.
- **LLVM's `clang_rt.builtins`**: installed for x86-64; none was found for i686.
- **The check off** (`-mno-stack-arg-probe`): a 600,000-byte frame crashed on both triples; with `ntdll`'s routine it runs.
- **In the language**, as i686's division: impossible, by the convention above.

## Consequences

Seen on one machine, Windows 11 (10.0.26300).

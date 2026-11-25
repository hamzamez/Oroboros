# 0169 — An import library is a function of the program

Date: 2026-11-25
Status: Accepted (hamza, 2026-11-24: "I agree, to both the link and dropping the sdk library, so a
user will not need to download the sdk to compile windows programs. we can still use for the work
because we need to cover the entire windows api eventually, and having the sdk on the machine helps
I suppose", then "plan approved, go ahead", on [assessment-2026-11-24b](../assessment-2026-11-24b.md)
§5 item 5). The second step of plan item 2′, after
[ADR 0167](0167-the-windows-toolchain-is-a-function-of-the-triple.md). Built
([implib](../../gauntlet/results/implib-2026-11-25.md)).

## Context

Since ADR 0167 a windows build read one thing installed besides LLVM: the Windows SDK's `um`
directory, for the import libraries of the DLLs a program calls. A user compiling a windows program
needed the SDK for that alone.

## The derivation

1. **A link resolves the module's undefined symbols**, and for a program that links no C runtime
   (llvm.md §2) those are exactly its `declare dllimport` lines: one per C function it calls,
   written by ir/llvm from the declarations.
2. **An import library is a set of triples (symbol, DLL, export name)**, one per symbol it resolves,
   and nothing else matters to the link. The SDK's `user32.lib` is the set for every export of
   user32; a program needs the subset its module declares.
3. **Each triple is a function of a declaration**: its symbol is `call F`'s F; its DLL is the
   declaration's `lib`, or the target's one `link` library where it has none (kernel32); and on i686,
   where stdcall decorates the symbol F@N and the DLL exports F, N is the bytes its parameters take
   on the stack: 4 for a pointer or an integer of 32 bits or fewer, 8 for a 64-bit integer or a
   double, a struct by value its size rounded up to 4. Each is read off the declared LLVM types.
4. **So the libraries are computed from the emitted module**, one module-definition file per DLL, and
   `llvm-dlltool` makes each library from its file, at the triple's machine (`-k` on i686, the
   decoration killed in the export's name). The build reads nothing installed but LLVM.

## Decision

1. WriteProgram derives `ImportDefs` from the module: for each DLL its declarations name, its exports,
   sorted, decorated on i686; a symbol no declaration gives a DLL, a symbol two declarations give two
   DLLs, and a parameter whose stdcall size is not stated are refused.
2. The build writes each `.def`, runs `llvm-dlltool -m MACHINE [-k] -d D.def -l D.lib`, and links
   with those libraries and no library path; MACHINE is a function of the triple's ISA.
3. The SDK stays on the development machine for the work, not for a program's build: the layout
   checks against clang, the declarations against their prototypes, the surveys toward the whole
   Windows API, and the gauntlet's hand-written C references.

## Why not

- **Ship prebuilt import libraries** (MinGW's, or our own for every Win32 export): a file per DLL
  per triple kept in the repository, larger than what a program uses and stale against the
  declarations; the derivation makes them from what is declared, so a declaration and its library
  cannot disagree.
- **The module's `declare` lines as the only source, with no declaration's `lib`**: the DLL is not in
  the module; it is in the declaration, and guessing it by name is a list of cases.
- **`lld-link /DEF:`** makes an import library for the image it links, not for one it imports from.
- **Decorating every symbol on x86-64**: x64 has one convention and no decoration.
- **Keep the SDK on the link's path as a fallback**: a path nothing runs is a path nothing checks,
  and it would hide a declaration whose DLL is wrong.

## Consequences

- Compiling a windows program needs LLVM alone.
- A build makes one small library per DLL it calls, about 20–50 ms on this machine.
- A wrong `lib` on a declaration now fails the program's link, where the SDK's catch-all path
  resolved it from whichever library held the symbol.

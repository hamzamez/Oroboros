# 0167 — The windows toolchain is a function of the triple: clang and lld-link

Date: 2026-11-24
Status: Accepted (hamza, 2026-11-24: "I agree, to both the link and dropping the sdk library, so a
user will not need to download the sdk to compile windows programs", then "plan approved, go
ahead", on [assessment-2026-11-24b](../assessment-2026-11-24b.md) §5 item 1). Amends
[ADR 0122](0122-the-windows-family-is-a-fibration-and-a-triple-is-a-model.md) item 1's
`vcvars64`/`vcvars32` and item 6's "its toolchain environment". Built
([lldlink](../../gauntlet/results/lldlink-2026-11-24.md)). Its second step, the import libraries
from the program's own declarations, is the plan's and not this ADR's: built by
[ADR 0169](0169-an-import-library-is-a-function-of-the-program.md) (2026-11-25), and the SDK's
library path below is gone.

## Context

A windows build was `clang -c` then MSVC's `link`, run inside the environment `vcvars64.bat` or
`vcvars32.bat` makes, found by searching Visual Studio's install directories. Entering that
environment cost 1.7–1.8 s of every build's 1.8–2.0 s, and it made Visual Studio a requirement for
compiling a windows program. hamza asked whether LLVM's own linker would do.

## The derivation

1. **A build is a composition**, link ∘ compile, from LLVM IR to COFF objects to a PE image, and
   each arrow is a function of its input and of what it resolves against. clang's is already a
   function of the triple (`--target`, ADR 0122 item 6). A linker's is a function of the objects
   (it reads the machine from their COFF headers) and of the libraries that resolve their undefined
   symbols.
2. **What the program resolves against is the import libraries alone.** No C runtime is linked
   (llvm.md §2), every function is `"no-builtins"`, and a triple's runtime is the program's own
   object (ADR 0123). So the undefined symbols are exactly the Win32 declarations the program calls,
   each resolved by its DLL's import library. MSVC's environment provided a superset: its linker,
   its own libraries, the UCRT's and the SDK's. Of that superset the program reads one part, the
   SDK's `um` directory for the ISA's architecture.
3. **So the toolchain is h(triple)**: clang told the triple, lld-link, and the library path
   `um\arch(ISA(t))`, where arch maps x86_64 to x64, i686 to x86 and aarch64 to arm64, the SDK's own
   names. A member declares nothing about its toolchain beyond its triple. The `vcvars` ADR 0122
   gave each section of the fibre was data where the derivation leaves nothing to state.
4. **What is left on the machine is the import libraries**, found as the newest SDK version that
   holds `kernel32.lib`. Each import library is a set of (symbol, DLL, export) triples, and every
   declaration already states its DLL and its symbol, so the library is a function of the
   program's declarations too. That is the plan's next step, and once it is built the build reads
   nothing installed except LLVM.

## Decision

1. A windows member's build compiles with `clang --target=t -O2 -c` and links with LLVM's
   `lld-link`, both where the official release installs them, or else on PATH.
2. The link's library path is the Windows SDK's `um\arch` for the triple's ISA (`emit.SDKArch`),
   the newest version holding `kernel32.lib`. A triple whose ISA has no known architecture is
   refused, not linked against another ISA's libraries.
3. No compiler's environment is entered, and nothing of MSVC's is read by a program's build.
4. The UTF-8 manifest is embedded by `lld-link -manifest:embed`, as before by `link`.

## Why not

- **Keep MSVC's `link`**: 1.7 s of every build spent entering an environment of which the program
  reads one directory, and Visual Studio required of everyone who compiles a windows program.
- **clang as the linker's driver** (`clang -fuse-ld=lld`): it calls the same lld-link and still needs
  the library path. One more layer with nothing to decide.
- **The `LIB` variable in place of `-libpath`**: equivalent, but the flag puts the path on the line
  the script runs, where it can be read.
- **The SDK version stated per member**: a version is a fact about the machine, not about the
  triple. The newest that has the libraries is a function of what is installed, and the next step
  removes the search.
- **MinGW's import libraries and a GNU triple**: a different ABI and C library, and a different
  `-msvc` triple from the one the layouts are checked against (Theorem L, clang's
  `x86_64-pc-windows-msvc`).

## Consequences

- A windows build takes 0.12–0.25 s where it took 1.8–2.0 s. The check's many windows builds speed up
  by the same amount each.
- Compiling a windows program needs LLVM and the Windows SDK, and no longer Visual Studio.
- MSVC stays on the development machine for what is not a program's build: the gauntlet's
  hand-written C references, which keep MSVC's C runtime because the comparison is against it
  (`gauntlet/windows/*.bat`), and the survey's prototype checks (`gauntlet/stdlib/win32.go`).

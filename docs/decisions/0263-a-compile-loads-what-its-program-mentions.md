# 0263 — A compile loads what its program mentions, and a refusal is the whole target's

Date: 2026-12-22
Status: Accepted, built ([loadpart](../../gauntlet/results/loadpart-2026-12-22.md)); its unit is the declaration since [0275](0275-a-compile-loads-the-declarations-its-program-reaches.md). The plan of 2026-12-22, item 3; nothing a program can see changes. Rests on [0025](0025-a-module-path-is-the-hosts.md) and [0064](0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md).

## Context

A compile read every declaration of its target. Go's library is 167 files and 1.7 MB since 2026-12-22, some 420 ms of a compile that needs a handful of them, and it grows with every package declared. The time was `hello`'s, and a program's by its size came after it.

## Decision

1. **A target is the glue of its files, T = ⊔ f, and a file depends on those whose modules its text names.** A host's module is named by its whole path, `go/io`, wherever it is named, so the dependence is read off the text and nothing is parsed for it. D is what is reached from the program's text, the modules it uses and the library's fragments. It is closed, so what a
   declaration of D is, it is in T, and **finishing T|D is finishing T, at D's names**.
2. **A file is left out only where it is seen to be modules nobody mentions**: every line at its margin a `module` of a path with a slash, or an axiom of such a module's set. Any other file says something of the whole target and is read. A target with no such file is loaded as it was, and so is one whose part would leave out less than a quarter of a megabyte: what is stored for a target is stored for each part.
3. **A refusal is the whole target's.** A program refused on a part is compiled again on the whole, and what is said is what that says. So leaving a file out can refuse nothing and change no message. *(Since [0275](0275-a-compile-loads-the-declarations-its-program-reaches.md) item 6 the part's refusal is the whole's, and since 2026-12-30 nothing is asked again: a target that does not load on the part does not load, for what is wrong in the part is wrong in the whole. The second load could rescue only a part that was not closed, and hid it.)*
4. **What describes a module is written in it**: a set's `repr` in its module's block. `go/net/http` had two of other modules', which a program that names those modules alone would not have been given.

5. **What the compiler asks a target for by name, every program mentions** (`compilerMentions`). It does with less where there is none, so what is left out there would be no refusal and another program; a test reads the compiler's source for the names.

## Why not

- **The folder is the module's path, and the file is opened by it** (0064): faster by the reading of the rest, and a layer of a person's own whose file is elsewhere would be missed in silence, its override with it. The texts are read and the modules they declare are asked.
- **The loaded target kept on disk**: a load of 5,000 declarations read back is of the order of the load, and its memory stays the compile's. The part is smaller in both.
- **Modules loaded when they are asked for**: finishing is a computation over the target, some twenty passes; it would be run again at each, or made incremental, which is a rewrite for what the text already says.
- **No second compile, the closure trusted**: it has been right of every program asked. The second compile costs a refused program one more, and it is what lets a message list what the target has.

## Consequences

- A compile's time and memory follow the program and not the library.
- The equality of item 1 is a test's, of each module of Go, windows and the browser (`TestAPartOfATargetIsTheWholeAtItsNames`), and the emission's, of each program.
- Two programs of different mentions have two targets, so what is kept by a target's value (`LoadedDigest`) is kept once for each.

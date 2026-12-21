# ADR 0259: One command, `oro`, that carries its library

Status: Accepted (hamza, 2026-12-20: the module renamed, the old commands deleted, "no version tag yet, just latest", "build it with stage"). Research and rehearsal:
[install-research.md](../install-research.md).

## Context

The language had five commands, each called its own way: the target a flag of two, the second word of two, and a list of the fifth, whose `-targets` was a folder of the others'. Each looked for `lib/` and `targets/` in the folder it was run from, so none ran outside the repository, and a folder
`lib` that happened to be there changed what a program meant. Nothing could be installed: the module was named `oroboros`, which is no address.

A compile is a function of the source, the target and the library of the compiler's version. The target files are the compiler's data (ADR 0220), so where they lie is nobody's input, and the current folder least.

## Decision

1. **The module is `github.com/hamzamez/oroboros`**, so `go install github.com/hamzamez/oroboros/cmd/oro@latest` installs the language with nothing cloned. *Its case corrected 2026-12-21* (hamza: `go install github.com/hamzamez/oroboros/…`, lowercase, was refused, the module declaring `Oroboros`): Go's module paths are case-sensitive and lowercase by convention, while GitHub serves the repository under any case, so the address is still the repository's, spelled as Go spells it ([lowercase](../../gauntlet/results/lowercase-2026-12-21.md)).
2. **One program, `oro COMMAND [flags] FILE`**: `run`, `build`, `gen`, `check`, `stage`, `env`, `help`. A flag stands before the file or after it, and means one thing in every command. What is asked for goes to standard output, remarks and refusals to standard error. A command line that asks for nothing ends with 2, a refusal with 1, and `run` as its
   program does. Words after `run`'s file are the program's, and all that follows `--`.
3. **`check` is legality, and portability is `check` at several targets**, `-target=go,browser` or `all`: it fails where a target that was named refuses, and, asked of all, where every one does. It is what `intervals` and `portable` were.
4. **The library is in the program** (`embed.go`) and written out once, whole or not at all, in the user's cache, in a folder named by what it holds, read-only (package `library`). A module is looked for beside the source, then in `-lib`'s folder, then there. The current folder is none of these.
5. **`-root=DIR` reads a tree's `lib/` and `targets/` in place of the program's**, and `-tags tree` builds a compiler that carries none and must be told: the check's. What it keeps by its own code, the instances of the limb library, would else be made again at every edit of `lib/`.
6. **The old commands are gone.** `cmd/build` and `cmd/gen` are the packages `oro` calls, where their tests are.

## Why not

- **The current folder's `lib/` before the compiler's**: what a program means would be of where one stands.
- **An environment variable** in place of carrying it: the first thing a person met would be a setting.
- **The library read from memory**: it writes nothing, but a refusal names a file and a line, which is to be there to open, and clang is given one by its path.
- **`lib/` beside the program**, as Zig finds its own: `go install` puts down one file and nothing beside it.
- **`eval` for `stage`**: in other tools `eval` takes an expression and gives its value, and this takes a file and gives the program that is left, `fn(h) { 12 * h + 10 }`. Where nothing is unknown the two are one, so `oro eval "2 + 3 * 4"`, and a REPL, have the word to themselves.
- **`normal`, `reduce`**: the first names the answer and not the act, and the second the reducer, deleted at ADR 0203's step 5.
- **The old commands kept beside the new**: two names for each thing.
- **Noun before verb** (`docker container create`): there is one noun, the file.
- **`go install ./cmd/...`** as the way: it would put a `check` on a person's path.
- **A version's tag now**: Go's proxy keeps one for good; hamza makes it when he is content.

# Installing the language, and one command for it

**Status**: decided ([ADR 0259](decisions/0259-one-command-that-carries-its-library.md), hamza, 2026-12-20) and built the same day ([oneoro](../gauntlet/results/oneoro-2026-12-20.md)).

## 1. What there is

Five commands of the language, each its own program and each called its own way:

| | source | target | output |
|---|---|---|---|
| `build` | last argument | `-target=T` | `-o`, else the source's stem |
| `gen` | first argument | **second argument** | **third argument** |
| `intervals` | first argument | **second argument** | prints |
| `portable` | last argument | **`-targets=a,b`** | prints |
| `oro` | last argument | `-target=T` | prints |

`-targets` is a folder of declarations in four of them and a list of targets in the fifth. Three more (`check`, `plants`, `pubmark`) are the repository's own.

None runs outside the repository: the library and the targets are looked for in `lib` and `targets` **of the current folder**. And `go install ./cmd/...` would put a `build.exe` and a `check.exe` on a person's path.

## 2. What a compiler is, as a thing installed

A compile is a function of the source, the target and **the library of the compiler's version**: `lib/` and `targets/` are part of the compiler as its passes are, the target files being its data (ADR 0220). So where they lie is nobody's input, and the current folder must not be one: a folder `lib` that happens to be there would change what a program
means. Today it does.

So an installed compiler carries its library. Others do it by place: Zig looks for `lib/` beside its executable and above, and Go for its root. That needs an archive to unpack. `go install` puts one file down and nothing beside it, so the library is **in** the file: Go's `embed`.

## 3. Rehearsed

In a throwaway clone, its module renamed and its repository's address pointed at the clone, with no network:

- `go install github.com/hamzamez/Oroboros/cmd/…@main` from an empty folder: **15 s**, and the program runs from there.
- `lib/` and `targets/` are 192 files, **1.1 MB** in the program. Hashed in 1.6 ms, written out once in 68 ms.
- Today's compiler, given the folder written out, builds and runs programs outside the repository for Go, windows and the browser.
- It compiles for Linux and macOS too (not run there).
- **The download is 125 MB unpacked**, of which the emission baseline (`gauntlet/check`) is 54 MB and the results 5. Compressed, 20.5 MB, and 8.2 without those two.

## 4. What stands in the way

**The module's name.** `go install ADDRESS@latest` asks that the module be named by its address. It is named `oroboros`. Renamed, 1,256 import lines in 717 files change, by one rule, and nothing a program compiles to. It is the only wide change, and it is wide once.

## 5. The design

**One program, `oro`, and one grammar for it**: `oro COMMAND [flags] FILE`, flags before the file or after, a flag of one meaning everywhere.

| command | does | was |
|---|---|---|
| `oro run FILE [args]` | builds it aside and runs it | new |
| `oro build FILE` | the artifact | `build` |
| `oro gen FILE` | the host's source, printed, or in `-o` | `gen` |
| `oro check FILE` | is it accepted, and what is proven; `-v` each operation that is not | `intervals`, `portable` |
| `oro stage FILE` | what is left after staging, as the language | `oro` |
| `oro env` | the version, where its library is, each target and whether its tools are found | new |
| `oro help [COMMAND]` | | |

| flag | meaning, wherever it stands |
|---|---|
| `-target=T` | the target, `go` where none is said; for `check` a list too, or `all` |
| `-o OUT` | where what is made goes |
| `-lib=DIR` | one more folder of modules, nearer than the compiler's own |
| `-root=DIR` | a `lib/` and `targets/` in place of the compiler's own, for work on the compiler |
| `-checked` | as now |

- **Portability is `check` at several targets**: legality is of a program and a target, so `oro check -target=all FILE` is `portable`, and one command is enough.
- **What is asked for goes to standard output, and notes and refusals to standard error**, so `oro gen FILE > out.go` is the file. `oro run` ends with the program's own status.
- `gen`'s flags for the compiler's own work (`-ir`, `-claims`, `-runtime`, `-cpuprofile`, `-words`, `-big-repr`) stay, under `oro help -all gen`.
- The repository's own tools stay `go run ./cmd/check`, `./cmd/plants`: an installed one would be of no repository.

**The library is written out once, by its hash**, in the user's cache folder beside the instances, read-only, and read as files from there. Not read from memory, though that writes nothing: a refusal names a file and a line, and the file has to be there to open; and clang is given one of them by path. Run in the repository, `go run ./cmd/oro` carries the tree's own, a
changed file being a changed input to Go's build, so no rule about the current folder is needed for us either.

**Installing**, three ways to one thing:

```bash
go install github.com/hamzamez/oroboros/cmd/oro@latest   # nothing cloned (lowercase since 2026-12-21)
go install ./cmd/oro                                     # in a clone
make install                                             # the same, where there is a make
```

The Makefile holds names and no logic (`install`, `check`, `test`), since Windows has no `make` of its own.

**What keeps it true**: a test that installs into an empty folder and, from another, runs, builds, generates, checks and stages a program; and one that a folder named `lib` beside it changes nothing.

## 6. Why not

- **The current folder's `lib/`, then the compiler's**: what a program means would depend on where one stands.
- **An environment variable alone** (`OROROOT`): the first thing a person would meet is a setting. `-root` is for who works on the compiler.
- **The library read from memory**: see §5.
- **The old commands kept beside the new**: two names for each thing. They go in the same step, their code the packages `oro` calls.
- **Noun before verb** (`docker container create`): there is one noun, the file.
- **Archives built for each system**: worth having, and later; they need a release made by a person. `go install` needs a push.
- **`oro fmt`, `oro test`, `oro new`**: each a thing to design, and none asked for.

## 7. For hamza

1. **The module's name** becomes `github.com/hamzamez/Oroboros`. Without it nobody installs without a clone.
2. **The names of the commands**, `check` and `stage` above all: `stage` could be `normal` or `reduce`.
3. **The old commands deleted** in the same step.
4. **A version**: `@latest` gives the newest commit of main until a tag is made. A tag `v0.1.0` is his to make, and is kept by Go's public proxy for good, so it waits until he is content with the form.

## 8. Steps

1. The module's name; the baseline kept out of the download by a `go.mod` of its own.
2. The library in the program, and `-root`.
3. `oro` and its commands; the old ones go; their tests move with their code.
4. The Makefile, the two tests, the README's "Try it" first on `oro run`.
5. The book's and the specifications' 37 command lines: written by the step or by the book's session, after 3.

## Literature

- [Zig's README](https://codeberg.org/ziglang/zig), on finding `lib/` by the executable's place. [Go Modules Reference](https://go.dev/ref/mod); [Go proposal 40276](https://go.googlesource.com/proposal/+/master/design/40276-go-install.md), `go install` at a version from anywhere. [Command Line Interface Guidelines](https://clig.dev/): one meaning of a flag in every
  subcommand, flags before positions, what is made to standard output and messages to standard error.

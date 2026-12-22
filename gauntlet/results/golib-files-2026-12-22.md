# Go's packages of files, processes, flags, logs and object files: 2026-12-22

One of eight workers' share of Go's standard library, Go 1.27.5 on Windows. Branch `lib-files`.

"Names" is what the package exports at its top, and its methods. "Before" and "now" count the `pub` lines of the hand file, fields and conversions among them, so
they are not a part of the first number.

| package | names + methods | before | now | not declared |
|---|---|---|---|---|
| flag | 44 + 36 | 25 | 76 | the nine `*Var` forms, `Func`, `BoolFunc`, `Var`, `TextVar`, each also of FlagSet: walls 1 to 3. `Getter`, `ErrorHandling` as a set, `Usage` |
| log/slog | 75 + 61 | 0 | 157 | `HandlerOptions.ReplaceAttr` (wall 2), a Handler or LogValuer of the program's (wall 3); `UnmarshalText`, `UnmarshalJSON`, `AppendText`: work |
| os | 119 + 66 | 185 | 196 | `File.SyscallConn`, `Process.WithHandle` (wall 5); `FileMode` as a set (limit 2); `SEEK_*`, deprecated |
| os/exec | 9 + 13 | 30 | 49 | `Cmd.Cancel` (wall 2). `ExitError.Sys` and `SysUsage` are ProcessState's |
| os/user | 11 + 5 | 15 | 23 | |
| os/signal | 6 + 0 | 0 | 4 | `Notify`, `Stop` (wall 4) |
| io | 52 + 15 | 75 | 75 | nothing; SectionReader has its niche now |
| io/fs | 48 + 8 | 62 | 87 | PathError's fields |
| io/ioutil | 8 + 0 | 0 | 8 | |
| path/filepath | 27 + 0 | 26 | 26 | `HasPrefix`, deprecated |
| embed | 1 + 3 | 0 | 5 | the directive `//go:embed` (wall 6) |
| syscall | 992 + 43 | 0 | 77 | the rest, by cause below |
| debug/elf | 1567 + 80 | 0 | 849 | the 962 `R_*` constants, by their cost, below; `DynamicVersionFlag` as a set |
| debug/pe | 114 + 11 | 0 | 269 | |
| debug/macho | 128 + 27 | 0 | 428 | |
| debug/plan9obj | 12 + 5 | 0 | 42 | |
| debug/gosym | 10 + 15 | 0 | 48 | `Table.Files`, a Go map |
| debug/dwarf | 249 + 45 | 0 | 479 | `LineReader.Files` (wall 7) |
| debug/buildinfo | 3 + 0 | 0 | 3 | |
| log/syslog | not built on Windows (`!windows && !plan9`) | 0 | 0 | all |
| plugin | 3 + 1, stubs on Windows: Open answers "plugin: not implemented" | 0 | 0 | all |

**syscall.** Declared: the errors' numbers and Errno, the signals, WaitStatus, SysProcAttr's fields that take no handle, EscapeArg: what os and os/exec hand to a program. Not declared: 118 functions over a
handle or a uintptr, 64 over a pointer, 491 untyped constants those take, 85 types less the four, some 120 Errnos that `ErrnoOf` makes, and the plain functions that os, net and
unicode/utf16 have already.

**elf's `R_*`.** The relocation types of twelve processors, constants alone. They cost every Go program about 0.08 s of compile time, and a type's String gives its name.

## Programs

Each has a test that runs it and compares it with what Go computes.

| program | what it does | packages | test |
|---|---|---|---|
| `examples/lines/hours.oro` | a time sheet, a set of flags for each of its commands | flag | `hours_test.go` |
| `examples/os/golden.oro` | runs commands and compares their answers with files | os/exec, log/slog | `golden_test.go` |
| `examples/os/every.oro` | runs a command at an interval until interrupted | os/signal, os, context | `every_test.go` |
| `examples/os/busy.oro` | copies a file once another program lets it go | syscall | `busy_test.go` |
| `examples/os/exe.oro` | what an ELF, PE, Mach-O or Plan 9 file is, and an address's line | debug/elf, pe, macho, plan9obj, gosym, dwarf | `exe_test.go` |
| `examples/os/built.oro` | how each program was built | debug/buildinfo | `built_test.go` |

io/ioutil (deprecated) and embed (nothing without its directive) have no program. That an interrupt stops `every` is not tested, since the test would send a signal. The debug packages' programs call a small part of what
is declared; the rest is checked against Go's types and compiled by Go, not run.

## What is checked

- Every declaration against Go's own signature (`TestHandDeclarationsAgreeWithTheHost`), or exempted with its reason: a field, a conversion, a callback.
- `TestEveryTemplateIsGos`, new: every template of these packages, exempted ones too, is compiled by Go at its declared types.
- What a declaration promises (`pure`, `x' == x`, `ensure`) is by reading Go's source. No test asks it.

## What failed first

- `slog.WithAttrs` said `attrs' == attrs`. Go says the Handler owns the slice, so the promise was false. Removed.
- `flag.CommandLine()` found a false proof in the compiler: bug 1.
- The debug files were drafted by a script from Go's types and corrected from the source. The check against the host refused them until its exemptions named each field.
- syscall's constants were declared as Errno and Signal. The check holds that a constant is its integer, so they are integers, and `ErrnoOf`, `SignalOf` make the value.
- exe's test expected a line at an address 40 bytes into main, which was padding, then at `fmt.Println`, which Go inlines.

## Walls

1. **A pointer the host keeps** (pointers-research §2.4): flag's `*Var` forms. `cell(T)`: "a cell is a place, not a set: write the value's set and the mode, `x ∈ T inout`, not `cell(T)` (ADR 0135)". As `Word inout` it is
   accepted, and the program prints 2 where Go prints 7 with `-s 7`: the declaration would lie.
2. **A function the host keeps** (not-built, callbacks-tier1-research): flag.Func and BoolFunc, Cmd.Cancel, ReplaceAttr. "the λ calls `go/fmt`.Println, an effect, and its host does not promise the order or the number of its
   calls … (Theorem D, ADR 0143)". Declared `ordered` it is accepted, and a count is 0 where Go's is 2.
3. **An interface the program implements**: flag.Var, TextVar, slog.Handler, LogValuer. "a record where one value is wanted".
4. **A channel** (concurrency-research): signal.Notify and Stop. "names chan, which is no set: not one of the language's and not declared by the target (spec/typevalues.md §1a, ADR 0073)". `NotifyContext` serves in their place.
5. **A raw handle**: File.SyscallConn, Process.WithHandle, most of syscall.
6. **A directive**: embed.
7. **A table whose entries may be nil**: dwarf's LineReader.Files. "Files has a result that is not a set; several results are a product, A × B: (array (option go/debug/dwarf.LineFile))".

## Bugs

1. **A false proof**, fixed on `rewrite` (993f72aa): an object named by a pure call of nothing had no state in its name. This was accepted and printed 4; it is refused now, "main: zero requires `go/flag/FlagSet`.NArg(`go/flag`.CommandLine())
   == 0, which does not follow here".

   ```oro
   use go/flag as flag
   use go/flag/FlagSet as FlagSet
   use go/fmt as fmt
   use go/os as gos
   fn zero(n ∈ Int) where n == 0 { ignore(fmt.Println(n)) }
   export fn main() {
       c = flag.CommandLine()
       if FlagSet.NArg(c) == 0 {
           ignore(FlagSet.Parse(c, gos.Args()))
           zero(FlagSet.NArg(c))
       }
   }
   ```
2. **A fault reaches the verifier**, open: `var s := "x"` given to a declaration's `p ∈ bytestring inout`: "IR_P does not verify: main: W5: %1 is cell string and flows into go/flag.StringVar's argument 1, which is
   go.bytestring". It is refused, and by the wrong step.

Limits, none a wrong answer:
1. An inline callback set in a parent and its child of one name is "declared by two scopes" (ADR 0218); a named set avoids it.
2. The check against the host justifies no name for a Go integer type (`ErrorHandling`, `FileMode`).
3. `flag.Usage()` is a variable of a function type and cannot be called.
4. `agreeSpread` and `agreeInterface` do not know a named integer type, so slog's Level is Go's type with `LevelOf` and `LevelInt`.
5. `go.as(go.Value, go.Int64)` takes an integer out of a box, and `builtin.oro` has no function from `Int64` back to an integer, so dwarf's `Entry.Val` gives a program its texts and not its numbers.

## A pure read that answers a table of a host's object

- **Go makes it new, and it is said** (`r ↦ _`): embed.FS.ReadFile; slog's Level.MarshalJSON, Level.MarshalText, LevelVar.MarshalText; and those whose template makes a table of pointers: dwarf Entry.Field, gosym Obj.Funcs, Obj.Paths,
  Table.Syms, Table.Funcs, Table.Objs, pe File.COFFSymbols. In the last group the table is new and its entries point into Go's own.
- **Go answers its own memory, unsaid**: flag FlagSet.Args; slog Value.Group; exec Cmd.Args, ExitError.Stderr; pe File.Sections, Symbols, StringTable, Section.Relocs, COFFSymbol.Name, SectionHeader32.Name, OptionalHeader32 and 64.DataDirectory;
  elf File.Sections, Progs, DynamicVersion.Deps, DynamicVersionNeed.Needs, Header32 and 64.Ident; macho File.Loads, Sections, FatFile.Arches, Section.Relocs, Symtab.Syms, Dysymtab.IndirectSyms, Thread.Data, Load.Raw, LoadBytes.Raw, each LoadBytes and
  Raw, and the Name and Seg of its headers; plan9obj File.Sections; gosym LineTable.Data, Func.Params, Func.Locals; dwarf EnumType.Val, FuncType.ParamType, StructType.Field.
- **Taken from another argument**: none.

flag.Args and os.Args, not pure, said `r ↦ _` before this work, and Go answers its own memory there. A program that writes into the answer was tried, and the compiler copies first, so nothing went wrong.

## Paid and bought

- **Compile time**: every Go program loads the whole target. `gen` of `hello.oro`, median of 11, on a machine other workers were using: 0.64 s with the debug packages, 0.49 s without. **0.15 s a program for six packages few programs read** is a
  cost to weigh: a target file loaded when it is named would end it. What syscall and slog cost was not measured.
- **Compiler and language**: no line changed.
- **Run time, code size**: not measured. No program was compared with Go for speed.

## Not done

- slog's `Level.UnmarshalText`, `UnmarshalJSON` (a cell of the program's, which the check has read since lib-net's 2dda2742) and `AppendText`.
- gosym's `Table.Files`, a map of Go's.
- `coverage.go`'s list has none of log/slog, os/signal, embed, io/ioutil, syscall, debug/*.

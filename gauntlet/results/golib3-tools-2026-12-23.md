# golib3-tools: math/big, regexp, go/*, debug/* and syscall, the names that were left (2026-12-23)

One of four workers on what Go's library still lacked. Its base is `346fc90e`. No line of the compiler or of the language changed.
Each package's algebra, and what is not declared and why, is in its file's header.

## The packages

"Go's names" is `gauntlet/stdlib/coverage.go`'s count, before this work and after. "Elsewhere" is a name that is declared under another spelling, which the count does not see.

| package | Go's names | before | now | elsewhere | not declared |
|---|---|---|---|---|---|
| math/big | 171 | 152 | 157 | the other 14: `Int` and `Word` are the language's; the rest have `Of` after them, `BitsOf`, `ScanOf`, `DivideOf`, since each makes a number and changes none | none |
| regexp | 48 | 46 | 46 | | `MustCompile`, `MustCompilePOSIX` |
| regexp/syntax | 94 | 90 | 94 | | none |
| go/types | 404 | 380 | 386 | the other 18: `Array`, `Map`, `Tuple`, `Bool`, `String` and what is of them, as `ArrayType`, `BoolKind` … | an `Importer` of the program's own |
| go/ast | 232 | 223 | 225 | | `Visitor`, `Walk`; `FieldFilter`, `NotNilFilter`; `NewPackage`, `Importer`, `MergeMode`, all three deprecated |
| go/token | 133 | 130 | 133 | | none |
| go/scanner | 20 | 16 | 17 | `ErrorList`'s three that write, of `ErrorListVar` | none |
| go/parser | 13 | 12 | 13 | | none |
| go/printer | 9 | 8 | 9 | | none |
| go/constant | 40 | 36 | 37 | `BoolKind`, `IntKind`, `StringKind` | none |
| go/build | 22 | 20 | 21 | `Default`, as `DefaultContext()`, a copy | none |
| go/doc | 26 | 25 | 26 | | none |
| go/importer | 3 | 2 | 3 | | none |
| debug/elf | 1,649 | 1,615 | 1,648 | `Section.ReadAt`, by `Section.ReaderAt`, which may be none | none |
| debug/macho | 168 | 160 | 168 | | none |
| debug/dwarf | 349 | 344 | 348 | `LineReader.Files`, as `FilesOf` | none |
| debug/pe | 126 | 125 | 126 | | none |
| syscall | 241 | 225 | 234 | `BytePtrFromString` and `ForkLock`, as `BytePtrFromStringOf` and `ForkLockVar` | the five raw forms of an address |

66 of the names are named integers, each its kind's whole range, and two are named tables of bytes; 63 of the 68 were written by a small generator from the count's own list, and all are checked against the host as any declaration is.
Four functions the host keeps and that answer two values are new too, and are fields, which the count does not have: go/build's `HasSubdir`, `ReadDir` and `OpenFile`, and go/doc/comment's `LookupPackage`.

**`Bits` shares a number's memory in Go**, so who writes the slice writes the number. A value of ℤ is written by no one, so both ways are copies here: `BitsOf` is the map to the digits to the base 2⁶⁴,
`SetBitsOf` the sum back, and `SetBitsOf(BitsOf(x)) = |x|`.

**`FileSet.Read` panics of a set that has files**, where one overlaps one that is read. Its test found it: the first declaration said that what the set had is lost. It asks now for a set whose `Base` is 1,
which has none, and `NewFileSet` says so of its answer. Data that no `Write` wrote may still make Go panic, and no `where` sees that; the header says it.

## The programs

| program | what it does | its test's other side |
|---|---|---|
| `examples/num/totals.oro` | which totals some numbers can make, as the bits of one integer, `s \| s << v` | the sums counted one by one |
| `examples/gosrc/draft.oro` | what a folder's Go package would be with some files changed and none written | go/build given the same two functions |
| `examples/os/decls.oro` | where each function of a C program is declared, by DWARF | the same walk in Go, over six of Go's own files, versions 2 to 5 |

Tests of values, each against the same calls in Go: an integer's digits, its forms and its `Scan` (`totals_test.go`); what go/types, go/importer, go/doc/comment, go/build and go/token keep
or take (`draft_test.go`); syscall's records, the two ends of a connection on 127.0.0.1 and a process begun with no owner, the program itself (`peer_test.go`). Each took between 0.8 and 2.0 s alone; beside 17 others, 4 to 7.5.

## What failed first

- `Bits` under Go's own name, as a table of 0..2^64-1: the check knows `[]big.Word` as another type. The same of `LineReader.Files`, `BytePtrFromString` and `ForkLock`. Each has a name of its own.
- `syscall.Linger`'s two fields are `int32`, and the template gave them an `int`. The program had passed constants, which Go accepts; `TestEveryTemplateIsGos` did not. It is the third such in this package.
- `(Nat)` as the result of a host's `len`: it is an integer of any size, so the compiler compared it as a `big.Int` and Go refused the program. It is `0..2^63-1`.
- `use result` left out of a child module: see below.

## Walls

| cause | names | the refusal |
|---|---|---|
| a method the host calls on the program's own value | `ast.Visitor`, `ast.Walk`, an `Importer` of the program's | `ast.Walk(fn(n) { … }, file)`: "a function is a value of staging, and here the program would hold one" |
| a domain that is a language: the texts that parse | `regexp.MustCompile`, `MustCompilePOSIX` | `where parses(p)`: "parses is not bound". `Compile` with `case` is the sum |
| a function of a `reflect.Value` | `ast.FieldFilter`, `ast.NotNilFilter` | none: `go/reflect` had no `Value` in this branch. Another worker declares it, so the two can be written after the join |
| C's records, taken only over an `unsafe.Pointer` | syscall's `RawSockaddr`, `RawSockaddrAny`, `RawSockaddrInet4`, `RawSockaddrInet6`, `RawSockaddrUnix` | none asked: no call here takes or answers one |
| **a claim that a text is, or is not, another** | the lookup of `importer.ForCompiler`, of which Go panics with `"source"`; it is `ForGcWith`, at `"gc"` alone | `fn f(s ∈ String) where s == "gc" { s }` and `f("gc")`: "f requires "gc" == "gc", which does not follow here" |

The last one is not of a host: two literals are not compared in a claim, though the evaluator compares them in a computation.

## Faults of the compiler, none mended here

1. **A loop's variable that begins at `'none` of a set whose none is nil** is written `v := nil`, which Go refuses: "use of untyped nil in assignment". No wrong answer, and no program.

```oro
use go/os as gos
use go/fmt
export fn main() {
    loop w = 'none, i = 0 {
        i < 2 -> again('some(gos.Stdout()), i + 1)
        else -> { case w { 'some(x) -> ignore(fmt.Fprintln(x, "hi")); 'none -> () }; () }
    }
}
```

2. **Arithmetic or an order on a host's value reaches the verifier**: `n = go.as_int64(7)` and `if 0 <= n && n < 100 { … }` answer "IR_P does not verify: W5: %1 is go.Int64 and flows into (le …), which is int". Of a `Regexp`
   the same. It is refused, in words that are not the program's.
3. **A promise that names a child module's function bare is loaded and never holds.** `ensure FileSet.Base(r) == 1` in `go/token` was taken with no word; the caller's `FileSet.Base(s) == 1` did not follow. With the whole path,
   `` `go/go/token/FileSet`.Base(r) ``, it does.
4. **`result.Result(…)` in a function's set where the module has no `use result`** is loaded as a set of some other kind, and the program that gives such a function is refused far from the cause: "a value of result.Result is several
   values where one is wanted: take it apart with `case …`".

Two smaller things: `go` has `as_int64` and no way back, so an `int64` in a box, DWARF's and `driver.Value`'s integers, cannot be read as a number (`dwarf.Entry.IntVal` is that for one package);
and `coverage.go` takes `//deprecated` for deprecated and not `//deprecated #52463`, as Go's manifest writes three of go/ast's.

## Paid and bought

| | |
|---|---|
| Go's names declared | 82 more by the count, 57 of the 139 left; 9,393 of 9,429 in all in this branch; 296 lines of declarations |
| programs | 3, and 6 tests in 4 files |
| compiler, language | nothing |
| compile time of a program | not measured |
| the check | the 6 tests' time, about 8 s |

## Not done

- `FieldFilter` and `NotNilFilter`, after the join with `go/reflect`'s `Value`.
- Declarations that were there keep their integers' own ranges; none was given a new name.
- A group joined on an interface was not tried: the test asks for 1.2.3.4, which is no group, so that nothing is joined.
- syscall's records are Windows' and are built there alone, as `SetsockoptInt` was.
- `cmd/check` was not run.

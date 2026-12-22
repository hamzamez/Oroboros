# Go's own tools: thirteen packages, one form for a tree, 2026-12-22

**What it was.** None of `go/token`, `go/scanner`, `go/parser`, `go/ast`, `go/format`, `go/printer`, `go/constant`, `go/build/constraint`,
`go/build`, `go/doc/comment`, `go/doc`, `go/types` and `go/importer` was declared. All thirteen are now, by hand, from Go 1.27.5's source.

**The algebra.** A syntax tree is a term of a many-sorted signature, and Go writes its sorts as interfaces and its constructors as structs. So one
form holds every node, every type and every object:
- **a constructor is an inclusion**, `axiom Ident ⊆ Expr`;
- **a `switch` on a node is the inclusion's retraction**, `go.as(ast.Expr, ast.Ident)(e)`, an `Option`;
- **a field is a projection**, `${self}.Name`, an `Option` where Go's may be nil;
- **a bounded question states its bound**, `Struct.Field(s, i) where 0 <= i && i < Struct.NumFields(s)`, where Go panics.

A read is `pure`: it is a function of the tree as it is (ADR 0256, 0261). What changes a tree is not, and claims nothing of what it was given.

## The packages

*Names* is what `coverage.go` counts, exported and not deprecated, run on a copy of it with these packages in its list.

| package | names | before | now | not declared under Go's name |
|---|---:|---:|---:|---|
| go/token | 133 | 0 | 130 | the sets `Pos`, `Token`; **`FileSet.Read`** |
| go/scanner | 20 | 0 | 15 | the set `Mode`; `ErrorList`'s three pointer methods, on `ErrorListVar`; **`ErrorHandler`** |
| go/parser | 13 | 0 | 12 | the set `Mode` |
| go/ast | 232 | 0 | 222 | the sets `ChanDir`, `ObjKind`, `Filter`, and `MergeMode`; **`Visitor`, `Walk`, `FieldFilter`, `NotNilFilter`, `Importer`, `NewPackage`** |
| go/format | 2 | 0 | 2 | |
| go/printer | 9 | 0 | 8 | the set `Mode` |
| go/constant | 40 | 0 | 36 | `BoolKind`, `IntKind`, `StringKind`; the set `Kind` |
| go/build/constraint | 19 | 0 | 19 | |
| go/build | 22 | 0 | 20 | `Default`, as `DefaultContext()`, a copy; the set `ImportMode` |
| go/doc/comment | 23 | 0 | 23 | |
| go/doc | 26 | 0 | 24 | the sets `Mode`, `Filter` |
| go/types | 404 | 0 | 378 | `ArrayType`, `MapType`, `TupleType` with their methods; `BoolKind`, `StringKind`; six sets of integers; `Qualifier`; **`RelativeTo`** |
| go/importer | 3 | 0 | 2 | **`Lookup`** |
| all | 946 | 0 | 891 | **ten walls**, in bold |

- `coverage.go` itself says 879: it misses the twelve names of go/token with an underscore (`ADD_ASSIGN`), which are declared.
- A set of integers is written as its range. The survey's check refuses Go's name for it as an alias (`aliasesAgree`).
- `Array`, `Map`, `Tuple`, `Bool`, `Int` and `String` are the language's names, which no module defines.
- Struct fields are not counted. Those a wall stops are below.

## The programs, `examples/gosrc/`

| program | what it does | its test compares it with |
|---|---|---|
| undoc | each exported function, method and type with no comment | the same filter in Go, over `sort` and `go/types` |
| nodes | a count of each kind of node | `ast.Inspect` in Go |
| tokens | a count of tokens | `go/scanner` in Go |
| fmtcheck | each file that is not formatted | `format.Source` |
| imports | a folder's imports on a given system | `go/build` |
| tags | a build constraint read, evaluated, written both ways | `go/build/constraint` |
| rpn | exact arithmetic on constants | `go/constant` |
| godoc | a package's documentation as text | `go/doc` |
| api | type-checks a folder and says what it exports | `go/types`, over `go/build/constraint`, `slices` and a package with two type errors |

Four more tests are of go/types' declarations, against the same calls in Go: `TestInfoIsGos` (every name's object and every expression's type, value and
addressability in a checked file), `TestTypesMadeAreGos`, `TestAGenericTypeIsGos`, and `TestWhereGoTypesPanicsIsRefused`, five programs refused where Go
panics and accepted with the question asked first. `TestAReadOfATreeStandsWhereItIsWritten` reads a child before and after a change made
through its parent. `TestGoToolsTemplatesAreGos` has Go compile each template of the thirteen files alone, with exactly its imports and its result
types, and refuse three planted faults.

## A wrong answer in the compiler

A node's own slice, read before a change of the tree and indexed after it, gave the changed element. The smallest program:

```oro
ds = File.Decls(f)              // of "package p\nfunc g() {}\nfunc H() {}\n"
ignore(ast.FileExports(f))
go.as(ast.Decl, ast.FuncDecl)(ds[0])   // H, where ds[0] was g
```

`ir/window.go`'s `winCtx.call` returned early for a pure primitive, before it recorded that the table answered is a window of the host's. The coordinator
confirmed the cause and has the repair. This branch's compiler does not have it, so the program is not among this branch's tests. For it, each
declaration that answers a table was read again in the source: `ensure r ↦ _` where Go makes the table new, and nothing where it is the node's own.
With the repair the program must be **refused**.

## A right program refused: a join takes its first arm's set

```oro
use go/fmt
use go/io
use go/os as gos
use go/strings
fn pick(b, r) { if b { strings.NewReader("abc") } else { r } }
export fn main() {
    (b, e) = io.ReadAll(pick(len(gos.Args()) > 1, io.LimitReader(gos.Stdin(), 1)))
    ignore(e)
    ignore(fmt.Println(len(b)))
}
```

is refused with *"IR_P does not verify: main: W5: %6 is go/io.Reader and flows into (if …)'s result, which is go/strings.Reader"*. With the two arms exchanged it
is compiled and prints 3. The `if`'s set is its first arm's, where it should be the larger of the two, `strings.Reader ⊆ io.Reader`. Two arms neither of
which holds the other, `gos.Stdin()` and a `strings.Reader`, meet the same message. No declaration of this group is part of it. Not repaired.

## Walls

- **A function the host keeps** (not-built.md, `callbacks-research §4`): `scanner.ErrorHandler`; `importer.Lookup`; seven fields of `build.Context`
  (`JoinPath`, `SplitPathList`, `IsAbsPath`, `IsDir`, `HasSubdir`, `ReadDir`, `OpenFile`); `comment.Parser`'s `LookupPackage` and `LookupSym`;
  `comment.Printer`'s `HeadingID` and `DocLinkURL`; `types.Config.Error`. Declared on a scratch copy as an arrow that promises nothing, a λ for
  `Config.Error` that prints is refused: *"the λ calls `go/fmt`.Println, an effect, and its host does not promise the order or the number of its calls
  (`go/go/types/Config`.`SetError~f` is not `ordered`)"*, and one that counts: *"writes a place, and the host does not promise the order of its calls (ADR
  0143)"*. Saying `ordered` would be false, since the calls come after the one the λ is given to. What `Config.Error` is for is given:
  `Config.CheckAll` answers every error.
- **A method of the program's that the host calls**: `ast.Visitor`, `ast.Walk`; an importer of the program's own (`types.Importer` is declared as a
  set with its method). No program can state one. `ast.Inspect` is `Walk` for a function, and is declared.
- **A function as an answer**: `types.RelativeTo`. Declared on a scratch copy, its use is refused with *"`go/go/types`.RelativeTo(…)[`…`] is an indexing, and
  0 <= `…` does not follow"*, which does not say what is wrong. A program writes the function at the call, as `api.oro` does.
- **`reflect.Value`**: `ast.FieldFilter`, `ast.NotNilFilter`. `Fprint` is declared at both filters Go has, none and `NotNilFilter`.
- **A pointer to a struct the package does not export**: `token.FileSet.Read`, whose decoder is given one. `FileSet.Write` is declared.
- **Deprecated, and a panic no `where` can state**: `ast.Importer`, `ast.NewPackage`, which panics of a map's file with no scope.
- **Not walls, not written**: a node's literal (`&ast.Ident{…}`) and the write of a node's field but `Ident`'s name. A program that builds trees asks for
  them. `NewSignatureType` is declared at no receiver's type parameters, and `NewInterfaceType` on a copy of the methods, which Go sorts in place.

## What failed first

- **A pure fact ends at the next effect.** `DeclareNamed(…, st)` asks `!IsNamed(st)`, which `NewStruct` promises, and a print between the two loses it: a type may
  have changed. So a program makes one from the other at once, or asks `IsNamed` again. That is right for a tree and stricter than a type's kind, which never changes.
- **A table rule given twice is two tables.** `Unbound(ps)` did not speak of the `ps` given next until `ps = alloc(array { p })`.
- **`types.Typ` is a window**: a program takes the types it needs before it makes any.
- **CheckAll's errors** were refused after the first print, until the declaration said the table is new.
- **`NewSignatureType` at no type parameters** asked `Unbound` of an empty table, and `NewInterfaceType` `DistinctMethods`; each `where` now says an empty one is enough.
- The survey refused Go's names for sets of integers, narrowed argument ranges, and an anonymous arrow in an inclusion's method.

## Gaps in the checks, not in the compiler

- `seqs_test.go`'s `agreeSeq` reads the functions that answer a sequence and no method, so eleven of go/types' are listed as differences.
- `claim_test.go`'s `namedClaim` reads no claim of a named function type without an `Option` (`ast.Filter`, `doc.Filter`, `types.Qualifier`).
- A template that names `token.Pos` alone imports `go/token`, and the check asks for the method's own package.
- `coverage.go` does not count a name with an underscore.

Each is in the test's `differs`, with its reason, and a reason that is no longer needed fails the test.

## Not run by a program

These are typed by Go and compared with the survey, and no program called them: `ast.PreorderStack`, `ast.FilterDecl`, `ast.FilterPackage`,
`ast.MergePackageFiles`, `ast.CommentMap`, `printer.Fprint` and its `Config`, `scanner.ErrorListVar`, a walk of a comment's tree; in go/types ten of the eleven
sequences, `CheckExpr`, `NewAlias`, `AddMethod`, `SetUnderlying`,
`Info.Implicits`, `Scopes`, `Selections`, `Instances` and `InitOrder`, `WriteSignature`, `WriteExpr`, `Offsetsof`, `Alignof`, and `importer.Default` and `For`.

## Paid and bought

| | |
|---|---|
| compiler, language lines | none |
| declarations | thirteen files, 2,452 lines, 1,106 templates |
| programs | nine, 676 lines |
| emitted text of other programs | not measured; no file they use was changed |
| compile time of the nine | not measured |
| check time | the new tests by `go test`, on a busy machine: 21 s in `cmd/build` (`TestApiSaysWhatAPackageExports` 4.4 s and `TestWhereGoTypesPanicsIsRefused` 3.3 s are over the two seconds asked), 24 s in `gauntlet/stdlib` |
| rule made less general | none |

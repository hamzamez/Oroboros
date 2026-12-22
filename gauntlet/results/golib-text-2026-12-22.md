# golib, text: templates, text protocols, mail, patterns, tokens (2026-12-22)

Nineteen packages of Go 1.27.5's standard library, each program first. Declarations by hand from the Go source, in `targets/go/`.

## The packages

Counted by `gauntlet/stdlib/coverage.go`'s rule, on a copy that also lists the four packages new here and reads a name's `_` as the `-` the loader holds it by. The copy is not in the repository.

| package | names | before | now | what is left |
|---|---|---|---|---|
| text/template | 36 | 2 | 35 | Must |
| text/template/parse | 152 | 0 | 147 | Pos, NodeType and Mode are integers here, with no name of their own, so their types and the two methods on them |
| html/template | 54 | 0 | 53 | Must; ErrorCode an integer 0 to 12; FuncMap is text/template's, the same type, counted here |
| net/textproto | 57 | 2 | 57 | |
| mime | 13 | 10 | 13 | a decoder's CharsetReader, a field: a wall |
| mime/multipart | 27 | 18 | 27 | |
| net/mail | 15 | 12 | 15 | |
| regexp | 48 | 44 | 46 | MustCompile, MustCompilePOSIX |
| regexp/syntax | 94 | 0 | 90 | Op, InstOp, Flags and EmptyOp are integers here |
| text/scanner | 31 | 0 | 30 | Position.IsValid, a method of the pointer; Error and IsIdentRune, fields: walls |
| fmt | 29 | 23 | 28 | FormatString; ScanState's Token |
| strconv | 40 | 38 | 40 | |
| bytes | 99 | 97 | 99 | |
| bufio | 77 | 76 | 76 | Scanner.Buffer on the program's own buffer; BufferOf is it on the host's |
| errors | 7 | 6 | 6 | As; AsType is the same search |
| unicode | 312 | 302 | 312 | |
| strings, log, text/tabwriter | 137 | 137 | 137 | |

In text/template/parse, 88 of the 147 are the nodes' String, Copy, Type and Position, declared once in Node and included in each: that count is by hand from the list of what the tool calls missing,
since it does not read an `include`.

The published coverage shows unicode at 219 of 312. 83 of the 93 it calls missing were declared already: a name with `_` is held with `-`, and the tool compares them as they are.

`go/builtin.oro` gained three host types that packages share: `complex128` with `complex`, `real` and `imag`; `Strings`, a table of texts as an `any`; `Fields`, a `map[string]any`.

## The programs

| program | what it does | packages |
|---|---|---|
| `examples/text/render.oro` | a template over a JSON text | text/template, encoding/json |
| `examples/text/uses.oro` | the fields, functions and templates a template asks for, by a stack over its tree | text/template/parse |
| `examples/text/rows.oro` | an HTML page of a stream of JSON values | html/template |
| `examples/text/dict.oro` | a client of a dictionary server, RFC 2229 | net/textproto |
| `examples/mail/parts.oro` | the parts of a mail message, by a stack of readers | net/mail, mime, mime/multipart |
| `examples/mail/attach.oro` | a message of a text and files | the same, and quotedprintable, base64 |
| `examples/text/rxinfo.oro` | the least length of a pattern's match, a shortest path in its compiled graph | regexp/syntax |
| `examples/text/todo.oro` | the notes in a source's comments | text/scanner |
| `examples/text/mixed.oro` | the words written in two scripts | unicode |
| `examples/lines/wide.oro` | the lines wider than N, past the Scanner's 64 KiB | bufio |
| `examples/num/iq.oro` | the mean and power of complex samples | strconv |

929 lines. `oro build` says of the eleven that all 126 integer operations are proven inside their word, and 38 of 43 loops proven to end. The five left are one each in uses, todo, mixed, parts
and attach.

Each has a test in `cmd/build` that runs the built program and compares with what Go computes: Go's own package on the same data (render, rows, parts, attach, iq, wide), Go's recursion where the
program has a stack (uses, parts), another package (todo against go/scanner), or the meaning itself (rxinfo against the matcher, over every text of a and b up to 9 letters; mixed against
the scripts' sets). `dict` talks to a server on 127.0.0.1 that the test makes.

## Checks added

- `TestTheTextPackagesTemplatesAreGo` compiles every template of eleven of these files with Go, each at the types its header says, and every axiom `T ⊆ S` over their sets. The survey declares no
  field's read, no conversion and no call with an `any`, and nothing checked Go's axioms against Go before. Its faults: a field that is not there, a result of another type, a false axiom.
- The check against the host reads `map[K]V`, and `uint` as 0..2^64-1. Faults: a wrong element, a wrong key, another package's type, a result past either end.
- It accepts a result's range narrower than the host's, by its own rule for every integer, so a wrong narrowing is not its to find.

## What failed first

- `uses` made a deep copy of the tree for each of its stack's 65,536 places, and ran out of memory on a template of 65,537 nodes. The test found it; one copy is bound first now.
- net/textproto was committed (`e1fd1c32`) with two findings of the host check standing. The `-run` pattern had selected no sub-test of that package, and its pass was taken for a pass. Fixed in
  `eef80b3f` and `74468128`, and the whole test has been run since, not a pattern.
- `rxinfo` counted a class of no character as an instruction that reads one, so `[^\x00-\x{10FFFF}]` had a least match of 1 where nothing matches.
- `mixed` remembered two scripts and said a third's return twice. It keeps a set of them now.
- The regexp file said that Longest would make every match impure. A pure call reads its object where it stands, and the test shows a match made before Longest is not moved past it.
- The unicode file said a CaseRange's Delta cannot be read. Go lets a program index it.

## Walls

- **A function the host keeps**: a template's FuncMap ("a function is a function, but go.Value is required here"), a Scanner's SplitFunc ("a function is a value of staging, and here the program
  would hold one"), mime's CharsetReader, text/scanner's Error and IsIdentRune. A template can call no function of the program's; it has Go's own nineteen.
- **A buffer lent past the call**: bufio's Scanner.Buffer.
- **A family with a cell**: errors.As ("`go/errors`.As takes 2 argument(s), given 1").
- **Methods of the program's**: fmt's State and ScanState reach only a Formatter's and a Scanner's methods.
- **A panic no `where` can say**: the Musts, by the precedent, since a program writes `expect`. Declared, with the panic in the comment: Template.Option on an unknown option, a Pipeline's End out of its turn.

## Bugs found in the compiler

- **B1** Two packages of one last name in one program, crypto/rand and math/rand/v2, make Go that does not compile: "rand redeclared in this block". The coordinator has it. No program here waits for it.
- **B2** A host set whose name holds "any" is taken for one with an open part: `map_string_any` was refused with "cannot determine a type for the value of". `ir/verify.go:118` and
  `ir/final.go:966` look for the three letters.
- **B3** A buffer's elements have the type of its first values, and a store of another type of the wider set makes Go that does not compile: a `*bytes.Buffer` first and an `*os.File` after,
  "cannot use v8 (variable of type *os.File) as *bytes.Buffer value". `uses` begins its stack with a Node for that reason.

## Paid and bought

The compiler and the language: no line. Emitted text of the programs that were there: not measured here, every `fn`, `set` and `axiom` line there before is there now as it was, but one: multipart's
Part is a Closer and a ReadCloser too. Compile time and run time of
the new programs: not measured. Four declaration files are new.

## Not done

- No program or test here calls Form, FileHeader, AddressParser, NextRawPart, ParseFS, Clone, AddParseTree, a RangeTable or a SpecialCase of the program's own, or bytes' AvailableBuffer. They are checked against the
  host's types and not run.
- No whole check, no whole test suite, no other target. Run and passed on the last tree: the host agreement over every hand declaration, the templates against Go, the quantified promises, the
  inventory and the language's constructs in `emit`, and the programs' tests.
- In `gauntlet/stdlib/coverage.go`: the four new packages in its list, and the `_`.

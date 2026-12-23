# Go's functions that the host keeps: net/http, flag, database/sql, slog, templates, tls, testing and Go's own tools, 2026-12-23

**What it was.** The first round over Go's library left the names that take a function the host keeps beyond the call, since only `HandleFunc` showed how one is written
(ADR 0267, 0269; [sharedcell](sharedcell-2026-12-23.md)). This step takes them by package, each kept function read in Go 1.27.5's source: when it is called, and from which goroutine.

**The rule used.** A function a declaration does not give back (`ensure f' ↦ _` left out) is kept. Where the document or the source says it runs inside a later call of the
program's own, one at a time, its set is `ordered`, and a sentence of `go doc` says so in `callbacks-go-markers.txt`. Everywhere else its calls may overlap: the function holds only what is
`Shared`, and counts through a step a `var` is lent to. No method of a type that has such a field is `pure`.

## The packages

The numbers are `coverage.go`'s, which counts a name under Go's own spelling only.

| package | names | before | now | what is left |
|---|---:|---:|---:|---|
| net/http | 271 | 265 | 268 | two named integers; `HandlerFunc.ServeHTTP`, whose functions answering an error wait too (wall 1) |
| net/http/httptrace, httputil, cgi, fcgi, httptest | 62 | 62 | 62 | nothing; the functions they keep are declared since, 16 of ClientTrace and 4 of ReverseProxy |
| expvar | 36 | 10 | 13 | the language's own names Int, Float, String and Map, declared as IntVar and the rest |
| flag | 80 | 57 | 58 | the 18 `…Var` that keep a cell of the program's, Var |
| log/slog | 136 | 131 | 135 | Kind, a named integer |
| database/sql | 120 | 97 | 116 | Out and ConvertAssign (a cell kept), ScanType (reflect), Null as a type |
| database/sql/driver | 49 | 23 | 44 | Bool, Int32, String (the language's names), IsolationLevel, RowsColumnTypeScanType |
| text/template, html/template | 90 | 86 | 86 | Must twice, ErrorCode, html's alias FuncMap; FuncMap's functions are declared since |
| crypto/tls | 166 | 160 | 160 | four named integers, the two Contexts; four of Config's callbacks are declared since |
| crypto/x509 | 149 | 139 | 142 | five named integers, two names of encoding/asn1's type |
| net/rpc | 37 | 31 | 33 | Client.Go and Call (a channel of the program's), Request and Response (a codec's) |
| text/scanner | 31 | 30 | 30 | `Position.IsValid`, on a pointer; `p.Line > 0` is it. Error and IsIdentRune are declared since |
| testing | 118 | 104 | 115 | MainStart, InternalFuzzTarget, F.Fuzz |
| go/scanner | 20 | 15 | 16 | three methods declared on ErrorListVar, a named integer |
| go/types, go/build, go/doc/comment | 449 | 422 | 422 | see the walls; Config.Error, four of Context's functions, LookupSym, HeadingID and DocLinkURL are declared since |
| net, net/netip, regexp, regexp/syntax, text/template/parse, testing/quick, crypto/dsa, pkix, go/ast, token, constant, doc, importer, parser, printer | 1,153 | 1,108 | 1,108 | nothing written: each name left is behind a wall below |

A function that sets a field, `SetConnState`, is no name of Go's, so most of what this step declares is in no count. Over the library: 7,381 of 9,134 names before, 7,449 now.

`mime/multipart`'s Form was declared as never absent, and `Request.MultipartForm` needs it absent; its niche is stated in that file, which is no package of this step.

## The programs

Each is built and run by a test of `cmd/build`, and compared with Go over the same input.

| program | what it does | what it needs |
|---|---|---|
| `examples/net/gateway.oro` | one address before several servers, counts its answers and connections | ReverseProxy's three functions, ConnState, expvar.Func |
| `examples/net/hops.oro` | says each redirection and the connections reused | CheckRedirect, ClientTrace |
| `examples/net/trust.oro` | a TLS server's certificate under a clock, a domain and a key of the caller's | Config.Time, VerifyConnection, AddCertWithConstraint |
| `examples/net/smoke.oro` | a site's smoke test, as a test binary | testing.Main, T.Run, T.Parallel |
| `examples/db/caps.oro` | what a driver can do | Conn.Raw and 18 optional interfaces |
| `examples/text/bill.oro` | a bill from a template, with arithmetic and columns | FuncMap, in text and html |
| `examples/text/cfglint.oro` | the mistakes of configuration files, with their places | Scanner.Error, IsIdentRune |
| `examples/os/relog.oro` | a log filtered, its secrets hidden | ReplaceAttr |
| `examples/gosrc/typeck.oro` | every mistake of a Go package | go/scanner's ErrorHandler, go/types' Config.Error |
| `examples/gosrc/notes.oro` | a note in Go's comment syntax as a page, its terms linked | LookupSym, HeadingID, DocLinkURL |

They are 875 lines. All their integer operations are proven; the loops not proven to end are those that read until a host says so.

## What failed first

- `ConnState`'s template called the program's function with Go's `http.ConnState`, which the function does not take. The template is now a Go function that converts and calls.
- `Attr.none()`, `Level.UnmarshalText` and the like were first written as functions that answer a new value. The check compares a name with Go's own, so those with Go's name write
  their receiver, `inout`, as `time.Time`'s do; and a literal has a name of its own, `Of`.
- `Printer.HTML` and `Printer.Markdown` were `pure`. They call a function of the program's since, so they are not.
- `LevelVar.Level`, `Leveler.Level` and the handlers' `Enabled` were `pure`, and a LevelVar may be written from another goroutine: they are not.
- `go/types` was first said to call Error in order. No sentence says from which goroutine, and the check refused it, so it is not `ordered`.
- An axiom `B ⊆ TB` compares the functions' sets by name, so `Cleanup` takes one set, CleanupFunc, on all four types.

## The walls

1. **A function answers one value.** Those that answer a value and an error, or two values: Transport's Dial, DialContext, DialTLS, DialTLSContext, GetProxyConnectHeader and a Proxy of
   the program's; Request.GetBody; tls.Config's GetCertificate, GetClientCertificate, GetConfigForClient, WrapSession, UnwrapSession, GetEncryptedClientHelloKeys; a template's function that
   fails; go/importer's Lookup; go/build's OpenFile, ReadDir, HasSubdir; comment.Parser's LookupPackage; a test Matcher of the program's; net.Resolver's Dial. The refusal:
   "a value of result.Result is several values where one is wanted: take it apart with `case … { 'ok(x) -> …; 'err(x) -> … }`".
2. **A host's object nobody writes after it is made, whose type no sentence says may be shared.** A `url.URL` parsed once cannot be held by a function whose calls overlap: "the function holds
   a value, `go/net/url`.URL, from outside it, and its host may run two calls of it at once". gateway.oro parses it in the function.
3. **A method the host calls on a value of the program's**: flag.Var and TextVar, a slog.Handler or LogValuer, a driver, an rpc service or codec, a ResponseWriter that wraps another, ast.Walk's Visitor, a types.Importer.
4. **A cell of the program's that the host keeps**: flag's `…Var`, sql.Out, ConvertAssign; Client.Go's channel.
5. **reflect.Type and reflect.Value are not declared**: ColumnType.ScanType, RowsColumnTypeScanType, ast's NotNilFilter and FieldFilter, testing/quick's three, F.Fuzz.
6. **A named integer type** (about 35 names: ConnState, SameSite, Mode, Pos, Token, Kind, Op …): `aliasesAgree` refuses a set that names one. Its values are declared as integers.
7. **A name of the language's** (ADR 0159): expvar's and go/types' and go/constant's and driver's Bool, Int, String, Map, Array, Tuple. The types have other names here.
8. **A function that answers a function**: types.RelativeTo. A program writes it at the call.
9. **The survey's own**: the check of an interface's methods reads no function among a method's arguments, so `TB.Cleanup` is on T, B and F alone.
10. **Other packages' types**: net's six SyscallConn, and the three Controls, need `syscall.RawConn`; x509's OIDFromASN1OID and EqualASN1OID need `encoding/asn1`'s.
11. **Not looked at further**: TLSNextProto's two maps of functions; testing.MainStart, whose first parameter is an interface nobody outside Go can write; Go's `Must…`, which `expect` replaces.
12. **A `[]any` inside an any has no reader**: `go.as(go.Value, Array(go.Value))` says "`Array` is not bound", so a template's function cannot take a JSON list apart.

## Bugs of the compiler found

- **A nil pointer.** A kept function inside a definition that has an `inout` parameter which the function lends on stops the compiler in `ir.(*Func).Clone`, from `ir.CompleteGuarded`:

  ```oro
  use go
  use go/net/http
  fn one(n ∈ 0..100 inout) { n := if n < 100 { n + 1 } else { n } }
  fn wrap(n ∈ 0..100 inout) { http.HandleFunc("/", fn(w, r) { one(n) }) }
  export fn main() { var hidden := 0; wrap(hidden) }
  ```

- **A segment given to a host is copied, and the copy refused.** With `b` a table of `slog.Attr` made before the `if`, `if len(a) > 1 { slog.LogAttrs(ctx, level, "m", b[1:]...) }` is refused, "tabulate size
  [-1, 9223372036854775806]: below 0", though the segment itself is proven; with `b` made inside the `if` it is accepted, and Go's text makes a second table (tables.md §14.5 says no element is copied).
  `FlagSet.Parse(f, if len(av) > 0 { av[1:] } else { av })` is refused in the same words.

## The checks run

Read and passed, over the tree this document is committed with: `TestHandDeclarationsAgreeWithTheHost`, `TestEveryHandModuleIsListed`, `TestEveryTemplateIsGos`, `TestAnAppendTakesItsBuffer`,
`TestEverySharedTypeIsItsHostsSentence`, `TestEveryKeptCallbackIsCalledLater`, `TestEveryAxiomOfTheHandLayerIsGos`, `TestEveryCallbackMarkerIsItsHostsSentence`,
`TestEveryOrderedCallbackIsItsHostsSentence`, `TestExpvarsRenamedTypesAgree`, `TestEveryFieldReadIsTheFieldsType`, `TestGoToolsDifferences`, `TestGoToolsTemplatesAreGos`; the eleven tests of the
programs above; and nine tests of programs that were here, on the changed packages. Not run: `cmd/check`, any package's whole suite, the emission's comparison.

Two checks were changed. `checkKeptLater` (callbacks_test.go) reads the markers file's last column, the entry of `go doc` where a field's sentence is. `goSpelling` (golib_gotools_test.go) spells a function
that answers nothing.

## Paid and bought

| | |
|---|---|
| compiler, language | none |
| emitted text of programs that were here | none changed: the 48 that use a changed package print the same Go, byte for byte, before and after |
| compile time, run time, code size | not measured |
| bought | 68 of Go's names, about 60 setters of functions Go keeps in a field, ten programs |
| rule made less general | none |

## Not done

- The four declared on go/build's Context (JoinPath, SplitPathList, IsAbsPath, IsDir) and most of ClientTrace's sixteen are compiled by Go and run by no program.
- `crypto/x509`'s addresses in a certificate (IPAddresses and the two IP ranges) likewise.
- An rpc service in the program's own code (wall 3), so `Server.ServeHTTP` is compiled and not run.

# net/http and its children, expvar, testing and its (2026-12-22)

Go 1.27.5's fifteen packages of the client, the server and the tests, declared by hand from the source, each file's header its algebra. One wall stops most of
what is left: a function the host keeps and applies on goroutines of its own. A server of handlers the host has needs none, and is a program here.

## What is declared

Names are the package's constants, variables, functions and types, by Go's manifest. A method or a field that is missing is in the last column.

| package | names | before | now | what is not, and why |
|---|---|---|---|---|
| net/http | 188 | 0 | 185 | `HandleFunc`, `HandlerFunc` (wall 1), `CloseNotifier` (wall 3); methods and fields below |
| net/http/httptest | 10 | 0 | 10 | `Server.TLS`, `Certificate` wait; `HeaderMap`, deprecated |
| net/http/httputil | 18 | 0 | 18 | `ReverseProxy`'s `Rewrite`, `Director`, `ModifyResponse`, `ErrorHandler` (wall 1) |
| net/http/cookiejar | 4 | 0 | 4 | a `PublicSuffixList` of the program's (wall 2) |
| net/http/httptrace | 7 | 0 | 7 | `ClientTrace`'s sixteen fields (wall 1) |
| net/http/cgi | 4 | 0 | 4 | |
| net/http/fcgi | 4 | 0 | 4 | |
| net/http/pprof | 6 | 0 | 6 | |
| expvar | 15 | 0 | 14 | `Func` (wall 1) |
| testing | 27 | 0 | 18 | `Main`, `MainStart`, `RunTests`, `RunBenchmarks`, `RunExamples`, the four `Internal…` (wall 1); `Cleanup`, `T.Run`, `F.Fuzz`; `Cover`'s fields |
| testing/fstest | 3 | 0 | 3 | `MapFile.Sys` |
| testing/iotest | 10 | 0 | 10 | |
| testing/quick | 8 | 0 | 5 | `Check`, `CheckEqual`, `Value` (wall 4) |
| testing/synctest | 3 | 0 | 3 | |
| testing/slogtest | 2 | 0 | 0 | both take a `log/slog` `Handler`, which this branch does not have; `Run` keeps functions too |

**Waiting for another branch**, no wall: `Server.TLSConfig`, `Transport.TLSClientConfig`, `Request.TLS` and `Response.TLS` (crypto/tls); `httptest.Server.Certificate`
(crypto/x509, now in lib-crypto); `Request.FormFile` and `MultipartForm` (mime/multipart's `File`, `FileHeader`, `Form`, now in lib-text); `slogtest.TestHandler`
(log/slog, now in lib-files); `quick.Config.Rand` (math/rand).

**The names that differ from Go's.** expvar's `Int`, `Float`, `String` and `Map` are `IntVar`, `FloatVar`, `StringVar` and `MapVar`: `Int` is the language's, and a module's set may
take no such name (ADR 0159). A struct's literal at some of its fields is `ServerOf`, `CookieOf`, `DirOf`, `HandlerOf`, `NewClient`, `NewTransport`; a field written is `SetF`.

## Programs

| program | what it needs | its test, against Go |
|---|---|---|
| `examples/net/fetch.oro` | Request, Transport, Client, Cookie, Response | `fetch_test.go`: 18 requests to a server that says back what it was sent, each compared with the one Go's client makes |
| `examples/net/serve.oro` | ServeMux, FileServer, StripPrefix, RedirectHandler, TimeoutHandler, cgi, expvar, pprof, net.Listener | `serve_test.go`: 12 requests to it and to the same term of Go's handlers; the CGI child's answers against the file |
| `examples/net/lookup.oro` | cgi.Request, FormValue | the same test |
| `examples/net/replay.oro` | ReadRequest, cookiejar, httputil's dumps | `replay_test.go`: a session recorded by Go, its cookies set, carried and taken away |
| `examples/net/site.oro` | httptest's recorder | `site_test.go`: 14 paths, against Go's file server over a connection |
| `examples/net/proxy.oro` | httputil.ReverseProxy, MaxBytesHandler | `proxy_test.go`: 12 requests, against Go's own proxy before the same server |
| `examples/testing/fscheck.oro` | fstest.TestFS, MapFS | `hosttesting_test.go`: against TestFS, and by the definition of a tree |
| `examples/testing/cuts.oro` | iotest | the same: a gzip read four ways, cut short, and changed |
| `examples/testing/speed.oro` | testing.Benchmark, AllocsPerRun | the same: 37 runs asked, 37 said, no allocation |

Every connection is to 127.0.0.1. Declared and used by no program: fcgi, httptrace, synctest and quick, whose templates Go's compiler has read
(below) and nothing has run.

## The check

- The rows are in `gauntlet/stdlib/golib_http_test.go`. The survey generates no field read, so each was exempt from every comparison. **`TestEveryFieldReadIsTheFieldsType`** now
  compares each `%s.F` of the whole hand layer with the manifest's line of F, and found none wrong; its fault is `Request.Method` said to be a Boolean.
- `tooling_test.go` learned five readings, each with its fault or its case in `TestAStatementThatNeverReturnsAgrees`: a statement into `()` or ∅; a pointer to another package's type; an
  interface's variadic method; a proposal's number after a method with no result, which had been read as its result; and `os.FileInfo`, an alias of `fs.FileInfo`.
- Each template of the fifteen files was given to Go's compiler by lib-files' `TestEveryTemplateIsGos`, borrowed and not committed: all compile. To keep it, add these packages to its
  `filesPackages` after the merge.

## What failed first

- `Server`'s `ServeHTTP` through `include` answered a `Handler`, not the server: the check refused every such method, and each type now says its own.
- `T.Run` was declared `calls 1`. Its f goes on after Run has answered where it calls `Parallel`, so the promise was false, and the name is withdrawn.
- `speed` measured nothing: `ignore(sha256.Sum256(data))` is a pure call nobody reads, and is erased, as it should be. It writes to a kept digest now.
- `TestFS` over a fresh directory of Windows' finds its times inconsistent for a moment, Go's own call too: the test sets them.

## Walls

**1. A function the host keeps and applies on its goroutines.** The smallest server:

```oro
export fn main() {
    var n := 0
    http.HandleFunc("/", fn(w, r) {
        n := n + 1
        ignore(fmt.Fprintf(w, "asked %d times\n", n))
    })
    ignore(log.Println(http.ListenAndServe("127.0.0.1:8080", http.DefaultServeMux())))
}
```

Declared with `handler ∈ HandlerFunc kept`, the load refuses: *"`go/net/http`.HandleFunc keeps the function it is given, and target go's `kept` is not built (ADR 0193): it is
JavaScript's, whose closure lives as long as the host holds it"*. Declared as a callback of the call, which it is not: *"the function given to `go/net/http`.HandleFunc writes a place, and
the host does not promise the order of its calls (ADR 0143)"*, and without n, *"the λ calls `go/fmt`.Fprintf, an effect, and its host does not promise the order or the number of its calls"*.

It stops `HandleFunc`, `HandlerFunc`, `ServeMux.HandleFunc`, `RegisterOnShutdown`, `SetStateHook`; the function fields of Client, Transport, Server, Request, HTTP2Config, ReverseProxy and
ClientTrace; `expvar.Func`; `Cleanup`, `T.Run`, `InternalTest` and the runners that take them. callbacks-tier1-research.md counts it as E, and not-built.md has it by name.

What a design has to answer, beyond browser-research's three theorems. Theorem 1 (the state is static) carries over. Theorem 2 does not: handlers run while `main` is blocked in
`ListenAndServe`. Theorem 3 does not: two activations overlap, so there is no one order to be the input.
- **Which λ is safe as it is.** One that writes no shared place and captures immutable values. It writes only w, which is its own. That half needs a kept function and no
  synchronization, and it serves every program whose state is a file or a database.
- **How state is shared.** A process, a Mealy machine whose inputs are the requests (concurrency-research.md, ADR 0081), or a host's atomic: `expvar.Int`'s `Add` commutes, so its order
  is seen by nobody. The counter above is that case.
- **Which host operations may meet.** Whether two calls on one object may overlap is a promise a declaration cannot make today: `log.Logger` may, `bufio.Writer` may not.
- **What the activation is lent.** w, r and r's body are the handler's until it returns, and no longer.
- **What a failure is.** net/http recovers a handler's panic, so `-checked`'s trap ends one request and not the program.
- **How it stops.** `Server.Shutdown` is called while `Serve` blocks, so by another goroutine.

The two ways that need no such function are not workarounds of it: a CGI program is a handler with a process of its own (`lookup.oro`), and one connection at a time is lib-net's
`tcpmap.oro`.

**2. An interface the program implements**: a `Handler`, `RoundTripper`, `CookieJar`, `FileSystem`, `PublicSuffixList`, `BufferPool`, `quick.Generator` or `expvar.Var` of its own. A function at a `Handler`'s
place: *"a function is a value of staging, and here the program would hold one"*.

**3. A channel**: `CloseNotifier`, `Request.Cancel`, both deprecated for a context.

**4. A function as Go's `any`**, read by reflection: `quick.Check`, `CheckEqual`, `F.Fuzz`. *"argument 1 of `go/testing/quick`.Check: a function is a function, but go.Value is required
here"*. The language has its own answer to what Check asks, a claim proven.

**5. A callback in an order the host does not state.** `expvar.Do` and `MapVar.Do` are declared, and refused with any effect: *"the λ calls `go/fmt`.Println, an effect, and its host does not
promise the order or the number of its calls"*. The source sorts the keys and go doc does not say it. `B.RunParallel` is the same: a λ that calls `PB.Next` is refused, though the
`PB` is its own activation's, as a handler's w is.

## Bugs

1. **A Go program runs as Go 1.21's: a wrong answer.** `emit/target.go` writes `go 1.21` in the program's go.mod, so Go gives it that version's GODEBUG defaults, 26 settings. In
   `serve.oro` the mux's `"/{$}"` answered 404 where Go answers 302. The coordinator is fixing it; `serve_test.go` sets GODEBUG for its child until then.
2. **A table is built again at each turn of a loop.** `data = array { k % 251 : k ∈ 0..65535 }` before a loop whose body gives `data` to `Hash.Write` is allocated and filled in the
   loop, 100 times for 100 turns; in a λ the host applies, at each application. The answer is right and the work is not where it was written (ADR 0071).
   `speed.oro` measured CRC-32 at 109,683 ns so, and at 3,065 ns over a table the host made.
3. **A method that names no package imports one.** 604 templates in 52 of the hand files import what they do not name, and a program that has the object from elsewhere is
   refused by Go: `Buffer.Len(ResponseRecorder.Body(w))`, `"bytes" imported and not used`. Those written here have none.
4. **A callback's hidden name collides.** `fn Do(f ∈ fn(…) ())` in a module and in its child: *"a bare Do~f in go/expvar/MapVar is declared by two scopes on its chain"*, of a name nobody wrote. One
   parameter is renamed `each`.

## Paid and bought

| | |
|---|---|
| compile time | `gen` of `hello.oro`, five runs each on a busy machine: median 624 ms without these files, 663 ms with them, since a target is loaded whole |
| run time, code size, proofs, refusals, emitted text | none of the corpus: no compiler change. The emission step was not run |
| lines | 1,323 of declarations, nine programs, six test files |
| owed | the names that wait; a program for fcgi, httptrace and synctest |

# The browser's network, storage, cryptography and workers, 2026-12-24

The standards a page reaches outside itself by: fetch, URL, streams, encoding, files, IndexedDB, web storage, web cryptography, sockets, WebRTC, workers,
locks, push, performance, credentials, payment, WebAssembly. They were declared from their WebIDL. This step wrote programs that need them, then said what
WebIDL does not: what throws, what a call keeps or writes, what is pure, and what is left unsaid.

## The programs

Eight pages, 762 lines, in `examples/page/`. Each has a test in `cmd/build/page_NAME_test.go`, run in headless Chrome from 127.0.0.1.

| program | what it does | compared with |
|---|---|---|
| shelf | fetches a list as JSON; no network, a 404 and a text that is no JSON are each shown; a late answer is dropped | the list served |
| notes | keeps notes in localStorage, follows another page's change, says when the store is shut or full | the store itself |
| contacts | an address book in IndexedDB, found by the start of a name | the names, sorted |
| tail | reads a stream piece by piece, a letter cut between two pieces; ended, cut short, stopped | what the server sent |
| signed | verifies a message's HMAC-SHA256 | Go's `crypto/hmac` |
| chat | a WebSocket chat that joins again when the line falls | a server of about 60 lines of Go in the test |
| hash | a text's SHA-256 as it is typed, a late answer dropped | Go's `crypto/sha256` |
| link | an address's host, path and parameters, and the address without its trackers | Go's `net/url` |

## What was said

`gauntlet/stdlib/browser/prose_net.tsv` has 162 rows, each an expression Chrome ran. None was read in a standard.

| kind | rows | where |
|---|---|---|
| throws | 70 | an address, a header, a label, a pattern or a key range a person or a server may give; a store that is shut or full |
| promises | 82 | tables of octets a call copies or leaves as they were; lists nobody writes after |
| pure | 8 | Blob's size and type, File's name and time, CryptoKey's type and extractable, URL.canParse |
| answers | 2 | getRandomValues and encodeInto, which write the table lent to them |

- `where`, which needs no row: a redirect's status, a socket's closing code, a database's version from 1, 65,536 octets for getRandomValues.
- 31 files begin with what they are, their laws and what they do not say.

Not said on purpose, since only a wrong program meets it: a call on a database after its transaction, a key that is none, `result` before its event,
`WebSocket.send` before it opens, a second reader of a locked stream, a value that cannot be cloned.

## Walls

1. **A function cannot ask for itself again.** Reading a stream is `read().then(again)`, and recursion is refused. tail and chat go round by an event on an
   `EventTarget` of their own. It works and is not what a programmer would write.
2. **A cell that functions share holds no host object**: "a kept function's state is a record of integers of the word, booleans and strings (ADR 0193)". A page
   cannot keep its present socket, database or AbortController. Written in the λ itself, the refusal says that the state "is lent nowhere (ADR 0133)", which
   is not the cause.
3. **Promises do not compose.** `then` answers nothing: no chain, no `all`, `race` or `resolve`, a failure function at each level, and a failure lost in
   silence where `then` is used alone. A stream's sink or source answers a promise, so none can be written.
4. **A value of JSON is awkward to read.** There is `as` for interfaces; a text, a number and a list go through `js.typeof` and `js.at` by hand.
5. **The functions a WebAssembly module exports cannot be called**: they are in a Value.

## Faults in the compiler

- **`browser.as` of a dictionary** builds and stops at run: `browser.as(browser.JsonWebKey)(v)` is `x instanceof JsonWebKey`, a ReferenceError.
- **A lent cell's set is lost where the λ writes it.** `fn up(t ∈ browser.EventTarget, n ∈ 1..60 inout) ()` whose listener does
  `n := if k < 30 { 2 * k } else { 60 }` is refused, 2 * k not proven; as a step of its own, `grow(n)`, it is taken.
- **The claim of a lent cell is not known of what is read from it.** `fn next(n ∈ 0..2^50 inout) () { n := (n + 1) % 2^50 }`, called in a listener, is built, and
  computes in `BigInt`: only the notes of the build say so. And two reads in a row are not known to be one number: `if n < 2^50 { n + 1 } else { 0 }` is refused, and
  `k = n; if k < 2^50 { k + 1 } else { 0 }` is taken.
- `js.get`, `js.at` and `JSON.stringify` are declared pure in `targets/js`, and read what may change; `js.get` of null throws.

## The generator

- A function that answers `Promise<undefined>` should answer `()`, as no promise can be made here.
- `Response.new1` has no arm for an ArrayBuffer. `EventSource.new` throws at an address that is none; it is another's standard.

## Found, and mended on `next` while this was written

A header's set took a host's object of another set, `show(Blob.new())` at `Array(0..255)` printing `undefined`, the one wrong answer found; an ArrayBuffer could not be
read; `use browser/Cache`, and four other modules, were refused whole; a promise's functions were not `ordered`; the check asked nothing of a constructor of an
EventTarget. The first, the second and the third were met again here and are as they should be ([objectset](objectset-2026-12-24.md)).

## Checks

The declarations' test passes on this tree. Twice it had failed, "Chrome came to no end of the rows", by a row of this step: it waited for a refused connection, which takes
real time while Chrome's clock runs on, up to 9 of the 20 seconds a run has. It waits for nothing now, and 145 rows took 0.4 s of that clock in each of six runs, where they
had taken 1 to 9.7.

The eight pages' tests pass one at a time, in 55 s. **Side by side on a loaded machine they may fail**: once, with the processor at 96% from other work, five of eight did, each by
"WaitDelay expired before I/O complete". Chrome had ended well, and its children held its output past the 5 seconds `program` allows, which `inChrome`
(`cmd/build/page_test.go`) takes for a failure. Taking `exec.ErrWaitDelay` for no error there, since what the page says is judged after, all eight passed side by side, once; the
machine may have been freer. That file is not this step's, so the change is proposed and not made.

Two claims were tried and withdrawn: that `encrypt` and `decrypt` by RSA-OAEP's bare name leave the octets as they were. Making the key takes real time, Chrome's
clock runs on, and the rows came to no end. Nothing was seen against them.

## Paid and bought

Bought: eight pages, 162 shown sentences, five walls. Paid: no line of the compiler. The declarations' test took 27 to 57 s, more than
its rows alone explain, and was not timed quietly. A definition lent cells and used twice is written out twice: shelf's 101 lines are about 300 of
JavaScript, owed. Compile time was not measured.

## Not done

- No page for WebRTC, though two connections in one page would have done. None for WebTransport, push, notifications, credentials or payment: each asks a person,
  a server over HTTP/3 or an account.
- No page for workers, locks or the Cache: a program of each was built and its JavaScript read, not run.
- A service worker's own side is not declared for a program.

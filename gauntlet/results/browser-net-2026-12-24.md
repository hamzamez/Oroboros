# The browser's network, storage, cryptography and workers, 2026-12-24

The standards a page reaches outside itself by: fetch, URL, streams, encoding, files, IndexedDB, web storage, web cryptography, sockets, WebRTC, workers,
locks, push, performance, credentials, payment, WebAssembly. They were declared from their WebIDL. This step wrote programs that need them, then said what
WebIDL does not: what throws, what a call keeps or writes, what is pure, and what is left unsaid.

## The programs

Seven pages, 711 lines, in `examples/page/`. Each has a test in `cmd/build/page_NAME_test.go`, run in headless Chrome from 127.0.0.1.

| program | what it does | compared with |
|---|---|---|
| shelf | fetches a list as JSON; no network, a 404 and a text that is no JSON are each shown; a late answer is dropped | the list served |
| notes | keeps notes in localStorage, follows another page's change, says when the store is shut or full | the store itself |
| contacts | an address book in IndexedDB, found by the start of a name | the names, sorted |
| feed | reads a stream piece by piece, a letter cut between two pieces; ended, cut short, stopped | what the server sent |
| signed | verifies a message's HMAC-SHA256 | Go's `crypto/hmac` |
| chat | a WebSocket chat that joins again when the line falls | a server of about 60 lines of Go in the test |
| link | an address's host, path and parameters, and the address without its trackers | Go's `net/url` |

## What was said

`gauntlet/stdlib/browser/prose_net.tsv` has 145 rows, each an expression Chrome ran. None was read in a standard.

| kind | rows | where |
|---|---|---|
| throws | 65 | an address, a header, a label, a pattern or a key range a person or a server may give; a store that is shut or full |
| promises | 70 | tables of octets a call copies or leaves as they were; lists nobody writes after |
| pure | 8 | Blob's size and type, File's name and time, CryptoKey's type and extractable, URL.canParse |
| answers | 2 | getRandomValues and encodeInto, which write the table lent to them |

- 17 more rows are kept as comments, `# waits:`. Sixteen are constructors the check does not ask about; Chrome showed each by hand. The last is
  `Headers.set`, which throws and cannot say so (below).
- `where`, which needs no row: a redirect's status, a socket's closing code, a database's version from 1, 65,536 octets for getRandomValues.
- `Promise.then` and `then2` say that their functions run one after another (`ordered`). Without it no page could count in one.
- 31 files begin with what they are, their laws and what they do not say.

Not said on purpose, since only a wrong program meets it: a call on a database after its transaction, a key that is none, `result` before its event,
`WebSocket.send` before it opens, a second reader of a locked stream, a value that cannot be cloned.

## Walls

1. **A function cannot ask for itself again.** Reading a stream is `read().then(again)`, and recursion is refused. feed and chat go round by an event on an
   `EventTarget` of their own. It works and is not what a programmer would write.
2. **A cell that functions share holds no host object**: "a kept function's state is a record of integers of the word, booleans and strings (ADR 0193)". A page
   cannot keep its present socket, database or AbortController. Written in the λ itself, the refusal says that the state "is lent nowhere (ADR 0133)", which
   is not the cause.
3. **An ArrayBuffer cannot be read.** So no digest, signature, encrypted text, derived key or binary message can be shown. The planned page, a text's hash
   against Go's, was not possible; signed verifies instead, whose answer is a boolean.
4. **Promises do not compose.** `then` answers nothing: no chain, no `all`, `race` or `resolve`, a failure function at each level, and a failure lost in
   silence where `then` is used alone. A stream's sink or source answers a promise, so none can be written.
5. **A value of JSON is awkward to read.** There is `as` for interfaces; a text, a number and a list go through `js.typeof` and `js.at` by hand.
6. **A module whose operation has a word of the language for a name is refused whole**, where its declaration makes a wrapper: "module browser/Cache defines keys,
   which is the language's own". Shut: Cache, CacheStorage, CookieStore, PushSubscriptionJSON, and AudioBufferSourceOptions. `Headers.set` is why it does not
   say that it throws.
7. **The functions a WebAssembly module exports cannot be called**: they are in a Value.

## Faults in the compiler

- **A wrong answer.** A parameter claimed to be a table or a host's set takes a host value of another. This builds, and prints `undefined`:
  `fn show(t ∈ Array(0..255)) () { console.log(decimal(len(t))) }` with `show(Blob.new())`. On Go too: `strings.NewReader("ab")` is taken for `Array(0..255)`,
  and Go then refuses the text.
- **`browser.as` of a dictionary** builds and stops at run: `browser.as(browser.JsonWebKey)(v)` is `x instanceof JsonWebKey`, a ReferenceError.
- **A lent cell's set is lost where the λ writes it.** `fn up(t ∈ browser.EventTarget, n ∈ 1..60 inout) ()` whose listener does
  `n := if k < 30 { 2 * k } else { 60 }` is refused, 2 * k not proven; as a step of its own, `grow(n)`, it is taken.
- `js.get`, `js.at` and `JSON.stringify` are declared pure in `targets/js`, and read what may change; `js.get` of null throws.

## Faults in the check and the generator

- `Promise.then` needs `ordered` from `webidl/page.go`, and the check does not compare `ordered`.
- A constructor is not asked about where its parent has one: WebSocket's, Worker's, every dictionary's with a parent.
- `getRandomValues` and `encodeInto` write their table: `inout`.
- A function that answers `Promise<undefined>` should answer `()`, as no promise can be made here.
- `Response.new1` has no arm for an ArrayBuffer. `EventSource.new` throws at an address that is none; it is another's standard.

## Checks

The seven pages' tests and the declarations' test pass. Two failures were seen, when both ran at once on a loaded machine: `TestSignedInABrowser`, "WaitDelay
expired before I/O complete", which then passed three times alone; and the declarations' test, "Chrome came to no end of the rows", which then passed
twice alone. The second has 20 seconds of virtual time for every worker's rows, and may fail again under load.

Two claims were tried and withdrawn: that `encrypt` and `decrypt` by RSA-OAEP's bare name leave the octets as they were. Making the key takes real time, Chrome's
clock runs on, and the rows came to no end. Nothing was seen against them.

## Paid and bought

Bought: seven pages, 145 shown sentences, seven walls. Paid: no line of the compiler. The declarations' test took 27 to 57 s, more than
its rows alone explain, and was not timed quietly. A definition lent cells and used twice is written out twice: shelf's 101 lines are about 300 of
JavaScript, owed. Compile time was not measured.

## Not done

- No page for WebRTC, though two connections in one page would have done. None for WebTransport, push, notifications, credentials or payment: each asks a person,
  a server over HTTP/3 or an account.
- No page for workers or locks: messages and a lock were built and read, not run. The Cache is shut (wall 6).
- A service worker's own side is not declared for a program.

# 0223. The `node` target is archived; Node runs the browser target's output as an engine

Date: 2026-12-11
Status: Accepted (hamza, 2026-12-11: "a, archive node"); amends ADR 0193

## Context

ADR 0193 made the browser the JavaScript backend's host and `node` a layer over `js` beside it, no first-class target
(hamza, 2026-11-30): `targets/node` (Σ_fs: files, the process, standard output without a line break) and two library
fragments, `lib/os/node.oro` and `lib/io/node.oro`, holding 10 of the 24 host templates ADR 0221 left. The emission step
compiles for `node` only the sources `browser` refuses (15 of the corpus's 272), and Node.js runs every JavaScript test,
41 test files compiling for the `node` target. ADR 0221 has a fragment call its target's checked declarations, and Node's
cannot be checked without a typed source of its API that the machine lacks.

## Decision

1. **A target is a model the program ships to**, and the targets of record are Go, Windows, Android and the browser
   (ADR 0039). `node` is none, so its layer is archived: `targets/node/`, `lib/os/node.oro`, `lib/io/node.oro` deleted
   (git keeps them), `node` gone from the emission step, the differential and `portable`.
2. **Node.js stays as an engine**: the JavaScript printer's output for the `browser` target is run in Node by the tests,
   the differential and the book, wherever the program uses nothing a page lacks.
3. **A program that reads files, or prints without a line break, is refused on JavaScript**, which is the true answer
   for a page: the capability graph computes it (`portable`), and no layer covers it with a host nobody ships to.
4. **Owed, named**: the JavaScript printer's paths that only those programs reached (a fallible host call's run into a
   result, a lent segment's read, a failure's `null` niche at a file call) are checked by nothing until a browser API needs
   them (the File API and `fetch`, asynchronous, not built).

The order: the tests and tools onto `browser` first; the deletion after the book's four Node runs have moved (exchange
L79), so no chapter fails between.

## Why not

- **Keep `node` beside the browser** (ADR 0193 as it stood): 10 templates no declaration can replace checked, a baseline of
  15 compiles for no target, and a book that teaches JavaScript files a page cannot read.
- **Download `@types/node` to check Node's declarations**: a typed source bought for a host that is no target.
- **Delete Node.js as the engine too**, running JavaScript tests in a browser: a page needs a driver (Chrome headless) for
  each of thousands of runs; the engine runs the same printer's output, and the browser's own members are checked against
  WebIDL and Chrome (ADR 0193 item 3).

## Consequences

- The JVM's plain target follows for Android's (hamza, 2026-12-11: "we are going to archive java as well"), not yet.
- `io.print`, a print with no line break, has no JavaScript realization: the browser's console is a sequence of lines.

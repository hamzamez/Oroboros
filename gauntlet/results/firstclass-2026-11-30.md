# The browser is a first-class target

2026-11-30, hamza: "the browser is a first class target, node is not, keep that in mind". The order's item 6, its last piece
(ADR 0193 item 1).

## The algebra

`js` is a theory, and a target that runs it is a model of it: `browser` and `node` each glue it, as `windows` and `windows32` glue
`win32` (ADR 0122). What the base holds, every member has; what one member has is that member's. Node's files, its process and
its standard output were in the base, so **a page was given files**: every program that compiled for `js` compiled for
`browser`, 148 of 148 in the corpus and `os.ReadFile` among them, and in a page it would stop at its first line. Portability is what
the compiler computes, and it computed it wrong.

The console is in both members, so it is the base's: ADR 0193 had said the base is the language alone, and the rule of
the Windows family is the better one.

## What was built

`lib/os/node.oro` and `lib/io/node.oro` (`os` and `io.print`), `targets/node`. `portable`, the emission step, the differential and
the book's blocks read `browser` where they read `js`; Node runs the module, as the engine it is. The gauntlet's JavaScript files are
regenerated for `browser`, byte-identical. `js` still builds, for a program that wants only the language.

**The evidence of `kept`** is the DOM standard's own sentence (§2.7, read with hamza's permission): "Each EventTarget object has
an associated event listener list".

**The temporary folder.** `oroboros-tmp` held 4.8 GB. The book's and the differential's runners ended a failure with `os.Exit`, which
runs no deferred call, and the check has tests that make them fail: 53 MB a run. They remove their folder themselves now, and a
run of the check removes what earlier ones left there under the names its own programs make, six hours old or more
(`cmd/check/leftovers.go`). Downloaded data is in `C:/d/oroboros-data`, which nothing sweeps.

## What failed first

Chapter 20's program, "unchanged on four targets", reads a file. It is portable to Go, the JVM and Windows, and the chapter says so.

**A node column for what the browser refuses.** Read for the browser alone, the emission step lost fourteen programs' JavaScript
and 1,068 of the proofs. A target that is not first class stands beside one that is, and is compiled for the sources its
neighbour refuses (`beside`, `cmd/check/emission.go`): no program is hashed twice and none is lost.

## Paid and bought

| | |
|---|---|
| bought | portability to the browser computed right; the browser read by every step that reads a target |
| emitted text | the 156 JavaScript files byte-identical under their new name, 142 the browser's and 14 Node's; `counter.oro` added |
| proofs | 14,689 of 14,741 operations, the counter's two; 1,970 of 2,270 loops |
| refusals | a page's files, process and standard output |
| compiler | 60 lines, 110 of tests |
| compile time | none |
| run time | none |
| less general | `js` provides no `os` |

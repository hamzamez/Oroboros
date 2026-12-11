# The `node` target archived (ADR 0223): the tests on the browser, then the deletion, 2026-12-11

## What was measured

hamza, 2026-12-11: "a, archive node". [ADR 0223](../../docs/decisions/0223-node-is-archived-and-runs-the-browsers-output-as-an-engine.md):
a target is a model the program ships to, and Node is none; Node.js stays as the engine that runs the browser target's
JavaScript. In three parts, so that no chapter fails between: (1) the tests and tools stop compiling for `node`; (2) the
book's four Node runs move (exchange L79, the book session's); (3) `targets/node`, `lib/os/node.oro`, `lib/io/node.oro`
and `node` in the emission step, the differential and `portable` deleted.

**Part 1, this step.** 18 test files compiled their JavaScript for `node`: each target list `{"go", "node", "java",
"windows"}` is now `browser`'s, each compile `run(…, "node", …)` and `compile("node", …)` the browser's, and Node.js the
program that runs the output (`program("node", …)`, `exec.Command("node", …)`, unchanged).

- `cmd/gen` (166 s) and `eval` (136 s) pass on the browser target unchanged.
- `cmd/build`: 3 tests failed, each a program that reads files (`os.Args`, `os.ReadAt` of a directory, a segment ReadAt
  writes): refused by the browser, which has no files, as ADR 0223 decides. One helper, `targetsFor`, states it as the
  capability graph has it: a program with `use os` is run on the targets with files, and the browser's refusal of it is
  checked ("is not bound"); the rest on all four. All pass.

## What is not yet moved

The tests whose subject is the `node` layer itself change with part 3, each named there: `layers_test` (Node's standard
output and files), `portable_test`'s ReadAt `ensure` on JavaScript's 53-bit word, `portable_ir_test`'s JavaScript
totalisation (`fs.readFileSync` in a `try`), `emit/portable_test`'s shared interface, `ir_test`'s `wc` printed for
JavaScript, and `jslaws`'s `x · 1` law witnessed on `ledger`, a program that reads a file. What they reach of the
JavaScript printer is ADR 0223's owed list.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, emitted text | none: no program's emission changes (the emission step's own `node` row is part 3's) |
| proofs, refusals | none |
| compiler lines | none |
| tests | 18 files onto the browser target; `targetsFor` in cmd/build; three file programs now off JavaScript, their refusal checked |
| a rule made less general | none |

## Part 3, the deletion (after the book's B22 moved its four Node runs)

Deleted: `targets/node/node.oro`, `lib/os/node.oro`, `lib/io/node.oro` (git keeps them). The emission step compiles no
`node`, and its `beside` rule, which only `node` used, is gone with it (a path nothing runs); the book and eval steps and the
differential list no `node`; the differential's `// on: node` mark is gone, `read-loop` and `text-of` keeping their checked
`// skip: browser because "\`os/host\`.Args is not bound"`.

The tests whose subject was the layer itself, each moved or retired with its reason:

- `layers_test`: the browser's line, and on the browser and `js` the refusal of a file read and of standard output without
  a line break; Node's half gone.
- `portable_test`: cmp's and roundtrip's Node hosts dropped (Go, the JVM and windows keep them). ReadAt's `ensure` witness,
  the only witness of `ir.PlantComponentEnsuresIgnored`, moved from JavaScript's 53-bit word to Go's 64-bit: the count
  scaled by 2^50 is in the word by `n ≤ len(b′)` = 4,096 (2^62) and past it by the declared 0..2^63−1 alone. Not
  windows': tried, and its ReadAt is a definition in the language (ADR 0112), its count bounded by its own loop, so the
  fault changes nothing there.
- `jslaws`: the law x · 1 was witnessed by `ledger`, which reads a file; now by `cmd/gen/testdata/identity.oro`,
  `n * 1 + n * 0` at a value staging cannot fold, `return v0;` with the laws and `((v0 * 1) + 0)` with the fault.
- `emit/portable_ir_test`: JavaScript's totalisation (`fs.readFileSync` in a `try`) and its import (`node:fs`) retired, owed
  to the browser's first fallible declaration, its run stated once as the JVM's is (ADR 0222).
- `emit/portable_test`: the shared interface over Go, the JVM and the browser.
- `ir_test`'s corpus: `wc` printed for windows where it was JavaScript's.

**The baseline**: 23 changes accepted, every one a source removed: node's 15, and `lib/io/node.oro` and `lib/os/node.oro`
on the four targets (the corpus compiles every library file). 1,103 runs to 1,080; operations 5,290 of 5,292 to 4,955 of
4,957 (every node compile's were proven); loops 1,212 of 1,296 to 1,166 of 1,246, the four unproven that left being
`freq`'s two and `words`' two on node. CLAUDE.md, README and theorylibs-research quote the new counts.

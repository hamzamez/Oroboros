# The `node` target archived (ADR 0223), part 1: the tests run the browser's output in Node, 2026-12-11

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

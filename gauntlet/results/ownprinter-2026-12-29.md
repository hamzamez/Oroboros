# ownprinter: a target names its own printer

2026-12-29. [ADR 0315](../../docs/decisions/0315-a-target-names-its-own-printer.md); hamza's aim, that anyone makes a target without touching the compiler.

## What was built

- **`printer "../toglsl.oro"`** in a target's file. `oro gen` compiles that module, keeps it, gives it the IR's text and the spelling of each operation called, and writes what it answers.
- **A pure arrow takes a function that writes a table of its own**, or that may stop the program (`eval/purity.go`). `print` is handed over at a pure arrow, so the compiler itself asks that a printer is a function; and a printer of 85
  lines that kept a table of its open blocks was refused, "runs an effect". The gap was any program's: a comparator with a buffer of its own was refused the same way.
- What a table's rule does is asked as before: a rule that makes a table each time it is read is work, and is made once.

## What was measured

The ring of `exchange/glsl/first`, on a warm store, one run each:

| | |
|---|---|
| the first `oro gen -target=glsl` | 6.0 s: the printer compiled for Go |
| each after | 0.4 s, the printer's own run in it |
| after the printer is changed | as the first |

No GLSL compiler has read the text: there is none on this machine but raylib's.

## What failed first

- The printer in the target's own folder: every file there declares the target, so it was read as declarations. It stands beside the folder, and the refusal says so.
- `glue js` and a printer were two that write the code, and refused. The declarations of one host with a printer of one's own is a use hamza named (a library of TypeScript's), so a printer said wins over a glued one's.
- A rule for a table captured and written by the function given was written and did nothing: the writer of a captured place was found already. It was taken out.

## Found, and not built

- **An operator that only a claim uses must be realized by the target**: `invariant s <= i` is refused on a target without `<=`, "is not bound", and nothing of it is ever printed. The same of `==`.

## Paid and bought

| | |
|---|---|
| bought | a target from outside the compiler, whole; a comparator, or any function at a pure arrow, may keep tables |
| compiler | +264 −6 for the printer, +21 −5 for the pure arrow |
| language | one word of a target's file |
| compile time | none of a program on the compiler's own targets |
| run time, code size, proofs | none changed |
| emitted text | of the batch together: [corpus](corpus-2026-12-29.md) |
| refusals changed | a pure arrow's argument that writes only its own is taken; three of a printer's |
| rules made less general | none |

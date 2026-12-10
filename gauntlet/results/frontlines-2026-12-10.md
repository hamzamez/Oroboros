# Every node of the trees with its line, 2026-12-10

[frontend-research](../../docs/frontend-research.md)'s step 1: the reader's trees carry the line each node was written at, so a
meaning out of the trees can say where. Today 0 of the corpus's 359 refusals name a line; this step gives the lines, and step 6
the refusals them.

## What was built

- **`Pos` in every node** of `core/abs.go`, 52 kinds: `LineOf(n)` the line, 0 for a node no reader made (a test's, a rewrite's).
- **The reader marks what it returns.** Each function of the parser that returns a node (`exprAt`, `primary`, `unary`, `tail`,
  `block`, `caseAny`, `ifAny`, `loop`, `try`, `lambda`, `array`, `mapGraph`, `separation`, a statement, an item) records the line
  of the token it starts at and marks its result where it is unmarked, so an inner node keeps its own first line.
- **A synthesized node is written where its nearest written ancestor is**: an operator's name, a claim's parts, a pattern's
  binders, the `And` that `&&` reads as, given their ancestor's line by one pass after each declaration (`fillLines`). Lines
  are then monotone down a tree from each declaration's.
- **The file's interface**, `pub` and `export`, written across its items: its line the first marked definition's, the file's
  where none is marked.

## Checked

- TestEveryNodeHasItsLine walks every tree of the 144 programs under `examples/` and `lib/` the reader accepts, 32,672 nodes,
  and finds none without a line. Its first run found 9,000 without one, the census by kind (5,156 `Var`, 1,792 `Apply`, 756
  `Lam`, …) naming what the marks did not reach. Planted: `PlantLinesUnmarked`, and the census is every kind.
- TestANodesLineIsItsFirstTokens: in a program over five lines, the literal 1 is on line 2 and 2 on line 3.
- The full check byte-identical: nothing reads the lines yet.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | none measured to change: one reflection pass a declaration in the reader (0.16 s for the corpus's 144 files) |
| compiler lines | core +130 (abs.go's `Pos`, `markLine`, `fillLines`; the parser's wrappers) |
| refusals changed | none yet |
| faults | 1, `PlantLinesUnmarked` |

## Next

Step 2: `Exp` from the trees, beside `syn ∘ D`, equal up to lines on the corpus.

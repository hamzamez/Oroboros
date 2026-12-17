# A refusal's values are of what it says: the model projected

*2026-12-17. The plan's item 1 (set 2026-12-17, the third): the book's finding 328.*

## What was wrong

A refusal's `false at:` line ([refusal-model](refusal-model-2026-12-17.md)) gives a model of the last attempt's hypotheses with
the goal negated, every variable of it that has a name in the program. Chapter 20's `least(sort.by(t, fn(u, v) { v - u }))`
said `false at: len(t) = 2, w = 2`, and `w` is the run width inside the library's sort, a variable the program never wrote and
the refusal never names. Chapter 24's map refusal said `false at: i = 0, j = 1` of a goal about `len(m)`, two values that bear
on nothing the line is about.

## The algebra, and a first form that was wrong

A model σ of the hypotheses H with ¬goal is a valuation of all of H's variables. The line claims something weaker and checkable:
∃ the rest, H ∧ ¬goal, at the values it prints. That is the projection of σ onto a set of variables, and any projection of a
model is a witness of the existential. Which set is the question.

**First form: the claim's lexical scope.** Each binder recording the definition that bound it, each claim the definition owing
it, and the line naming only values bound in the claim's definition. Written whole (two in-memory IR fields, the evaluator's
current definition) and tested both ways, it hid `w`, and it hid the program's own `m` from a claim owed inside a helper, whose
message reads `small requires m + 1 <= 10`: the message speaks the program's names, so the lines must too. Reverted.

**Second form: what the refusal shows.** The projection onto the goal's variables and those of the facts on the `known:`
line. It hid `w` and kept `m`, and it lost chapter 20's `height`: the grid's `len(grid) == height * width` is the ninth fact,
counted in "(and 4 more)" and not printed, and the chapter's prose reads the line as "a grid 2 high and 2 wide with 3 cells".

**Built: the facts the `known:` line chose.** The projection onto the goal's variables and those of every fact the line
selected, the ones past its eight included: the component connected to the goal through the facts (finding 312's rule). A
value the line drops is one connected to nothing the refusal is about.

## Measured

On the book's 45 blocks with a `false at:` line, five changed, four of them dropping unconnected values:

| block | before | now |
|---|---|---|
| induction/no-unsorted (finding 328) | `len(t) = 2, w = 2` | `len(t) = 2` |
| induction/no-grid | `col = 1, len(grid) = 3, height = 2, row = 1, width = 2` | the same |
| claims/no-saved | `len(board) = 201, s = 201, saved = 0, i = 0, turns = 1` | `len(board) = 201, s = 201, saved = 0` |
| hosts/no-histogram-any | `x = -1, len(t) = 1` | `x = -1` |
| words/no-room | `i = 0, j = 1` | no line: no value bears on `len(m)` |

The four chapters' blocks are updated (18, 20, 21, 24) and finding 328 marked fixed. The emission baseline is byte-identical:
no refusal of the corpus's 340 changed, the book's blocks being the only programs whose models held such a value.

## Faults planted

- `ir.PlantFalseAtUnprojected` says every named variable of the model: TestAFalseAtSaysOnlyWhatTheRefusalNames (cmd/gen), which
  asks for `len(t) = 2` alone on the unsorted table and `m = 10` on the helper's claim, and `w` under the fault.

## Paid and bought

- **Compile time**: none measurable; a set of the chosen facts' variables per refusal.
- **Run time, code size, proofs**: unchanged; no emitted program changes.
- **Refusals changed**: texts only, each line shorter or gone; no verdict.
- **Compiler lines**: ir/known.go +20; the test +45.
- **Rule made less general**: none.
- **Bought**: a refusal's values are those of what it says, each checkable against the lines above it.

# A table by a rule is its graph where it is read at a run-time index, if the rule chooses

*2026-12-18. The plan's item 1, its first dependence ([jsongrammar](jsongrammar-2026-12-17.md) item 4).*

## What was wrong

A table made by a rule, `array { e : k ∈ 0..n-1 }`, is held as its rule (a table is a function on [0, n), tables.md), and
read at an index the rule is applied there. At a run-time index the rule is staged over an unknown k. For the JSON grammar's
program, built by `cat(a, b) = array { if k < len(a) { a[k] } else { b[k - len(a)] } : k ∈ … }` nested some thirty deep, each
instruction fetch `prog[pc]` became a binary search over the concatenation: 1,804 lines of Go, 51 small tables, and 6.5 s of the
compile in the prover's invariant search over the search's branches.

## The algebra

A function on a finite domain is its graph {(k, f(k)) : k ∈ [0, n)}, and where n is known and every f(k) is a constant, the graph
is a table of constants, which a read at a run-time index loads once. Which of the two to hold is a choice of representation, and
the cost decides it:
- **a rule that chooses or loops** (its body has an `if`, a `&&`, a `case` or a `loop`): staged at an unknown k it is control, a
  search over its arms; its graph is one load;
- **a rule of arithmetic alone**: staged at i it is the arithmetic, which a load does not beat. Chapter 14's fused table,
  `array { k * k : k }` read at i, is `i * i`.

The first form of the change took the graph wherever it was static, and the check refused it: chapter 14's squares became a
loaded table, and a rule with one value at every index, read again as a table, broke three differential cases and four builds
("an integer literal is indexed"). Both are fixed: the graph only for a rule that chooses or loops (`controls`), and one value
returned as itself.

Built in `eval.ruleGraph`: the rule is applied at each k under the evaluator's snapshot (ADR 0217's `snap`), and the attempt is
given up, its code undone, where a value is not static, a statement other than an obligation is written, or n passes 4,096. The
obligations written are the inner tables' index claims at each known k, owed as a read at k owes them, and kept. Inside the
logic a rule stays symbolic.

## Measured

| program | before | now |
|---|---|---|
| examples/json/grammar.oro, compile on Go (`gen` built, warm) | 10.6 s | 1.2 s |
| its Go | 1,804 lines, 51 tables | 173 lines, 5 tables |
| its run, 200 objects (15 KB), 3 runs | 9.7 MB/s | 18.0 MB/s |
| examples/table/sudoku.oro, Go | 212 lines, the puzzle's digits parsed at each read | 199 lines, a table of 81 digits |

Sudoku's answers are byte-identical (md5 of the output, both builds); its run is milliseconds, and the change only removes work
(a load for a compare, a compare and a subtraction). The grammar's fetch is four loads from four constant columns, each at its
own width (`byte`, `uint16`, `int8`, `byte`); the copy into buffers measured 24.5 MB/s, int columns read with no conversion,
and what remains is the machine's design (jsongrammar's classification).

## Faults planted

- `eval.PlantRuleReadAsRule`: every rule read as its rule; the concatenation is a search on i again.
- `eval.PlantRuleGraphAlways`: an arithmetic rule held as its graph too; the squares are loaded.

Both fail `TestATableByARuleIsItsGraph` (cmd/gen), which asks for one load of the concatenation, `k + x` at i kept as its rule (a
rule of the run's values is never static), and `i * i` for the squares.

## Paid and bought

- **Compile time**: the grammar 10.6 → 1.2 s; elsewhere a rule applied n times where it is read at a run-time index and chooses,
  n ≤ 4,096; the check's sweep notes no change it judges.
- **Run time**: the grammar 1.86× faster; sudoku less work; no benchmark of the gauntlet changed (its 35 files byte-identical).
- **Code size**: the grammar's Go 1,804 → 173 lines; sudoku's 212 → 199.
- **Proofs**: 6,232 of 6,234 operations → 6,228 of 6,230, the grammar's 43 → 42 on each target (an operation of the search
  gone); loops unchanged, 1,380 of 1,503.
- **Emitted text changed**: 12 outcomes, the grammar's and sudoku's on four targets and the grammar's four notes.
- **Compiler lines**: eval/eval.go +75, eval/value.go +4; the test +52.
- **Rule made less general**: none; a rule is held as its graph only where its values are all known and it chooses.

# rulevalue: a table by a rule is a value, and each of its elements is computed once (2026-12-19)

Found while reading why compiling `lib/grammar` had become 2.3 s slower (the round's `check -timing`).

## The slower compile

`lib/grammar.oro` 0.05 → 2.3 s on every target, and 2 s more for each program that imports it, since `peg` was built. Every definition that
nothing calls is staged at unknown arguments, to refuse a value of one kind for another, and `peg` there computes its grammar of grammars, a
table of tables of tables. A read of a rule at an **unknown** index remembered its graph; at a **known** one it staged the rule again, and so
each rule beneath it. Remembered too, per element:

| | before | after |
|---|---|---|
| `lib/grammar.oro` | 2,158 ms | 827 |
| `examples/json/peg.oro` (the combinators) | 3,823 | 1,925 |
| `pegjson.oro` (`peg { … }`, JSON) | 14,555 | 10,643 |

## The wrong answer under it

To remember an element, what it is of must not change. The graph's memo asked that the rule's environment hold no cell or buffer, and did not
look inside the tables that environment holds. Trying to make it fail gave two answers to one program:

| `var x := 1; t = …; x := 50; t[0]` | before | now |
|---|---|---|
| `t = array { x + k : … }` | 50 | **1** |
| `t = array { x, x + 1, … }` | 1 | 1 |
| `t = outer(array { x + k : … })`, read at a run's index | 1 where remembered, 50 where not | **1** |

The specification says a table never changes, and a name bound with `=` neither ([ADR 0253](../../docs/decisions/0253-a-table-by-a-rule-is-of-the-state-it-is-bound-in.md)). A rule keeps what its
places held where it was bound (`eval/rule.go`), and is staged among them. The condition on the memo is gone: a rule is a value.

## The other slower compile

`big-popcount` on windows, 7.9 s of one core's time on 2026-12-13, read 13.8. Commit by commit: the fixes of a wrong answer on the 14th (8.2 →
10.3, after the next day's work on them), the library's multiply-accumulate on the 17th (2.7, its instance, gone with this morning's split
of it) and today's constants (1.2). It compiles `band`, the and of two integers of any size, twice, 2.2 s each. The profile held three wastes,
none of them today's, and what is emitted is the same without them:

- what the double word holds was asked of the whole function at **each** π it types (`ir/double.go`), once now;
- what a block reads and does not make (`freeIn`) was three maps of small integers, a table now;
- two interval ends past 2¹⁹⁰, held as their digits, were made `big.Int`s to be compared, and are ordered by sign, length and digits
  (`TestTheOrderOfEndsIsTheIntegers`).

13.9 → 11.0 s. Two of my measurements on the way were wrong: without `-checked`, which the case asks for, the compile is another one; and each
program's number is of the commit that last wrote **it**, which I had taken to be one for all.

## Paid and bought

| | |
|---|---|
| compile time | the table above; the round's `-timing` judges the rest |
| run time, code size | none: no program of the corpus read a rule across a write |
| refusals | one class new, by an existing rule (P3): a table by a rule over a buffer, read after a store into it, whose old contents are nowhere |
| proofs | none changed |
| compiler lines | `eval/rule.go`, about 190, and 20 fewer in `eval.go`; about 40 in `ir` |
| a rule made less general | none |

## Witnesses

`TestATableByARuleIsAValue`: a cell, a record's part, a table made by a definition, a loop that writes what the table was made of, one arm of a
choice, a rule that calls a function, on four targets; the buffer's refusal; `PlantRuleReadsNow`.

## Not built

- A rule made before a loop, over a place kept in memory for its host and written by the loop after the read: the next round reads what the
  last wrote. Refused where the write comes before the read in the text.

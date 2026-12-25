# A monoid is a set: a record of functions with its laws, as a parameter's set

2026-12-26. [ADR 0298](../../docs/decisions/0298-a-record-of-functions-with-laws-is-a-parameters-set.md); the library's second demand on the language ([ADR 0297](../../docs/decisions/0297-the-librarys-design.md)).

## What it is

`fn combine(t ∈ Array(Int), m ∈ Monoid(Int)) (Int)`, Monoid a set of records `{ unit, op }` separated by its laws. Π(m ∈ Π_l S_l) R(m) ≅ Π(m.l₁ ∈ S₁) … : the header is curried when it is read (`core/packs.go`), a
call takes its record apart the same way (`eval/parts.go`), and nothing after them knows of it. What was built for a function alone, a symbol of the logic whose laws are owed at the call and known in the body, does the rest.

## What ran

A monoid, a semiring made of two and a law between them, a codec with its round trip, a maximum over `0..100` that writes a lent table: the same seven answers on Go, the browser and windows. Refused, each by the law or the label it breaks: subtraction as a monoid; the product
with unit 2; a record with a label missing; a number for a record; an arrow that runs an effect; a codec that halves; a semiring with its two monoids exchanged. `TestAMonoidIsASet`, `TestARecordOfFunctionsIsAParameters`, with planted faults.

## What failed first

1. **An unknown function's answer had no range.** `b[i] := op(0, x)` in `Array(0..100)` was refused, "its elements are [-inf, +inf]", for a lone arrow on main as well. The declared codomain is now the fact of its application (`TestATableKeepsAFunctionsAnswers`).
2. **A law over `0..100` was 1,030,301 cases staged one by one**: 14.9 s, and the second such call met the step limit. A closed formula over finite ranges is now compiled once and its cases run on machine integers (`ir/finite.go`), 0.5 s for the whole compile; a case that leaves the machine integer
   is no answer. It is compared with the run's own evaluator on random formulas (`TestAFormulaOfFiniteRangesIsItsCases`).
3. **Four messages** named the compiler's own spelling: `m#@op`, `(#recset …)`, "= a function", and `` ∀ a ∈ `Int` ``. The language's sets are shown as they are written.

## Paid and bought

| | |
|---|---|
| language | no word; a record set may have a function's set at a label |
| compiler | 829 lines: 279 the currying of a header, 104 of a call, 277 the cases of a closed formula |
| emitted text | none expected: no program of the corpus has one; the sweep is **owed** to the batch's check |
| compile time | a law over 101 values 14.9 s → 0.5 s; the corpus **owed** to the same check |
| proofs | a function's declared answers, known; no count changed that was measured |
| refusals | the texts of 3 above |

## Not built

A function of the logic with a function among its parameters: `fn total(m ∈ Monoid(Int), t ∈ Array(Int), n ∈ 0..) (Int)` that calls itself is refused as any recursion is. It is what a fold's own laws are said with, that the fold of two tables joined is the operation of the two folds, so the
library's `fold` cannot promise it yet ([not-built](../../docs/decisions/not-built.md)).

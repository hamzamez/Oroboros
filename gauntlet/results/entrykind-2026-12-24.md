# What a table's entry is, and the first program over Go's heap

2026-12-24. Item 5 of the plan, methods the host calls on the program's value: a program that needs `container/heap`, `examples/lines/merge.oro`. It merges sorted files, k at a time, by the least of their first lines. Writing it found four faults, none of them in the
heap's declaration.

## The program

The heap is an object of five functions over two tables and a count (ADR 0284). Its output is that of `sort -m` under `LC_ALL=C` on the names of this repository's files, 778 lines of four files, one of them empty. A line Go's `Scanner` cannot hold ends the program with its reason: as first written it
ended that file in silence.

## The faults

1. **The length of a text was accepted where the text is a table's entry.** `len(t[0])`, t ∈ Array(String), printed Go's `len(v0[0])`, which counts bytes, and a JavaScript string's `length` counts UTF-16's units. `len(s)` of a parameter was refused; the rule was asked of what the evaluator knows the kind of. A wrong
   answer, in main.
2. **`line[i] < line[j]` of two texts was refused as the compiler's fault**, "IR_P does not verify: W5". So was every entry of one kind where another is taken.
3. **`t = array { "a" : _ ∈ 0..n }; t[n - 1]` was refused** as the indexing of a String: the rule k ↦ c is held as c itself, and c was asked at the index.
4. **An object's fields had the names its values had before the printer shared the loops' variables.** The tables a loop had filled were in no field, the methods read variables of the function that made them, and Go refused the text.

## What was done

The first two are one: a rule asked of a value as the evaluator sees it, and lost where the value is read out of a table. The IR's typing gives every value its type and the verifier's W5 knows every place a value flows into, so the question is W5's, asked first of the function as staged and answered in the program's words
(`ir/operand.go`):

    in argument 1 of `<`: an entry of a table is String, but a number is required here: the order of texts is `order.compare_strings(s, t) < 0`, with `use order`

A kind recorded beside each table in the evaluator was written first and taken out: it covered the tables a host or a parameter gave, and not one made by a rule, stored in, or joined. The third is mended in `ruleAt`, the fourth where the object is written (`ir/golang/object.go`).

Tests: `TestAnEntryIsOfItsTablesKind` on three targets, `TestAnObjectOverALoopsResult`, `TestMergeOfSortedFiles`; the faults `PlantKindsLeftToTheVerifier`, `PlantConstantTextIndexed` and `PlantFieldsAsFound`.

## Paid and bought

| | |
|---|---|
| refusals | the length and the indexing of a text read out of a table, now refused; one accepted that was refused, a rule of one text |
| compiler | about 150 lines, 123 of them `ir/operand.go` |
| language | none; one program, 70 lines |
| proofs | the program's 9 of 9 operations; 2 of its 3 loops: the loop over the heap ends when the files do, which nothing says |
| compile time | one more walk of each function as staged. Not measured: owed |
| run time | the merge against one written by hand: not measured, owed |

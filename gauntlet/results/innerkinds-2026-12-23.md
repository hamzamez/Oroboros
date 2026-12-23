# What a table or a map holds is of one kind

2026-12-23. Found asking the last of the [Go packages' lists](golib-net-2026-12-22.md): a map with integer keys given to `maps.Keys`, whose map has texts, was refused in the verifier's words. Beside it, two things worse.

## What was wrong

| the program | was |
|---|---|
| `fn g(m ∈ Map(String, Int)) (Int) { len(m) }` given a map of integers | accepted: a false claim, assumed |
| `g(array { 1, 2 })` at `t ∈ Array(String)` | accepted, the same |
| `m[1] := 2; m["a"] := 3` | accepted; Go's compiler refused the text, and a browser ran it |
| `m = map { 1 : 2, "a" : 3 }` | the same |
| `m["a"]` of a map with integer keys | accepted; on windows, refused by the verifier |
| `b[1] := "a"` into a table of integers, `t["a"]` | refused in the verifier's words |

No program of the corpus had one. The first two are false claims believed, so they are in [wrong-answers.md](../../docs/wrong-answers.md); no program is known to print a wrong number by them, since where something was read Go's compiler or the verifier refused it.

## Why

A value's kind the evaluator knows as it stages, and asks at each call (`fits`): it asked a table whether it is a table, and not what of. What a table *holds* it does not know, a buffer's elements being whatever is stored in it. The types of the IR know, once they are solved.

So the claim is made where the call is, with its line, and decided where the types are ([ir/sorts.go](../../ir/sorts.go)): right after typing, before anything rewrites a value. There each operation is asked its own as well: an index is an integer; a map's keys are of one kind, and its values; a table's elements. What a program writes out, a list or a rule or a map's rows, is asked at once ([eval/within.go](../../eval/within.go)).

## A store's line

The new refusals said the line of the block's *first* statement. A store was marked with no line of its own, so every refusal at a store, an index past the end or a map past its capacity, said that one. And a renaming made each node again without its line. Both are mended in the reader's trees.

## Tests

`TestWhatATableHoldsIsOfOneKind`, each false one beside the true one it is a letter from (`PlantInnerKindsUnasked`); `TestAStoreSaysItsLine` (`PlantStoreLineLost`).

## Not built

A rule whose length is known only when it runs is not asked its elements' kind at a call (`g(array { k : k ∈ 0..n-1 })` at Array(String)); one whose length is written is. Nothing it is used for is wrong by it: a use is asked.

## Paid and bought

| | |
|---|---|
| compile time | not measurable on eight programs |
| run time, code size | none |
| emitted text | none of eight programs on four targets |
| refusals | six kinds of false program refused, or refused in the language's words |
| compiler lines | 270 |
| rule made less general | none |

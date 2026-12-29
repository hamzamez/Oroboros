# An element made by a body over any set

2026-12-29. Branch `after`. A wrong answer, in main since definitions over sets are proven once at texts (ADR 0313).

## The wrong answer

```oro
fn next(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { t[0] + 1 }
i = next(0..5, t)          // 6, where t[0] is 5
names[i]                   // six names, and no refusal
```

It was accepted for every S that is a range. A body over a set S is proven at texts, where nothing is known of an element but whether it is equal to another, and stands for every S: a function that cannot tell its elements apart keeps every
set they are in (Reynolds 1983; Wadler 1989). That theorem is of functions *that are of texts*. `t[0] + 1` is none, and nobody asked: the proof was made of the claim alone, and whether a text can be added to was left to the program's own
compile, which stages the body at 0..5, where it can.

## The mend

The proof asks its premise. A body proven at texts is typed there as any program is: what each operation is given, what its answer is, what the arms of a choice are, and a literal written where a text stands. A value nothing reads is kept
until it is asked, since `t[0] + 1` made and dropped is as little of texts.

`TestABodyThatMakesAnElementIsProvenAtItsSet`: twelve ways to make one (answered, in a pair, in a record, in an Option, by a loop, put in a table, given to another body, a literal, …), each refused, and bodies that make none, accepted. Five
planted faults, one for each question.

What it cost the search for such faults: the random programs over sets drew bodies that move elements, and none that makes one. They could not have found it.

## Beside it

- **The heap is over any set** (`next/heap`): `heap.new("", 100, order.compare_strings)`, `heap.new(0..len(rank) - 1, 0, 100, by_rank)`. It held numbers below an m it was given. The value that stands where nothing is yet comes first, then the room, as `ring.new`.
- A rule's elements are asked their kind where the table's set is a host's (`Array(F32)`, `Array(HWND)`): a table of integers was accepted as one of C's floats, and LLVM refused the text (the raylib session's wall 43).

## Paid and bought

| | |
|---|---|
| bought | a wrong answer refused; the heap at texts and records |
| emitted text | the five programs that use the heap or `next/road` (`huffman`, `codefile`, `sched`, `schedule`, `freight`) on their three targets, every other of the corpus byte for byte the same: 482 of 487 rows on Go |
| compile time | from an empty store, one run each on a machine in use: freight 54.4 s in main and 32.0 s now, of which the new questions are about 2.7 s; huffman 10.6 to 13.2 s and expenses 8.1 to 9.3 s for the questions alone. Owed a quiet machine |
| run time | owed: the heap's loops are the same, with no bound `m` to ask |
| refusals | `next` above, and what is like it; none in the corpus |
| the compiler | `eval/define.go`, `ir/prove.go`, `ir/operand.go`, `ir/prune.go`, some 60 lines |
| a rule made less general | none |

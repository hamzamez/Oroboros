# Four containers are each one thing

2026-12-29. `ring.put(t, head, n, x)`, `heap.push(h, n, x, m, c)` and `keyed.set_key(a, h, place, key, n, x, k, up)` were lent tables and the counts beside them, and a caller could give the count, or the table, of another.
The queue, the heap, the Fenwick tree and the queue whose keys change are now each one record, as `next/sequence` is ([listone](listone-2026-12-29.md)). All four were kept. No compiler file was changed.

## 1. What each is

    Ring(S)      { items, head, size }                   head < len(items) && size <= len(items)
    Heap(m, c)   { items, size }                         size <= len(items), all of items below m, and no parent after its child in c's order
    Tree(size,m) { things, nodes }                       the nodes are the tree of the things
    Keyed(up)    { items, ranks, place, key, size }      `sound`: place is the inverse of items, ranks[i] == key[items[i]], and no parent after its child

- **ring**. `put` leaves `at(q, k)` as it was and puts x at `at(q, q.size)`; `take` gives `at(q, 0)`, and what was at k + 1 is at k. The table's own places are in no promise of `put`.
- **heap**. `push` and `pop` say how often each number is there, and `pop` that nothing there is before what it gives. That the result is a heap is owed because it is in the set, and proven. `arrange` takes the record in any order.
- **fenwick**. The things were a table of the closures' alone, and `add`, `upto` and `stretch` promised something of the nodes (`before`). They promise it of the things now: `add` puts x with `q.things[i]` and leaves the others, and
  `upto(q, k)` is the fold of the first k. The reason they stood apart was that the things are read by the proof alone. It is no reason against one record: a part of a record that nothing reads is not made, and the emitted text is the same.
- **keyed**. Four tables, a count and `up` were lent at each call. One record and `up` are now.

`ring.new`, `heap.new`, `heap.of`, `fenwick.new` and `keyed.new` keep their surface, and are over the same functions. Of the examples none needed a change. `next/road` holds a heap by its parts, and holds the record now.

## 2. Tests

`cmd/build/onevalue_test.go` is new: for each of the four a function of a program's own is lent one, proves something of it and answers alike on Go, the browser and Windows; a promise that is false is refused (ring, heap, fenwick); a record that is
none is refused where it is lent (ring, heap, fenwick); and faults in the library are refused by the proof they break: six in the ring, four in the heap, four in the tree, two in the keyed queue.

Run by name, all passing: the new four; in `cmd/build` `TestTheContainerProgramsAnswerAlike`, `TestTheSchedulerPlansAFile`, `TestTheContainersAreWhatTheyAreSaidToBe`, `TestABrokenContainerIsRefused`, `TestAContainerAsksWhatItNeeds`,
`TestWhatComesOutOfAHeapIsInOrder`, `TestAQueueIsOfAnySet`, `TestAKeyThatChangesIsFollowed`, `TestAKeyedHeapThatBrokeItsWordIsRefused`, `TestAKeyedHeapAsksWhatItNeeds`, `TestTheTreeTakesOr`, `TestOneRecordIsTakenByFiveModules`,
`TestTheBestRoadIsTheBest`, `TestALibraryAsksForWhatItAnswersOf`, `TestTheCodeOfAFileIsTheShortest`; `cmd/gen` `TestWhatIsGivenUpHoldsNoMore`; `core` `TestTheLibrarySaysAThingOnce`.
After branch `laws` was merged they were run again by the same names, all passing, with `cmd/check` `TestEveryCommentReadIsADirective` and `TestEveryPlantedFaultIsSwitchedOn`, and `planted`. The figures of §3 are of the tree before it.
Seven texts in the old tests say another thing: the refusals name `q`'s parts, and one fault is refused by `walked` where it was by `upto`.

`desk`, `rankings`, `hills` and `freight` print the same with the old library and the new on Go, the browser and Windows, and compile for `java`; `huffman` too, which has no `main` and is run by its test.

## 3. What it costs

Run time: cycles charged to the process, on one P-core, the two in turn; the least of 13 runs, in millions. **Others were using the machine.**

| | Go, before | now | Windows, before | now |
|---|---|---|---|---|
| ring, 1000 places, 3000 times | 195.9 | 195.0 | 165.7 | 174.4 |
| heap, 1000 numbers, 1500 times | 214.3 | 214.5 | 102.6 | 101.9 |
| fenwick, 10,000 things, 500 times | 272.3 | 274.0 | 228.9 | 232.8 |
| keyed, 1000 things, 1000 times | 220.2 | 220.2 | 119.4 | 118.9 |

No difference. (The ring on Windows was 0.994 in an earlier round and is 1.05 in this one.) The first three programs are `gauntlet/library/oro`'s. The fourth was a scratch program: `keyed` has none there, and is owed one.

Compile time: `oro gen`, seconds of processor time, from an empty store and then a warm one, the least of 1 to 3 rounds, on a machine that was at its limit for much of it.

| | target | before, empty / warm | now, empty / warm |
|---|---|---|---|
| `desk` (ring) | Go | 1.7 / 0.2 | 1.5 / 0.2 |
| | Windows | 2.3 / 0.4 | 2.2 / 0.4 |
| `rankings` (fenwick) | Go | 14.5 / 0.6 | 13.4 / 0.5 |
| | Windows | 14.8 / 1.0 | 14.2 / 0.9 |
| `hills` (keyed, heap) | Go | 20.5 / 1.0 | 20.5 / 0.9 |
| | Windows | 28.0 / 1.2 | 23.9 / 1.0 |
| `huffman` (heap) | Go | 27.2 / 0.9 | 21.2 / 1.0 |
| `schedule` (heap) | Go | 19.3 / 0.9 | 17.8 / 1.1 |
| | Windows | 24.9 / 1.8 | **32.0** / 1.6 |
| `freight` (heap, by `road`) | Go | 47.6 / 2.0 | **58.6** / 1.7 |
| | Windows | 52.2 / 2.2 | 58.7 / 2.2 |

**The heap is dearer to prove the first time, on Windows, by more than 15%**: `schedule` in cycles, the order turned each round, 92 at the least before (92 to 108) and 107 now (107 to 175); a program of three pushes and three pops 108 (to 154) and 141 (to 190).
On Go the figures go both ways. Warm, which is what this change was to be judged by, there is no difference. A profile puts the time in what `push` and `pop` promise at their ends. One assertion more is in `push` (§4, item 3). Two other forms, one with that part in a function of its own on a plain table and one with the old functions
whole under the new, were no quicker (147 and 151 in the same hour), and neither is kept. The cause was not found.

## 4. What the compiler does not do yet

Asked again after branch `laws` was merged: item 1 is mended there, and 2, 3, 4 and 6 stand as they were.

**1. Mended. A theorem used in a function that is lent a record's part is refused.** Every `assert law(…)` in the body, or in one it lends the part to, meets it.

    ## theorem-in-what-a-record-is-lent-to go
    refused, before: "is a theorem with its proof, and no value"
    use io
    use os
    fn known(t ∈ Array(Int), n ∈ Nat) () where n <= len(t) ensure 0 <= n { }
    fn f(q ∈ record { items ∈ Array(Int), size ∈ Nat } inout) () where q.size < len(q.items) ensure q'.size == q.size + 1 { assert known(q.items, q.size); q.items[q.size] := 7; q.size := q.size + 1 }
    export fn main() () { var q := record { items : array { 0 : _ ∈ 0..15 }, size : len(os.Args()) mod 9 }; f(q); io.print_int(q.size) }

The cause was `partsWritten` in `eval/ownfirst.go`. It reads which parts of a new `var` a function writes, and asked `e.global(g.Name)` of every definition called, a theorem too, which refuses. With branch `laws` the program answers 2.
`heap.new`, `heap.of`, `fenwick.new` and `keyed.new` were written round it, with the table's own name first, `var h := array { … }; var q := record { items : h, size : 0 }`. Nothing is copied by it, and it is left.

**2. A set given a record of functions does not find it where its parameter stands behind.** With `m ∈ Way` written before `q` it is accepted. `Heap(m, c)`, given a number and one function, is found either way.

    ## a-sets-way-behind-it go
    refused: "the body does not establish its `ensure`"
    use io
    use os
    set Way = record { unit ∈ Int, op ∈ fn(a ∈ Int, b ∈ Int) (Int) pure }
    fn fold(t ∈ Array(Int), n ∈ Nat, m ∈ Way) (Int) { if n <= 0 { m.unit } else { m.op(fold(t, n - 1, m), t[n - 1]) } }
    set One(m) = set { q ∈ record { items ∈ Array(Int), sum ∈ Int } : q.sum == fold(q.items, 3, m) && len(q.items) == 3 }
    fn f(q ∈ One(m), m ∈ Way) (r ∈ Int) ensure r == fold(q.items, 3, m) { q.sum }
    export fn main() () { b = len(os.Args()) mod 9; way = record { unit : 0, op : fn(a, b) { a + b } }; q = record { items : array { b, 0, 0 }, sum : b }; assert fold(q.items, 3, way) == b; io.print_int(f(q, way)) }

In the library the call was refused with "m is not bound". So `fenwick`'s three functions have `where ok(q, size, m)` and `ensure ok(q', size, m)`, and not the set. When it is mended their headers change and no call does. The cause was not looked for.

**3. A copy of a record's table is not known to be the table.** The same with `t ∈ Array(Int) inout` and `n ∈ Nat` is proven. In `heap.push` one more `assert sort.alike(…)`, before the store, says it.

    ## a-copy-of-a-records-table go
    refused: "the body does not establish its `ensure`"
    use io
    use os
    use sort
    fn f(q ∈ record { items ∈ Array(Int), size ∈ Nat } inout, x ∈ Int) () where q.size < len(q.items) ensure ∀ y ∈ Int : sort.count(q'.items, q.size, y) == sort.count(q.items, q.size, y)
    {
        was = alloc(array { q.items[k] : k ∈ 0..len(q.items) - 1 })
        q.items[q.size] := x
        assert sort.alike(was, q.items, q.size)
        ()
    }
    export fn main() () { b = len(os.Args()) mod 9; var t := array { 0 : _ ∈ 0..15 }; var q := record { items : t, size : b }; f(q, b); io.print_int(q.items[0]) }

**4. A refusal names a record's count by the record.** `f` with `where q.size < len(q.items)`, called where that is not known, is refused with "f requires q < len(q.items)". Right, and it says another thing than the header.

**5. Two laws are dear, and right.**
- `take` that says `at(q', k) == at(q, k + 1)` itself is proven, and then `examples/containers/desk.oro`, whose invariant is of all who wait, takes 52 s of processor time from an empty store where it took 3.5. Said as "nothing in the table changed, and these are the same places" it takes no more than before. A client still proves the
  first form from the second at once (`TestARingIsOneThing`).
- `Keyed` that reads `parent` where it is defined, so that nobody gives it, makes each header prove with (k - 1) / 2: a small program took 23 s where it took 10. With `up` given it takes 13 where the old took 10 by the clock, and by processor time 17.6 and 18.4.
- A way of 0..99 is asked its laws case by case at every use, a million for the grouping of three: 18 s for a small program each time, warm store or not. With 2^32 it is 0.6. It was so before.

**6.** `ensure t' == t` of a table that is not touched is refused, of a record's or by itself. `∀ k ∈ 0..len(t) - 1 : t'[k] == t[k]` is proven.

## 5. What failed first

- The ring's first law of `take` (§4, item 5). Every test passed with it. Only the compile time of an example showed it, and the first timing hid it, for the store was warm.
- The keyed queue in one record without `up`, and then with the closures over functions with no header: the first doubled the compile, and the second, on the timing program, was stopped at 110 s where the old took 24.
- The tree's test had a way modulo 100, and took 471 s. With 2^32 the same takes 78.

## 6. Paid and bought

| | |
|---|---|
| bought | a queue, a heap, a tree and a keyed queue are lent as one thing; no count or table of another can be given; the tree promises of the things, and not of its nodes |
| language, compiler | nothing |
| library | ring 55 lines to 65, heap 235 to 248, fenwick 292 to 325, keyed 242 to 274, about half of it the heads' account of the value form |
| run time | no difference on Go or Windows |
| compile time | none from a warm store; from an empty one the heap's proofs cost 17% to 31% more on Windows (§3) |
| emitted text | On Go `huffman` is the same, and `freight` and `desk` but for the names' numbers; `schedule` and `rankings` too; on Windows `freight` but for them, `desk` is 92 bytes shorter, and `rankings` and `hills` are within 20 bytes and were not read |
| proofs | none lost; the corpus's count is owed to the check |
| refusals changed | the forms with their parts apart are no more: `ring.put(t, h, n, x)`, `heap.push(h, n, x, m, c)`, `heap.ok(h, n, m, c)`, `keyed.pop(a, h, place, key, n, up)`, `fenwick.add(t, i, x, size, m)` |
| rules made less general | a ring has a place at least; a Fenwick tree lent has a table of its things beside its nodes, where one of nodes alone could be |
| tests | four new, about 5 minutes together on a loaded machine, faults included |

Not run: the whole of any package, `cmd/check`, the emission step, `TestTheLibrarysExamplesAnswerAlike` and `TestTheExamplesAnswerAlike` (the examples these modules reach were compared by hand, §2). `docs/book` shows none of these calls.

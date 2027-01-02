# A claim of a table's entries is not how they are held (2027-01-02)

Found by the check's emission step, on the batch: `examples/json/fleet.oro` and `tasks.oro` on Windows had one way of compiling given up, since its text did not verify, and were compiled by another. Their answers were right, and a comparison of accepted and refused showed nothing. The step asks for just this, since a fault of the compiler's that a later way hides is one all the same.

`next/json`'s `places` answers the positions of an array's entries, each below 2²⁶:

```oro
fn places(t ∈ Things, i ∈ Nat) (Array(Nat)) {
    n = count(t, i)
    var at := array { 0 : _ ∈ 0..n - 1 }
    loop k = 0, j = i + 1 invariant 0 <= k && 0 <= j { k >= n || j >= len(t) -> (); else -> { at[k] := j; again(k + 1, after(t, j)) } }
    at
}
```

Since [ADR 0336](../../docs/decisions/0336-a-body-answers-what-it-leaves.md) it is compiled once, a body of its own. Two faults then met:

1. **The table it closes was typed by its header's claim**, `Array(Nat)`. A table's type in the IR says how its entries are held, so one typed of all the naturals was held as integers of any size, whatever its facts. In a body every table it makes loses such a set now (`ir.ClaimsNoSize`), and the facts choose (ADR 0079, 0189 item 3).
2. **The type of an answer that is a table of numerals was left as the program has it**, where the table made is of Windows' own. A single number's was rewritten, and a table's was not, since no body had answered one. And a body whose table of numbers is held so is opened, as one that answers such a number was: its caller reads numbers.

`places` stands now, and its positions are words. `tasks.oro` on Windows is compiled at the second way and not the third, and is 20,346 lines of LLVM where it was 21,049.

`TestABodysTableIsHeldAsItsFactsAre`; `PlantClaimIsASize` and `PlantNumeralsAnsweredBare` are seen.

## The judge of ranges reads a table handed back

A function that is lent a table hands back one as long, where each way out of it gives a version of that parameter. `ir/judge` reads so off the text (`back.go`), and 65 ranges of the corpus that were owed a reason have it. `TestATableHandedBackIsAsLong`; `PlantBackOfAnyWay` is seen.

## What was not built

**An answer that no caller reads.** `win/logons.oro` reads six fields of a record of 60 that Windows gives. Written out at its call, the unread ones fell away. In a body of its own all are answered, through four functions: 3.4 times the text, and an executable of the same size, since LLVM drops them. To drop them here is a least fixed point over the calls: an answer is read where a statement reads it, or where it is an answer that is read.

## Paid and bought

| | |
|---|---|
| bought | no way of compiling lost to these two; one body more that stands |
| compiler | about 25 lines, and 115 of the judge |
| compile time | `tasks.oro` one way less; else none to see |
| rules made less general | none |

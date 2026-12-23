# What a call writes, nobody else reads: a comparator, a second name and a map, 2026-12-23

**Wrong answers, three of one cause**, the first found by the worker that finished `math` and `sort` (golib-math-2026-12-23), the other two in looking for what else the cause reached.

## What was wrong

1. **A comparator that reads the table being sorted.**
   ```oro
   var t := array { 3, 1, 2 }
   u = array { 10 }
   slices.SortFunc(t, fn(a, b) { if u[t[0] - 3] == 10 { cmp.Compare(Int)(a, b) } else { 0 } })
   ```
   `t[0]` was known to be 3, so the index was proven 0; Go's sort was moving t, and the program stopped with *index out of range [-2]*. With `t[0] == 3` for a condition the order was one thing at one call and its opposite at the next.
2. **A second name of what a call took**: `u = t`, then a host's call that may write what it is given, then `u[0]`, printed what the call had left, 0 for 7. A store in the call's place was refused by the same rule, P3 (ADR 0205).
3. **A finished map given to a call that may write it** (ADR 0191 refused a table there and not a map); and a live one read by a second name.

The second and the third need a declaration that says nothing of what it does to its argument. None in `targets/` was found that reaches them; the first is reached by `slices.SortFunc` as it ships.

## What it is

A call {x ↦ _} C {x ↦ _} owns x for the whole of C, and what C calls back runs inside C. Two that run together may share only what neither writes: Reynolds' condition that a procedure and its argument do not interfere (1978), and the premise of separation's rule for them. The IR threads a version of a buffer through each write, and the λ read the version its own call consumed: a use after the write, which the printers, who write in place, made a read of whatever was there.

So: **a function given to a call reads nothing that the call writes** (`readsWhatIsWritten`, eval/call.go), its length apart, which no call changes; and **a call that takes a buffer is a write of it, for P3 as a store is** (`handOn`). Another table may be read, and what is needed of t is read before: `k = t[0]`.

The rule says no more than it must, and one program is refused that could be right: a sort of `t[1:3]` whose comparator reads `t[0]`. Which of a part's places are read is not asked.

## Witnesses

`TestAFunctionReadsNothingItsCallWrites`, `TestAMapACallMayWriteIsNotGivenFinished`, `TestASecondNameOfWhatACallTook` (`cmd/build/underwrite_test.go`), each with a true program beside the false ones, and its fault planted: `PlantReadsWhatIsWritten`, `PlantFrozenMapWritten`, `PlantHandedStillStands`, `PlantMapReadStale`. With the last three the program prints 0.

## With it: a loop not proven to end is named

`oro check` said `loops 1/2 terminate` and not which. It says `f, line 3: this loop is not proven to end` under the count, once a line however many places the loop is staged at (`TestALoopNotProvenToEndIsPlaced`, `ir.PlantLoopUnplaced`).

## Paid and bought

| | |
|---|---|
| emitted text | none changed |
| refusals | three new, each of a program that could answer wrongly but for the part above |
| compile time | the rule reads a λ's statements once, at its call; not measured apart |
| compiler | about 80 lines, half of them comments |
| language | nothing new |

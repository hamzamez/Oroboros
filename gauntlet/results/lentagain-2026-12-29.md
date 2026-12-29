# A table lent to a host at each entry of another

2026-12-29. Branch `after`. A wrong answer on Windows, in main; found by the raylib session's wall 40, which was refused for another reason.

## The wrong answer

```oro
var b := array { 1 : _ ∈ 0..999 }
t = array { held.sum(b, k) : k ∈ 0..9 }        // a C function given b, ten times
```

On Windows the compiler gives storage back where its last use is. A comprehension's rule is a region that is run once an entry, and the pass that knows it of a loop's body did not know it of a rule's: b was given back at the first entry, read
at the second, and given back ten times. The heap was corrupted, and what the program printed was right by luck, or not.

The same in a `loop` was the other way: b was never given back.

## The mend

`ir/release.go`: a rule's body repeats as a loop's does. And a buffer a host statement is given back under a new name inside such a region is still the one made outside it: the name's use is a use of it, so it dies once, after the region.
The first mend had the first half alone. The table was then given back before the statement that reads it, and the program still printed what it should. It was found by reading the IR, not by the run.

`TestATableLentAtEachEntryDiesOnce` (the text, two targets, a comprehension and a loop) and `TestATableLentAtEachEntryIsWhole` (the run). Faults: `ir.PlantEntryMadeOnce`, `ir.PlantPassedOnUnused`, `ir.PlantLentAgainLost`.

## Paid and bought

| | |
|---|---|
| bought | storage given back once; one leak fewer |
| emitted text | no program of the corpus: none lends a buffer inside a comprehension |
| compile time, run time | nothing measurable |
| the compiler | some 25 lines |

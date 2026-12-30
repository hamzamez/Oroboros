# A proof taken for a table of wider sets, 2026-12-30

A wrong answer, in main since 2026-12-25. Found by the merge check's gate, which runs what was proven.

```oro
set Pair = record { from ∈ Nat, to ∈ Nat }

fn low(t ∈ Array(Pair), i ∈ Nat) (r ∈ Nat) { if i < len(t) { t[i].to } else { 0 } }
```

This is true and is accepted. Then `to ∈ Nat` becomes `to ∈ Int`. The claim `r ∈ Nat` is false now, and the compiler accepted it, on a machine that had compiled the first. From an empty store it was refused.

## The cause

A function proven once is not proven again: its proof is stored under its text, with what it calls (2026-12-23). A table of records is one table of all its fields, side by side, and its type is one for all of them, `(array int)`, whether a
field is in `Nat` or in ℤ. The set of each field was given to the prover beside the type two days later (2026-12-25), in memory only. So a proof rested on what its text did not say, and two functions of one text had one proof.

The same fact was missing from what eval's gate reads, which is that text. It drew a negative number for a field in `Nat`, and said a true claim of `next/json` was false. `word` is the first function of the corpus whose claim rests on a
field's own set, so nothing had asked before.

## What was done

- The sets of a table's fields are written in the text of a function being proven, `(rows (%0 (int 0 +inf) int))`, and read back (`ir/print.go`, `ir/read.go`, [ir.md](../../docs/spec/ir.md)). A printer is not given them: no emitted text changed.
- The gate draws each field from its own set.
- Eight kinds of set were each widened after a proof of the narrower: a field, a tuple's part, a field of a field, a field beside a text, a set with a condition, a map's value, a constructor's, a function of the logic's. The first three were
  accepted by main; two of them are pinned as wrong with the fault planted. The other five were right.
- **Every field held in memory alone says why no proof rests on it** (`TestWhatAProofRestsOnIsInItsText`), for a function, a statement and a region. A new one is written in the text or gives its reason. The three were read whole for this,
  and `rows` was the only one left out.

## Two more the check found

- `ir.CheckFile` had been taken out as called by nobody. The differential's program calls it, and no package's build sees that program.
- Two places that catch a refusal, both new in this batch, did not put back what held while the part was staged. No program is known that it made wrong.

The number of operations counted is 56 lower, 32,571 of 32,573, and of loops 38, 10,663 of 10,919: seven programs with processes are refused on Java, and a refused program is told no count since this batch. What is not proven is as it was.

## Paid and bought

| | |
|---|---|
| a wrong answer | gone |
| emitted text | none changed by it |
| compile time | not measured apart: a line of text for a function with such a table |
| the store | proofs of functions with such tables are made once more |
| compiler | about 45 lines, a third of them reading |
| language | nothing |

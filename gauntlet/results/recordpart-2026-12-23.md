# A table that is a part of a value is in its part's set, 2026-12-23

**A wrong answer, on main too.** Found while answering the book's finding 353.

```oro
set R = record { b ∈ Array(0..255), k ∈ Int }
fn at(r ∈ R, i ∈ 0..2) (0..255) where len(r.b) == 3 { r.b[i] }
at(record { b : array { 72, 305, 33 }, k : 1 }, 1)        // 305, said to be in 0..255
```

A table's set was owed where the table is the parameter itself, and where it is a tag's payload. A record's part and a pair's were given to `in`, which owes a number's set and asks nothing of a table. So a table
written, one known only when it runs, a map's values and a record in an Option were all accepted, and the body assumed the set.

**The law**: v ∈ S₁ × S₂ iff each part is in its own set. Membership is one function over the structure of a set, and here it was two, one with tables and one without. `intoSet` is the whole of it, and every
part is asked by it (`eval/claim.go`). `TestARecordsTableIsInItsSet`, `eval.PlantPartUnowed`.

## With it

- **A refusal names the entry**: "is given a value outside it: entry 2 is 305" (the book's 353), for a parameter, a part, a payload and a binding's claim.
- **A refusal inside a `case`'s arm says its line** (the book's 352). A pattern's names are renamed in its arm and the arm lost every line, so the function's own line was said. `TestARefusalInAnArmSaysItsLine`.
- **A store in an arm is spelled in a block** in messages, `else -> { x := 1 }`: as it was printed it did not read back (two of the library's new programs).

## Paid and bought

| | |
|---|---|
| wrong answers | one |
| refusals | a program giving a record or a pair a table out of its part's set, or not proven in it |
| emitted text, compile time | by the batch's check, asked once for `next` |
| compiler | about 60 lines, and one special case of a payload gone |
| rule less general | none |

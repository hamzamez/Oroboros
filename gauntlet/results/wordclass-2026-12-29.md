# Tables that are one are of one word

2026-12-29, found by the list by cons ([conslist](conslist-2026-12-29.md) §5).

## What was wrong

```oro
e = alloc(array { 7 : _ ∈ 0..1 })
f = alloc(array { b + k : k ∈ 0..1 })          // b has no bound: b + 1 may be 2^63
t = if b % 2 == 0 { e } else { f }
```

Go said `cannot use e8 (variable of type int) as uint64 value in assignment`. `f`'s entries need the unsigned word, e's do not, and t may be either, so all three are `[]uint64`. The type was given so, to the class of tables that are one (Theorem D′).
What is put in a table was converted by what is known of that table alone, and e's 7 stayed an `int`. A loop that begins with one and goes on with the other, and a table that has both in it, did the same. A program on Windows ran, since both words are its `i64`.

No answer was wrong: the program was not built. It is in main.

## What it is now

- Before the entries are converted, the class is asked: the types the function would end with are worked out on a copy, only where some table needs the unsigned word and another does not, and only on a host that tells the two words apart (`classes`, `ir/words.go`). On Windows they are one type, and asking there renumbered the text of 12 programs for conversions that do nothing.
- **The verifier asks it of each entry**, a store's and a rule's, where the host tells the two words apart (W5, `ir/verify.go`). It had let the text through, as it had the number of any size compared as a word ([wideparam](wideparam-2026-12-29.md)) the same day. Both rules were missing for one reason: W5 asked of a flow whether its two ends are of one kind, and any two integers are.

## What the book's chapters showed

All 29 were run on this batch, and four differed from what they print.

- **A definition that nothing calls was refused without its parameters' names**: ``round(F32, `…` * `…`)`` for `round(F32, w * h)`. A theorem's proof named them and a definition's did not. In main the export's own refusal followed with the names; the batch says a refusal once, and it was the wrong one. Every definition's parameters are named in its proof now.
- `false at: n = 0, for all that is known of OnesCount64`: where a claim is false for some value of a function nobody computes, the line says whose value is free (`anyValueOf`, `ir/known.go`; the book's finding 395). It said `false at: n = 0`, and it is true there.
- `n ∈ 0..9 ∪ 13..19` of an n in 0..100 has one comparison fewer, `0 <= n` being known.
- The library's sort fills its second table of numbers, so that its proof holds for every set: one loop more in the chapter's count.

## Paid and bought

| | |
|---|---|
| compiler | 60 lines in `ir/`; a rule moved in `eval/` |
| accepted now | the programs above, on Go |
| emitted text of the corpus | none on Go nor for the browser, of 485 programs. On Windows the two words are one type and the rule does not ask |
| compile time | of the corpus, Go 774 s before and 776 after, the browser 669 and 666: none seen |
| witness | `TestTablesThatAreOneAreOfOneWord`, with `PlantElemWordOfOneTable` and `PlantEntryWordUnchecked`; a case of `TestALemmaIsAnInduction`; `TestARefusalSaysWhoseValueIsFree` |

# An index is a word by its obligation

2026-12-23. A right program refused, found by [topng](../../examples/image/topng.oro) ([handshake](handshake-2026-12-23.md)):

```oro
export fn pick(b ∈ Array(0..255), at ∈ 0..2^63-1, p ∈ 0..2^32) (Int) {
    if at <= len(b) && 3 * p < len(b) - at { b[at + 3 * p] } else { 0 }
}
```

`at + 3 * p` was proven below `len(b)`, and then refused: "an index is [0, 9223372049739677694], … held in the UNSIGNED word". The interval of a sum of two is the sum of their intervals, and it passes 2^63.

## The algebra

The domain of a table is `[0, len(b))`, a length is a word, so the domain is a part of the word: **being an index is stronger than being a word**. The program was already asked to prove the first, at the same place, or refused; to ask the second again by a
weaker means could only refuse what is right. The sum is made exactly in the unsigned word, and where it is an index the conversion to the signed one is the identity.

It says nothing of the sum elsewhere: the fact is the index's, *where it is asked*, and is not carried back to the operation, which may stand before the guard that proves it. A size is asked of no table, so its interval still decides it.

A false index said two things, and says one: that it does not follow, with an example that breaks it.

## Paid and bought

| | |
|---|---|
| refusals | such an index is accepted, on a table's read and its store |
| run time | the sum in the unsigned word and a conversion, which is no instruction on x86-64 |
| compile time | none: a question is not asked |
| emitted text | the merge's check says; only what was refused can change |
| compiler lines | 5 |
| rule made less general | none |

`TestAnIndexIsAWordByItsObligation` (three right programs, beside one index past the end, one of which nothing is asked, and a size), with `PlantIndexByInterval`; `TestAnIndexPastTheWordsIntervalIsRead` runs it on Go and windows, at the last entries and past them.

**Left**: above the unsigned word, where the sum is held in ℤ, an index is still asked its interval; no program has met it.

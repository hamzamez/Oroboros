# A buffer read inside an `if` was taken for one nobody reads, and a table written whole holds no zero

2026-12-29. Two things about one theorem, the written prefix of [`ir/fill.go`](../../ir/fill.go): a loop that writes `b[i]` for each i from 0 and leaves at the end has written every entry.

## The wrong answer

On Windows a buffer whose zeros nobody reads is given memory as it comes. Whether anybody reads them was asked of each statement's own arguments, and not of the arms of an `if`:

```oro
a[k] := if k + 7 < n && c > 0 { a[k + 7] } else { 5 }
```

`a[k + 7]` is read before it is written, so it is 0; the reading stands in an arm, and was not seen. Fresh memory is zero, which hid it: one call answered rightly. Thirty rounds beside a table that is given back each time summed that table's entries:

| | Go | Windows before | Windows now |
|---|---:|---:|---:|
| the program of `TestAnEntryMadeByAnIfReadsZeros` | 361080 | 376305 | 361080 |

361080 is 30 · (4000 · 3 + 1 + 7 · 5), worked out by hand. By the code the fault is as old as the rule, 2026-11-09; no older compiler was run to see it.

**No program of the repository was affected**: the Windows text of all 485 is the same with the mend as without it.

## The right program refused

Found the day before in the JSON library, whose `read(Array(record { a ∈ 1..9, b ∈ 1..9 }), s)` was refused, "the body does not establish that its result is in …". It needs no JSON:

```oro
fn num(i ∈ Nat) (1..9) { if 1 <= i && i <= 9 { i } else { abandon("x") } }

t = array { (num(i + k), num(j + k)) : k ∈ 0..4 }      // an entry was said to be in 0..9
```

A table of one column is a rule, whose entries are what its body gives. A row of two parts is two buffers and a loop that fills them, and the zeros the buffers are made with stayed in what was known of the entries for ever. With one part in a range without 0, the claim failed.

By the theorem each entry after such a loop is one of the values stored. So where the loop writes the buffer whole, what is known of the entries is what is known of those values (`writtenWhole`). A buffer filled by hand gains the same:

```oro
var a := array { 0 : _ ∈ 0..4 }
loop k = 0 { k > 4 -> (); else -> { a[k] := num(j + k); again(k + 1) } }
a[i % 5]                                               // in 1..9 now
```

A table that copies another keeps what is known of its entries by this too, a gap recorded on 2026-12-26 (`copied-table`).

Two things stood in the way. Before the decision each store stands behind the claim that its index is inside, which names the buffer; a claim stores nothing, and is passed over when what is asked is what the entries hold. And leaving on `k > n - 1` was not read as leaving on `k >= n`.

## Not done

A loop from the end, `loop k = 4 { k < 0 -> …`, whose start is a number and not `n - 1`, is not seen: the entries keep their 0. A loop that writes two entries a turn neither.

## Paid and bought

| | |
|---|---|
| compiler | 131 lines more in `ir/` |
| accepted now | a table whose row has two parts or more, one of them of a set without 0; a buffer filled by hand and then claimed of such a set |
| emitted text | of 485 programs, 2 on Go and 13 on Windows, a test fewer or a table not zeroed; no program accepted or refused otherwise |
| compile time | the 485 beside other work: Go 779 s to 697 s, Windows 1,460 s to 1,470 s. The one that looked slower, `base32law`, took 16.0 and 14.8 s before and 15.6 and 13.8 s now, by turns from empty stores |
| run time | not measured |
| made less general | the storage rule: a buffer named anywhere inside an arm or an inner loop keeps its zeros |
| witnesses | `TestAnEntryMadeByAnIfReadsZeros`, `TestTheWrittenPrefixTheorem`, `TestATableWrittenWholeHoldsWhatWasStored`, with `PlantFillWithinUnseen`, `PlantFillGtShort` and `PlantZerosStayWritten` |

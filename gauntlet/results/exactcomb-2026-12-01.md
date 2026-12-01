# A fact is combined exactly: 2026-12-01

A false proof, ahead of everything (the book's finding 206), since Fourier–Motzkin's pairs were built (2026-08). A program that read past a table's end
compiled:

    k = winuser.SendMessageA(e, 14, 0, 0)
    t = alloc(array { 0 : _ ∈ 0..31 })
    ignore(print.print_int(len(t)))
    ignore(print.print_int(if k >= 0 { t[k] } else { 0 }))

## 1. What it is

The refinement layer's facts are linear rows Σ cᵢ·xᵢ + c ≤ 0 over int64. A C function's result is assumed in its C type's set, k ≤ 2⁶³ − 1, and a table's length
in place gives a row with no variable, −32 ≤ 0. Their sum is k + (−2⁶³ + 1 − 32) ≤ 0, which is true and useless; in int64 the constant wraps to
2⁶³ − 31, **and the sum read k ≤ −2⁶³ + 31**, from which k < 5 and k < 32 follow. A constant that leaves int64 is no constant of the row. `farkas`,
beside it, has reported an overflow since it was written ("a coefficient that would overflow drops that combination, which only weakens the system");
the pairs tried before it did not, and neither did the one fact scaled.

It needs a bound within a table's length of the word's end and a fact of no variable beside it, which is why a corpus of right programs, whose words are
bounded far inside, never met it. A window message's LRESULT has that bound.

## 2. The rule

Every combination is exact or is no combination: `combMatch`'s coefficients and constant, the one-fact multiplier, a fact and a goal rewritten by the
equations in scope (`bad`, ADR 0179, which nothing here read), a row's normalization, and −2⁶³, which has no magnitude in int64.

## 3. What found it

A false control of TinyRetroPad's Go To module (a line's index past a LONG, accepted) led to the struct fields' claims
(finding 207, structleaf-2026-12-01), and one of that step's own refusals, of a font's size, was proven. What proved it was this.

## 4. What it had been holding up

**`lang.render`, how every windows program prints an integer**, was proven by it: `b[top - 1] := 45` owes 1 ≤ top, which is true (19 at first, and 19 − k with
k ≤ 18 after) and which nothing found; `rem(m, 10) ≤ 9` beside `−2⁶³ ≤ rem(m, 10)` wrapped and proved it, and everything else. Its loop states the invariant now.
Nothing else of the corpus, the libraries or the targets was refused when the sums were made exact.

## 5. Faults

`emit.PlantCombinationWraps`: 387 false goals proven of 20,000 random systems whose constants are near the word's ends, each false at a point every
fact is true at, and none without it (`TestAFactIsCombinedExactly`); and the program above, two others beside it (`TestAMessagesAnswerIsAnyWord`).

## Paid and bought

| | |
|---|---|
| bought | a false proof refused, on every target |
| emitted text | 35 windows programs, one comparison of `lang.render`'s stated invariant that LLVM drops, and renumbered |
| proofs, refusals | 14,770 of 14,822 and 2,119 of 2,431, as before; none of the corpus refused |
| compiler | about 50 lines |

# A number's text, written once

2026-12-27, on `lib-nums`. `lib/next/format.oro` was 3 times slower than by hand on Go and 6 on Windows ([library-byhand](library-byhand-2026-12-27.md)), nearly all of it in the heap ([wintext](wintext-2026-12-27.md)): a text for each digit and for each letter. Now a number's text is written into one table whose length is known first, and decoded once. Only the library changed.

## What it is

**The lengths come first.**

- n in base b has h digits, the least h ≥ 1 with ⌊\|n\| / bʰ⌋ = 0, and a "-" before them where n < 0. `in_base` counts them by dividing, then writes from the last place back.
- Of d digits in threes there are g = ⌊(d − 1) / 3⌋ separators. So a numeral of n bytes, with a separator of w, becomes n + g · w bytes.

**The invariant that places the separators.** i bytes are read, k written, c digits come before the next separator and g separators are to come:

    e − i = 3 · g + c (up to the numeral's point, at e), and after it g = c = 0
    k + (n − i) + g · w = the table's length

Every store is inside the table by it, the table is full at the end, and no separator stands in a wrong place: a fault in c is refused by the compiler. `% 3` is asked of no letter any more. g · w is a product of two unknowns, so the prover is given `(g − 1) · w ≥ 0` and `g · w ≥ 0`, as in `next/numeral`.

**The bytes are proven below 128**, those of the numeral and those of the separator, each by the loop that looks at it, so `ascii` takes the table and nothing is checked again.

**Blanks** are added to the one text that grows (ADR 0295), where they were a text of their own that was then joined. `filled`, `left`, `center` and `columns` do so.

## Measured

**The machine was not quiet** (the calibration took 785 to 856 ms for 687), so these are no results but by their size. The harness's form for `format`, 1,000 numbers a time, on one P-core, the least of 9 rounds, microseconds:

| | Go by hand | library on Go | ratio | C by hand | library on Windows | ratio |
|---|---|---|---|---|---|---|
| before | 94.5 | 295 | 3.12 | 148 | 894 | 6.05 |
| `in_base` | 145 | 252 | 1.73 | 218 | 721 | 3.31 |
| and `grouped` | 98.2 | 119 | 1.22 | 162 | 217 | 1.34 |
| and the blanks | 108 | 123 | 1.14 | 155 | 186 | 1.20 |

Each row is another window, so its ratio is what can be compared. The median ratios of the last row are 1.16 and 1.20. Go is within the noise. **Windows is about 1.2, just outside it, and was not profiled.**

**Allocations on Windows**, counted by a counter put in the place of `HeapAlloc`: **29.2 a number before, 5.0 now**, and 4 in C.

`columns`, 100 rows of four columns 2,000 times, the least of 9, not pinned, start included: Go 77 → 54 ms, Windows 192 → 125.

`hex` was measured and not changed: 1.03 on Go and 1.05 on Windows, of the same two passes by hand.

## What failed first

- **The digits were counted with no bound**, and a program with a base known only as it runs was refused: Windows holds no table that long, and JavaScript has no such word. See the first wall. `in_base` now ends the program at 2³⁰ digits, which no program lives to divide.
- **A guard of a terabyte in `grouped`**, by a division and with `utf8_valid` after it. It was as fast, but the JVM refused it (its tables end at 2³¹ − 1), and it ended a program where the old one answered. Now a numeral of more than 2²⁴ bytes, a separator of more than 64, or one that is not ASCII, goes the old way, piece by piece. **So "’" and "→" are still slow**, and every answer is what it was.
- **The first count of blanks went up to n + 1**, which may pass the word where w is any natural. It goes down.

## What was asked of it

- **No answer changed**: 326 lines, of 22 texts with 5 separators, eight widths, all 35 bases at ±2⁶² and near 0, two tables of columns, are the same bytes before and after on Go, Windows and JavaScript.
- `TestTextsInUnitsInPiecesAndInColumns` now draws three separators, one not ASCII, and has three faults more: a digit read at a wrong place, a digit of the wrong number, a text put in a wrong round. All seven of its faults are seen.
- `TestGroupingAndBasesAtTheirEdges`, new: what is no numeral, 2,000 digits, a separator of 65 bytes, every base, 2¹⁰⁰. A numeral past 2²⁴ bytes is not tried; it takes the way the 65 bytes take.
- **The three examples that use `format`** (`io/hexd`, `net/pages`, `text/expenses`; `hexd` uses `hex` too), compiled with the library of before and of now on Go, the browser, Windows and the JVM: taken and refused as before, the JVM's refusal of `expenses` in the same words. `expenses` on Go and `hexd` on Go and Windows write the same bytes for one file each. `codec/hexlaw`, `codec/utf16law` and `page/hash` use `hex` alone and are unchanged. The four of `win/` use `hex` alone too, and **were not compiled**, since `hex.oro` is as it was.
- Also passing: `TestPagesSaysWhichAreThere`, `TestEveryCommentReadIsADirective`, `TestEveryPlantedFaultIsSwitchedOn`, `./planted`. Not run: `TestTheExamplesAnswerAlike` and its later half, and the tests of `hex`, `csv` and `utf16`, whose modules are not changed.

## Walls

1. **A loop that divides by a base not known while compiling has no close bound.** With b in 2..36 it ends in 62 rounds at most, and the compiler gives 2⁶². With `b = 16` it is close. On Windows:

```text
## halving-by-an-unknown windows
A number is divided by a base of 2 at least until nothing is left: at most 62 rounds.
refused: "above max-len"
use io
use os
export fn main() {
    b = 2 + len(os.Args()) mod 35
    h = loop m = 2^62 - 1, h = 1 { m <= 0 -> h; else -> again(m / b, h + 1) }
    var t := array { 45 : _ ∈ 0..h - 1 }
    io.print_line(ascii(t, 0, h))
}
```

2. **`if utf8_valid(t) { utf8_decode(t) } else { … }` is still asked as it runs where every entry of t is known below 128**, though `utf8_decode(t)` alone is taken there. Small, no wrong answer.
3. **That two texts' bytes together are a text's is not known** (V is a submonoid of B\*). It is why a separator that is not ASCII goes the slow way.

## Not done

- **`hex.decode` in one pass.** It checks all letters and then reads them; Go's own does both at once and took 0.75 of the time by hand. Its law is `decode_by`'s, so the one pass needs it stated of an `Option`.
- **`lib/num.oro` grows texts at their front** in `places`, `sixties` and `sixtieths`, as `in_base` did. Seen by reading, not measured, and many programs' emission would change.
- The numbers on a quiet machine, and the last fifth on Windows.

## Paid and bought

| | |
|---|---|
| run time | the table above; a separator that is not ASCII and a numeral past 2²⁴ bytes pay what they did, and the look at the separator |
| allocations | 29.2 → 5.0 a number on Windows; not counted on Go |
| compile time | `text/expenses` once from a cold store: Go 26 → 42 s, Windows 85 → 77. Go again, warm, the least of two: 8.1 → 8.4 s. The cold numbers go both ways and settle nothing: **owed on a quiet machine** |
| code size | the harness's program on Windows: 12,288 → 13,312 bytes, its LLVM 156 → 175 KB; `expenses` in Go 52.5 → 53.8 KB |
| proofs | all proven, no `-checked`, on every target that took the program before |
| refusals | none new; `in_base` ends the program at 2³⁰ digits |
| library | `format.oro` 88 → 137 lines, comments with them |
| emitted text | of the examples, `io/hexd`, `net/pages` and `text/expenses` change, so the merge owes an accept |
| compiler, language | nothing |
| rule made less general | none |

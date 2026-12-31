# The library beside the same algorithms by hand, all twenty-three (2026-12-31)

The harness of [library-byhand-2026-12-27](library-byhand-2026-12-27.md) over every module that has a program, after [rowread](rowread-2026-12-31.md) and [charwrite](charwrite-2026-12-31.md).

Taken 2026-12-31 18:19, on processor 7 alone, 11 rounds, 11 minutes in all. The calibration took 726 ms before and 726 after; its reference is 687.

Microseconds for the work done once, the least / the median. A ratio is of the leasts, to the same algorithm by hand in the same column's language, and in brackets the median of the rounds' own; above 1.15 it is set **bold**, and `?` says that the two do not agree on that.

| module | size | times | Go by hand | the library on Go | ratio | Go's own library, ratio | C by hand | the library on Windows | ratio | Windows to Go |
|---|---|---|---|---|---|---|---|---|---|---|
| `heap` | 10000 | 794 | 727 / 728 | 720 / 720 | 0.99 (0.99) | **1.88** (1.88) | 377 / 379 | 386 / 388 | 1.02 (1.02) | 0.54 |
| `next/keyed` | 10000 | 553 | 995 / 995 | 841 / 843 | 0.85 (0.85) |  | 554 / 555 | 513 / 514 | 0.93 (0.93) | 0.61 |
| `next/ring` | 1000 | 17614 | 24.9 / 25.0 | 18.0 / 18.1 | 0.72 (0.72) |  | 17.5 / 17.5 | 17.0 / 17.0 | 0.97 (0.97) | 0.94 |
| `next/fenwick` | 100000 | 183 | 1911 / 1922 | 1898 / 1904 | 0.99 (0.99) |  | 1622 / 1636 | 1808 / 1815 | 1.11 (1.12) | 0.95 |
| `next/union` | 100000 | 172 | 2178 / 2184 | 1887 / 1903 | 0.87 (0.87) |  | 1867 / 1886 | 1727 / 1730 | 0.92 (0.92) | 0.92 |
| `relation` | 10000 | 117 | 2682 / 2688 | 2704 / 2715 | 1.01 (1.01) | 0.94 (0.94) | 2717 / 2739 | 2362 / 2369 | 0.87 (0.87) | 0.87 |
| `reach` | 100000 | 223 | 1701 / 1708 | 1785 / 1803 | 1.05 (1.05) |  | 1305 / 1314 | 1403 / 1407 | 1.08 (1.07) | 0.79 |
| `fold` | 100000 | 3681 | 92.4 / 92.6 | 96.6 / 97.3 | 1.05 (1.05) |  | 80.6 / 80.6 | 81.4 / 81.6 | 1.01 (1.01) | 0.84 |
| `sequence` | 10000 | 6593 | 45.0 / 45.2 | 55.8 / 56.1 | **1.24** (1.24) | 1.00 (0.99) | 40.2 / 40.2 | 46.0 / 46.0 | 1.14 (1.14) | 0.82 |
| `matrix` | 64 | 1602 | 262 / 265 | 255 / 259 | 0.97 (0.98) |  | 206 / 207 | 187 / 187 | 0.91 (0.90) | 0.73 |
| `hex` | 100000 | 3723 | 170 / 171 | 188 / 190 | 1.10 (1.11) | 0.80 (0.81) | 80.3 / 80.8 | 99.6 / 100.0 | **1.24** (1.24) | 0.53 |
| `next/csv` | 2000 | 2063 | 157 / 157 | 184 / 187 | **1.17** (1.19) | **3.05** (3.06) | 157 / 158 | 145 / 145 | 0.92 (0.92) | 0.78 |
| `format` | 1000 | 6212 | 86.7 / 86.9 | 102 / 102 | **1.18** (1.18) | **1.72** (1.72) | 136 / 136 | 48.1 / 48.2 | 0.35 (0.35) | 0.47 |
| `text` | 10000 | 681 | 1486 / 1491 | 1103 / 1108 | 0.74 (0.74) | **1.43** (1.43) | 431 / 433 | 756 / 760 | **1.75** (1.75) | 0.69 |
| `chars` | 100000 | 1134 | 526 / 527 | 428 / 430 | 0.81 (0.81) |  | 257 / 259 | 274 / 275 | 1.06 (1.06) | 0.64 |
| `next/random` | 10000 | 8084 | 48.6 / 48.6 | 48.5 / 48.6 | 1.00 (1.00) |  | 36.6 / 36.7 | 36.6 / 36.6 | 1.00 (1.00) | 0.75 |
| `sort` | 10000 | 718 | 490 / 491 | 538 / 539 | 1.10 (1.10) | **2.53** (2.52) | 443 / 444 | 416 / 417 | 0.94 (0.94) | 0.77 |
| `grammar` | 200 | 1811 | 203 / 204 | 323 / 324 | **1.59** (1.59) |  | 164 / 165 | 235 / 236 | **1.43** (1.43) | 0.73 |
| `int` | 1000 | 3113 | 116 / 116 | 119 / 119 | 1.03 (1.03) |  | 98.6 / 98.7 | 96.9 / 96.9 | 0.98 (0.98) | 0.81 |
| `calendar` | 1000 | 7735 | 56.2 / 56.4 | 66.2 / 67.6 | **1.18** (1.19) | **3.70** (3.72) | 53.3 / 54.5 | 38.9 / 38.9 | 0.73 (0.71) | 0.59 |
| `split` | 10000 | 2051 | 783 / 784 | 656 / 660 | 0.84 (0.84) | 0.17 (0.18) | 506 / 508 | 448 / 450 | 0.89 (0.89) | 0.68 |
| `utf16` | 10000 | 3644 | 82.2 / 83.0 | 94.9 / 95.3 | 1.16 (1.15) ? | **3.13** (3.11) | 76.1 / 76.9 | 79.2 / 79.6 | 1.04 (1.03) | 0.83 |
| `ways` | 128 | 1531 | 294 / 294 | 384 / 396 | **1.31** (1.35) |  | 192 / 193 | 224 / 224 | **1.17** (1.16) | 0.58 |

Geometric mean of the ratios: Go 1.024, Windows 0.986. The start of a program, and the making of what it reads, is taken off each time; it is under 5% of a run, or what it is is said.

## What is above 1.15

- **`text` on Windows, 1.75**: the check that bytes are a text, a byte at a time. Mended the same day, 0.90 ([textcheck](textcheck-2026-12-31.md)).
- **`grammar` on Windows, 1.43, and 1.22 on the 28th: where the code lies, and no change of ours.** The parser's function is the same text in the compilers before and after the jump. With 16, 32 or 48 bytes put before the first function the same program takes 342 to 430 ms, its best 1.15 times C's one time here. It is a loop over a chain of
  comparisons, short jumps all through. **A ratio of `grammar` under 1.25 apart says nothing.**
  Aligning loops to 32 bytes and functions to 64 brings its four places within 338 to 361 ms. Over all twenty-three programs, each at four places, it gains 0.4% and costs 4.6% of size, so it is not taken.
- **`grammar` on Go, 1.59**: the machine asks at each step whether its place is inside the grammar's table, which is not proven, and Go asks again ([library-byhand-2026-12-27](library-byhand-2026-12-27.md) §3). Not built: an invariant of the program's table.
- **`sequence` on Go, 1.24**: Go's own `append` to a hundredth.
- **`ways` on Go, 1.31**: [fourtimes](fourtimes-2026-12-31.md) and [rowread](rowread-2026-12-31.md) say what is left.
- **`hex` on Windows, 1.24, and 1.19 alone on the machine**: writing the letters is at 1.05 and reading them back is the rest. Both tables are filled with zeros before they are written, 9 ms of 150: the compiler leaves the zeros out where a loop writes `b[h]`, and not where a turn writes `b[2 * h]` and `b[2 * h + 1]`
  (built since, [strides](strides-2026-12-31.md): writing the letters is level with C). What is left asks two letters one after the other where C asks both at once. Reading a table's length once before the loop gained 1.5%, and one question about the length in place of two 0.8%; neither is taken.
- **`format` on Go, 1.18**: two texts copied from tables nobody uses again; 1.06 since [sharetext](sharetext-2026-12-31.md).
- **`calendar` and `csv` on Go, 1.17 to 1.18; `utf16` on Go, 1.16; `ways` on Windows, 1.17**: not looked into since.

## The same evening, after three more steps

After [strides](strides-2026-12-31.md), [sharetext](sharetext-2026-12-31.md) and [ongo](ongo-2026-12-31.md): taken 22:48, 12 minutes, the calibration 726 ms before and 727 after. Geometric mean of the ratios: **Go 0.956, Windows 0.936**. The rows that moved by 0.04 or are above 1.15:

| module | Go, before | Go, after | Windows, before | Windows, after | Windows to Go |
|---|---|---|---|---|---|
| `sequence` | 1.24 | 1.24 | 1.14 | 1.14 | 0.82 |
| `hex` | 1.10 | 1.03 | 1.24 | 1.17 | 0.54 |
| `next/csv` | 1.17 | 1.01 | 0.92 | 0.79 | 0.77 |
| `format` | 1.18 | 1.08 | 0.35 | 0.36 | 0.52 |
| `text` | 0.74 | 0.52 | 1.75 | 0.90 | 0.50 |
| `grammar` | 1.59 | 1.08 | 1.43 | 1.43 | 1.07 |
| `calendar` | 1.18 | 0.82 | 0.73 | 0.72 | 0.84 |
| `split` | 0.84 | 0.77 | 0.89 | 0.79 | 0.67 |
| `utf16` | 1.16 | 1.16 | 1.04 | 0.98 | 0.76 |
| `ways` | 1.31 | 1.21 | 1.17 | 0.98 | 0.53 |

- **`grammar` on Go was not an invariant of its table**, as is said above and was since the 27th: it was a chain of comparisons, which is a `switch` now, and tables that Go read through a variable.
- **`grammar` on Windows is slower than on Go now**, and is the one row of which that is so. Where its code lies is 25% of it. The rest is a flag: where a letter does not match, the library goes round its loop once more with `fail` at 1, and LLVM adds "it matched", 0 or 1, to both places, so that
  each step waits for the letter to be read. C's jumps to where a failure is handled, and the processor guesses that there is none. LLVM's own option for it (`-jump-threading-across-loop-headers`, "for testing") takes 302 ms to 261 where C takes 253, `csv`, `utf16` and `reach` 6 to 9% less, and no program more; and with it one
  of 247 examples, `win/outline`, is not compiled in two minutes. So it is not taken, and the one case, a jump whose constant answers the loop's first question, is ours to print.
- Left above 1.15 otherwise: `sequence` on Go (Go's own `append`), `ways` on Go, `utf16` on Go (short of room at the start), `hex` on Windows (reading).

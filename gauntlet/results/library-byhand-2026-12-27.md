# The library beside the same algorithms by hand

**Timed on a quiet machine on 2026-12-28.** The geometric mean of the library to the same algorithm by hand is 1.03 on Go and 1.15 on Windows. Five rows are over by more than a third: `csv` and `grammar` on Go, `texts` (4.2 times), `chars` (2.0) and `format` (1.6) on Windows; §3 says what each slower row is owed to.

## 1. The method

```bash
go run -C gauntlet/library/harness . -work C:/d/oroboros-tmp/w/bench-lib/run -into ../../results/library-byhand-2026-12-27.md
```

[`gauntlet/library/`](../library/) has, for each of the 17 modules whose work is computing and for `lib/int`, one program in Oroboros (`oro/`), the same algorithm by hand in Go (`harness/hand/NAME`) and in C (`harness/hand/c`), and, for eight of them, what Go's own library has (`harness/hand/NAME-std`).

- **Each form is a program that takes a size and how many times**, and prints one number, the answers of all rounds put together. Nothing is known while compiling, each round changes what the next reads, and the number depends on every round.
- **All forms of a bench print the same number, in every run, the timed ones too.** The harness checks each and stops, printing what each form said. `-plant=heap` makes the Go and the C by hand answer wrongly, at the link and at the compile: it stopped with `THE FORMS ANSWER DIFFERENTLY` and exit code 1.
- **The clock** is the cycles the system charges to the process (`QueryProcessCycleTime`), so what another program takes of the core is not in it, and a Go form's collector is.
- **One P-core**: the harness pins itself as `cmd/check` pins its pairs, and what it starts inherits that. Every form sees one processor.
- **Long enough**: the fastest form of a bench runs 0.3 s and none past 2 s, where this laptop slows any code. All forms run the same number of times. The start and the making of the inputs, a run of no rounds, is under 5% and is taken off.
- **Rounds**: 11, the forms one after another, each round beginning with another. The least, the median, and both ratios to the form by hand in the same language. Under 15% nothing is called a difference.
- **Quiet** is `cmd/check`'s calibration, before and after, within 1.15 of `gauntlet/check/calibration.txt`. Otherwise the table begins by saying that it is no result.

**By hand** means the library's algorithm step by step: the same draws, passes, tables and stable merge sort, places halved at each `find`, hexadecimal letters checked and then read, a text made at each step. Numbers are held as wide as the program needs, which is 32 bits nearly everywhere, and is what the compiler chose too. **Go's own library** is another program: `slices.Sort` and `slices.SortStableFunc` are other algorithms, `encoding/csv` makes a text of every field, `strings` knows every alphabet. The grammar's machine by hand runs the program that the library's combinators make, read off what they compile to (`harness/hand/parsing/json.inc`), so that both take the same steps.

## 2. The numbers

<!-- numbers -->

Taken 2026-12-28 01:15, on processor 7 alone, 11 rounds, 9 minutes in all. The calibration took 726 ms before and 726 after; its reference is 687.

Microseconds for the work done once, the least / the median. A ratio is of the leasts, to the same algorithm by hand in the same column's language, and in brackets the median of the rounds' own; above 1.15 it is set **bold**, and `?` says that the two do not agree on that.

| module | size | times | Go by hand | the library on Go | ratio | Go's own library, ratio | C by hand | the library on Windows | ratio | Windows to Go |
|---|---|---|---|---|---|---|---|---|---|---|
| `next/heap` | 1000 | 15700 | 47.5 / 47.6 | 40.9 / 40.9 | 0.86 (0.86) | **2.07** (2.07) | 29.7 / 29.7 | 19.1 / 19.1 | 0.64 (0.64) | 0.47 |
| `next/ring` | 1000 | 17687 | 24.9 / 25.0 | 16.6 / 16.7 | 0.67 (0.67) |  | 17.5 / 17.5 | 23.3 / 23.3 | **1.34** (1.33) | 1.40 |
| `next/fenwick` | 10000 | 2065 | 161 / 161 | 160 / 160 | 0.99 (0.99) |  | 142 / 143 | 143 / 144 | 1.01 (1.00) | 0.90 |
| `next/union` | 100000 | 172 | 2177 / 2181 | 1887 / 1888 | 0.87 (0.87) |  | 1871 / 1885 | 1712 / 1715 | 0.91 (0.91) | 0.91 |
| `next/relation` | 10000 | 115 | 2681 / 2687 | 2700 / 2702 | 1.01 (1.01) | 0.94 (0.94) | 2712 / 2716 | 2789 / 2818 | 1.03 (1.03) | 1.03 |
| `next/reach` | 100000 | 218 | 1690 / 1710 | 1779 / 1791 | 1.05 (1.05) |  | 1285 / 1293 | 1371 / 1373 | 1.07 (1.06) | 0.77 |
| `next/fold` | 100000 | 3740 | 92.5 / 92.6 | 97.4 / 98.9 | 1.05 (1.07) |  | 80.7 / 80.7 | 82.1 / 82.3 | 1.02 (1.02) | 0.84 |
| `next/list` | 10000 | 6395 | 45.0 / 45.5 | 55.8 / 56.1 | **1.24** (1.24) | 1.00 (0.99) | 40.6 / 40.6 | 51.3 / 51.7 | **1.26** (1.27) | 0.92 |
| `next/matrix` | 64 | 1488 | 262 / 263 | 321 / 324 | **1.23** (1.23) |  | 208 / 210 | 187 / 200 | 0.90 (0.94) | 0.58 |
| `next/hex` | 100000 | 2730 | 204 / 205 | 204 / 206 | 1.00 (1.00) | 0.67 (0.68) | 110 / 110 | 116 / 116 | 1.05 (1.05) | 0.57 |
| `next/csv` | 2000 | 1961 | 143 / 147 | 216 / 219 | **1.51** (1.50) | **3.43** (3.37) | 202 / 205 | 178 / 180 | 0.88 (0.87) | 0.82 |
| `next/format` | 1000 | 3146 | 87.0 / 87.2 | 101 / 102 | **1.16** (1.17) | **1.72** (1.72) | 136 / 136 | 213 / 215 | **1.57** (1.58) | 2.10 |
| `next/texts` | 1000 | 7860 | 129 / 130 | 104 / 104 | 0.80 (0.80) | **1.51** (1.51) | 38.0 / 38.1 | 160 / 160 | **4.21** (4.20) | 1.54 |
| `next/chars` | 100000 | 1134 | 525 / 527 | 427 / 428 | 0.81 (0.81) |  | 257 / 258 | 507 / 508 | **1.97** (1.97) | 1.19 |
| `next/random` | 10000 | 8203 | 48.6 / 48.6 | 48.5 / 48.5 | 1.00 (1.00) |  | 36.7 / 36.7 | 36.6 / 36.6 | 1.00 (1.00) | 0.76 |
| `sort` | 10000 | 719 | 490 / 491 | 533 / 533 | 1.09 (1.09) | **2.52** (2.53) | 443 / 443 | 416 / 417 | 0.94 (0.94) | 0.78 |
| `grammar` | 200 | 1821 | 203 / 203 | 323 / 324 | **1.59** (1.59) |  | 164 / 165 | 201 / 201 | **1.22** (1.22) | 0.62 |
| `int` | 1000 | 3198 | 116 / 116 | 119 / 119 | 1.03 (1.03) |  | 98.7 / 98.8 | 94.0 / 94.0 | 0.95 (0.95) | 0.79 |

Geometric mean of the ratios: Go 1.030, Windows 1.154. The start of a program, and the making of what it reads, is taken off each time; it is under 5% of a run, or what it is is said.

<!-- /numbers -->

## 3. What a slower row is owed to

Each row above 1.15, after a profile of 2026-12-28 (`gauntlet/windows/sample.go`, which now gives the program its arguments, and Go's own). None is owed to the memory model but the third of `texts` that §4 measured.

| row | what it is | whose |
|---|---|---|
| `texts` on Windows, 4.2 | two thirds of the time is the system's heap. A line takes four regions where C takes one: a text made of a table copied the table and gave it back. **Mended** (`ir/wholecopy.go`): a copy of the whole of a table is that table. 1,354 ms to 974 for the row's work, two regions left | the compiler, mended in part; the part `trimmed` cuts is a copy (the memory model); asking whether it is UTF-8 (nothing proves it) |
| `format` on Windows, 1.6 | three quarters is the heap. The same mend, and a number's digits written once into a text of their length where they were written into 20 places of the heap and copied ([render](render-2026-12-28.md)): 484 ms, from 643 | the compiler's library of terms, **mended**; what is left is texts put together one after another |
| `chars` on Windows, 2.0 | three counts, each `if p { n + 1 } else { n }`, of letters that no processor foresees. By hand `n += p` adds 0 or 1; ours were branches, and LLVM threads one into the next | the compiler, mended the same day: 597 to 308 ms ([choice](choice-2026-12-28.md)) |
| `ring` on Windows, 1.3 | the place after the last was found as `head + 1 - cap`, five steps each waiting for the one before, where C writes 0: at the end it is met exactly | the library, one line, **mended**: 499 ms to 402 |
| `list` on Windows, 1.3 | a fifth is the growing: `t := array { if i < n { t[i] } else { e } : … }` asks of each entry which side it is on. A rule on a split domain is two loops (ADR 0108), but one that fills a `var` is made a loop of stores before that pass sees it. C has `realloc` besides, which may copy nothing | the compiler |
| `grammar` on both, 1.6 and 1.2 | the machine that reads the grammar's table asks at each step whether its place is inside, which is not proven, and Go asks four times more | the library: an invariant of the program's table, not found |
| `csv` on Go, 1.5 | a field's end is found and then the field is copied, two loops where by hand there is one | the library's algorithm |
| `matrix` on Go, 1.2 | the row's beginning `i * n` is computed for each entry and the entry's place asked again. Go's compiler takes nothing out of a loop | the compiler: what a loop does not change is not taken out of it on Go; a row as a part would end both |
| `list` and `format` on Go, 1.2 | not profiled again; of `format`, §4 | |

## 4. Found while preparing

**Suspects of the smoke test**, single short rounds on a busy machine (its calibration took 771 ms for 687), to be asked again of the table. About 3 times or more by hand: `format` on both targets, `texts` on Windows. Under 3, and in every round seen: `chars` (about 2) and `grammar` on Windows; `csv`, `grammar` and `matrix` on Go. `list` on both was between 1.16 and 1.46. None of these but `format` and `texts` was looked into. `matrix` on Go is known: a row is no window yet (numbers-2026-12-26 §3).

**`next/format`: something not built.** One profile of the Go form gives 0.58 of 1.29 s to one line of `in_base`, `letter(m % b) ++ s`: a text that grows at its front is copied at each digit. ADR 0295 left the piece on the left out, since the corpus had only a numeral's digits; this is them, and in base 2 there may be 63. `grouped` is next, 0.21 s where it adds one letter at a time, each a text of its own first. **Windows was not profiled.** Each function alone, once, start-up included: `in_base` about 560 ns a number against 240 on Go, `grouped` with `decimal` about 450 against 180. That the cause is the same is a guess. The library can also go round it: digits written into a table from its end, which is what the forms by hand do.

**`next/texts` on Windows: two parts of the gap, and one not found.** The C form was changed a step at a time in a scratch copy, three runs each on a busy machine, not pinned. A copy of its own for the part that `trimmed` answers, where C by hand points into the line, was about a third of the gap (the memory model). Asking of both texts whether they are UTF-8, a byte at a time, was about a quarter (the compiler: nothing proves that a part of a text, or its small letters, is one). The rest, over a third, is not explained. On Go the same program was no slower than by hand.

**A right program is refused on Windows**, W11, a kin of nextcodec-2026-12-26's second finding. Go takes it. `oro/texts.oro` cuts its lines from one table for this reason. As a case of `gauntlet/notbuilt.txt`:

```text
## text-of-a-round-kept windows
A text of a table made in the round, stored where it outlives the round.
refused: "W11"
use os
use io
export fn main() {
    var line := array { "" : _ ∈ 0..9 }
    loop i = 0 { i < 10 -> { line[i] := ascii(array { 65 + k : k ∈ 0..3 }, 0, 4); again(i + 1) }; else -> () }
    io.print_line(line[len(os.Args()) mod 10])
}
```

**A program beside a file named as a library module does not get the module.** With `sort.oro` or `int.oro` in the program's folder, `use int` is that file, and the message is `module int has no member read`. It is the rule, the nearest wins; the message could say which file it read. The programs are `sorting`, `parsing` and `gcd` for this reason.

**The compiler's root is the nearest `go.mod` above a source.** With the harness's `go.mod` above `oro/`, `core`'s corpus test could not read `parsing.oro`: it looked for `lib/grammar.oro` in the harness's folder, did not find that `peg` is a notation, and said `line 8: "?" starts no token`. The `oro` command, which has a search path, compiled it. The Go is in `harness/` for this reason, beside the programs.

**Wrong first, in the forms by hand**: `root` in Go and C compared r · r as signed, and r is up to twice the root, so of a product near 2⁶² it passed the word and answered wrongly; the library was right, and the check of the answers found it. 
**Changed after the first smoke ratios were seen**, so read those rows knowing it. The ratios are of single short rounds on a busy machine, before and after, and between them other things moved too:

| what | why | Go | Windows |
|---|---|---|---|
| `hex`: the Oroboros form no longer copies its input each round; the forms by hand read the letters twice, checking first, where they did both at once | no form by hand copied; the library's `decode` does take two passes | 1.35 to 1.17 | 1.93 to 1.04 |
| `format`: the forms by hand make a text at each step, where they wrote the number and its commas in one | the library's `grouped` takes a text | 4.70 to 3.01 | 8.26 to 5.03 |
| `csv`, `parsing`, `relation`: the Oroboros forms no longer copy their input | no form by hand did | 1.52, 1.49, 1.07 to 1.56, 1.51, 0.99 | 1.01, 1.27, 1.09 to 1.09, 1.30, 0.99 |

So **`hex` near 1 on Windows says that the compiler does two passes as C does, not that two passes are what a good programmer writes**: one pass is better, `encoding/hex` does it, and that is the library's to change. `list` in C was for one run a new table and a copy in place of `realloc` (1.46, then 1.17); that was wrong, since `realloc` is the same algorithm and what is written in C, and it is back.

## Paid and bought

| | |
|---|---|
| bought | 18 programs that need the library, each with the same algorithm in Go and in C and eight with Go's own; one command |
| proofs | each of the 18 is proven on Go and on Windows, no `-checked` |
| compiler, library, emission | nothing changed; `gauntlet/library/harness` is a module of its own and no step of the check compiles it |
| compile time | all 80 programs and the compiler in 185 and 219 s, two builds on a busy machine |
| owed | the numbers again after the mends |
| not built | the browser; more than one size a bench; a form by hand of what waits on the outside |

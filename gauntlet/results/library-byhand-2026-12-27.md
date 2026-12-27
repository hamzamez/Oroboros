# The library beside the same algorithms by hand

**Status: the measurement is prepared and not taken.** The numbers of §2 are written by the command of §1, on a quiet machine. Nothing here is a time but where it is said, and then it is of a busy day and no result.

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

*(not taken yet)*

<!-- /numbers -->

## 3. What a slower row is owed to

*(for each bold ratio, after a profile: the memory model, something not built, or the compiler)*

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
| owed | the numbers, and §3 |
| not built | the browser; more than one size a bench; a form by hand of what waits on the outside |

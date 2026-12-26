# Codecs and formatting: hex, UTF-16, CSV, split and join, format (2026-12-26)

Row 3 of the standard library's order. Five modules in `lib/next/`, the programs that needed them, and what the compiler refused or got wrong on the way, each with its smallest program. Compiler at `5816766f`. **The machine was shared** with a full check and other
workers all along: each time below is the least of several runs, and compile times are only what was waited.

## What there is

| module | what it is | its law | how it is known |
|---|---|---|---|
| `next/hex` | a byte as two letters of sixteen | decode_by ∘ encode_by = id for every alphabet whose reading undoes its writing | proven (`examples/codec/hexlaw.oro`) |
| `next/utf16` | a text as units of 16 bits, and the units as bytes in either order; `of_file` reads what a file's first bytes say | decode(encode(s)) is s, and the other half; the pair of surrogates; the bytes | the pair by `ensure`, the bytes in `examples/codec/utf16law.oro`, whole texts tried |
| `next/csv` | a table of texts as RFC 4180 writes it | decode(encode(t)) is t, and by rows; the other half does not hold and the module says so | that a file read is a table, proven; the law tried |
| `next/split` | a text cut at a separator, and joined | join(of(s)) is s always; of(join(t)) is t where `fits(t, sep)`, which is `join`'s `where` | tried, both halves and the domain |
| `next/format` | width, padding, a base, thousands, columns | each says its own | tried |

`next/occurs` is the count of a byte with the lemma that a count grows, which `csv` and `split` both need to write a table of its right size at once. `num.decimal` was already a number with a fixed count of decimals, exactly, so `format` has none.

**The domain of a join** is exact: there is a piece, the last holds no separator, and in each other one followed by the separator the first separator is the one that follows. With one character that is "no piece holds it"; with a longer one it is less, `"xa"` before `"aa"` being cut after the x.

**CSV and Go's `encoding/csv`** differ in two places, both asked of Go: it writes a row of one empty field as an empty line and passes over it when it reads, and it reads CR LF within a field as LF. Here an empty line is a row of one empty field, written `""`, and a field's line ends are kept.

**The programs.** `examples/text/expenses.oro` reads a sheet (commas, semicolons or tabs, UTF-8 or UTF-16), counts what was spent by category in exact hundredths, prints an aligned table and writes the sheet again with a running total; it says a wrong row by its number. `examples/io/hexd.oro` prints a file's bytes.
Both answer alike on Go and Windows, and the written files are byte for byte the same.

## The tests

`cmd/build/nextcodec_test.go`, all passing on Go and Windows, and on Node as the browser's engine where they need no file:

- `TestATableOfTextsReadsBackAsItWasWritten`: 400 random tables of texts of commas, quotes, CR, LF, CR LF, blanks and letters outside ASCII, written by rows and whole. Two faults, each seen: a quote written once, a lone CR left without quotes.
- `TestACsvFileIsReadAsGoReadsIt`: twenty files written by `encoding/csv` read here, and written here read by it; six files that are none, each refused with its reason and line.
- `TestTextsInUnitsInPiecesAndInColumns`: sixty random texts through utf16, split and format, Go the judge. Four faults, each seen.
- `TestAJoinThatMayNotFitIsRefused`: the reason is checked, and the same program that asks first is taken.

## What it costs to run

200,000 rows, 1,000,000 fields, 8.3 MB, in milliseconds, the least of 15 readings in each of 5 processes. By hand is the same algorithm in Go; `encoding/csv` was timed in an earlier window.

| | by hand, Go | Go | Windows | `encoding/csv` |
|---|---|---|---|---|
| decode | 29.1 | 34.2 | 24.8 | 41 |
| encode | 22.2 | 22.1 | 13.8 | 25 |
| the first field of each row as a text | 3.6 | 3.8 | 13.9 | |

`encoding/csv` makes a text of every field, so its figure is another work's. Decoding on Go is 18% slower here and was 6% slower in another window: at the noise. **The text of a field on Windows is 2.5 to 3.9 times the hand's Go**, by the window: `part` copies the segment, checks it and copies it into the text, two allocations of the process heap. Not profiled; the cause by reading is the compiler's, below (6).

**What was wrong first in the measurement**: the timed loop read nothing of the table but its count, and the compiler left out every write, so decode was "faster than by hand" by a third. It reads a field in the middle now. And the tables of places were copied to their length at the end, about a quarter of decode's time; they are parts of what was allocated now.

## What the compiler got wrong or could not do

Each was gone round in the library or the test, and said there.

1. **A panic.** `ir/statename.go:275`, index out of range: `row` asks the type of an argument of a `require` or `assume` that is no value of the function it is in. A `where` whose predicate calls a definition with a claim, asked under a guard. The smallest found:

```oro
use io
use os
fn here(b ∈ Array(0..255), p ∈ Array(0..255), i ∈ Nat) (r ∈ Bool) {
    if i > len(b) - len(p) { false } else {
        loop j = 0 { j >= len(p) -> true; b[i + j] != p[j] -> false; else -> again(j + 1) }
    }
}
fn next(b ∈ Array(0..255), p ∈ Array(0..255), i ∈ Nat) (r ∈ Nat) where i <= len(b) ensure i <= r && r <= len(b) {
    loop i = i { i >= len(b) -> i; here(b, p, i) -> i; else -> again(i + 1) }
}
fn fits(t ∈ Array(String), sep ∈ String) (Bool) {
    p = utf8_encode(sep)
    m = len(t)
    loop i = 0 {
        i >= m -> true
        else -> {
            b = utf8_encode(t[i] ++ sep)
            f = next(b, p, 0)
            if f == len(b) { again(i + 1) } else { false }
        }
    }
}
fn join(t ∈ Array(String), sep ∈ String) (String) where fits(t, sep) {
    loop i = 0, s = "" { i >= len(t) -> s; else -> again(i + 1, s ++ t[i]) }
}
export fn main() {
    t = os.Args()
    x = "q"
    ignore(io.print_line(if fits(t, "/") { join(t, "/") } else { "n" }))
}
```

2. **W11, on Windows: a text kept from a table made in the loop is used after it is released.** The verifier stops it, so no wrong answer; Go takes it.

```oro
use io
use os
fn parts(s ∈ String) (Array(String)) { alloc(array { if i == 0 { s ++ "a" } else { s ++ "b" } : i ∈ 0..1 }) }
export fn main() {
    n = len(os.Args()) % 2
    x = decimal(n)
    var names := array { "" : _ ∈ 0..3 }
    loop i = 0 invariant len(names) == 4 { i >= 3 -> ignore(io.print_line(names[1])); else -> { p = parts(decimal(i + n)); names[i] := p[1]; again(i + 1) } }
}
```

3. **W6: two texts compared, both made by loops, and the two answers joined by `&&`** (or one `if` in another). The verifier refuses the compiler's own IR, on Go too.

```oro
use io
use os
fn f(n ∈ Nat) (Option(String)) { loop i = 0, s = "" { i >= n -> 'some(s); i > 5 -> 'none; else -> again(i + 1, s ++ "1") } }
fn g(n ∈ Nat) (Option(String)) { f(n) }
export fn main() {
    n = len(os.Args())
    x = decimal(n)
    back = case f(n) { 'some(r) -> r == x; 'none -> false }
    file = case g(n) { 'some(r) -> r == x; 'none -> false }
    ignore(io.print_line(if back && file { "y" } else { "n" }))
}
```

4. **On the browser a program that decodes a text inside an expression does not load.** `ir/js/js.go`'s `Call` puts every import among the modules, where `call` sends those that begin with `let ` to the globals: `import * as … from "let oro_utf8 = …"`. The same test in `Call` mends it. `csv`, `split`, `format` and `utf16` all meet it. The test leaves the line out.

```oro
use io

fn show(t ∈ Array(0..255)) (String) { if utf8_valid(t) { utf8_decode(t) } else { "?" } }

export fn main() {
    loop n = 0 {
        n > 2 -> ()
        else -> { ignore(io.print_line(show(alloc(array { 97 + n : _ ∈ 0..n })))); again(n + 1) }
    }
}
```

5. **On Windows a table made of what `os.ReadFile` gives is not known to be one**: "count's parameter t.rows is in Array(0..2^41), which is not proven here", where Go proves it, and Windows does of a copy of the bytes. Cause not found; `alloc(b)` does not help and `alloc(array { b[i] : … })` does. **This is `csv`'s first use**, so it should be mended before the module leaves `next`.

```oro
use io
use os
use result
use next/csv
export fn main() {
    case os.ReadFile("in.csv") {
        result.'err(e) -> 1
        result.'ok(b) -> if len(b) > 2^30 { 1 } else {
            case csv.decode(b) {
                result.'err(e) -> 0
                result.'ok(t) -> { ignore(io.print_int(csv.count(t))); 0 }
            }
        }
    }
}
```

6. **`utf8_valid(b[a:h])` and `utf8_decode(b[a:h])` each copy the segment** on Go, where a programmer writes `string(b[a:h])`. One copy is made for both.
7. **An allocation's size is decided by intervals only**, never by the claims' prover, so a claim `a <= h` between two entries of a table does not make `b[a:h]` allocatable. A guard that ends the program stands in `csv.part`, `split.part` and `csv.encode_by`.

```oro
use io
use os
set Ends = set { t ∈ Array(Nat) : len(t) >= 2 && t[0] <= t[1] && t[1] <= 5 }
fn cut(b ∈ Array(0..255), e ∈ Ends) (String) where len(b) == 5 {
    f = b[e[0]:e[1]]
if utf8_valid(f) { utf8_decode(f) } else { "?" }
}
export fn main() {
    n = len(os.Args()) % 3
    io.print_line(cut(utf8_encode("abcde")[0:5], alloc(array { k + n : k ∈ 0..2 })))
}
```

8. **A set of records with a claim may not be an `Option`'s or a `Result`'s payload, nor a tuple's part**: "p.lo is not bound". So `csv.decode` states no result set.

```oro
use io
use os
set Pair = record { lo ∈ 0..100, hi ∈ 0..100 }
set Span = set { p ∈ Pair : p.lo <= p.hi }
fn make(n ∈ 0..9) (Option(Span)) { if n == 3 { 'none } else { 'some(record { lo : n, hi : n + 3 }) } }
export fn main() { n = len(os.Args()) % 9; case make(n) { 'none -> io.print_int(0); 'some(p) -> { assert p.lo <= p.hi; io.print_int(p.hi) } } }
```

9. **A cut of a cut loses the guard** `lo <= hi` that a cut of a table keeps.

```oro
use io
use os

export fn main() {
    b = utf8_encode("abcde")[0:5]
    lo = len(os.Args()) % 3
    hi = (lo * 7 + 3) % 6
    io.print_line({ if lo > hi { "" } else { f = b[lo:hi]
if utf8_valid(f) { utf8_decode(f) } else { "?" } } })
}
```

10. **A `}` too many hides the rest of a module**: what follows it is not read and nothing says so; the program that uses it is told "module m has no member b".

```oro
pub fn a() (Int) { 1 }
}
pub fn b() (Int) { 2 }
```

11. **A predicate that loops over a text's bytes, as the `where` of a call on constants**: "cannot determine a type for the value of (fn …), of type any".

```oro
use io
fn fits(t ∈ Array(String), sep ∈ String) (Bool) { b = utf8_encode(t[0]); loop i = 0 { i >= len(b) -> true; b[i] == 98 -> false; else -> again(i + 1) } }
fn join(t ∈ Array(String), sep ∈ String) (String) where fits(t, sep) { t[0] }
export fn main() { ignore(io.print_line(join(array { "a", "b" }, ","))) }
```

12. A loop that steps by the length of a table, `again(i + m)` under `m >= 1`, was not proven to end in `split.of`, and is in a program that has only it. Written with a step of one instead.
13. `io.print` is not on the browser, so `format.columns`, whose text ends its own lines, is printed there with a line more.

## Paid and bought

- **Library**: 626 lines in six modules, their comments with them. **Programs**: 265 lines in four. **Tests**: 458 lines, about three minutes of one process on the shared machine.
- **The compiler**: no line changed. **Emitted text of what was there**: none changed; the four examples are new to the baseline.
- **Proofs**: every integer operation of the programs proven inside the word and every loop to end, 345 and 63 in `expenses` on Go.
- **Compile time**: `expenses` 23 s on Go and 68 s on Windows, for 162 lines, and under 2 s for a program that only joins. The library's definitions are proven again in each program that calls them. Not measured apart from the machine's other work: owed.
- **Any rule made less general**: none.

## Not built

- A CSV file read a piece at a time: the whole file is in memory, and a table is at most 2^40 bytes.
- `csv.encode` of rows a program made: a program writes them with `csv.row`, a text for each.
- A width that knows letters of two places. `format`'s head says so.

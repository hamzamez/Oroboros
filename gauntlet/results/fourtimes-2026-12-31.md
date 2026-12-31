# Four modules timed beside programs written by hand

2026-12-31. `calendar`, `split`, `utf16` and `ways` were the four of the first eight steps of [leaving-next-research](../../docs/leaving-next-research.md) that had no time against a program by hand. Each has one now: `gauntlet/library/oro/NAME.oro`, the same
algorithm in Go and in C under `gauntlet/library/harness/hand/`, and Go's own library where it has one. A fault planted in one (`-plant=split`) stops the harness.

## The times

A ratio to the same algorithm by hand in the same column's language, of the least of 11 rounds, on one P-core (14:32, and 15:03 after the two changes below).

| module | Go, first | Go, now | to Go's own library | windows, first | windows, now |
|---|---|---|---|---|---|
| `calendar`, 1,000 moments as text | 3.08 | 1.18 | 3.67 | 2.01 | 0.73 |
| `split`, 10,000 | 0.84 | 0.83 | 0.17 | 0.93 | 0.94 |
| `utf16`, 10,000 | 1.52 | 1.15 | 3.14 | 1.50 | 1.33 |
| `ways`, 128 places | 1.72 | 1.72 | none | 1.17 | 1.18 |
| geometric mean | 1.62 | 1.18 | | 1.35 | 1.02 |

## Each gap, by what makes it

- **`calendar`: the library.** A date was eleven texts put together, two letters at a time. The number of its characters is known, so `date`, `clock` and `text` lay them out in one table and make one text of it.
- **`utf16`: the compiler.** `s ++ string_of(c)` in a loop made a text of each character and copied it. A target may now state `concat-char!`, text(concat-char!(b, c)) = text(b) ++ string_of(c) ([ADR 0295](../../docs/decisions/0295-a-text-that-grows-is-written-in-place.md), item 1): on Go
  `utf8.AppendRune`, on Windows the one to four bytes written after the text. Go's growing text is a `[]byte` that is appended to, where it was a `strings.Builder`, the same bytes behind a pointer. Alone, on another run of the bench (10,000 characters 4,000 times): as it was 625 ms, the slice alone 610, `AppendRune` in the slice 510, by hand 436.
  A slice was no slower than a Builder at 2 to 100,000 pieces of 4 and 40 letters.
  What is left on Windows, 1.33: each character asks whether there is room, writes the length and the zero after the text; not profiled.
- **`ways`: the compiler, on Go.** Five forms of the emitted inner loop, 128 places 1,500 times, by hand 527 ms and as emitted 861: the two rows taken as slices once, so that Go checks no bound within, 703; Go's `min` in place of the two `if`s, nothing; the rows and no cap on the sum, 585. The cap is the library's, a + b or FAR, and is needless
  under the least that follows: min(d, min(F, x)) = min(d, x) where d ≤ F. A person sees that; the compiler does not. The rows are built since ([rowread](rowread-2026-12-31.md)), the least is not.
- **`split` beside Go's own** (six times faster) is `strings.Index`'s vector instructions, and Go's algorithm by hand is slower than the library.

## Paid and bought

| | |
|---|---|
| run time | above |
| emitted text | main's compiler aside, before and after: 28 of 489 examples on Go, all by the line of a text that grows, 5 of them a line longer; 37 on Windows, 30 with the same number of lines and 7 that add a character longer by 69 to 556 (`hexd` 5,877 to 6,433, `expenses` 71,969 to 72,380), the routine that writes one. Each that has a `main` builds, on windows32 too |
| compile time | the two side by side, 12 programs at a time: Go 1,259 s and 1,232 s for all, Windows 2,151 s and 2,101 s: no difference that this measure sees |
| proofs, refusals | none changed; a program with the character's routine counts its loops with its own |
| language | none; the compiler's words 210, one more |
| compiler | 22 lines in `ir/growtext.go` |
| made less general | the rule that a template which spreads its last argument is a variadic call: not where that argument is a text, which `append(b, s...)` takes as one value |
| faults | `PlantCharacterMadeAText`, and four in the Windows routine, one a length (`TestACharacterIsWrittenAtTheEnd`: both ends of each length of UTF-8, beside Go's `string(rune)`) |

What failed first: the four faults of the Windows routine passed without being seen, the test comparing lines with a text whose lines had been joined by blanks; it now asks the same path with no fault first.

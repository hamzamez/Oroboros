# What a guard said is said of the value, however often it is written

2026-12-24, on `win2`. Two refusals the Windows workers met, both of programs that are right, and three findings of the book.

## 1. The two programs

```oro
export fn first(n ∈ 0..75, a ∈ Array(0..255)) (String) { if n <= len(a) && utf8_valid(a[0:n]) { utf8_decode(a[0:n]) } else { "?" } }
export fn rest(n ∈ 0..75, a ∈ Array(0..255)) (Array(0..255)) { if n > len(a) { a } else { array { a[n + i] : i ∈ 0..len(a) - n - 1 } } }
```

The first was refused, `utf8_decode requires utf8_valid(b), which does not follow here`; the second, `tabulate size [-75, …]: below 0`. Written with two `if`s the first passed, and with `m = len(a)` named once the second did. So neither was about the claim, but about what a value is called.

## 2. What they are

An operation of ℤ, a table's length and a rule's table are functions of their operands, so the same one of the same values is one value (congruence). The compiler knew this in two places and said it in neither:
- **The prover** has two tables of one term as one, and takes the *first made* to stand for the other where it stands before it, since what is known of it must be readable there. In `A && B`, B is in an arm, so the a[0:n] it asks about does not stand before the one after it, and that one had a name of its own. *A name brings no fact.*
  It says which value it is, and the two are one value wherever they stand; so the name is the term's, and only where facts are read does the place matter.
- **The intervals** number values (`ir/onevalue.go`), and gave what is computed again the *fact* of what was computed before. A guard's comparison is no fact of one value but of two, n − len(a) ≤ 0, kept by their places; and len(a) read again had a place of its own. **What is computed again is another name of the first**, as a value narrowed by a guard
  is, and that notion was there. One line gives it, for every operation the numbering has. A header's `where n <= len(a)` was left out on purpose for the want of it, and is recorded now.

## 3. What holds them

`TestAGuardOfALengthIsOfEachReadOfIt` and `TestAGuardOfASegmentIsKnown`: seven programs accepted, and six beside them refused: the length of another table, `n <= len(a) + 1`, a[1:n] where a[0:n] was asked, another table's segment, and an `||`, which says nothing. `PlantComputedAgainApart` and `PlantTwinNamedApart` refuse the seven again.

## 4. The book's findings

- **357**: `round(F64, 2^70)` was refused as the conversion of an integer not known to be within ±2^53, where `1e21` was rounded. An integer constant past 64 bits is held as a sum of its digits until its representation is chosen; the rounding reads that sum, exactly. `2^1024` is said to overflow. `PlantLargeUnrounded`.
- **358**: the refusal of `num.decimal` at a double says its line, `line 38 of module num`. The refusal stays: x · 10ᵏ of a double is a number no representation holds yet (numbers.md §5), and `double.decimal` is the double's text.
- **359**: a private set that is a file's first word was not seen, so it was `no set` and not private. The search began at the second word. `PlantFirstSetUnread`.

## Paid and bought

- **Paid**: 77 lines of the compiler. **Compile time**: not measured; an analysis reads a value's name through one more step.
- **Emitted text**: 512 sources on three targets, before and after. Go and the browser: byte-identical. Windows: 94 differ, 36 in the digests functions are named by and 7 in the functions' order; 49 by comparisons that gained `samesign`, what the intervals now know;
  `win/fold` by its strings' order, and `pe/pe` by a seventh copy of the allocator, since one call's size is now known to be 92 or more, which is 1 KB of its binary (19,968 bytes to 20,992). `text/mixed` on Go: 5 of 5 loops proven to end, where 4 were.
- **Bought**: a guard and what it guards may be written as they are said.

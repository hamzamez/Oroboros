# 0274 — A double is written as its shortest decimal, in ECMA-262's notation

Date: 2026-12-23
Status: Accepted, built. **The notation is provisional: hamza's to confirm** (printing-research §7, question 3).

## Context

Each host writes a double its own way. The digits differ (2e23 is `1.9999999999999998E23` on JDK 17 and ART), the notation differs everywhere, and windows has nothing that writes one, so the gauntlet's program 5 did not run there.
F64 is a set of numbers ([0086](0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md)), so −0 and 0 are one, and a function of a double gives them one text.

## Decision

1. **The digits are Steele and White's**: of the decimals that round to x, those with the fewest digits, and of those the closest to x. The definition leaves nothing to choose, so every target has the same.
2. **They are computed in the language** (`lib/double/shortest.oro`), by Giulietti's Schubfach: three products of 64 by 128 bits, with 617 powers of ten computed while compiling and held as the program's constants. A target gives only the double's 64 bits. Its table is no text of ours to trust: it is the definition `⌈10ⁿ · 2^s⌉`, run.
3. **The notation is `Number::toString`'s**: in full from 10⁻⁶ up to 10²¹, `1e+21` and `1.5e-7` past them, and `0` for a zero of either sign. JavaScript's own `String(x)` is then the realization there.
4. The name is `double.decimal(x)`, beside `int.decimal` and `num.decimal(x, k)`.

## Why not

- **Each host's own text**: a program would print differently on each, and on Android wrong digits.
- **Go's notation** (`3.328335e+08`): it is one host's library and no standard, writes 333 million with an exponent, and writes `-0`, which would have to be taken back out.
- **A notation of the language's own**: a fourth one, and nothing asks for it.
- **Ryū, or Dragonbox**: Ryū's tables are as large and its digit loop longer; Dragonbox saves one product and costs many cases. Schubfach is the shortest to state, and it is what was easy to prove: every operation and every index is.
- **A table written out**, as Go and Java have it: 617 numbers of 128 bits that nobody can check by eye, where the compiler can run their definition.
- **A host's `strconv` on Go**: the same digits, in another notation, so its text would be taken apart again; its digits cost 68 ns and these 27.

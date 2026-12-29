# A decimal is read to the double nearest it (2026-12-29)

`double.decimal(x)` writes a double's shortest text (ADR 0274); nothing read one back, so JSON's numbers could not be doubles.

```oro
case double.read("6.02e23") { 'some(x) -> …; 'none -> … }
json.read(Array(F64), "[0.1, -2.5E3]")
```

## What it is

`read` is the map from the decimals to F64 that rounds to the nearest, at a half to the even one (IEEE 754), and `'none` for a text of another shape or a number past the greatest double. So
`read(decimal(x))` is `'some(x)`. In three ways, by what the number is:

1. **At most 2⁵³ in its digits and 22 in its power of ten**: one multiplication or division of two exact doubles, so rounded once (Clinger 1990). 10ᵏ is a double for k ≤ 22, since 5²² < 2⁵³. On every target.
2. **Else the host's reader** on Go, the browser and the JVM: `strconv.ParseFloat`, `Number`, `Double.parseDouble`. ECMA-262 allows an engine to approximate digits past the twentieth; the test's
   engine does not.
3. **Else, on Windows, the language's own** (`lib/double/exact.oro`): the number in one row of 120 digits of 32 bits, 34 of them below the point. A division by 10⁹ drops what is below 2⁻¹⁰⁸⁸, and this is
   exact because ⌊⌊x/a⌋/b⌋ = ⌊x/(ab)⌋ and whether anything was dropped is kept. A halfway number has at most 767 digits, so the digits past the 800th only say that something follows.

## What failed first

- The first of (3) was written with whole numbers of any size (N's division). Right, and 26,504 lines of LLVM for one read; JSON's test program with doubles was 58,506 lines and 61 s of compiling from a warm
  store, 94 s from an empty one. One row of a fixed length: 4,447 lines and 10,876; 15 s and 28 s. (Beside other work, one run each.)
- `w[i / 32] >> i % 32` is `(w[i / 32] >> i) % 32`, as in Go: `>>` and `%` are of one precedence. Every number above 1 read as 0 on three targets alike, which is how it was seen to be the program's.
- The exponent was first cut at 10,000, so that `0.(20,000 zeros)1e20001` would have been 0; it is cut at 10¹⁵ now.

## The witness

`TestADecimalIsReadToItsDouble` (`cmd/build/readdouble_test.go`), judged by Go's `strconv` on the four targets: doubles of random bits, random decimals, numbers exactly halfway between two doubles
and those a digit more, the least half with its 1,075 places, a digit past the 800th, exponents of 21 digits, and texts that are none. Four faults planted, each seen: up at every half, what a division dropped
forgotten, the digits past the 800th forgotten, and a power past 22 taken for a double's (which is refused).

## Paid and bought

| | |
|---|---|
| bought | a double read, on four targets; `F64` in `next/json` both ways |
| compiler | nothing |
| library | `double/exact.oro` 72 lines, `read` and `read_in` in `double.oro`, `nearest` in each of the four `double/` files |
| emitted text of what stood before | JSON's arms are asked by a program's set, so a program without `F64` is not changed by them |
| refusals changed | `json.read` of a set with `F64` in it is accepted |
| tests | one of 135 s beside other work, and doubles in `TestAnArmOfNumbersWithAPoint` |
| run time | **owed**, on a quiet machine: (3) against Go's `ParseFloat` on numbers of 17 digits. It holds a row of 480 bytes whatever the number, so it will be slower; Eisel and Lemire's method on the double word, with (3) behind it, is the known answer |

# 5. Integers

The programs so far computed with small numbers written in the program. This chapter is about
the whole numbers themselves, and its question sounds too simple to ask: **what is `n + 1`?**

In mathematics it is the next integer, always. In almost every programming language it is the
next integer *unless `n` is the largest number the machine's register holds*, in which case it is
something else: a large negative number in C, Java and Go, a number that is quietly wrong in
JavaScript. Programs have been lost to that "unless" for sixty years. This language's answer is
one sentence, and this chapter and the next are its consequences:

> **An integer is an integer. An operation computes the integer it means, and a value that must
> be held in a set it is not proven to be in does not compile.**

Along the way: Euclid's division, what a set is, the machine word and why it wraps, and the
second after 03:14:07 on a January morning in 2038.

From here on a function often says which numbers it takes, `n ∈ 0..100`, and is compiled for any
of them. So the examples show two new things beside a program's output: the Go that the compiler
wrote, and a line of notes that says how many operations it proved.

The examples are in [code/integers/](code/integers/), compiled for real targets, mostly Go.
`go run docs/book/check.go docs/book/integers.md` re-runs every block.

## 5.1 Writing one

<!-- file docs/book/code/integers/literals.oro -->
```oro
use io

export fn main() {
    io.print_int(42)
    io.print_int(-7)
    io.print_int(0xFF)
    io.print_int(2^10)
    io.print_int(10^6)
    io.print_int(2 + 3 * 4)
    io.print_int((2 + 3) * 4)
    io.print_int(10 - 3 - 2)
    io.print_int(100 / 10 / 5)
    io.print_int(2 * 3^2)
}
```

<!-- run go docs/book/code/integers/literals.oro -->
```
42
-7
255
1024
1000000
14
20
5
2
18
```

- A literal is decimal, or hexadecimal after `0x`. A minus sign in front makes it negative, and
  so does one in front of a name or a parenthesis: `-n`, `-(a + b)`.
- **`^` is a power**, as in mathematics, and it binds tighter than `*`: `2 * 3^2` is 18. Its
  exponent here is a natural number, and x⁰ is 1, 0⁰ included. With both sides known, `2^10`, `10^6`,
  `2^63-1`, the compiler computes it, as here; otherwise the program does. (In C and its
  descendants `^` is "exclusive or". That operation is `⊕` here, and [chapter 38](bits.md) is
  about it.)
- `*`, `/` and `%` bind tighter than `+` and `-`, and operators of the same strength group from
  the left: `10 - 3 - 2` is `(10 - 3) - 2`, and `100 / 10 / 5` is `(100 / 10) / 5`. That is the
  convention of school arithmetic and of nearly every language.
- All of these were worked out by the compiler. The program that runs prints ten constants.

Two things you might try, and cannot:

<!-- file docs/book/code/integers/no-underscore.oro.txt -->
```oro
export fn million() (Int) { 1_000_000 }
```

<!-- gen go docs/book/code/integers/no-underscore.oro.txt -->
```
oro: docs/book/code/integers/no-underscore.oro.txt: line 1: "_000_000" after a statement; a statement ends at a line break or `;`
```

<!-- file docs/book/code/integers/no-power.oro -->
```oro
export fn power(n ∈ -2..10) (Int) { 2^n }
```

<!-- gen go docs/book/code/integers/no-power.oro -->
```
oro: power, line 1: `^` requires n >= 0, which does not follow here
  known: 0 <= n + 2, n <= 10
  false at: n = -1
  run at n = -1: false there
```

There is no digit separator (the long literals measured were powers): a million
is `1000000` or `10^6`. And where an exponent is known only when the program runs, it may not be
negative: 2⁻¹ is a half, which is no integer. (Where both are known, `2^-1` *is* a half, and
[chapter 7](numbers.md) has numbers that are no integers.) The exponent is owed at the call,
as a divisor's
being nonzero is ([§5.2](#division-and-what-is-left-over)), and `n ∈ -2..10` does not pay it. With `n ∈ 0..10` the same function
compiles, and its result, 1 to 1024, is decided like any other operation's ([§5.4](#the-machine-s-integer)):

<!-- file docs/book/code/integers/power.oro -->
```oro
export fn power(n ∈ 0..10) (1..1024) { 2^n }
```

<!-- gen go docs/book/code/integers/power.oro -->
```
note: power: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
…
        if (v6 == 0) {
            break
        }
…
            v24 = (v8 * v8)
…
```

No target has an integer power, so the compiler writes one: a loop over the exponent's binary
digits that squares the base and multiplies in the squares whose digit is 1, eleven products at
most for an exponent below 1024. A power is the one operation that turns adding into
multiplying, x^(m + n) = x^m · x^n, and that is all the loop uses. Each product in it is a power
of 2 no larger than the answer, so where the answer fits the machine's word, so does every
product, which is why both are plain `*` here.

## 5.2 Division, and what is left over

Addition, subtraction and multiplication of integers give integers. Division does not: 7 divided
by 2 is three and a half. So "integer division" needs a decision about the half, and a second
operation for what was thrown away.

<!-- file docs/book/code/integers/divide.oro -->
```oro
use io

export fn main() {
    io.print_int(7 / 2)
    io.print_int(-7 / 2)
    io.print_int(7 / -2)
    io.print_int(-7 / -2)
    io.print_line("remainders")
    io.print_int(7 % 2)
    io.print_int(-7 % 2)
    io.print_int(7 % -2)
    io.print_int(-7 % -2)
    io.print_line("mod")
    io.print_int(7 mod 2)
    io.print_int(-7 mod 2)
}
```

<!-- run go docs/book/code/integers/divide.oro -->
```
3
-3
-3
3
remainders
1
-1
1
-1
mod
1
1
```

<!-- run browser docs/book/code/integers/divide.oro -->
```
3
-3
-3
3
remainders
1
-1
1
-1
mod
1
1
```

- **`/` rounds toward zero**: the fraction is dropped, so `-7 / 2` is `-3`, not `-4`.
- **`%` is the remainder of that division**, and takes the sign of the left side: `-7 % 2` is
  `-1`.
- **`mod` is the remainder that is never negative**: `-7 mod 2` is `1`. Its right side must be
  positive.

The first two are tied together by the oldest theorem in arithmetic. Euclid, around 300 BC: for
any `a` and any `b` that is not zero, there is one quotient `q` and one remainder `r` with

```
a = q * b + r        and r smaller in size than b
```

Whatever rule `/` follows, `%` must be the `r` that makes this true. Rounding toward zero forces
the remainder to have the sign of `a`. Rounding *down* (the floor) would force it to have the
sign of `b`, and that is what `mod` computes.

Why two? Because both are wanted. A clock wants `mod`: three hours before 1 o'clock is
`(1 - 3) mod 12`, which is 10, where `(1 - 3) % 12` is `-2`, an hour that does not exist.
But every processor's divide instruction rounds toward zero, and so do C, Java, Go and
JavaScript. A language that emits the code you would have written by hand takes the machine's
division as `/` and gives the mathematician's remainder its own name.

<!-- file docs/book/code/integers/euclid.oro -->
```oro
export fn back_again(a ∈ -1000..1000, b ∈ 1..1000) (Int) { (a / b) * b + a % b }

export fn is_even(n ∈ Int) (Bool) { n % 2 == 0 }

export fn last_digit(n ∈ Nat) (0..9) { n % 10 }

export fn clock(hour ∈ -1000..1000) (0..23) { hour mod 24 }

export fn weekday(day ∈ 0..100000) (0..6) { day mod 7 }
```

<!-- gen go docs/book/code/integers/euclid.oro -->
```go
…
func IntegersBackAgain(v0 int, v1 int) int {
    return (((v0 / v1) * v1) + (v0 % v1))
}

func IntegersClock(v0 int) int {
    v2 := (v0 % 24)
    var v5 int
    if (v2 < 0) {
        v5 = (v2 + 24)
    } else {
        v5 = v2
    }
    return v5
}
…
func IntegersWeekday(v0 int) int {
    return (v0 % 7)
}
…
```

`back_again` is Euclid's equation, and always returns `a`. `mod` is not an instruction of any of
the four platforms; the language defines it from `%`: a mod m is a % m, moved up by m where that
came out negative. `clock` is that definition, the remainder and a correction. `weekday`'s left
side is never negative, so its remainder is never negative either and `mod` is `%` alone: the
compiler applies the definition at each use, with what it knows there. The
notation `a ∈ -1000..1000` in those headers has been used since [chapter 1](tour.md) without explanation.
It is next.

## 5.3 A range is a set

<!-- file docs/book/code/integers/sets.oro -->
```oro
set Digit = 0..9

set Byte = 0..2^8-1

export fn percent(n ∈ 0..100) (Int) { n }

export fn any(n ∈ Int) (Int) { n }

export fn one_point(n ∈ 7..7) (Int) { n + n }

export fn complement(d ∈ Digit) (Digit) { 9 - d }

export fn high_bit(b ∈ Byte) (0..1) { b / 128 }
```

<!-- gen go docs/book/code/integers/sets.oro -->
```go
…
func IntegersAny(v0 *big.Int) *big.Int {
    return v0
}

func IntegersComplement(v0 int) int {
    return (9 - v0)
}

func IntegersHighBit(v0 int) int {
    return (v0 >> 7)
}
…
```

`n ∈ 0..100` is read *n is a member of the set of integers from 0 to 100*, both ends included.
The symbol `∈` is the one mathematics uses, and the thing on its right is a **set**:

| written | the set |
|---|---|
| `0..100` | the integers from 0 to 100, ends included |
| `7..7` | the one integer 7 |
| `-2^63..2^63-1` | ends may be any constant expression |
| `Int` | every integer, ℤ |
| `Nat` | the integers from 0 up, ℕ |
| `5..` | from 5 up, with no upper end |
| `..5` | up to 5, with no lower end |
| `Digit`, after `set Digit = 0..9` | a name for a set |

A header says which set each parameter comes from and which set the result is in. Those are not
annotations for a reader. They are **claims**, and the compiler proves each one or refuses the
program. `complement` claims that `9 - d` is a digit when `d` is, and that was checked: 9 − 0 is
9 and 9 − 9 is 0. `high_bit` claims that a byte divided by 128 is 0 or 1. (And the compiler,
knowing `b` is not negative, wrote the division as a shift, which is what you would have done.)

What a set is *not* is a size in memory. In C, `short`, `int` and `long` say how many bytes a
value occupies, and the range follows from that. Here the source says what the values are, and
the compiler chooses how to hold them. Four of the five functions above take a Go `int`; `any`
takes every integer, and Go's type for every integer is `*big.Int` ([§5.4](#the-machine-s-integer)).

**A range is a set, and a set exists only while compiling.** You may ask a range for its ends,
`inf(lo..hi)` and `sup(lo..hi)`, the least and the greatest member, by its name or written
out, and pass it to a function. All of that is worked out by the compiler and none of it is left in the
program:

<!-- file docs/book/code/integers/range-value.oro -->
```oro
set TwoDigit = 10..99

export fn two_digit_numbers() (Int) { sup(TwoDigit) - inf(TwoDigit) + 1 }
```

<!-- gen go docs/book/code/integers/range-value.oro -->
```go
func IntegersTwoDigitNumbers() int {
    return 90
}
```

What a set cannot do is depend on the run. There is nothing a machine could hold for "the set
3..n" when `n` arrives only at run time, so it is refused where it is written, and so is asking
for the greatest member of a set that has none:

<!-- file docs/book/code/integers/no-range-run.oro -->
```oro
export fn top(n ∈ 0..9) (Int) { sup(3..n) }
```

<!-- gen go docs/book/code/integers/no-range-run.oro -->
```
oro: top, line 1: 3..n is a range, a set of integers, a static value: its ends are known at compile time, and n is known only at run time, so the set would depend on the run (Law S, spec/typevalues.md §1, ADR 0213)
```

<!-- file docs/book/code/integers/no-range-empty.oro -->
```oro
export fn top() (Int) { sup(3..1) }
```

<!-- gen go docs/book/code/integers/no-range-empty.oro -->
```
oro: top, line 1: sup(3..1) is of a range, which has a greatest element only where it is not empty, and 3..1 is empty
```

**A range written with its ends reversed is refused.** `9..0` is the empty set, of which no call
could supply a member, and the reversed order is read as a slip. The
empty set itself is a set, ∅, and a function that never returns has it as its result:

<!-- file docs/book/code/integers/no-empty.oro.txt -->
```oro
export fn nobody(n ∈ 9..0) (Int) { n }
```

<!-- gen go docs/book/code/integers/no-empty.oro.txt -->
```
oro: docs/book/code/integers/no-empty.oro.txt: nobody: the set 9..0 is empty: no integer is at least 9 and at most 0, so no value inhabits it. Write the smaller end first
```

**An end may be a constant the program named**, and a constant may carry a claim of its own,
written like a parameter's:

<!-- file docs/book/code/integers/limit.oro -->
```oro
cap = 100

half ∈ 0..cap = cap / 2

export fn below_cap(n ∈ 0..cap) (0..cap) { cap - n }

export fn near_half(n ∈ 0..cap) (Bool) { half - 5 <= n && n <= half + 5 }
```

<!-- gen go docs/book/code/integers/limit.oro -->
```go
func IntegersBelowCap(v0 int) int {
    return (100 - v0)
}

func IntegersNearHalf(v0 int) bool {
    return ((45 <= v0) && (v0 <= 55))
}
```

`cap` is written once and the three ranges follow it. `half ∈ 0..cap = cap / 2` says what
`half` is and which set it must be in, and the Go shows it was computed: 45 and 55 are 50 ∓ 5. Change the
definition to `cap * 2` and the program is refused at the constant, under its name, whether or
not anything reads it:

<!-- gen go docs/book/code/integers/no-limit.oro -->
```
oro: line 3: the claim half ∈ 0..100 is false: its value is 200
```

## 5.4 The machine's integer

Here is the function everything in this chapter turns on:

<!-- file docs/book/code/integers/square.oro -->
```oro
use io

export fn square(n ∈ Int) (Int) { n * n }

export fn main() {
    io.print_int(square(3000000000))
    io.print_int(square(4000000000))
}
```

<!-- run go docs/book/code/integers/square.oro -->
```
9000000000000000000
16000000000000000000
```

In Go, Java or C the second line is −2446744073709551616. To see why, look at what the machine
has.

A processor computes with **words**: registers of a fixed number of bits, 64 on the machines
this language targets. A word has 2⁶⁴ possible states, so it can stand for 2⁶⁴ different
integers and no more. Read as a signed number, those are −2⁶³ to 2⁶³ − 1: from about minus nine
billion billion to plus nine billion billion.

Inside that interval the machine's `+`, `-` and `*` give the true integer. At its edge they
cannot, since the true answer has no state to be stored in. What the hardware does instead is
keep the low 64 bits of the answer and drop the rest, which makes the numbers go round in a
circle, like a car's odometer rolling over from 999999 to 000000:

| in mathematics | in a 64-bit word |
|---|---|
| (2⁶³ − 1) + 1 = 2⁶³ | −2⁶³ |
| 3 000 000 000 × 3 000 000 000 = 9 × 10¹⁸ | 9 × 10¹⁸ (it fits) |
| 4 000 000 000 × 4 000 000 000 = 1.6 × 10¹⁹ | −2 446 744 073 709 551 616 |

This is called **overflow**, and the trouble with it is that nothing happens. No error, no
signal: the program continues with a wrong number. In 1996 the first Ariane 5 rocket was lost
forty seconds after launch because a number too large for the 16 bits it was being stored in
went unnoticed in a piece of code that had worked for years on a slower rocket.

The odometer has rolled over in more ordinary places. *Pac-Man* (1980) keeps its level number in
one byte, and a player who clears level 255 reaches a level whose number, plus one, is zero in
eight bits; the routine that draws one fruit per level then draws 256 of them, across the maze
and the memory beside it, and the right half of the screen becomes letters and scraps. Nobody can
finish it, and players call it the kill screen. In 2015 the American aviation regulator ordered
every Boeing 787 to be switched off and on again at regular intervals: its generator
control units count time in hundredths of a second in a signed 32-bit word, and 2³¹ hundredths
of a second is 248 days, 13 hours and some minutes of continuous power, after which all four
units would shut down together, in flight or not. And Unix time, the count of seconds since 1970 that most of the
world's computers keep, passes 2³¹ − 1 at 03:14:07 on 19 January 2038. The end of this section writes that one down.

`square` takes any integer, and `n * n` means the integer n². The compiler cannot prove that it
fits a word, since it does not, so it does not use one:

<!-- gen go docs/book/code/integers/square.oro -->
```go
note: square: 1 operation(s) in arbitrary precision
…
func IntegersSquare(v0 *big.Int) *big.Int {
    return (new(big.Int).Mul(v0, v0))
}
```

`*big.Int` is Go's integer of any size, from its library `math/big`. The compiler said what it
did, *1 operation in arbitrary precision*, because it costs: a big integer is an allocation and a
loop over its digits, where a word is one instruction. [§36.3](word.md#above-the-word) is about integers above the word.

**When you want the machine's word, say so, as a set.** A word is `-2^63..2^63-1`:

<!-- file docs/book/code/integers/no-square.oro -->
```oro
export fn square64(n ∈ Int) (-2^63..2^63-1) { n * n }
```

<!-- gen go docs/book/code/integers/no-square.oro -->
```
oro: square64, line 1: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807; its result is [0, +inf]
```

The header claims the square is in the word, for every integer `n`, and that is false. The
interval it printed for the product, `[0, +inf]`, is all the compiler knows about it: a square is
never negative, so the claim's lower end holds, and it has no largest value, so its upper end does
not. Overflow is not an outcome here: a value that must be held in a set it is not proven to be in is refused
before the program runs. Narrow the parameter and the claim is true:

<!-- file docs/book/code/integers/word.oro -->
```oro
export fn square64(n ∈ -3037000499..3037000499) (-2^63..2^63-1) { n * n }
```

<!-- gen go docs/book/code/integers/word.oro -->
```go
note: square64: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersSquare64(v0 int) int {
    return (v0 * v0)
}
```

3037000499² is just under 2⁶³, so the product is *bounded*, proven inside the word, and it is
one machine multiplication with nothing checked.

**The word is the target's.** Go, the JVM and Windows have the 64-bit word. JavaScript has no
integers at all: its numbers are floating-point, exact only from −(2⁵³ − 1) to 2⁵³ − 1, and that
is its word ([§36.4](word.md#which-word-and-so-which-targets)).

### The year 2038, written down

Here is the clock's step, with the 32-bit claim its designers made in 1970:

<!-- file docs/book/code/integers/no-2038.oro -->
```oro
export fn next_second(t ∈ 0..2^31-1) (0..2^31-1) { t + 1 }
```

<!-- gen go docs/book/code/integers/no-2038.oro -->
```
oro: next-second, line 1: the body does not establish 0 <= result && result <= 2147483647; its result is [1, 2147483648]
…
```

The compiler answers with the one value the claim forgot, 2147483648, the second after
03:14:07 on that January morning. It did not need to know anything about clocks. A header that says
*every second has a next second, and both fit in 31 bits* is false for exactly one second, and
that is enough. Say what is true and it compiles, and counts on:

<!-- file docs/book/code/integers/2038.oro -->
```oro
use io

fn next_second(t ∈ 0..2^31-1) (0..2^31) { t + 1 }

export fn main() {
    io.print_int(next_second(2147483646))
    io.print_int(next_second(2147483647))
}
```

<!-- run go docs/book/code/integers/2038.oro -->
```
2147483647
2147483648
```

In C the second line prints −2147483648, which a calendar reads as a Friday in December 1901.

## What to remember

- **An integer is an integer.** `Int` is ℤ, everywhere, an `export` included. An operation
  computes the integer it means; a value that must be held in a set it is not proven in is
  refused.
- **Literals** are decimal or `0x` hexadecimal; `^` is a power, its exponent a natural number where the program runs it.
  `* / %` bind tighter than `+ -`, and equal strengths group from the left.
- **`/` rounds toward zero, `%` has the sign of its left side, and `(a / b) * b + a % b` is
  `a`.** `mod` is the remainder that is never negative.
- **A range `lo..hi` is a set**, ends included. `Int` is all integers, `Nat` those from 0,
  `lo..` and `..hi` are open at one end, and `set Name = …` names one. A set says what the
  values are, never how they are stored.
- **The machine's word** holds −2⁶³ to 2⁶³ − 1, or 0 to 2⁶⁴ − 1 read unsigned; JavaScript's
  holds ±(2⁵³ − 1). Outside it the machine's arithmetic is not arithmetic.
- **A claim that is false is refused**, with the value it forgot. A claim that is true costs
  nothing when the program runs.

## Exercises

1. A clock counts the minutes since midnight, 0 to 1439. Write `hour` and `minute`, each with
   the set of its result, and print them for minute 754.
2. The faces of a die are 1 to 6, and opposite faces add up to 7. Name the set, write `opposite`
   from a face to a face, and print the face opposite 2.

### Answers

<!-- file docs/book/code/integers/ex-clock.oro -->
```oro
use io

fn hour(m ∈ 0..1439) (0..23) { m / 60 }
fn minute(m ∈ 0..1439) (0..59) { m % 60 }

export fn main() {
    io.print_int(hour(754))
    io.print_int(minute(754))
}
```

<!-- run go docs/book/code/integers/ex-clock.oro -->
```
12
34
```

1439 / 60 is 23, so the hour's claim holds at its largest, and a remainder by 60 is below 60.

<!-- file docs/book/code/integers/ex-die.oro -->
```oro
use io

set Die = 1..6

fn opposite(d ∈ Die) (Die) { 7 - d }

export fn main() {
    io.print_int(opposite(2))
}
```

<!-- run go docs/book/code/integers/ex-die.oro -->
```
5
```

7 − 1 is 6 and 7 − 6 is 1, so the result is a face for every face.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#integers). What other languages do about it is in [Coming from another language](languages.md#integers).

Next: [chapter 6](refusals.md), Proven, or refused: how the compiler knows what it knows, what it asks
of a program, and how to read what it says.

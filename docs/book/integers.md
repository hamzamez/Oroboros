# 7. Integers

Part I was about how a program is run before its inputs exist: [functions](fn.md), [names](def.md),
[modules](modules.md), [choices](choice.md), [effects](effects.md). Numbers stood in the
examples the whole time, and nothing was said about them. Part II is about what a program
computes with, and it starts with the oldest thing there is to compute with.

The question of this chapter sounds too simple to ask: **what is `n + 1`?**

In mathematics it is the next integer, always. In almost every programming language it is the
next integer *unless `n` is the largest number the machine's register holds*, in which case it is
something else: a large negative number in C, Java and Go, a number that is quietly wrong in
JavaScript. Programs have been lost to that "unless" for sixty years. This language's answer is
one sentence, and the chapter is its consequences:

> **An integer is an integer. An operation computes the integer it means, and a value that must
> be held in a set it is not proven to be in does not compile.**

Along the way: Euclid's division, the machine word and why it wraps, intervals (the oldest
program analysis there is), preconditions (Hoare, 1969), and the most famous one-line bug in
computing, which this language cannot express.

The examples are in [code/integers/](code/integers/), compiled for real targets, mostly Go.
`go run docs/book/check.go docs/book/integers.md` re-runs every block. Checked 2026-12-23.

---

## 7.1 Writing one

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
  exponent is a natural number, and x⁰ is 1, 0⁰ included. With both sides known, `2^10`, `10^6`,
  `2^63-1`, the compiler computes it, as here; otherwise the program does. (In C and its
  descendants `^` is "exclusive or". That operation is `⊕` here, and [chapter 8](bits.md) is
  about it.)
- `*`, `/` and `%` bind tighter than `+` and `-`, and operators of the same strength group from
  the left: `10 - 3 - 2` is `(10 - 3) - 2`, and `100 / 10 / 5` is `(100 / 10) / 5`. That is the
  convention of school arithmetic and of nearly every language.
- All of these were computed by the compiler ([§2.3](fn.md#what-is-computed-and-what-waits)). The program that runs prints ten constants.

Two things you might try, and cannot:

<!-- file docs/book/code/integers/no-underscore.oro.txt -->
```oro
export fn million() (Int) { 1_000_000 }
```

<!-- oro tutorial docs/book/code/integers/no-underscore.oro.txt -->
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
is `1000000` or `10^6`. And a power's exponent cannot be
negative: 2⁻¹ is a half, which is no integer. The exponent is owed at the call,
as a divisor's
being nonzero is ([§7.2](#division-and-what-is-left-over)), and `n ∈ -2..10` does not pay it. With `n ∈ 0..10` the same function
compiles, and its result, 1 to 1024, is decided like any other operation's ([§7.4](#the-machine-s-integer)):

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

## 7.2 Division, and what is left over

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

### A comparison is not chained

<!-- file docs/book/code/integers/no-chain.oro -->
```oro
export fn between(a ∈ 0..9, b ∈ 0..9, c ∈ 0..9) (Bool) { a < b < c }
```

<!-- gen go docs/book/code/integers/no-chain.oro -->
```
oro: between, line 1: in argument 1 of `<`: a < b is Bool, but Int is required here
```

`a < b` is a `Bool` ([§5.1](choice.md#two-values)), and a `Bool` is not less than anything. C accepts this line and
compares `c` with 0 or 1. Mathematics means `a < b` and `b < c`, and that is how to write it:

<!-- file docs/book/code/integers/chain.oro -->
```oro
export fn between(a ∈ 0..9, b ∈ 0..9, c ∈ 0..9) (Bool) { a < b && b < c }
```

## 7.3 A range is a set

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
takes every integer, and Go's type for every integer is `*big.Int` ([§7.4](#the-machine-s-integer)).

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

## 7.4 The machine's integer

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
loop over its digits, where a word is one instruction. [§7.10](#above-the-word) is about integers above the word.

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
is its word ([§7.11](#which-word-and-so-which-targets)).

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

## 7.5 How the compiler knows: intervals

The proof that an operation stays inside the word is arithmetic on **intervals**, and it is
simple enough to do in your head.

<!-- file docs/book/code/integers/intervals.oro -->
```oro
export fn sum(a ∈ 0..100, b ∈ 1..50) (1..150) { a + b }

export fn difference(a ∈ 0..100, b ∈ 1..50) (-50..99) { a - b }

export fn product(a ∈ -10..10, b ∈ -3..7) (-70..70) { a * b }

export fn quotient(a ∈ 0..100, b ∈ 1..50) (0..100) { a / b }

export fn remainder(a ∈ 0..100, b ∈ 1..50) (0..49) { a % b }
```

<!-- gen go docs/book/code/integers/intervals.oro -->
```go
note: sum: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: difference: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: product: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: quotient: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersProduct(v0 int, v1 int) int {
    return (v0 * v1)
}
…
```

If `a` is somewhere in 0..100 and `b` somewhere in 1..50, then:

| operation | smallest | largest | so it is in |
|---|---|---|---|
| `a + b` | 0 + 1 | 100 + 50 | 1..150 |
| `a - b` | 0 − 50 | 100 − 1 | −50..99 |
| `a * b`, with −10..10 and −3..7 | −10 × 7 | 10 × 7 | −70..70 |
| `a / b` | 0 / 50 | 100 / 1 | 0..100 |
| `a % b` | 0 | 50 − 1 | 0..49 |

Add the ends, subtract the opposite ends, try all four corners of a product. Each result set in
the source is exactly the interval in the table, and each was accepted: *1 of 1 integer
operations bounded* is the compiler reporting that it did the same sum. Claim one less and it is
refused, with the interval it found:

<!-- file docs/book/code/integers/no-tight.oro -->
```oro
export fn too_tight(a ∈ 0..100, b ∈ 1..50) (1..149) { a + b }
```

<!-- gen go docs/book/code/integers/no-tight.oro -->
```
oro: too-tight, line 1: the body does not establish 1 <= result && result <= 149; its result is [1, 150]
…
```

And the emitted code is one machine operation each. The proof was done once, by the compiler,
and left nothing behind.

Interval arithmetic is from Ramon Moore's work on numerical error (1966). Using it to prove
facts about a program without running it is the founding example of **abstract interpretation**
(Patrick and Radhia Cousot, 1977): run the program not on numbers but on *descriptions* of
numbers, here "somewhere between lo and hi", and whatever holds of the description holds of
every run. The compiler has finer tools than intervals, and [chapter 18](claims.md) is about
them. Most of the time intervals are enough.

## 7.6 A condition is a fact

An interval starts from what a header says. It is narrowed by every condition on the way to an
operation.

<!-- file docs/book/code/integers/facts.oro -->
```oro
export fn distance(n ∈ 0..100) (0..50) { if n > 50 { n - 50 } else { 50 - n } }

export fn magnitude(n ∈ -9..9) (0..9) { if n < 0 { -n } else { n } }

export fn both_sides(n ∈ -2^63..2^63-1) (Int) { if n >= 0 && n < 1000 { n * n } else { 0 } }

export fn the_other_way(n ∈ -2^63..2^63-1) (Int) { if n < 0 || n >= 1000 { 0 } else { n * n } }

export fn through_a_name(n ∈ -2^63..2^63-1) (Int) { small = n >= 0 && n < 1000; if small { n * n } else { 0 } }
```

<!-- gen go docs/book/code/integers/facts.oro -->
```go
note: both-sides: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: the-other-way: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: through-a-name: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersBothSides(v0 int) int {
    if ((v0 >= 0) && (v0 < 1000)) {
        return (v0 * v0)
    }
    return 0
}
…
```

- `distance`: in the first branch `n > 50` is known, so `n` is in 51..100 and `n - 50` in 1..50.
  In the other, `n` is in 0..50 and `50 - n` in 0..50. The claim `(0..50)` holds on both.
- `magnitude`: the absolute value. Where `n < 0`, `-n` is in 1..9.
- `both_sides`: this is `square` from [§7.4](#the-machine-s-integer), in the word. `n` is any word, and inside the branch
  it is in 0..999, so the product is under a million and one machine multiplication. A test you
  would have written anyway is the proof.
- `the_other_way`: the `else` of a condition knows its negation. Not (`n < 0` or `n >= 1000`) is
  `n >= 0` and `n < 1000`, by De Morgan's law ([§5.5](choice.md#and-or-not)).
- `through_a_name`: the condition may be computed first and tested later. The fact follows the
  value.

A condition on a range can say so. `n ∈ 0..999` in a computation is not the set 0..999, which has
no representation. It is a question with a yes or no answer, the set's **characteristic function**,
true on its members and false elsewhere:

<!-- file docs/book/code/integers/membership.oro -->
```oro
export fn in_range(n ∈ -2^63..2^63-1) (Int) { if n ∈ 0..999 { n * n } else { 0 } }

export fn outside(n ∈ -2^63..2^63-1) (Int) { if n ∉ 0..999 { 0 } else { n * n } }

export fn teen_or_digit(n ∈ 0..100) (Bool) { n ∈ 0..9 ∪ 13..19 }
```

<!-- gen go docs/book/code/integers/membership.oro -->
```go
…
func IntegersInRange(v0 int) int {
    if ((0 <= v0) && (v0 <= 999)) {
        return (v0 * v0)
    }
    return 0
}
…
func IntegersTeenOrDigit(v0 int) bool {
    if (v0 <= 9) {
        return true
    }
    return ((13 <= v0) && (v0 <= 19))
}
```

`in_range` is `both_sides` again, and compiles to the same comparisons: `x ∈ lo..hi` is
`lo <= x && x <= hi`, a union is `||` of its parts, an intersection `&&`, a difference `&&` with a
`!`, and `∉` is the `!` of `∈`. (`teen_or_digit` has one comparison fewer than it says: its `n` is
never below 0, so `0 <= n` is already known.) `outside` is the same function written from the other side. The
expression on the left is computed once, however many comparisons read it. The same test works
in a claim, `where x ∈ 0..9`, where the compiler reads it as the two comparisons it is.

The same operators build a set in a header, and that lets a set have a hole. A divisor may be anything but zero
([§7.2](#division-and-what-is-left-over)), and "−9 to 9, without 0" is a set you can write:

<!-- file docs/book/code/integers/nonzero.oro -->
```oro
export fn inv(n ∈ 0..1000, d ∈ -9..9 ∖ 0..0) (Int) { n / d }
```

<!-- gen go docs/book/code/integers/nonzero.oro -->
```go
…
func IntegersInv(v0 int, v1 int) int {
    return (v0 / v1)
}
```

`∖` is set difference: the first set minus the second. The division is proven, with no test left in the code, because
zero is not in the divisor's set. The set is a claim like any other, so a caller owes it:

<!-- file docs/book/code/integers/no-nonzero.oro -->
```oro
fn inv(n ∈ 0..1000, d ∈ -9..9 ∖ 0..0) (Int) { n / d }
export fn main(k ∈ -9..9) (Int) { inv(100, k) }
```

<!-- gen go docs/book/code/integers/no-nonzero.oro -->
```
oro: main, line 2: inv requires -9 <= d && d <= -1 || 1 <= d && d <= 9, which does not follow here
  known: 0 <= k + 9, k <= 9
  false at: k = 0
  run at k = 0: false there
```

The message spells the set out as its two pieces, and `k` may be 0. A guard `if k != 0` around the call pays it.

A test does more than prove. It also says how the number may be held. `n` here is any integer, so it
arrives as one of any size, and inside the test it is an ordinary one:

<!-- file docs/book/code/integers/cube.oro -->
```oro
export fn cube(n ∈ Int) (Int) {
    if n >= 0 && n <= 1000 { n * n * n } else { 0 }
}
```

<!-- gen go docs/book/code/integers/cube.oro -->
```go
…
func IntegersCube(v0 *big.Int) int {
    v2 := (big.NewInt(int64(0)))
    if ((v0.Cmp(v2) >= 0) && (v0.Cmp((big.NewInt(int64(1000)))) <= 0)) {
        v10 := (int(v0.Int64()))
        return ((v10 * v10) * v10)
    }
    return 0
}
```

Past the test `v10` is the same number in a machine word, and the two products are machine
multiplications. Nothing was cast, in the source: the test said it fits, and the compiler used that.

A fact also survives a function, since the compiler runs a function where it is called ([§2.2](fn.md#applying-it)):

<!-- file docs/book/code/integers/clamp.oro -->
```oro
fn clamp(n, lo, hi) { case { n < lo -> lo; n > hi -> hi; else -> n } }

export fn squared(n ∈ -2^63..2^63-1) (0..10^6) { c = clamp(n, 0, 1000); c * c }
```

<!-- gen go docs/book/code/integers/clamp.oro -->
```go
note: squared: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
```

`clamp` has no header and says nothing about its result. The compiler looked at its three arms
after unfolding it: the result is `0`, or `1000`, or an `n` that is neither below 0 nor above
1000. So `c` is in 0..1000 and its square is at most a million, which is what `squared` claims.

## 7.7 Dividing by zero

Overflow is one way an integer operation can fail to mean anything. Division has another.

<!-- file docs/book/code/integers/no-zero.oro -->
```oro
export fn share(total ∈ 0..100, people ∈ 0..100) (Int) { total / people }
```

<!-- gen go docs/book/code/integers/no-zero.oro -->
```
oro: share, line 1: `/` requires people != 0, which does not follow here
  known: 0 <= people, people <= 100
  false at: people = 0
  run at total = 0, people = 0: false there
```

On 21 September 1997 the cruiser USS *Yorktown*, a test ship for the Navy's new computerised
engine controls, was on manoeuvres off Virginia when a crew member typed a zero into a field of
its database. A program divided by that field. The error was not caught where it happened; it
took down the application, then the machines on the ship's network one after another, and with
them the control of the engines. The ship lay dead in the water for two hours and forty-five
minutes. The line that did it looked like the one above.

There is no integer that is `total / 0`. The hosts disagree about what to do instead: Go and
Java stop the program, and JavaScript produces `Infinity`, which is not an integer, and carries
on. So the language does not pick a behaviour. It states a **precondition**: `/` requires its
right side not to be zero, and a program that cannot show it is refused. The
message says what
was required, and under *known* everything the compiler had to work with: `people` is at least 0
and at most 100. Zero is not excluded, and the last two lines say that it was tried.

Even a literal zero gets the same treatment, for the same reason, and there the requirement is not
merely unproven but false:

<!-- file docs/book/code/integers/no-zero-literal.oro -->
```oro
export fn one_over_nothing() (Int) { 1 / 0 }
```

<!-- gen go docs/book/code/integers/no-zero-literal.oro -->
```
oro: one-over-nothing, line 1: `/`'s `where` is false at a call: `/` requires 0 != 0, which does not hold
```

Three ways to supply the fact:

<!-- file docs/book/code/integers/zero.oro -->
```oro
export fn guarded(total ∈ 0..100, people ∈ 0..100) (Int) {
    if people != 0 { total / people } else { 0 }
}

export fn by_its_set(total ∈ 0..100, people ∈ 1..100) (Int) { total / people }

export fn by_a_where(total ∈ 0..100, people ∈ 0..100) (Int) where people > 0 { total / people }
```

<!-- gen go docs/book/code/integers/zero.oro -->
```go
…
func IntegersByAWhere(v0 int, v1 int) int {
    return (v0 / v1)
}

func IntegersByItsSet(v0 int, v1 int) int {
    return (v0 / v1)
}

func IntegersGuarded(v0 int, v1 int) int {
    if (v1 == 0) {
        return 0
    }
    return (v0 / v1)
}
```

- `guarded` tests, and decides what the answer is when there is nobody to share with. The test
  is in the emitted code because it is in the source.
- `by_its_set` says zero people is not a case: `people ∈ 1..100`.
- `by_a_where` says the same with a `where`, the place in a header for a condition ([§7.12](#a-header-carries-claims)).

The second and third emit a bare division. They have moved the obligation to whoever calls
them, and for a function inside the program the compiler will check each call. An `export` is
called by the host, from outside, so there its header is a promise the caller makes.

> **A precondition is what must be true before an operation for it to mean anything.** The word
> and the idea are Tony Hoare's (1969). Most languages check preconditions when the program
> runs, if at all. Here they are checked when it is compiled, and one that does not follow is an
> error with a list of what was known.

## 7.8 Three ways to clear a refusal

Back to `square64`, refused because its claim of the word is false. There are three things you
can say, and each is visible in the source or on the command line.

**Narrow the set**, so the operation provably fits, as `word.oro` did and as [§7.6](#a-condition-is-a-fact)'s tests do.
**Or claim a wider set**, a range above the word or `Int` itself, which is exact arithmetic
however large the result:

<!-- file docs/book/code/integers/above.oro -->
```oro
export fn small(n ∈ -1000..1000) (Int) { n * n }

export fn wide(n ∈ 0..2^40) (0..2^80) { n * n }
```

<!-- gen go docs/book/code/integers/above.oro -->
```go
note: wide: 1 operation(s) in arbitrary precision
note: small: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersSmall(v0 int) int {
    return (v0 * v0)
}

func IntegersWide(v0 int) *big.Int {
…
```

`small` claims `Int` and is one multiplication on an `int`: a result claimed in ℤ is held as its
value needs, and −1000..1000 squared fits the word. `wide` takes an `int`, since 2⁴⁰ fits one,
and returns Go's `*big.Int`, because its result does not. Write `(Int)` for `wide`'s result and
it is the same function; `(0..2^80)` says more, and the compiler proves it ([§7.10](#above-the-word)).

**Or ask for a test when the program runs.** `-checked` is a flag of the compiler. What the program
states and the compiler cannot prove then becomes a test at that place, and the program stops if the
test fails. The division of [§7.7](#dividing-by-zero), called with fewer and fewer people:

<!-- file docs/book/code/integers/no-share-run.oro -->
```oro
use io

fn share(total ∈ 0..100, people ∈ 0..100) (Int) { total / people }

export fn main() {
    loop people = 4 {
        people < 0 -> ()
        else -> { io.print_int(share(100, people)); again(people - 2) }
    }
}
```

<!-- gen go docs/book/code/integers/no-share-run.oro -->
```
oro: share, line 3: `/` requires people != 0, which does not follow here
  known: people <= 4, 0 <= people
  false at: people = 0
```

<!-- run go docs/book/code/integers/no-share-run.oro -checked -->
```
25
50
panic: `/`'s `where` is false at a call: `/` requires people != 0, which does not hold
…
```

Where a value must be held in a word, as a host's own function asks ([chapter 24](targets.md)), the test is
the host's checked arithmetic. And a claim that the compiler finds to be false, and not merely
unproven, is refused with the flag as without it: there is nothing to wait for.

| you say | you get | it costs |
|---|---|---|
| a narrower set, or a test | the machine's operation, proven | nothing at run time |
| `Int`, or a set above the word | exact arithmetic of any size | an allocation, where the value leaves the word |
| `-checked` | the operation as you wrote it, and a stop where what you stated is false | a test for each thing not proven |

What you cannot get is the fourth thing, the one every host gives by default: the machine's
operation, unproven and unchecked. Wrapping, where it is meant, is written as the
remainder it is, `mod 2^64` ([chapter 8](bits.md)). And a value inside an expression, which no claim, table or
host holds, needs none of the three: the compiler finds a way to compute it exactly ([§7.9](#the-other-half-of-the-word-and-a-famous-bug)).

## 7.9 The other half of the word, and a famous bug

A machine word has a second half that nothing so far has used. The same 64 bits can be read as a signed
number, −2⁶³ to 2⁶³ − 1, or as an unsigned one, 0 to 2⁶⁴ − 1. Go calls the two readings `int`
and `uint64`. You never write either. The compiler picks the reading that holds the value:

<!-- file docs/book/code/integers/unsigned.oro -->
```oro
export fn square(n ∈ 0..2^32-1) (0..2^64-1) { n * n }
```

<!-- gen go docs/book/code/integers/unsigned.oro -->
```go
note: square: 3 operation(s) or conversion(s) in the unsigned word
note: square: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersSquare(v0 int) uint64 {
    return ((uint64(v0) * uint64(v0)))
}
```

The square of a number under 2³² is under 2⁶⁴: too big for the signed reading, fine for the
unsigned one. The result's set says so, and the function returns a `uint64`.

The largest unsigned word has a story older than computing. A king, the legend says, offered the
inventor of chess any reward he named, and the inventor asked for grain: one grain on the first
square of the board, two on the second, four on the third, doubling to the sixty-fourth. The king
laughed at the modesty of it and sent for a sack.

<!-- file docs/book/code/integers/chessboard.oro -->
```oro
use io

export fn main() {
    total = loop square = 1, grains = 1, total = 0 {
        square <= 64 -> again(square + 1, grains * 2, total + grains)
        else -> total
    }
    io.print_int(total)
}
```

<!-- run go docs/book/code/integers/chessboard.oro -->
```
18446744073709551615
```

<!-- run windows docs/book/code/integers/chessboard.oro -->
```
18446744073709551615
```

That is 2⁶⁴ − 1, about two thousand years of the world's present wheat harvest, and it is to the
grain the largest number an unsigned 64-bit word holds: sixty-four squares, sixty-four bits, each
square one bit set. (`loop` is [chapter 13](loop.md)'s; read it here as *start with these three values, and
while the square is on the board, go round with the next three*.) Counting one square further is
the subject of [§7.10](#above-the-word).

Now the bug. To search a sorted list you look at the middle, and the middle of `lo` and `hi` is
their average:

<!-- file docs/book/code/integers/midpoint.oro -->
```oro
export fn mid(lo ∈ 0..2^63-1, hi ∈ 0..2^63-1) (0..2^63-1) { (lo + hi) / 2 }
```

In 2006 Joshua Bloch reported that this line, in the binary search of Java's standard library,
had been wrong for nine years, and that the same line was wrong in nearly every binary search
ever published, including the one in the textbook he had learned it from. `lo + hi` overflows
when the two are large. The average would have fitted; the *sum on the way to it* does not. In
Java the sum wraps negative, the "middle" is negative, and the program fails with an index out
of range, but only on lists of more than a billion elements, which in 1997 nobody had.

Here is what this compiler does with the line, whose sets are words that cannot be negative:

<!-- gen go docs/book/code/integers/midpoint.oro -->
```go
note: mid: 6 operation(s) or conversion(s) in the unsigned word
note: mid: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersMid(v0 int, v1 int) int {
    return int(((((uint64(v0) + uint64(v1))) / uint64(2))))
}
```

The sum of two numbers below 2⁶³ is below 2⁶⁴. It does not fit the signed reading and does fit
the unsigned one, so the compiler adds there, halves there, and reads the result back as signed,
where the claim `(0..2^63-1)` says it belongs. That is one of the two fixes Bloch gave, found
from the sets alone. Let the words be signed, and neither reading holds the sum: it lies in
[−2⁶⁴, 2⁶⁴ − 2]. So the compiler uses a third reading, **the double word**: two words side by side,
a high digit h and a low digit l, the integer h·2⁶⁴ + l, which holds every integer of size below
2¹²⁷.

<!-- file docs/book/code/integers/mid-signed.oro -->
```oro
export fn mid(lo ∈ -2^63..2^63-1, hi ∈ -2^63..2^63-1) (-2^63..2^63-1) { (lo + hi) / 2 }
```

<!-- gen go docs/book/code/integers/mid-signed.oro -->
```go
note: mid: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersMid(v0 int, v1 int) int {
    v2l, v2c := bits.Add64(uint64(v0), uint64(v1), 0)
    v2h := uint64(v0 >> 63) + uint64(v1 >> 63) + v2c
…
    v16l, v16c := bits.Add64(v2l, uint64(((0 - int(((uint64(v4) >> 63)))) & 1)), 0)
…
    v31 := (v22 << 63)
    return int(((((v16l >> 1)) | uint64(v31))))
}
```

Read it as arithmetic on two-digit numbers in base 2⁶⁴, the way you add on paper:

- **The sum.** The low digits are added, `bits.Add64`, and their carry goes into the high digits:
  h = h₁ + h₂ + c. A word enters as its sign spread over the high digit, `v0 >> 63`, which is 0 for
  a natural and all ones for a negative number.
- **The half.** `/` rounds toward zero, and a shift right rounds down, so a negative odd sum is
  first raised by one, (x + [x < 0]) >> 1. [x < 0] is the high digit's top bit, `uint64(v4) >> 63`, and
  the raise is −[x < 0] & 1, with no branch. The result is a word, so only its low digit is
  computed: the low digit's bits shifted down, joined with the high digit's lowest bit.

Each line is one of the language's own operations on the digits: the compiler's theory of the
double word is written in the language. Only a sum, a difference or a product of two words, read
back as its two digits, is Go's (`bits.Add64`, `Sub64`, `Mul64`).

On Windows the double word is LLVM's own 128-bit integer, on the JVM two `long`s; JavaScript has no
64-bit integer at all and holds both parameters as `BigInt`. The bug is not caught by a clever
check for averages. It is the ordinary rule: a value that is read, here by the division, is held in
the first reading that holds it, and here the third does.

**The same rule removes a family of bugs**, each of which, written in C, Java or Go, either wraps
silently or is undefined:

| the program | where it goes wrong elsewhere | the intermediate |
|---|---|---|
| `(lo + hi) / 2` | binary search, the JDK, for nine years (Bloch 2006) | [−2⁶⁴, 2⁶⁴ − 2] |
| `d = a - b`, then the sign of `d` | a comparator returning `a - b`, Java's classic | (−2⁶⁴, 2⁶⁴) |
| `x * 3 / 4` | multiply then divide, wrapping in the middle | (−2⁶⁵, 2⁶⁵) |
| `w * h <= 1000000` | a size check that wraps small and passes (CWE-190) | [0, 2¹²⁶) |
| `a + b > 2^63 - 1` | C's overflow test, undefined behaviour the compiler may delete | [−2⁶⁴, 2⁶⁴ − 2] |

Each intermediate lies in the double word, so each line means what it says and costs a few
instructions. The comparator, as it is written in every Java tutorial that gets it wrong:

<!-- file docs/book/code/integers/compare.oro -->
```oro
export fn compare(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1) (-1..1) {
    d = a - b
    if d < 0 { -1 } else { if d > 0 { 1 } else { 0 } }
}
```

<!-- gen go docs/book/code/integers/compare.oro -->
```go
func IntegersCompare(v0 int, v1 int) int {
    if (v0 < v1) {
        return -1
    }
    if (v0 > v1) {
        return 1
    }
    return 0
}
```

Look for the subtraction. There is none. `d` is read twice, and both times only to ask on which
side of zero it lies; and over the integers, where this language's `-` lives, *a − b < 0* says
exactly *a < b*. So the compiler never computes `d`: it compares `a` with `b`, which no pair of
words can get wrong.

That one line is worth a second look, because it is the bug's whole history turned round. In
Java, `return a - b;` is the comparator beginners write and style guides forbid, because the
subtraction wraps: compare 2,000,000,000 with −2,000,000,000 and the difference comes back
negative, so a sort puts the larger number first. The textbook repair is "never subtract,
compare". Here the subtraction is the mathematician's, the program that subtracts is correct,
and what runs is the repair. Where a difference is needed as a number and not only for its sign,
it is held in two words, as the midpoint's sum was.

**Past the double word, the integer itself.** A product of three words reaches 2¹⁸⁹, past every
reading the machine has:

<!-- file docs/book/code/integers/past-e.oro -->
```oro
export fn volume(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1, c ∈ -2^63..2^63-1) (-6..6) { a * b * c % 7 }
```

<!-- gen go docs/book/code/integers/past-e.oro -->
```go
note: volume: 2 operation(s) past every word and the double word, held exactly: a * b; a * b * c
note: volume: 3 operation(s) in arbitrary precision
…
```

The compiler says so and names them: `a * b` and `a * b * c` are held as integers of any size, here
Go's `*big.Int`, and the remainder by 7 is a word again, which the claim `(-6..6)` says it is. Nothing
in the program asked for this, and nothing needs to. A value that is read is held in the first
reading that holds it, and the last reading, the integer itself, holds every value; it costs far more
than a word does, which is why the note names each operation. A program that must allocate nothing builds with
`-words`, and then such an operation is refused, as it was before this rule existed. `a * b` alone
would fit the double word; it is held exactly because its one use, the product with `c`, is.

**A value nobody reads need not fit.** A bank account holds up to 2⁶², and a day's payments in and out
may each be anything a word can hold. The header says that what is left is a balance again:

<!-- file docs/book/code/integers/balance.oro -->
```oro
export fn after(have ∈ 0..2^62, out ∈ 0..2^63-1, got ∈ 0..2^63-1) (0..2^62)
    where 0 <= have - out + got && have - out + got <= 2^62
{
    have + got - out
}
```

`have + got` may pass the signed word, and no header says otherwise. But nothing *reads* it: it is not
compared, divided, printed or returned. It is only on the way to `have + got - out`, which is
small.

<!-- gen go docs/book/code/integers/balance.oro -->
```go
…
func IntegersAfter(v0 int, v1 int, v2 int) int {
    v15 := (int(((uint64(v0) + uint64(v2)))) - v1)
    return v15
}
```

An addition and a subtraction. If the sum goes past the top of the word it wraps round, the subtraction
wraps it back, and the answer is exact. This is a theorem about clocks: add 9 hours and take away 8 in
either order, and it does not matter whether the hand passed twelve on the way. `+`, `-` and `*` all
respect it ([chapter 8](bits.md) shows why, at *why the machine may wrap early*). Division and comparison do not:
whether a sum is *more than 100* depends on the sum and not on where the hand stands. So what must fit
is a value at the place where it is read, and you may add and subtract in any order you like. A
C programmer is told to rearrange such a sum by hand, because there a signed overflow is undefined even on
the way to a small answer. (JavaScript's numbers do not wrap, they round, so in the browser every
intermediate has to be held exactly.)

**Then the algebra is how a program gets cheaper.** Bloch's other fix measures the distance from
`lo` and adds half of it:

<!-- file docs/book/code/integers/bloch.oro -->
```oro
export fn mid(lo ∈ -2^63..2^63-1, hi ∈ -2^63..2^63-1) (-2^63..2^63-1) where lo <= hi {
    lo + (hi - lo) / 2
}
```

Three values are computed, and each is in a word:

- **d = hi − lo.** The `where` says d ≥ 0. The sets say d ≤ (2⁶³ − 1) − (−2⁶³) = 2⁶⁴ − 1. So
  d ∈ [0, 2⁶⁴ − 1], too big for the signed reading and exactly the unsigned one.
- **q = d / 2.** d is not negative, so q is ⌊d/2⌋: the integer with 2q ≤ d ≤ 2q + 1. From it,
  0 ≤ q ≤ d, and q ≤ (2⁶⁴ − 1)/2 < 2⁶³.
- **lo + q.** Add lo to 0 ≤ q ≤ d: lo ≤ lo + q ≤ lo + d = hi. A number between two words is a
  word.

<!-- gen go docs/book/code/integers/bloch.oro -->
```go
note: mid: 6 operation(s) or conversion(s) in the unsigned word
note: mid: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func IntegersMid(v0 int, v1 int) int {
    return (v0 + int(((((uint64(v1) - uint64(v0))) / uint64(2)))))
}
```

One subtraction and a shift in the unsigned reading, one addition in the signed one. Measured on
Go, the double word's midpoint above and this one take the same time, about 1.7 ns, and a big
integer for the sum would take 39. The algebra does not always win: `w * h <= 1000000` in the
double word is one multiplication, 0.6 ns, and its algebraic form `h == 0 || w <= 1000000 / h` is
a division, 2.3 ns. A rewrite keeps a value inside a word; whether that is cheaper than the double
word is a measurement, and against a big integer it always is.

**How the compiler finds the third step.** [§7.5](#how-the-compiler-knows-intervals)'s intervals give each value a box, and a box
forgets where a value came from. The box of q is [0, 2⁶³ − 1] and the box of lo is
[−2⁶³, 2⁶³ − 1], so the box of lo + q is [−2⁶³, 2⁶⁴ − 2], out of the word, although no execution
reaches past hi. A box is exact when each name occurs once in the expression (R. E. Moore,
1966): then every corner of the box is reached by some choice of the names. Here lo occurs
twice, once in lo + q and once inside q, and the `where` relates lo and hi. Exactly there, the
compiler writes the expression as a formula of **Presburger arithmetic**, integers with `+`,
`−`, constants and `<=`, which Mojżesz Presburger proved decidable in 1929, the division as its
definition 2q + m = d, 0 ≤ m ≤ 1, and asks whether every lo, hi and q satisfying the facts keeps
lo + q in the word. That is the three-line proof above, found by a procedure (the Omega test,
William Pugh, 1991) instead of by you.

**The result's set chooses the reading**, here at the very edge of the word, where `n + 1` can
be 2⁶³. Claimed `Int`, the result is ℤ, and 2⁶³ is past the signed word, so on Go it is a
`*big.Int`:

<!-- file docs/book/code/integers/next-int.oro -->
```oro
export fn next(n ∈ 0..2^63-1) (Int) { n + 1 }
```

<!-- gen go docs/book/code/integers/next-int.oro -->
```go
func IntegersNext(v0 int) *big.Int {
    v2 := (big.NewInt(int64(1)))
    return (new(big.Int).Add((big.NewInt(int64(v0))), v2))
}
```

Claimed `0..2^63`, the result is a natural below 2⁶⁴, which the unsigned reading holds:

<!-- file docs/book/code/integers/next-u.oro -->
```oro
export fn next(n ∈ 0..2^63-1) (0..2^63) { n + 1 }
```

<!-- gen go docs/book/code/integers/next-u.oro -->
```go
func IntegersNext(v0 int) uint64 {
    return ((uint64(v0) + uint64(1)))
}
```

And one integer less in the parameter's set keeps the signed word:

<!-- file docs/book/code/integers/edge.oro -->
```oro
export fn next(n ∈ 0..2^63-2) (Int) { n + 1 }
```

<!-- gen go docs/book/code/integers/edge.oro -->
```go
note: next: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
```

One integer of difference in a set, the largest one, and the representation changes: a
`*big.Int`, a `uint64`, an `int`. The answer never does. That is the "unless" of every other
language, stated where you can see it, with the wrong answer taken out.

### The one place division overflows

<!-- file docs/book/code/integers/corner.oro -->
```oro
export fn positive_divisor(a ∈ -2^63..2^63-1, b ∈ 1..9) (Int) { a / b }

export fn one_less(a ∈ -2^63+1..2^63-1, b ∈ -9..-1) (Int) { a / b }

export fn remainder(a ∈ -2^63..2^63-1, b ∈ -9..-1) (Int) { a % b }
```

<!-- gen go docs/book/code/integers/corner.oro -->
```go
note: positive-divisor: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: one-less: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
```

<!-- file docs/book/code/integers/no-corner.oro -->
```oro
export fn negative_divisor(a ∈ -2^63..2^63-1, b ∈ -9..-1) (-2^63..2^63-1) { a / b }
```

<!-- gen go docs/book/code/integers/no-corner.oro -->
```
oro: negative-divisor, line 1: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807; its result is [-9223372036854775807, 9223372036854775808]
```

A quotient is never larger in size than what was divided, so division looks safe. It has one
exception. The signed word is lopsided: it holds −2⁶³ and not +2⁶³. So −2⁶³ divided by −1, which
is +2⁶³, does not fit. On an Intel processor that division stops the program; in Go and Java it
quietly returns −2⁶³. The compiler found it: the interval printed ends at 9223372036854775808,
one past the word. Exclude either the one dividend or the one divisor and the claim is proven;
claim `Int` and the quotient is 2⁶³, computed exactly. The remainder never leaves the word and
needs nothing.

## 7.10 Above the word

Some integers do not fit in 64 bits, and some programs need them: a factorial, a cryptographic
key, the national debt in cents. A set whose members can exceed the word is the request to
compute with them exactly.

<!-- file docs/book/code/integers/huge.oro -->
```oro
use io

fn square(n ∈ Nat) (Nat) { n * n }

export fn main() {
    io.print_line(decimal(2^64))
    io.print_line(decimal(2^200))
    io.print_line(decimal(square(10^20) + 1))
    io.print_line(decimal(2^200 / 10^50))
    io.print_line(decimal(2^200 % 10^9))
    io.print_line(decimal(2^64 - 2^65))
}
```

<!-- run go docs/book/code/integers/huge.oro -->
```
18446744073709551616
1606938044258990275541962092341162602522202993782792835301376
10000000000000000000000000000000000000001
16069380442
835301376
-18446744073709551616
```

<!-- run browser docs/book/code/integers/huge.oro -->
```
18446744073709551616
1606938044258990275541962092341162602522202993782792835301376
10000000000000000000000000000000000000001
16069380442
835301376
-18446744073709551616
```

<!-- run windows docs/book/code/integers/huge.oro -->
```
18446744073709551616
1606938044258990275541962092341162602522202993782792835301376
10000000000000000000000000000000000000001
16069380442
835301376
-18446744073709551616
```

`decimal` is the language's own function from an integer of any size to its decimal text, and
`io.print_line` prints text. `square` claims `Nat`, the naturals with no upper end, so its
product is computed exactly, whatever its size.

The three targets hold these numbers three different ways, and the source names none of them:

| target | an integer above the word is |
|---|---|
| Go | `*big.Int`, from Go's `math/big` |
| JavaScript | a `BigInt` |
| Java | a `java.math.BigInteger` |
| Windows | a table of 64-bit digits, written in this language, since there is no library to call |

**Exactness is paid for only where it is needed.** The same `square`, used on small numbers, is
the machine's multiplication: a function inside the program is run at each call ([§2.2](fn.md#applying-it)),
and what decides how a value is held is what is *proven* about it there, not what was claimed
for the function in general. The claim `Nat` gave permission to leave the word. It did not
oblige anyone to.

**The open sets are above the word at an entry point.** An `export` taking a `Nat` can be
handed any natural number, so on Go it takes a `*big.Int`:

<!-- file docs/book/code/integers/open.oro -->
```oro
export fn natural(n ∈ Nat) (Nat) { n + 1 }

export fn from_five(n ∈ 5..) (5..) { n }

export fn up_to_five(n ∈ ..5) (..5) { n }
```

<!-- gen go docs/book/code/integers/open.oro -->
```go
note: natural: 1 operation(s) in arbitrary precision
…
func IntegersNatural(v0 *big.Int) *big.Int {
    v2 := (big.NewInt(int64(1)))
    return (new(big.Int).Add(v0, v2))
}
…
```

Here, at last, `n + 1` is the next integer with no "unless". `Int` at an entry point is the
same: [§7.3](#a-range-is-a-set)'s `any` and [§7.4](#the-machine-s-integer)'s `square` take a `*big.Int`, since a host may pass them any integer.

**A claim above the word is decided when the program is compiled**, as one inside it is ([§7.12](#a-header-carries-claims)):
proven, or the program is refused. `wide` of [§7.8](#three-ways-to-clear-a-refusal), in full:

<!-- gen go docs/book/code/integers/above.oro -->
```go
…
func IntegersWide(v0 int) *big.Int {
    return (new(big.Int).Mul((big.NewInt(int64(v0))), (big.NewInt(int64(v0)))))
}
```

n is at most 2⁴⁰, so n · n is at most 2⁸⁰: the claim holds for every n the parameter admits, and
the function is the multiplication alone. The compiler's arithmetic on the bounds is exact at
every size, as its arithmetic on constants is. Claim the same of every natural number, and the
claim is false:

<!-- file docs/book/code/integers/no-wide.oro -->
```oro
use io

fn square(n ∈ Nat) (0..2^80) { n * n }

export fn main() { io.print_line(decimal(square(2^41))) }
```

<!-- gen go docs/book/code/integers/no-wide.oro -->
```
oro: square, line 3: the body does not establish 0 <= result && result <= 1208925819614629174706176; its result is [0, +inf]
```

`square(2^41)` would be 2⁸², past the claim. The claim is about every argument, so the call that
breaks it need not be written for the program to be refused.

**A value above the word comes back down where it is proven to fit.** Squaring gives a number
up to 2⁸⁰, which the double word holds ([§7.9](#the-other-half-of-the-word-and-a-famous-bug)), and dividing by 2⁴⁰ gives one in [0, 2⁴⁰], which
the compiler brings back into the word, losing nothing on a value proven inside it. `square`'s
`Nat` is a claim, and chooses nothing:

<!-- file docs/book/code/integers/down.oro -->
```oro
fn square(n ∈ Nat) (Nat) { n * n }

export fn scaled(n ∈ 0..2^40) (0..2^40) { square(n) / 2^40 }
```

<!-- gen go docs/book/code/integers/down.oro -->
```go
…
    v1h, v1l := bits.Mul64(uint64(v0), uint64(v0))
    v12 := (int(v1h) << 24)
    return int(((((v1l >> 40)) | uint64(v12))))
}
```

### The compiler's own arithmetic obeys the rule

[§2.3](fn.md#what-is-computed-and-what-waits) said the compiler computes what it can. It computes integers, not words, so the question
of this chapter applies to it too:

<!-- file docs/book/code/integers/no-fold.oro -->
```oro
export fn doubled() (-2^63..2^63-1) { 2^62 + 2^62 }
```

<!-- gen go docs/book/code/integers/no-fold.oro -->
```
oro: doubled, line 1: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807
```

2⁶² + 2⁶² is 2⁶³, one past the signed word. A compiler that folded this in 64-bit arithmetic
would write −2⁶³ into the program; one that folded it exactly and then stored it in an `int`
would do the same a step later. This one computes 2⁶³ and notices that it does not fit where the
header says it goes. Claim `(Int)` and the function returns 2⁶³, exactly. **Computing at compile time never changes an answer**.

## 7.11 Which word, and so which targets

The word is the target's, so whether a program is legal depends on the program *and* the target.
That is computed, and there is a tool to ask:

<!-- file docs/book/code/integers/words.oro -->
```oro
export fn small(n ∈ 0..2^26) (Int) { n * n }

export fn third(n ∈ 0..2^60) (Int) { n / 3 }

export fn next(n ∈ Int) (Int) { n + 1 }
```

```bash
oro check -target=all words.oro
```

<!-- portable docs/book/code/integers/words.oro -->
```
…
portable to go, browser, java — not windows
```

`small` is a word everywhere: 2²⁶ squared is 2⁵², inside JavaScript's 2⁵³. `third` takes a
number up to 2⁶⁰, which a JavaScript number cannot hold exactly, so on JavaScript its parameter
is a `BigInt` and on the other three an integer word: the same set, two representations. `next`
takes every integer. Go, the JVM and JavaScript each have a type for that, and Windows does not:
a Windows program's callers are C's, and C has no integer of any size ([chapter 27](c.md),
[§27.10](c.md#your-own-functions-called-from-c), has the
whole of what a Windows export takes and gives).

<!-- gen windows docs/book/code/integers/words.oro -->
```
oro: next, line 5: its parameter n ∈ Int is any integer, and an entry point of target windows takes no integer above its word: its callers are C's, and C has none (K(ℕ*) is this program's own). Bound it, `where n <= …`, or give it a range inside the word
```

> **Portability is a property a program has or lacks, and the compiler tells you which.** Most
> languages promise it for every program and then define an `int` that differs from machine to
> machine. Here nothing is promised, and everything is checked.

The same source on JavaScript, where it fits:

<!-- gen browser docs/book/code/integers/above.oro -->
```javascript
…
export function integersSmall(v0) {
    return (v0 * v0 + 0);
}
…
```

### JavaScript's unsigned word is two halves

JavaScript has no 64-bit integer, so its unsigned word, 0 to 2⁶⁴ − 1, is held as two numbers of
32 bits each, the high and the low half: h·2³² + l. Addition, subtraction, multiplication, the
order and a division by a power of two each work half by half, and cost a few operations on
numbers. A division by 3 does not: no step on the halves gives it. So a value is held in the halves
only where every operation on it is one the halves compute, and otherwise it is a `BigInt`, whole:

<!-- file docs/book/code/integers/pair.oro -->
```oro
export fn high(a ∈ 0..2^32-1) (Int) { (a * a + a) / 2^33 }

export fn last(a ∈ 0..2^32-1) (0..999) { a * a / 3 % 1000 }
```

<!-- gen browser docs/book/code/integers/pair.oro -->
```
note: last: 2 operation(s) of the unsigned word that its pair does not compute, held exactly: a * a; a * a / 3
…
export function integersHigh(v0) {
	const v4 = ((v0 & 65535));
…
export function integersLast(v0) {
	return (Number((((((BigInt(v0)) * (BigInt(v0)))) / (BigInt(3)))) % BigInt(1000)));
}
```

Both squares reach 2⁶⁴ − 2³², past JavaScript's 2⁵³. In `high` the square is multiplied out in
16-bit pieces, which a number holds exactly, and the division by 2³³ takes the high half's bits.
In `last` the division by 3 makes the square a `BigInt`, from the multiplication on, since moving a
value between the two forms costs more than either: a loop dividing by 10 each time ran 3.5×
slower when it converted to `BigInt` and back on every division than when it stayed a `BigInt`. The
note names the operations so held. Neither function is a choice you make; on Go, the JVM and
Windows both are one 64-bit word.

A value of the unsigned word crosses an entry point as the integer a JavaScript caller holds
it in, a `BigInt`, both ways. [§7.9](#the-other-half-of-the-word-and-a-famous-bug)'s `next` takes one and returns one:

<!-- gen browser docs/book/code/integers/next-u.oro -->
```javascript
…
export function integersNext(v0) {
	const v7 = ((Number(v0 & 4294967295n)) + 1);
	return ((BigInt(((((((((Number(v0 >> 32n)) | 0) + ((Math.floor(v7 / 2 ** Math.min(32, 64))) | 0)) | 0)) & 4294967295) >>> 0))) * 4294967296n + BigInt((((v7 & 4294967295) >>> 0)))));
}
```

`v0 >> 32n` and `v0 & 4294967295n` take the `BigInt` apart into its halves once, at the
door; the sum is done on the halves, its carry from the low half into the high one; and the
answer is put back together as a `BigInt` for the caller.

## 7.12 A header carries claims

Every header in this chapter has been making claims. Here is the form in full:

```oro
fn name(x ∈ S, y ∈ T) (R) where φ ensure ψ { body }
```

**A parameter's set is an obligation on every caller**:

<!-- file docs/book/code/integers/no-digit.oro -->
```oro
fn digit(d ∈ 0..9) (Int) { d * 2 }

export fn run(n ∈ 0..100) (Int) { digit(n) }
```

<!-- gen go docs/book/code/integers/no-digit.oro -->
```
oro: run, line 3: digit's parameter d is in 0..9, which is not proven here
  known: 0 <= n, n <= 100
  false at: n = 10
  run at n = 10: false there
```

`digit` is still run where it is called, as every function is. Its claim goes with it: at the
place it was called, `n <= 9` must be provable, and all that is known is `0 <= n <= 100`. This
is [§7.7](#dividing-by-zero)'s division by zero again. `/` is a function with a precondition on its right side;
`digit` is a function with one you wrote. Make it provable, and the claim costs nothing:

<!-- file docs/book/code/integers/claims.oro -->
```oro
fn digit(d ∈ 0..9) (Int) { d * 2 }

export fn run(n ∈ 0..100) (Int) {
    if n < 10 { digit(n) } else { 0 }
}
```

<!-- gen go docs/book/code/integers/claims.oro -->
```go
func IntegersRun(v0 int) int {
    if (v0 < 10) {
        return (v0 * 2)
    }
    return 0
}
```

**`where` relates parameters to each other**, and is an obligation the same way:

<!-- file docs/book/code/integers/no-where.oro -->
```oro
fn span(lo ∈ Int, hi ∈ Int) (Int) where lo <= hi { hi - lo }

export fn run(a ∈ 0..10, b ∈ 0..10) (Int) { span(a, b) }
```

<!-- gen go docs/book/code/integers/no-where.oro -->
```
oro: run, line 3: span requires a <= b, which does not follow here
  known: 0 <= a, a <= 10, 0 <= b, b <= 10
  false at: a = 1, b = 0
  run at a = 1, b = 0: false there
```

**The result has four forms**, and each is a claim checked against the body:

<!-- file docs/book/code/integers/results.oro -->
```oro
export fn inferred(n ∈ 0..9) { n + 1 }

export fn a_set(n ∈ 0..9) (0..10) { n + 1 }

export fn named(n ∈ 0..9) (r ∈ Int) ensure r >= 0 { n * n }

export fn a_group(a ∈ 0..1000, b ∈ 1..1000) (q ∈ Int, m ∈ 0..999) { (a / b, a % b) }
```

<!-- gen go docs/book/code/integers/results.oro -->
```go
func IntegersAGroup(v0 int, v1 int) (int, int) {
    return (v0 / v1), (v0 % v1)
}
```

| written | means |
|---|---|
| nothing | no claim; the result is whatever the body gives |
| `(0..10)` | the result is in this set |
| `(r ∈ Int) ensure r >= 0` | the result, named so that `ensure` can speak of it |
| `(q ∈ Int, m ∈ 0..999)` | a pair of results; on Go, two return values |

A result's claim is about *every* argument the parameters' sets allow, and one that fails for
some is refused, with what the body can actually give:

<!-- file docs/book/code/integers/no-result.oro -->
```oro
export fn result(n ∈ 0..9) (0..5) { n }
```

<!-- gen go docs/book/code/integers/no-result.oro -->
```
oro: result, line 1: the body does not establish 0 <= result && result <= 5; its result is [0, 9]
…
```

`where` is the precondition and `ensure` the **postcondition**: what the function promises in
return. A promise may relate the result to the parameters, and it is decided like any other.
This one is false, because b may be 0:

<!-- file docs/book/code/integers/no-ensure.oro -->
```oro
export fn grows(a ∈ 0..9, b ∈ 0..9) (r ∈ Int) ensure r > a { a + b }
```

<!-- gen go docs/book/code/integers/no-ensure.oro -->
```
oro: grows, line 1: the body does not establish its `ensure`, r > a
```

The true promise is proven, and costs nothing:

<!-- file docs/book/code/integers/grows.oro -->
```oro
export fn grows(a ∈ 0..9, b ∈ 0..9) (r ∈ Int) ensure r >= a { a + b }
```

<!-- gen go docs/book/code/integers/grows.oro -->
```go
func IntegersGrows(v0 int, v1 int) int {
    return (v0 + v1)
}
```

Chapters [18](claims.md) and [19](proofs.md) say how such a promise is decided, and what else one may say: "for every" and
"there is".

**An entry point's parameters need their sets.** A function used only inside the program takes
its arguments' sets from each use. An `export` is called from outside, where nothing is known:

<!-- file docs/book/code/integers/no-untyped.oro -->
```oro
export fn inc(n) { n + 1 }
```

<!-- gen go docs/book/code/integers/no-untyped.oro -->
```
oro: inc, line 1: its parameter n states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)
```

**A function with no header is used at whatever fits its body**, each use on its own:

<!-- file docs/book/code/integers/generic.oro -->
```oro
fn first(a, b) { a }

export fn of_ints(n ∈ 0..9) (Int) { first(n, 0) }

export fn of_strings(s ∈ String) (String) { first(s, "") }
```

<!-- gen go docs/book/code/integers/generic.oro -->
```go
func IntegersOfInts(v0 int) int {
    return v0
}
…
func IntegersOfStrings(v0 string) string {
    return v0
}
```

and what does not fit is refused at the use, in terms of the operation that did not fit:

<!-- file docs/book/code/integers/no-mixed.oro -->
```oro
fn double(n) { n + n }

export fn of_strings(s ∈ String) (String) { double(s) }
```

<!-- gen go docs/book/code/integers/no-mixed.oro -->
```
oro: double, line 1: in argument 1 of `+`: s is String, but Int is required here
```

**A λ carries a header too**, and it means what the same header means on a definition: a λ and a
definition differ only by a name ([chapter 3](def.md)), so the compiler gives the λ one, *the λ at
line 1* in a message, and checks it as one. Its result is a claim about every argument its
parameters accept, not about the one it is applied to. 1 is in `0..9`; `n` is not, for every `n`:

<!-- file docs/book/code/integers/no-lambda-result.oro -->
```oro
export fn run() (Int) { fn(n ∈ Int) (0..9) { n }(1) }
```

<!-- gen go docs/book/code/integers/no-lambda-result.oro -->
```
oro: the λ at line 1: the body does not establish 0 <= result && result <= 9; its result is [-inf, +inf]
…
```

and its parameter's set is an obligation where it is applied:

<!-- file docs/book/code/integers/no-lambda-arg.oro -->
```oro
export fn run() (Int) { fn(d ∈ 0..9) (Int) { d * 2 }(10) }
```

<!-- gen go docs/book/code/integers/no-lambda-arg.oro -->
```
oro: run: the λ at line 1's parameter d is declared in 0..9, and a call passes 10
```

A λ sees the names around it. A name it sees is, for its claim, a parameter it did not write, and
the claim is decided for every value that name may have: a parameter of the definition around it
has its set, so here `k` is in `0..5`, and `n + k` is in `0..14` for every `n` and every `k`:

<!-- file docs/book/code/integers/lambda.oro -->
```oro
export fn run(k ∈ 0..5) (Int) {
    fn(n ∈ 0..9) (0..14) { n + k }(3)
}
```

<!-- gen go docs/book/code/integers/lambda.oro -->
```go
func IntegersRun(v0 int) int {
    return (3 + v0)
}
```

Any other name it sees has no set there (the λ is lifted over the names it sees,
and only the definition's parameters bring their sets), so a claim that holds only by what the
body around it computed is refused, though `j` is `k + 1` and so in `1..6`:

<!-- file docs/book/code/integers/no-lambda-context.oro -->
```oro
export fn run(k ∈ 0..5) (Int) {
    j = k + 1
    fn(n ∈ 0..9) (0..15) { n + j }(3)
}
```

<!-- gen go docs/book/code/integers/no-lambda-context.oro -->
```
oro: the λ at line 3: the body does not establish 0 <= result && result <= 15; its result is [-inf, +inf]
…
```

Say what the claim rests on, as a parameter with its set, and pass the value:

<!-- file docs/book/code/integers/lambda-context.oro -->
```oro
export fn run(k ∈ 0..5) (Int) {
    j = k + 1
    fn(n ∈ 0..9, i ∈ 1..6) (0..15) { n + i }(3, j)
}
```

<!-- gen go docs/book/code/integers/lambda-context.oro -->
```go
func IntegersRun(v0 int) int {
    return (3 + (v0 + 1))
}
```

How harder claims are proven is [chapter 18](claims.md). Most claims live on a function, in its
header. A binding may carry one too, as `half ∈ 0..cap` did in [§7.3](#a-range-is-a-set), and so may a loop and a point in a
body (chapters [18](claims.md) and [19](proofs.md)). An expression carries none: there are no casts to write.

## 7.13 What other languages do

| | `n + 1` at the top of the word | to compute it exactly |
|---|---|---|
| C | undefined: the compiler may assume it never happens | a library |
| Java, Go, C# | wraps to the most negative number | a library: `BigInteger`, `math/big` |
| JavaScript | a nearby number that is not `n + 1` | `BigInt`, a separate type that does not mix with numbers |
| Rust | stops the program in a debug build, wraps in a release build | a library |
| Swift | stops the program | a library |
| Python, Lisp, Haskell's `Integer` | exact, always | nothing: every integer may be big, and every operation checks |
| Ada, SPARK | a range on the type, checked at run time, or proven by a separate tool | a library |
| this language | exact: the next integer | nothing: a word where it is proven to fit, the host's big integer where not |

Three positions, really. *Fast and sometimes wrong* (the first three rows). *Right and always
paying for it*, a test on every operation (Swift, Python). And the one taken here, which Ada
and SPARK came closest to: say what the numbers are, and let a proof decide, operation by
operation, whether the machine's own instruction is the right answer. Where the proof succeeds,
which in the programs written so far is nearly always, the cost is the same as C's and the
answer is Python's. Where it does not, the answer is still Python's, and the compiler says
what it cost.

The price is the one you have seen all chapter. To get the machine's instruction, you have to
say what your numbers are.

---

## What to remember

- **`x ∈ S` in a computation is a test**, the set's characteristic function, on a set of integers:
  a range, a union, intersection or difference of ranges, or a set given by a formula ([chapter 19](proofs.md)).
  `x ∉ S` is its negation.

- **An integer is an integer.** `Int` is ℤ, everywhere, an `export` included. An operation
  computes the integer it means; a value that must be held in a set it is not proven in is
  refused.
- **Literals** are decimal or `0x` hexadecimal; `^` is a power, its exponent a natural number.
  `* / %` bind tighter than `+ -`, and equal strengths group from the left.
- **`/` rounds toward zero, `%` has the sign of its left side, and `(a / b) * b + a % b` is
  `a`.** `mod` is the remainder that is never negative.
- **A range `lo..hi` is a set**, ends included. `Int` is all integers, `Nat` those from 0,
  `lo..` and `..hi` are open at one end, and `set Name = …` names one. A set says what the
  values are, never how they are stored.
- **The machine's word** holds −2⁶³ to 2⁶³ − 1, or 0 to 2⁶⁴ − 1 read unsigned; JavaScript's
  holds ±(2⁵³ − 1). Outside it the machine's arithmetic is not arithmetic.
- **The compiler proves a value inside the word by intervals**: add the ends, subtract
  the opposite ends, try the corners of a product. **A condition narrows an interval** in the
  branch it guards, and its negation narrows the `else`. A number of any size that a test shows to be
  small is a machine word from there on.
- **Division requires a divisor that is not zero**, a precondition. Supply the fact by a test,
  a set, or a `where`.
- **A refusal for size is a false claim or a word that must be held**: a result, a table's element,
  a host's word. Narrow a set or test; claim `Int` or a set above the word, for exact arithmetic;
  or build with `-checked`, and what was not proven is tested when the program runs. A value
  inside an expression is never refused for its size, and one that only `+`, `-` and `*` touch on the
  way to a small answer may wrap and costs nothing.
- **The compiler chooses the representation**: signed word, unsigned word, double word, or the target's big
  integer, by what it proves. Over naturals `(lo + hi) / 2` is computed in the unsigned word; over
  signed words in the **double word**, two digits h·2⁶⁴ + l holding every integer below 2¹²⁷, which
  removes the midpoint's, the comparator's and the overflow test's bugs; past it, the integer itself,
  each such operation named by a note (`-words` refuses it instead). On JavaScript the unsigned word
  is two 32-bit halves where they compute every operation on a value, and a `BigInt` where not. `lo + (hi - lo) / 2` under `where lo <= hi` is proven in the words
  (0 ≤ ⌊(hi − lo)/2⌋ ≤ hi − lo), as fast as the double word and never slower than a big integer.
- **Where a name repeats, or a `where` relates two names**, intervals forget the relation, and
  the compiler decides the expression in Presburger arithmetic instead.
- **Above the word** is the host's big integer, or the language's own digits where the host has
  none. `decimal` gives its text. It comes back down into a word only where it is proven, or tested,
  to fit.
- **Portability is computed**: `oro check -target=all` says which targets accept a program.
- **A header's sets, `where` and `ensure` are claims**: obligations on callers, promises about
  the result, proven or refused. A λ's header is a definition's, its result decided for every
  argument and every value of a name it sees that has no set.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **An integer of any size at a Windows export.** A C caller has no such type, so an exported
  parameter that is any integer is refused there, and the format a library would hand one to C in
  (digits and a count, or text) is undecided. [Chapter 27](c.md) [§27.10](c.md#your-own-functions-called-from-c).
- **On JavaScript**, the unsigned word as two halves does not yet divide by a small constant or
  shift by a variable, outside a `mod 2^64`; those values are `BigInt`s, correct and slower.
- **A dead guard** is not refused ([chapter 5](choice.md)).

The decisions behind the chapter, each with what was rejected: an `Int` is an integer
([ADR 0026](../decisions/0026-an-int-is-an-integer.md)), at an entry point too
([0147](../decisions/0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md));
bounded by default, proven or refused ([0019](../decisions/0019-precision-by-declaration.md)); a
declared result is a claim decided at its definition
([0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md)), above the
word like any other
([0179](../decisions/0179-a-claim-above-the-word-is-decided-like-any-other.md)); a set is a claim
and the facts choose the representation
([0213](../decisions/0213-a-range-is-a-static-set-and-erased-or-refused.md): a range is a static set;
[0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md),
[0150](../decisions/0150-a-set-is-a-claim-and-rho-alone-chooses.md)); the unsigned word
([0033](../decisions/0033-an-integers-representation-is-chosen-on-the-ir.md)) and JavaScript's two
halves ([0083](../decisions/0083-a-representation-is-an-abstraction-function-chosen-by-place.md),
[0151](../decisions/0151-a-representation-holds-a-value-only-where-it-computes-its-uses.md)); the
double word ([0103](../decisions/0103-an-intermediate-above-the-word-is-computed-in-the-double-word.md),
[0149](../decisions/0149-the-double-word-is-every-hosts.md),
[0153](../decisions/0153-the-double-word-holds-a-loops-variable.md)); where intervals forget a
relation, Presburger arithmetic decides
([0148](../decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md)); an
integer with no host bignum is the language's own digits
([0099](../decisions/0099-an-unbounded-integer-is-a-numeral-of-any-length-with-its-signed-size-last.md));
constants are exact ([0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md),
[0157](../decisions/0157-a-constant-of-z-is-the-hosts-own.md)); `mod` and the power
([0182](../decisions/0182-mod-is-the-languages-definition-over-rem.md),
[0185](../decisions/0185-the-power-is-the-monoid-homomorphism-of-n-into-z.md)); an operation's
domain is its `where` ([0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md));
a header's sets are claims at each call
([0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md),
[0154](../decisions/0154-a-calls-sort-claim-is-decided-at-the-call.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md)), a λ's too
([0158](../decisions/0158-a-claimed-lambda-is-a-definition-with-a-name-of-its-own.md)); an
unbounded end is omitted ([0077](../decisions/0077-an-unbounded-end-is-omitted.md)); the lexical
level, with no digit separator ([0067](../decisions/0067-the-lexical-level.md)).

---

Next: [chapter 8](bits.md), Bits. The same integers, looked at as the machine holds them: `&`, `|`, `⊕`,
shifts, and arithmetic that wraps on purpose.

# 9. Numbers with a point

[Chapter 7](integers.md) said an integer is an integer, and [chapter 8](bits.md) said
wrapping is something you write. Both chapters were about whole numbers. Prices, rates,
averages and measurements are not whole.

Nearly every language you have used answers the next question the same way, and the answer is
famous for being wrong:

```
>>> 0.1 + 0.2
0.30000000000000004
```

That is Python, and it is also C, Java, JavaScript, Ruby and Swift. So the question of this
chapter is: **what is `0.1 + 0.2`, and where is a program allowed to lose precision?**

The answer is two sentences again.

> **A number written with a point is exactly the number written.** `+`, `-`, `*` and the
> comparisons are exact.
>
> **Precision is lost in one place, `round`**, which you write, saying onto which set and in
> which direction.

Along the way: why one third has no decimal numeral, how a shop and a bank round differently
and why, how a machine holds 12.50 without any "floating point", what a `double` really is,
and why 0.1 is not one.

The examples are in [code/numbers/](code/numbers/). `go run docs/book/check.go
docs/book/numbers.md` re-runs every block. Checked 2026-12-23.

---

## 9.1 The sum

<!-- file docs/book/code/numbers/sum.oro -->
```oro
use io
use num

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(0.1 + 0.2 == 0.3))
    io.print_line(num.decimal(0.1 + 0.2, 1))
    io.print_line(num.decimal(0.1 + 0.2, 18))
}
```

<!-- run go docs/book/code/numbers/sum.oro -->
```
1
0.3
0.300000000000000000
```

One tenth and two tenths are three tenths. The first line is the comparison (`bit` is chapter
8's helper: 1 for true, 0 for false). The other two print the sum with one digit after the
point, then with eighteen, and there is no 4 hiding at the end.

Two things here are new.

**`0.1` is a literal for the number one tenth.** Not for "the nearest thing to one tenth the
machine has". The number.

**`num.decimal(x, k)`** gives `x` as text with exactly `k` digits after the point. `num` is a
library module, [lib/num.oro](../../lib/num.oro), less than a hundred lines written in the language itself.
`io.print_int` will not print a number with a point, so this chapter prints with
`num.decimal`:

<!-- file docs/book/code/numbers/show.oro -->
```oro
use io
use num

export fn main() {
    io.print_line(num.decimal(12.5, 1))
    io.print_line(num.decimal(12.5, 3))
    io.print_line(num.decimal(12.5, 0))
    io.print_line(num.decimal(13.5, 0))
    io.print_line(num.decimal(-0.25, 2))
    io.print_line(num.decimal(7, 2))
}
```

<!-- run go docs/book/code/numbers/show.oro -->
```
12.5
12.500
12
14
-0.25
7.00
```

Asking for more places than the number has pads with zeros. Asking for fewer has to drop
something: 12.5 with no places printed 12, and 13.5 printed 14. Hold on to that pair. One went
down and one went up, and [§9.6](#why-would-anyone-round-a-half-to-the-even-side) says why.

---

## 9.2 Which numbers these are

A numeral with a point is a whole number and a place for the point: 12.5 is 125 with the point
moved one place left, 0.0825 is 825 with the point moved four.

```
 12.5    =   125 / 10
 0.0825  =   825 / 10000
 7       =     7 / 1
```

So every such number is **an integer divided by a power of ten**. Call the integer the
**numerator** and the count of places the **scale**. These are the numbers a program can
write. Dividing them makes more ([§9.4](#division)), and the whole set, every fraction of two integers, is
what the compiler's messages call **N**, so this chapter will too.

A literal can be written several ways, and each way names one number:

<!-- file docs/book/code/numbers/literals.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(2.50 == 2.5))
    io.print_int(bit(1e-3 == 0.001))
    io.print_int(bit(12e2 == 1200))
    io.print_int(bit(2.0 == 2))
    io.print_int(bit(0.1 < 0.11))
    io.print_int(bit(-0.5 < 0))
}
```

<!-- run go docs/book/code/numbers/literals.oro -->
```
1
1
1
1
1
1
```

`1e-3` is scientific notation: 1 with the point moved three places left. `12e2` moves it two
places right. `2.50` and `2.5` are the same number, because a trailing zero changes the
numeral and not the number. And `2.0 == 2`: the integers are among these numbers, with
scale 0.

### Adding, subtracting and multiplying stay inside

Add two of these numbers and you get another. Write both over the larger power of ten and add
the numerators, which is what you did in school when you lined up the points:

```
   1.5   =  150 / 100
 + 2.25  =  225 / 100
 ------------------
   3.75  =  375 / 100
```

Multiply two and you get another: multiply the numerators, add the scales.

```
 0.25 × 0.25  =  (25 / 100) × (25 / 100)  =  625 / 10000  =  0.0625
```

<!-- file docs/book/code/numbers/ring.oro -->
```oro
use io
use num

export fn main() {
    io.print_line(num.decimal(1.5 + 2.25, 2))
    io.print_line(num.decimal(1 - 0.9, 18))
    io.print_line(num.decimal(1.5 * 1.5, 2))
    io.print_line(num.decimal(0.25 * 0.25, 4))
    io.print_line(num.decimal(0.1 * 0.1 * 0.1, 3))
    io.print_line(num.decimal(1000 * 1.05 * 1.05 * 1.05, 3))
}
```

<!-- run go docs/book/code/numbers/ring.oro -->
```
3.75
0.100000000000000000
2.25
0.0625
0.001
1157.625
```

`1 - 0.9` is 0.1. In Python it prints `0.09999999999999998`. A thousand at 5% a year for three
years is 1157.625, to the last digit.

Because the answers are exact, the laws you learned for arithmetic hold. That sounds like
nothing. It is not: every line below prints 0 in at least one mainstream language.

<!-- file docs/book/code/numbers/laws.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit((0.1 + 0.2) + 0.3 == 0.1 + (0.2 + 0.3)))
    io.print_int(bit(0.1 * (0.2 + 0.3) == 0.1 * 0.2 + 0.1 * 0.3))
    io.print_int(bit(0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 == 1))
    io.print_int(bit(1.1 * 1.1 == 1.21))
    io.print_int(bit(4.35 * 100 == 435))
}
```

<!-- run go docs/book/code/numbers/laws.oro -->
```
1
1
1
1
1
```

Grouping does not matter. Multiplication distributes over addition. Ten tenths are one. The
last line is a classic payroll bug: in JavaScript `4.35 * 100` is `434.99999999999994`, and a
program that then chops off the fraction pays 434 cents for 4.35.

A set with `+`, `-` and `*` obeying those laws is called a **ring**. The integers are one.
These numbers are another, a bigger one with the integers inside it.

---

## 9.3 Integers are numbers; numbers are not all integers

Every integer is one of these numbers, so an integer may go anywhere a number may. The other
direction needs care:

<!-- file docs/book/code/numbers/no-int.oro -->
```oro
use io

export fn main() {
    io.print_int(0.5 + 0.5)
}
```

<!-- build go docs/book/code/numbers/no-int.oro -->
```
oro: main, line 4: io.print_int's n: 0.5 + 0.5 is N, but Int is required here
```

`io.print_int`'s header says its parameter is in `Int`, and that is a claim about every call: the
argument must be an integer, and the compiler checks it where the call is written. A half and a
half *is* 1, and the compiler still refuses. The reason is that this check
happens by looking at the program, not by running it. `+` of two numbers is a number, and
whether it happens to land on an integer depends on the values. For these two literals you
can see it does; for two prices read from a file nobody can.

The way from a number back to an integer is the one operation that may lose something, and
you write it:

<!-- file docs/book/code/numbers/back.oro -->
```oro
use io

export fn main() {
    io.print_int(round(Int, 0.5 + 0.5))
    io.print_int(round(Int, 4.35 * 100))
    io.print_int(round(Int, 2.0) << 3)
}
```

<!-- run go docs/book/code/numbers/back.oro -->
```
1
435
16
```

`round(Int, e)` is the integer nearest to `e`. When `e` is already an integer nothing is lost,
as in all three lines here. The third line needs it because `2.0`, although it equals 2, was
written with a point: a numeral with a point is a number, and `<<` wants an integer.

The operations of chapters [7](integers.md) and [8](bits.md) that only make sense on integers stay on integers: `/`,
`%`, `mod`, and all the bit operations.

<!-- file docs/book/code/numbers/no-slash.oro -->
```oro
use io

export fn main() {
    half = 7 * 0.5
    io.print_int(half / 2)
}
```

<!-- build go docs/book/code/numbers/no-slash.oro -->
```
oro: main, line 5: in argument 1 of io.print_int: in argument 1 of `/`: 7 * 0.5 is N, but Int is required here
```

`/` is the integer quotient of [chapter 7](integers.md), the one where `7 / 2` is 3. It has no meaning on
3.5. What you wanted is the next section.

---

## 9.4 Division

Share 1 among 3. Each gets one third. Write one third with a point:

```
 0.3        too small, by 0.0333…
 0.33       too small, by 0.00333…
 0.333      too small, by 0.000333…
```

It never ends, and that is a fact about the number and not about patience. Suppose one third
were an integer over a power of ten, `m / 10ᵏ`. Then `3 × m = 10ᵏ`. But 10ᵏ is 1 followed by
zeros, its digits add up to 1, and a number is divisible by 3 only when its digits add up to
a multiple of 3. So there is no such `m`. **One third has no decimal numeral.**

The general rule: a fraction in lowest terms has a finite decimal numeral exactly when its
denominator is made of 2s and 5s only, because those are the factors of 10. So 1/4 = 0.25 and
1/40 = 0.025 are fine, and 1/3, 1/6, 1/7 and 1/9 are not.

But one third is a number, and it has another name that does end: 1/3. The language divides
with `÷`, typed `\div`, and the answer is the fraction, exactly:

<!-- file docs/book/code/numbers/third.oro -->
```oro
use io
use num

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    third = 1 ÷ 3
    io.print_int(bit(third < 0.34))
    io.print_int(bit(third + third + third == 1))
    io.print_line(num.decimal(third, 6))
    io.print_int(bit(1 ÷ 2 + third == 5 ÷ 6))
}
```

<!-- run go docs/book/code/numbers/third.oro -->
```
1
1
0.333333
1
```

Exact division is something people assume they already have. In the autumn of 1994 Thomas
Nicely, a mathematics professor in Virginia, was summing the reciprocals of twin primes on several
computers and found that the new one, with Intel's Pentium processor, disagreed with the others
in the tenth digit. He traced it to the division instruction itself. The chip divided by looking
digits up in a table of 1,066 entries, five of which had been left empty by a mistake in the
script that loaded them. The pair of numbers that became famous is this one:

<!-- file docs/book/code/numbers/fdiv.oro -->
```oro
use io
use num

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    x = 4195835
    y = 3145727
    io.print_line(num.decimal(x ÷ y, 9))
    io.print_int(bit(x - (x ÷ y) * y == 0))
}
```

<!-- run go docs/book/code/numbers/fdiv.oro -->
```
1.333820449
1
```

The flawed Pentium answered 1.333739069, wrong from the fifth digit, and for it `x - (x / y) * y`
was 256 where it should be 0. Intel first said an ordinary user would meet the error once in
27,000 years, and then replaced every chip that anyone asked to have replaced, at a cost of 475
million dollars. Here the second line is not an approximation that happens to come out right. A
quotient times its divisor *is* the dividend, because the quotient is the fraction.

Three thirds are one. Nothing was rounded until `num.decimal` was asked for six digits, and a
half and a third are five sixths because `÷` follows the rules fractions follow in school:

```
 1/2 + 1/3  =  3/6 + 2/6  =  5/6
```

So a number is an integer over *some* integer, and a decimal is the case where the one below
is a power of ten. `÷` by a number you wrote is always fine, because the program knows what
is below: thirds, sixtieths, whatever you divided by. A set says so too. `fixed(d, lo..hi)` is
the numbers that are an integer over `d`, between `lo` and `hi`:

<!-- file docs/book/code/numbers/dms.oro -->
```oro
use io
use num

fn degrees(d ∈ 0..359, m ∈ 0..59, s ∈ 0..59) (fixed(3600, 0..360)) { d + m ÷ 60 + s ÷ 3600 }

export fn main() {
    x = degrees(12, 34, 56)
    io.print_line(num.decimal(x, 6))
    io.print_line(num.decimal(x ÷ 2, 6))
}
```

<!-- run go docs/book/code/numbers/dms.oro -->
```
12.582222
6.291111
```

Twelve degrees, 34 minutes and 56 seconds is a whole number of seconds of arc, so it is in
`fixed(3600, 0..360)`, and adding the three parts loses nothing. (Divided by 2 it is a whole
number of half seconds.)

What the program must know is what it divides by, or that it is one of a few. Divide by a number
between 1 and 20, whichever it turns out to be, and the answer is a whole number of parts of
232792560, the least number all twenty divide:

<!-- file docs/book/code/numbers/each.oro -->
```oro
export fn share(total ∈ 0..1000, people ∈ 1..20) (Bool) {
    total ÷ people < 12.5
}
```

<!-- gen go docs/book/code/numbers/each.oro -->
```go
func NumbersShare(v0 int, v1 int) bool {
    return ((v0 * (232792560 / v1)) < 2909907000)
}
```

The machine's division there is exact by the choice of that number. Divide by anything up to a
million and no such number fits a machine, so what the fraction is over becomes data, like what
is above it. The number is then held as the two integers it is, each of any size, and the
compiler says so. The sum of 1/1, 1/2, 1/3 and so on up to 1/100:

<!-- file docs/book/code/numbers/harmonic.oro -->
```oro
use io

fn harmonic(n ∈ 0..1000) {
    loop i = 1, s = 0.0 { i > n -> s; else -> again(i + 1, s + 1 ÷ i) }
}

export fn main() {
    io.print_int(round(Int, harmonic(100) * 10^12))
    io.print_int(round(Int, harmonic(4) * 12))
}
```

<!-- run go docs/book/code/numbers/harmonic.oro -->
```
5187377517640
25
```

Nothing is lost in the hundred additions: the second line is 1 + 1/2 + 1/3 + 1/4 = 25/12, twelve
times. What it costs is size, since the integer below grows with every term, and `oro build` notes
each operation it holds that way. (`-words` refuses instead.)

A number a program *returns* has to say what it is over, because the caller holds only the
integer above:

<!-- file docs/book/code/numbers/no-grid.oro -->
```oro
export fn third(n ∈ 0..1000) { n ÷ 3 }
```

<!-- gen go docs/book/code/numbers/no-grid.oro -->
```
oro: third: a result of sort N names no grid, so no numerator a caller reads holds it: declare it in D(k, lo..hi) or fixed(d, lo..hi) (ADR 0188, numbers.md §2)
```

(`fixed(3, 0..1000)` is the answer here.) Or you say which nearby number you will accept in its
place. That is a rounding, the next section's subject:

<!-- file docs/book/code/numbers/split.oro -->
```oro
use io
use num

export fn main() {
    share = round(D(2, 0..100), 100 ÷ 3)
    io.print_line(num.decimal(share, 2))
    io.print_line(num.decimal(100 - 3 * share, 2))

    generous = round(D(2, 0..100), 100 ÷ 3, 'up)
    io.print_line(num.decimal(generous, 2))
    io.print_line(num.decimal(100 - 3 * generous, 2))
}
```

<!-- run go docs/book/code/numbers/split.oro -->
```
33.33
0.01
33.34
-0.02
```

A bill of 100.00 split three ways. `D(2, 0..100)`, which is `fixed(100, 0..100)`, is the set of numbers with at most two
digits after the point, between 0 and 100: amounts in cents. Rounded to the nearest cent each
pays 33.33, and `100 - 3 * share` is one cent that nobody paid. Rounded up each pays 33.34 and
the three have overpaid by two cents.

Notice what the language did and did not do. It did not make the missing cent disappear; no
arithmetic can. It made you write the place where the cent goes missing, and then every
operation after that place is exact again, so the program can *compute* the missing cent and
decide who pays it. In a language where `100 / 3` silently gives 33.333333333333336 the cent
is still missing, and nothing in the program says where.

---

### A number has no base

A clay tablet of about 1800 BC, YBC 7289 in Yale's collection, has a square drawn on it, and along the square's diagonal the
digits 1, 24, 51, 10. Babylonian scribes counted in sixties, so those are 1 + 24/60 + 51/3600 + 10/216000. It is √2, the
square's diagonal over its side, to six decimals.

The language's numerals are in base ten, like everyone's. A numeral in another base is a *value*, which the library makes:

<!-- file docs/book/code/numbers/tablet.oro -->
```oro
use io
use num

export fn main() {
    root = num.base(60, array { 1, 24, 51, 10 }, 3)
    io.print_line(num.decimal(root, 9))
    io.print_line(num.sexagesimal(root, 3))
    io.print_line(num.sexagesimal(30 * root, 2))
    io.print_line(num.decimal(num.base(2, array { 1, 0, 1, 1 }, 2), 2))
}
```

<!-- run go docs/book/code/numbers/tablet.oro -->
```
1.414212963
1;24,51,10
42;25,35
2.75
```

`num.base(60, array { 1, 24, 51, 10 }, 3)` is the number, the last three digits after the point. It is exactly 305470 ÷ 216000, not
something near it, and that is all that is kept: the number does not remember that it was written in sixties. **A number has
no base. A numeral has.** `num.sexagesimal` writes it in sixties again, with a comma between digits and a semicolon for the
point, as these tablets are printed today (the scribes wrote no point at all, and knew from the problem where it was). The
third line is 30 times the first: the side on the tablet is 30, and its scribe wrote 42, 25, 35 as well. The last is the binary
numeral 10.11.

A digit must be below its base, and that is a claim:

<!-- file docs/book/code/numbers/no-digit.oro -->
```oro
use num

export fn x() { num.decimal(num.base(10, array { 1, 12 }, 0), 0) }
```

<!-- gen go docs/book/code/numbers/no-digit.oro -->
```
oro: x, line 3: num.base's `where` is false at a call: num.base requires digits(1) < b, which is false, with b = 10, digits = array { 1, 12 }
```

## 9.5 Rounding: a grid and a direction

A rounding needs two things said.

**A grid**: the set of numbers you will accept. Picture marks on a ruler.

```
 Int             ──┼─────────────────┼─────────────────┼──
                   2                 3                 4

 D(1, 0..10)     ──┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼─┼──
                   2  .2  .4  .6  .8 3  .2  .4  .6  .8 4
```

`Int` has a mark at every integer. `fixed(d, lo..hi)` has one at every multiple of 1/d, and `D(k, lo..hi)` has a mark at every multiple of 10⁻ᵏ from
`lo` to `hi`: `D(1, …)` every tenth, `D(2, …)` every hundredth. A range such as `0..255` is
the integer grid cut to an interval.

**A direction**: when the number falls between two marks, which one. That is the third
argument, a **mode**, written as a quoted name. There are six:

<!-- file docs/book/code/numbers/modes.oro -->
```oro
use io

export fn main() {
    io.print_int(round(Int, 2.5, 'down))
    io.print_int(round(Int, 2.5, 'up))
    io.print_int(round(Int, 2.5, 'zero))
    io.print_int(round(Int, 2.5, 'away))
    io.print_int(round(Int, 2.5, 'nearest))
    io.print_int(round(Int, 2.5, 'half_away))
    io.print_line("--")
    io.print_int(round(Int, -2.5, 'down))
    io.print_int(round(Int, -2.5, 'up))
    io.print_int(round(Int, -2.5, 'zero))
    io.print_int(round(Int, -2.5, 'away))
    io.print_int(round(Int, -2.5, 'nearest))
    io.print_int(round(Int, -2.5, 'half_away))
}
```

<!-- run go docs/book/code/numbers/modes.oro -->
```
2
3
2
3
2
3
--
-3
-2
-2
-3
-2
-3
```

| mode | which mark | 2.5 | −2.5 | other names |
|---|---|---|---|---|
| `'down` | the one below | 2 | −3 | floor |
| `'up` | the one above | 3 | −2 | ceiling |
| `'zero` | the one nearer zero | 2 | −2 | truncation |
| `'away` | the one farther from zero | 3 | −3 | |
| `'nearest` | the nearer; exactly halfway, the even one | 2 | −2 | banker's rounding |
| `'half_away` | the nearer; exactly halfway, away from zero | 3 | −3 | what school taught |

The first four ignore how far the number is from each mark. The last two pick the nearer mark
and differ only when the number is exactly halfway. Leave the mode out and you get
`'nearest`:

<!-- file docs/book/code/numbers/near.oro -->
```oro
use io

export fn main() {
    io.print_int(round(Int, 2.4))
    io.print_int(round(Int, 2.6))
    io.print_int(round(Int, 2.5))
    io.print_int(round(Int, 3.5))
    io.print_int(round(Int, 2.4, 'away))
    io.print_int(round(Int, 2.4, 'half_away))
    io.print_int(round(Int, 7))
    io.print_int(round(Int, round(Int, 2.6)))
}
```

<!-- run go docs/book/code/numbers/near.oro -->
```
2
3
2
4
3
2
7
3
```

2.4 goes to 2 and 2.6 to 3, as you would expect. 2.5 and 3.5 are both halfway, and go to 2 and
4, the even neighbours. `'away` sends 2.4 to 3, because it does not care that 2 is nearer;
`'half_away` sends it to 2, because 2.4 is not halfway.

The last two lines show two properties every mode has. **A number already on a mark does not
move**: 7 rounds to 7. So rounding twice is rounding once. And **rounding never reorders**: if
x ≤ y then round(x) ≤ round(y). A rounding can make two different numbers equal, and it can
never swap them.

The same six modes work on any grid:

<!-- file docs/book/code/numbers/grid.oro -->
```oro
use io
use num

export fn main() {
    io.print_line(num.decimal(round(D(2, 0..10), 3.14159), 2))
    io.print_line(num.decimal(round(D(4, 0..10), 3.14159), 4))
    io.print_line(num.decimal(round(D(1, 0..10), 3.14159, 'up), 1))
    io.print_line(num.decimal(round(D(2, 0..10), 2.675), 2))
    io.print_line(num.decimal(round(D(2, 0..10), 2.665), 2))
    io.print_line(num.decimal(round(D(2, 0..10), 2.665, 'half_away), 2))
}
```

<!-- run go docs/book/code/numbers/grid.oro -->
```
3.14
3.1416
3.2
2.68
2.66
2.67
```

2.675 is halfway between 2.67 and 2.68, and goes to 2.68, whose last digit is even. 2.665 is
halfway between 2.66 and 2.67, and goes to 2.66. In Python `round(2.675, 2)` gives 2.67, and
the documentation has a paragraph explaining that this is not a bug: Python's 2.675 was never
2.675, but a number a hair below it. Here it is 2.675, so the tie is a real tie and the rule
for ties applies.

That also explains [§9.1](#the-sum)'s pair: `num.decimal(x, 0)` rounds to the nearest with ties to even, so
12.5 printed 12 and 13.5 printed 14.

---

## 9.6 Why would anyone round a half to the even side?

School teaches "a half rounds up". It is simple, and it has a flaw you can measure.

Take four amounts that are each exactly halfway: 0.5, 1.5, 2.5, 3.5. Their sum is 8. Round
each first, then add:

<!-- file docs/book/code/numbers/even.oro -->
```oro
use io

export fn main() {
    io.print_int(round(Int, 0.5 + 1.5 + 2.5 + 3.5))
    io.print_int(round(Int, 0.5, 'half_away) + round(Int, 1.5, 'half_away)
        + round(Int, 2.5, 'half_away) + round(Int, 3.5, 'half_away))
    io.print_int(round(Int, 0.5) + round(Int, 1.5) + round(Int, 2.5) + round(Int, 3.5))
}
```

<!-- run go docs/book/code/numbers/even.oro -->
```
8
10
8
```

School's rule gives 1 + 2 + 3 + 4 = 10: every half went up, so every error had the same sign
and they piled up. Ties-to-even gives 0 + 2 + 2 + 4 = 8: half the ties went down and half went
up, and the errors cancelled. Over a million transactions the first rule drifts in one
direction and the second does not. That is why banks, statisticians and the IEEE 754 standard
that every processor follows all use ties-to-even, and why it is the default here.

`'half_away` is still there because it is what commerce and most tax law say: a customer
expects 2.665 to become 2.67. Which rule is right is a question about your contract, not about
arithmetic, and that is why it is an argument and not a setting buried in a library.

---

## 9.7 A rounding must land in its set

The set you round onto has ends, and the result has to be between them:

<!-- file docs/book/code/numbers/no-fit.oro -->
```oro
use io
use num

export fn main() {
    io.print_line(num.decimal(round(D(2, 0..1), 5.5), 2))
}
```

<!-- build go docs/book/code/numbers/no-fit.oro -->
```
oro: main, line 5: round(D(2, 0..1), …)'s value inside its set: not proven (the numerator is [550, 550], its set's ends 0..100) (ADR 0086, numbers.md §3)
```

5.5 is on the grid of hundredths and is not between 0 and 1. This is [chapter 7](integers.md)'s rule again: a
set is a claim, and a claim that is not proven is refused. The message even shows how the
compiler holds the value: as the numerator 550, in hundredths, against a set whose numerators
run from 0 to 100.

Sometimes "outside" should mean "the nearest end". A sound sample, a colour channel, a
percentage: all want values past the end pinned to the end. That is a seventh mode, `'sat`
(for *saturate*), which rounds to the nearest and then clamps:

<!-- file docs/book/code/numbers/sat.oro -->
```oro
use io
use num

export fn main() {
    io.print_line(num.decimal(round(D(2, 0..1), 5.5, 'sat), 2))
    io.print_line(num.decimal(round(D(2, 0..1), 0.555, 'sat), 2))
    io.print_int(round(0..255, 300.7, 'sat))
    io.print_int(round(0..255, -4.2, 'sat))
    io.print_int(round(0..255, 127.5, 'sat))
}
```

<!-- run go docs/book/code/numbers/sat.oro -->
```
1.00
0.56
255
0
128
```

`'sat` can never fail, so it has nothing to prove. The other six can, so they do.

---

## 9.8 Integer division was a rounding all along

[Chapter 7](integers.md) said `7 / 2` is 3 and called it "the quotient, rounded toward zero". Now that
sentence can be written in the language:

<!-- file docs/book/code/numbers/quotient.oro -->
```oro
use io

export fn main() {
    io.print_int(7 / 2)
    io.print_int(round(Int, 7 ÷ 2, 'zero))
    io.print_int(round(Int, 7 ÷ 2, 'down))
    io.print_int(round(Int, 7 ÷ 2, 'up))
    io.print_int(round(Int, 7 ÷ 2))
    io.print_int(round(Int, 9 ÷ 2))
}
```

<!-- run go docs/book/code/numbers/quotient.oro -->
```
3
3
3
4
4
4
```

**`a / b` is `round(Int, a ÷ b, 'zero)`.** The real quotient 3.5, rounded onto the integers,
toward zero. The other lines are the divisions `/` cannot do: how many boxes of 2 hold 7
things (`'up`, 4), and the nearest whole number of halves, where 3.5 and 4.5 both go to the
even 4.

[Chapter 8](bits.md) met the same thing from another side: `a >> 1` halves and rounds *down*, so
`-7 >> 1` is −4 where `-7 / 2` is −3. Two operations, one real quotient, two modes. Languages
disagree about integer division of negative numbers (Python floors, C truncates) because each
picked one mode and gave it the only symbol.

---

## 9.9 Where you round is part of the program

A shop sells three items at 0.99 each, and the sales tax is 8.25%.

<!-- file docs/book/code/numbers/tax.oro -->
```oro
use io
use num

fn tax(amount) { round(D(2, 0..10^6), amount * 0.0825, 'half_away) }

export fn main() {
    price = 0.99
    io.print_line(num.decimal(price * 0.0825, 6))
    io.print_line(num.decimal(tax(price), 2))
    io.print_line(num.decimal(tax(price) + tax(price) + tax(price), 2))
    io.print_line(num.decimal(tax(price + price + price), 2))
}
```

<!-- run go docs/book/code/numbers/tax.oro -->
```
0.081675
0.08
0.24
0.25
```

The exact tax on one item is 0.081675, and nobody can pay that, so it is rounded to the cent:
0.08. Now there are two honest ways to tax three items. Tax each line and add: 0.24. Add the
lines and tax the total: 0.25. Both are "8.25%, rounded to the cent". They differ by a cent,
and real jurisdictions legislate which one is meant.

In a language where every operation rounds a little, this difference is buried under sixteen
digits of noise and you find it in an audit. Here the two programs are visibly two programs:
the `round` is in a different place.

The direction matters as much as the place. In January 1982 the Vancouver Stock Exchange started
a new index at 1000.000 and recomputed it after every trade, about three thousand times a day,
keeping three digits after the point. The program did not round the fourth digit, it dropped it,
which is rounding `'down` every time. Each drop lost half a thousandth on average, always in the
same direction. Twenty-two months later the index stood at 524.811 while the market had risen;
recomputed from the prices, it was 1098.892. Nearly half its value had been thrown away a fraction
of a thousandth at a time, and nobody had written a line that said *subtract*. (The opposite
trick, collecting the dropped fractions into an account of one's own, is the plot of more than
one film and at least one real fraud.) A rounding to the nearest loses nothing on average, and
[§9.6](#why-would-anyone-round-a-half-to-the-even-side)'s rule for ties is there to make that true even of the halves.

Here is that mistake, small enough to read. It is a model and not the Exchange's program: the
market below goes nowhere. Four trades move the index by +0.0134, −0.0056, +0.0016 and −0.0094,
which add to zero, and then the same four come again. Two indexes follow it. One drops the fourth
digit after every trade, as the Exchange's did. The other goes to the nearer thousandth.

<!-- file docs/book/code/numbers/index.oro -->
```oro
use io
use num

// after a trade the index moves by `change`, and three digits are kept
fn dropped(index, change) { round(D(3, 0..10^4), index + change, 'down) }  // what the program did
fn nearest(index, change) { round(D(3, 0..10^4), index + change) }         // what it should have done

fn off_the_board(index) { index < 1 || index > 9999 }

// a market going nowhere: four trades whose changes cancel, repeated
fn market(trades ∈ 0..2 * 10^6) {
    moves = array { 0.0134, -0.0056, 0.0016, -0.0094 } // four changes that add to 0
    loop trade = 0, a = 1000.000, b = 1000.000 {
        trade >= trades -> io.print_line(num.decimal(a, 3) ++ "  " ++ num.decimal(b, 3))
        off_the_board(a) || off_the_board(b) -> io.print_line("off the board")
        else -> {
            change = moves[trade % 4]
            again(trade + 1, dropped(a, change), nearest(b, change))
        }
    }
}

export fn main() {
    market(4)                  // four trades
    market(3000)               // a day
    market(3000 * 21 * 22)     // twenty-two months of 21 trading days
}
```

<!-- run go docs/book/code/numbers/index.oro -->
```
999.998  1000.000
998.500  1000.000
307.000  1000.000
```

On the left the fourth digit is dropped, on the right it is rounded. Follow the first four trades
by hand. The index goes to 1000.0134 and is kept as 1000.013; then to 1000.0074, kept as
1000.007; then to 1000.0086, kept as 1000.008; then to 999.9986, kept as 999.998. Four trades
that cancel have cost two thousandths, half a thousandth each, which is what a dropped digit
costs on average. The other index kept 1000.013, 1000.007, 1000.009 and 1000.000: it erred twice
one way and twice the other, and is back where it started.

A day of three thousand trades costs a point and a half. Twenty-two months cost 693 points, in a
market that never moved. The real index lost 574 in that time; its trades were not these four.
The two functions differ by one word, `'down`.

One arm of the loop is there for the compiler. `off_the_board` is [§9.7](#a-rounding-must-land-in-its-set)'s rule: a rounding must
land in its set, and nothing else in the loop says an index stays between 0 and 10,000. Without
that arm the program is refused. With it the program stops if an index leaves the board, and
each `round` is proven inside its set. Nobody had asked the Exchange's program where its index
could go.

The four changes stand in a table, `array { … }`, and `moves[trade % 4]` reads one of them.
[Chapter 14](tables.md) is about tables, and [§14.6](tables.md#functions-over-tables) says how one of numbers with a point is held.

---

## 9.10 How a machine holds 12.50

There is no "decimal chip" in your computer. So what did those programs run on? Look at one.

<!-- file docs/book/code/numbers/dearer.oro -->
```oro
fn money(cents ∈ 0..10^9) { cents * 0.01 }

export fn dearer(a ∈ 0..10^9, b ∈ 0..10^9) (Bool) {
    money(a) + 0.005 < money(b) * 1.5
}
```

Two amounts arrive as whole cents. `money` turns cents into the number they mean (1250 becomes
12.50). The question is whether `a` plus half a cent is below one and a half times `b`.

<!-- gen go docs/book/code/numbers/dearer.oro -->
```go
func NumbersDearer(v0 int, v1 int) bool {
    return (((v0 * 2) + 1) < (v1 * 3))
}
```

Integers, and nothing else. No point anywhere, no library, no allocation. Read it as
[§9.2](#which-numbers-these-are)'s school arithmetic:

- `money(a)` is `a` hundredths: the numerator is `a` itself, over 100.
- `0.005` is 1/200. To add, both go over 200: `a * 2` two-hundredths plus 1.
- `money(b) * 1.5` is `b/100 × 3/2`: multiply the numerators and the integers below, `b * 3`
  over 200.
- Both sides are now two-hundredths, so comparing the numbers is comparing the numerators.

**A number is held as its numerator, an ordinary integer, and what it is over is known when
compiling.** That second integer, the **denominator**, never exists at run time. This is the oldest trick in business
computing: COBOL has done it since 1959, SQL's `NUMERIC(12, 2)` does it, and every programmer
who was told "store money in cents" did it by hand. The difference is that here the compiler
keeps the denominators, the smallest that will do, and you write `0.005` instead of remembering
that this variable is in two-hundredths and that one in hundredths.

A rounding becomes an integer division. Eight percent of an amount in cents, rounded down to
the cent:

<!-- file docs/book/code/numbers/cents.oro -->
```oro
export fn tax(cents ∈ 0..10^9) (0..10^9) {
    round(Int, cents * 0.08, 'down)
}
```

<!-- gen go docs/book/code/numbers/cents.oro -->
```go
func NumbersTax(v0 int) int {
    v2 := (v0 * 2)
    return ((v2 - (v2 % 25)) / 25)
}
```

0.08 is 2/25, so `cents * 0.08` is `cents * 2` over 25. Rounding it down onto the integers is
dividing by 25 and keeping the floor: take off the remainder, then divide. The remainder is
`mod`'s, Euclid's, and the numerator is never negative, so it is the platform's `%` alone (chapter
7, [§7.2](integers.md#division-and-what-is-left-over)).

### The numerators and the machine's readings

A numerator is an integer, so everything [chapter 7](integers.md) said about integers applies to it. Each
operation on numerators is held in the first of the machine's readings that holds it, the word, the
unsigned word or the double word, and past them as the integer itself ([chapter 7](integers.md), [§7.9](integers.md#the-other-half-of-the-word-and-a-famous-bug)):

<!-- file docs/book/code/numbers/two-scales.oro -->
```oro
export fn small(n ∈ 0..10^18) (Bool) {
    n * 0.0825 * 0.0825 < 3
}
```

<!-- portable docs/book/code/numbers/two-scales.oro -->
```
portable to go, browser, java, windows
```

0.0825 is 33/400, so `n * 0.0825` has the numerator `n * 33`, up to 3.3 × 10¹⁹, and Go's word
stops near 9.2 × 10¹⁸; times 0.0825 again, 1.1 × 10²¹. Both lie in the double word, which holds integers below
2¹²⁷ ≈ 1.7 × 10³⁸, and only the comparison is kept, so Go, the JVM and Windows compute them there.
JavaScript has no 64-bit integer, and computes them over `BigInt`. Two numbers below 10¹⁸
multiplied, and by 0.0825 twice, pass even the double word:

<!-- file docs/book/code/numbers/past-e.oro -->
```oro
export fn small(n ∈ 0..10^18, m ∈ 0..10^18) (Bool) {
    n * m * 0.0825 * 0.0825 < 3
}
```

<!-- gen go docs/book/code/numbers/past-e.oro -->
```go
note: small: 3 operation(s) past every word and the double word, held exactly: n * m; n * m * 0.0825; n * m * 0.0825 * 0.0825
note: small: 4 operation(s) in arbitrary precision
…
```

The numerator of the last product reaches 1.1 × 10³⁹, past every reading, so it is held as the
integer it is, and the note names it; the comparison is a boolean again. The note calls them
"operations" on numerators because that is what they are.

So a long chain of multiplications grows the denominator and the numerator together, and sooner
or later you must round to bring them back down. That is not a quirk of this language. It
is what "exact" costs: the digits have to be somewhere.

### A set of numbers is a claim

`D(2, 0..10^9)` can be given a name and used wherever a set can: on a parameter, on a result.

<!-- file docs/book/code/numbers/money.oro -->
```oro
set Money = D(2, 0..10^9)

fn add(a ∈ Money, b ∈ Money) (D(2, 0..2 * 10^9)) { a + b }

export fn over(cents ∈ 0..1000) (Bool) {
    add(cents * 0.01, 0.5) > 3
}
```

<!-- gen go docs/book/code/numbers/money.oro -->
```go
func NumbersOver(v0 int) bool {
    return ((v0 + 50) > 300)
}
```

`cents * 0.01` has two places and is at most 10, so it is in `Money`; 0.5 is in `Money`; the
sum has two places and is at most 2 × 10⁹. All of it is checked while compiling and none of it
is in the Go. Pass something with three places and the claim fails:

<!-- file docs/book/code/numbers/no-places.oro -->
```oro
set Money = D(2, 0..10^9)

fn twice(a ∈ Money) { a + a }

export fn over(mills ∈ 0..1000) (Bool) {
    twice(mills * 0.001) > 3
}
```

<!-- gen go docs/book/code/numbers/no-places.oro -->
```
oro: over, line 6: twice requires mills * 0.001 ∈ D(2, 0..1000000000) at a, which does not follow
  known: 0 <= mills, mills <= 1000
  false at: mills = 1
  run at mills = 1: false there
```

A thousandth is not an amount of money. The fix is to say how the thousandths become cents:
`round(Money, mills * 0.001, 'half_away)`, or whichever mode the contract says.

---

## 9.11 Doubles

Exact decimals are right for money, quantities, rates: anything a person wrote down. They are
the wrong tool for a physics simulation, a sound filter or a neural network. Those multiply
millions of measured values, the denominator would grow without end, and the inputs were only
accurate to a few digits anyway. For that work every processor has a second kind of
arithmetic built in, standardized in 1985 as IEEE 754. Its common format is the **double**.

Here is what a double is, in this chapter's terms. **A double is a number of the form
m × 2ᵉ, where m is an integer of at most 53 bits** and e is between about −1074 and 971. It
is [chapter 8](bits.md)'s binary numeral with a binary point that may sit anywhere. Compare:

```
 a decimal of scale k    m / 10ᵏ      the point is fixed when compiling
 a double                m × 2ᵉ       m has 53 bits; e travels with the value
```

Because e travels with the value, the point *floats*: that is "floating point". It lets one
format hold the mass of an electron and the mass of the sun, each to about sixteen significant
digits.

Now the fact that makes this chapter hang together: **every double is one of our numbers.**
A half is 0.5, a quarter is 0.25, an eighth is 0.125: dividing by 2 always terminates in
decimal, because 2 divides 10. So the doubles are not a different kind of thing. They are a
**set** of numbers, a grid like `Int` and `D(2, …)`, with marks that are close together near
zero and far apart for large values. The language calls the set `F64`.

And a grid is something you round onto:

<!-- file docs/book/code/numbers/double.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(F64, 0.5) == 0.5))
    io.print_int(bit(round(F64, 0.1) == 0.1))
    io.print_int(bit(round(F64, 0.1) == 0.1000000000000000055511151231257827021181583404541015625))
    io.print_int(bit(round(F64, 2^53) == 2^53))
    io.print_int(bit(round(F64, 2^53 + 1) == 2^53))
}
```

<!-- run go docs/book/code/numbers/double.oro -->
```
1
0
1
1
1
```

Line by line:

1. 0.5 is a double (1 × 2⁻¹), so rounding it changes nothing.
2. **0.1 is not a double.** One tenth is 1/(2 × 5), and no power of two has a factor of 5 to
   cancel. It is the same argument that showed one third is not a decimal, one level down: in
   base two, one tenth is 0.000110011001100… forever.
3. The double nearest to 0.1 is that 55-digit number, exactly. It is a little more than a
   tenth. Every language that prints `0.1` for it is rounding again while printing.
4. 2⁵³ is a double.
5. 2⁵³ + 1 is not: it needs 54 bits. From 2⁵³ upward the doubles are two apart, and the tie
   goes to the even one. This is the 2⁵³ of [chapter 7](integers.md), where JavaScript's word ended.

That 0.1 is not a binary number has a casualty list. On 25 February 1991, during the Gulf War, a
Patriot missile battery at Dhahran in Saudi Arabia failed to fire at an incoming Scud, which hit a
barracks and killed twenty-eight American soldiers. The battery's computer counted time in tenths
of a second, as an integer, and turned the count into seconds by multiplying by one tenth held in
a 24-bit register: 0.1 with its binary numeral cut off, not even rounded. The arithmetic of what
followed can be done here exactly, since every number in it is one of ours:

<!-- file docs/book/code/numbers/patriot.oro -->
```oro
use io
use num

export fn main() {
    stored = 209715 ÷ 2097152
    error = 0.1 - stored
    ticks = 100 * 60 * 60 * 10
    drift = ticks * error
    io.print_line(num.decimal(stored, 12))
    io.print_line(num.decimal(error, 12))
    io.print_line(num.decimal(drift, 6))
    io.print_line(num.decimal(drift * 1676, 0))
}
```

<!-- run go docs/book/code/numbers/patriot.oro -->
```
0.099999904633
0.000000095367
0.343323
575
```

`stored` is the register's tenth, 209715 over 2²¹. It is short of a tenth by less than a
ten-millionth, which is the second line. The battery had been running for a hundred hours, which
is 3,600,000 ticks, so its clock was wrong by a third of a second. A Scud covers 1676 metres in
a second, and so the place the battery looked for it was 575 metres from where it was. The
manufacturer had found the drift and sent corrected software, which reached Dhahran the next day.

No one multiplied wrongly. A constant that could not be written in the machine's base was written
anyway, and the language of the program had no way to say that anything had been lost. Here that
line would have to be `round(…, 0.1, 'down)`, with the set it rounds onto, written by someone.

### IEEE arithmetic is "round after every operation"

When a C program computes `0.1 + 0.2` with doubles it does three roundings: 0.1 to the nearest
double, 0.2 to the nearest double, and their exact sum to the nearest double. Written out,
that is `round(F64, round(F64, 0.1) + round(F64, 0.2))`. Writing a rounding around every
operation would be unbearable, so there is a block that does it:

> `round(F64) { body }` rounds onto `F64` every `+`, `-`, `*` and `÷` written inside `body`,
> and every literal that is not a double.

<!-- file docs/book/code/numbers/ieee.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(F64) { 0.1 + 0.2 } == 0.3))
    io.print_int(bit(round(F64) { 0.1 + 0.2 } == 0.3000000000000000444089209850062616169452667236328125))
    io.print_int(bit(round(F64) { 0.1 + 0.2 } == round(F64, round(F64, 0.1) + round(F64, 0.2))))
    io.print_int(bit(round(F64) { (0.1 + 0.2) + 0.3 } == round(F64) { 0.1 + (0.2 + 0.3) }))
    io.print_int(bit(round(F64) { 0.5 + 0.25 } == 0.75))
}
```

<!-- run go docs/book/code/numbers/ieee.oro -->
```
0
1
1
0
1
```

There is the famous answer, reproduced on purpose. Inside the block, 0.1 + 0.2 is not 0.3; it
is exactly 0.3000000000000000444…, which Python abbreviates to `0.30000000000000004`. The
third line confirms the block means the three roundings. The fourth shows that with a rounding
after every step, grouping matters: (a + b) + c and a + (b + c) round at different places and
land on different doubles. The fifth shows when doubles are exact: a half plus a quarter needs
no rounding at all.

So the famous wrong answer is not wrong. It is the right answer to a different question, "what
do three roundings give?", and the trouble in other languages is only that the roundings are
invisible. Outside the block the same literals are exact ([§9.2](#which-numbers-these-are)'s `laws.oro` printed 1 for the
same grouping test). The block's braces show you exactly which operations are approximate.

### Doubles at run time

Everything above was folded while compiling, exactly. Here is a function whose doubles arrive
at run time.

<!-- file docs/book/code/numbers/no-overflow.oro -->
```oro
export fn add(x ∈ F64, y ∈ F64) (F64) {
    round(F64, x + y)
}
```

<!-- gen go docs/book/code/numbers/no-overflow.oro -->
```
oro: add, line 2: round(F64, x + y) may overflow F64: its term within ±(2^1024 - 2^970) is not proven (it is in [-Inf, +Inf]); narrow the operands' sets, F64 ∩ [lo, hi] as set { x ∈ F64 : lo <= x && x <= hi }, or bound a loop's trip count (ADR 0086, numbers.md §3, §5)
```

Refused, and for [§9.7](#a-rounding-must-land-in-its-set)'s reason: a rounding must land in its set. `F64` has a largest element,
about 1.8 × 10³⁰⁸. Add two doubles near it and the sum is past the end. IEEE's answer is a
special value called infinity. This language has no infinity: `F64` is a set of numbers, and
infinity is not a number. So the sum must be proven to fit, and the message says how.

Say how large the inputs really are. `set { x ∈ S : φ }` is the elements of S for which φ holds, as in
mathematics ([chapter 19](proofs.md) has more of it):

<!-- file docs/book/code/numbers/mean.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn mean(x ∈ Small, y ∈ Small) (F64) {
    round(F64) { (x + y) ÷ 2 }
}
```

<!-- gen go docs/book/code/numbers/mean.oro -->
```go
func NumbersMean(v0 float64, v1 float64) float64 {
    return (((v0 + v1) / 2.0) + 0.0)
}
```

<!-- gen browser docs/book/code/numbers/mean.oro -->
```js
export function numbersMean(v0, v1) {
    return (((v0 + v1) / 2) + 0);
}
```

<!-- gen windows docs/book/code/numbers/mean.oro -->
```llvm
define double @numbers_mean(double %v0, double %v1) #0 {
entry:
  %v3 = fadd double %v0, %v1
  %v5 = fdiv double %v3, 0x4000000000000000
  %v6 = fadd double %v5, 0x0000000000000000
  ret double %v6
}
```

`Small` is the doubles between −10¹⁰⁰ and 10¹⁰⁰. Two of them add to at most 2 × 10¹⁰⁰, far
inside `F64`, so the overflow is proven impossible and nothing checks it at run time. What is
left is the host's own `+` and `/` on its own doubles: one machine instruction each. Each
target declares that its `+` on doubles *is* "the exact sum, rounded to the nearest double",
and the compiler matches your `round(F64, x + y)` against that declaration. A rounding in the
source is one instruction in the output, or it is refused.

Here `÷` runs on every target: the processor divides and rounds in one step.

### Comparing a double with a decimal is exact

<!-- file docs/book/code/numbers/below.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn below(x ∈ Small) (Bool) { x < 0.1 }
```

<!-- gen go docs/book/code/numbers/below.oro -->
```go
func NumbersBelow(v0 float64) bool {
    return (v0 < 0.1)
}
```

The `0.1` in this program is one tenth, the real one, and `x` is a double. The host cannot
compare a double with one tenth, because it cannot hold one tenth. One tenth lies between two
doubles, `0.09999999999999999` and the double written `0.1`, which is a little above it, and no
double lies between them. So "x is below one tenth" is the same as "x is below the double
`0.1`", and the compiler writes that, the host's own `<`. It is `<=` where a C programmer's
reading and this one part: C's `x <= 0.1` is true for the double nearest to 0.1, which lies
above one tenth, and `x <= 0.1` here is false for it, and is written `x < 0.1`. Every
comparison with a decimal the host cannot hold becomes a comparison with the one double just
above it, so a comparison and its negation use the same constant.

### An integer becomes a double when it is one

<!-- file docs/book/code/numbers/half.oro -->
```oro
export fn half(n ∈ 0..1000) (F64) {
    round(F64, n ÷ 2)
}
```

<!-- gen go docs/book/code/numbers/half.oro -->
```go
func NumbersHalf(v0 int) float64 {
    return ((float64(v0)) / 2.0)
}
```

An integer up to 1000 is a double, so `float64(v0)` loses nothing. Past 2⁵³ that stops being
true (remember 2⁵³ + 1), and the compiler stops with it:

<!-- file docs/book/code/numbers/no-exact.oro -->
```oro
export fn half(n ∈ 0..2^60) (F64) {
    round(F64, n ÷ 2)
}
```

<!-- gen go docs/book/code/numbers/no-exact.oro -->
```
oro: half, line 2: an integer made a double in round(F64, n ÷ 2) must be within ±2^53, where it is one: not proven (it is in [0, 1.152921504606847e+18]) (ADR 0086, numbers.md §3, §5)
```

The same holds where an integer only stands beside a double, with no `round` written. Below a
floor the answer is 0, and 0 is an integer:

<!-- file docs/book/code/numbers/beside.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn floored(below ∈ Bool, x ∈ Small) (F64) {
    if below { 0 } else { x }
}

export fn capped(n ∈ 0..1000) (Int) {
    if n > 5 { 1 } else { n }
}
```

<!-- gen go docs/book/code/numbers/beside.oro -->
```go
func NumbersCapped(v0 int) int {
    if (v0 > 5) {
        return 1
    }
    return v0
}
…
func NumbersFloored(v0 bool, v1 float64) float64 {
    if v0 {
        return 0.0
    }
    return (v1 + 0.0)
}
```

In `floored` one arm is the integer 0 and the other a double, and the answer is declared a
double. Zero is a double, so the compiler writes `0.0` and says nothing. In `capped` both arms
are integers, and they stay integers: nothing is made a double because a double exists
somewhere else in the program. (The `+ 0.0` on the last line is the subject of the next pages.)

Where the integer may be one that no double is, the choice is refused, in the words of the
`round` above:

<!-- file docs/book/code/numbers/no-beside.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn floored(n ∈ 0..2^60, x ∈ Small) (F64) {
    if x < 0 { n } else { x }
}
```

<!-- gen go docs/book/code/numbers/no-beside.oro -->
```
oro: floored, line 4: what is chosen here, an integer where a double is asked, must be within ±2^53, where it is one: not proven (it is in [0, 1.152921504606847e+18]) (ADR 0086, numbers.md §3, §5)
```

### What doubles may not do

**Arithmetic on doubles must be rounded.** The sum of two doubles is usually not a double, and
nothing at run time can hold it:

<!-- file docs/book/code/numbers/no-interior.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn positive(x ∈ Small, y ∈ Small) (Bool) { x + y > 0 }
```

<!-- gen go docs/book/code/numbers/no-interior.oro -->
```
oro: positive, line 3: x + y is a number of N made from doubles and not rounded: no representation holds it yet, an exact interior is step 2 (numbers.md §5, §9); round it, round(F64, …), or write round(F64) { … }
```

With decimals the compiler could hold the exact sum, because it knew the denominator. A double's
exponent is only known at run time, so the exact sum has no fixed size. Write the rounding, or
the block.

**Only to the nearest.** The directed modes exist on decimals and integers. On doubles the
processor keeps the mode in a hidden global switch, and no target here flips it:

<!-- file docs/book/code/numbers/no-down.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn floor_sum(x ∈ Small, y ∈ Small) (F64) {
    round(F64, x + y, 'down)
}
```

<!-- gen go docs/book/code/numbers/no-down.oro -->
```
oro: floor-sum: round(F64, x + y), 'down: no target realizes a rounding onto F64 but to the nearest: IEEE 754's directed modes are the host's dynamic state (ADR 0086, numbers.md §6.2)
```

**One operation per rounding.** `a * b + c` rounded once is a different number from `a * b`
rounded, plus `c`, rounded again. Some processors have an instruction for the first, a *fused
multiply-add*, and some compilers use it without telling you, so the same C program can print
different digits on two machines. Here the two are two different programs, and the one-rounding
form is refused until a target declares the instruction:

<!-- file docs/book/code/numbers/no-fused.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn fused(a ∈ Small, b ∈ Small, c ∈ Small) (F64) {
    round(F64, a * b + c)
}
```

<!-- gen go docs/book/code/numbers/no-fused.oro -->
```
oro: fused: round(F64, a * b + c): no declaration of target go realizes it (numbers.md §6.2): a target realizes round(F64, t) by a declaration whose ensure is r == round(F64, t), each operand a double, an integer or a constant that is a double; a rounding inside it is its own operation, and an exact interior (a term of doubles rounded once) is step 2
```

The block form rounds each operation, and it compiles:

<!-- file docs/book/code/numbers/dot.oro -->
```oro
set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn dot2(a ∈ Small, b ∈ Small, c ∈ Small, d ∈ Small) (F64) {
    round(F64) { a * b + c * d }
}
```

<!-- gen go docs/book/code/numbers/dot.oro -->
```go
func NumbersDot2(v0 float64, v1 float64, v2 float64, v3 float64) float64 {
    return (((float64(v0 * v1)) + (float64(v2 * v3))) + 0.0)
}
```

Look at `float64(v0 * v1)`. It converts a `float64` to `float64`, which looks pointless. Go's
specification allows the compiler to fuse `x*y + z` into one instruction *unless* the product
is explicitly converted. The conversion is there to forbid the fusion, so that three roundings
in the source are three roundings on every machine.

**No NaN, no infinity, no negative zero.** IEEE doubles carry three kinds of value that are
not numbers: two infinities, a second zero with a minus sign, and "not a number", NaN, which
is what 0 ÷ 0 gives and which is not equal even to itself. `F64` has none of them. An
operation that would produce one has an obligation instead: a sum that might overflow, a
divisor that might be zero. Equality on `F64` is equality of numbers, so `x == x` is always
true and the laws of [chapter 5](choice.md) survive.

That is what `+ 0.0` does at the end of `dot2`. Whoever calls it from Go may give it negative zeros,
and the sum of two is a third. Adding 0 makes it the one zero and leaves every other number as it is.

### A double's text

This section has compared doubles with exact numerals and has not printed one. `num.decimal`
is the first thing to try:

<!-- file docs/book/code/doubles/no-double-places.oro -->
```oro
use io
use num

export fn main() {
    io.print_line(num.decimal(round(F64, 0.1), 2))
}
```

<!-- gen go docs/book/code/doubles/no-double-places.oro -->
```
oro: main, line 41 of module num: x * 100 is a number of N made from doubles and not rounded: no representation holds it yet, an exact interior is step 2 (numbers.md §5, §9); round it, round(F64, …), or write round(F64) { … }
```

The `x * 100` is `num.decimal`'s own. It finds two places by multiplying by 100, and a product
of a double that is not rounded is what the last pages refused. There is a better reason not to
want it, though. How many places would you ask for? The double nearest to one tenth has
fifty-five of them, and nobody wants to read them. Two is enough for that one and too few for
the next. A double needs a text chosen by a rule of its own.

**The rule: the shortest decimal that rounds back to this double.** A double is the nearest
double to a whole stretch of numbers, half way to its neighbour on each side. Any decimal in
that stretch names it, and the one with the fewest digits is its text. One tenth lies in the
stretch of the double nearest to it, and nothing shorter does, so that double is written `0.1`.

The rule is Guy Steele's and Jon White's, from a paper of 1990 called *How to Print
Floating-Point Numbers Accurately*, and it took the world a long time to follow it. Python
printed 1.1 as `1.1000000000000001` until version 3.1, in 2009. Java printed 10²³ as
`9.999999999999999E22`; the report was filed in 2001 and closed in JDK 19, in 2022, with an
algorithm of Raffaello Giulietti's. The library's **`double.decimal`** is that algorithm,
written in this language.

It takes a double, and a numeral that is not one is refused as everywhere else:

<!-- file docs/book/code/doubles/no-double-text.oro -->
```oro
use double
use io

export fn main() {
    io.print_line(double.decimal(0.1))
}
```

<!-- gen go docs/book/code/doubles/no-double-text.oro -->
```
oro: main: 0.1 is not a double, and a numeral is exact (ADR 0086): no representation holds it at a double; round it, `round(F64, 0.1)`
```

With the rounding said:

<!-- file docs/book/code/doubles/double-text.oro -->
```oro
use double
use io

export fn main() {
    io.print_line(double.decimal(round(F64, 0.1)))
    io.print_line(double.decimal(round(F64) { 0.1 + 0.2 }))
    io.print_line(double.decimal(round(F64, 1 ÷ 3)))
    io.print_line(double.decimal(0.5))
    io.print_line(double.decimal(100))
    io.print_line(double.decimal(round(F64, 2^53 + 1)))
    io.print_line(double.decimal(round(F64, 1e23)))
    io.print_line(double.decimal(round(F64, 1e-7)))
    io.print_line(double.decimal(round(F64, 5e-324)))
}
```

<!-- run go docs/book/code/doubles/double-text.oro -->
```
0.1
0.30000000000000004
0.3333333333333333
0.5
100
9007199254740992
1e+23
1e-7
5e-324
```

- **`0.1`**, though the double is a little more than one tenth: one tenth rounds to it.
- **`0.30000000000000004`**, the line every programmer has met. `0.3` is shorter, and it is
  not this double's text, because 0.3 rounds to the double just below. Seventeen digits are
  needed here, and seventeen are always enough.
- **`0.3333333333333333`**: sixteen digits name the double nearest to a third.
- **`0.5` and `100`** are doubles as they stand, so nothing is rounded, and no `.0` is added.
- **`9007199254740992`**: 2⁵³ + 1 was rounded to 2⁵³, and that is what is printed.
- **`1e+23`**, where Java said `9.999999999999999E22`. From 10²¹ upward the text has an
  exponent, and below 10⁻⁶ too, as `1e-7` shows. The notation is the one JavaScript's standard
  gives its numbers.
- **`5e-324`** is the smallest double above zero, 2⁻¹⁰⁷⁴. Its exact value begins 4.94 and has
  751 digits; one digit is enough to name it.

**The same text on every target.** Windows computes the digits with the same library, and the
browser prints what its own standard says, which is the same rule:

<!-- run windows docs/book/code/doubles/double-text.oro -->
```
0.1
0.30000000000000004
0.3333333333333333
0.5
100
9007199254740992
1e+23
1e-7
5e-324
```

<!-- run browser docs/book/code/doubles/double-text.oro -->
```
0.1
0.30000000000000004
0.3333333333333333
0.5
100
9007199254740992
1e+23
1e-7
5e-324
```

The text is a name and not the value. What it promises is that it reads back, and that can be
asked with this section's exact comparison:

<!-- file docs/book/code/doubles/double-back.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(F64, 0.30000000000000004) == round(F64) { 0.1 + 0.2 }))
    io.print_int(bit(round(F64, 0.3000000000000000444) == round(F64) { 0.1 + 0.2 }))
    io.print_int(bit(round(F64, 0.3000000000000001) == round(F64) { 0.1 + 0.2 }))
    io.print_int(bit(round(F64, 0.3) == round(F64) { 0.1 + 0.2 }))
}
```

<!-- run go docs/book/code/doubles/double-back.oro -->
```
1
1
0
0
```

The printed text rounds back to the double it came from. So does a longer one, which is why
the rule says *shortest*. The sixteen-digit decimal beside it does not, and neither does 0.3.

All of that was folded while compiling. A double that arrives at run time is printed by the
same call:

<!-- file docs/book/code/doubles/mean-text.oro -->
```oro
use double

set Small = set { x ∈ F64 : -1e100 <= x && x <= 1e100 }

export fn mean_text(x ∈ Small, y ∈ Small) (String) {
    double.decimal(round(F64) { (x + y) ÷ 2 })
}
```

<!-- gen go docs/book/code/doubles/mean-text.oro -->
```
note: mean-text: 12 operation(s) or conversion(s) in the unsigned word
note: mean-text: 96 of 96 integer operations bounded; 6 of 6 loop(s) proven terminating
```

On Go the digits are not Go's. The library reads the double's sixty-four bits as an integer
and finds the digits by integer arithmetic, [chapter 7](integers.md)'s and [chapter 8](bits.md)'s, and the note says
every one of its 96 operations was proven to stay in its word. No double is rounded on the
way, so there is nothing to get slightly wrong.

The way back, from a text to the double nearest the number it says, is `double.read`. A text
may say no number at all, and what a function answers then is [chapter 11](data.md)'s ([§11.7](data.md#something-or-nothing)), where it is
shown.

A double the *host* computed is another matter. Go's `math.Sqrt` may answer NaN, which this
section said is no element of `F64`. [Chapter 24](targets.md) shows how such a value becomes one.

### A narrower grid: C's `float`

The double has a smaller brother, and a great deal of the world's numeric data is stored in it: C's
`float`, thirty-two bits where the double has sixty-four. A graphics card computes in it, a
sound file is often made of it, and a C library for games takes little else.

It is the same kind of thing with smaller numbers. **A float is m × 2ᵉ where m is an integer
of at most 24 bits.** The language has no word for it. It has a way to say *any* such format,
and a format is four numbers:

```
 float(2, 24, -126, 127)
       │   │     │    └── the largest exponent of the leading digit
       │   │     └─────── the smallest
       │   └───────────── how many digits m has
       └───────────────── the base the digits are in
```

<!-- file docs/book/code/floats/format.oro -->
```oro
use io

set Single = float(2, 24, -126, 127)
set Half = float(2, 11, -14, 15)
set Double = float(2, 53, -1022, 1023)

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(Half, 0.1) == 0.0999755859375))
    io.print_int(bit(round(Half, 2049) == 2048))
    io.print_int(bit(round(Single, 0.1) == 0.100000001490116119384765625))
    io.print_int(bit(round(Double, 0.1) == round(F64, 0.1)))
}
```

<!-- run go docs/book/code/floats/format.oro -->
```
1
1
1
1
```

Three formats, each a set, each something to round onto. `Half` is the sixteen-bit format
that graphics cards keep colours in: eleven digits, so the tenth it holds is right to four
places, and 2049 is already between two of its marks. `Single` is C's `float`. And the last
line says what `F64` has been all along: `float(2, 53, -1022, 1023)`. It is one set with two
spellings, and `F64` is no more built in than the other two.

Not any four numbers will do, though. The standard that defines the double defines a larger
format too, of 128 bits and 113 digits:

<!-- file docs/book/code/floats/no-quad.oro -->
```oro
use io

set Quad = float(2, 113, -16382, 16383)

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(Quad, 0.1) == 0.1))
}
```

<!-- gen go docs/book/code/floats/no-quad.oro -->
```
oro: docs/book/code/floats/no-quad.oro: line 3: float(2, 113, -16382, 16383) has elements no double is, and a float is held as a double: at most 53 digits, exponents to 1023, and no digit below 2^-1074 (ADR 0291)
```

A format is a set, and a set costs nothing to write. A *value* of it has to be kept somewhere,
and what the machines of all four targets have is the double. So a format is one the double
contains: fewer digits, a narrower range of exponents. Since its 2008 edition the standard
also has formats in base ten, and the sixty-four-bit one has sixteen decimal digits:

<!-- file docs/book/code/floats/no-decimal.oro -->
```oro
use io

set Decimal64 = float(10, 16, -383, 384)

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(Decimal64, 0.1) == 0.1))
}
```

<!-- gen go docs/book/code/floats/no-decimal.oro -->
```
oro: docs/book/code/floats/no-decimal.oro: line 3: float(10, 16, -383, 384) is a format of base 10, and a float is held as a double, whose base is 2: a decimal of so many places is fixed(10^k, lo..hi), or D(k, lo..hi) (ADR 0291)
```

No double is a tenth, so no set of doubles holds the decimals. The refusal points at what
does, and you have met it: `D(k, lo..hi)`, [§9.4](#division)'s set of numbers with k places.

The library names C's, so nobody has to remember the four numbers: `num.F32`.

<!-- file docs/book/code/floats/float.oro -->
```oro
use io
use num

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(bit(round(num.F32, 0.5) == 0.5))
    io.print_int(bit(round(num.F32, 0.1) == 0.100000001490116119384765625))
    io.print_int(bit(round(num.F32, 0.1) == round(F64, 0.1)))
    io.print_int(bit(round(num.F32, 2^24) == 2^24))
    io.print_int(bit(round(num.F32, 2^24 + 1) == 2^24))
    io.print_int(bit(round(num.F32) { 0.1 + 0.2 } == round(num.F32, 0.3)))
}
```

<!-- run go docs/book/code/floats/float.oro -->
```
1
1
0
1
1
1
```

1. A half is a float, as it is a double.
2. The float nearest to a tenth is that 27-digit number. It is wrong in the ninth place, where
   the double was wrong in the eighteenth.
3. **A tenth as a float and a tenth as a double are two numbers.** This is the oldest
   surprise in C: `float f = 0.1; if (f == 0.1)` is false, because the right side is a double.
   Here both roundings are written, so there is nothing to be surprised by.
4. 2²⁴ is 16,777,216, and it is a float.
5. 16,777,217 is not. It is the first whole number a float cannot hold, as 2⁵³ + 1 was the
   double's. A program that counts in a float stops counting here: add one and nothing
   changes.
6. The famous sum again, and this time it *is* 0.3, or rather the float nearest to it. The
   errors of three roundings happen to cancel at 24 digits where they did not at 53. Nothing
   about a narrower format makes it more wrong in every case. It makes it wrong in other
   places.

**A float is a double.** Every number with 24 digits is a number with 53, so `num.F32` lies
inside `F64`, a coarser grid drawn on the same line. A float is therefore a *number* like any
other, it prints by `double.decimal`, and what a function owes when it asks for one is that
the number is on the coarser grid:

<!-- file docs/book/code/floats/no-single.oro -->
```oro
use double
use io
use num

fn show(x ∈ num.F32) () { io.print_line(double.decimal(x)) }

export fn main() {
    show(16777217)
}
```

<!-- gen go docs/book/code/floats/no-single.oro -->
```
oro: main, line 8: show's parameter x is declared in float(2, 24, -126, 127), and 16777217.0 is not in it
```

Refused. 16,777,217 is a number, and it is not one of *those* numbers. C takes this call and
passes 16,777,216, and says nothing. Here the program says which it means:

<!-- file docs/book/code/floats/single.oro -->
```oro
use double
use io
use num

fn show(x ∈ num.F32) () { io.print_line(double.decimal(x)) }

export fn main() {
    third = round(num.F32, 1 ÷ 3)
    show(16777216)
    show(round(num.F32, 16777217))
    show(0.5)
    show(round(num.F32, 0.1))
    show(third)
    show(round(num.F32, third * 3))
    show(round(num.F32) { 0.1 + 0.2 })
    io.print_line(double.decimal(round(F64) { 0.1 + 0.2 }))
}
```

<!-- run go docs/book/code/floats/single.oro -->
```
16777216
16777216
0.5
0.10000000149011612
0.3333333432674408
1
0.30000001192092896
0.30000000000000004
```

An integer up to 2²⁴ is a float and is given as it is, and so is a half. Everything else
passes through a `round` that somebody wrote. The fourth line is the text C programmers
know, a float printed with a double's digits: `0.10000000149011612`. The last two lines are one
sum on two grids.

What a function asks of its argument, it owes of its answer. A third of a float:

<!-- file docs/book/code/floats/no-third.oro -->
```oro
use double
use io
use num

set Near = set { x ∈ num.F32 : -1e30 <= x && x <= 1e30 }

fn third(x ∈ Near) (num.F32) { round(F64, x ÷ 3) }

export fn main() {
    io.print_line(double.decimal(third(1)))
}
```

<!-- gen go docs/book/code/floats/no-third.oro -->
```
oro: third, line 7: third's value inside its set: not proven (it is in [-3.3333331316320085e+29, 3.3333331316320085e+29], a double of any digits, and the set's have fewer: round it onto the set) (ADR 0086, numbers.md §3, §5)
```

The header says the answer is a float, and the body rounds onto the double's grid. The
quotient is small enough, as the message grants, and it is on the wrong marks: the double
nearest to a third has 53 digits, and a float has 24. A declared result is a claim ([§7.12](integers.md#a-header-carries-claims)
said so of a range of integers), and this one is false for almost every x. The body rounds onto the set its header names:

<!-- file docs/book/code/floats/third.oro -->
```oro
use double
use io
use num

set Near = set { x ∈ num.F32 : -1e30 <= x && x <= 1e30 }

fn third(x ∈ Near) (num.F32) { round(num.F32, x ÷ 3) }

fn back(x ∈ num.F32) (num.F32) { -x }

export fn main() {
    io.print_line(double.decimal(third(1)))
    io.print_line(double.decimal(back(third(1))))
    io.print_line(double.decimal(back(0)))
}
```

<!-- run go docs/book/code/floats/third.oro -->
```
0.3333333432674408
-0.3333333432674408
0
```

`back` has no `round` in it and is accepted. The marks of a grid lie the same on both sides of
zero, so the negative of a float is a float, exactly, and there is nothing to round. It is
the one operation of arithmetic of which that is true: a sum, a product and a quotient of two
floats may each fall between two marks. And the last line is 0, not −0: there is one zero, as there was for the double.

**At run time a float is held as the double that it is.** That is not a shortcut of this
compiler's. It is how C began. The C of 1978, the one in Kernighan and Ritchie's book, did
*all* its floating arithmetic in double precision: a `float` in an expression was widened
first, and narrowed again only when it was stored. A `float` was a way to keep a number, and
not a way to compute with one. Later C let a compiler compute in the narrow format too. Do the two ways agree? Not obviously: the first rounds twice, onto the double and
then onto the float, and two roundings can land on a different mark from one (round 1.49 to
one place, then to none: 1.5, then 2; rounded once it is 1). For the four operations of
arithmetic on two floats they do agree, always. Samuel Figueroa proved it in 1995: rounding
twice is harmless when the wide format has at least twice the digits of the narrow one and
two more, and 53 is more than 2 × 24 + 2.

So the rounding you write is one instruction, or two that are proven to be that one:

<!-- file docs/book/code/floats/no-mean.oro -->
```oro
use num

export fn mean(x ∈ num.F32, y ∈ num.F32) (num.F32) {
    round(num.F32) { (x + y) ÷ 2 }
}
```

<!-- gen go docs/book/code/floats/no-mean.oro -->
```
oro: mean, line 4: round(float(2, 24, -126, 127), x + y) may overflow float(2, 24, -126, 127): its term within ±(2^128 - 2^103) is not proven (it is in [-6.805646932770577e+38, 6.805646932770577e+38]); narrow the operands' sets, set { x ∈ float(2, 24, -126, 127) : lo <= x && x <= hi } (ADR 0086, numbers.md §3, §5)
```

The refusal is the double's own, with the float's numbers in it. The largest float is 2¹²⁸ −
2¹⁰⁴, about 3.4 × 10³⁸, and two of them add to twice that. Say how large the inputs are:

<!-- file docs/book/code/floats/mean.oro -->
```oro
use num

set Near = set { x ∈ num.F32 : -1e30 <= x && x <= 1e30 }

export fn mean(x ∈ Near, y ∈ Near) (num.F32) {
    round(num.F32) { (x + y) ÷ 2 }
}
```

<!-- gen go docs/book/code/floats/mean.oro -->
```go
func FloatsMean(v0 float64, v1 float64) float64 {
    return (float64(float32(((float64(float32((v0 + v1)))) / 2.0))))
}
```

<!-- gen browser docs/book/code/floats/mean.oro -->
```js
export function floatsMean(v0, v1) {
    return (Math.fround(((Math.fround((v0 + v1))) / 2)));
}
```

<!-- gen windows docs/book/code/floats/mean.oro -->
```llvm
define double @floats_mean(double %v0, double %v1) #0 {
entry:
  %v2 = fadd double %v0, %v1
  %s.2 = fptrunc double %v2 to float
  %v3 = fpext float %s.2 to double
  %v5 = fdiv double %v3, 0x4000000000000000
  %s.4 = fptrunc double %v5 to float
  %v6 = fpext float %s.4 to double
  ret double %v6
}
```

On each target the double's operation is followed by the narrowing: Go's `float32(…)`, the
processor's `fptrunc`, and in the browser `Math.fround`. JavaScript has no float at all, only
doubles, and that one function was added to it in 2015 so that programs compiled from C could
have their floats. It works for the reason this page gave.

The theorem is about two *floats*. Give the rounding two doubles and it has nothing to say:

<!-- file docs/book/code/floats/no-area.oro -->
```oro
use num

set Small = set { x ∈ F64 : -1e10 <= x && x <= 1e10 }

export fn area(w ∈ Small, h ∈ Small) (num.F32) {
    round(num.F32, w * h)
}
```

<!-- gen go docs/book/code/floats/no-area.oro -->
```
oro: area, line 6: round(float(2, 24, -126, 127), w * h) is one rounding only where both its operands are in the set it rounds onto, which is not known of them: round each onto it first, or say the two roundings, the operation's onto F64 and then this one (ADR 0291) (ADR 0086, numbers.md §3, §5)
```

The product of two doubles has up to 106 digits. `round(num.F32, w * h)` asks for the float
nearest to *that*, and no machine has an instruction for it. What a machine can do is multiply
in doubles and narrow the answer, which is two roundings and now and then another float. So
the program writes the two it gets:

<!-- file docs/book/code/floats/area.oro -->
```oro
use num

set Small = set { x ∈ F64 : -1e10 <= x && x <= 1e10 }

export fn area(w ∈ Small, h ∈ Small) (num.F32) {
    round(num.F32, round(F64, w * h))
}
```

<!-- gen go docs/book/code/floats/area.oro -->
```go
func FloatsArea(v0 float64, v1 float64) float64 {
    return (float64(float32((float64(v0 * v1)))))
}
```

In C that is `(float)(w * h)`, and the two roundings are there too. Nobody sees them.

**Where a float is thirty-two bits.** In a computation it is held in a double, since that
costs nothing and loses nothing. It is narrowed to its four bytes where somebody else's
format says so: an argument of a C function, a field of a C struct, and a table of them on
Windows, which takes four bytes an entry ([§14.6](tables.md#functions-over-tables)). The first two are [chapter 27](c.md)'s.

---

## 9.12 Which one to use

| | decimals, `D(k, lo..hi)` | doubles, `F64` |
|---|---|---|
| held as | an integer numerator; the denominator is known when compiling | 53 bits and an exponent, in one machine register |
| `+ - *` | exact | written under a rounding |
| `0.1` | is one tenth | must be rounded; the nearest double is not one tenth |
| grows when multiplied | yes: denominators multiply, until you round | no: always 53 bits |
| range | what the word holds | from about 10⁻³⁰⁸ to 10³⁰⁸ |
| rounding modes | seven | to the nearest |
| use for | money, counts with fractions, rates, anything a person typed | measurements, geometry, signal processing, statistics |

The rule of thumb: if the values were *written by someone* (a price list, a tax table), they
are decimals and people will notice a wrong cent. If they were *measured* (a sensor, a
position), they were never exact, and doubles give sixteen digits where the sensor gave four.

And `num.F32`? Use it when somebody else's format says so: a C library, a file of samples, a
graphics card. Seven digits are few, and they are the choice of whoever made the format.

---

## 9.13 What other languages do

| | Oroboros | C, Java, JavaScript, Python | Go |
|---|---|---|---|
| the literal `0.1` | one tenth | the double nearest to one tenth | one tenth as a constant; a double once stored in a variable |
| `0.1 + 0.2 == 0.3` | true | false | true for constants, false for variables |
| mixing an integer and a fraction | allowed; integers are numbers | converted silently to a double | a compile error without a conversion |
| `1 / 3` on non-integers | written `÷`, and it is one third | 0.3333333333333333, silently | 0.3333333333333333, silently |
| exact decimals | the default | a library: `BigDecimal`, `decimal.Decimal`; allocated objects, slower | a library |
| rounding a half | you say; ties-to-even by default | differs by language and by function | away from zero (`math.Round`) |
| overflow of a double | must be proven impossible | becomes infinity | becomes infinity |
| `float` | a set inside the doubles; a value enters it by a `round` that is written | a type; a double given for one is narrowed silently | a type, `float32`; a conversion is written, its rounding is not |
| 0 ÷ 0 | the divisor must be proven nonzero | NaN, which is not equal to itself | NaN |

Three notes on that table.

Go's constants are the nearest relative: Go computes constant expressions exactly, so
`0.1 + 0.2 == 0.3` is true there too, until the values are stored in variables. This language
extends that idea from constants to every value whose denominator it can track.

"Differs by function" is literal. Python's `round(2.5)` is 2 (ties to even) and JavaScript's
`Math.round(2.5)` is 3; `Math.round(-2.5)` is −2 (a half goes *up*, toward +∞), where C's
`round(-2.5)` is −3 (away from zero). Four functions called "round", three rules.

Java's `BigDecimal` is a library of decimals and not of fractions: `new BigDecimal(1).divide(new
BigDecimal(3))` throws an exception, "non-terminating decimal expansion", unless you pass a
rounding mode. Here one third is a number like any other.

---

## What to remember

- **A numeral with a point is exactly that number.** The numbers are the fractions of two
  integers; the compiler calls the set N. The integers and the decimals are among them.
- **`+`, `-`, `*`, `÷`, `==`, `<` are exact.** Grouping does not matter, ten tenths are one.
- **`/`, `%`, `mod` and the bit operations are for integers only.** `round(Int, e)` goes from
  a number to an integer.
- **Division is `÷`** (typed `\div`), and 1 ÷ 3 is one third. Its divisor is
  proven not 0. Where the compiler knows what the fraction is over, it is held as one integer;
  where that is data, as two integers of any size, and reported.
- **`round(S, e, mode)` is the one operation that loses anything.** `S` is a grid cut to an
  interval: `Int`, a range, `fixed(d, lo..hi)` (an integer over d), `D(k, lo..hi)` (k places), or `F64`.
- **Six modes**: `'down`, `'up`, `'zero`, `'away`, `'nearest` (the default; a tie goes to the
  even mark), `'half_away` (a tie goes away from zero). A seventh, `'sat`, clamps to the set's
  ends.
- **The result must be proven inside `S`**, except with `'sat`.
- **`a / b` is `round(Int, a ÷ b, 'zero)`.**
- **Where the `round` stands is part of the program**: tax per line and tax on the total are
  different programs.
- **A number is held as an integer numerator** over a denominator fixed when compiling. The
  numerator is an integer like any other, held where [chapter 7](integers.md) says integers are.
- **A double is m × 2ᵉ with 53 bits of m; `F64` is the set of them.** 0.1 is not in it.
- **`float(2, p, emin, emax)` is a format, and a set.** `F64` is `float(2, 53, -1022, 1023)`, and
  C's `float` is `num.F32`, `float(2, 24, -126, 127)`. A float is a double, held as one, and
  rounded onto by the double's operation and a narrowing.
- **`round(F64) { … }` is IEEE arithmetic**: every operation inside is rounded to the nearest
  double. Outside the block nothing is.
- **`double.decimal(x)` is a double's text**: the shortest decimal that rounds back to it, the
  same on every target. `0.30000000000000004` is that for 0.1 + 0.2 in doubles. **`double.read(s)`**
  is the way back ([§11.7](data.md#something-or-nothing)): the nearest double, or nothing for a text that says no number.
- **An integer beside a double is that integer as a double**, where it is within ±2⁵³; past that
  it is refused.
- **No NaN, no infinity, no −0.** Overflow and a zero divisor are things to prove.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A format that is not inside `F64`**: decimal floating point, `float(10, 16, -383, 384)`, and
  the 128-bit binary format. Each is refused. A format inside `F64` is a set and can be rounded
  onto, and only C's `float` has a place where it is stored at its own width.
- **A literal in another base**: `num.base` makes a number from its digits in any base ([§9.4](#division)),
  and there is no way to write one as a literal, such as a binary or hexadecimal fraction.
- **A number with a point in a map, or in a cell that a host writes**: it lives in bindings,
  parameters, a `var` and a table ([§14.6](tables.md#functions-over-tables)).
- **`sqrt`, a fused multiply-add, and the directed rounding modes onto `F64`**: only rounding to
  the nearest is realized on every target.
- **A sum or a dot product rounded once**, exactly: the terms can be held exactly, and the single
  correct rounding at the end is not an operation yet.

The decisions behind the chapter, each with what was rejected: a number is exact and `round` is
the one place precision is lost
([ADR 0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md));
the numbers are the fractions, `÷` is exact, and `fixed` names a grid
([0188](../decisions/0188-the-numeric-sort-is-the-field-q.md), with
[bases-research.md](../bases-research.md) for why a number has no base); a double is written
as its shortest decimal ([0274](../decisions/0274-a-double-is-written-as-its-shortest-decimal.md));
a format within `F64` is a set, held as a double and narrowed where it is stored
([0291](../decisions/0291-a-format-within-f64-is-a-set-held-as-a-double.md)).
The specification is
[spec/numbers.md](../spec/numbers.md).

That a set of numbers declared as a result is a claim like a range, and that a float's
negative is a float, are measured in
[numbersets-2026-12-25](../../gauntlet/results/numbersets-2026-12-25.md); findings 376 and
378 to 382 in the [index](README.md) were the float's, and are mended.
The decimal formats came with IEEE 754-2008. That the first C computed every `float` in double precision
is B. Kernighan and D. Ritchie, *The C Programming Language*, 1978, appendix A; that rounding
twice is harmless for the four operations is S. Figueroa, "When is double rounding
innocuous?", *SIGNUM Newsletter* 30(3), 1995.

---

Next: [chapter 10](text.md), Text. What a string is made of, and why its length is a harder question than
it looks.

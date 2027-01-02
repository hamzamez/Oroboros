# 7. Numbers with a point

The last two chapters were about whole numbers: an integer is an integer, and a claim about
one is proven or refused. Prices, rates, averages and measurements are not whole.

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


## 7.1 The sum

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
down and one went up, and [§7.6](#why-would-anyone-round-a-half-to-the-even-side) says why.

---

## 7.2 Which numbers these are

A numeral with a point is a whole number and a place for the point: 12.5 is 125 with the point
moved one place left, 0.0825 is 825 with the point moved four.

```
 12.5    =   125 / 10
 0.0825  =   825 / 10000
 7       =     7 / 1
```

So every such number is **an integer divided by a power of ten**. Call the integer the
**numerator** and the count of places the **scale**. These are the numbers a program can
write. Dividing them makes more ([§7.4](#division)), and the whole set, every fraction of two integers, is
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

## 7.3 Integers are numbers; numbers are not all integers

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

The operations of chapters [5](integers.md) and [38](bits.md) that only make sense on integers stay on integers: `/`,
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

`/` is the integer quotient of [chapter 5](integers.md), the one where `7 / 2` is 3. It has no meaning on
3.5. What you wanted is the next section.

---

## 7.4 Division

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

A power with a negative exponent is a division too: `2^-3` is 1 ÷ 2³, an eighth. An integer it
is not, which is why [chapter 5](integers.md) refused a negative exponent; among numbers it is as exact as
any other.

<!-- file docs/book/code/numbers/negative-power.oro -->
```oro
use io
use num

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_line(num.decimal(2^-3, 3))
    io.print_line(num.decimal(10^-2 * 250, 1))
    io.print_int(bit(2^-1 + 2^-1 == 1))
}
```

<!-- run go docs/book/code/numbers/negative-power.oro -->
```
0.125
2.5
1
```

`10^-2` is a hundredth, and two halves are one. Both sides of the `^` must be known while
compiling: in a set's end, in a claim, in a literal sum like these.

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

## 7.5 Rounding: a grid and a direction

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

That also explains [§7.1](#the-sum)'s pair: `num.decimal(x, 0)` rounds to the nearest with ties to even, so
12.5 printed 12 and 13.5 printed 14.

---

## 7.6 Why would anyone round a half to the even side?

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

## 7.7 A rounding must land in its set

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

5.5 is on the grid of hundredths and is not between 0 and 1. This is [chapter 5](integers.md)'s rule again: a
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

## 7.8 Integer division was a rounding all along

[Chapter 5](integers.md) said `7 / 2` is 3 and called it "the quotient, rounded toward zero". Now that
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

[Chapter 38](bits.md) met the same thing from another side: `a >> 1` halves and rounds *down*, so
`-7 >> 1` is −4 where `-7 / 2` is −3. Two operations, one real quotient, two modes. Languages
disagree about integer division of negative numbers (Python floors, C truncates) because each
picked one mode and gave it the only symbol.

---

## 7.9 Where you round is part of the program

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
[§7.6](#why-would-anyone-round-a-half-to-the-even-side)'s rule for ties is there to make that true even of the halves.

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

One arm of the loop is there for the compiler. `off_the_board` is [§7.7](#a-rounding-must-land-in-its-set)'s rule: a rounding must
land in its set, and nothing else in the loop says an index stays between 0 and 10,000. Without
that arm the program is refused. With it the program stops if an index leaves the board, and
each `round` is proven inside its set. Nobody had asked the Exchange's program where its index
could go.

The four changes stand in a table, `array { … }`, and `moves[trade % 4]` reads one of them.
[Chapter 14](tables.md) is about tables, and [§15.1](table-work.md#functions-over-tables) says how one of numbers with a point is held.

---

## 7.10 A double, in one page

Exact numbers have a price: a denominator that grows when numbers are multiplied, until a
`round` cuts it. For a sum of prices that is what you want. For a million measurements it is not,
and every processor has a second arithmetic built in for that work. Its numbers are the
**doubles**, and `F64` is the set of them: the numbers that fit in 53 binary digits and an
exponent. They are numbers like any other here, so the way to one is the way to any set, a
rounding:

<!-- file docs/book/code/doubles/one-page.oro -->
```oro
use double
use io

fn average(a ∈ 0..1000, b ∈ 0..1000, c ∈ 0..1000) (F64) {
    round(F64, (a + b + c) ÷ 3)
}

export fn main() {
    io.print_line(double.decimal(average(1, 2, 2)))
    io.print_line(double.decimal(round(F64, 0.1)))
    io.print_line(double.decimal(round(F64) { 0.1 + 0.2 }))
}
```

<!-- run go docs/book/code/doubles/one-page.oro -->
```
1.6666666666666667
0.1
0.30000000000000004
```

- **`round(F64, x)` is the double nearest to `x`.** Five thirds is no double, and the nearest
  one prints as sixteen digits. One tenth is no double either; the nearest one prints as `0.1`,
  because `double.decimal` gives the shortest text that names it.
- **`round(F64) { … }` rounds after every operation inside the braces**, which is the arithmetic
  of the processor and of every other language. The chapter's opening line is the last line
  here: it is the nearest double to the sum of the two nearest doubles, and that is not the
  nearest double to three tenths.
- **A double is not written without a rounding.** `0.1` alone is one tenth, exactly.

That is all this part of the book needs of doubles. What a double is made of, what it may not
do, and how its text is found are [chapter 40](doubles.md) and [chapter 41](double-text.md).

## 7.11 Which one to use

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
- **A double is a number too**: `round(F64, x)` is the nearest one, and `F64` is their set.
  Decimals are for what somebody wrote down, doubles for what was measured.

## Exercises

1. A bill of 47.50 is shared by three people. Print one share, rounded down to the cent, and
   what is left over when three shares are paid.
2. Print whether three thirds are one.

### Answers

<!-- file docs/book/code/numbers/ex-bill.oro -->
```oro
use io
use num

fn share(bill) { round(D(2, 0..10^6), bill ÷ 3, 'down) }

export fn main() {
    io.print_line(num.decimal(share(47.50), 2))
    io.print_line(num.decimal(47.50 - 3 * share(47.50), 2))
}
```

<!-- run go docs/book/code/numbers/ex-bill.oro -->
```
15.83
0.01
```

A third of 47.50 is 15.8333…, which nobody can pay. Rounded down it is 15.83, three of them are
47.49, and the cent left over is exact: nothing was lost that the program did not say.

<!-- file docs/book/code/numbers/ex-thirds.oro -->
```oro
use io

export fn main() {
    io.print_line(if 1 ÷ 3 + 1 ÷ 3 + 1 ÷ 3 == 1 { "one" } else { "not one" })
}
```

<!-- run go docs/book/code/numbers/ex-thirds.oro -->
```
one
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#numbers-with-a-point). What other languages do about it is in [Coming from another language](languages.md#numbers-with-a-point).

Next: [chapter 9](loop.md), `loop`: doing a thing many times, and saying how it ends.

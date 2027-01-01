# 37. A double's text, and C's float

[Chapter 36](doubles.md) compared doubles with exact numerals and printed none. This chapter prints
one, which took the world until 2022 to do well, and then meets the double's narrower relative.

The examples are in [code/doubles/](code/doubles/) and [code/floats/](code/floats/).
`go run docs/book/check.go docs/book/double-text.md` re-runs every block.

## 37.1 A double's text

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
and finds the digits by integer arithmetic, [chapter 5](integers.md)'s and [chapter 35](bits.md)'s, and the note says
every one of its 96 operations was proven to stay in its word. No double is rounded on the
way, so there is nothing to get slightly wrong.

The way back, from a text to the double nearest the number it says, is `double.read`. A text
may say no number at all, and what a function answers then is [chapter 11](data.md)'s ([§12.1](option.md#something-or-nothing)), where it is
shown.

A double the *host* computed is another matter. Go's `math.Sqrt` may answer NaN, which this
section said is no element of `F64`. [Chapter 48](targets.md) shows how such a value becomes one.

## 37.2 A narrower grid: C's `float`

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
does, and you have met it: `D(k, lo..hi)`, [§7.4](numbers.md#division)'s set of numbers with k places.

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
nearest to a third has 53 digits, and a float has 24. A declared result is a claim ([§6.5](refusals.md#a-header-carries-claims)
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
Windows, which takes four bytes an entry ([§15.1](table-work.md#functions-over-tables)). The first two are [chapter 51](c.md)'s.

---

And `num.F32`? Use it when somebody else's format says so: a C library, a file of samples, a
graphics card. Seven digits are few, and they are the choice of whoever made the format.

## What to remember

- **`float(2, p, emin, emax)` is a format, and a set.** `F64` is `float(2, 53, -1022, 1023)`, and
  C's `float` is `num.F32`, `float(2, 24, -126, 127)`. A float is a double, held as one, and
  rounded onto by the double's operation and a narrowing.
- **`double.decimal(x)` is a double's text**: the shortest decimal that rounds back to it, the
  same on every target. `0.30000000000000004` is that for 0.1 + 0.2 in doubles. **`double.read(s)`**
  is the way back ([§12.1](option.md#something-or-nothing)): the nearest double, or nothing for a text that says no number.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#numbers-with-a-point).

Next: [chapter 8](text.md), Text. What a string is made of, and why its length is a harder question than
it looks.

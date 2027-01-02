# 40. Doubles

[Chapter 7](numbers.md) said that a number with a point is exactly the number written, and met
doubles in one page. This chapter is the rest: how the machine holds an exact number, what a
double is, what the processor's arithmetic does, and what a double may not do.

The examples are in [code/numbers/](code/numbers/) and [code/doubles/](code/doubles/).
`go run docs/book/check.go docs/book/doubles.md` re-runs every block.

## 40.1 How a machine holds 12.50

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
[§7.2](numbers.md#which-numbers-these-are)'s school arithmetic:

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
7, [§5.2](integers.md#division-and-what-is-left-over)).

### The numerators and the machine's readings

A numerator is an integer, so everything [chapter 5](integers.md) said about integers applies to it. Each
operation on numerators is held in the first of the machine's readings that holds it, the word, the
unsigned word or the double word, and past them as the integer itself ([chapter 5](integers.md), [§37.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug)):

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
note: small: 3 operation(s) past every word and the double word, held exactly: line 2: n * m; n * m * 0.0825; n * m * 0.0825 * 0.0825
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

## 40.2 Doubles

Exact decimals are right for money, quantities, rates: anything a person wrote down. They are
the wrong tool for a physics simulation, a sound filter or a neural network. Those multiply
millions of measured values, the denominator would grow without end, and the inputs were only
accurate to a few digits anyway. For that work every processor has a second kind of
arithmetic built in, standardized in 1985 as IEEE 754. Its common format is the **double**.

Here is what a double is, in this chapter's terms. **A double is a number of the form
m × 2ᵉ, where m is an integer of at most 53 bits** and e is between about −1074 and 971. It
is [chapter 38](bits.md)'s binary numeral with a binary point that may sit anywhere. Compare:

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
   goes to the even one. This is the 2⁵³ of [chapter 5](integers.md), where JavaScript's word ended.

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

## 40.3 IEEE arithmetic is "round after every operation"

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
invisible. Outside the block the same literals are exact ([§7.2](numbers.md#which-numbers-these-are)'s `laws.oro` printed 1 for the
same grouping test). The block's braces show you exactly which operations are approximate.

## 40.4 Doubles at run time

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

Refused, and for [§7.7](numbers.md#a-rounding-must-land-in-its-set)'s reason: a rounding must land in its set. `F64` has a largest element,
about 1.8 × 10³⁰⁸. Add two doubles near it and the sum is past the end. IEEE's answer is a
special value called infinity. This language has no infinity: `F64` is a set of numbers, and
infinity is not a number. So the sum must be proven to fit, and the message says how.

Say how large the inputs really are. `set { x ∈ S : φ }` is the elements of S for which φ holds, as in
mathematics ([chapter 46](proofs.md) has more of it):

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

## 40.5 Comparing a double with a decimal is exact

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

## 40.6 An integer becomes a double when it is one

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

## 40.7 What doubles may not do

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
true and the laws of [chapter 4](choice.md) survive.

That is what `+ 0.0` does at the end of `dot2`. Whoever calls it from Go may give it negative zeros,
and the sum of two is a third. Adding 0 makes it the one zero and leaves every other number as it is.

## 40.8 A rounding around a loop's turn

The braces of a rounding ([§40.2](#doubles)) may hold an `again` too, where they are the last thing the arm
does. As with an `if`, nothing may wait for their value:

<!-- file docs/book/code/loop/no-round-waits.oro.txt -->
```oro
export fn halves(n ∈ 0..99) (F64) {
    loop i = 0, s = 0.0 {
        i >= n -> s
        else -> 1 + round(F64) { again(i + 1, s * 0.5 + 1) }
    }
}
```

<!-- gen go docs/book/code/loop/no-round-waits.oro.txt -->
```
oro: docs/book/code/loop/no-round-waits.oro.txt: line 4: round(S) { … } is a value, so its body does not jump: write the `again` outside it
```

Without the `1 +` the braces are the arm's end. They round each operation written inside them, and
what an `again` hands on is written inside them:

<!-- file docs/book/code/loop/halves.oro -->
```oro
use double
use io

// n rounds of: half of it, and 1
fn halves(n ∈ 0..99) (F64) {
    loop i = 0, s = 0.0 {
        i >= n -> s
        else -> round(F64) { again(i + 1, s * 0.5 + 1) }
    }
}

export fn main() {
    io.print_line(double.decimal(halves(1)))
    io.print_line(double.decimal(halves(4)))
    io.print_line(double.decimal(halves(50)))
    io.print_line(double.decimal(halves(99)))
}
```

<!-- run go docs/book/code/loop/halves.oro -->
```
1
1.875
1.9999999999999982
2
```

`s * 0.5 + 1` is rounded twice, once at the `*` and once at the `+`, and `i + 1` not at all, being a whole
number. The sum never reaches 2. The double nearest to it does, after 54 rounds.

## What to remember

- **A number is held as an integer numerator** over a denominator fixed when compiling. The
  numerator is an integer like any other, held where [chapter 5](integers.md) says integers are.
- **A double is m × 2ᵉ with 53 bits of m; `F64` is the set of them.** 0.1 is not in it.
- **`round(F64) { … }` is IEEE arithmetic**: every operation inside is rounded to the nearest
  double. Outside the block nothing is.
- **An integer beside a double is that integer as a double**, where it is within ±2⁵³; past that
  it is refused.
- **No NaN, no infinity, no −0.** Overflow and a zero divisor are things to prove.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#numbers-with-a-point).

Next: [chapter 41](double-text.md), a double's text, and C's `float`.

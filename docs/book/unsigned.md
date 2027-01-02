# 37. The other half of the word

A word has 2⁶⁴ states, and read as a signed number half of them are negative. This chapter is
about the other reading, what the compiler does when an intermediate value fits neither, and the
most famous one-line bug in computing, which this language cannot express.

The examples are in [code/integers/](code/integers/), compiled for real targets, mostly Go.
`go run docs/book/check.go docs/book/unsigned.md` re-runs every block.

## 37.1 The other half of the word, and a famous bug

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
square one bit set. (`loop` is [chapter 9](loop.md)'s; read it here as *start with these three values, and
while the square is on the board, go round with the next three*.) Counting one square further is
the subject of [§36.3](word.md#above-the-word).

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
note: volume: 2 operation(s) past every word and the double word, held exactly: line 1: a * b; a * b * c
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
respect it ([chapter 38](bits.md) shows why, at *why the machine may wrap early*). Division and comparison do not:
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

**How the compiler finds the third step.** [§36.1](word.md#how-the-compiler-knows-intervals)'s intervals give each value a box, and a box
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

## What to remember

- **The compiler chooses the representation**: signed word, unsigned word, double word, or the target's big
  integer, by what it proves. Over naturals `(lo + hi) / 2` is computed in the unsigned word; over
  signed words in the **double word**, two digits h·2⁶⁴ + l holding every integer below 2¹²⁷, which
  removes the midpoint's, the comparator's and the overflow test's bugs; past it, the integer itself,
  each such operation named by a note (`-words` refuses it instead). On JavaScript the unsigned word
  is two 32-bit halves where they compute every operation on a value, and a `BigInt` where not. `lo + (hi - lo) / 2` under `where lo <= hi` is proven in the words
  (0 ≤ ⌊(hi − lo)/2⌋ ≤ hi − lo), as fast as the double word and never slower than a big integer.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#integers).

Next: [chapter 38](bits.md), Bits. The same integers, looked at as the machine holds them: `&`, `|`, `⊕`,
shifts, and arithmetic that wraps on purpose.

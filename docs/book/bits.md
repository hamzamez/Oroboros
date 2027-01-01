# 38. Bits

[Chapter 5](integers.md) said an integer is an integer, and spent its length keeping the
machine out of the picture: the word was a place an answer either fits or does not. But a great
deal of real programming is *about* the machine's picture. A colour is three bytes packed in
one number. A file's permissions are three switches. A checksum is arithmetic that throws the
high digits away on purpose.

So the question of this chapter is: **if an integer is not a row of 64 bits, what do `&`, `|`,
shifts, and arithmetic that wraps mean?**

The answer is two sentences.

> **The bits are the integer's own**: every integer has a binary numeral, and the bit operations
> work on that numeral, however long it is.
>
> **Wrapping is an operation you write**, `mod 2ⁿ`, and never something that happens to you.

Along the way: positional notation, Boole's algebra again (now sixty-four copies at once), how
a machine writes a negative number, sets as integers, the circuit that adds, clock arithmetic,
and a hash function used in real systems, in one line.

The examples are in [code/bits/](code/bits/). `go run docs/book/check.go docs/book/bits.md`
re-runs every block.


## 38.1 An integer, written in twos

You write numbers in base ten: 305 means 3 hundreds, 0 tens and 5 ones, and the places are
powers of ten. The same number can be written with any base. In base two the places are powers
of two and the only digits are 0 and 1:

```
 13  =  8 + 4 + 0 + 1  =  1·2³ + 1·2² + 0·2¹ + 1·2⁰  =  1101 in base two
```

A digit of a base-two numeral is a **bit** (*binary digit*). Bits are numbered from the right,
starting at 0: bit 0 of 13 is 1, bit 1 is 0, bits 2 and 3 are 1.

Nothing here is about computers. Thirteen pebbles are thirteen pebbles whether you write
"13", "XIII" or "1101". Machines use base two because a wire that is on or off is easy to build
and a wire with ten distinguishable levels is not.

The language has no base-two literal. It has base sixteen, **hexadecimal**, which is base two
with the bits read four at a time:

| hex digit | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | A | B | C | D | E | F |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| bits | 0000 | 0001 | 0010 | 0011 | 0100 | 0101 | 0110 | 0111 | 1000 | 1001 | 1010 | 1011 | 1100 | 1101 | 1110 | 1111 |

So `0xD` is 1101, `0xFF` is 1111 1111, eight ones, and `0x3C` is 0011 1100. Reading hex is
reading bits.

<!-- file docs/book/code/bits/binary.oro -->
```oro
use io

export fn main() {
    io.print_int(0xD)
    io.print_int(8 + 4 + 1)
    io.print_int(2^3 + 2^2 + 2^0)
    io.print_int(0xFF)
    io.print_int(2^8 - 1)
    io.print_int(0x100)
    io.print_int(0xFFFFFFFF)
    io.print_int(2^32 - 1)
}
```

<!-- run go docs/book/code/bits/binary.oro -->
```
13
13
13
255
255
256
4294967295
4294967295
```

Two facts worth carrying in your head, both visible above:

- **n ones in a row is 2ⁿ − 1.** `0xFF` is 2⁸ − 1, `0xFFFFFFFF` is 2³² − 1. (In base ten: 999 is
  10³ − 1.)
- **A 1 followed by n zeros is 2ⁿ.** `0x100` is 2⁸.

## 38.2 Three operations, one position at a time

Take two numerals and line them up. Three operations combine them **column by column**, each
column on its own, with no carry from one to the next:

| | name | a column of the result is 1 when | |
|---|---|---|---|
| `a & b` | and | both bits are 1 | |
| `a \| b` | or | at least one bit is 1 | |
| `a ⊕ b` | exclusive or, "xor" | exactly one bit is 1: the bits differ | typed `\oplus` |

```
      1100   (12)          1100   (12)          1100   (12)
    & 1010   (10)        | 1010   (10)        ⊕ 1010   (10)
    ------               ------               ------
      1000   (8)           1110   (14)          0110   (6)
```

<!-- file docs/book/code/bits/ops.oro -->
```oro
use io

export fn main() {
    io.print_int(12 & 10)
    io.print_int(12 | 10)
    io.print_int(12 ⊕ 10)
    io.print_int(12 \oplus 10)
    io.print_int(0xF0 & 0x3C)
    io.print_int(0xF0 | 0x3C)
    io.print_int(0xF0 ⊕ 0x3C)
}
```

<!-- run go docs/book/code/bits/ops.oro -->
```
8
14
6
6
48
252
204
```

<!-- run browser docs/book/code/bits/ops.oro -->
```
8
14
6
6
48
252
204
```

- `⊕` is the mathematician's symbol for this operation. If your keyboard has no `⊕`, type
  `\oplus`; the two are the same token.
- **`^` is not xor.** In C, Java, Go and JavaScript it is. Here `^` is a power ([§5.1](integers.md#writing-one)), because
  that is what it means on paper, and `2^32` appears in programs far more often than an
  exclusive or does.
- Check the last three by reading the hex: `F0` is 1111 0000, `3C` is 0011 1100. And: 0011 0000,
  which is `0x30`, 48. Or: 1111 1100, `0xFC`, 252. Xor: 1100 1100, `0xCC`, 204.

**This is [chapter 4](choice.md)'s algebra.** A bit is a `Bool` written 0 and 1. `&` on one column is `&&`,
`|` is `||`, and `⊕` is "differs", `!=` on booleans. A 64-bit `&` is sixty-four `&&`s computed
at once, by one machine instruction. George Boole wrote the algebra down in 1854; in 1937
Claude Shannon's master's thesis observed that circuits of switches obey it, and that is the
reason a computer is built out of it.

So every law of [chapter 4](choice.md) holds here, and a few new ones for `⊕`:

<!-- file docs/book/code/bits/laws.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    a = 0xCAFE
    b = 0xBEEF
    io.print_int(bit(a & b == b & a))
    io.print_int(bit(a | a == a))
    io.print_int(bit(a & 0 == 0))
    io.print_int(bit(a | 0 == a))
    io.print_int(bit(a ⊕ 0 == a))
    io.print_int(bit(a ⊕ a == 0))
    io.print_int(bit(a ⊕ b ⊕ b == a))
    io.print_int(bit(a + b == (a ⊕ b) + 2 * (a & b)))
    io.print_int(bit(a | b == (a ⊕ b) + (a & b)))
}
```

<!-- run go docs/book/code/bits/laws.oro -->
```
1
1
1
1
1
1
1
1
1
```

(`bit` turns a `Bool` into 0 or 1 so it can be printed; it is the only helper in the chapter.)

- `a ⊕ a == 0` and `a ⊕ 0 == a`: xor-ing with something twice undoes it. `a ⊕ b ⊕ b` is `a`.
  Every cipher that scrambles data with a key and unscrambles it with the same key leans on
  this line.
- **`a + b == (a ⊕ b) + 2 * (a & b)`** is how a machine adds. In one column, 1 + 1 is 10 in base
  two: write 0, carry 1. The digit written is 1 exactly when the bits differ, which is `⊕`. The
  carry is 1 exactly when both are 1, which is `&`, and it belongs one column to the left,
  which is the `2 *`. An adder circuit is this identity in silicon, applied until no carries
  are left.

### How the operators group

<!-- file docs/book/code/bits/precedence.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

export fn main() {
    io.print_int(1 | 2 & 3)
    io.print_int(1 + 2 << 3)
    io.print_int(1 + (2 << 3))
    io.print_int(bit(6 & 3 == 2))
}
```

<!-- run go docs/book/code/bits/precedence.oro -->
```
3
17
17
1
```

- `&` and the shifts `<<` `>>` ([§38.4](#shifts)) group like `*`: they bind tighter than `|` and `⊕`, which
  group like `+`. So `1 | 2 & 3` is `1 | (2 & 3)`, and `1 + 2 << 3` is `1 + (2 << 3)`. The
  analogy is exact: `&` is the multiplication of single bits, and a shift is a multiplication.
- All of them bind tighter than a comparison, so `6 & 3 == 2` asks whether `6 & 3` is 2.
- **If you come from C, both of the last two lines are traps there.** C reads `1 + 2 << 3` as
  `(1 + 2) << 3`, which is 24, and `x & mask == 0` as `x & (mask == 0)`, a mistake its own
  designers regretted in print. The grouping here is Go's, which fixed both.

## 38.3 Negative numbers have infinitely many ones

What are the bits of −1?

Ask what −1 has to do: adding 1 to it must give 0. Try a numeral that is all ones, as far left
as you care to look:

```
      …1111 1111
    +          1
    ------------
      …0000 0000
```

1 + 1 is 10: write 0, carry 1. The carry meets the next 1: write 0, carry 1. And so on forever;
the carry runs off to the left and every column you can point at is 0. So **−1 is the numeral
that is ones all the way**. The same reasoning gives every negative number: −2 is `…1110`, −13
is `…1111 0011`.

That gives the rule. **Every integer's numeral is eventually constant to the left: zeros
forever for a number that is not negative, ones forever for one that is.** A word in a machine
stores the rightmost 64 columns of it, and the 64th tells you which kind you have. That
encoding is called *two's complement*, and it is usually taught as a trick about 64-bit
registers. It is simpler than that: it is what subtraction does to numerals when you let them
be as long as they like.

The fourth bit operation, `~a`, **not**, flips every column, all infinitely many:

<!-- file docs/book/code/bits/negative.oro -->
```oro
use io

export fn main() {
    io.print_int(~0)
    io.print_int(~12)
    io.print_int(~(-13))
    io.print_int(-1 & 0xFF)
    io.print_int(-256 & 0xFF)
    io.print_int(-2 & 7)
    io.print_int(-1 | 12)
    io.print_int(-1 ⊕ 12)
}
```

<!-- run go docs/book/code/bits/negative.oro -->
```
-1
-13
12
255
0
6
-1
-13
```

- `~0` flips zeros-forever into ones-forever: −1.
- **`~a` is `-a - 1`, for every integer.** `~12` is −13 and `~(-13)` is 12. The reason: `a` and
  `~a` have a 1 in opposite columns, so `a + ~a` is all ones, which is −1.
- `-1 & 0xFF` keeps the low eight columns of all-ones: 255. `-256 & 0xFF` is 0, since −256 is
  `…1111 0000 0000`. `&` with a number that is not negative always gives a number that is not
  negative, because the zeros-forever of one side wins.
- `-1 | x` is −1 and `-1 ⊕ x` is `~x`: or-ing with all ones gives all ones, xor-ing flips
  everything.

None of these answers depends on a width. There is no "32-bit not" or "64-bit not" in the
language: `~12` is −13 on every target, as `12 + 1` is 13 on every target. (When you *want* the
32-bit complement, the one that turns `0x0000FFFF` into `0xFFFF0000`, you say so; [§39.2](wrap.md#the-complement-with-a-width-and-a-rotation).)

## 38.4 Shifts

`a << k` moves the numeral `k` places to the left, filling with zeros. `a >> k` moves it `k`
places to the right, and the bits that fall off the end are gone.

In base ten, moving a numeral one place left multiplies by ten: 305 becomes 3050. In base two it
multiplies by two. So:

> **`a << k` is `a · 2ᵏ`. `a >> k` is `a / 2ᵏ` rounded down.**

<!-- file docs/book/code/bits/shift.oro -->
```oro
use io

export fn main() {
    io.print_int(1 << 10)
    io.print_int(3 << 4)
    io.print_int(-3 << 4)
    io.print_int(1000 >> 3)
    io.print_int(1000 / 8)
    io.print_int(-7 >> 1)
    io.print_int(-7 / 2)
    io.print_int(5 >> 100)
    io.print_int(-5 >> 100)
}
```

<!-- run go docs/book/code/bits/shift.oro -->
```
1024
48
-48
125
125
-4
-3
0
-1
```

- `1 << 10` is 2¹⁰. `1 << k` is the number whose only 1 is bit `k`, and you will write it often.
- **`-7 >> 1` is −4, and `-7 / 2` is −3.** Both divide by two; they round differently. `/`
  rounds toward zero ([§5.2](integers.md#division-and-what-is-left-over)). `>>` rounds *down*, toward minus infinity, because dropping the
  last bit of `…1001` (−7) leaves `…100` (−4). For numbers that are not negative the two agree,
  as `1000 >> 3` and `1000 / 8` do.
- **A shift count has no upper limit.** `5 >> 100` is 0: move a numeral a hundred places right
  and nothing is left but its zeros-forever. `-5 >> 100` is −1, its ones-forever. In C a shift
  by 64 or more is undefined; in Java and on x86 the count is quietly reduced modulo 64, so
  `5 >> 100` is `5 >> 36`. Here it is the integer the definition gives, and the compiler emits
  what each machine needs to get it.

A shift count that might be negative has no meaning, so it is a precondition, like a divisor
that might be zero ([§6.2](refusals.md#dividing-by-zero)):

<!-- file docs/book/code/bits/no-count.oro -->
```oro
export fn scale(n ∈ 0..255, k ∈ -1..8) (Int) { n << k }
```

<!-- gen go docs/book/code/bits/no-count.oro -->
```
oro: scale, line 1: `<<` requires k >= 0, which does not follow here
  known: 0 <= k + 1, k <= 8
  false at: k = -1
  run at n = 0, k = -1: false there
```

All that is known of `k` is that `k + 1` is not negative, and that allows −1. And since `<<` is a
multiplication, it can leave the word like one:

<!-- file docs/book/code/bits/no-shift.oro -->
```oro
export fn scale(n ∈ 0..255, k ∈ 0..64) (-2^63..2^63-1) { n << k }
```

<!-- gen go docs/book/code/bits/no-shift.oro -->
```
oro: scale, line 1: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807; its result is [0, 4703919738795935662080]
```

255 · 2⁶⁴ is the number printed, and it does not fit the word the result claims. This is the bug
C calls "shifting into the sign bit", caught the way [chapter 5](integers.md) caught `square64`. (Claim `Int`
and the shift is exact, Go's `Lsh` on a `*big.Int`.) Say what the count can be, and it
compiles to the machine's shift and nothing else:

<!-- file docs/book/code/bits/scale.oro -->
```oro
export fn scale(n ∈ 0..255, k ∈ 0..8) (0..65280) { n << k }

export fn shrink(n ∈ -2^63..2^63-1, k ∈ 0..1000) (Int) { n >> k }
```

<!-- gen go docs/book/code/bits/scale.oro -->
```go
note: scale: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: shrink: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func BitsScale(v0 int, v1 int) int {
    return (v0 << v1)
}

func BitsShrink(v0 int, v1 int) int {
    return (v0 >> v1)
}
```

- The result's set `0..65280` (255 · 2⁸) was *proven*: the compiler multiplied the interval of
  `n` by the interval of 2ᵏ.
- `shrink` takes any word and any count up to a thousand, with nothing to prove: a right shift
  only makes a number smaller in size. Go's `>>` happens to give the mathematical answer for
  large counts, so that is all that is emitted.

## 38.5 A mask is a proof

[Chapter 5](integers.md)'s method was: every value has an interval, and every operation is checked against the
word. The bit operations fit that method unusually well, because several of them *bound* their
result no matter what goes in.

<!-- file docs/book/code/bits/facts.oro -->
```oro
set Word = -2^63..2^63-1

export fn low(n ∈ Word) (0..255) { n & 255 }

export fn low_mod(n ∈ Word) (0..255) { n mod 256 }

export fn top(n ∈ 0..2^32-1) (0..255) { n >> 24 }

export fn join(a ∈ 0..255, b ∈ 0..255) (0..255) { a | b }

export fn differ(a ∈ 0..255, b ∈ 0..255) (0..255) { a ⊕ b }
```

<!-- gen go docs/book/code/bits/facts.oro -->
```go
note: low: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: low-mod: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: top: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: join: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: differ: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func BitsLow(v0 int) int {
    return (v0 & 255)
}

func BitsLowMod(v0 int) int {
    return (v0 & 255)
}
…
```

Every declared result is a claim ([§6.5](refusals.md#a-header-carries-claims)), and all five were proven. The rules the compiler
used, each one something you can check on your fingers:

| operation | what is known about the result |
|---|---|
| `a & m`, with `m` not negative | between 0 and `m`, whatever `a` is |
| `a \| b`, `a ⊕ b`, neither negative | not negative, and below the next power of two above both |
| `~a` | `-a - 1`, so the interval is flipped and moved by one |
| `a >> k` | `a` divided by the interval of 2ᵏ, rounded down |
| `a << k` | `a` times the interval of 2ᵏ |
| `a mod m` | between 0 and `m − 1` |

- `low` takes **any** word, negative ones included, and its result is in `0..255` because `&`
  with 255 cannot produce a 1 above bit 7. An operation that keeps chosen bits and clears the
  rest is called a **mask**, and a mask is the cheapest proof in the language: one instruction
  that makes a value small.
- **`n mod 256` and `n & 255` are the same function**, on every integer, negative ones
  included: both keep the low eight bits. The compiler knows it. Look at `BitsLowMod`: you wrote
  a remainder and the machine does an and. This holds for every power of two, `n mod 2ᵏ` is
  `n & (2ᵏ − 1)`, and it is the hinge of [§39.1](wrap.md#wrapping-on-purpose).
- `top` shifts a 32-bit number right by 24: what is left is below 2⁸.

"Below the next power of two" is sharper than it may look. An or can exceed both of its
operands:

<!-- file docs/book/code/bits/no-join.oro -->
```oro
export fn join(a ∈ 0..200, b ∈ 0..200) (0..200) { a | b }
```

<!-- gen go docs/book/code/bits/no-join.oro -->
```
oro: join, line 1: the body does not establish 0 <= result && result <= 200; its result is [0, 255]
```

The refusal is right: `128 | 100` is 228. Two numbers up to 200 can light any of the low eight
bits between them, so 255 is the honest bound.

## 38.6 A set of small numbers is an integer

Here is the first place the bit operations earn their keep. Take a small universe, say three
things a user may do to a file: read it, write it, run it. Give each thing a bit. A *set* of
permissions is then one number, with a 1 in the column of every member:

```
    run write read
     0    1    1      =  3   the set {read, write}
     1    0    1      =  5   the set {read, run}
```

This is no classroom example. It is how Unix has stored a file's permissions since the early
1970s: nine bits, read, write and run for the owner, the owner's group and everyone else, which
is why `chmod 755` is written in octal, three bits to a digit, 7 being all three and 5 being read
and run. Chess programs do the same with the board: sixty-four squares, sixty-four bits, so "the
squares the white pawns stand on" is one word, and "the squares they attack" is that word shifted
and masked. The Soviet program Kaissa, world champion in 1974, was built on such *bitboards*, the first that was, and
most strong engines since have been.

The set operations of school are the bit operations of [§38.2](#three-operations-one-position-at-a-time):

| sets | bits |
|---|---|
| union, A ∪ B | `a \| b` |
| intersection, A ∩ B | `a & b` |
| everything not in A | `~a` |
| A without B | `a & ~b` |
| in exactly one of the two | `a ⊕ b` |
| the empty set | `0` |
| is x a member? | `a & x != 0` |

<!-- file docs/book/code/bits/flags.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

set Rights = 0..7

read = 1
write = 2
run = 4

fn may?(r ∈ Rights, what ∈ Rights) (Bool) { r & what != 0 }

fn grant(r ∈ Rights, what ∈ Rights) (Rights) { r | what }

fn revoke(r ∈ Rights, what ∈ Rights) (Rights) { r & ~what }

fn flip(r ∈ Rights, what ∈ Rights) (Rights) { r ⊕ what }

export fn main() {
    r = grant(read, write)
    io.print_int(r)
    io.print_int(bit(may?(r, write)))
    io.print_int(bit(may?(r, run)))
    io.print_int(grant(r, run))
    io.print_int(revoke(r, write))
    io.print_int(revoke(r, run))
    io.print_int(flip(r, read | run))
}
```

<!-- run go docs/book/code/bits/flags.oro -->
```
3
1
0
7
1
3
6
```

- The three constants are 1, 2 and 4: `1 << 0`, `1 << 1`, `1 << 2`. One bit each.
- `grant` is idempotent, `a | a == a`: granting a right twice is granting it once. `revoke` of
  a right not held changes nothing (the sixth line). Those are [§38.2](#three-operations-one-position-at-a-time)'s laws doing work.
- **`revoke` is `r & ~what`**, "and with everything except". `~what` is a negative number, ones
  forever to the left with holes where `what` has ones. That is fine: `r` has zeros forever, so
  the and is back in `0..7`, and the compiler proved the declared `Rights` from exactly that
  reasoning ([§38.5](#a-mask-is-a-proof)'s first row, read the other way round).
- `flip(r, read | run)` toggles two rights at once: 011 ⊕ 101 is 110, which is 6.

This is how Unix stores file permissions (the 7 in `chmod 755` is `read | write | run`), how
a network packet stores its options, and how a chess program stores which of 64 squares hold a
pawn: one word, 64 switches, and a set operation on all of them in one instruction.

A set written this way is also a claim you can state. `Rights` is `0..7`: three bits and no
more. A function that returns a `Rights` has been proven never to set a fourth.

## 38.7 Packing several numbers into one

The other everyday use: a number made of fields. A colour on a screen is three intensities,
red, green and blue, each from 0 to 255: each a byte, eight bits. Put the three side by side
and you have one 24-bit number, which is the `#3399FF` of a web page:

```
    bits 23..16    bits 15..8    bits 7..0
       red           green          blue
       0x33          0x99           0xFF
```

To build it, shift each field to its place and or them together. To take one out, shift it
down to the bottom and mask off what is above it.

<!-- file docs/book/code/bits/colour.oro -->
```oro
use io

set Byte = 0..255
set Colour = 0..2^24-1

fn rgb(r ∈ Byte, g ∈ Byte, b ∈ Byte) (Colour) { r << 16 | g << 8 | b }

fn red(c ∈ Colour) (Byte) { c >> 16 }

fn green(c ∈ Colour) (Byte) { c >> 8 & 255 }

fn blue(c ∈ Colour) (Byte) { c & 255 }

export fn main() {
    c = rgb(0x33, 0x99, 0xFF)
    io.print_int(c)
    io.print_int(red(c))
    io.print_int(green(c))
    io.print_int(blue(c))
}

export fn pack(r ∈ Byte, g ∈ Byte, b ∈ Byte) (Colour) { rgb(r, g, b) }

export fn middle(c ∈ Colour) (Byte) { green(c) }
```

<!-- run go docs/book/code/bits/colour.oro -->
```
3381759
51
153
255
```

<!-- gen go docs/book/code/bits/colour.oro -->
```go
…
func BitsMiddle(v0 int) int {
    return ((v0 >> 8) & 255)
}

func BitsPack(v0 int, v1 int, v2 int) int {
    return (((v0 << 16) | (v1 << 8)) | v2)
}
```

- 3381759 is `0x3399FF`. The three fields come back out as 51, 153 and 255, which are `0x33`,
  `0x99` and `0xFF`.
- `r << 16 | g << 8 | b` needs no parentheses: shifts bind tighter than `|` ([§38.2](#three-operations-one-position-at-a-time)).
- **Every set in the file was proven.** `rgb` returns a `Colour` because a byte shifted left by
  16 is below 2²⁴ and an or of numbers below 2²⁴ is below 2²⁴. `red` returns a `Byte` because a
  `Colour` shifted right by 16 is below 2⁸. `green` because of its mask.
- `red` has no mask and `green` has one. Delete `green`'s and the compiler refuses it: `c >> 8`
  of a 24-bit number is 16 bits, not 8. In C the unmasked version compiles and returns red and
  green glued together. You do not have to remember which fields need the mask, since the set
  on the result asks the question for you.
- Here `|` could have been `+`: the three fields share no column, so nothing carries. That is
  [§38.2](#three-operations-one-position-at-a-time)'s identity `a | b == (a ⊕ b) + (a & b)` with `a & b` equal to 0. Writing `|` says what
  you mean.

## What to remember

- **Every integer has a binary numeral**, zeros forever to the left if it is not negative, ones
  forever if it is. Hexadecimal is that numeral read four bits at a time. n ones is 2ⁿ − 1.
- **`&`, `|`, `⊕` work column by column**: both, either, differ. `⊕` is typed `\oplus`; `^` is
  a power. They are [chapter 4](choice.md)'s `&&`, `||`, `!=`, on every bit at once.
- **`~a` is `-a - 1`**, with no width. −1 is all ones.
- **`a << k` is `a · 2ᵏ`; `a >> k` is `a / 2ᵏ` rounded down** (where `/` rounds toward zero).
  The count must be proven not negative; it has no upper limit. `<<` can leave the word, like
  any multiplication.
- **`& << >>` group like `*`; `| ⊕` like `+`**; all tighter than comparisons.
- **A mask is a proof**: `x & m` is in `0..m`. `x mod 2ᵏ` is `x & (2ᵏ − 1)`, and compiles to it.
- **A set of small numbers is an integer**: union `|`, intersection `&`, without `& ~`, toggle
  `⊕`, member `& x != 0`.
- **Fields are packed with `<<` and `|`, and unpacked with `>>` and `&`**; the result's set
  tells you when a mask is missing.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#bits). What other languages do about it is in [Coming from another language](languages.md#bits).

Next: [chapter 39](wrap.md), Wrapping, on purpose.

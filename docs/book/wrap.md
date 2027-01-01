# 39. Wrapping, on purpose

An integer is an integer, and the machine's word is a place an answer either fits or does not.
But a checksum is arithmetic that throws the high digits away on purpose, and so is a hash and a
random-number generator. This chapter is about saying that: wrapping written where it is meant,
what the machine may then do early, and the tricks that lean on a number's bits.

The examples are in [code/bits/](code/bits/). `go run docs/book/check.go docs/book/wrap.md`
re-runs every block.

## 39.1 Wrapping, on purpose

Now the second sentence of the chapter. Some arithmetic is *supposed* to throw the high bits
away. A **hash function** takes some bytes and stirs them into one number, such that different
inputs nearly always give different numbers; hash tables, checksums and version-control systems
all stand on one. A widely used one, FNV-1a (Fowler, Noll and Vo, 1991), is a single line per
byte:

> start with h = 2166136261; for each byte b: h ← (h ⊕ b) · 16777619, **keeping the low 32 bits**.

Write the step without the last four words and the compiler says what [chapter 5](integers.md) taught it to
say:

<!-- file docs/book/code/bits/no-wrap.oro -->
```oro
set U32 = 0..2^32-1

export fn step(h ∈ U32, b ∈ 0..255) (U32) { (h ⊕ b) * 16777619 }
```

<!-- gen go docs/book/code/bits/no-wrap.oro -->
```
oro: step, line 3: the body does not establish 0 <= result && result <= 4294967295; its result is [0, 72059324892970605]
```

A 32-bit number times 16777619 is a 56-bit number; it is not in `U32`. In C, with `uint32_t`,
this line is the whole hash: the multiplication wraps and nobody writes anything. The wrapping
is real, the algorithm depends on it, and the source does not mention it.

Here you mention it. "Keeping the low 32 bits" is `mod 2^32` ([§38.5](bits.md#a-mask-is-a-proof)):

<!-- file docs/book/code/bits/wrap.oro -->
```oro
set U32 = 0..2^32-1

export fn step(h ∈ U32, b ∈ 0..255) (U32) { ((h ⊕ b) * 16777619) mod 2^32 }

export fn add32(a ∈ U32, b ∈ U32) (U32) { (a + b) mod 2^32 }

export fn sub32(a ∈ U32, b ∈ U32) (U32) { (a - b) mod 2^32 }
```

<!-- gen go docs/book/code/bits/wrap.oro -->
```go
note: add32: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
note: sub32: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func BitsAdd32(v0 int, v1 int) int {
    v2 := (v0 + v1)
    return (v2 & 4294967295)
}

func BitsStep(v0 int, v1 int) int {
    v2 := (v0 ^ v1)
    v4 := (v2 * 16777619)
    return (v4 & 4294967295)
}

func BitsSub32(v0 int, v1 int) int {
    v2 := (v0 - v1)
    return (v2 & 4294967295)
}
```

One xor, one multiply, one and. `mod 2^32` became `& 4294967295`, and there is no division
anywhere. `sub32` is worth a look: `a - b` may be negative, and `mod` of a negative number is
never negative ([§5.2](integers.md#division-and-what-is-left-over)), so `sub32(0, 1)` is 4294967295, which is what a 32-bit register would
hold. The mathematics and the machine agree because `mod` was defined to make them agree.

Hash the three letters `abc`, whose bytes are 97, 98 and 99. (Looping over the bytes of a real
string needs [chapter 9](loop.md); three steps can be written out.)

<!-- file docs/book/code/bits/hash.oro -->
```oro
use io

set U32 = 0..2^32-1

fn step(h ∈ U32, b ∈ 0..255) (U32) { ((h ⊕ b) * 16777619) mod 2^32 }

export fn main() {
    io.print_int(step(step(step(0x811C9DC5, 97), 98), 99))
}
```

<!-- run go docs/book/code/bits/hash.oro -->
```
440920331
```

<!-- run browser docs/book/code/bits/hash.oro -->
```
440920331
```

<!-- run windows docs/book/code/bits/hash.oro -->
```
440920331
```

440920331 is `0x1A47E90B`, the value every FNV-1a implementation in the world gives for `abc`.

### A famous bad idea, in one line

Wrapping makes hashes, and it makes random numbers, or things that pass for them. A *linear
congruential generator* multiplies its last number by a constant and keeps the low bits. IBM
shipped one called RANDU with its System/360 computers in the 1960s, and for a decade it was
the random-number generator of scientific computing:

> the next number is 65539 times the last, **keeping the low 31 bits**.

The multiplier was chosen because 65539 is 2¹⁶ + 3, so the multiplication was two shifts and an
addition on the machines of the day. It was a terrible choice, and the program below shows why.

<!-- file docs/book/code/bits/randu.oro -->
```oro
use io

// RANDU: the next number is 65539 times the last, keeping the low 31 bits.
fn randu(x ∈ 0..2^31-1) (0..2^31-1) { (65539 * x) mod 2^31 }

// What Marsaglia noticed: each number is fixed by the two before it.
fn predicted(a ∈ 0..2^31-1, b ∈ 0..2^31-1) (0..2^31-1) { (6 * b - 9 * a) mod 2^31 }

export fn main() {
    a = randu(1)
    b = randu(a)
    c = randu(b)
    d = randu(c)
    io.print_int(a)
    io.print_int(b)
    io.print_int(c)
    io.print_int(d)
    io.print_int(predicted(a, b))
    io.print_int(predicted(b, c))
}
```

<!-- run go docs/book/code/bits/randu.oro -->
```
65539
393225
1769499
7077969
1769499
7077969
```

The last two lines are the third and fourth numbers again, computed without the generator, from
the two numbers before each. Since 65539² is 6 · 65539 − 9 once the high bits are dropped, every
RANDU number is six times the last minus nine times the one before, mod 2³¹. Three numbers in a
row are therefore never independent: plotted as points in space, all of them lie on just fifteen
planes. George Marsaglia published that in 1968 under the title "Random numbers fall mainly in
the planes", Donald Knuth called RANDU "truly horrible", and an unknown number of simulations run
with it in the meantime had to be thought about again.

Here both functions say `mod 2^31` where the dropping happens, and both results are claimed to be
in `0..2^31-1` and proven so. The flaw is still there, since it is a flaw of the arithmetic, but
it is arithmetic you can see.

### Why the machine may wrap early

On Go the product above fitted in the 64-bit word, so the compiler multiplied honestly and
masked. JavaScript's word stops at 2⁵³, and a 56-bit product does not fit. By [chapter 5](integers.md)'s rule the
product would be held exactly, as a `BigInt`, and then cut down. Here is what happens instead:

<!-- gen browser docs/book/code/bits/wrap.oro -->
```javascript
…
export function bitsStep(v0, v1) {
    return ((((Math.imul(((v0 ^ v1)), 16777619)) & 4294967295) >>> 0));
}
…
```

`Math.imul` is JavaScript's multiplication *that wraps at 32 bits*. The compiler never computes
the 56-bit product. It computes a wrapped one, and the answer is the same. Why is that
allowed?

Try it in base ten, where "keep the low two digits" is `mod 100`:

```
    1234 × 5678 = 7006652          the last two digits are 52
      34 ×   78 =    2652          the last two digits are 52
```

The low digits of a product depend only on the low digits of the factors. Long multiplication
shows why: every digit of the answer is made from digits at or to the right of it, and carries
only ever move left. The same is true of a sum and a difference, in any base. In symbols:

> (a + b) mod m = ((a mod m) + (b mod m)) mod m, and the same for − and ×.

This is **clock arithmetic**: on a 12-hour clock, 9 o'clock plus 5 hours is 2 o'clock, and it
does not matter how many times the hand went round before. Gauss built the theory in 1801 and
called it arithmetic *modulo* m; `mod` is his word. A mathematician says that taking the
remainder *is a homomorphism*, a map that commutes with the operations: reduce and then compute, or
compute and then reduce, and you arrive at the same place.

The bit operations `&`, `|`, `⊕`, `~` and a left shift have the same property
for `mod 2ⁿ`: a column of the result depends on nothing to its left. So the rule the compiler
applies is:

> **Under a `mod 2ⁿ`, a calculation made of `+ - * & | ⊕ ~` and `<<` may be done in the machine's
> wrapping arithmetic from the start.** Its intermediate values are never checked against the
> word, because they are never held.

The clearest case is 64 bits, where the product does not fit in *any* machine word:

<!-- file docs/book/code/bits/wrap64.oro -->
```oro
set U64 = 0..2^64-1

export fn step(h ∈ U64, b ∈ 0..255) (U64) { ((h ⊕ b) * 1099511628211) mod 2^64 }
```

<!-- gen go docs/book/code/bits/wrap64.oro -->
```go
…
func BitsStep(v0 uint64, v1 int) uint64 {
    v3 := (int(v0) ^ v1)
    v5 := (v3 * 1099511628211)
    return uint64(v5)
}
```

The true product reaches 2¹⁰⁴. The emitted code is an xor and a multiply, and no mask at all:
`mod 2^64` on a 64-bit machine is what the multiply instruction already does. This is the same
code a C programmer gets from `uint64_t`. The difference is in the source. There, the wrapping
is a property of a type and applies to every operation whether you thought about it or not.
Here it is three words at the place you meant it.

On Windows the same function is two instructions of LLVM's:

<!-- gen windows docs/book/code/bits/wrap64.oro -->
```llvm
…
  %v3 = xor i64 %v2, %v1
  %v5 = mul i64 %v3, 1099511628211
…
```

And the 64-bit hash of `abc`, printed as its two 32-bit halves:

<!-- file docs/book/code/bits/hash64.oro -->
```oro
use io

set U64 = 0..2^64-1

fn step(h ∈ U64, b ∈ 0..255) (U64) { ((h ⊕ b) * 1099511628211) mod 2^64 }

export fn main() {
    h = step(step(step(0xCBF29CE484222325, 97), 98), 99)
    io.print_int(h >> 32)
    io.print_int(h & 0xFFFFFFFF)
}
```

<!-- run go docs/book/code/bits/hash64.oro -->
```
3877610009
88168267
```

<!-- run browser docs/book/code/bits/hash64.oro -->
```
3877610009
88168267
```

<!-- run windows docs/book/code/bits/hash64.oro -->
```
3877610009
88168267
```

Those are `0xE71FA219` and `0x0541574B`; the hash is `0xE71FA2190541574B`, the published value.
JavaScript has no 64-bit integer at all, and prints the same two lines: there the compiler
holds the value as two 32-bit halves and expands each operation into arithmetic on the halves,
the way you multiply two-digit numbers knowing only the one-digit table.

### Wider than the machine

The `n` in `mod 2ⁿ` is yours, and it may be larger than any word. In 1951 Derrick Lehmer, who wanted
numbers for a computation that looked as if dice had made them, proposed multiplying by a constant
again and again and keeping a remainder. RANDU, above, is that idea with a bad constant and a small
remainder. Here it is with a good constant and a state of 128 bits, and the answer is the state's upper
half, where the mixing is best:

<!-- file docs/book/code/bits/lehmer.oro -->
```oro
use io

fn lehmer(n ∈ 0..1000000) (0..2^64-1) {
    loop i = 0, s = 0x9E3779B97F4A7C15 {
        i >= n -> s >> 64
        else -> again(i + 1, (s * 0xDA942042E4DD58B5) mod 2^128)
    }
}

export fn main() {
    loop n = 1 {
        n > 3 -> ()
        else -> { io.print_int(lehmer(n)); again(n + 1) }
    }
}
```

<!-- run go docs/book/code/bits/lehmer.oro -->
```
9734189379216853909
7316882447492768707
3394988674200277934
```

No machine here has a 128-bit register. The program does not say so, and does not have to: it says
*a number modulo 2¹²⁸*, and Go gets two 64-bit words, `v19` the upper one and `v20` the lower:

<!-- gen go docs/book/code/bits/lehmer.oro -->
```go
…
            v31h, v31l := bits.Mul64(v13, uint64(15750249268501108917))
            v41 := (int(v12) * (-2696494805208442699))
            v45 := (int(v31h) + v41)
            v12, v13 = uint64(v45), v31l
            continue
```

`bits.Mul64` is the one multiplication whose full answer is needed, lower word times constant, both
halves of it. The upper word times the constant only touches the upper half, so it wraps. (The constant
is printed there as a negative number: in wrapping arithmetic they are the same.) This is what a
C programmer writes by hand for the same generator. From 65 bits to 128, Go and Windows hold such a
number in two machine words; JavaScript computes the same three numbers with `BigInt`.

### What may not wrap early

Division does not have the property. In base ten: 100 / 2 is 50, but the low two digits of 100
are 00, and 00 / 2 is 0. A quotient's low digits depend on the high digits of what was divided.
Neither does a comparison. So a calculation that divides before it reduces must really hold the
big number, and [chapter 5](integers.md)'s rule is back:

<!-- file docs/book/code/bits/product.oro -->
```oro
set U32 = 0..2^32-1

export fn low(a ∈ 0..2^40, b ∈ 0..2^40) (U32) { (a * b) mod 2^32 }
```

<!-- file docs/book/code/bits/third.oro -->
```oro
set U32 = 0..2^32-1

export fn third(a ∈ 0..2^40, b ∈ 0..2^40) (U32) { (a * b / 3) mod 2^32 }
```

<!-- gen go docs/book/code/bits/product.oro -->
```go
note: low: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func BitsLow(v0 int, v1 int) int {
    v2 := (v0 * v1)
    return (v2 & 4294967295)
}
```

<!-- gen go docs/book/code/bits/third.oro -->
```go
note: third: 3 of 3 integer operations bounded; 0 of 0 loop(s) proven terminating
…
    v2h, v2l := bits.Mul64(uint64(v0), uint64(v1))
…
    v20q, _ := bits.Div64(v18h, v18l, uint64(3))
…
```

The first product reaches 2⁸⁰ and compiles to one multiply, because nothing but the `mod` reads
it, and the residue of a product is the product of the residues. The second is the same product,
read by a division, and a third of a number is not the third of its residue: the division needs
the whole product. Its 80 bits are held in two words, `v2h` the upper one and `v2l` the lower, and
divided there, and only then is it reduced. A number that two words do not hold is held as the
integer it is ([chapter 5](integers.md), [§37.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug)). A C compiler accepts both, and the second quietly computes a third
of the wrong number.

**A right shift is in between.** It does not commute either, since the bits it brings down were
above the low 32. But it brings down a number of them that is known, and no more:

<!-- file docs/book/code/bits/shifted.oro -->
```oro
set U32 = 0..2^32-1

export fn middle(a ∈ 0..2^40, b ∈ 0..2^40) (U32) { (a * b >> 8) mod 2^32 }
```

<!-- gen go docs/book/code/bits/shifted.oro -->
```go
note: middle: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
…
func BitsMiddle(v0 int, v1 int) int {
    v2 := (v0 * v1)
    return ((v2 >> 8) & 4294967295)
}
```

The result is 32 bits, moved down by 8, so it is made of the product's lowest 40, and a product's
lowest 40 bits are right in a machine word that wrapped at 64. The same shift by 40 would need 72,
and would not fit. This is how the compiler decides every case in this section: it asks of each
number how many of its low bits are read, adds what a shift brings down, and lets the number wrap
where a machine word has that many. A division by 3 reads them all.

## 39.2 The complement with a width, and a rotation

Two idioms that every C programmer writes without thinking, and that need one more word here.

**The 32-bit complement.** `~a` is `-a - 1` ([§38.3](bits.md#negative-numbers-have-infinitely-many-ones)): negative whenever `a` is not. A checksum
that says "invert all 32 bits" wants `0x0000FFFF` to become `0xFFFF0000`, a positive number.

<!-- file docs/book/code/bits/no-not.oro -->
```oro
export fn flip(a ∈ 0..2^32-1) (0..2^32-1) { ~a }
```

<!-- gen go docs/book/code/bits/no-not.oro -->
```
oro: flip, line 1: the body does not establish 0 <= result && result <= 4294967295; its result is [-4294967296, -1]
```

There are two ways to say "of 32 bits", and they are the same function:

<!-- file docs/book/code/bits/not32.oro -->
```oro
use io

set U32 = 0..2^32-1

fn flip(a ∈ U32) (U32) { a ⊕ 0xFFFFFFFF }

fn flip_wrapped(a ∈ U32) (U32) { ~a mod 2^32 }

export fn main() {
    io.print_int(~0x0000FFFF)
    io.print_int(flip(0x0000FFFF))
    io.print_int(flip_wrapped(0x0000FFFF))
}
```

<!-- run go docs/book/code/bits/not32.oro -->
```
-65536
4294901760
4294901760
```

Xor with thirty-two ones flips exactly thirty-two bits ([§38.2](bits.md#three-operations-one-position-at-a-time): xor with 1 flips, with 0 keeps).
Or flip all of them and keep the low thirty-two. 4294901760 is `0xFFFF0000`.

**A rotation.** A shift drops the bits that fall off the end. A *rotation* brings them round to
the other end; ciphers and hash functions use it to stir bits without losing any. "The other
end" only means something once you fix a width, and the width is a `mod`:

<!-- file docs/book/code/bits/rotate.oro -->
```oro
use io

set U32 = 0..2^32-1

fn rotl8(x ∈ U32) (U32) { (x << 8 | x >> 24) mod 2^32 }

export fn main() {
    io.print_int(rotl8(0x12345678))
    io.print_int(0x34567812)
}

export fn turn(x ∈ U32) (U32) { rotl8(x) }
```

<!-- run go docs/book/code/bits/rotate.oro -->
```
878082066
878082066
```

<!-- gen go docs/book/code/bits/rotate.oro -->
```go
…
func BitsTurn(v0 int) int {
    v2 := (v0 << 8)
    v5 := (v2 | (v0 >> 24))
    return (v5 & 4294967295)
}
```

`0x12345678` rotated left by two hex digits is `0x34567812`: the `12` left the top and came
back at the bottom. `x << 8` pushes everything up (and the top byte past bit 31), `x >> 24`
brings the top byte down to the bottom, the or joins them, and `mod 2^32` discards what went
past bit 31.

By a distance that is known only when the program runs there is one trap. The two shifts are by k and by
64 − k, and at k = 0 the second is a shift by 64, which C leaves undefined. Here 64 places is a distance like any other, and `x >> 64` is 0. The second count below is
written `(64 - k) mod 64` all the same, because then both counts are in 0..63, what a machine's shift can do:

<!-- file docs/book/code/bits/rotl.oro -->
```oro
use io

set U64 = 0..2^64-1

fn rotl(x ∈ U64, k ∈ 0..63) (U64) { ((x << k) | (x >> ((64 - k) mod 64))) mod 2^64 }

export fn turn(x ∈ U64, k ∈ 0..63) (U64) { rotl(x, k) }

export fn main() {
    io.print_int(rotl(0x123456789ABCDEF0, 8))
    io.print_int(0x3456789ABCDEF012)
}
```

<!-- run browser docs/book/code/bits/rotl.oro -->
```
3771334343958392850
3771334343958392850
```

<!-- gen go docs/book/code/bits/rotl.oro -->
```go
…
func BitsTurn(v0 uint64, v1 int) uint64 {
    v3 := (int(v0) << v1)
    v5 := (64 - v1)
    v10 := (v3 | int(((v0 >> (v5 & 63)))))
    return uint64(v10)
}
```

At k = 0 both counts are 0, the or joins `x` with itself, and the answer is `x`.

## 39.3 Three small tricks, and why they work

Bit tricks have a reputation as magic. Each is a short consequence of how carrying and
borrowing work, and each is worth understanding once.

<!-- file docs/book/code/bits/tricks.oro -->
```oro
use io

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

fn even?(n ∈ 0..2^62) (Bool) { n & 1 == 0 }

fn power_of_two?(n ∈ 1..2^62) (Bool) { n & (n - 1) == 0 }

fn lowest(n ∈ 1..2^62) (Int) { n & -n }

fn without_lowest(n ∈ 1..2^62) (Int) { n & (n - 1) }

export fn main() {
    io.print_int(bit(even?(10)))
    io.print_int(bit(even?(7)))
    io.print_int(bit(power_of_two?(64)))
    io.print_int(bit(power_of_two?(96)))
    io.print_int(lowest(96))
    io.print_int(without_lowest(96))
}
```

<!-- run go docs/book/code/bits/tricks.oro -->
```
1
0
1
0
32
64
```

- **`n & 1`** is bit 0, the ones place. A number is even when its ones place is 0, as a decimal
  number is a multiple of ten when it ends in 0.
- **`n - 1`** borrows. Subtracting 1 turns the lowest 1 of `n` into 0 and every 0 below it into
  1, and leaves everything above alone: 96 is `110 0000`, 95 is `101 1111`. So `n & (n - 1)` is
  `n` **with its lowest 1 removed**: `100 0000`, 64.
- A power of two has exactly one 1. Remove it and nothing is left: **`n & (n - 1) == 0`**.
- **`-n`** is `~n + 1` ([§38.3](bits.md#negative-numbers-have-infinitely-many-ones), rearranged). Flipping makes the zeros below the lowest 1 into
  ones; adding 1 carries through them and stops at that lowest position, restoring it. Above
  it everything is flipped, below it everything is 0. So `n & -n` is **the lowest 1 alone**:
  32.

### Counting the ones

The second trick, repeated, counts the 1s in a number: remove the lowest until none is left, and
count the removals.

<!-- file docs/book/code/bits/ones.oro -->
```oro
use io

// How many ones are in n's numeral: remove the lowest 1 until none is left.
fn ones(n ∈ 0..2^62) (0..63) {
    loop m = n, count = 0 {
        m != 0 && count < 63 -> again(m & (m - 1), count + 1)
        else -> count
    }
}

export fn main() {
    io.print_int(ones(0))
    io.print_int(ones(96))
    io.print_int(ones(255))
    io.print_int(ones(0xFF00))
    io.print_int(ones(2^62 - 1))
}
```

<!-- run go docs/book/code/bits/ones.oro -->
```
0
2
8
8
62
```

The loop goes round once for each 1, not once for each bit, so a sparse number is counted
quickly. (`loop` is [chapter 9](loop.md)'s. The `count < 63` in the guard is what lets the compiler prove
the result's set: a number below 2⁶² has at most 62 ones, but the compiler does not know that
arithmetic fact, and is told a limit it can check instead.) The method was published by Peter
Wegner in 1960 and is usually called Kernighan's, after the book that made it famous. [Chapter 9](loop.md)
comes back to this loop for numbers of any size, where no such limit can be written.

Counting ones matters more than it looks. It is the size of a set stored as bits ([§38.6](bits.md#a-set-of-small-numbers-is-an-integer)): how many
permissions, how many pawns. It is the distance between two messages, the number of positions in
which they differ, which is `ones(a ⊕ b)`. That second use is why, by an old and unconfirmed
story, the codebreakers of the American National Security Agency asked for it as a single machine
instruction on the supercomputers they bought in the 1960s. Ordinary processors got the same
instruction, `popcnt`, in 2007 and 2008.

## 39.4 JavaScript's bit operators see 32 bits

[Chapter 5](integers.md) ended on portability: a program is legal on a target or it is not, and the compiler
says which. The bit operations add one line to that story.

JavaScript has no integers. Its `&`, `|`, `^`, `<<` and `>>` convert each operand to a 32-bit
integer, operate, and convert back. `2**40 & 2**40` is 0 there. So on that target the compiler
uses JavaScript's own operator only where the result is proven to fit in 32 bits, and otherwise
finds another way to get the integer the program means:

<!-- file docs/book/code/bits/narrow.oro -->
```oro
export fn low(n ∈ 0..2^53-1) (0..255) { n & 255 }

export fn differ(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (0..2^32-1) { a ⊕ b }

export fn top(n ∈ 0..2^32-1) (0..255) { n >> 24 }

export fn scale(n ∈ 0..255, k ∈ 0..8) (0..65280) { n << k }

export fn invert(n ∈ -2^31..2^31-1) (-2^31..2^31-1) { ~n }
```

<!-- gen browser docs/book/code/bits/narrow.oro -->
```javascript
…
export function bitsDiffer(v0, v1) {
    return (((v0 ^ v1) >>> 0));
}

export function bitsInvert(v0) {
    return ((-(v0) - 1));
}

export function bitsLow(v0) {
    return ((v0 & 255));
}

export function bitsScale(v0, v1) {
    return ((v0 * 2 ** v1));
}

export function bitsTop(v0) {
    return ((v0 >>> 24));
}
```

Five functions, five different decisions, none of them yours:

- `low`: a 53-bit number and-ed with 255. JavaScript's `&` looks only at the low 32 bits, and
  the low 8 are among them, so its own operator is right.
- `differ`: JavaScript's `^` returns a *signed* 32-bit number, so `0x80000000 ^ 0` would come
  back negative. The `>>> 0` reads the same 32 bits as unsigned. A hand-written JavaScript
  program that forgets it has a bug that shows only when bit 31 is set.
- `top`: `>>>` and not `>>`, for the same reason.
- `scale`: no `<<` at all. A left shift is a multiplication, and a multiplication is exact up
  to 2⁵³.
- `invert`: `-n - 1`, which is what `~` means.

A result past 32 bits and inside JavaScript's word has a sixth way. The operations work one bit
at a time, so a number can be cut into a high part and a low 32 bits, h·2³² + l, each part
operated on alone, and the two put back:

<!-- file docs/book/code/bits/wide.oro -->
```oro
export fn mask(n ∈ -2^52..2^52) (0..2^40-1) { n & (2^40 - 1) }

export fn mix(a ∈ 0..2^50, b ∈ 0..2^50) (0..2^51) { a ⊕ b }
```

<!-- gen browser docs/book/code/bits/wide.oro -->
```javascript
…
export function bitsMask(v0) {
	return (((x, y) => { const p = x >>> 0, q = y >>> 0; return (((x - p) / 4294967296) & ((y - q) / 4294967296)) * 4294967296 + ((p & q) >>> 0); })(v0, 1099511627775));
}
…
```

`x >>> 0` is the low 32 bits, read unsigned; `(x - p) / 4294967296` is the high part, exact
because x − p is a multiple of 2³²; each part fits JavaScript's 32-bit operators, and the
multiplication by 2³² puts the high part back. A negative n works too: its low part is still
the low 32 bits, and its high part is negative, as `>>` would make it. About eight operations on
numbers, chosen only where the result does not fit in 32 bits.

Past the word there is a way too, the rung above it. A parameter declared wider than
JavaScript's word arrives as a `BigInt`, and `&` on a `BigInt` is the 2-adic and itself. The
result is in 0..255, so it comes back to a number:

<!-- file docs/book/code/bits/no-js.oro -->
```oro
export fn low(n ∈ -2^63..2^63-1) (0..255) { n & 255 }
```

<!-- portable docs/book/code/bits/no-js.oro -->
```
…
portable to go, browser, java, windows
W(go, browser, java, windows) = [-9007199254740991, 9007199254740991]   (the meet of their words: derived, not assumed — ADR 0026)
```

The cost differs by target and the answer does not: a `BigInt` `&` per call on JavaScript, an
`and` instruction elsewhere.

## 39.5 The bits of a number past the word

[Chapter 5](integers.md) computed with integers too large for the word, exactly. Their bits are the same infinite
numeral as any integer's, so everything in this chapter applies to them unchanged:

<!-- file docs/book/code/bits/huge.oro -->
```oro
use io

fn show(n) { io.print_line(decimal(n)) }

export fn main() {
    a = 3^100
    show(a & 255)
    show(a >> 150)
    show((a << 5) & -(a << 5))
    b = 0 - 5^60
    show(b >> 70)
    show(b & 65535)
    show(~b)
    show(b mod 1000003)
}
```

<!-- run go docs/book/code/bits/huge.oro -->
```
209
361
32
-734683969263929692481
62063
867361737988403547205962240695953369140624
453249
```

<!-- run windows docs/book/code/bits/huge.oro -->
```
209
361
32
-734683969263929692481
62063
867361737988403547205962240695953369140624
453249
```

3¹⁰⁰ has 159 bits. Its low eight are 209, and what is left above bit 150 is 361. `x & -x` is
[§39.3](#three-small-tricks-and-why-they-work)'s trick for the lowest 1, and on 3¹⁰⁰ shifted left by five it is 32, since 3¹⁰⁰ is odd.
The negative number shifts toward minus infinity, `>> 70` rounding down as `>>` always does, and
its low sixteen bits are those of its infinite numeral of ones. `mod` is never negative.

The same answers on Go and Windows, from very different machines underneath: `math/big` on Go,
and on Windows numbers made of 64-bit digits, written in this language, since Windows has no big
integers of its own. There a negative number is a sign and a magnitude, not an infinite row of
ones, so `~`, `&` and `|` on it are worked out from the magnitude by De Morgan's laws:
`a & b` with `a` negative is `~(~a | ~b)`, and `~a` is `-a - 1`, which needs no width.

**A result that fits comes back to the word:**

<!-- file docs/book/code/bits/hugemask.oro -->
```oro
export fn low(n ∈ Nat) (0..255) { n & 255 }

export fn half(n ∈ Nat) (Nat) { n >> 1 }
```

<!-- gen go docs/book/code/bits/hugemask.oro -->
```go
func BitsHalf(v0 *big.Int) *big.Int {
    return (new(big.Int).Rsh(v0, uint(1)))
}

func BitsLow(v0 *big.Int) int {
    v2 := (big.NewInt(int64(255)))
    return (int((new(big.Int).And(v0, v2)).Int64()))
}
```

`n & 255` is in `0..255` whatever `n` is, by [§38.5](bits.md#a-mask-is-a-proof)'s mask law, so `low` returns a machine integer:
the big number goes in, a small one comes out. `half` returns `Nat`, so its result stays exact.
The compiler decides each from what is proven, the rule of [chapter 5](integers.md).

## What to remember

- **Wrapping is `mod 2ⁿ`, written where you mean it**, for any n; up to 128 it stays in machine words
  on Go and Windows. Under it, `+ - * & | ⊕ ~ <<` run in the
  machine's wrapping arithmetic and their intermediates are never held, because remainders
  commute with those operations. A `>>` by c needs c bits more. Division and comparison need the
  whole number, and stop it.
- **A 32-bit complement is `a ⊕ 0xFFFFFFFF`**; a 32-bit rotation is `(x << k | x >> (32 - k))
  mod 2^32`.
- **`n & (n - 1)` removes the lowest 1; `n & -n` isolates it.** Removing until nothing is left
  counts the ones.
- **On JavaScript** the compiler uses the host's 32-bit operators only where the result is
  proven to fit, and something exact elsewhere: inside its word, the number cut at 32 bits and
  each part operated on alone.
- **A number past the word has the same bits**, and every operation here works on it exactly;
  a result proven small, as `n & 255` is, comes back as a machine integer.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#bits).

Next: [chapter 40](doubles.md), Doubles.

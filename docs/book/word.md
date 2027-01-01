# 13. The machine's word

An operation is proven inside the machine's word, or the program is refused ([chapter 5](integers.md)).
This chapter is the proof: how the compiler bounds a value, what a test does to the way a number
is held, what happens above the word, and which word each target has.

The examples are in [code/integers/](code/integers/), compiled for real targets, mostly Go.
`go run docs/book/check.go docs/book/word.md` re-runs every block.

## 13.1 How the compiler knows: intervals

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
every run. The compiler has finer tools than intervals, and [chapter 26](claims.md) is about
them. Most of the time intervals are enough.

## 13.2 A test says how a number is held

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

A fact also survives a function, since the compiler runs a function where it is called ([§8.2](fn.md#applying-it)):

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

## 13.3 Above the word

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
the machine's multiplication: a function inside the program is run at each call ([§8.2](fn.md#applying-it)),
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
same: [§5.3](integers.md#a-range-is-a-set)'s `any` and [§5.4](integers.md#the-machine-s-integer)'s `square` take a `*big.Int`, since a host may pass them any integer.

**A claim above the word is decided when the program is compiled**, as one inside it is ([§6.5](refusals.md#a-header-carries-claims)):
proven, or the program is refused. `wide` of [§6.6](refusals.md#three-ways-to-clear-a-refusal), in full:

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
up to 2⁸⁰, which the double word holds ([§14.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug)), and dividing by 2⁴⁰ gives one in [0, 2⁴⁰], which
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

[§8.3](fn.md#what-is-computed-and-what-waits) said the compiler computes what it can. It computes integers, not words, so the question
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

## 13.4 Which word, and so which targets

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
a Windows program's callers are C's, and C has no integer of any size ([chapter 35](c.md),
[§35.10](c.md#your-own-functions-called-from-c), has the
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
it in, a `BigInt`, both ways. [§14.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug)'s `next` takes one and returns one:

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

## What to remember

- **The compiler proves a value inside the word by intervals**: add the ends, subtract
  the opposite ends, try the corners of a product. **A condition narrows an interval** in the
  branch it guards, and its negation narrows the `else`. A number of any size that a test shows to be
  small is a machine word from there on.
- **Where a name repeats, or a `where` relates two names**, intervals forget the relation, and
  the compiler decides the expression in Presburger arithmetic instead.
- **Above the word** is the host's big integer, or the language's own digits where the host has
  none. `decimal` gives its text. It comes back down into a word only where it is proven, or tested,
  to fit.
- **Portability is computed**: `oro check -target=all` says which targets accept a program.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#integers).

Next: [chapter 14](unsigned.md), the other half of the word.

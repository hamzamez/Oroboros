# 1. A tour

This chapter is the whole language at walking pace, for someone who already programs in Go, Python,
JavaScript, Java, C or Rust. Most of what you will see looks like what you know: braces, `fn`,
`f(x)`, `t[i]`, infix arithmetic, `//` comments, `if` and `else`. The chapter's job is to point at
the places where it only *looks* that way, and at the things you will reach for that are not here.

Each section says what is **like** the languages you know and what is **unlike** them, and shows the
unlike part failing before it shows it working, because the compiler's refusals are most of what is
unfamiliar. Every function is shown three ways: its source, what a program using it prints, and
what the compiler made of it.

**Everything printed below is real.** Each source is a file in [code/tour/](code/tour/); each
emitted function, each refusal and each program's output is what the compiler gave, and
`go run docs/book/check.go docs/book/tour.md` re-runs all of it and compares. A line `…` stands
for lines left out. Checked 2026-12-23.

Only what is **decided and built** is here. What is specified and not built is named once, at the
chapter's end, so that nothing in between is a promise.

---

## 1.1 Hello

<!-- file docs/book/code/tour/hello.oro -->
```oro
use io

export fn main() {
    io.print_line("hello, " ++ "world")
}
```

```bash
oro run hello.oro
```

<!-- run go docs/book/code/tour/hello.oro -->
```
hello, world
```

The same file builds for the browser with `-target=browser`, where the line goes to the page's console. Node
runs the same module, and prints it:

<!-- run browser docs/book/code/tour/hello.oro -->
```
hello, world
```

**Like:** a file of declarations; `fn`; a call is `f(x)`; a member of a module is `io.print_line`;
strings are in double quotes; a comment is `//` to the end of the line; a newline ends a statement,
and there are no semicolons to forget.

**Unlike:**

- **There is no runtime.** No prelude, no support library, no garbage collector of ours. The
  emitted Go is a `package main` holding your functions, and the binary is what `go build` makes of
  it. The language is a **parasite**: it lives on
  a host's ecosystem and brings nothing of its own.
- **A file is a module**, named by its path. It has no `package` line and no header.
- **`export` marks what the host can call.** `export fn main()` is the program's entry.
- **`++` joins strings**, and `+` is only ever arithmetic.

## 1.2 One function, four hosts

<!-- file docs/book/code/tour/sum.oro -->
```oro
use io

export fn sum_to(n ∈ 0..65536) (Int) {
    loop acc = 0, i = 0 {
        i < n -> again(acc + i, i + 1)
        else  -> acc
    }
}

export fn main() {
    io.print_int(sum_to(10))
    io.print_int(sum_to(65536))
}
```

Read the header aloud: *sum_to takes an n in the set 0 to 65536 and gives an integer.* The body is
one loop with two variables. `main` uses it twice:

<!-- run go docs/book/code/tour/sum.oro -->
```
45
2147450880
```

Now compile it without building, to see what a host receives:

```bash
oro gen -name=tour sum.oro
```

<!-- gen go docs/book/code/tour/sum.oro -->
```go
note: sum-to: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func TourSumTo(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v5 = (v5 + 1) {
        if (v5 < v0) {
            v4 = (v4 + v5)
            continue
        }
        break
    }
    return v4
}
```

That is a Go `for` loop over two `int`s, which is what you would have written. The same source on
the other three targets:

<!-- gen browser docs/book/code/tour/sum.oro -->
```javascript
export function tourSumTo(v0) {
    let v4 = 0;
    let v5 = 0;
    for (;; v5 = (v5 + 1)) {
        if ((v5 < v0)) {
            v4 = (v4 + v5);
            continue;
        }
        return v4;
    }
}
```

<!-- gen java docs/book/code/tour/sum.oro -->
```java
    public static long tourSumTo(int v0) {
        long v4 = 0;
        int v5 = 0;
```

<!-- gen windows docs/book/code/tour/sum.oro -->
```llvm
define i64 @tour_sum_to(i64 range(i64 0, 65537) %v0) #0 {
…
  %v9 = add nuw nsw i64 %v4, %v5
  %v11 = add nuw nsw i64 %v5, 1
```

**Like:** the output. Each host gets its own idiom: Go's three-clause `for`, JavaScript's `let`,
Java's primitives, and on Windows LLVM IR that links against `kernel32` alone.

**Unlike**, and these three are the rest of the chapter:

- **`n ∈ 0..65536` is the parameter's type, and it is a set.** Java's signature shows it being
  used: the parameter is an `int` and the sum a `long`, chosen from what the ranges prove, not from
  anything the source said about widths ([§1.4](#a-type-is-a-set)).
- **The compiler printed a proof count.** *2 of 2 integer operations bounded* means both additions
  were proven to stay inside every target's machine word, so each is one machine instruction and
  nothing is checked at run time. LLVM's `nuw nsw` flags are that proof, handed to the optimizer
  ([§1.5](#an-integer-is-an-integer)).
- **There is no `for`.** `loop` with `again` is the only iteration, and it was *proven
  terminating* ([§1.7](#one-loop-and-no-recursion)).

The targets are Go, Windows, Android and the browser; Java is how
Android is reached, and JavaScript the browser.

## 1.3 A block's value is its last expression

<!-- file docs/book/code/tour/blocks.oro -->
```oro
use io

export fn hyp2(a ∈ 0..1000, b ∈ 0..1000) (Int) {
    aa = a * a
    bb = b * b
    aa + bb
}

export fn grade(score ∈ 0..100) (String) {
    if score >= 90 { "A" } else if score >= 80 { "B" } else { "C" }
}

export fn sign(n ∈ -1000..1000) (-1..1) {
    case {
        n < 0  -> -1
        n == 0 -> 0
        else   -> 1
    }
}

export fn main() {
    io.print_int(hyp2(3, 4))
    io.print_line(grade(95) ++ grade(85) ++ grade(12))
    io.print_int(sign(-7))
    io.print_int(sign(0))
}
```

<!-- run go docs/book/code/tour/blocks.oro -->
```
25
ABC
-1
0
```

<!-- gen go docs/book/code/tour/blocks.oro -->
```go
func TourGrade(v0 int) string {
    if (v0 >= 90) {
        return "A"
    }
    if (v0 >= 80) {
        return "B"
    }
    return "C"
}

func TourHyp2(v0 int, v1 int) int {
    return ((v0 * v0) + (v1 * v1))
}
```

**Like:** braces delimit a block; `if`/`else if`/`else`; `==`, `!=`, `<`, `<=`, `&&`, `||`, `!` mean
what they mean in C; arithmetic has the usual precedence.

**Unlike:**

- **`x = e` is a definition**, as in mathematics: *let x be e*. There is no `let`, `const` or `val`
  keyword in front of it, and it is not an assignment. Writing to something is a different
  statement with a different symbol, `:=` ([§1.8](#state-and-tables)).
- **There is no `return`.** A block's value is its last expression, as in Rust or Ruby, and a
  function's value is its body's. Nothing leaves a function early. The `return`s above are Go's,
  which the compiler wrote.
- **`if` is an expression**, with a value, as Rust's is and C's `?:` is. `grade` has no temporary.
- **`case { … }` with no subject is a chain of guards**: the first true guard's arm is the value,
  and `else` is the last arm. It is the same thing as the `if` chain, written as a table, and it
  compiles to the same code.
- **Comparisons do not chain.** `a < b < c` is refused: `a < b` is a `Bool`, and `<` wants an
  integer.

Three spellings you will get wrong once each:

| | means |
|---|---|
| `x = e` | *let x be e*, a definition |
| `x := e` | write e into the state `x`, declared with `var` |
| `x == e` | are they equal? |

## 1.4 A type is a set

`n ∈ 0..65536` is not notation for a type. It *is* the type: a set, and the statement that `n` is a
member of it. You can
type `∈` as `\in`; every symbol has an ASCII spelling, and the reader takes both:

| symbol | ASCII | | symbol | ASCII |
|---|---|---|---|---|
| `∈` | `\in` | | `∪` | `\cup` |
| `×` | `\X` | | `⊕` (xor) | `\oplus` |
| `∀` | `\A` | | `∃` | `\E` |

The sets you will write:

| set | its members |
|---|---|
| `Int` | the integers, all of them |
| `lo..hi` | the integers from lo to hi, **both ends included**: `0..255` is a byte |
| `0..`, `Nat` | an end left out is unbounded: the naturals |
| `Bool`, `String` | `true` and `false`; text |
| `F64` | the numbers a double holds |
| `Array(V)` | tables of V, indexed from 0 |
| `Map(K, V)` | finite maps from K, integers or text, to V |
| `A × B` | pairs |
| `'a ∪ 'b(T)` | a variant: a tag, or a tag carrying a T ([§1.9](#variants-and-case)) |

A header is three claims: each parameter's set, the result's set in its own parentheses, and
optionally a `where` relating the parameters and an `ensure` about the result.

```oro
fn f(x ∈ S, y ∈ T) (R) where φ ensure ψ { body }
```

**Like:** every statically typed language: parameters and results are annotated, and a mismatch
is a compile error.

**Unlike:** the annotations are **claims, and the compiler proves them or refuses the program.**
A result's set is not a conversion and not a cast.

<!-- file docs/book/code/tour/no-clamp.oro -->
```oro
export fn clamp(n ∈ 0..1000) (0..255) { n }
```

<!-- gen go docs/book/code/tour/no-clamp.oro -->
```
oro: clamp, line 1: the body does not establish 0 <= result && result <= 255; its result is [0, 1000]
```

In Go, `uint8(n)` would compile and truncate. Here the header said the result is a byte, the body
can return 1000, and that is a false statement.

It is also the most expensive line of code on record. On 4 June 1996 the first Ariane 5 turned
sideways and broke up about forty seconds after lift-off. Its guidance software, carried over from
Ariane 4, converted a 64-bit floating-point number, the rocket's horizontal velocity, into a
16-bit signed integer. Ariane 4 never flew fast enough for the number to pass 32,767. Ariane 5 did,
the conversion failed, both inertial computers shut down, and the rocket steered by what was left:
an error code read as flight data. Nobody had written a wrong formula. Somebody had written
`(-32768..32767)` in their head about a value that was no longer in it, and no tool asked.

Here the tool asks. Make the claim true:

<!-- file docs/book/code/tour/clamp.oro -->
```oro
use io

export fn clamp(n ∈ 0..1000) (0..255) { if n > 255 { 255 } else { n } }

export fn abs(n ∈ -1000..1000) (r ∈ Int) ensure r >= 0 {
    if n < 0 { -n } else { n }
}

export fn main() {
    io.print_int(clamp(7))
    io.print_int(clamp(1000))
    io.print_int(abs(-12))
}
```

<!-- run go docs/book/code/tour/clamp.oro -->
```
7
255
12
```

<!-- gen go docs/book/code/tour/clamp.oro -->
```go
func TourAbs(v0 int) int {
    if (v0 < 0) {
        return (0 - v0)
    }
    return v0
}

func TourClamp(v0 int) int {
    if (v0 > 255) {
        return 255
    }
    return v0
}
```

No check was emitted, because none is needed: the claims were proven and then erased. `abs` names
its result `r` so that `ensure` can speak about it. Change `r >= 0` to `r > 0` and it is refused
the same way, because `abs(0)` is 0.

Inside a body almost nothing is annotated. `aa = a * a` has no type written on it and needs none;
when you do want to state a set for a local, the binder takes one, `end ∈ 0..n = t + got`, and that
too is proven or refused.

### Claims inside a body

A claim may also stand in the middle of a body, `assert φ`, and φ may quantify over a set:
`∀ j ∈ lo..m : φ` is *φ holds for every j from lo to m*, and `∃` is *for some*. Here is the
midpoint of two numbers, written so that it cannot overflow, with what it promises:

<!-- file docs/book/code/tour/no-mid.oro -->
```oro
use io

fn mid(lo ∈ 0..1000, hi ∈ 0..1000) (Int) where lo <= hi {
    m = lo + (hi - lo) / 2
    assert 2 * m == lo + hi
    m
}

export fn main() {
    io.print_int(mid(3, 10))
}
```

<!-- gen go docs/book/code/tour/no-mid.oro -->
```
oro: mid, line 5: an `assert` is false: 2 * m == lo + hi
```

The claim is false when `lo + hi` is odd, and the compiler found the call where it is. What is
true is weaker.

The midpoint has a history. Written the obvious way, `(lo + hi) / 2`, it sat in the binary search
of Java's own library for nine years, and in Jon Bentley's *Programming Pearls* for twenty, before
Joshua Bloch reported in 2006 that it fails on a table of more than 2³⁰ elements: `lo + hi` passes
the largest `int` and comes back negative. The form below is his repair. [Chapter 7](integers.md) goes through the
whole family, and shows that here the obvious form is not a bug at all:

<!-- file docs/book/code/tour/mid.oro -->
```oro
use io

fn mid(lo ∈ 0..1000, hi ∈ 0..1000) (Int) where lo <= hi {
    m = lo + (hi - lo) / 2
    assert lo <= m && m <= hi
    assert ∀ j ∈ lo..m : 2 * j <= lo + hi
    m
}

export fn main() {
    io.print_int(mid(3, 10))
    io.print_int(mid(990, 1000))
}
```

<!-- run go docs/book/code/tour/mid.oro -->
```
6
995
```

<!-- gen go docs/book/code/tour/mid.oro -->
```go
func TourMain() {
    fmt.Println("6")
    fmt.Println("995")
    return
}
```

**Unlike** C's `assert` or Python's: **an `assert` does not run.** It is proven when the program is
compiled, for every argument the header admits, or the program is refused; then it is erased. Here
both calls had known arguments, so `main` is its two answers. (The flag `-checked`, in [§1.13](#modules-and-the-host), turns
what could not be proven into a test.) [Chapter 19](proofs.md) is the logic: what it proves, how, and what it
cannot. [Chapter 20](induction.md) adds theorems with names and proofs by induction.

## 1.5 An integer is an integer

This is the largest difference from every host, and it is one sentence: **`Int` means ℤ, and an
arithmetic operation computes the integer it means**.

<!-- file docs/book/code/tour/square.oro -->
```oro
use io

export fn square(n ∈ Int) (Int) { n * n }

export fn main() {
    io.print_int(square(12))
    io.print_int(square(10000000000))
}
```

<!-- run go docs/book/code/tour/square.oro -->
```
144
100000000000000000000
```

In Go, Java and C the second line wraps to a wrong number; in JavaScript it loses its low digits.
Wrapping is not a rare accident. In December 2014 the video of *Gangnam Style* was watched for the
2,147,483,648th time, one more than a signed 32-bit counter holds, and YouTube had to change the
counter's type. (Look back at [§1.2](#one-function-four-hosts): `sum_to(65536)` printed 2147450880, some thirty thousand short
of that same limit.) Here the product is 10²⁰, exactly, on every host:

<!-- run browser docs/book/code/tour/square.oro -->
```
144
100000000000000000000
```

<!-- gen go docs/book/code/tour/square.oro -->
```go
func TourMain() {
    fmt.Println("144")
    v6 := (oroTourBig0.String())
    fmt.Println(v6)
    return
}

func TourSquare(v0 *big.Int) *big.Int {
    return (new(big.Int).Mul(v0, v0))
}
```

**The source names no representation**, and the compiler chooses one for each value from what it
proves about it.
`square(12)` is 144, which fits a word, so it is the constant 144. `square(10000000000)` is
computed while compiling too, exactly, since an integer is an integer at any size, and 10²⁰ does not fit a
word, so it is a constant of Go's `*big.Int`, `oroTourBig0`, made once when the program starts; returned, it is a copy, since a
`*big.Int` can be written into. And `square` itself, which a host may call with any integer, takes
and returns a `*big.Int`, because nothing bounds its `n`.

### Where the word is written

When you want a machine word, say so, as a set. A word is the integers from −2⁶³ to 2⁶³ − 1, and
`-2^63..2^63-1` is that set (`^` is a power, written in a set's ends; xor is `⊕`, [§1.12](#bits)):

<!-- file docs/book/code/tour/no-word.oro -->
```oro
export fn square64(n ∈ Int) (-2^63..2^63-1) { n * n }
```

<!-- gen go docs/book/code/tour/no-word.oro -->
```
oro: square64, line 1: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807; its result is [0, +inf]
```

The header claimed a result inside the word, and for most `n` the square is not. That is where an
integer is refused: **where a value must be held in a set it is not proven to be in**, here a
declared range, and later an index ([§1.8](#state-and-tables)) and a host's word ([§1.13](#modules-and-the-host)). Narrow the
parameter, and the claim is true:

<!-- file docs/book/code/tour/word.oro -->
```oro
export fn square64(n ∈ -3037000499..3037000499) (-2^63..2^63-1) { n * n }
```

<!-- gen go docs/book/code/tour/word.oro -->
```go
func TourSquare64(v0 int) int {
    return (v0 * v0)
}
```

One multiplication on an `int`, and no check, because 3037000499² is below 2⁶³: the proof is why
the plain machine instruction is correct.

### A value at any size

Squaring 3 seven times is 3¹²⁸, a number of 62 digits:

<!-- file docs/book/code/tour/grow.oro -->
```oro
use io

export fn main() {
    p = loop i = 0, p = 3 {
        i < 7 -> again(i + 1, p * p)
        else -> p
    }
    io.print_int(p)
}
```

<!-- run go docs/book/code/tour/grow.oro -->
```
11790184577738583171520872861412518665678211592275841109096961
```

<!-- gen go docs/book/code/tour/grow.oro -->
```go
func TourMain() {
    v13 := (oroTourBig0.String())
    fmt.Println(v13)
    return
}
```

Every value in that loop is written in the program, so the compiler runs the loop itself and the
Go only prints the number, a `*big.Int` constant ([§13.10](loop.md#where-staging-stops-in-a-loop): a loop whose values are all known is run
while compiling). Read the 3 or the 7 from outside and the loop is Go's own, its counter `i` an
`int` and its product a `*big.Int`. Windows has no big-integer library to call, and prints the
same 62 digits from a table of 64-bit digits, written in this language:

<!-- run windows docs/book/code/tour/grow.oro -->
```
11790184577738583171520872861412518665678211592275841109096961
```

`io.print_int` prints an integer of any size; `decimal(n)` is its text ([§1.11](#tuples-text-and-records)).

### Which targets

Whether a program compiles is a fact about the program *and* the target, and it is computed, not
promised:

```bash
oro check -target=all square.oro
```

<!-- portable docs/book/code/tour/square.oro -->
```
portable to go, browser, java — not windows
```

Go, JavaScript and Java each have an integer of any size, `*big.Int`, `BigInt` and `BigInteger`,
so a host there can call `square` with one. Windows' callers are C programs, and C has none:

<!-- gen windows docs/book/code/tour/square.oro -->
```
oro: square, line 3: its parameter n ∈ Int is any integer, and an entry point of target windows takes no integer above its word: its callers are C's, and C has none (K(ℕ*) is this program's own). Bound it, `where n <= …`, or give it a range inside the word
```

The program itself runs on Windows, since `main` takes nothing; it is the exported `square` that
no C caller could use. [Chapter 27](c.md) says what a Windows export can take and give. A bounded range is no trouble anywhere, even one whose square is above every
word:

<!-- file docs/book/code/tour/wide.oro -->
```oro
export fn wide(n ∈ 0..2^63-1) (0..2^126) { n * n }
```

<!-- portable docs/book/code/tour/wide.oro -->
```
portable to go, browser, java, windows
```

On Go `wide` takes an `int` and returns a `*big.Int`; on JavaScript, whose numbers are exact only
up to 2⁵³, it takes and returns a `BigInt`. **Portability is a property a program has or lacks,
and the compiler tells you which.**

### Numbers with a decimal point

<!-- file docs/book/code/tour/exact.oro -->
```oro
use io

export fn exact() (Bool) { 0.1 + 0.2 == 0.3 }

export fn tax(cents ∈ 0..10^9) (Int) { round(Int, cents * 0.0825, 'half_away) }

export fn main() {
    io.print_line(if exact() { "exact" } else { "not exact" })
    io.print_int(tax(1999))
    io.print_int(tax(1000))
}
```

<!-- run browser docs/book/code/tour/exact.oro -->
```
exact
165
83
```

**Like:** the literals look the same. **Unlike:** `0.1` is one tenth, exactly.
A number is a fraction, `+`, `-`, `*`, `÷` and the comparisons on them are exact, and one tenth
plus two tenths is three tenths, even in JavaScript, where `0.1 + 0.2 === 0.3` is `false`.

Precision is lost in exactly one place, and you write it: `round(S, e, mode)` rounds `e` onto the
set `S`. `tax` is 8.25% of an amount in cents, rounded to the cent, a tie going away from zero:
1999 × 0.0825 is 164.9175, which rounds to 165, and 1000 × 0.0825 is 82.5, a tie, which goes to
83. Here is what JavaScript received:

<!-- gen browser docs/book/code/tour/exact.oro -->
```javascript
export function tourExact() {
    return true;
}
…
export function tourTax(v0) {
    const v2 = (v0 * 33);
    const v4 = (((v2 % 400) + 0));
    const v6 = ((Math.trunc((v2 - v4) / 400) + 0));
    const v9 = (v4 * 2);
    const v11 = (v9 === 400);
    return ((v9 > 400) ? (v6 + 1) : (v11 ? ((v2 >= 0) ? (v6 + 1) : v6) : v6));
}
```

One tenth has no exact form in binary, as one third has none in decimal, and that has cost more
than surprise. A Patriot missile battery at Dhahran in 1991 counted time in tenths of a second and
multiplied the count by a 24-bit binary approximation of 0.1. After a hundred hours of running, the
error had grown to a third of a second, the battery looked for an incoming missile in the wrong
place, and twenty-eight soldiers died. [Chapter 9](numbers.md) has the arithmetic.

No double anywhere here. The compiler holds each numeral as an integer over a known one. `exact`
compares tenths, 1 + 2 with 3, and its numbers are all known, so the comparison was done while
compiling: JavaScript receives `true`. `tax` multiplies by 33 (0.0825 is 33/400), then divides by
400 and looks at twice the remainder to round. `F64` is a set like the others; a rounding onto
it is a host's floating-point operation. `/` is integer division and needs integer operands.

## 1.6 Functions vanish, unless the compiler keeps one

<!-- file docs/book/code/tour/twice.oro -->
```oro
use io

fn twice(f, x) { f(f(x)) }

export fn add6(n ∈ 0..100) (Int) { twice(fn(x) { x + 3 }, n) }

export fn shout(s ∈ String) (String) { twice(fn(x) { x ++ "!" }, s) }

export fn main() {
    io.print_int(add6(4))
    io.print_line(shout("hey"))
}
```

<!-- run go docs/book/code/tour/twice.oro -->
```
10
hey!!
```

<!-- gen go docs/book/code/tour/twice.oro -->
```go
func TourAdd6(v0 int) int {
    return ((v0 + 3) + 3)
}
…
func TourShout(v0 string) string {
    return ((v0 + "!") + "!")
}
```

**Like:** functions are values; `fn(x) { … }` is an anonymous one; you can pass a function to a
function.

**Unlike:**

- **A function you define is a way of writing a program, not a promise of a call at run time.**
  `twice` is gone, and so is the anonymous function. The compiler works by **staging**: it *runs*
  your program before the program's inputs exist. `add6(n)` calls `twice`, so the compiler calls
  `twice`; `twice` calls `f` twice, so the compiler calls it twice. The one thing it cannot do is
  add 3 to an `n` it does not have, so that it writes down, twice, and what it wrote down is the
  Go above. What a host can call is what you `export`.
- **`twice` has no types, and was used at two.** There are no generics, no type parameters and no
  `<T>`. Nothing needs them: `twice` was simply run once with an integer and once with a string,
  as it would be in Python, except that it happened while compiling.
- **Higher-order code costs nothing**, for the same reason: there is no closure to allocate and no
  indirect call.
- **An `export` states the set of each parameter.** Inside the program a parameter may go
  unannotated, because the compiler sees every call. An exported function is called from outside,
  by code the compiler never sees, and the header is all that caller has:

<!-- file docs/book/code/tour/no-set.oro -->
```oro
export fn double(n) { n * 2 }
```

<!-- gen go docs/book/code/tour/no-set.oro -->
```
oro: double, line 1: its parameter n states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)
```

Running a definition at each call writes its body down once per call. For a small one that is
exactly right. For a large one used many times it is the same code many times over, so **the
compiler may keep a definition as one real function and call it**.
It decides; the source has no word for it:

<!-- file docs/book/code/tour/kept.oro -->
```oro
use io

fn triangle(n ∈ 0..1000) (Int) {
    loop acc = 0, i = 0 {
        i < n -> again(acc + i, i + 1)
        else  -> acc
    }
}

fn twice(f, x) { f(f(x)) }

export fn main() {
    io.print_int(triangle(10))
    io.print_int(triangle(100))
    io.print_int(twice(fn(x) { x + 3 }, 4))
}
```

<!-- run go docs/book/code/tour/kept.oro -->
```
45
4950
10
```

<!-- gen go docs/book/code/tour/kept.oro -->
```go
func TourMain() {
    fmt.Println("45")
    fmt.Println("4950")
    fmt.Println("10")
    return
}
```

On Go everything vanished. Every value is known, so each call of `triangle` was run while
compiling, its loop and all ([§13.10](loop.md#where-staging-stops-in-a-loop)), and is its answer, 45 or 4950. `twice` and its anonymous
function are the constant 10. Even the turning of 45 into the text `45` was done while compiling, so
`io.print_int` is Go's own `fmt.Println` of a text. (For a number known only when the program runs,
Go's `strconv.Itoa` makes the text first.)

Nothing was left to call. So give `triangle` a number the compiler cannot know, and use it eight
times, through two small definitions that each use the one before twice:

<!-- file docs/book/code/tour/eight.oro -->
```oro
fn triangle(n ∈ 0..1000) (Int) {
    loop acc = 0, i = 0 {
        i < n -> again(acc + i, i + 1)
        else  -> acc
    }
}

fn two(n) { triangle(n) + triangle(n + 1) }
fn four(n) { two(n) + two(n + 2) }

export fn eight(n ∈ 0..900) (Int) { four(n) + four(n + 4) }
```

<!-- gen go docs/book/code/tour/eight.oro -->
```go
note: eight: 8 of 8 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func TourEight(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v5 = (v5 + 1) {
        if (v5 < v0) {
            v4 = (v4 + v5)
            continue
        }
        break
    }
    v15 := (v0 + 1)
    var v19 int = 0
    var v20 int = 0
    for ; ; v20 = (v20 + 1) {
…
```

One Go function, and it goes on like this: `triangle`'s loop is in it eight times, once for each
call, and `two` and `four` are nowhere. That is the vanishing of this section, and for eight loops
nobody minds. One more line asks for sixteen:

<!-- file docs/book/code/tour/sixteen.oro -->
```oro
fn triangle(n ∈ 0..1000) (Int) {
    loop acc = 0, i = 0 {
        i < n -> again(acc + i, i + 1)
        else  -> acc
    }
}

fn two(n) { triangle(n) + triangle(n + 1) }
fn four(n) { two(n) + two(n + 2) }
fn eight(n) { four(n) + four(n + 4) }

export fn sixteen(n ∈ 0..900) (Int) { eight(n) + eight(n + 8) }
```

<!-- gen go docs/book/code/tour/sixteen.oro -->
```go
note: sixteen: 10 of 10 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func TourFour(v0 int) int {
    v7 := (v0 + 2)
    return ((int(TourTriangle(v0)) + int(TourTriangle((v0 + 1)))) + (int(TourTriangle(v7)) + int(TourTriangle((v7 + 1)))))
}

func TourSixteen(v0 int) int {
    v7 := (v0 + 8)
    return ((int(TourFour(v0)) + int(TourFour((v0 + 4)))) + (int(TourFour(v7)) + int(TourFour((v7 + 4)))))
}

func TourTriangle(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v5 = (v5 + 1) {
        if (v5 < v0) {
            v4 = (v4 + v5)
            continue
        }
        break
    }
    return v4
}
```

That is the whole file, and it is a third the length of the one before. The loop is there once, in
a function of its own. `four` is a function too, called four times. `two` and `eight` are a line
each and stay written out where they are used. The source asked for none of this; the two programs
differ by a line. The rules, in short:

- **A function that takes or returns a function is never kept.** It is always run while
  compiling, which is why higher-order code is free.
- **In a program of some size each definition's body is compiled once**, and called where it is
  used. The size is counted with every call written out: 100 statements or more, where keeping the
  bodies apart saves at least three parts in twenty. A loop in a definition called 33 times counts
  33 times, so a few dozen lines can be enough.
- **In a smaller one every definition is written out at each call.** On Go and in the browser the
  exports are then the only functions in the output. On the Windows target two pieces of the
  finished code that are the same become one function, unless they are very short ([§3.9](def.md#what-reaches-the-host) shows
  one).
- **No answer changes and no proof is lost.** Where a proof needs to see inside a function, the
  compiler opens it at that call.

So write functions for the reader. Whether one is a call is not yours to decide, and you cannot
get it wrong.

### A function may not outlive its call

<!-- file docs/book/code/tour/no-closure.oro -->
```oro
export fn adder(n ∈ 0..10) { fn(x) { x + n } }
```

<!-- gen go docs/book/code/tour/no-closure.oro -->
```
oro: adder: a function is a value of staging, and here the program would hold one (closures-direction.md)
```

Returning a function to the host, or storing one in a table, would need a closure, a hidden
allocation, and hidden allocation is what this language exists to avoid. What you may do is hand a
function to a host that applies it **during** the call, as Go's `strings.Map` applies its first
argument to each character of its second:

<!-- file docs/book/code/tour/rot13.oro -->
```oro
use io
use go/strings

fn rot(r ∈ -2^31..2^31-1) (-2^31..2^31-1) {
    case {
        97 <= r && r <= 122 -> 97 + (r - 97 + 13) % 26
        65 <= r && r <= 90 -> 65 + (r - 65 + 13) % 26
        else -> r
    }
}

export fn main() {
    io.print_line(strings.Map(fn(r) { rot(r) }, "Hello, World"))
}
```

<!-- run go docs/book/code/tour/rot13.oro -->
```
Uryyb, Jbeyq
```

<!-- gen go docs/book/code/tour/rot13.oro -->
```go
func TourMain() {
    v0 := func(v1h int32) int32 {
        v1 := int(v1h)
…
    fmt.Println((strings.Map(v0, "Hello, World")))
    return
}
```

(ROT13 turns each letter thirteen places round the alphabet, so doing it twice gives the text
back. Usenet used it in the 1980s to hide a joke's punchline from anyone who did not ask to see
it.) The λ became a Go function literal over `int32`, the set Go's declaration of `Map` gives its
argument, and its body was proven under that set. Go holds nothing after `Map` returns, so nothing
outlives the call. [Chapter 24](targets.md) is functions a host calls: what the host promises about the order
and number of its calls, and what a λ may do under each promise. [Chapter 27](c.md) is the one function
Windows keeps, a window procedure.

## 1.7 One loop, and no recursion

**Like:** nothing, quite. Here is what you would write first:

<!-- file docs/book/code/tour/no-fact.oro -->
```oro
export fn fact(n ∈ 0..20) (Int) {
    if n == 0 { 1 } else { n * fact(n - 1) }
}
```

<!-- gen go docs/book/code/tour/no-fact.oro -->
```
oro: docs/book/code/tour/no-fact.oro: fact is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015).
  If the self-reference was not deliberate, this definition is shadowing the fact you meant.
```

[§1.6](#functions-vanish-unless-the-compiler-keeps-one) is why. The compiler runs a definition wherever it is called, without the program's inputs.
Run `fact(n)` without knowing `n` and you must run `fact(n - 1)`, and then `fact(n - 2)`, with no
way to know when to stop. So **there is no recursion**, and **there is one iteration form**, which
replaces `for`, `while`, `do`, `break` and `continue`:

<!-- file docs/book/code/tour/fact.oro -->
```oro
use io

fn fact(n ∈ 0..1000) (Nat) {
    loop i = 1, acc = 1 {
        i <= n -> again(i + 1, acc * i)
        else   -> acc
    }
}

fn gcd(a ∈ 0..10^6, b ∈ 0..10^6) (Int) {
    loop x = a, y = b {
        y == 0 -> x
        else   -> again(y, x % y)
    }
}

export fn main() {
    io.print_int(gcd(1071, 462))
    io.print_int(fact(30))
}
```

<!-- run go docs/book/code/tour/fact.oro -->
```
21
265252859812191058636308480000000
```

<!-- gen go docs/book/code/tour/fact.oro -->
```go
func TourMain() {
    fmt.Println("21")
    v8 := (oroTourBig0.String())
    fmt.Println(v8)
    return
}
```

`gcd` is the oldest program in this book. It is Proposition 2 of Book VII of Euclid's *Elements*,
written about 300 BC, and it has been run unchanged ever since. `fact` is the first one most of us
wrote. Here both are given numbers the program writes, so the compiler runs both loops itself and
the Go prints their answers ([§13.10](loop.md#where-staging-stops-in-a-loop), a loop whose values are all known is run while compiling);
called with numbers read at run time, each is a loop in the Go.

Read a `loop` as a table. `loop i = 1, acc = 1` names the variables and their first values. Each
arm is `guard -> what happens`, tried in order:

- **`again(e₁, e₂)`** goes round, with the variables' next values, by position. All of them are
  given at once, so there is no half-updated state: `again(y, x % y)` is Euclid's step and needs no
  temporary. Go gets it, where `gcd`'s numbers come at run time, as `v3, v4 = v4, (v3 % v4)`.
- **An arm without `again` leaves the loop, and its value is the loop's value.** That is `break`,
  with a result.

**Unlike** a `while` loop, the variables are not assigned to; they are *rebound* each time round,
as a recursive function's parameters would be. A `loop` is the tail-recursive function you were
going to write, with the recursion spelled `again`. Two consequences:

- **The compiler proves termination** where it can, by size-change analysis, and reports the loops
  it cannot.
- **`again` stands only where the loop's turn ends**: as an arm's value, last in an arm's block, or
  last in a side of an `if` or a `case` that stands there. It is no value, to be added to:

<!-- file docs/book/code/tour/no-again.oro.txt -->
```oro
export fn skip(n ∈ 0..10) (Int) {
    loop i = 0 {
        i < n -> 1 + again(i + 1)
        else  -> i
    }
}
```

<!-- gen go docs/book/code/tour/no-again.oro.txt -->
```
oro: docs/book/code/tour/no-again.oro.txt: line 2: `again` is a jump, and stands only in a tail: a clause's body, a block's end, or an arm of a choice in one; not inside an expression
```

Nothing comes back from a jump. `i < n -> if i == 5 { again(i + 2) } else { again(i + 1) }` is fine: each
side ends the turn.

And look at `fact`'s result, `Nat`, and 30! in the output: 33 digits, past every word. `gcd` is a
loop over two `int`s and `fact` a loop whose counter is an `int` and whose product is a
`*big.Int`, chosen as in [§1.5](#an-integer-is-an-integer), value by value.

## 1.8 State, and tables

A definition never changes. When something must change, it is declared as state, with `var`, and
written with `:=`:

<!-- file docs/book/code/tour/cells.oro -->
```oro
use io

export fn count_even(t ∈ Array(0..255)) (Int) {
    var n := 0
    loop i = 0 {
        i < len(t) -> {
            if t[i] % 2 == 0 { n := n + 1 }
            again(i + 1)
        }
        else -> n
    }
}

export fn main() {
    io.print_int(count_even(array { 3, 8, 12, 7, 0 }))
}
```

<!-- run go docs/book/code/tour/cells.oro -->
```
3
```

<!-- gen go docs/book/code/tour/cells.oro -->
```go
func TourCountEven(v0 []byte) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 < len(v0)) {
            var v15 int
            if ((int(v0[v4]) & 1) == 0) {
                v15 = (v5 + 1)
            } else {
                v15 = v5
            }
            v5 = v15
            continue
        }
        break
    }
    return v5
}
```

**Like:** a mutable local, updated in a loop, in program order. `t[i]` indexes, `len(t)` is the
length, indices start at 0. An `if` with no `else` is a statement. A table of `0..255` reached Go
as a `[]byte`, and `% 2` as `& 1`.

**Unlike:** `var` is the *only* mutation, and it is local. There are no mutable globals and no
mutable fields, and **a table is a value**: it cannot be written to.

<!-- file docs/book/code/tour/no-store.oro -->
```oro
export fn first_one(t ∈ Array(Int)) (Int) where len(t) > 0 {
    t[0] := 1
    t[0]
}
```

<!-- gen go docs/book/code/tour/no-store.oro -->
```
oro: first_one, line 2: `:=` writes a `var`, and what is written here is a table, a value, which never changes (ADR 0018, 0047): make it a buffer where it is bound, `var t := …`
```

A parameter of set `Array(Int)` is somebody's table, and nobody who holds a table ever sees it
change. This is what Python's lists, Go's slices and JavaScript's arrays do not give you.

### Making a table

Three ways, all written with the word `array` and braces:

<!-- file docs/book/code/tour/squares.oro -->
```oro
use io

primes = array { 2, 3, 5, 7, 11 }

export fn sum_squares(n ∈ 0..1000) (Int) {
    sq = array { k * k : k ∈ 0..n-1 }
    loop i = 0, acc = 0 {
        i < n -> again(i + 1, acc + sq[i])
        else  -> acc
    }
}

export fn main() {
    io.print_int(primes[2])
    io.print_int(sum_squares(10))
}
```

- **By listing it**: `array { 2, 3, 5, 7, 11 }`.
- **By a rule**: `array { k * k : k ∈ 0..n-1 }` is the table whose entry k is k², for k from 0 to
  n − 1. It is set-builder notation, and it is Python's `[k * k for k in range(n)]`.
- **By filling a buffer**: `var s := array { … }` makes a table you may write, element by element,
  until the block ends; then it is a value like any other.

<!-- run go docs/book/code/tour/squares.oro -->
```
5
285
```

<!-- gen go docs/book/code/tour/squares.oro -->
```go
func TourSumSquares(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 < v0) {
            v5 = (v5 + (v4 * v4))
            continue
        }
        break
    }
    return v5
}
```

Look for the table of squares in that output. It is not there: a table by a rule is a function, the
read `sq[i]` applied it, and no array was ever allocated. Likewise `primes[2]` is the constant 5.
Writing the intermediate structure is free when the compiler can run through it.

### An index is proven

<!-- file docs/book/code/tour/no-index.oro -->
```oro
export fn third(t ∈ Array(Int)) (Int) { t[2] }
```

<!-- gen go docs/book/code/tour/no-index.oro -->
```
oro: third, line 1: t[2] is an indexing, and 2 < len(t) does not follow
  false at: len(t) = 0
```

There is no index-out-of-range at run time, because a read that might be one does not compile.
The alternative has a name. In 2014 a few lines of OpenSSL were found to copy back as many bytes as
a message *said* it held, without comparing that number with how many it did hold; a reader could
ask for 64,000 bytes of a one-byte message and receive whatever lay next in the server's memory,
passwords and private keys included. That was Heartbleed, in about one in six of the web's secure
servers, half a million of them, for two years. It is the line above with a different `2`. A
table is a function on `0..len-1`, and applying it outside its domain means nothing. Say why the
index is good, either as a precondition your callers must meet or as a test:

<!-- file docs/book/code/tour/index.oro -->
```oro
use io

export fn third(t ∈ Array(Int)) (Int) where len(t) >= 3 { t[2] }

export fn third_or_zero(t ∈ Array(Int)) (Int) {
    if len(t) > 2 { t[2] } else { 0 }
}

export fn main() {
    io.print_int(third(array { 5, 6, 7, 8 }))
    io.print_int(third_or_zero(array { 5, 6 }))
}
```

<!-- run go docs/book/code/tour/index.oro -->
```
7
0
```

<!-- gen go docs/book/code/tour/index.oro -->
```go
func TourThird(v0 []*big.Int) *big.Int {
    return v0[2]
}

func TourThirdOrZero(v0 []*big.Int) *big.Int {
    if (len(v0) > 2) {
        return v0[2]
    }
    return new(big.Int).Set(oroTourBig0)
}
```

`third` is one read: its callers proved `len(t) >= 3`, and `main`'s call did, by its literal. A
loop's guard is such a test too, which is why `t[i]` under `i < len(t)` in `count_even` needed
nothing said. In practice most indexing is like that, and proves itself.

### A table holds integers

An element is held as a single integer is ([§1.5](#an-integer-is-an-integer)): the word where it is proven to fit, and past the
words the integer itself. `Array(Int)` is a table of integers, and this one's are sums of as many
bytes as memory allows, which pass 2⁶³:

<!-- file docs/book/code/tour/sums.oro -->
```oro
export fn prefix_sums(t ∈ Array(0..255)) (Array(Int)) {
    var s := array { 0 : _ ∈ 0..len(t)-1 }
    loop i = 0, acc = 0 {
        i < len(t) -> { s[i] := acc + t[i]; again(i + 1, acc + t[i]) }
        else -> s
    }
}
```

<!-- gen go docs/book/code/tour/sums.oro -->
```
note: prefix-sums: 2 operation(s) past every word and the double word, held exactly: acc + t[i]; acc + t[i]
…
func TourPrefixSums(v0 []byte) []*big.Int {
```

The compiler reports what it holds that way, and the host's caller gets the host's own table of
integers. Add `where len(t) <= 2^20` to the header ([prefix.oro](code/tour/prefix.oro)) and the sums
are proven in the word: *3 of 3 integer operations bounded*, and `func TourPrefixSums(v0 []byte)
[]int`. The limit you were assuming is written down, and every caller is held to it.

A table whose set says otherwise holds what it says, and is refused what it cannot prove: a result
`(Array(0..10^6))` is a claim like any other.

### Maps

<!-- file docs/book/code/tour/maps.oro -->
```oro
use io

codes = map { 200 : 1, 404 : 2, 500 : 3 }

export fn known(code ∈ 0..999) (Int) {
    case codes[code] {
        'some(v) -> v
        'none    -> 0
    }
}

export fn main() {
    io.print_int(known(404))
    io.print_int(known(302))
}
```

<!-- run go docs/book/code/tour/maps.oro -->
```
2
0
```

<!-- gen go docs/book/code/tour/maps.oro -->
```go
func TourKnown(v0 int) int {
    v7 := map[int]int{200: 1, 404: 2, 500: 3}
    v9, ok8 := v7[v0]
…
    return 0
}
```

`map { 200 : 1, 404 : 2, 500 : 3 }` is a map written out, and `var m := map(cap)` one you fill. A
read `m[k]` cannot be assumed to find its key, so its value is `'some(v)` or `'none`, and you say
what happens in each case. Go's own `v, ok := m[k]` is what it became.

A key may be text. Counting words is the program a map is for:

<!-- file docs/book/code/tour/counts.oro -->
```oro
use io

fn count_of(m, w) { case m[w] { 'some(k) -> k; 'none -> 0 } }

export fn main() {
    words = array { "the", "quick", "the", "lazy", "the", "quick" }
    var m := map(16)
    loop i = 0 {
        i < len(words) -> {
            w = words[i]
            m[w] := count_of(m, w) + 1
            again(i + 1)
        }
        else -> ()
    }
    io.print_int(count_of(m, "the"))
    io.print_int(count_of(m, "quick"))
    io.print_int(count_of(m, "dog"))
}
```

<!-- run go docs/book/code/tour/counts.oro -->
```
3
2
0
```

<!-- run windows docs/book/code/tour/counts.oro -->
```
3
2
0
```

`map(16)` is a map that will hold at most sixteen keys; that bound is part of what is proven
about it, and every insert must be shown to respect it. On Go it is a `map[string]int`. Windows has no map to borrow, so there it is a table
written in this language, each word found by a hash of its bytes, and the answers are the same.

This program too has a story. In 1986 Jon Bentley asked Donald Knuth to write, as a showpiece of
his "literate programming", a program that prints the most frequent words of a text. Knuth's
answer ran to eight pages of Pascal and a data structure invented for the occasion. Bentley then
asked Doug McIlroy to review it, and McIlroy praised it and replied with six commands joined by
Unix pipes that did the same job. [Chapter 30](words.md) reads a whole program that does it a third way.

## 1.9 Variants and `case`

<!-- file docs/book/code/tour/shapes.oro -->
```oro
pub set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

fn sq(n) { n * n }

pub fn area(s) {
    case s {
        'circle(r) -> 3 * sq(r)
        'square(w) -> sq(w)
        'point     -> 0
    }
}
```

**Like:** Rust's `enum` with `match`, Swift's enums, TypeScript's tagged unions, a sealed class
hierarchy. A value of `Shape` is one of three alternatives, and `case` takes it apart, binding the
payload. (`sq` is a helper of the module's own, used twice; it has no `pub`, which matters in
[§1.13](#modules-and-the-host).)

**Unlike:**

- **A tag is written with a leading quote**, `'circle`, so a tag can never be mistaken for a
  variable. In a pattern a bare name always binds and a tag never does. This is the one use of `'`.
- **The declaration is a set equation**: `Shape` is the union of the circles, the squares and the
  point. `set` declares it, as `fn` declares a function. A tag carries nothing or one value,
  and two written in its parentheses are one pair ([chapter 11](data.md)).
- **`case` must be exhaustive**, and says which alternative you forgot:

<!-- file docs/book/code/tour/no-case.oro -->
```oro
use shapes

fn round?(s ∈ shapes.Shape) (Bool) {
    case s {
        shapes.'circle(r) -> true
        shapes.'point     -> false
    }
}

export fn f() (Bool) { round?(shapes.'point) }
```

<!-- gen go docs/book/code/tour/no-case.oro -->
```
oro: round?, line 3: case on Shape is not exhaustive: square is unmatched. Add it a clause, or an `else`
```

(A name may end in one `?`, the convention for a predicate. A tag from another module is qualified
like any other name, `shapes.'circle`.)

- **A variant costs nothing where the tag is known.**

<!-- file docs/book/code/tour/pick.oro -->
```oro
use io
use shapes

export fn pick(n ∈ 0..1000) (Int) {
    shapes.area(if n < 10 { shapes.'point } else { shapes.'circle(n) })
}

export fn main() {
    io.print_int(shapes.area(shapes.'square(12)))
    io.print_int(pick(5))
    io.print_int(pick(20))
}
```

<!-- run go docs/book/code/tour/pick.oro -->
```
144
0
1200
```

<!-- gen go docs/book/code/tour/pick.oro -->
```go
func TourMain() {
    fmt.Println("144")
    fmt.Println("0")
    fmt.Println("1200")
    return
}
```

No tag, no `switch`, no allocation. In `main` every tag was known while compiling, so each
`case` took its arm then and there, and what is left is three answers. In `pick` the tag depends
on `n`, which only the real run has. There the `case` is taken apart inside the choice that made
the variant: `pick` compiles to `if n >= 10 { return 3 * (n * n) }; return 0`, the test the `if`
already made, and no tag at all. Nothing is allocated for it on any host.

## 1.10 A failure is a value

There are no exceptions and there is no `null`. Tony Hoare put the null reference into ALGOL W in
1965, "simply because it was so easy to implement", and in 2009 called it his billion-dollar
mistake: a value of every type that is not a value of that type, which every use must remember to
test for and nothing makes it. A computation that may fail here returns a variant that says so,
and [§1.8](#state-and-tables)'s map read already did: `'some(v)` or `'none`, and `case` will not let you forget one. The library's is `Result`, and it is the whole of
[lib/result.oro](../../lib/result.oro):

```oro
pub set Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant
```

<!-- file docs/book/code/tour/half.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) (result.Result(Int, Int)) {
    if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) }
}

fn quarter(n ∈ 0..1000000) (result.Result(Int, Int)) {
    try result.'ok(h) = half(n) { half(h) }
}

export fn quarter_or_zero(n ∈ 0..1000000) (Int) {
    case quarter(n) {
        result.'ok(q)  -> q
        result.'err(e) -> { ignore(e); 0 }
    }
}

export fn quarter_or_crash(n ∈ 0..1000000) (Int) {
    expect result.'ok(q) = quarter(n) else "a multiple of four is expected"
    q
}

export fn main() {
    io.print_int(quarter_or_zero(20))
    io.print_int(quarter_or_zero(6))
    io.print_int(quarter_or_crash(40))
    io.print_int(quarter_or_crash(6))
}
```

<!-- run go docs/book/code/tour/half.oro -->
```
5
0
10
panic: a multiple of four is expected
…
```

**Like:** Rust's `Result`, Go's `(value, err)`, Swift's `throws`. The three ways to meet a failure
are the three you know:

| here | elsewhere | what it does |
|---|---|---|
| `case r { 'ok(v) -> …; 'err(e) -> … }` | `match`, `if err != nil` | handle both |
| `try 'ok(v) = e { body }` | Rust's `?` | go on with `v`; hand any failure back unchanged |
| `expect 'ok(v) = e else "why"` | `unwrap`, `panic` | go on with `v`; crash with the reason |

6 is even and its half, 3, is not, so `quarter_or_zero(6)` is 0 and `quarter_or_crash(6)` stops
the program with its reason.

**Unlike:**

- **`Result` is a library, not the language.** The two words after the declaration are what the
  compiler knows: `success 'ok` names the alternative `try` and `expect` continue on, and any
  variant of yours may say the same.
- **`relevant` means a value may not be dropped.** This is Go's unchecked `err` and Rust's
  `#[must_use]`, as a rule and not a lint. A program that writes a file and ignores whether it
  worked ([examples/errors/discard.oro](../../examples/errors/discard.oro)) is refused:

<!-- gen go examples/errors/discard.oro -->
```
oro: save, line 13: the result of os.WriteFile is a value of a relevant type (spec/errors.md §7), and it is discarded: use it, or discard it with ignore(…)
```

  Dropping it on purpose is written down, `ignore(e)`, where a reader will see it.
- **It costs what the host's own error handling costs.** `quarter_or_crash`, compiled:

<!-- gen go docs/book/code/tour/half.oro -->
```go
func TourQuarterOrCrash(v0 int) int {
    var v5 int
    var v6 int
    if ((v0 & 1) == 0) {
        v9 := (v0 >> 1)
        if ((v9 & 1) == 0) {
            v5, v6 = 0, (v9 >> 1)
        } else {
            v5, v6 = 1, 0
        }
    } else {
        v5, v6 = 1, 0
    }
    if (v5 == 0) {
    } else {
        panic("a multiple of four is expected")
    }
    return v6
}
```

Read `v5` as the second `Result`'s tag, 0 for `'ok` and 1 for `'err`, and `v6` as what it carries.
The first `Result` is gone altogether: the `try` over it was taken apart inside the test that made
it, so its answer is `v9`, read in the arm that computed it. `half`, `quarter` and the `try` are
gone too: what is left is two tests of evenness, a test of the tag, and a `panic`. A `Result` is
at most two integers in two local variables, and the divisions by two became shifts. A host function that fails, such as Go's `os.ReadFile`, arrives as
a `Result` too, and compiles back to Go's own `if err != nil`.

## 1.11 Tuples, text and records

<!-- file docs/book/code/tour/tuples.oro -->
```oro
use io

fn divmod(a, b) { (a / b, a % b) }

export fn clock(seconds ∈ 0..86399) (String) {
    (m, s) = divmod(seconds, 60)
    (h, min) = divmod(m, 60)
    string_of(48 + h / 10) ++ string_of(48 + h % 10) ++ ":" ++
        string_of(48 + min / 10) ++ string_of(48 + min % 10)
}

export fn main() {
    io.print_line(clock(3725))
    io.print_line(clock(86399))
}
```

<!-- run go docs/book/code/tour/tuples.oro -->
```
01:02
23:59
```

<!-- gen go docs/book/code/tour/tuples.oro -->
```go
func TourClock(v0 int) string {
    v2 := (v0 / 60)
    v5 := (v2 / 60)
    v7 := (v2 % 60)
    return (((((string(rune((48 + (v5 / 10))))) + (string(rune((48 + (v5 % 10)))))) + ":") + (string(rune((48 + (v7 / 10)))))) + (string(rune((48 + (v7 % 10))))))
}
```

**Like:** Python's and Rust's tuples, Go's multiple results: `(a, b)` makes one, `(m, s) = e` takes
one apart, `()` is the empty one, which a block ending in a statement has as its value.

**Unlike:** a tuple is not allocated. In what `clock` compiles to the pairs are gone, and `s`, the
seconds, which `clock` never uses, is never computed: there is no `v0 % 60`. A line that ends in an
operator continues on the next.

Text is small on purpose. A `String` is a sequence of Unicode characters, `++` joins two,
`string_of(n)` is the one-character string of code point n (48 is `0`), and `decimal(n)` is the
decimal numeral of an integer of any size, the text `io.print_int` prints. Everything richer is the
host's, under the host's name ([§1.13](#modules-and-the-host)).

A record is a tuple whose parts have names:

<!-- file docs/book/code/tour/records.oro -->
```oro
use io

set Point = record { x ∈ Int, y ∈ Int }

fn step(p ∈ Point, dx ∈ -1..1, dy ∈ -1..1) (Point) { p with { x : p.x + dx, y : p.y + dy } }

export fn main() {
    start = record { x : 0, y : 0 }
    p = step(step(start, 1, 0), 1, 1)
    io.print_int(p.x)
    io.print_int(p.y)
    io.print_int(start.x)
}
```

<!-- run go docs/book/code/tour/records.oro -->
```
2
1
0
```

<!-- gen go docs/book/code/tour/records.oro -->
```go
func TourMain() {
    fmt.Println("2")
    fmt.Println("1")
    fmt.Println("0")
    return
}
```

**Like:** a `struct` read by its fields, and OCaml's and F#'s `{ r with x = … }` for a changed copy.
**Unlike:** `with` never changes `start`, two record sets with the same labels are one set whatever
they are called, and here every value was known, so the compiler computed the whole program: the
records, the steps and the copies are gone, and `main` prints three numbers. [Chapter 12](records.md).

## 1.12 Bits

<!-- file docs/book/code/tour/bits.oro -->
```oro
use io

export fn clear?(flags ∈ 0..255, mask ∈ 0..255) (Bool) { flags & mask == 0 }

export fn fnv32(src ∈ Array(0..255)) (0..2^32-1) {
    loop i = 0, h = 0x811C9DC5 {
        i < len(src) -> again(i + 1, ((h ⊕ src[i]) * 16777619) mod 2^32)
        else -> h
    }
}

export fn main() {
    io.print_line(if clear?(12, 3) { "clear" } else { "set" })
    io.print_int(fnv32(array { 104, 101, 108, 108, 111 }))
}
```

<!-- run go docs/book/code/tour/bits.oro -->
```
clear
1335831723
```

**Like:** `&`, `|`, `~`, `<<`, `>>`, hexadecimal literals.

**Unlike:**

- **`flags & mask == 0` means `(flags & mask) == 0`.** In C, Java, JavaScript and Go's ancestors
  `==` binds tighter than `&`, and that line tests the wrong thing. Dennis Ritchie explained how it
  happened: early C had no `&&`, `&` did both jobs, and when `&&` was added the old precedence was
  kept so that the few hundred kilobytes of C then in existence would not break. Fifty years of
  programmers have paid for that compatibility. Here every arithmetic and bit
  operator binds tighter than every comparison: 12 is `1100` and 3 is `0011`, so they share no bit.
- **Xor is `⊕`**, typed `\oplus`. `^` is the power, as in mathematics, its exponent a natural
  number.
- **Nothing wraps unless you say so.** There is no `uint32` whose multiplication silently drops
  bits. FNV-1a's step is *xor, multiply, keep the low 32 bits*, and the last part is written:
  `mod 2^32`. The compiler then computes the whole step in the host's wrapping arithmetic, because
  under `mod 2ⁿ` that is correct:

<!-- gen go docs/book/code/tour/bits.oro -->
```go
func TourFnv32(v0 []byte) int {
    var v4 int = 0
    var v5 int = 2166136261
    for ; ; v4 = (v4 + 1) {
        if (v4 < len(v0)) {
            v13 := (v5 ^ int(v0[v4]))
            v15 := (v13 * 16777619)
            v5 = (v15 & 4294967295)
            continue
        }
        break
    }
    return v5
}
```

1335831723 is the 32-bit FNV-1a hash of `hello`, as Go's `hash/fnv` computes it. (FNV is Fowler,
Noll and Vo, who proposed it in 1991; the odd-looking 16777619 is a prime, 2²⁴ + 403, chosen for
how well it scatters.) This function is
from a real program, [examples/hash/fnv.oro](../../examples/hash/fnv.oro), whose output equals Go's
on three hosts.

## 1.13 Modules, and the host

`shapes.oro` in [§1.9](#variants-and-case) is a module because it is a file. Another file uses it by its path:

<!-- file docs/book/code/tour/room.oro -->
```oro
use shapes
use io

fn floor(side ∈ 0..1000) (Int) { shapes.area(shapes.'square(side)) }

export fn main() {
    io.print_int(floor(12))
}
```

<!-- run go docs/book/code/tour/room.oro -->
```
144
```

**Like:** `import`. `use shapes` binds the module's name, `use go/os as gos` binds another, and a
member is `module.name`.

**Unlike:** there are two markers, and they answer different questions.

- **`pub`: may another module name this?** Private is the default. `shapes.sq` has no `pub`:

<!-- file docs/book/code/tour/no-private.oro -->
```oro
use shapes

export fn f(n ∈ 0..1000) (Int) { shapes.sq(n) }
```

<!-- gen go docs/book/code/tour/no-private.oro -->
```
oro: docs/book/code/tour/no-private.oro: f, line 3: module shapes defines sq and does not make it `pub`: a declaration is private to its module unless marked `pub` (ADR 0078)
```

- **`export`: does the host get a function for this?** Only an `export` of the file being compiled
  is emitted. Everything else, `pub` or not, exists to be run while compiling ([§1.6](#functions-vanish-unless-the-compiler-keeps-one)).

Case carries no meaning anywhere: `Shape` is capitalised by convention, as sets are, and nothing
reads it.

### The host's own library

<!-- file docs/book/code/tour/upper.oro -->
```oro
use go/strings
use go/fmt

export fn main() {
    fmt.Println(strings.ToUpper("quiet"), 6 * 7)
}
```

<!-- run go docs/book/code/tour/upper.oro -->
```
QUIET 42
```

A module whose path begins with a host's name is that host's own package, under the host's own
names, called with no wrapper: the emitted Go says `strings.ToUpper("quiet")`. The language does not
abstract over its hosts, it uses them. And so:

<!-- portable docs/book/code/tour/upper.oro -->
```
portable to go — not browser, java, windows
```

A program that names Go is a Go program, and the compiler says so. `io` and `os`, with no host in
their path, are libraries written once over each host's own calls; `hello.oro` is portable to Go,
the browser, Java and Windows. **You choose, per program, how much of one host to use**, and `oro check -target=all`
reports what the choice cost.

A host's function is declared with the host's sets. Go's `strings.Repeat` takes a Go `int`, so its
count is a word, and a count the program cannot prove is one is refused as in [§1.5](#an-integer-is-an-integer); `strings.Map`
in [§1.6](#functions-vanish-unless-the-compiler-keeps-one) gave its λ an `int32`. Inside the program `Int` is ℤ; at a host's door it is what the host
takes.

When you cannot prove it, you can **ask for the trap**. `-checked` is a flag of the compiler, on
`oro run`, `build` and `gen`, and no word of the source. Whatever the program claims and the compiler could
not prove, an `assert`, a position in a table, a divisor, becomes a test, and the program stops when
it runs if the test fails. For arithmetic that must stay in a word it emits the host's own checked
arithmetic. This one squares 3 eight times and hands the result to `strconv.Itoa`, whose number is a word:

<!-- file docs/book/code/tour/trap.oro -->
```oro
use go/fmt
use go/strconv

export fn main() {
    loop i = 0, p = 3 {
        i < 8 -> again(i + 1, p * p)
        else  -> ignore(fmt.Println(strconv.Itoa(p)))
    }
}
```

<!-- gen go docs/book/code/tour/trap.oro -->
```
oro: main: 1 of 2 integer operation(s) cannot be proven to stay inside the word of target go, [-9223372036854775808, 9223372036854775807] and [0, 18446744073709551615]
  * [9, +inf] in p * p, line 6
```

```bash
oro run -checked trap.oro
```

<!-- gen go docs/book/code/tour/trap.oro -checked -->
```go
            v9 := int(v3 * v3)
            if ((!(v3 == 0)) && ((!(int(v9 / v3) == v3)) || ((v3 == -1) && (v3 == -9223372036854775808)))) {
                panic("int overflow")
            }
```

<!-- run go docs/book/code/tour/trap.oro -checked -->
```
panic: int overflow
…
```

The sixth squaring, 3³² × 3³², left the word, and the program stopped there and printed nothing,
which is the point: in Go without the test it prints some other number and goes
on. The `i + 1` was proven and costs nothing; the one test is on the one multiplication nobody
proved: Go's product wraps, and it left the word exactly when it does not divide back, or at the one
pair, −1 and −2⁶³, where Go's own division wraps too. On JavaScript the trap is a `RangeError`, and
on Windows the processor's own, an illegal instruction.

### Text in another notation

A program carries text that follows other rules than its own: a path, a date, a grammar. A module
may declare a **notation**, a function that takes a block of such text and reads it while compiling:

<!-- file docs/book/code/notation/year.oro -->
```oro
use numerals
use io

export fn main() {
    io.print_int(numerals.roman { MCMXCIV })
    io.print_int(numerals.roman { MMXXVI } - numerals.roman { MCMXCIV })
}
```

<!-- gen go docs/book/code/notation/year.oro -->
```go
func NotationMain() {
    fmt.Println("1994")
    fmt.Println("32")
    return
}
```

`roman` is an ordinary function of a string, a few lines in the module `numerals`, and the block is
its argument, exactly as written and with no escapes. The compiler ran it, so the program holds
the two numbers and no Roman numeral. A notation that finds its text wrong refuses the program at
the letter that is wrong. The library has one for text as written, `text #{C:\new\table.txt}#`,
and one for a grammar, `grammar.peg { … }` ([chapter 22](notations.md)).

## 1.14 What is not here

| you may look for | |
|---|---|
| `return`, `break`, `continue`, `for`, `while` | a block's last expression; `loop` and `again` ([§1.3](#a-block-s-value-is-its-last-expression), [§1.7](#one-loop-and-no-recursion)) |
| recursion | refused; a `loop` ([§1.7](#one-loop-and-no-recursion)). A claim's own functions, which never run, may recur ([chapter 20](induction.md)), and a function given a set may call itself at a part of the set ([chapter 21](every-set.md)) |
| `null`, `nil`, `undefined` | a variant: `'some(v)` or `'none` ([§1.8](#state-and-tables)) |
| exceptions, `try`/`catch`/`finally` | a failure is a value ([§1.10](#a-failure-is-a-value)) |
| integer overflow, `int32`, `uint8`, `BigInt`, casts | `Int` is ℤ; a range is a set, proven ([§1.4](#a-type-is-a-set), [§1.5](#an-integer-is-an-integer)) |
| implicit conversions, truthiness | none: an `if` takes a `Bool` |
| `NaN`, `Infinity`, `-0` | none: a number is a number ([§1.5](#an-integer-is-an-integer)) |
| an `assert` that runs | a claim, proven when compiled ([§1.4](#a-type-is-a-set)), or tested under `-checked` ([§1.13](#modules-and-the-host)) |
| generics, `<T>`, interfaces, traits | a definition is run where it is called, with what it is given ([§1.6](#functions-vanish-unless-the-compiler-keeps-one)) |
| classes, methods, inheritance, `this` | functions in modules; data is tables, tuples, records and variants |
| closures at run time | refused; a λ a host applies during its call is allowed ([§1.6](#functions-vanish-unless-the-compiler-keeps-one)) |
| mutable arrays, shared mutable state | `var`, local to a block ([§1.8](#state-and-tables)) |
| macros, annotations, pragmas, doc comments | none; a comment is erased and means nothing. A notation reads a block of text and answers a value ([§1.13](#modules-and-the-host)) |
| raw strings, a grammar in a file of its own | a notation: `text #{ … }#`, `peg { … }` ([§1.13](#modules-and-the-host)) |
| a string library (split, upper, format) | the host's, by name ([§1.13](#modules-and-the-host)); the language's own are `++`, `string_of` and `decimal` |
| operator overloading | none |
| a garbage collector or runtime of its own | none ([§1.1](#hello)) |

## 1.15 From what you write to what you write here

| elsewhere | here |
|---|---|
| `let x = e`, `const x = e`, `x := e` (Go) | `x = e` |
| `x = e`, an assignment | `x := e`, with `x` declared `var x := …` |
| `return e` | `e`, last in the block |
| `fn f(x: T) -> R`, `func f(x T) R` | `fn f(x ∈ T) (R)` |
| `x: u8`, `x uint8` | `x ∈ 0..255` |
| `x: i64`, `x int64` | `x ∈ -2^63..2^63-1` |
| `big.Int`, `BigInt`, `BigInteger` | `Int`: nothing to write |
| `assert(n > 0)` at the top of a function | `where n > 0` in its header, proven at each call |
| `assert(φ)` in a body | `assert φ`, proven when compiled |
| `c ? a : b` | `if c { a } else { b }` |
| `if … else if … else …` | the same, or `case { φ -> a; else -> b }` |
| `for (i = 0; i < n; i++) acc += i` | `loop i = 0, acc = 0 { i < n -> again(i + 1, acc + i); else -> acc }` |
| `while (c) { … }` | `loop … { c -> { …; again(…) }; else -> … }` |
| `[1, 2, 3]` | `array { 1, 2, 3 }` |
| `[f(k) for k in range(n)]` | `array { f(k) : k ∈ 0..n-1 }` |
| `Vec<T>`, `[]T`, `T[]` | `Array(T)` |
| `a[i]`, `len(a)` | `a[i]`, `len(a)`, the index proven |
| `enum E { A, B(T) }` | `set E = 'a ∪ 'b(T)` |
| `match e { … }`, `switch` | `case e { 'a -> …; 'b(x) -> … }` |
| `Option<T>`, `T?` | `'some(v)`, `'none` |
| `e?` (Rust) | `try 'ok(x) = e { … }` |
| `e.unwrap()`, `panic("why")` | `expect 'ok(x) = e else "why"` |
| `s + t` on strings | `s ++ t` |
| `strconv.Itoa(n)`, `str(n)`, `n.toString()` | `decimal(n)` |
| `a ^ b`, xor | `a ⊕ b`; `2^10` is 1024 |
| `(a * b) & 0xFFFFFFFF`, or a `uint32` | `(a * b) mod 2^32` |
| `import m`, `import m as a` | `use m`, `use m as a` |
| `pub`, `public`, a capital letter (Go) | `pub` |
| `main`, `#[no_mangle]`, `module.exports` | `export` |
| `x.method(y)` | `module.method(x, y)` |
| `// comment` | `// comment` |

---

## What to remember

- **It looks like what you know**, and compiles to what you would have written by hand, on each of
  four hosts, with no runtime of its own.
- **`=` defines, `:=` writes, `==` compares.** A block's value is its last expression; there is no
  `return`.
- **A type is a set**, `x ∈ 0..255`, and a header's sets, `where`, `ensure` and a body's `assert`
  are claims the compiler proves or refuses. Nothing is cast, and a proven claim leaves nothing.
- **An integer is an integer.** `Int` is ℤ, computed exactly at any size, and the compiler chooses
  a word or the host's big integer value by value. A value is refused where it must be held in a
  set it is not proven in: a result's range, an index, a host's word; `-checked` tests
  there instead. `0.1` is one tenth.
- **The compiler runs your program before its inputs exist, and writes down only what it could
  not do.** Functions, tuples, records and tables written by a rule are gone by then, and a
  variant is at most a small integer. A function that would outlive its call is refused. In a
  program of some size a definition's body is compiled once and called, and that changes no
  answer.
- **An `export` states the set of each parameter**, since its callers are outside the program.
- **`loop` and `again` are the only iteration**, there is no recursion, and termination is proven.
- **State is `var`, local to a block.** A table is a value, and an index is proven in range.
- **A failure is a value**, and a `relevant` one cannot be dropped silently.
- **`pub` is for other modules, `export` is for the host.** A host's library is used under its own
  names, and how portable that leaves a program is computed.

## Not built yet

Specified and not built, so not in this chapter: handlers on `try` and a function a host returns.
Built, and not in this tour: many things at once, as processes that share nothing and send each
other messages, which is [chapter 28](processes.md).
[spec/j.md](../spec/j.md)'s status table is the exact list, and
[not-built.md](../decisions/not-built.md) the decisions' open items.

The decisions behind this chapter, for a reader who wants the argument and what was rejected:
a language that lives on its hosts ([ADR 0001](../decisions/0001-parasite-model.md)) and which
hosts ([ADR 0039](../decisions/0039-the-targets-are-go-windows-android-and-the-browser.md));
types as sets ([ADR 0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md));
`Int` as ℤ ([ADR 0026](../decisions/0026-an-int-is-an-integer.md),
[0147](../decisions/0147-int-is-the-integers-at-an-entry-point-and-decimal-renders-them.md)),
its constants ([0156](../decisions/0156-an-integer-constant-is-an-element-of-z.md),
[0157](../decisions/0157-a-constant-of-z-is-the-hosts-own.md)) and its representation chosen from
what is proven ([0079](../decisions/0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md));
exact numbers ([0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md),
[0188](../decisions/0188-the-numeric-sort-is-the-field-q.md));
staging as running the program ([0203](../decisions/0203-staging-is-evaluation.md)) and an
entry point stating its sets ([0206](../decisions/0206-an-entry-point-states-its-sets.md));
definitions kept as functions ([0113](../decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md),
[0214](../decisions/0214-legality-per-instance-representation-per-shape.md));
no recursion and one loop ([0014](../decisions/0014-recursion-is-not-in-the-language.md),
[0015](../decisions/0015-loop-and-again.md));
wrapping as `mod 2ⁿ` ([0082](../decisions/0082-wrapping-is-the-residue-map-and-the-bits-are-the-integers.md));
`pub` and `export` ([0078](../decisions/0078-a-modules-interface-is-what-it-marks-pub.md)).

---

Next: [`fn`](fn.md), and how staging does all of this. From there the book goes one brick at a
time, each chapter using only what the ones before it introduced; [the book's README](README.md)
lists the chapters and says which are written.

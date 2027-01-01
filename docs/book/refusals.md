# 6. Proven, or refused

The last chapter ended on a refusal: a header claimed that every second has a next one in 31
bits, and the compiler answered with the second that has none. This chapter is about how it
knows such things, what it asks of a program, and how to read what it says when it is not
satisfied. Four ideas carry all of it: a condition is a fact; an operation may require
something; a header makes claims; and a refusal is cleared in one of three ways.

The examples are in [code/integers/](code/integers/), compiled for real targets, mostly Go.
`go run docs/book/check.go docs/book/refusals.md` re-runs every block.

## 6.1 A condition is a fact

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
- `both_sides`: this is `square` from [§5.4](integers.md#the-machine-s-integer), in the word. `n` is any word, and inside the branch
  it is in 0..999, so the product is under a million and one machine multiplication. A test you
  would have written anyway is the proof.
- `the_other_way`: the `else` of a condition knows its negation. Not (`n < 0` or `n >= 1000`) is
  `n >= 0` and `n < 1000`, by De Morgan's law ([§4.4](choice.md#and-or-not)).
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
([§5.2](integers.md#division-and-what-is-left-over)), and "−9 to 9, without 0" is a set you can write:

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

## 6.2 Dividing by zero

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

## 6.3 Reading a refusal

The refusal of the last section has every part a refusal can have, so it is worth reading once
slowly. A refusal begins `oro:`, and then says:

- **Where.** The function, and the line in it. Where a file is named, the line is the file's.
- **What was required, and by what.** *`/` requires … != 0*: the operation, and the condition it
  puts on its operand. For a function of your own it is the function's name and the set or the
  `where` of its header.
- **That it does not follow.** The compiler does not say the program is wrong. It says that what
  is required is not a consequence of what is known. A refusal that says *is false* is stronger:
  the compiler found the requirement broken for certain.
- **`known:`** what the compiler had to work with at that place, as plain comparisons. Read this
  line first when a refusal surprises you. If a fact you were counting on is missing from it, the
  program never said it, or said it somewhere that does not reach this line.
- **`false at:`** one case, with a value for each name, in which everything known holds and the
  requirement fails. It is the argument in one line: *here is an input your program allows, and
  here the operation means nothing*.
- **`run at`**, where it is there: the compiler ran the function at some values and the
  requirement was false in that run. Then the claim is not merely unproven. It is false.

Nothing else is needed to mend one. Either the case under `false at:` cannot happen, and then
the program has not yet said why, or it can, and then the program has a mistake that would
otherwise have waited for the day someone typed that value.

## 6.4 Supplying the fact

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
- `by_a_where` says the same with a `where`, the place in a header for a condition ([§6.5](#a-header-carries-claims)).

The second and third emit a bare division. They have moved the obligation to whoever calls
them, and for a function inside the program the compiler will check each call. An `export` is
called by the host, from outside, so there its header is a promise the caller makes.

> **A precondition is what must be true before an operation for it to mean anything.** The word
> and the idea are Tony Hoare's (1969). Most languages check preconditions when the program
> runs, if at all. Here they are checked when it is compiled, and one that does not follow is an
> error with a list of what was known.

## 6.5 A header carries claims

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
is [§6.2](#dividing-by-zero)'s division by zero again. `/` is a function with a precondition on its right side;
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

Chapters [29](claims.md) and [30](proofs.md) say how such a promise is decided, and what else one may say: "for every" and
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

How harder claims are proven is [chapter 29](claims.md). Most claims live on a function, in its
header. A binding may carry one too, as `half ∈ 0..cap` did in [§5.3](integers.md#a-range-is-a-set), and so may a loop and a point in a
body (chapters [29](claims.md) and [30](proofs.md)). An expression carries none: there are no casts to write.

## 6.6 Three ways to clear a refusal

Back to `square64`, refused because its claim of the word is false. There are three things you
can say, and each is visible in the source or on the command line.

**Narrow the set**, so the operation provably fits, as `word.oro` did and as [§6.1](#a-condition-is-a-fact)'s tests do.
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
it is the same function; `(0..2^80)` says more, and the compiler proves it ([§16.3](word.md#above-the-word)).

**Or ask for a test when the program runs.** `-checked` is a flag of the compiler. What the program
states and the compiler cannot prove then becomes a test at that place, and the program stops if the
test fails. The division of [§6.2](#dividing-by-zero), called with fewer and fewer people:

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

Where a value must be held in a word, as a host's own function asks ([chapter 35](targets.md)), the test is
the host's checked arithmetic. And a claim that the compiler finds to be false, and not merely
unproven, is refused with the flag as without it: there is nothing to wait for.

| you say | you get | it costs |
|---|---|---|
| a narrower set, or a test | the machine's operation, proven | nothing at run time |
| `Int`, or a set above the word | exact arithmetic of any size | an allocation, where the value leaves the word |
| `-checked` | the operation as you wrote it, and a stop where what you stated is false | a test for each thing not proven |

What you cannot get is the fourth thing, the one every host gives by default: the machine's
operation, unproven and unchecked. Wrapping, where it is meant, is written as the
remainder it is, `mod 2^64` ([chapter 18](bits.md)). And a value inside an expression, which no claim, table or
host holds, needs none of the three: the compiler finds a way to compute it exactly ([§17.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug)).

## What to remember

- **`x ∈ S` in a computation is a test**, the set's characteristic function, on a set of integers:
  a range, a union, intersection or difference of ranges, or a set given by a formula ([chapter 30](proofs.md)).
  `x ∉ S` is its negation.

- **Division requires a divisor that is not zero**, a precondition. Supply the fact by a test,
  a set, or a `where`.
- **A refusal for size is a false claim or a word that must be held**: a result, a table's element,
  a host's word. Narrow a set or test; claim `Int` or a set above the word, for exact arithmetic;
  or build with `-checked`, and what was not proven is tested when the program runs. A value
  inside an expression is never refused for its size, and one that only `+`, `-` and `*` touch on the
  way to a small answer may wrap and costs nothing.
- **A condition narrows what is known** in the branch it guards, and its negation narrows the
  `else`. A test you would have written anyway is the proof.
- **A refusal says where, what was required, what was known, and a case where it fails.** Read
  `known:` first.
- **A header's sets, `where` and `ensure` are claims**: obligations on callers, promises about
  the result, proven or refused.

## Exercises

1. `share` divides a total among some people, and zero people is a case: nobody gets anything.
   Write it so that it compiles, for a total up to 1000 and up to 100 people, and claim its result.
2. Write `middle`, the whole number halfway between two numbers of 0..100, rounded down, and
   claim that it is in 0..100 too. Why is the claim true? Do the sum on the ends.
3. This is refused. Read the refusal, and say which throw of the die it is about.

   ```oro
   set Die = 1..6

   fn next(d ∈ Die) (Die) { d + 1 }
   ```

### Answers

<!-- file docs/book/code/integers/ex-share.oro -->
```oro
use io

fn share(total ∈ 0..1000, people ∈ 0..100) (0..1000) {
    if people == 0 { 0 } else { total / people }
}

export fn main() {
    io.print_int(share(100, 3))
    io.print_int(share(100, 0))
}
```

<!-- run go docs/book/code/integers/ex-share.oro -->
```
33
0
```

In the `else`, `people` is not 0, and that is the fact the division needs.

<!-- file docs/book/code/integers/ex-middle.oro -->
```oro
use io

fn middle(a ∈ 0..100, b ∈ 0..100) (0..100) { (a + b) / 2 }

export fn main() {
    io.print_int(middle(10, 21))
}
```

<!-- run go docs/book/code/integers/ex-middle.oro -->
```
15
```

`a + b` is between 0 + 0 and 100 + 100, and half of 0..200 is 0..100.

<!-- file docs/book/code/integers/ex-no-die.oro -->
```oro
use io

set Die = 1..6

fn next(d ∈ Die) (Die) { d + 1 }

export fn main() {
    io.print_int(next(2))
}
```

<!-- gen go docs/book/code/integers/ex-no-die.oro -->
```
oro: next, line 5: the body does not establish 1 <= result && result <= 6; its result is [2, 7]
  known: 0 < d, d <= 6
  false at: d = 6
```

The six. `d + 1` is in 2..7, and 7 is no throw of a die. `main` only ever asks for the throw after
2, and the program is refused all the same: a header's claim is about every value its set allows.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#integers).

Next: [chapter 16](word.md), the machine's word.

# 11. Tuples and variants

So far a value has been one thing: an integer, a number, a boolean, a string. Real programs
deal in things with parts and things with alternatives. A division has a quotient *and* a
remainder. A traffic light is red *or* green *or* amber. A search finds something *or* finds
nothing.

"And" and "or". Every way of structuring data that has ever been invented is built from those
two words, and most languages give you a good tool for the first and a poor one for the
second. So the question of this chapter is: **how does a program say "this and that", and how
does it say "this or that"?**

The answer is three sentences.

> **A tuple is several values at once**, written `(a, b)`. You take it apart by naming its
> parts.
>
> **A variant is exactly one of several named cases**, written `'red` or `'circle(5)`. You
> take it apart with `case`, which must answer for every case.
>
> **Neither exists when the program runs**, except where a value crosses the program's edge.
> Part 2 shows what each becomes.

Along the way: why a function with two results needs no new idea, the most expensive mistake
in the history of programming languages (its inventor's words), why these are called products
and sums, and what a compiler can check for you once it knows all the cases.

The examples are in [code/data/](code/data/). `go run docs/book/check.go docs/book/data.md`
re-runs every block.


## 11.1 Two answers at once

[Chapter 5](integers.md) divided 17 by 5 twice: `17 / 5` for the quotient and `17 % 5` for the remainder. They
are two halves of one answer, and a function should be able to give both.

<!-- file docs/book/code/data/divmod.oro -->
```oro
use io

fn divmod(a ∈ 0..1000, b ∈ 1..1000) { (a / b, a % b) }

fn hours_minutes(minutes ∈ 0..1439) { divmod(minutes, 60) }

export fn main() {
    (q, r) = divmod(17, 5)
    io.print_int(q)
    io.print_int(r)

    (h, m) = hours_minutes(135)
    io.print_int(h)
    io.print_int(m)

    (n, word, yes) = (1, "two", true)
    io.print_line(word)
}
```

<!-- run go docs/book/code/data/divmod.oro -->
```
3
2
2
15
two
```

**`(a / b, a % b)` is a tuple**: two values side by side, in parentheses, with a comma. It is
one value made of two.

**`(q, r) = divmod(17, 5)` takes it apart.** On the left of `=`, where one name would stand,
there is a *pattern*: the shape of a tuple with a name in each place. `q` gets the first part
and `r` the second. From then on `q` and `r` are ordinary names.

`hours_minutes` returns whatever `divmod` returned, without looking inside: 135 minutes is 2
hours and 15 minutes. A tuple can be passed along whole like any value.

The last tuple has three parts of three different kinds: an integer, a string and a boolean.
The parts of a tuple need not be alike, and there may be any number of them. What is fixed is
*how many* and *in which order*: a tuple of three is never a tuple of two.

So a choice cannot give a pair on one side and a number on the other. Suppose a place on a
grid is sometimes not known, and somebody writes 0 for "not known":

<!-- file docs/book/code/data/no-two-shapes.oro -->
```oro
export fn place(known ∈ Bool) { if known { (3, 4) } else { 0 } }
```

<!-- gen go docs/book/code/data/no-two-shapes.oro -->
```
oro: place, line 1: one arm of a choice gives (Int, Int) and another Int: no set holds both
```

The compiler says each side by what it is, a pair of integers and an integer, and then the
reason: whoever receives the answer must know what it holds, and no set has both a pair and
a number in it. "A place, or nothing" is a real thing to want, and [§12.1](option.md#something-or-nothing) is where it is
written.

You have been using tuples since [chapter 28](staging.md) without the word. A function's parameter list
`(a, b)` is a tuple pattern, and its argument list `(17, 5)` is a tuple. And [chapter 4](choice.md)'s `()`,
"nothing", is the tuple with no parts.

## 11.2 A tuple in a header

A header says which set a result is in. For a tuple it says so part by part:

<!-- file docs/book/code/data/header.oro -->
```oro
export fn divmod(a ∈ 0..1000, b ∈ 1..1000) (Int, Int) { (a / b, a % b) }

export fn swap(a ∈ Int, b ∈ Int) (Int, Int) { (b, a) }

export fn three(a ∈ 0..9) (Int, Bool, String) { (a, a > 4, "x") }
```

<!-- gen go docs/book/code/data/header.oro -->
```go
func DataDivmod(v0 int, v1 int) (int, int) {
    return (v0 / v1), (v0 % v1)
}

func DataSwap(v0 *big.Int, v1 *big.Int) (*big.Int, *big.Int) {
    return v1, v0
}

func DataThree(v0 int) (int, bool, string) {
    return v0, (v0 > 4), "x"
}
```

Go can return several values from a function, so a tuple result *is* Go's several results.
Nothing was built to hold them. (`swap` takes and gives `*big.Int`s because `Int` is every
integer, and a host may hand it any; [chapter 5](integers.md) is why.) JavaScript cannot, so there the compiler returns a small
object:

<!-- gen browser docs/book/code/data/header.oro -->
```js
export function dataDivmod(v0, v1) {
    return {f0: ((Math.trunc(v0 / v1) + 0)), f1: (((v0 % v1) + 0))};
}

export function dataSwap(v0, v1) {
    return {f0: v1, f1: v0};
}

export function dataThree(v0) {
    return {f0: v0, f1: (v0 > 4), f2: "x"};
}
```

Each host gets what a programmer on that host would have written by hand. (An object with
fixed field names was measured against an array there, and was faster.)

The parts can be named and given their own sets, exactly as parameters are:

<!-- file docs/book/code/data/named.oro -->
```oro
export fn divmod(a ∈ 0..1000, b ∈ 1..1000) (q ∈ 0..1000, r ∈ 0..999) {
    (a / b, a % b)
}
```

<!-- gen go docs/book/code/data/named.oro -->
```go
func DataDivmod(v0 int, v1 int) (int, int) {
    return (v0 / v1), (v0 % v1)
}
```

Each part's set is a claim ([chapter 5](integers.md)), and each is proven separately: the quotient of a number
up to 1000 by a number from 1 up is in 0..1000, and a remainder by a number up to 1000 is in
0..999. Claim too much about one part and that part is named:

<!-- file docs/book/code/data/no-named.oro -->
```oro
export fn divmod(a ∈ 0..1000, b ∈ 1..1000) (q ∈ 0..10, r ∈ 0..999) {
    (a / b, a % b)
}
```

<!-- gen go docs/book/code/data/no-named.oro -->
```
oro: divmod, line 2: the body does not establish that component 1 of its result is in 0..10; it is [0, 1000]
```

`1000 / 1` is 1000, which is not at most 10.

## 11.3 One of several

A traffic light is red, green or amber. Never two, never none, never a fourth thing.

How would you write that with what you have? [Chapter 38](bits.md)'s answer is an integer: 0 for red, 1
for green, 2 for amber. It works, and it has every problem a convention has. Nothing stops 3.
Nothing stops adding a light to a temperature. Nothing tells the reader that 1 means green.
And when a fourth state is added one day, nothing finds the places that assumed three.

A **variant** says it directly:

<!-- file docs/book/code/data/light.oro -->
```oro
use io

set Light = 'red ∪ 'green ∪ 'amber

fn next(l) { case l { 'red -> 'green; 'green -> 'amber; 'amber -> 'red } }

fn name(l) { case l { 'red -> "red"; 'green -> "green"; 'amber -> "amber" } }

fn seconds(l) { case l { 'red -> 30; 'green -> 25; 'amber -> 5 } }

export fn main() {
    io.print_line(name('red))
    io.print_line(name(next('red)))
    io.print_line(name(next(next('red))))
    io.print_line(name(next(next(next('red)))))
    io.print_int(seconds('red) + seconds('green) + seconds('amber))
}
```

<!-- run go docs/book/code/data/light.oro -->
```
red
green
amber
red
60
```

Three things are new.

**`'red` is a tag.** The quote mark in front says: this is not a name to look up, it is a
piece of data that *is* its own name. (The mark and the idea are from Lisp, 1958.) A tag is a
value. It can be passed, returned and stored like 7 or `"x"`.

**`set Light = 'red ∪ 'green ∪ 'amber` declares the variant.** `∪` is the union sign of
[chapter 5](integers.md)'s set notation, typed `\cup`: the set `Light` has exactly these three members. The
declaration is what makes the tags exist.

**`case l { 'red -> …; 'green -> …; 'amber -> … }` asks which one.** [Chapter 4](choice.md)'s `case` chose
by testing conditions in order. This form is given a value after the word `case`, and each arm
starts with a tag instead of a condition. The arm whose tag matches is the answer.

`next` is the whole behaviour of the light as a table: after red, green; after green, amber;
after amber, red. Three steps come back to red, and the output shows it. A thing with a fixed
set of states and a rule for moving between them is a **state machine**, and a variant with a
`case` is the most direct way there is to write one.

## 11.4 Every case, or the program is refused

The compiler knows all three members of `Light`, so it can check that a `case` answers for
each. Forget one:

<!-- file docs/book/code/data/no-missing.oro -->
```oro
set Light = 'red ∪ 'green ∪ 'amber

export fn stop(n ∈ 0..2) (Bool) {
    l = case { n == 0 -> 'red; n == 1 -> 'green; else -> 'amber }
    case l { 'red -> true; 'green -> false }
}
```

<!-- gen go docs/book/code/data/no-missing.oro -->
```
oro: stop, line 4: case on Light is not exhaustive: amber is unmatched. Add it a clause, or an `else`
  known: 0 <= n, n <= 2
  false at: n = 2
```

This is the property that makes variants worth having. Add `'flashing` to `Light` next year
and every `case` in the program that has not been taught about it is refused, by name. In C
the same change compiles cleanly, and each forgotten `switch` falls through to whatever its
author did not think about.

A tag that is not in the set is caught the same way:

<!-- file docs/book/code/data/no-tag.oro -->
```oro
set Light = 'red ∪ 'green ∪ 'amber

export fn stop(n ∈ 0..2) (Bool) {
    l = case { n == 0 -> 'red; n == 1 -> 'green; else -> 'amber }
    case l { 'red -> true; 'green -> false; 'yellow -> false }
}
```

<!-- gen go docs/book/code/data/no-tag.oro -->
```
oro: docs/book/code/data/no-tag.oro: stop: case: 'yellow is not a constructor of any variant type in scope. A variant type is declared `set S = 'c(T) ∪ …` (ADR 0064 item 7)
```

When you really do mean "everything else", say `else`:

<!-- file docs/book/code/data/partial.oro -->
```oro
set Light = 'red ∪ 'green ∪ 'amber

export fn stop(n ∈ 0..2) (Bool) {
    l = case { n == 0 -> 'red; n == 1 -> 'green; else -> 'amber }
    case l { 'red -> true; else -> false }
}
```

<!-- gen go docs/book/code/data/partial.oro -->
```go
func DataStop(v0 int) bool {
    var v3 int
    if (v0 == 0) {
        v3 = 0
    } else {
        var v9 int
        if (v0 == 1) {
            v9 = 1
        } else {
            v9 = 2
        }
        v3 = v9
    }
    return (v3 == 0)
}
```

An `else` is a decision not to be told about new cases, so use it when that is what you want.
And an `else` that can never be reached is refused too, because it is either a mistake or a
leftover:

<!-- file docs/book/code/data/no-dead.oro -->
```oro
set Light = 'red ∪ 'green ∪ 'amber

export fn stop(n ∈ 0..2) (Bool) {
    l = case { n == 0 -> 'red; n == 1 -> 'green; else -> 'amber }
    case l { 'red -> true; 'green -> false; 'amber -> false; else -> true }
}
```

<!-- gen go docs/book/code/data/no-dead.oro -->
```
oro: docs/book/code/data/no-dead.oro: stop: case on Light: every variant is matched, so `else` is dead code — remove it
```

Look again at the Go for `partial.oro`: `v0 == 0`. There is no light in it. That is 11.9.

A `case` answers for the members of *one* variant, and the value it is given must be one of them. A
switch has two positions, and neither is a colour:

<!-- file docs/book/code/data/no-switch.oro -->
```oro
use io

set Light = 'red ∪ 'green ∪ 'amber
set Switch = 'off ∪ 'on

fn seconds(l) { case l { 'red -> 30; 'green -> 25; 'amber -> 5 } }

export fn main() { io.print_int(seconds('on)) }
```

<!-- build go docs/book/code/data/no-switch.oro -->
```
oro: seconds, line 6: in argument 1 of io.print_int: a `case` takes apart a value of one variant, and this one tests a value of Switch for a constructor of Light: two variants are two sets, whatever their shapes (ADR 0196)
```

It is worth asking how the compiler could get this wrong. A light is held as a number, 0 for
`'red`, 1 for `'green`, and a switch is held as a number too, 1 for `'on` ([§43.2](becomes.md#what-a-variant-becomes)). Compare the two
numbers and `'on` *is* `'green`: the answer is 25, and nothing in the machine objects. The number is
the tag's place in its own variant, and it says nothing of which variant. (The compiler did get it
wrong until 2026-11-29.) So two variants are two sets however alike their members look, and
a value of one becomes a value of the other only by a `case` that says which member is which.

## 11.5 A case that carries a value

A shape is a circle with a radius, or a square with a side, or a point with nothing. The
alternatives do not hold the same information, so each tag says what comes with it:

<!-- file docs/book/code/data/shape.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

fn area(s) { case s { 'circle(r) -> 3 * r * r; 'square(w) -> w * w; 'point -> 0 } }

fn name(s) { case s { 'circle(r) -> "circle"; 'square(w) -> "square"; 'point -> "point" } }

export fn main() {
    io.print_int(area('circle(10)))
    io.print_int(area('square(4)))
    io.print_int(area('point))
    io.print_line(name('square(4)))
}
```

<!-- run go docs/book/code/data/shape.oro -->
```
300
16
0
square
```

`'circle(Int)` in the declaration says a circle carries an integer. `'circle(10)` makes one.
And in a `case`, **`'circle(r) ->` is a pattern**: if the value is a circle, call what it
carries `r` and evaluate this arm. `r` exists only in that arm. In the `'square` arm there is
no `r` to misuse, and in the `'point` arm there is nothing at all.

That is the difference from "a struct with a kind field and a radius field and a side field",
which is how this is done without variants. There, every shape has a radius, and reading a
square's radius gives you garbage. Here a radius can be *reached* only where the value is
known to be a circle. The check and the access are one construct, so they cannot be separated
or forgotten.

A tag carries one value or none, and what it carries is a set: `Int`, `String`, `Bool`,
another variant, a range or a tuple. The last two each have something to teach.

### A range in a tag

A fuel gauge reports a level between 0 and 100 litres, or reports nothing because its sensor is
unplugged. Write the level as an `Int`, and ask how much room is left in the tank:

<!-- file docs/book/code/data/no-tank.oro -->
```oro
set Tank = 'level(Int) ∪ 'unknown

// how many more litres fit in a tank of 100
fn room(t ∈ Tank) (0..100) { case t { 'level(l) -> 100 - l; 'unknown -> 0 } }

export fn after(reading ∈ Int) (0..100) { room('level(reading)) }
```

<!-- gen go docs/book/code/data/no-tank.oro -->
```
oro: room, line 4: the body does not establish 0 <= result && result <= 100; its result is [-inf, +inf]
```

The declaration said a level is any integer, so `100 - l` is any integer too, and the result's
`0..100` is a claim nobody can keep. The fault is in the first line: a level is not any integer.
[Chapter 5](integers.md) wrote that knowledge as a range in a header, and a tag takes a range the same way:

<!-- file docs/book/code/data/tank.oro -->
```oro
use io

set Tank = 'level(0..100) ∪ 'unknown

// how many more litres fit in a tank of 100
fn room(t ∈ Tank) (0..100) { case t { 'level(l) -> 100 - l; 'unknown -> 0 } }

export fn main() {
    io.print_int(room('level(30)))
    io.print_int(room('unknown))
}
```

<!-- run go docs/book/code/data/tank.oro -->
```
70
0
```

**In the `'level(l)` arm, `l` is known to be in 0..100**, so `100 - l` is too, and the result's
claim is proven. The range does two jobs, as a parameter's range does. Inside `room` it is a fact to use.
At every call it is a debt to pay:

<!-- file docs/book/code/data/no-level.oro -->
```oro
use io

set Tank = 'level(0..100) ∪ 'unknown

fn room(t ∈ Tank) (0..100) { case t { 'level(l) -> 100 - l; 'unknown -> 0 } }

export fn main() {
    io.print_int(room('level(250)))
}
```

<!-- gen go docs/book/code/data/no-level.oro -->
```
oro: main, line 8: what `'level` carries in room's parameter t is declared in 0..100, and a call passes 250
```

The 0..100 is `'level`'s, and so the message speaks of what `'level` carries. A number that is not
known while compiling owes the same, and an unchecked reading does not pay it:

<!-- file docs/book/code/data/no-reading.oro -->
```oro
set Tank = 'level(0..100) ∪ 'unknown

fn room(t ∈ Tank) (0..100) { case t { 'level(l) -> 100 - l; 'unknown -> 0 } }

export fn after(reading ∈ Int) (0..100) { room('level(reading)) }
```

<!-- gen go docs/book/code/data/no-reading.oro -->
```
oro: after, line 5: what `'level` carries in room's parameter t is in 0..100, which is not proven here
```

The sensor may say anything, so the program has to look before it believes. Test the reading, and
make a `'level` only where the test passed:

<!-- file docs/book/code/data/reading.oro -->
```oro
set Tank = 'level(0..100) ∪ 'unknown

fn room(t ∈ Tank) (0..100) { case t { 'level(l) -> 100 - l; 'unknown -> 0 } }

export fn after(reading ∈ Int) (0..100) {
    room(if reading >= 0 && reading <= 100 { 'level(reading) } else { 'unknown })
}
```

<!-- gen go docs/book/code/data/reading.oro -->
```go
func DataAfter(v0 *big.Int) int {
    v2 := (big.NewInt(int64(0)))
    var v11 int
    if ((v0.Cmp(v2) >= 0) && (v0.Cmp((big.NewInt(int64(100)))) <= 0)) {
        v11 = (100 - (int(v0.Int64())))
    } else {
        v11 = 0
    }
    return v11
}
```

This is the shape to copy for anything that comes from outside: one place tests the raw value and
turns it into a variant, and everything after that place holds a `'level`, which cannot be out
of range, or an `'unknown`, which cannot be subtracted from. (`reading ∈ Int` is any integer at
all, so the Go compares it as one; the level it becomes is a machine word. No `Tank` is left in
the Go: [§43.2](becomes.md#what-a-variant-becomes) shows where it went.)

A tag alone owes nothing. `'level(250)` is a perfectly good value, of the variant whose levels go
that high. It is refused only where it is said to be a `Tank`.

### Two values in a tag

A rectangle has a width *and* a height: an "and" inside an "or". Write the two sets between
the tag's parentheses, with a comma. Here is the declaration, and a first attempt at a
rectangle:

<!-- file docs/book/code/data/no-half-rect.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(w, h) -> w * h
        'point -> 0
    }
}

export fn main() {
    io.print_int(area('rect(3)))
}
```

<!-- gen go docs/book/code/data/no-half-rect.oro -->
```
oro: main, line 14: in argument 1 of io.print_int: what `'rect` carries in area's parameter s: an integer literal is Int, but Int × Int is required here
```

`Int × Int` is how the compiler writes the set of pairs of integers ([§12.4](option.md#why-they-are-called-products-and-sums) says why it is a
multiplication sign), and 3 is not a pair. A rectangle with a width and no height cannot be
handed to `area`. With both:

<!-- file docs/book/code/data/rect.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(w, h) -> w * h
        'point -> 0
    }
}

export fn main() {
    io.print_int(area('rect(3, 4)))
    io.print_int(area('circle(2)))
    io.print_int(area('point))
}
```

<!-- run go docs/book/code/data/rect.oro -->
```
12
12
0
```

`'rect(3, 4)` makes a rectangle, and the arm `'rect(w, h) ->` names its two measurements, as
`'circle(r) ->` named the circle's one.

The message above said *pairs*, and that is the whole of the rule: **a tag still carries one
value, and two values written in its parentheses are one pair.** `'rect(3, 4)` is
`'rect((3, 4))`, the tag given [§11.1](#two-answers-at-once)'s pair, and the comma is only a shorter way to write it.
So a pair that already exists goes in whole, and an arm may take it whole:

<!-- file docs/book/code/data/rect-whole.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(p) -> p[0] * p[1]
        'point -> 0
    }
}

export fn main() {
    side = (5, 6)
    io.print_int(area('rect(side)))
    io.print_int(area('rect((7, 8))))
    io.print_int(area('rect(3, 4)))
}
```

<!-- run go docs/book/code/data/rect-whole.oro -->
```
30
56
12
```

Three spellings of one thing. `'rect(side)` gives the tag a pair by its name. `'rect((7, 8))`
writes the pair out in its own parentheses: the outer ones are the tag's, the inner ones the
pair's. `'rect(3, 4)` leaves the inner ones out. In the arm, `p` is the pair, and `p[0]` and
`p[1]` are its parts by their numbers, as [§43.1](becomes.md#a-tuple-is-not-a-thing) read one. The declaration may be written
either way too: `'rect((Int, Int))` is the same set.

The rule reads in both directions, so a circle given two numbers has been given a pair:

<!-- file docs/book/code/data/no-two-circle.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(w, h) -> w * h
        'point -> 0
    }
}

export fn main() {
    io.print_int(area('circle(3, 4)))
}
```

<!-- gen go docs/book/code/data/no-two-circle.oro -->
```
oro: main, line 14: in argument 1 of io.print_int: what `'circle` carries in area's parameter s: (Int, Int) is a tuple, but Int is required here: take it apart with `(x1, x2) = …`
```

A tuple of three is never a tuple of two, and that stays true inside a tag. With
`area('rect(3, 4, 5))` as the call:

<!-- file docs/book/code/data/no-three-rect.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn area(s ∈ Shape) (Int) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(w, h) -> w * h
        'point -> 0
    }
}

export fn main() {
    io.print_int(area('rect(3, 4, 5)))
}
```

<!-- gen go docs/book/code/data/no-three-rect.oro -->
```
oro: main, line 14: what `'rect` carries in area's parameter s: (Int, Int, Int) is of 3 values, but Int × Int is required here, of 2
```

A rectangle with a depth is not a `Shape`, and the header says `s` is one. As with the tank's
level, the debt falls due where the value is said to be in the variant.

Without the variant, a shape would be a kind number and two measurements, and every function
would have to remember that a circle's second measurement means nothing. Here a circle has
one number, a rectangle two and a point none, and no arm can reach what its case does not
have.

## 11.6 One case, and a number gets a unit

On 23 July 1983 an Air Canada Boeing 767, Flight 143 from Montreal to Edmonton, ran out of fuel
at 41,000 feet. Its fuel gauges were not working that day, so the fuel in its tanks had been
measured by hand, in litres, and turned into a weight by multiplying. The flight needed 22,300
kilograms. The 767 was the airline's first aircraft to count its fuel in kilograms, the figure
the crews were used to multiplying by was 1.77, and 1.77 is what a litre of jet fuel weighs in
*pounds*. In kilograms it weighs about 0.8. The sum was done more than once, each time with
1.77, and the aircraft left with about 22,300 pounds aboard, less than half of what it needed.
Captain Robert Pearson glided it down to a disused air force runway at Gimli, Manitoba. Nobody
was killed, and the aircraft has been the Gimli Glider ever since.

No number in that story was miscalculated. 22,300 was the right number. What failed is that a
number does not say what it counts, so 22,300 pounds could stand where 22,300 kilograms were
meant and nothing objected.

A variant may have **one case**, and this is what one case is for. Give each unit a set of its
own:

<!-- file docs/book/code/data/no-pounds.oro -->
```oro
use io

set Kilograms = 'kg(0..120000)
set Pounds = 'lb(0..250000)

fn enough(needed ∈ Kilograms, loaded ∈ Kilograms) (Bool) {
    case needed { 'kg(n) -> case loaded { 'kg(l) -> l >= n } }
}

export fn main() {
    io.print_line(if enough('kg(22300), 'lb(22300)) { "go" } else { "stay" })
}
```

<!-- gen go docs/book/code/data/no-pounds.oro -->
```
oro: main, line 11: enough's loaded is a value of Pounds, but Kilograms is required here
```

`'kg(0..120000)` is a tag that carries a range, as `'level(0..100)` was, and `Kilograms` is the
set of those and nothing else. `enough` asks for two of them. `'lb(22300)` is a value of
`Pounds`, and the program is refused on the line that hands it over. The mistake of 1983 is a
sentence the compiler will not read.

A bare number is refused as well. It says no unit at all:

<!-- file docs/book/code/data/no-single.oro -->
```oro
use io

set Kilograms = 'kg(0..120000)
set Pounds = 'lb(0..250000)

fn enough(needed ∈ Kilograms, loaded ∈ Kilograms) (Bool) {
    case needed { 'kg(n) -> case loaded { 'kg(l) -> l >= n } }
}

export fn main() {
    io.print_line(if enough(22300, 22300) { "go" } else { "stay" })
}
```

<!-- gen go docs/book/code/data/no-single.oro -->
```
oro: main, line 11: enough's needed: an integer literal is Int, but Kilograms is required here
```

So pounds become kilograms in one place only, a function whose header says both, and the factor
is written once. A pound is 0.45359237 kilograms, exactly, by an agreement of 1959:

<!-- file docs/book/code/data/single.oro -->
```oro
use io

set Kilograms = 'kg(0..120000)
set Pounds = 'lb(0..250000)

fn in_kg(p ∈ Pounds) (Kilograms) {
    case p { 'lb(n) -> 'kg(n * 45359237 / 100000000) }
}

fn enough(needed ∈ Kilograms, loaded ∈ Kilograms) (Bool) {
    case needed { 'kg(n) -> case loaded { 'kg(l) -> l >= n } }
}

export fn main() {
    io.print_line(if enough('kg(22300), in_kg('lb(22300))) { "go" } else { "stay" })
    io.print_line(if enough('kg(22300), in_kg('lb(49200))) { "go" } else { "stay" })
}
```

<!-- run go docs/book/code/data/single.oro -->
```
stay
go
```

`in_kg` opens the pounds, computes, and closes the answer as kilograms. (`/` drops the fraction,
so the tank is never counted fuller than it is.) 22,300 pounds are 10,115 kilograms, and the
aircraft stays. 49,200 pounds are enough.

A `case` over a set of one case has one arm, and it is still the only way in: `'kg(n) ->` names
the number, and there is no reading it without saying which unit it is in.

What does the name cost when the program runs? Ask for the Go of a function a host can call:

<!-- file docs/book/code/data/fuel.oro -->
```oro
set Kilograms = 'kg(0..120000)
set Pounds = 'lb(0..250000)

fn in_kg(p ∈ Pounds) (Kilograms) {
    case p { 'lb(n) -> 'kg(n * 45359237 / 100000000) }
}

fn enough(needed ∈ Kilograms, loaded ∈ Kilograms) (Bool) {
    case needed { 'kg(n) -> case loaded { 'kg(l) -> l >= n } }
}

export fn ready(needed ∈ 0..120000, loaded ∈ 0..250000) (Bool) {
    enough('kg(needed), in_kg('lb(loaded)))
}
```

<!-- gen go docs/book/code/data/fuel.oro -->
```go
func DataReady(v0 int, v1 int) bool {
    return (((v1 * 45359237) / 100000000) >= v0)
}
```

Two integers, one multiplication, one division, one comparison. With several cases a tag is a
small number kept beside what it carries, so the program can ask which case it has. With one
case there is nothing to ask, and nothing is kept. The unit is checked while compiling and is
gone afterwards.

## What to remember

- **A tuple is several values at once**: `(a, b)`, any number of parts, any kinds. `()` is
  the tuple of none.
- **A pattern takes it apart**: `(q, r) = e`. One part is `e[0]`, its number written out.
- **A tuple result is written part by part**, `(Int, Int)` or `(q ∈ 0..1000, r ∈ 0..999)`,
  and each part's set is its own claim. It is the host's several results.
- **A variant is exactly one of several tagged cases**: `set Light = 'red ∪ 'green ∪ 'amber`.
  A tag starts with a quote. `∪` is typed `\cup`.
- **A tag may carry one value**: `'circle(Int)`. `'circle(10)` makes one. What it carries is a
  set, and may be a range, `'level(0..100)`: a fact in the `case` arm that reads it, and a debt
  wherever a value is said to be in the variant.
- **Two values in a tag are one pair**: `'rect(Int, Int)`, made as `'rect(3, 4)` and taken
  apart as `'rect(w, h)`. It is `'rect((3, 4))` with the pair's own parentheses left out, so a
  pair that has a name goes in whole, `'rect(side)`.
- **`case v { 'circle(r) -> …; … }` asks which case it is** and names what it carries, in that
  arm only.
- **A variant of one case gives a number a unit**: `set Kilograms = 'kg(0..120000)`. A bare
  number, or another unit's, is refused where kilograms are wanted, and nothing is kept for the
  name when the program runs.
- **A `case` must cover every tag**, or say `else`. An unreachable `else` is refused too.

## Exercises

1. Write `min_max`, which takes two numbers and answers both, the smaller first. Take the answer
   apart and print its two parts.
2. A till holds pennies, nickels and dimes. Name the set of the three, write `cents`, and print
   the worth of one of each.
3. A shape is a square with its side or a circle with its radius. Write `corners`, which is 4 or
   0, and `size`, which is the number the shape carries.
4. One function waits a number of milliseconds, and somebody is about to hand it seconds. Give
   each a set, write `in_ms`, and wait thirty seconds. Then hand `wait` the seconds themselves
   and read the refusal.

### Answers

<!-- file docs/book/code/data/ex-min-max.oro -->
```oro
use io

fn min_max(a, b) { if a < b { (a, b) } else { (b, a) } }

export fn main() {
    (low, high) = min_max(8, 3)
    io.print_int(low)
    io.print_int(high)
}
```

<!-- run go docs/book/code/data/ex-min-max.oro -->
```
3
8
```

<!-- file docs/book/code/data/ex-coins.oro -->
```oro
use io

set Coin = 'penny ∪ 'nickel ∪ 'dime

fn cents(c) { case c { 'penny -> 1; 'nickel -> 5; 'dime -> 10 } }

export fn main() {
    io.print_int(cents('dime) + cents('nickel) + cents('penny))
}
```

<!-- run go docs/book/code/data/ex-coins.oro -->
```
16
```

<!-- file docs/book/code/data/ex-shapes.oro -->
```oro
use io

set Shape = 'square(0..100) ∪ 'circle(0..100)

fn corners(s) { case s { 'square(_) -> 4; 'circle(_) -> 0 } }

fn size(s) { case s { 'square(side) -> side; 'circle(radius) -> radius } }

export fn main() {
    io.print_int(corners('square(7)))
    io.print_int(corners('circle(3)))
    io.print_int(size('square(7)) + size('circle(3)))
}
```

<!-- run go docs/book/code/data/ex-shapes.oro -->
```
4
0
10
```

`corners` does not need what the shape carries, so its patterns say `_`.

<!-- file docs/book/code/data/ex-timeout.oro -->
```oro
use io

set Seconds = 's(0..3600)
set Millis = 'ms(0..3600000)

fn in_ms(t ∈ Seconds) (Millis) { case t { 's(n) -> 'ms(n * 1000) } }

fn wait(t ∈ Millis) (Int) { case t { 'ms(n) -> n } }

export fn main() {
    io.print_int(wait(in_ms('s(30))))
}
```

<!-- run go docs/book/code/data/ex-timeout.oro -->
```
30000
```

And with `wait('s(30))` in `main`:

<!-- file docs/book/code/data/ex-no-timeout.oro -->
```oro
use io

set Seconds = 's(0..3600)
set Millis = 'ms(0..3600000)

fn in_ms(t ∈ Seconds) (Millis) { case t { 's(n) -> 'ms(n * 1000) } }

fn wait(t ∈ Millis) (Int) { case t { 'ms(n) -> n } }

export fn main() {
    io.print_int(wait('s(30)))
}
```

<!-- gen go docs/book/code/data/ex-no-timeout.oro -->
```
oro: main, line 11: wait's t is a value of Seconds, but Millis is required here
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tuples-and-variants). What other languages do about it is in [Coming from another language](languages.md#tuples-and-variants).

Next: [chapter 12](option.md), Something or nothing, and patterns.

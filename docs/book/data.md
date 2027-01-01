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

Along the way: why a function with two results needs no new idea, the most expensive mistake
in the history of programming languages (its inventor's words), why these are called products
and sums, and what a compiler can check for you once it knows all the cases.

The examples are in [code/data/](code/data/). `go run docs/book/check.go docs/book/data.md`
re-runs every block. Checked 2026-12-23.

---

## 11.1 Two answers at once

[Chapter 7](integers.md) divided 17 by 5 twice: `17 / 5` for the quotient and `17 % 5` for the remainder. They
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
a number in it. "A place, or nothing" is a real thing to want, and [§11.7](#something-or-nothing) is where it is
written.

You have been using tuples since [chapter 2](fn.md) without the word. A function's parameter list
`(a, b)` is a tuple pattern, and its argument list `(17, 5)` is a tuple. And [chapter 5](choice.md)'s `()`,
"nothing", is the tuple with no parts.

---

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
integer, and a host may hand it any; [chapter 7](integers.md) is why.) JavaScript cannot, so there the compiler returns a small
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

Each part's set is a claim ([chapter 7](integers.md)), and each is proven separately: the quotient of a number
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

---

## 11.3 A tuple is not a thing

In many languages a pair is an object: memory is set aside for it, the two values are copied
in, and later they are read back out. Here a tuple is a way of *writing* a program. Watch what
the compiler, running the program ahead of time (chapters [2](fn.md) and [3](def.md)), does to it. The target is the tutorial one, where `h`, `x` and
`y` are unknown operations that stay as written.

<!-- file docs/book/code/data/gone.oro -->
```oro
fn pair(a, b) { (a, b) }

export fn first(u, v) { (a, b) = pair(u, v); a }

export fn swap(u, v) { (a, b) = (u, v); (b, a) }

export fn chosen(c, u, v) { (a, b) = if c { (u, v) } else { (v, u) }; h(a, b) }

export fn once(u) { (a, b) = (x(u), y(u)); h(a, a) }
```

<!-- oro tutorial docs/book/code/data/gone.oro -->
```oro
first =
fn(u, v) { u }
swap =
fn(u, v) { (v, u) }
chosen =
fn(c, u, v) { (v1, v2) = if c { (u, v) } else { (v, u) }; h(v1, v2) }
once =
fn(u) { a = x(u); h(a, a) }
```

- `first` built a pair and took its first part. What is left is `u`. No pair.
- `swap` took a pair apart and built another. One pair is left, the result, because that is
  what the function returns.
- `chosen` picked one of two pairs with an `if`. What is left still says `(u, v)`, but builds no
  pair: `(v1, v2) = if …` gives two names a value each, whichever branch runs. What comes after,
  the call of `h`, is written once and not once in each branch. (On Go it is two variables, set
  in both arms of one `if`.)
- `once` built a pair of two computations and used the first part twice. `x(u)` is computed
  once and named. `y(u)` was never used and is gone (the tutorial target says `y` is pure).

Taking a tuple apart is the same act as calling a function: put each value where its name is.
That is why nothing had to be added to the compiler to run them.

The same on a real target. `back` puts a division back together:

<!-- file docs/book/code/data/back.oro -->
```oro
fn divmod(a ∈ 0..1000, b ∈ 1..1000) { (a / b, a % b) }

export fn back(a ∈ 0..1000, b ∈ 1..1000) (Int) {
    (q, r) = divmod(a, b)
    q * b + r
}
```

<!-- gen go docs/book/code/data/back.oro -->
```go
func DataBack(v0 int, v1 int) int {
    return (((v0 / v1) * v1) + (v0 % v1))
}
```

Four arithmetic operations. `divmod` is gone, its tuple is gone, the pattern is gone.

Two tuples are equal when their parts are, in order: [chapter 5](choice.md)'s diagonal, part by part.
`(a, b) == (c, d)` is `a == c && b == d`, and since a tuple is gone by the time the program
runs, that is all that is left of it:

<!-- file docs/book/code/data/same.oro -->
```oro
fn divmod(a ∈ 0..1000, b ∈ 1..1000) { (a / b, a % b) }

export fn same(a ∈ 0..1000, b ∈ 1..1000, c ∈ 0..1000) (Bool) { divmod(a, b) == divmod(c, b) }
```

<!-- gen go docs/book/code/data/same.oro -->
```go
func DataSame(v0 int, v1 int, v2 int) bool {
    v4 := (v0 % v1)
    v6 := (v2 % v1)
    return (((v0 / v1) == (v2 / v1)) && (v4 == v6))
}
```

The quotients first, and the remainders only if the quotients agreed: `&&` waits ([chapter 5](choice.md)).

**What a tuple cannot do.** It has no "length", and no operations of its own beyond `==` and asking for
a part by its number, written out: `divmod(17, 5)[1]` is 2. A pattern is the usual way in, since it
names the parts. A position that is computed is refused: the parts may be of different kinds, so
which kind would it be? And a tuple cannot be
the set of a *parameter*; a function that wants two values takes two parameters, which is the
same thing. Tuples of tuples, and tuples stored in tables, come with [chapter 14](tables.md).

---

## 11.4 One of several

A traffic light is red, green or amber. Never two, never none, never a fourth thing.

How would you write that with what you have? [Chapter 8](bits.md)'s answer is an integer: 0 for red, 1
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
[chapter 7](integers.md)'s set notation, typed `\cup`: the set `Light` has exactly these three members. The
declaration is what makes the tags exist.

**`case l { 'red -> …; 'green -> …; 'amber -> … }` asks which one.** [Chapter 5](choice.md)'s `case` chose
by testing conditions in order. This form is given a value after the word `case`, and each arm
starts with a tag instead of a condition. The arm whose tag matches is the answer.

`next` is the whole behaviour of the light as a table: after red, green; after green, amber;
after amber, red. Three steps come back to red, and the output shows it. A thing with a fixed
set of states and a rule for moving between them is a **state machine**, and a variant with a
`case` is the most direct way there is to write one.

---

## 11.5 Every case, or the program is refused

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
`'red`, 1 for `'green`, and a switch is held as a number too, 1 for `'on` ([§11.9](#what-a-variant-becomes)). Compare the two
numbers and `'on` *is* `'green`: the answer is 25, and nothing in the machine objects. The number is
the tag's place in its own variant, and it says nothing of which variant. (The compiler did get it
wrong until 2026-11-29.) So two variants are two sets however alike their members look, and
a value of one becomes a value of the other only by a `case` that says which member is which.

---

## 11.6 A case that carries a value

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
[Chapter 7](integers.md) wrote that knowledge as a range in a header, and a tag takes a range the same way:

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
the Go: [§11.9](#what-a-variant-becomes) shows where it went.)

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

`Int × Int` is how the compiler writes the set of pairs of integers ([§11.11](#why-they-are-called-products-and-sums) says why it is a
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
`p[1]` are its parts by their numbers, as [§11.3](#a-tuple-is-not-a-thing) read one. The declaration may be written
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

---

## 11.7 Something or nothing

The most useful variant has two cases, and almost every program needs it. Is this character a
digit, and if so which?

<!-- file docs/book/code/data/maybe.oro -->
```oro
use io

set Maybe(T) = 'just(T) ∪ 'nothing

fn digit_of(c ∈ 0..127) { if c >= 48 && c <= 57 { 'just(c - 48) } else { 'nothing } }

fn show(m) {
    case m {
        'just(d) -> io.print_int(d)
        'nothing -> io.print_line("not a digit")
    }
}

export fn main() {
    show(digit_of(55))
    show(digit_of(65))
    show(digit_of(48))
}
```

<!-- run go docs/book/code/data/maybe.oro -->
```
7
not a digit
0
```

Character 55 is `7` ([chapter 10](text.md): the digit `d` is 48 + d). Character 65 is `A`. Character 48
is `0`, and that third line is the reason this section exists. The digit zero and "not a
digit" are different answers. A function that returned a bare integer would have to pick some
number to mean "no", and whichever it picks (0, −1, 999) is a number some caller will
eventually mistake for an answer.

**`Maybe(T)`** has a parameter: `T` stands for whatever set the `'just` case carries. It is
one declaration for "an integer or nothing", "a string or nothing", and so on. (A set with a
parameter is a function from sets to sets; [chapter 3](def.md)'s "a definition is an abbreviation"
covers it.)

Most languages answer this question with a special value that every reference may secretly
be: `null`, `nil`, `None`. Its inventor, Tony Hoare, put it into ALGOL W in 1965 "because it
was so easy to implement", and in 2009 called it his billion-dollar mistake. The trouble is
not that absence exists. It is that with `null`, *every* value might be absent and nothing in
the program says which ones, so every use is a possible crash. With `Maybe`, only the values
declared so can be absent, and the only way to reach the inside is a `case` that has a
`'nothing` arm. Forgetting to check is not a bug you find in production. It does not compile.

The cousin of `null` is the *magic value*: an ordinary value that a program agrees to read as
"none". A security researcher in California ordered the licence plate `NULL` in 2016, half hoping
that a plate reader's database would lose his tickets. It did the opposite. The system that
collected unpaid fines stored a ticket whose plate could not be read as the text "NULL", so every
such ticket in the state became his, and he was billed for twelve thousand dollars of other
people's parking. People whose surname is Null report forms that will not accept it. Wherever one
value of a set is given a second meaning, some real member of the set turns out to have that
value. A `'none` is not a string and not a plate; it is a different case, and nothing can be
mistaken for it.

You do not have to declare this one. The language has it ready-made as **`'some(v)`** and
**`'none`**:

<!-- file docs/book/code/data/option.oro -->
```oro
export fn or_zero(n ∈ 0..9) (Int) {
    found = if n > 4 { 'some(n) } else { 'none }
    case found { 'some(v) -> v; 'none -> 0 }
}
```

<!-- gen go docs/book/code/data/option.oro -->
```go
func DataOrZero(v0 int) int {
    if (v0 > 4) {
        return v0
    }
    return 0
}
```

Two values of a variant are equal when they have the same tag and, where the tag carries a value,
equal values: `'none == 'none`, `'some(5) == 'some(5)`, and `'some(5)` is neither `'some(6)` nor
`'none`. The tag is compared first, so a payload is compared only when there is one on both sides:

<!-- file docs/book/code/data/five.oro -->
```oro
export fn five(n ∈ 0..9) (Bool) {
    found = if n > 4 { 'some(n) } else { 'none }
    found == 'some(5)
}
```

<!-- gen go docs/book/code/data/five.oro -->
```go
func DataFive(v0 int) bool {
    return ((v0 > 4) && (v0 == 5))
}
```

No tag is left. `found` was made by `if n > 4`, so "the tag is `'some`'s" is that test, and the
payload where it is `'some` is `n` itself: the comparison is `n > 4 && n == 5`. A variant whose tag
depends on the run is taken apart inside the choice that made it; [§11.9](#what-a-variant-becomes) looks at it squarely.

**The library answers this way.** [Chapter 9](numbers.md) wrote a double as a text, `double.decimal`, and left
the way back for here. `double.read` gives the double nearest the number a text says. Not every
text says a number, so it answers an `Option(F64)`:

<!-- file docs/book/code/doubles/read.oro -->
```oro
use io
use double

fn shown(s ∈ String) (String) {
    case double.read(s) {
        'some(x) -> double.decimal(x)
        'none    -> "no number"
    }
}

export fn main() {
    io.print_line(shown("2.5"))
    io.print_line(shown("6.02e23"))
    io.print_line(shown("0.1000000000000000055511151231257827"))
    io.print_line(shown("-0.30000000000000004"))
    io.print_line(shown(".5"))
    io.print_line(shown("1e999"))
    io.print_line(shown("twelve"))
}
```

<!-- run go docs/book/code/doubles/read.oro -->
```
2.5
6.02e+23
0.1
-0.30000000000000004
no number
no number
no number
```

<!-- run windows docs/book/code/doubles/read.oro -->
```
2.5
6.02e+23
0.1
-0.30000000000000004
no number
no number
no number
```

The third text has thirty-four digits after the point, and the double nearest to it is the one
nearest to a tenth, which is printed as `0.1`. The fourth is read back to the very double that
`0.1 + 0.2` gave: reading is the inverse of `double.decimal`, so a double written out and read
again is the same double. A digit must stand before the point, so `.5` is no number here; and
`1e999` is past the greatest double, so there is nothing near it to answer.

Reading a decimal correctly is harder than it looks, because the nearest double may be decided by
the thirtieth digit. William Clinger's paper of 1990, *How to read floating point numbers
accurately*, showed which texts can be read with one multiplication or one division of two
doubles that are exact, and so rounded once: those with at most 2⁵³ in their digits and a power
of ten of at most 22. The library reads those that way. The rest it gives to the host's reader,
and on Windows, which has none, to a reader of its own written in whole numbers.

### A plain value where an `Option` is taken

A function that takes something or nothing says so in its header, `d ∈ Option(0..9)`. A caller who
has a digit writes `'some(7)`, and at a call that word can only be that word: a 7 given where a
digit or nothing is taken cannot mean nothing. So **an argument that is a plain value, at a
parameter whose set is `Option(T)`, is `'some` of itself**:

<!-- file docs/book/code/data/plain.oro -->
```oro
use io

fn shown(d ∈ Option(0..9)) (Int) { case d { 'some(v) -> v; 'none -> -1 } }

export fn main() {
    io.print_int(shown('some(7)))
    io.print_int(shown(7))
    io.print_int(shown('none))
}
```

<!-- run go docs/book/code/data/plain.oro -->
```
7
7
-1
```

The word left out changes nothing of what is owed. `'some` carries a digit, so the plain value
must be one:

<!-- file docs/book/code/data/no-plain-range.oro -->
```oro
use io

fn shown(d ∈ Option(0..9)) (Int) { case d { 'some(v) -> v; 'none -> -1 } }

export fn main() {
    io.print_int(shown(12))
}
```

<!-- gen go docs/book/code/data/no-plain-range.oro -->
```
oro: main, line 6: what `'some` carries in shown's parameter d is declared in 0..9, and a call passes 12
```

The program wrote no `'some`, and the message says one: 12 stands for `'some(12)`, and `shown('some(12))`
is refused in the same words.

This is a rule for arguments, and for nothing else. **An answer says which it is.** A function
that answers a number on one side and `'none` on the other is refused, as [§11.1](#two-answers-at-once)'s two shapes
were:

<!-- file docs/book/code/data/no-plain-answer.oro -->
```oro
export fn large(n ∈ 0..9) (Option(0..9)) {
    if n > 4 { n } else { 'none }
}
```

<!-- gen go docs/book/code/data/no-plain-answer.oro -->
```
oro: large, line 2: one arm of a choice gives Int and another an Option: no set holds both
```

Write `'some(n)` and it is accepted. The same holds for what a table holds, for a record's field
([chapter 12](records.md)) and for what a tag carries. The reason is the reader. At a call, the header that says
`Option` is the one the call names. In a body, an arm that says `n` beside one that says `'none`
reads as two different sets, and one would have to find the header to learn that it is one. Where
a `case` will read the value, the word that the `case` matches is written.

One more limit: where `T` is itself an `Option`, nothing is put. A `'none` given at
`Option(Option(Int))` could be the outer nothing or `'some` of the inner one, and which is meant
is the program's to say.

The rule earns its place at the edge of a program. A host is full of functions that take "a text
or nothing", "a handle or nothing" ([chapter 24](targets.md), [chapter 27](c.md)), and a
program that has the text gives it as it is.

Looking something up in a map ([chapter 16](maps.md)) answers with it, and [chapter 17](failures.md)'s failures are the
same shape with a reason attached to the "nothing".

---

## 11.8 A pattern is a set

So far a pattern has been a tag. An integer has no tags, and yet the oldest choice in programming
is a choice on a number. How many days has a month?

<!-- file docs/book/code/data/days.oro -->
```oro
use io

fn days(m ∈ 1..12, leap ∈ Bool) (28..31) {
    case m {
        2 if leap -> 29
        2         -> 28
        4         -> 30
        6         -> 30
        9         -> 30
        11        -> 30
        x ∈ 1..12 -> 31
    }
}

export fn main() {
    io.print_int(days(2, true))
    io.print_int(days(2, false))
    io.print_int(days(4, false))
    io.print_int(days(12, false))
}
```

<!-- run go docs/book/code/data/days.oro -->
```
29
28
30
31
```

Every form on the left of an arrow **names a subset of the value's set**:

| pattern | the values it matches | |
|---|---|---|
| `_` | all of them | binds nothing |
| `x` | all of them | calls the value `x` |
| `2` | {2} | an integer, `true`/`false`, or a string in quotes |
| `x ∈ 1..12` | those in the range | and `x` is known to be in it |
| `'c(p)` | the tag `c`, with a payload `p` matches | `p` is any pattern of this table; `'c(p, q)` is `'c((p, q))` |
| `(p, q)` | the pairs whose parts `p` and `q` match | the product of the two sets |
| `p if φ` | those `p` matches where `φ` is true | a *guard* |

Arms are tried from the top, so an arm receives what its pattern matches **minus everything the
arms above took**. In `days`, the third line's `2` means *February in a year that is not leap*
without saying so, and the last line's `x ∈ 1..12` means *the seven long months*. Written as sets,
the arms cut the value's set into disjoint pieces, a **partition**, and a `case` is a function
defined piece by piece. Two questions decide whether that definition is any good, and the compiler
answers both.

**Do the pieces cover the set?** This `case` has no `else`, and three arms for seven remainders:

<!-- file docs/book/code/data/no-cover.oro -->
```oro
export fn name(n ∈ 0..1000) (Int) {
    case n % 7 {
        0 -> 10
        1 -> 20
        5 -> 30
    }
}
```

<!-- gen go docs/book/code/data/no-cover.oro -->
```
oro: name, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: n % 7 = 5 does not follow
  known: 0 <= n, n <= 1000
  false at: n = 6
  run at n = 6: false there
```

Write all seven and it compiles, with no `else`, because a remainder by 7 *is* one of 0 to 6. Look
at what it compiles to:

<!-- file docs/book/code/data/mod7.oro -->
```oro
export fn name(n ∈ 0..1000) (Int) {
    case n % 7 {
        0 -> 10
        1 -> 20
        2 -> 30
        3 -> 40
        4 -> 50
        5 -> 60
        6 -> 70
    }
}
```

<!-- gen go docs/book/code/data/mod7.oro -->
```go
…
    if (v2 == 0) {
        return 10
    }
    if (v2 == 1) {
        return 20
```

There are six comparisons for seven arms. The last arm has no test, because the compiler has
proved that nothing else can arrive there: not 0, not 1, …, not 5, and between 0 and 6. A `switch`
in C with no `default` would have run off the end for a value you forgot. Here the forgotten value
is a refusal, and the one you did not forget costs nothing.

**Does every piece have something in it?** An arm whose values were all taken above it can never
run, and it is nearly always a mistake:

<!-- file docs/book/code/data/no-dead-arm.oro -->
```oro
export fn f(n ∈ 0..100) (Int) {
    case n {
        x ∈ 0..9 -> 1
        5        -> 2
        else     -> 3
    }
}
```

<!-- gen go docs/book/code/data/no-dead-arm.oro -->
```
oro: docs/book/code/data/no-dead-arm.oro: f: case: the arm 5 can never be chosen: every value it matches is taken by the arms above it
```

This is the warning [chapter 5](choice.md)'s `wrong_order` could not get. There the guards were arbitrary
conditions. Here the patterns are sets, and "is this one inside the union of those" is a question
with an answer.

A string in quotes is a pattern too, the set holding that one string. There are more strings than anyone can list,
so arms of literals alone never cover them:

<!-- file docs/book/code/data/no-verb.oro -->
```oro
export fn code(verb ∈ String) (0..3) {
    case verb {
        "get" -> 1
        "put" -> 2
    }
}
```

<!-- gen go docs/book/code/data/no-verb.oro -->
```
oro: code, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: verb = "put" does not follow
```

The last arm must take everything that is left: `_`, a name, or `else`.

<!-- file docs/book/code/data/verb.oro -->
```oro
use io

fn code(verb ∈ String) (0..3) {
    case verb {
        "get"    -> 1
        "put"    -> 2
        "delete" -> 3
        _        -> 0
    }
}

export fn main() {
    io.print_int(code("put"))
    io.print_int(code("delete"))
    io.print_int(code("patch"))
}
```

<!-- run go docs/book/code/data/verb.oro -->
```
2
3
0
```

Each arm's test is the `==` of [chapter 10](text.md), so two strings match when they are the same characters, on every target.
A string written twice is a dead arm, as `5` was above.

### Guards

A guard is any condition, so it can say what a set cannot. Here is the old interview question, as
a partition of 1..100:

<!-- file docs/book/code/data/fizzbuzz.oro -->
```oro
use io

fn fizz(n ∈ 1..100) (String) {
    case n {
        x if x % 15 == 0 -> "FizzBuzz"
        x if x % 5 == 0  -> "Buzz"
        x if x % 3 == 0  -> "Fizz"
        _                -> "."
    }
}

export fn main() {
    io.print_line(fizz(30))
    io.print_line(fizz(10))
    io.print_line(fizz(9))
    io.print_line(fizz(7))
}
```

<!-- run go docs/book/code/data/fizzbuzz.oro -->
```
FizzBuzz
Buzz
Fizz
.
```

An arm with a guard takes only some of its pattern's values, so by itself it covers nothing for
certain. Two guards can cover something together, and that is a claim about arithmetic, which the
logic of [chapter 19](proofs.md) decides. These two leave out 0:

<!-- file docs/book/code/data/no-guard-cover.oro -->
```oro
export fn sign(n ∈ -9..9) (Int) {
    case n {
        x if x > 0 -> 1
        x if x < 0 -> 2
    }
}
```

<!-- gen go docs/book/code/data/no-guard-cover.oro -->
```
oro: sign, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: n < 0 does not follow
  known: 0 <= n + 9, n <= 0
  false at: n = 0
  run at n = 0: false there
…
```

and these two do not:

<!-- file docs/book/code/data/guard-cover.oro -->
```oro
export fn sign(n ∈ -9..9) (Int) {
    case n {
        x if x > 0  -> 1
        x if x <= 0 -> 2
    }
}
```

### Products

A pattern on a pair is a pair of patterns, and it matches the product of their sets: `(0, _)` is
{0} × ℤ, a row, and `(0, 0)` one point. FizzBuzz is usually told as two questions at once, so ask
them at once:

<!-- file docs/book/code/data/fizzbuzz-pair.oro -->
```oro
use io

fn fizz(n ∈ 1..100) (String) {
    case (n % 3, n % 5) {
        (0, 0) -> "FizzBuzz"
        (0, _) -> "Fizz"
        (_, 0) -> "Buzz"
        _      -> "."
    }
}

export fn main() {
    io.print_line(fizz(30))
    io.print_line(fizz(10))
    io.print_line(fizz(9))
    io.print_line(fizz(7))
}
```

<!-- run go docs/book/code/data/fizzbuzz-pair.oro -->
```
FizzBuzz
Buzz
Fizz
.
```

The arms are now rectangles in the plane of (n % 3, n % 5). The compiler cuts each coordinate at
every end a pattern names, which leaves finitely many pieces, each wholly inside or wholly outside
every pattern, and it checks them piece by piece. So it knows exactly what the arms above leave, and
refuses a rectangle that lies inside them, as it refused the `5` above.

With no `_` at all, the arms must cover every pair the value can be. Here are the six pairs of a
remainder by 2 and a remainder by 3, each sent to the remainder by 6 it comes from:

<!-- file docs/book/code/data/crt.oro -->
```oro
use io

fn six(n ∈ 0..1000) (0..5) {
    case (n % 2, n % 3) {
        (0, 0) -> 0
        (1, 1) -> 1
        (0, 2) -> 2
        (1, 0) -> 3
        (0, 1) -> 4
        (1, 2) -> 5
    }
}

export fn main() {
    loop n = 0 {
        n < 12 -> { io.print_int(six(n)); again(n + 1) }
        else -> ()
    }
}
```

<!-- run go docs/book/code/data/crt.oro -->
```
0
1
2
3
4
5
0
1
2
3
4
5
```

Leave one pair out and the case is refused:

<!-- file docs/book/code/data/no-crt.oro -->
```oro
export fn six(n ∈ 0..1000) (0..5) {
    case (n % 2, n % 3) {
        (0, 0) -> 0
        (1, 1) -> 1
        (1, 0) -> 3
        (0, 1) -> 4
        (1, 2) -> 5
    }
}
```

<!-- gen go docs/book/code/data/no-crt.oro -->
```
oro: six, line 1: a case is not proven exhaustive: what its other arms leave is not inside its last arm: (n % 2 = 1 && n % 3 = 2) does not follow
  known: 0 <= n, n <= 1000
  false at: n = 2
  run at n = 2: false there
```

That the six pairs and the six remainders correspond one to one is the **Chinese remainder theorem**:
when m and n share no factor, a number below m·n is determined by its remainders by m and by n. It
first appears in Sunzi's *Mathematical Classic*, written in China between the third and fifth
centuries, as a puzzle about counting soldiers. The `case` above is that correspondence as a table,
and the compiler proved the table has no gap.

### Inside a tag

A tag's payload takes the same patterns, so the cases of an `'some` can be told apart in one
`case`:

<!-- file docs/book/code/data/payloads.oro -->
```oro
use io

fn describe(v) {
    case v {
        'some(0)         -> "zero"
        'some(d ∈ 1..9)  -> string_of(48 + d)
        'some(_)         -> "big"
        'none            -> "nothing"
    }
}

export fn main() {
    io.print_line(describe('some(0)))
    io.print_line(describe('some(7)))
    io.print_line(describe('some(70)))
    io.print_line(describe('none))
}
```

<!-- run go docs/book/code/data/payloads.oro -->
```
zero
7
big
nothing
```

A payload's pattern may be a tag too, and so may a tuple's parts. Leave a combination out and the
compiler names it:

<!-- file docs/book/code/data/no-nested-cover.oro -->
```oro
set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing

fn f(x ∈ Box) {
    case x {
        'full('a) -> 1
        'nothing  -> 3
    }
}

export fn run() { f('nothing) }
```

<!-- gen go docs/book/code/data/no-nested-cover.oro -->
```
oro: f, line 4: case is not exhaustive: 'full('b) is matched by no arm. Add the arm, or an `else`
```

With every combination there, no `else` is needed:

<!-- file docs/book/code/data/tag-in-tag.oro -->
```oro
use io

set Kind = 'a ∪ 'b
set Box = 'full(Kind) ∪ 'nothing

fn f(x) {
    case x {
        'full('a) -> 1
        'full('b) -> 2
        'nothing  -> 3
    }
}

fn add(a, b) {
    case (a, b) {
        ('some(x), 'some(y)) -> x + y
        ('some(x), 'none)    -> x
        ('none, 'some(y))    -> y
        ('none, 'none)       -> 0
    }
}

export fn main() {
    io.print_int(f('full('b)))
    io.print_int(add('some(2), 'some(3)))
    io.print_int(add('none, 'some(7)))
}
```

<!-- run go docs/book/code/data/tag-in-tag.oro -->
```
2
5
7
```

A tuple inside a tag is taken apart in the pattern too, as `'rect(w, h)` took [§11.6](#a-case-that-carries-a-value)'s, and a
guard may ask about its parts.
A rectangle whose two sides are equal has a name of its own:

<!-- file docs/book/code/data/rect-name.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

fn name(s ∈ Shape) (String) {
    case s {
        'rect(w, h) if w == h -> "square"
        'rect(w, h)           -> "rectangle"
        'circle(_)            -> "circle"
        'point                -> "point"
    }
}

export fn main() {
    io.print_line(name('rect(3, 4)))
    io.print_line(name('rect(5, 5)))
    io.print_line(name('circle(1)))
}
```

<!-- run go docs/book/code/data/rect-name.oro -->
```
rectangle
square
circle
```

The compiler decides this the way it decides integers, one column at a time. A column of tags is
split by its tags; a tuple's column becomes one column per part; and the arms that do not look at
a column (`_`, or a name) go along with every case. That recursion is Luc Maranget's, and the same
recursion finds the value no arm matches, which is how the refusal above knew to say `'full('b)`.

Matching a value by its shape came from Rod Burstall's languages NPL (1977) and Hope (1980), and
went from there into ML, Haskell and Rust. The two questions above are the ones Luc Maranget
studied under the names *exhaustiveness* and *usefulness* (*Warnings for pattern matching*, 2007).
Here they are ordinary questions about sets, because a type already is one.

---

## 11.9 What a variant becomes

A variant is not an object, on any target. What is left of one depends on a single question:
does the compiler know its tag?

<!-- file docs/book/code/data/known.oro -->
```oro
set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

fn area(s) { case s { 'circle(r) -> 3 * r * r; 'square(w) -> w * w; 'point -> 0 } }

fn make(n) { case { n == 0 -> 'point; n < 50 -> 'circle(n); else -> 'square(n) } }

export fn fixed() (Int) { area('square(4)) }

export fn through(n ∈ 0..100) (Int) { area(make(n)) }
```

<!-- gen go docs/book/code/data/known.oro -->
```go
func DataFixed() int {
    return 16
}
```

**The tag is known: nothing is left.** `fixed` is [chapter 2](fn.md)'s rule. The compiler runs
`area('square(4))`, the `case` sees a square and takes that arm, and `4 * 4` is 16. No tag, no
test.

**The tag depends on the run: at most two integers.** In `through`, `make` builds a shape
depending on `n`, and nobody knows while compiling which. Then the variant is held the cheapest way
there is: one small integer saying *which case*, numbered in the order the cases were declared, and
one slot for *what it carries*. Where the `case` that takes it apart follows the choice that made
it, as in [§11.7](#something-or-nothing)'s `or_zero` and `five`, even those go: the tag chosen by `if n > 4` is that test,
and the payload where the test holds is `n`, so `or_zero` is `if n > 4 { return n }; return 0`.
Nothing is allocated, there is no pointer to follow, and a host's compiler sees at most two
ordinary local variables.

So a function can return "a circle, a square or a point" as its way of *explaining* what it
found, a caller can `case` on it, and the price is an integer compare. It nests:

<!-- file docs/book/code/data/nested.oro -->
```oro
set Light = 'red ∪ 'green ∪ 'amber

set Maybe(T) = 'just(T) ∪ 'nothing

fn signal(n) { case { n == 0 -> 'nothing; n == 1 -> 'just('red); else -> 'just('green) } }

export fn code(n ∈ 0..2) (Int) {
    case signal(n) {
        'nothing -> 0
        'just(l) -> case l { 'red -> 1; 'green -> 2; 'amber -> 3 }
    }
}
```

<!-- gen go docs/book/code/data/nested.oro -->
```go
func DataCode(v0 int) int {
    if (v0 == 0) {
        return 0
    }
    if (v0 == 1) {
        return 1
    }
    return 2
}
```

A light inside a maybe, two `case`s deep, and neither tag is left: each `case` is the test that
chose its variant, `n == 0` and then `n == 1`, so the program is the two tests and three answers.
The `'amber` arm had to be written ([§11.5](#every-case-or-the-program-is-refused)), and it is gone from the Go: `signal` never makes an
amber, which the compiler sees when the tag it would test is one of two constants.

Whatever tested `n == 0` already knew which case it was making. That is a law, *a `case` applied
to a choice is a choice between `case`s*, the one [§5.10](choice.md#a-choice-moves-to-where-it-is-needed) applies to a function chosen by an `if`,
and the compiler applies it in three steps: a tag chosen by a test is that test; a payload read
where the test is known is what that arm put there; and two choices on one test, one right after
the other, are one, so a payload an arm computes is read in that arm.

`digit_of` from 11.7 compiles the same way:

<!-- file docs/book/code/data/value.oro -->
```oro
set Maybe(T) = 'just(T) ∪ 'nothing

fn digit_of(c ∈ 0..127) { if c >= 48 && c <= 57 { 'just(c - 48) } else { 'nothing } }

export fn value(c ∈ 0..127) (0..9) {
    case digit_of(c) { 'just(d) -> d; 'nothing -> 0 }
}
```

<!-- gen go docs/book/code/data/value.oro -->
```go
func DataValue(v0 int) int {
    if ((v0 >= 48) && (v0 <= 57)) {
        return (v0 - 48)
    }
    return 0
}
```

And the claim `(0..9)` was proven through the variant: in the `'just` arm, `d` is `c - 48`
where `c` is between 48 and 57.

---

## 11.10 At the program's edge

Inside a program a variant is the compiler's own business: local integers, or nothing. Its form
has to be *fixed* in one place: when an exported function *returns* one, because the caller is
not our program and must be told what it is getting.

<!-- file docs/book/code/data/boundary.oro -->
```oro
set Light = 'red ∪ 'green ∪ 'amber

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

set Msg = 'text(String) ∪ 'count(Int) ∪ 'quiet

export fn pick(n ∈ 0..2) (Light) { case { n == 0 -> 'red; n == 1 -> 'green; else -> 'amber } }

export fn make(n ∈ 0..100) (Shape) { case { n == 0 -> 'point; n < 50 -> 'circle(n); else -> 'square(n) } }

export fn label(n ∈ 0..10) (Msg) { case { n > 5 -> 'text("big"); n > 2 -> 'count(n); else -> 'quiet } }
```

<!-- gen go docs/book/code/data/boundary.oro -->
```go
func DataLabel(v0 int) (int, string, int) {
    if (v0 > 5) {
        return 0, "big", 0
    }
    var v10 int
    var v11 int
    if (v0 > 2) {
        v10, v11 = 1, v0
    } else {
        v10, v11 = 2, 0
    }
    return v10, "", v11
}
```

**A variant that crosses the edge is a tag number and a slot for each kind of thing it can
carry.** The tags are numbered in the order they were declared: `'circle` is 0, `'square` is
1, `'point` is 2.

- `make` returns two integers: which shape, and its one measurement. A circle and a square
  both carry an `Int`, so they share the slot. A point carries nothing and puts 0 there.
- `label` returns three things: the tag, a string slot and an integer slot. `'text("big")`
  fills the string and leaves 0 in the integer; `'count(n)` does the opposite; `'quiet`
  leaves both empty.

Two values in a tag are two slots more. [§11.6](#a-case-that-carries-a-value)'s rectangle, made at the edge:

<!-- file docs/book/code/data/rect-edge.oro -->
```oro
set Shape = 'circle(Int) ∪ 'rect(Int, Int) ∪ 'point

export fn make(w ∈ 0..100, h ∈ 0..100) (Shape) {
    case { w == 0 && h == 0 -> 'point; w == h -> 'circle(w); else -> 'rect(w, h) }
}
```

<!-- gen go docs/book/code/data/rect-edge.oro -->
```go
func DataMake(v0 int, v1 int) (int, int, int, int) {
    if ((v0 == 0) && (v1 == 0)) {
        return 2, 0, 0, 0
    }
    if (v0 == v1) {
        return 0, v0, 0, 0
    }
    return 1, 0, v0, v1
}
```

Four integers: the tag, the circle's radius, and the rectangle's width and height. The pair
itself is nowhere, as [§11.3](#a-tuple-is-not-a-thing) promised of every tuple; its parts are two of the results.

So the question "which one is it?" has to be carried: one small integer. The question "what
is inside?" needs room for the largest possibility. That is all a variant ever costs, here or
inside the program.

If you have written Go, `(int, string, int)` with one meaningful slot at a time will look
familiar. Go's own convention for a function that can fail is to return `(value, error)` and
have the caller look at the error first. That is a variant spelled as a tuple: two slots,
where the rule "exactly one of them means something" lives in the programmer's head. Here the
rule is in the declaration, and the tuple is what the compiler emits to honour it.

On JavaScript the same three functions return `{f0: …, f1: …}`, as [§11.2](#a-tuple-in-a-header)'s tuples did.

**Into an exported function, a variant does not go.** A caller outside the program would have to
send the tag and the slots itself, and that is not built:

<!-- file docs/book/code/data/no-sum-param.oro -->
```oro
export fn first_or(x ∈ Option(Int), d ∈ Int) (Int) { case x { 'some(v) -> v; 'none -> d } }
```

<!-- gen go docs/book/code/data/no-sum-param.oro -->
```
oro: docs/book/code/data/no-sum-param.oro: first_or's parameter x ∈ Option(Int) is a variant, and first_or is an entry point: a variant crosses an entry point as a result, its tag and its slots, and as a parameter it is not built. Inside the program a definition may take one
```

Inside the program there is no edge. The same function, not exported, is inlined at each call
and its variant is handled as [§11.9](#what-a-variant-becomes) said; `x ∈ Option(Int)` is a claim each call's argument must meet:

<!-- file docs/book/code/data/sum-param.oro -->
```oro
use io

fn first_or(x ∈ Option(Int), d ∈ Int) (Int) { case x { 'some(v) -> v; 'none -> d } }

export fn main() {
    io.print_int(first_or('some(7), 0))
    io.print_int(first_or('none, 0))
}
```

<!-- run go docs/book/code/data/sum-param.oro -->
```
7
0
```

---

## 11.11 Why they are called products and sums

Count values.

`Bool` has 2. `Light` has 3. How many different pairs `(Bool, Light)` are there? Each of 2
booleans with each of 3 lights: 2 × 3 = 6. A tuple's count is the **product** of its parts'
counts, and that is why a tuple set is written with a multiplication sign, `Bool × Light`
(typed `\times`), and called a product.

How many values does `Maybe(Light)` have? The three lights, each wrapped in `'just`, and
`'nothing`: 3 + 1 = 4. A variant's count is the **sum** of its cases' counts. Variants are
called sums.

| the set | how many values | why |
|---|---|---|
| `()` | 1 | the empty tuple: one way to say nothing |
| `Bool` | 2 | |
| `Light` | 3 | 1 + 1 + 1 |
| `Bool × Light` | 6 | 2 × 3 |
| `Maybe(Light)` | 4 | 3 + 1 |
| `Maybe(Bool × Light)` | 7 | 2 × 3 + 1 |

This is arithmetic, and it obeys arithmetic's laws. `()` is the 1 of the product: a tuple
with an extra `()` in it holds no more information. A pair of an `A` and a "`B` or `C`"
carries the same information as "a pair `(A, B)` or a pair `(A, C)`", which is
a × (b + c) = a × b + a × c. Data built from products and sums is called **algebraic** for
this reason, and the idea dates from the language Hope in 1980.

The counting is a design tool. If a value in your program can be in 5 real states and its
representation has 12, there are 7 states that mean nothing, and somewhere a bug will produce
one. A struct with a `kind` field and a slot for every case's data has the *product* of the
counts where the truth is their *sum*. Choosing a variant is choosing the representation with
no impossible states.

`Bool` itself is a variant in everything but spelling: two tags, `true` and `false`, and `if`
is its `case`. [Chapter 5](choice.md) was this chapter with two cases and no payloads.

---

## 11.12 What is not here

**A variant cannot contain itself.**

<!-- file docs/book/code/data/no-recursive.oro.txt -->
```oro
set List = 'empty ∪ 'more(List)

export fn zero(n ∈ 0..9) (Int) { 0 }
```

<!-- gen go docs/book/code/data/no-recursive.oro.txt -->
```
oro: docs/book/code/data/no-recursive.oro.txt: set List: 'more carries a List, so the set is defined by itself, which the language has not: recursive data is a flat table and indices into it (type-algebra.md §3.1)
```

A list, a tree, a document: anything of unbounded size is a *table* here, and a "pointer" to
another node is a position in that table. [Chapter 14](tables.md) builds one. It is the layout a careful C
programmer chooses for speed anyway (everything in one block of memory, no chasing pointers),
and it keeps the promise that a variant is a tag and a few slots.

Two sets that carry each other are the same thing at one remove, and are refused the same
way. A folder holds a file, and a file may be inside a folder:

<!-- file docs/book/code/data/no-circle.oro.txt -->
```oro
set Folder = 'empty ∪ 'holding(File)
set File = 'plain ∪ 'inside(Folder)

export fn zero(n ∈ 0..9) (Int) { 0 }
```

<!-- gen go docs/book/code/data/no-circle.oro.txt -->
```
oro: docs/book/code/data/no-circle.oro.txt: set File is defined by itself, which the language has not: File's 'inside carries a Folder, and Folder's 'holding carries a File. Recursive data is a flat table and indices into it (type-algebra.md §3.1)
```

The message walks the circle, link by link, however many sets it passes through. The answer
is the same table: folders in one, files in another, and each names the other by a position.

**A last arm that jumps and needs a proof.** Where the last arm of a `case` jumps with `again`, and
only a proof could show the arms cover the value, write that arm as `else`, or say in it what is true
there, `x -> { assert x == 1; again(…) }`.

**A variant has at least two cases.** One case is just what it carries:

<!-- file docs/book/code/data/no-single.oro.txt -->
```oro
set Wrapped = 'only(Int)

export fn zero(n ∈ 0..9) (Int) { 0 }
```

<!-- gen go docs/book/code/data/no-single.oro.txt -->
```
oro: docs/book/code/data/no-single.oro.txt: set Wrapped: a variant has two constructors or more: one alone says nothing its payload does not
```

**No names for a tuple's parts.** A tuple with named parts is a *record* (a `struct`), and it is
the next chapter.

**A variant's name goes on a result and on a parameter, but not on an entry point's parameter.**
`(Light)` as a result's set was used above. Most of this chapter's functions take `l` and `s`
with no set written, and the `case` inside them says what they accept; a function of yours may
say it in the header too:

<!-- file docs/book/code/data/light-param.oro -->
```oro
use io

set Light = 'red ∪ 'green ∪ 'amber

fn wait(l ∈ Light) (0..60) {
    case l {
        'red -> 60
        'green -> 0
        'amber -> 5
    }
}

export fn main() {
    io.print_int(wait('red))
    io.print_int(wait('amber))
}
```

<!-- run go docs/book/code/data/light-param.oro -->
```
60
5
```

A call with a value of another variant is refused where the two meet, as in [§11.5](#every-case-or-the-program-is-refused): `wait('on)`,
with `'on` a `Switch`'s, is *a value of Switch* tested *for a constructor of Light*.
What is not built is the same header on an `export`. A host calls an entry point with the host's
own values, a variant would have to arrive as its tag number and its slots ([§11.10](#at-the-program-s-edge) shows that
form for a result), and that arrangement for a parameter is decided and not built. Until it is,
an entry point takes the integers or text that say which case is meant, and builds the variant
inside.

### Across modules

A variant declared in another module is marked `pub` like anything else, and its tags are
written with the module's name in front:

<!-- file docs/book/code/data/shapes.oro -->
```oro
pub set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point

pub fn area(s) { case s { 'circle(r) -> 3 * r * r; 'square(w) -> w * w; 'point -> 0 } }
```

<!-- file docs/book/code/data/uses-shapes.oro -->
```oro
use io
use shapes

fn corners(s) { case s { shapes.'circle(r) -> 0; shapes.'square(w) -> 4; shapes.'point -> 1 } }

export fn main() {
    io.print_int(shapes.area(shapes.'square(5)))
    io.print_int(corners(shapes.'square(5)))
    io.print_int(corners(shapes.'point))
}
```

<!-- run go docs/book/code/data/uses-shapes.oro -->
```
25
4
1
```

`shapes.'square` is the `'square` that belongs to `shapes`. Two modules may each have an `'ok`
or a `'none` of their own, and the qualified tag says which is meant.

`corners` has no set in its header. Give it one, by the name the variant has in its own file:

<!-- file docs/book/code/data/no-uses-shape.oro -->
```oro
use io
use shapes

fn corners(s ∈ Shape) (0..4) {
    case s { shapes.'circle(r) -> 0; shapes.'square(w) -> 4; shapes.'point -> 1 }
}

export fn main() {
    io.print_int(corners(shapes.'square(5)))
}
```

<!-- gen go docs/book/code/data/no-uses-shape.oro -->
```
oro: corners: its header's parameter s names Shape, which is no set: not one of the language's and not declared by target go (spec/typevalues.md §1a, ADR 0073). Declare it, import the module that does, or correct the name
```

`Shape` is a name of `shapes`, and this file has no `Shape` of its own. The set crosses as
its tags and its functions do, with the module in front:

<!-- file docs/book/code/data/uses-shape-set.oro -->
```oro
use io
use shapes

fn corners(s ∈ shapes.Shape) (0..4) {
    case s { shapes.'circle(r) -> 0; shapes.'square(w) -> 4; shapes.'point -> 1 }
}

export fn main() {
    io.print_int(corners(shapes.'square(5)))
    io.print_int(corners(shapes.'point))
}
```

<!-- run go docs/book/code/data/uses-shape-set.oro -->
```
4
1
```

**`shapes.Shape` is the set `Shape` is in its own file**, not a copy of it and not a set that
merely looks alike: a `set` line gives a name to a set, and the name means that set wherever
it is written. So a shape made here and a shape made in `shapes` are values of one set, and
each module's functions take the other's.

The `pub` is what lets the name out. A set declared without it is its module's alone, and
naming it from another file is refused, as a private function is ([chapter 4](modules.md)). A variant without
`pub` keeps its tags to itself too: with `set Kind = 'small ∪ 'large` in a module `kinds`,
writing `kinds.'small` outside it is refused, *module kinds defines 'small and does not make it
`pub`*. And since a block is a module ([chapter 4](modules.md)), a `pub` set declared in a block `tank` of
this very file is `Level` inside the block and `tank.Level` after its brace.

---

## 11.13 What other languages do

| | "and" | "or" | must a choice cover every case? | "nothing" |
|---|---|---|---|---|
| Oroboros | tuple | variant | yes, or `else` | `'none`, a case you must handle |
| C | `struct` | `enum` plus `union`, tag kept by hand | no | `NULL`, any pointer |
| Go | `struct`, multiple results | constants, or an interface | no | `nil`, any pointer or interface |
| Java | class, `record` | `enum`; `sealed` types since 17 | in a `switch` over a sealed type | `null`, any reference |
| TypeScript | object | union of object types with a `kind` field | if you ask for it | `null` and `undefined`, declared |
| Rust | tuple, `struct` | `enum` | yes | `Option`, a case you must handle |
| Haskell, ML | tuple, record | `data` | a warning | `Maybe` |

Rust is the nearest again: its `enum` and `match` are this chapter, and `Option<T>` is
`'some`/`'none`. The difference is in what remains afterwards. Rust lays an `enum` out in
memory, a tag and a union of the payloads. Here it has no layout inside the program at all:
it is nothing where its tag is known and a few local integers where it is not, at the price of
the restrictions in 11.12: no recursion, and nothing stored except in tables.

C has every ingredient and none of the guarantees: an `enum` for the tag, a `union` for the
payloads, and a comment asking you to check the tag before reading the union.

---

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
- **A `case` must cover every tag**, or say `else`. An unreachable `else` is refused too.
- **A pattern is a set**: `_`, a name, a literal, `x ∈ S`, a tag or a tuple with those inside, any
  of them with a guard `if φ`. The arms partition the value's set: they must cover it, proven if
  need be, and an arm whose values are all taken above it is refused.
- **Another module's variant** is written with the module in front: its tags `shapes.'square`,
  its set `shapes.Shape`, which is the same set there and here.
- **`Maybe(T)`-shaped variants replace `null`.** The ready-made one is `'some(v)` and `'none`.
- **A plain value given where an `Option(T)` is taken is `'some` of it**, at an argument and
  nowhere else: an answer, an entry and a field say `'some(x)`.
- **A variant whose tag is known while compiling leaves nothing.** One whose tag depends on the
  run is a tag number and one slot per kind of payload, in local variables, and the same at an
  export's result. It is never allocated.
- **Tuples multiply and variants add** the number of values. Pick the representation with no
  impossible states.
- **No recursive variants and no one-case variants.** Unbounded data is a table.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A variant as an entry point's parameter** ([§11.12](#what-is-not-here)): a definition takes one, an `export`
  does not yet.
- **A guard chain's dead arm** is not refused, though a pattern's is ([§11.8](#a-pattern-is-a-set), [chapter 5](choice.md)).
- **Symbols**, tags that belong to no declared variant, are specified and not built.

Deliberately not in the language: a variant that contains itself, and a variant of one case
([§11.12](#what-is-not-here)).

The decisions behind the chapter, each with what was rejected: a tag is a quoted symbol and a
variant a union of them ([ADR 0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md),
[0060](../decisions/0060-j-set-operators-and-qualified-tags.md)); a variant's value at the
program's edge is its tag and one slot per kind of payload
([0042](../decisions/0042-a-variants-value-is-its-tag-and-its-slots.md)); a plain value where an
`Option` is taken
([0282](../decisions/0282-a-plain-value-given-where-an-option-is-taken-is-some-of-it.md)); a tag belongs to its own
variant's set ([0196](../decisions/0196-a-tag-is-an-element-of-its-variants-set.md)); a pattern is
a subset and the arms a partition
([0162](../decisions/0162-a-pattern-is-a-subset-and-the-arms-a-partition.md)); a variant at a
definition's parameter ([0165](../decisions/0165-a-sum-at-a-definitions-parameter-is-reduced-away.md));
a scope's value may be several values at once
([0031](../decisions/0031-a-builds-result-is-a-product.md)); what a tag carries may be a range or
any set written in place ([0247](../decisions/0247-a-payloads-set-is-the-variants-parameter.md));
a tag's several arguments are one pair, and a module's set is its definition wherever it is named
([0271](../decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)). The specifications are
[spec/products.md](../spec/products.md) and [spec/data.md](../spec/data.md).

---

Next: [chapter 12](records.md), Records. A tuple whose parts have names.

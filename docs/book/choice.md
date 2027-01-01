# 4. Choice

So far a program did the same thing every time: every line of it, in order. This chapter adds
the one thing that makes programs worth writing, doing one thing or another. It takes a new kind
of value, one that is either of two, and three words: `if`, `else` and `case`.

The examples are in [code/if/](code/if/). `go run docs/book/check.go docs/book/choice.md`
re-runs every block.

## 4.1 Two values

<!-- file docs/book/code/if/two.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }

export fn main() {
    io.print_line(word(3 < 4))
    io.print_line(word(3 == 4))
    io.print_line(word(3 != 4))
    io.print_line(word(true))
}
```

<!-- run go docs/book/code/if/two.oro -->
```
yes
no
yes
yes
```

`3 < 4` is a value, as `3 + 4` is. It is not a number: it is `true`, one of two values, the other
being `false`. The set of the two is called `Bool`, after George Boole, whose book of 1854 showed
that reasoning with true and false is a kind of arithmetic.

Six operators compare two numbers and give a `Bool`: `<`, `<=`, `>`, `>=`, `==` for *equals* and
`!=` for *does not equal*. `true` and `false` can also be written as they are, as `7` can.

No function in `io` prints a `Bool`, so `word` turns one into a text, and that already uses the
chapter's subject.

## 4.2 `if` chooses

<!-- file docs/book/code/if/if.oro -->
```oro
use io

fn larger(a, b) { if a < b { b } else { a } }
fn distance(a, b) { if a < b { b - a } else { a - b } }

export fn main() {
    io.print_int(larger(3, 8))
    io.print_int(distance(3, 8))
    io.print_int(distance(8, 3))
    io.print_int(100 + if 3 < 8 { 1 } else { 2 })
}
```

<!-- run go docs/book/code/if/if.oro -->
```
8
5
5
101
```

`if c { a } else { b }` is the value of `a` when `c` is true, and the value of `b` when it is
false. It is an expression: it has a value, so it can be a function's body, an argument, or one
side of a `+`, as the last line shows.

> **Statements and expressions.** Fortran's `IF` (1957) and C's `if` are *statements*: they do
> something and have no value, which is why C needed a second conditional, `?:`, for use inside an
> expression. John McCarthy's conditional *expression* (1960, for Lisp) has a value, so one form
> does both jobs. This language's `if` is McCarthy's.

**Only one branch is worked out.** The last chapter said that an effect happens where it is
written. Written inside a branch, it happens only when that branch is taken:

<!-- file docs/book/code/if/does.oro -->
```oro
use io

fn report(n) {
    if n < 0 {
        io.print_line("below zero")
    } else {
        io.print_line("zero or more")
    }
}

export fn main() {
    report(5)
    report(0 - 5)
}
```

<!-- run go docs/book/code/if/does.oro -->
```
zero or more
below zero
```

Each call printed one line and not two. A branch is a block, so it may have several lines and
bindings of its own, and it may run over several lines of the file, as here.

**The braces are not optional.** There is no `if c a else b`, and no `c ? a : b`:

<!-- file docs/book/code/if/no-braces.oro.txt -->
```oro
use io

fn larger(a, b) { if a < b b else a }

export fn main() { io.print_int(larger(3, 8)) }
```

<!-- gen go docs/book/code/if/no-braces.oro.txt -->
```
oro: docs/book/code/if/no-braces.oro.txt: line 3: "b" where "{" was expected
```

## 4.3 Only a `Bool` chooses

In C a number can stand where a condition is wanted: 0 counts as false and everything else as
true. Here a condition is a `Bool` and nothing else:

<!-- file docs/book/code/if/no-number.oro -->
```oro
use io

fn larger(a, b) { if a { b } else { a } }

export fn main() {
    io.print_int(larger(3, 8))
}
```

<!-- gen go docs/book/code/if/no-number.oro -->
```
oro: larger, line 3: in a condition: an integer literal is Int, but Bool is required here
```

Say what you mean: `if a != 0 { … }`.

The two branches must also be values of one kind, because whatever uses the `if` gets one or the
other and must be able to use either:

<!-- file docs/book/code/if/no-kinds.oro -->
```oro
use io

fn name(n) { if n == 1 { "one" } else { n } }

export fn main() {
    io.print_line(name(2))
}
```

<!-- gen go docs/book/code/if/no-kinds.oro -->
```
oro: main, line 6: io.print_line's s: an integer literal is Int, but String is required here
```

`name(2)` is 2, a number, and `io.print_line` prints a text. (`Int` is the compiler's word for a
whole number and `String` its word for a text.) To name a number in words, both branches must be
texts; the exercises do it.

## 4.4 And, or, not

<!-- file docs/book/code/if/and.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }

fn digit(n) { 0 <= n && n < 10 }
fn weekend(day) { day == 6 || day == 7 }
fn workday(day) { !weekend(day) }

export fn main() {
    io.print_line(word(digit(7)))
    io.print_line(word(digit(12)))
    io.print_line(word(weekend(6)))
    io.print_line(word(workday(6)))
    io.print_line(word(workday(2)))
}
```

<!-- run go docs/book/code/if/and.oro -->
```
yes
no
yes
no
yes
```

- **`p && q`** is *and*: true when both are.
- **`p || q`** is *or*: true when at least one is.
- **`!p`** is *not*: true when `p` is false.

*And* is true only when both sides are; *or* is false only when both are. That table, and the
laws that follow from it, are **Boolean algebra**. A century after Boole, Claude Shannon showed
(1937) that circuits of switches obey the same algebra, which is why the machine computing this
page is built of *and* and *or* gates.

A function whose value is a `Bool`, like `digit`, is an ordinary function. It needs no `if`: the
comparison is already the answer. `if n < 10 { true } else { false }` says `n < 10` the long way.

**A comparison compares two things.** Mathematics writes 1 < 5 < 9, and that cannot be written
here, because `1 < 5` is a `Bool` and a `Bool` is not less than 9:

<!-- file docs/book/code/if/no-between.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }
fn between(a, b, c) { a < b < c }

export fn main() {
    io.print_line(word(between(1, 5, 9)))
}
```

<!-- gen go docs/book/code/if/no-between.oro -->
```
oro: between, line 4: in argument 1 of word: in argument 1 of `<`: a boolean literal is Bool, but Int is required here
```

`digit` above shows the way: two comparisons, joined by `&&`. C accepts `1 < 5 < 9` and gives an
answer that has nothing to do with the question, so a refusal is the kinder of the two.

## 4.5 The right side waits

<!-- file docs/book/code/if/waits.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }
fn seen(tag, b) { io.print_line(tag); b }

export fn main() {
    io.print_line(word(seen("left", false) && seen("right", true)))
    io.print_line(word(seen("left", true) && seen("right", true)))
    io.print_line(word(seen("left", true) || seen("right", false)))
}
```

<!-- run go docs/book/code/if/waits.oro -->
```
left
no
left
right
yes
left
yes
```

`seen` prints its tag and is its second argument, as `say` was in the last chapter. In the first
line `right` was never printed: the left side of `&&` was false, so the answer was already no,
and the right side was not worked out. In the third, the left side of `||` was true, and the
answer was already yes.

So **`p && q` is `if p { q } else { false }`**, and **`p || q` is `if p { true } else { q }`**:
the right side is inside a branch. This is the one exception to "left to right, all of it", and it
is useful. The left side can make the right side safe:

<!-- file docs/book/code/if/guard.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }
fn more_than_twice(a, b) { b != 0 && a / b > 2 }

export fn main() {
    io.print_line(word(more_than_twice(7, 2)))
    io.print_line(word(more_than_twice(7, 0)))
}
```

<!-- run go docs/book/code/if/guard.oro -->
```
yes
no
```

`/` divides whole numbers, and nothing can be divided by 0. With `b` 0 the left side is false and
the division is never reached. Turn the two sides round and it is reached:

<!-- file docs/book/code/if/no-guard.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }
fn more_than_twice(a, b) { a / b > 2 && b != 0 }

export fn main() {
    io.print_line(word(more_than_twice(7, 0)))
}
```

<!-- gen go docs/book/code/if/no-guard.oro -->
```
oro: more_than_twice, line 4: `/`'s `where` is false at a call: `/` requires 0 != 0, which does not hold
```

The program was not run and found to crash. It was refused: the compiler saw a division by 0
coming and said so, with the line. How it knows, and how much more it knows, is the next
chapter's subject.

## 4.6 Equality

<!-- file docs/book/code/if/equal.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }

export fn main() {
    io.print_line(word(2 + 2 == 4))
    io.print_line(word("tea" == "tea"))
    io.print_line(word("tea" == "Tea"))
    io.print_line(word(true == (1 < 2)))
}
```

<!-- run go docs/book/code/if/equal.oro -->
```
yes
yes
no
yes
```

`==` asks whether two values are the same value, and it works on numbers, texts and `Bool`s
alike. A capital letter is a different letter, so `"tea"` is not `"Tea"`.

It asks it of two values of one kind. A `Bool` and a number are never the same value, and the
question itself is refused:

<!-- file docs/book/code/if/no-equal.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }

export fn main() {
    io.print_line(word(true == 1))
}
```

<!-- gen go docs/book/code/if/no-equal.oro -->
```
oro: main, line 6: in argument 1 of word: Δ_S is a relation on one sort S, and these are a Bool and an integer, which no value is both of (ADR 0186)
```

The message is in the theory's words: equality is a relation between two things of one *sort*,
which is its word for a kind of value. In JavaScript `true == 1` is true and `"1" == 1` is true,
and a generation of programmers learned to write `===` to get the question they meant. Here there
is one `==`, and it means that.

## 4.7 More than two ways

An `if` inside an `else` inside an `else` chooses among three, and reads badly. `case` is the
same thing written flat:

<!-- file docs/book/code/if/case.oro -->
```oro
use io

fn sign(n) {
    case {
        n < 0 -> "negative"
        n == 0 -> "zero"
        else -> "positive"
    }
}

export fn main() {
    io.print_line(sign(0 - 3))
    io.print_line(sign(0))
    io.print_line(sign(3))
}
```

<!-- run go docs/book/code/if/case.oro -->
```
negative
zero
positive
```

Each line of a `case` is an **arm**: a condition, `->`, and a value. The conditions are tried from
the top, and the first true one gives the `case` its value. The last arm is `else`, which is taken
when no condition was true.

The `else` is required, so that a `case` has a value whatever happens:

<!-- file docs/book/code/if/no-else.oro.txt -->
```oro
use io

fn sign(n) {
    case {
        n < 0 -> "negative"
        n == 0 -> "zero"
        n > 0 -> "positive"
    }
}

export fn main() { io.print_line(sign(3)) }
```

<!-- gen go docs/book/code/if/no-else.oro.txt -->
```
oro: docs/book/code/if/no-else.oro.txt: line 4: the last arm of case must be `else`, and only the last, so that the choice has a value whatever its guards are (choice.md §2)
```

You can see that the three conditions cover every number. The rule does not ask the compiler to
see it: the last arm says `else`, and then there is nothing to check.

The best-known failure of the other shape is C's `switch`, where each arm must end in `break` or
fall into the next, and a `break` leaves whichever `switch` or loop is nearest. On 15 January 1990
the long-distance telephone network of AT&T stopped connecting about half its calls for nine
hours. The cause was one `break` in the recovery code of its switches: written inside an `if`
inside a `switch`, it was meant to leave the `if` and left the `switch`, skipping the lines that
would have reset some data. A switch that recovered sent its neighbours a message that made them
do the same, and the fault went round the network for the rest of the day. A form in which every
arm has one value and one way out has no place to put that `break`.

**The order of the arms is part of the meaning**, and a famous rule shows it:

<!-- file docs/book/code/if/leap.oro -->
```oro
use io

fn leap(year) {
    case {
        year % 400 == 0 -> true
        year % 100 == 0 -> false
        year % 4 == 0 -> true
        else -> false
    }
}

fn says(year) { if leap(year) { "a leap year" } else { "not a leap year" } }

export fn main() {
    io.print_line(says(2024))
    io.print_line(says(2023))
    io.print_line(says(1900))
    io.print_line(says(2000))
}
```

<!-- run go docs/book/code/if/leap.oro -->
```
a leap year
not a leap year
not a leap year
a leap year
```

`year % 4` is what is left over when `year` is divided by 4, so `year % 4 == 0` says that 4
divides it. Every arm but the last answers for the years the arms above it let through: put the
test for 4 first and 1900 becomes a leap year.

The rule itself is a repair. Julius Caesar's calendar had a leap year every fourth year, which
makes the year eleven minutes too long, and by the sixteenth century the calendar had slipped ten
days against the sun. Pope Gregory XIII's reform of 1582 dropped the ten days and three leap years
in every four hundred: a century year is a leap year only if 400 divides it. Programs get the
middle test wrong in both directions. Lotus 1-2-3, the spreadsheet of the 1980s, treated 1900 as a
leap year; Microsoft Excel copied the mistake on purpose so that Lotus files would open with the
same dates, and to this day Excel has a 29 February 1900 that never happened.

## 4.8 An `if` with no `else`

<!-- file docs/book/code/if/only-if.oro -->
```oro
use io

fn warn(n) {
    if n < 0 { io.print_line("that is below zero") }
    io.print_int(n)
}

export fn main() {
    warn(4)
    warn(0 - 4)
}
```

<!-- run go docs/book/code/if/only-if.oro -->
```
4
that is below zero
-4
```

An `if` may stand without its `else` where it is a statement: something to do, or nothing. Its
missing branch is `()`, the nothing that a print gives back, so both branches are still of one
kind.

That is also why it cannot be used for its value:

<!-- file docs/book/code/if/no-only-if.oro -->
```oro
use io

fn at_least_zero(n) { if n < 0 { 0 } }

export fn main() {
    io.print_int(at_least_zero(4))
}
```

<!-- gen go docs/book/code/if/no-only-if.oro -->
```
oro: main, line 6: io.print_int's n: () is a tuple, but Int is required here
```

4 is not below 0, so the value is the missing branch's, `()`. What `at_least_zero` is for a number
that is not below 0 was never said. Say it: `if n < 0 { 0 } else { n }`.

## What to remember

- **`Bool` is the set of `true` and `false`.** `<`, `<=`, `>`, `>=`, `==` and `!=` give one.
- **`if c { a } else { b }` is an expression.** Its value is `a` or `b`, both of one kind, and
  only the branch taken is worked out. The braces are required.
- **Only a `Bool` is a condition.** A number is not.
- **`&&`, `||`, `!`** are and, or, not. The right side of `&&` and `||` is worked out only when
  the left side has not settled the answer, so the left may guard the right.
- **`==` compares two values of one kind.**
- **`case { c1 -> a; c2 -> b; else -> z }`** tries its conditions in order and takes the first
  true one. The last arm is `else`, always.
- **An `if` with no `else` is a statement**, and its value is `()`.

## Exercises

1. Write `smallest`, of three numbers. (Write `smaller` of two first.)
2. A children's counting game replaces every number that 3 divides by "Fizz", every number that 5
   divides by "Buzz", and a number that both divide by "FizzBuzz". Write `fizz`, the text for one
   number, and print it for 9, 10, 30 and 7. `decimal(n)` is the text of a number.
3. [§4.4](#and-or-not) refused `a < b < c`. Write `between` so that it compiles, and try it on 1, 5, 9 and on
   1, 9, 5.

### Answers

<!-- file docs/book/code/if/ex-smallest.oro -->
```oro
use io

fn smaller(a, b) { if a < b { a } else { b } }
fn smallest(a, b, c) { smaller(a, smaller(b, c)) }

export fn main() {
    io.print_int(smallest(7, 3, 5))
    io.print_int(smallest(1, 1, 1))
}
```

<!-- run go docs/book/code/if/ex-smallest.oro -->
```
3
1
```

<!-- file docs/book/code/if/ex-fizz.oro -->
```oro
use io

fn fizz(n) {
    case {
        n % 15 == 0 -> "FizzBuzz"
        n % 3 == 0 -> "Fizz"
        n % 5 == 0 -> "Buzz"
        else -> decimal(n)
    }
}

export fn main() {
    io.print_line(fizz(9))
    io.print_line(fizz(10))
    io.print_line(fizz(30))
    io.print_line(fizz(7))
}
```

<!-- run go docs/book/code/if/ex-fizz.oro -->
```
Fizz
Buzz
FizzBuzz
7
```

The arm for 15 comes first. Below the arm for 3 it would never be reached, since 3 divides every
number that 15 does.

<!-- file docs/book/code/if/ex-between.oro -->
```oro
use io

fn word(b) { if b { "yes" } else { "no" } }
fn between(a, b, c) { a < b && b < c }

export fn main() {
    io.print_line(word(between(1, 5, 9)))
    io.print_line(word(between(1, 9, 5)))
}
```

<!-- run go docs/book/code/if/ex-between.oro -->
```
yes
no
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#choice).

Next: [chapter 10](integers.md), Integers: the whole numbers, and how the compiler knows that a
division by 0 is coming.

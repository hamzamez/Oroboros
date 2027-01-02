# 2. Functions and names

The tour showed everything once and explained little. From here the book goes one brick at a
time: a chapter uses only what the chapters before it introduced. The first brick is the one every
program is made of, a function, and the names a file gives to things.

Every example is a whole program. The first block is its file; the second is what it printed when
it was run, or what the compiler said when it would not compile it. All of them were run for this
page, on Go, and any of them runs the same on the other targets.

The examples are in [code/functions/](code/functions/). `go run docs/book/check.go docs/book/functions.md`
re-runs every block.

## 2.1 A function

<!-- file docs/book/code/functions/square.oro -->
```oro
use io

fn square(n) { n * n }

export fn main() {
    io.print_int(square(7))
}
```

<!-- run go docs/book/code/functions/square.oro -->
```
49
```

`fn square(n) { n * n }` says: *given n, square is n × n*. `n` is the **parameter**, the braces
hold the **body**, and the function's value is the value of its body. There is no `return`: the
body is an expression, and an expression has a value.

`square(7)` is a **call**. It puts 7 where the parameter stands and takes the value of the body,
7 × 7. `main` is a function too, with no parameter, and it is the one the program starts with;
`export` is what lets the world outside the file call it. `io.print_int` prints a whole number and
ends the line.

The way a call is written is older than any computer. Leonhard Euler wrote `f(x/a + c)` in a
paper for the St Petersburg academy's volume of 1734, the earliest place the notation is known:
a letter for the function, and its argument in parentheses after it. Three centuries of
mathematics have read `f(x)` as *f of x*, and that is how a call reads here.

## 2.2 Calling one

<!-- file docs/book/code/functions/calls.oro -->
```oro
use io

fn square(n) { n * n }
fn sum(a, b) { a + b }
fn seven() { 7 }

export fn main() {
    io.print_int(sum(2, 3))
    io.print_int(seven())
    io.print_int(square(square(3)))
    io.print_int(sum(square(3), square(4)))
}
```

<!-- run go docs/book/code/functions/calls.oro -->
```
5
7
81
25
```

- **A function may have several parameters**, separated by commas, and a call gives it one
  argument for each, in the same order.
- **A function may have none.** It is still called with parentheses, `seven()`. Without them,
  `seven` is the function itself and not its value.
- **An argument may be any expression**, another call included. `square(square(3))` is the square
  of 9, and `sum(square(3), square(4))` adds 9 and 16. The arguments are worked out first, and the
  function is given their values.

`main` has four lines here, and they were done from the first to the last. The next chapter says
exactly what that promises.

## 2.3 A body of several lines

A body may give names to the steps on the way to its value:

<!-- file docs/book/code/functions/block.oro -->
```oro
use io

fn sum_of_squares(a, b) {
    aa = a * a
    bb = b * b
    aa + bb
}

export fn main() {
    io.print_int(sum_of_squares(3, 4))
}
```

<!-- run go docs/book/code/functions/block.oro -->
```
25
```

`aa = a * a` **binds** the name `aa` to the value of `a * a`. There is no keyword for it, no
`let` and no `var`. What is between the braces is called a **block**: some bindings, and then one
last expression, which is the block's value. Here that is `aa + bb`.

A name is bound from the line after its binding to the end of the block, and not before. Put the
sum first and it asks for two names that do not exist yet:

<!-- file docs/book/code/functions/no-order.oro -->
```oro
use io

fn sum_of_squares(a, b) {
    sum = aa + bb
    aa = a * a
    bb = b * b
    sum
}

export fn main() {
    io.print_int(sum_of_squares(3, 4))
}
```

<!-- gen go docs/book/code/functions/no-order.oro -->
```
oro: docs/book/code/functions/no-order.oro: in sum_of_squares, line 4: aa is not bound — it is not a parameter, not a definition, and not a primitive on this target
oro: in sum_of_squares, line 4: bb is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

The message lists the three things a name can be. `aa` is none of them on line 4: it becomes one
on line 6. This is the first refusal of the book, and there will be many. The compiler refuses a
program it cannot make sense of, says where, and says what it was looking for.

**A name may be bound again**, and then it is a new name that hides the old one from there on:

<!-- file docs/book/code/functions/again.oro -->
```oro
use io

export fn main() {
    n = 3
    io.print_int(n)
    n = n * 10
    io.print_int(n)
}
```

<!-- run go docs/book/code/functions/again.oro -->
```
3
30
```

Nothing changed. The first `n` is 3 for as long as it lives; the second is 30, and was made from
the first. A thing that can really change is a later chapter's, and it is written differently so
that nobody takes one for the other.

**A function may be bound in a block** as any value may, in either of two spellings:

<!-- file docs/book/code/functions/local.oro -->
```oro
use io

fn fourth_power(n) {
    fn sq(m) { m * m }
    sq(sq(n))
}

fn sixth_power(n) {
    cube = fn(m) { m * m * m }
    cube(cube(n))
}

export fn main() {
    io.print_int(fourth_power(3))
    io.print_int(sixth_power(2))
}
```

<!-- run go docs/book/code/functions/local.oro -->
```
81
512
```

`sq` and `cube` exist only inside the functions that bind them. `fn(m) { m * m * m }` is a
function with no name, and `cube = …` gives it one: so `fn sq(m) { … }` is the short way to write
`sq = fn(m) { … }`, and the two mean the same.

## 2.4 Parameters

A parameter is a name: a letter or `_`, then letters, digits and `_`. The letters are any
alphabet's, and capitals and small letters are different letters.

<!-- file docs/book/code/functions/names.oro -->
```oro
use io

fn double(Δ) { Δ * 2 }
fn second(_, b) { b }
fn sub_total(price_1, price_2) { price_1 + price_2 }

export fn main() {
    io.print_int(double(21))
    io.print_int(second(1, 2))
    io.print_int(sub_total(30, 12))
}
```

<!-- run go docs/book/code/functions/names.oro -->
```
42
2
42
```

`_` is the parameter a function does not use. `second` is still given two arguments; it has no
name for the first.

Two parameters of one function may not have the same name. Which argument would `x` be?

<!-- file docs/book/code/functions/no-twice.oro.txt -->
```oro
use io

fn same(x, x) { x }

export fn main() { io.print_int(same(1, 2)) }
```

<!-- gen go docs/book/code/functions/no-twice.oro.txt -->
```
oro: docs/book/code/functions/no-twice.oro.txt: line 3: fn binds x twice; a binder group may not repeat a name, because the second would silently shadow the first
```

And a parameter is a name, never a value. Some languages let a definition say `ten(1)` and mean
"this is what `ten` does when it is given 1". Here that is refused:

<!-- file docs/book/code/functions/no-literal.oro.txt -->
```oro
use io

fn ten(1) { 1 * 10 }

export fn main() { io.print_int(ten(5)) }
```

<!-- gen go docs/book/code/functions/no-literal.oro.txt -->
```
oro: docs/book/code/functions/no-literal.oro.txt: line 3: "1" in a definition's parameters, which are names, each with an optional set `∈ S`, separated by ",". What is done of one value is an arm of the body, `case { n == 0 -> …; else -> … }`
```

The refusal looks ahead of this chapter: `∈ S` is [chapter 5](integers.md)'s, and doing one thing for one
value and another for the rest is [chapter 4](choice.md)'s.

## 2.5 As many arguments as parameters

<!-- file docs/book/code/functions/no-few.oro -->
```oro
use io

fn sum(a, b) { a + b }

export fn main() {
    io.print_int(sum(1))
}
```

<!-- gen go docs/book/code/functions/no-few.oro -->
```
oro: main, line 6: a function of 2 argument(s) is given 1
```

<!-- file docs/book/code/functions/no-many.oro -->
```oro
use io

fn sum(a, b) { a + b }

export fn main() {
    io.print_int(sum(1, 2, 3))
}
```

<!-- gen go docs/book/code/functions/no-many.oro -->
```
oro: main, line 6: a function of 2 argument(s) is given 3
```

A function of two parameters takes two arguments. A missing one is not filled in with some
"nothing", and an extra one is not dropped. There are no optional parameters, no defaults, and no
arguments given by name.

JavaScript is lenient here, and its leniency has a famous victim.
`["1", "2", "3"].map(parseInt)` looks as if it must be `[1, 2, 3]`, and it is `[1, NaN, NaN]`.
`map` calls its function with three arguments: the element, its position, and the whole list.
`parseInt` takes two: a text and the base to read it in. Nothing objects to the mismatch, so "2"
is read in base 1 and "3" in base 2, where neither is a numeral. Each function is right, the call
runs, and the answer is wrong. Here the same mistake is refused before the program exists, at the
line of the call.

## 2.6 Names for values

A function is not the only thing a file can name:

<!-- file docs/book/code/functions/values.oro -->
```oro
use io

days = 7
hours = days * 24
fn minutes(h) { h * 60 }

export fn main() {
    io.print_int(hours)
    io.print_int(minutes(hours))
}
```

<!-- run go docs/book/code/functions/values.oro -->
```
168
10080
```

`days = 7` is a **definition**: it gives a name to a value, for the whole file. `hours` is
defined from `days`, and `minutes` is a definition too, of a function. Using a name is the same
as writing what it stands for, so `hours` is `7 * 24` wherever it is written.

**A file holds definitions and nothing else.** Something to do, written between them, has nowhere
to happen:

<!-- file docs/book/code/functions/no-bare.oro.txt -->
```oro
use io

io.print_int(1)

export fn main() { io.print_int(2) }
```

<!-- gen go docs/book/code/functions/no-bare.oro.txt -->
```
oro: docs/book/code/functions/no-bare.oro.txt: line 3: "io" begins no declaration; a file holds fn, set, use, module and NAME = e (ADR 0064)
```

What a program does, it does inside `main`, or inside a function that `main` calls. The message
lists what a file may hold; `use` brought in `io`, and the other two words are later chapters'.

**A name has no hyphen in it.** `half-day` is `half` minus `day`, and so it begins no definition:

<!-- file docs/book/code/functions/no-hyphen.oro.txt -->
```oro
use io

half-day = 12

export fn main() { io.print_int(1) }
```

<!-- gen go docs/book/code/functions/no-hyphen.oro.txt -->
```
oro: docs/book/code/functions/no-hyphen.oro.txt: line 3: "half" begins no declaration; a file holds fn, set, use, module and NAME = e (ADR 0064)
```

Write `half_day`.

**A file defines a name once.** In a block a name may be bound again, because a block is read
from top to bottom and the later binding is the one in force. A file is not read in any order, as
the next section shows, so two definitions of one name would be two answers to one question:

<!-- file docs/book/code/functions/no-again.oro.txt -->
```oro
use io

days = 7
days = 5

export fn main() { io.print_int(days) }
```

<!-- gen go docs/book/code/functions/no-again.oro.txt -->
```
oro: docs/book/code/functions/no-again.oro.txt: days is defined twice
```

## 2.7 In a file, order does not matter

<!-- file docs/book/code/functions/any-order.oro -->
```oro
use io

export fn main() {
    io.print_int(weeks(2))
}

fn weeks(n) { n * days }

days = 7
```

<!-- run go docs/book/code/functions/any-order.oro -->
```
14
```

`main` uses `weeks` three lines before it is defined, and `weeks` uses `days` the same way. A
file's definitions are a set and not a sequence: put them in the order that reads best. Many
people put `main` first, since it says what the program is for, and the details after it.

This is the one difference between a file and a block. A block's bindings are steps, and a step
can use only what came before it; [§2.3](#a-body-of-several-lines) showed it refused. A file's definitions are
facts, all true at once.

## 2.8 Every definition is checked

<!-- file docs/book/code/functions/no-typo.oro -->
```oro
use io

fn helper(n) { n + dayz }

days = 7

export fn main() {
    io.print_int(days)
}
```

<!-- gen go docs/book/code/functions/no-typo.oro -->
```
oro: docs/book/code/functions/no-typo.oro: in helper, line 3: dayz is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

`main` never calls `helper`, and the program is refused all the same. A mistake in a function
that nothing uses yet is still a mistake, and it is cheaper to hear of it now than on the day the
function is first called.

## 2.9 A function may not call itself

<!-- file docs/book/code/functions/no-forever.oro -->
```oro
use io

fn forever(n) { forever(n + 1) }

export fn main() {
    io.print_int(forever(0))
}
```

<!-- gen go docs/book/code/functions/no-forever.oro -->
```
oro: docs/book/code/functions/no-forever.oro: forever is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015).
  If the self-reference was not deliberate, this definition is shadowing the forever you meant.
```

A name stands for what it is defined as. A definition that contains its own name can never be
written out in full, and this language does not pretend otherwise: a function that mentions
itself is refused, and so are two that mention each other. The message is written for someone who
knows the theory; *δ* is its word for replacing a name by its definition.

That does not mean a program cannot repeat. Doing a thing many times has a word of its own,
`loop`, with a chapter of its own, and it says how the repeating ends, which a function calling
itself does not.

## What to remember

- **`fn name(a, b) { body }`** defines a function. Its value is the value of its body, and there
  is no `return`.
- **`name(x, y)` calls it**, with exactly as many arguments as it has parameters. A function of no
  parameters is called with `()`.
- **A block is bindings and then a last expression**, which is its value. `x = e` binds a name,
  from the next line to the end of the block.
- **Binding a name again makes a new name.** Nothing changes.
- **`name = value` at the top of a file is a definition**, for the whole file. A file holds
  definitions and nothing else, each name once, in any order.
- **Every definition is checked**, used or not.
- **No function calls itself.** Repetition is `loop`.
- **A refusal says where and what.** The compiler compiles a program it understands, or says
  which line it does not.

## Exercises

Each has an answer below, and each answer is a program that was run.

1. Write `cube`, the third power of a number, and print the cube of 3.
2. A room is 3 by 4. Write `area` and `perimeter`, each of a width and a height, and print both.
3. How many minutes are there in a week? Write it as a function of a number of weeks, with a
   name for each step, so that a reader sees where 10080 comes from.

### Answers

<!-- file docs/book/code/functions/ex-cube.oro -->
```oro
use io

fn cube(n) { n * n * n }

export fn main() {
    io.print_int(cube(3))
}
```

<!-- run go docs/book/code/functions/ex-cube.oro -->
```
27
```

<!-- file docs/book/code/functions/ex-room.oro -->
```oro
use io

fn area(w, h) { w * h }
fn perimeter(w, h) { 2 * (w + h) }

export fn main() {
    io.print_int(area(3, 4))
    io.print_int(perimeter(3, 4))
}
```

<!-- run go docs/book/code/functions/ex-room.oro -->
```
12
14
```

<!-- file docs/book/code/functions/ex-week.oro -->
```oro
use io

minutes_in_an_hour = 60
hours_in_a_day = 24
days_in_a_week = 7

fn minutes(weeks) {
    days = weeks * days_in_a_week
    hours = days * hours_in_a_day
    hours * minutes_in_an_hour
}

export fn main() {
    io.print_int(minutes(1))
}
```

<!-- run go docs/book/code/functions/ex-week.oro -->
```
10080
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#functions-and-names).

Next: [chapter 3](order.md), Doing things in order: what it means that `main`'s lines are done
from the first to the last.

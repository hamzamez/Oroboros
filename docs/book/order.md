# 3. Doing things in order

Every program of the last chapter printed something, and `main` often had several lines. They
were done from the first to the last, and nobody said why. This chapter says what a line that
does something is, and in what order a program's doings happen. The answer is short, and it is
the same on every target.

The examples are in [code/order/](code/order/). `go run docs/book/check.go docs/book/order.md`
re-runs every block.

## 3.1 A value, and something else

<!-- file docs/book/code/order/two-lines.oro -->
```oro
use io

export fn main() {
    io.print_line("one")
    io.print_line("two")
}
```

<!-- run go docs/book/code/order/two-lines.oro -->
```
one
two
```

Ask what `io.print_line("one")` *is*. `square(7)` was a value, 49. This call has a value too, but
nobody wrote it for that. It was written because, when it is worked out, a line appears on a
screen.

> **An effect is anything an expression does besides having a value.** Printing is one. So is
> reading a clock, reading a key, writing a file.

`square` has no effect: `square(7)` is 49 today and tomorrow, and nobody can tell whether it was
worked out once, twice or never. A print is different. Whether it happened, how often, and before
or after another one, is what the program *is*.

Three functions print, and they are all this book needs for a long while:

<!-- file docs/book/code/order/prints.oro -->
```oro
use io

export fn main() {
    io.print("no end")
    io.print(" of line")
    io.print_line(", and now one")
    io.print_int(42)
}
```

<!-- run go docs/book/code/order/prints.oro -->
```
no end of line, and now one
42
```

`io.print` prints a text and stays on the line, `io.print_line` prints it and ends the line, and
`io.print_int` prints a whole number and ends the line.

## 3.2 A statement

A line of a block that binds no name is a **statement**. It is worked out for what it does, and
its value is not kept. The lines of a block are done in the order they are written, so two
statements are "do this, then that".

What is the value that was not kept? A print has nothing to say back, so its value is `()`, the
value that carries no information. Nothing can be computed from it:

<!-- file docs/book/code/order/no-value.oro -->
```oro
use io

export fn main() {
    n = io.print_int(5)
    io.print_int(n + n)
}
```

<!-- gen go docs/book/code/order/no-value.oro -->
```
oro: main, line 5: in argument 1 of io.print_int: in argument 1 of `+`: () is a tuple, but Int is required here
```

`n` is not 5. It is what `io.print_int` gave back, which is nothing, and nothing cannot be added.
(The message calls `()` a tuple; tuples are a later chapter's, and `()` is the smallest of them.)

A statement must be a call, or something else that can do a thing. A function's name with no
parentheses is the function, and a function on a line by itself does nothing at all:

<!-- file docs/book/code/order/no-call.oro -->
```oro
use io

fn greet() { io.print_line("hello") }

export fn main() {
    greet
    io.print_line("done")
}
```

<!-- gen go docs/book/code/order/no-call.oro -->
```
oro: main, line 6: a statement's value is a function, greet, which does nothing until it is applied: call it, `f(…)`, or discard it on purpose with ignore(…) (ADR 0116)
```

In some languages a bare name can be a call, and someone arriving from one of them will write
this. A line that silently did nothing would be the worst way to find out, so it is refused.
Write `greet()`.

## 3.3 Keeping the value and the effect

A print gives nothing back. To see a number go by and still have it, write a function whose last
line is the number:

<!-- file docs/book/code/order/once.oro -->
```oro
use io

fn say(n) { io.print_int(n); n }

export fn main() {
    n = say(5)
    io.print_int(n + n)
    unused = say(9)
    io.print_line("done")
}
```

<!-- run go docs/book/code/order/once.oro -->
```
5
10
9
done
```

`say` prints its argument and then is its argument. (Two things may share a line with `;` between
them, as its body does.) Two things to see in `main`:

- **`n` is used twice and 5 was printed once.** A binding is worked out where it is written, once.
  Its name then stands for the value, not for the doing. `n + n` is 5 + 5 and prints nothing.
- **`unused` is never read, and 9 was printed.** An effect happens because its line was reached,
  whether or not anybody wants the value afterwards.

So a statement is nothing special. It is a binding whose name nobody reads, and `say(9)` on a line
by itself would have done the same as `unused = say(9)`.

## 3.4 Left to right, and the inside first

`say` shows the order in which the parts of one expression are worked out:

<!-- file docs/book/code/order/say.oro -->
```oro
use io

fn say(n) { io.print_int(n); n }
fn sum(a, b) { a + b }
fn second(a, b) { b }

export fn main() {
    io.print_line("a call:")
    io.print_int(sum(say(1), say(2)))
    io.print_line("an addition:")
    io.print_int(say(10) + say(20))
    io.print_line("an argument nobody uses:")
    io.print_int(second(say(7), say(8)))
    io.print_line("a call inside a call:")
    io.print_int(sum(say(say(1) + say(2)), say(4)))
}
```

<!-- run go docs/book/code/order/say.oro -->
```
a call:
1
2
3
an addition:
10
20
30
an argument nobody uses:
7
8
8
a call inside a call:
1
2
3
4
7
```

- **Arguments are worked out from left to right**, and all of them before the function is called:
  1, then 2, then their sum.
- **So are the two sides of `+`**: 10, then 20.
- **An argument is worked out whether the function uses it or not.** `second` throws its first
  argument away, and 7 was printed all the same. The print was written in `main`, and it happens
  where it was written.
- **The inside comes first.** `say(1) + say(2)` is an argument of a `say`, which is an argument of
  `sum`: 1, 2, then their sum 3, and only then 4.

Here is the same program on Windows, a different compiler and a different machine code:

<!-- run windows docs/book/code/order/say.oro -->
```
a call:
1
2
3
an addition:
10
20
30
an argument nobody uses:
7
8
8
a call inside a call:
1
2
3
4
7
```

The order is the language's and not the target's. That is a promise many languages do not make.
In C the arguments of a call may be worked out in any order the compiler likes, so that each
machine may choose the faster. Kernighan and Ritchie's own book warns about
`printf("%d %d\n", ++n, power(2, n))`, which, it says, "can produce different results with
different compilers". The trade was reasonable for the machines of 1972, and it has been a source
of bugs since. Java and JavaScript fix the order, left to right; Go fixes it for calls. This
language fixes it for everything that does something.

And for what does nothing? `square(7)` has no effect, so nobody can tell when it is worked out,
or whether it is worked out twice, or at all if its value is never needed. The compiler uses that
freedom to make programs faster, and Part 2 shows how far it goes. The rule it may never break is
this chapter's: **what a program does, it does once, where it was written, in the order it was
written.**

## What to remember

- **An effect is what an expression does besides having a value.** Printing is the one met so far.
- **`io.print`, `io.print_line`, `io.print_int`** print a text, a text and the end of its line, a
  whole number and the end of its line. Each gives back `()`, which is nothing.
- **A statement is a line that binds no name.** Lines are done in the order written.
- **A binding is worked out once, where it is written.** Using its name again does not do it
  again, and never using its name does not undo it.
- **Arguments are worked out left to right, before the call**, used or not, and the inside of an
  expression before the outside.
- **The order is the same on every target.**
- **A function's name by itself does nothing**, and is refused as a statement. Call it.

## Exercises

1. Without running it, write down what this prints. Then run it.

   ```oro
   use io

   fn say(n) { io.print_int(n); n }
   fn first(a, b) { a }

   export fn main() {
       x = say(1)
       y = first(say(2), say(3))
       io.print_int(x + y + say(4))
   }
   ```

2. Write `twice_shown`, which prints a number twice and is that number. Use `shown`, which prints
   it once and is that number.

### Answers

<!-- file docs/book/code/order/ex-guess.oro -->
```oro
use io

fn say(n) { io.print_int(n); n }
fn first(a, b) { a }

export fn main() {
    x = say(1)
    y = first(say(2), say(3))
    io.print_int(x + y + say(4))
}
```

<!-- run go docs/book/code/order/ex-guess.oro -->
```
1
2
3
4
7
```

1, 2 and 3 are printed where they are written, 3 although `first` does not use it. Then 4, and
then the sum: 1 + 2 + 4.

<!-- file docs/book/code/order/ex-twice.oro -->
```oro
use io

fn shown(n) { io.print_int(n); n }
fn twice_shown(n) { shown(n); shown(n) }

export fn main() {
    io.print_int(twice_shown(6) + 1)
}
```

<!-- run go docs/book/code/order/ex-twice.oro -->
```
6
6
7
```

The first `shown(n)` is a statement, and the second is the function's value.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#doing-things-in-order).

Next: [chapter 4](choice.md), Choice: a value that is one of two, and how a program does one thing
or another.

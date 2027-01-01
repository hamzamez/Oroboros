# 23. Failures

Every function so far has done what it was asked. Give `half` an even number and it halves
it. But ask for half of 7, or for the contents of a file that is not there, or for the
number written in the text `"12x"`, and there is no answer to give.

This is not a corner of programming. Most of the code in a serious program is about what
happens when something does not work, and most of the bugs that matter are in it, because
it is the code that runs least and is tested least. That is measured, not folklore: a 2014 study
took 198 failures that users of five large data systems had reported, the kind that lose data or
take a whole cluster down, and found that 92 in 100 of the catastrophic ones began with an error
that was detected and then handled wrongly. A third of those were handlers that were empty, or
that caught a failure and logged it and went on, or that held a comment saying *TODO*. So the
question of this chapter is:
**what does a function say when it cannot do what it was asked, and how do you make sure
someone listens?**

The answer is three sentences.

> **A failure is a value.** A function that can fail returns a variant: one case carrying the
> answer, the others saying what went wrong.
>
> **`try` goes on if a step succeeded and passes any failure straight out. `expect` goes on if
> it succeeded and stops the program if not, with a reason.**
>
> **A result may not be dropped.** It is looked at, passed on, or discarded on purpose with
> `ignore`.

Along the way: the three older answers and what is wrong with each, a rocket lost to an
unheard error, why "it cannot fail" should be written down as a sentence in the program, and
what a file system can say besides yes.

The examples are in [code/fail/](code/fail/). `go run docs/book/check.go
docs/book/failures.md` re-runs every block.


## 23.1 Three answers that do not work

**Return a special number.** C's `getchar` returns −1 at the end of input; `indexOf` returns
−1 for "not found". [Chapter 11](data.md) met this: the special number is also an ordinary number, and
sooner or later someone uses it as one. A price of −1. A position of −1, used as an index.

**Return nothing special and set a flag somewhere.** C's library does this too: the function
returns something, and a global variable called `errno` says whether to believe it. Nothing
makes anyone look at the flag, and mostly nobody does.

**Throw an exception.** The function does not return at all: control jumps to whatever
enclosing code said it would handle that kind of failure, however far away. This is the
answer of Java, Python, JavaScript and C++, and it fixes the first two problems: a failure
cannot be mistaken for an answer, and cannot be silently ignored, since an unhandled one
stops the program. Its cost is that it is invisible. Looking at a line `total = price(x) +
tax(x)` you cannot tell whether it can jump out of the function, or from where. Every call
is a possible exit, and code that must leave things tidy (close the file, release the lock)
has to be written as though any line might be its last.

On 4 June 1996 the first Ariane 5 rocket turned over and broke up 37 seconds after launch.
Its guidance software had converted a number to a 16-bit integer, the number did not fit,
and the conversion raised an exception that nothing was written to handle. The guidance
computer shut down, and so did its identical backup, for the identical reason. The value
was not even needed after lift-off.

What all three share: **the possibility of failure is not in the function's header.** You
find out by reading the manual, or by an outage.

## 23.2 A failure is a value

[Chapter 11](data.md) already has the right tool. "An answer, or a reason there is none" is a variant
with two cases.

<!-- file docs/book/code/fail/half.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

export fn main() {
    show(half(10))
    show(half(7))
    show(half(0))
}
```

<!-- run go docs/book/code/fail/half.oro -->
```
5
-7
0
```

`result` is a library module, a few lines long. It declares

```oro
pub set Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant
```

a variant with two cases and two parameters: **`'ok(T)`** carries an answer of kind `T`, and
**`'err(E)`** carries a description of the failure, of kind `E`. (The two words after the
cases, `success` and `relevant`, are what this chapter is about. They come in [§23.3](#passing-a-failure-on-try) and [§24.1](results.md#a-result-must-be-used).)
Since it lives in another module, its tags are written `result.'ok` and `result.'err`
([chapter 11](data.md)).

`half` answers `result.'ok(n / 2)` for an even number and `result.'err(n)` for an odd one,
handing back the number it could not halve. `show` takes a result apart with `case` and
prints the answer, or the offending number with a minus sign. Half of 0 is 0, a perfectly
good answer that nobody will mistake for a failure.

Everything [chapter 11](data.md) said applies. The only way to the answer is a `case` that has an arm
for `'err`. A caller cannot forget that `half` may fail, because there is no `half(n) + 1`:
a result is not a number.

Compare `Maybe` from [chapter 11](data.md). `'nothing` says *that* there is no answer. `'err(e)` says
*why*. When there is only one possible reason, use the first. When the caller might want to
know which of several things went wrong, use the second.

## 23.3 Passing a failure on: `try`

One step that can fail is easy. Real work is several in a row, each needing the one before:
open the file, *then* read it, *then* parse what was read. If any step fails, the whole
thing fails, for that step's reason.

An eighth of a number is half of half of half. With `case`:

<!-- file docs/book/code/fail/pyramid.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

fn eighth(n ∈ 0..1000000) {
    case half(n) {
        result.'err(e) -> result.'err(e)
        result.'ok(a) -> case half(a) {
            result.'err(e) -> result.'err(e)
            result.'ok(b) -> half(b)
        }
    }
}

export fn main() {
    show(eighth(80))
    show(eighth(20))
    show(eighth(6))
    show(eighth(7))
}
```

<!-- run go docs/book/code/fail/pyramid.oro -->
```
10
-5
-3
-7
```

80 halves three times to 10. 20 halves to 10, then to 5, and 5 is odd: the failure names 5.
6 fails at 3. 7 fails at once.

It works, and look at its shape. Half the lines say `result.'err(e) -> result.'err(e)`: *if
it failed, fail the same way.* Each step pushes the next one further to the right. Ten steps
would be a staircase off the edge of the screen, and nine of its lines would be that same
line. (Go programmers will recognize `if err != nil { return err }`, which is the same line
in another spelling.)

**`try`** is that line, written once. The first thing most people write is this:

<!-- file docs/book/code/fail/no-bare.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

fn quarter(n ∈ 0..1000000) {
    try a = half(n) { half(a) }
}

export fn main() {
    show(quarter(80))
}
```

<!-- gen go docs/book/code/fail/no-bare.oro -->
```
oro: docs/book/code/fail/no-bare.oro: line 9: `try` takes a success apart, and `a` is a name alone: write its constructor, `try result.'ok(a) = …`, or `try 'some(a) = …` of an Option
```

A language with exceptions writes just that, and Rust's `let a = half(n)?` unwraps the success
without naming it. Here the left side of a `try` is a pattern, as an arm of a `case` is, and it
names the case the program goes on with. So the line says `'ok` where it means `'ok`:

<!-- file docs/book/code/fail/try.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

fn eighth(n ∈ 0..1000000) {
    try result.'ok(a) = half(n) {
        try result.'ok(b) = half(a) {
            half(b)
        }
    }
}

export fn main() {
    show(eighth(80))
    show(eighth(20))
    show(eighth(6))
    show(eighth(7))
}
```

<!-- run go docs/book/code/fail/try.oro -->
```
10
-5
-3
-7
```

Read `try result.'ok(a) = half(n) { … }` as: *compute `half(n)`. If it is an `'ok`, call
what it carries `a` and go on with the block. If it is anything else, that is my answer:
stop here and hand it out unchanged.*

The same four results. A `try` *is* the `case` above, with the pass-it-on arm written for
you: no more, no less. What is left on the page is the path where everything works, which is
the path you want to read, with each possible failure point marked by the word `try`. That
is the difference from an exception: every place this function can leave early is visible,
and it says `try`.

The block of a `try` must itself give a result, since "everything worked" has to be an
`'ok` and a later failure an `'err`. Here the innermost block is `half(b)`, which is one.

### Which case is success?

`try` continues on one case and leaves on all the others. How does it know which is which?
The declaration says: **`success 'ok`**. That is the first of the two extra words.

A variant with no case marked cannot be used with `try`:

<!-- file docs/book/code/fail/no-success.oro -->
```oro
set Light = 'red ∪ 'green

fn pick(n ∈ 0..1) { if n == 0 { 'red } else { 'green } }

export fn f(n ∈ 0..1) (Light) { try 'red = pick(n) { 'green } }
```

<!-- gen go docs/book/code/fail/no-success.oro -->
```
oro: docs/book/code/fail/no-success.oro: f: try: Light does not say which of its values is the success, the one try goes on with: its set marks it, set Light = 'c(T) ∪ … success 'c (spec/errors.md §2)
```

and `try` may name only the case that is marked:

<!-- file docs/book/code/fail/no-err.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn f(n ∈ 0..1000000) (result.Result(Int, Int)) {
    try result.'err(e) = half(n) { result.'ok(e) }
}
```

<!-- gen go docs/book/code/fail/no-err.oro -->
```
oro: docs/book/code/fail/no-err.oro: f: try: 'err is not the success of Result, which is 'ok: try continues on success alone
```

(Mathematicians call this pattern the *exception monad*: computations that either give a value or stop with a reason, chained so that the
first stop wins.)

### What it costs

<!-- file docs/book/code/fail/quarter.oro -->
```oro
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

export fn quarter(n ∈ 0..1000000) (result.Result(Int, Int)) {
    try result.'ok(h) = half(n) { half(h) }
}
```

<!-- gen go docs/book/code/fail/quarter.oro -->
```go
func FailQuarter(v0 int) (int, int, int) {
    if ((v0 & 1) == 0) {
        v7 := (v0 >> 1)
        if ((v7 & 1) == 0) {
            return 0, (v7 >> 1), 0
        }
        return 1, 0, v7
    }
    return 1, 0, v0
}
```

Read it with [chapter 11](data.md) [§39.2](becomes.md#what-a-variant-becomes) in hand. The first test of evenness is also the first `half`'s tag,
`'ok` where it holds, so the `try` is taken apart inside it: `v7` is what that `'ok` carries, read
in the arm that computed it. Two tests of "is it even?", which the problem requires, and three
`return`s, the code a person would write. No result was allocated and nothing was thrown: a
`Result` inside a function is at most a few local integers, here none, and a failure leaving the
function is an ordinary `return` of three values.

The result exists only at the export's edge, as [chapter 11](data.md)'s tag and slots: 0 or 1 for
`'ok` or `'err`, a slot for the answer, a slot for the reason.

## 23.4 A step that needs an earlier answer

In `eighth` each step used the answer of the one just before. Often a later step needs
answers from *two* earlier ones: half of `a` plus half of `b`. Put one `try` inside the
other, and the inner block can see both names:

<!-- file docs/book/code/fail/both.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

fn sum_halves(a ∈ 0..1000000, b ∈ 0..1000000) {
    try result.'ok(x) = half(a) {
        try result.'ok(y) = half(b) { result.'ok(x + y) }
    }
}

export fn main() {
    show(sum_halves(40, 4))
    show(sum_halves(40, 5))
    show(sum_halves(41, 4))
}
```

<!-- run go docs/book/code/fail/both.oro -->
```
22
-5
-41
```

20 + 2 is 22. When the second number is odd the failure names it, and when the first is odd
the second is never looked at: the outer `try` has already given its answer.

Read the nesting as a sentence. "Try for `x`. If that worked, try for `y`. If that worked
too, the answer is `x + y`." Each `try` is one place the function may leave, and the block
after it is everything that happens if it does not.

### Several steps in one `try`

Three steps would be three levels of braces, and ten would march off the right edge of the
page. So a `try` takes a list. The steps are separated by commas, run from left to right,
and the first that is not a success is the answer:

<!-- file docs/book/code/fail/several.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

fn sum_halves(a ∈ 0..1000000, b ∈ 0..1000000) {
    try result.'ok(x) = half(a), result.'ok(y) = half(b) { result.'ok(x + y) }
}

fn three(a ∈ 0..1000000, b ∈ 0..1000000) {
    try result.'ok(x) = half(a), result.'ok(y) = half(b), result.'ok(z) = half(y) {
        result.'ok(x + y + z)
    }
}

export fn main() {
    show(sum_halves(40, 4))
    show(three(40, 4))
    show(three(40, 6))
    show(three(41, 6))
}
```

<!-- run go docs/book/code/fail/several.oro -->
```
22
23
-3
-41
```

`sum_halves` is the function above with one pair of braces fewer. The two spellings mean
exactly the same thing: a `try` with a list *is* the nested `try`s, written flat.

`three` shows what that buys. Its third step is `half(y)`, and `y` is the name the second
step bound: **each step can use the names of the steps before it.** With 40 and 4 the
halves are 20 and 2, and half of 2 is 1, so 23. With 40 and 6 the second step gives 3, and 3
has no half: the third step fails and names the 3. With 41 the first step fails, and neither
of the others is run.

This is the shape most real work has: open the file, then read it, then parse what was
read, then check the total. Each step needs what the one before produced, any of them can
fail, and the reader should be able to see the whole sequence at a glance.

## 23.5 Failure in a loop

A `try` may be the last thing in a loop's arm, with `again` inside its block. If the step
succeeds the loop goes round. If it fails, the failure is the loop's answer, and the loop is
over:

<!-- file docs/book/code/fail/loop.oro -->
```oro
use io
use result

fn half(n ∈ 0..1000000) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }

fn show(r) { case r { result.'ok(v) -> io.print_int(v); result.'err(e) -> io.print_int(-e) } }

fn small(v) { if 0 <= v && v <= 1000000 { v } else { 1 } }

fn halves(t) {
    loop i = 0, acc = 0 {
        i >= len(t) || acc > 1000000 -> result.'ok(acc)
        else -> {
            try result.'ok(h) = half(small(t[i])) {
                again(i + 1, acc + h)
            }
        }
    }
}

export fn main() {
    show(halves(array { 2, 4, 6 }))
    show(halves(array { 2, 5, 6 }))
    show(halves(array { }))
}
```

<!-- run go docs/book/code/fail/loop.oro -->
```
6
-5
0
```

Half of each of 2, 4 and 6, added up: 6. In the second table the 5 stops everything, and the
6 after it is never looked at. That is "do this to every item, and stop at the first one
that cannot be done", which is what processing a file line by line is.

[Chapter 9](loop.md) said `again` may stand only at the end of an arm. The block of a `try` counts,
because it runs once, at once, and nothing happens after it. So the loop's arms are still
its complete list of ways round, and the `try` adds one way out.

## What to remember

- **A failure is a value.** A function that can fail returns a variant. The library's is
  `result.Result(T, E)`: `result.'ok(v)` or `result.'err(why)`.
- **The only way to the answer is a `case` with an arm for the failure.**
- **`try 'ok(x) = e { … }`** continues on success with `x`, and gives any other case as the
  answer, unchanged. It is a `case` with the pass-it-on arms written for you.
- **Each place a function can leave early says `try`.** Nothing leaves invisibly.
- **`try a, b, c { … }`** is several steps in order, each seeing the names bound before
  it. The first that is not a success is the answer.
- **`try` may hold `again`**: a loop that stops at the first failure.
- **It costs at most a tag compare inside a program**: a result is a few local integers, never
  an object, often none where the test that chose it is still at hand, and a failure leaving a
  function is a plain return.

## Exercises

1. A character's number is a digit's where it is 48 to 57. Write `digit`, which answers the
   digit or fails with the number it was given, and `sum`, which adds two digits and fails where
   either is none. Print the sum for 51 and 52, and for 51 and 120.

### Answers

<!-- file docs/book/code/fail/ex-digit.oro -->
```oro
use io
use result

fn digit(c ∈ 0..255) { if 48 <= c && c <= 57 { result.'ok(c - 48) } else { result.'err(c) } }

fn sum(a ∈ 0..255, b ∈ 0..255) {
    try result.'ok(x) = digit(a) {
        try result.'ok(y) = digit(b) {
            result.'ok(x + y)
        }
    }
}

fn show(r) {
    case r {
        result.'ok(v) -> io.print_int(v)
        result.'err(c) -> io.print_line("not a digit: " ++ decimal(c))
    }
}

export fn main() {
    show(sum(51, 52))
    show(sum(51, 120))
}
```

<!-- run go docs/book/code/fail/ex-digit.oro -->
```
7
not a digit: 120
```

`sum` says `try` at each of the two places it can leave early, and says nothing of failure
anywhere else.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#failures). What other languages do about it is in [Coming from another language](languages.md#failures).

Next: [chapter 24](results.md), Results that must be used, and giving up.

# 29. A whole program

Twenty chapters, each about one idea, each with examples of five or ten lines. A reader
could finish them knowing every construct and still not know what a *program* looks like:
which constructs carry the weight, how the pieces meet, how much of the text is about the
problem and how much is about proof.

So this chapter introduces nothing. It reads one complete program from its first line to
its last, and at each line asks two questions: **what is this for, and which chapter taught
it?**

The program is a ledger. It reads a file of purchases, a price and a quantity on each line,
and prints the subtotal, the sales tax and the total:

```
12.50 2
0.99 3
3 10
```

It is 74 lines. It reads a file that may not exist, treats text that may be malformed, does
exact arithmetic on money, and runs unchanged on Go, the JVM and Windows. It is adapted from
`examples/num/ledger.oro` in this repository, and it is in [code/whole/](code/whole/). `go
run docs/book/check.go docs/book/whole.md` re-runs every block. Checked 2026-12-23.

---

## 29.1 Running it

Before reading it, watch it work. The program is a module, `ledger`, with one public
function, and a three-line entry program names the file:

<!-- file docs/book/code/whole/purchases.oro -->
```oro
use ledger

export fn main() {
    ledger.run("docs/book/code/whole/purchases.txt")
}
```

<!-- run go docs/book/code/whole/purchases.oro -->
```
subtotal 57.97
tax      4.78
total    62.75
```

Check it by hand. 12.50 × 2 is 25.00. 0.99 × 3 is 2.97. 3 × 10 is 30.00. Together 57.97.
The tax at 8.25% is 4.782525, which is 4.78 to the cent. And 57.97 + 4.78 is 62.75.

<!-- run windows docs/book/code/whole/purchases.oro -->
```
subtotal 57.97
tax      4.78
total    62.75
```

<!-- portable docs/book/code/whole/purchases.oro -->
```
portable to go, java, windows — not browser
```

The same text, the same three lines, on a Go binary and in a native Windows executable
with no runtime under it. Now the source.

---

## 29.2 The header

<!-- part docs/book/code/whole/ledger.oro -->
```oro
// ledger: the subtotal, tax and total of a file of lines `PRICE QUANTITY`.
//
// A price has at most two places after its point (`12.50`, `3`, `0.99`) and a
// quantity is a whole number. The tax is 8.25% of the subtotal, rounded to the
// cent, a half going away from zero. Every amount is exact.
use io
use os
use num
use result

cap_in = 2^16
```

**The comment** says what the program does, what input it accepts, and the one decision in
it that is a matter of law and not of arithmetic: which way a half-cent of tax rounds.
[Chapter 9](numbers.md) said that choice belongs in the program text. It belongs in the first comment too.

**Four `use` lines** ([chapter 4](modules.md)). Not one of them is the language. `io` prints, `os` reads
files, `num` writes a number as text, `result` is the variant a fallible function returns.
[Chapter 24](targets.md) showed what each is underneath: a folder with a file per target. This program
never says which target, and that is why it runs on every one that can read a file.

**`cap_in = 2^16`** is a constant ([chapter 3](def.md)): a name for a number, computed while
compiling. It is the largest file the program accepts, 65536 bytes, and [§29.7](#taking-the-guards-out) asks what
depends on it.

---

## 29.3 Two small functions

<!-- part docs/book/code/whole/ledger.oro -->
```oro
fn digit?(b) { b >= 48 && b <= 57 }

// The number written by `digits` with `places` of them after the point:
// 1250 with two places is 12.50.
fn price(digits ∈ 0..10^7, places ∈ 0..2) {
    case {
        places == 2 -> digits * 0.01
        places == 1 -> digits * 0.1
        else -> digits * 1.0
    }
}
```

**`digit?`** asks whether a byte is one of the characters `0` to `9`. [Chapter 10](text.md): those are
numbers 48 to 57 in ASCII, in order. The file is read as bytes ([chapter 14](tables.md)), so the question
is a comparison of numbers. A `?` may end a name, and here it marks a function that answers
yes or no.

**`price`** is where text becomes money. The reading loop below collects a price's digits as
one integer, ignoring the point, and counts how many came after the point. `12.50` arrives
as `digits` = 1250 and `places` = 2. `price` moves the point back: 1250 × 0.01.

Three things are packed into those six lines.

- **`0.01` is one hundredth, exactly** ([chapter 9](numbers.md)). `digits * 0.01` is an exact decimal. No
  double is anywhere in this program.
- **The header's sets are claims** (chapters [7](integers.md) and [18](claims.md)). `digits ∈ 0..10^7` and `places ∈
  0..2` are obligations on whoever calls `price`. The loop must prove them, and [§29.5](#the-loop) shows
  how.
- **The three arms give three different scales**: hundredths, tenths, units. The compiler
  holds a decimal as an integer numerator at a scale known while compiling ([chapter 9](numbers.md)), so
  it has to bring the arms to one scale, hundredths, where they meet. `digits * 1.0` has a
  point for that reason: it makes the third arm a number of the same kind as the other two.

Neither function exists when the program runs. Both are run by the compiler where they are called
([chapter 3](def.md)).

---

## 29.4 The report

<!-- part docs/book/code/whole/ledger.oro -->
```oro
fn report(sum) {
    tax = round(D(2, 0..10^10), sum * 0.0825, 'half_away)
    io.print_line("subtotal " ++ num.decimal(sum, 2))
    io.print_line("tax      " ++ num.decimal(tax, 2))
    io.print_line("total    " ++ num.decimal(sum + tax, 2))
}
```

The whole of the program's arithmetic about tax is the first line, and it is [chapter 9](numbers.md) in
one expression.

- **`sum * 0.0825`** is the exact tax: for 57.97, the number 4.782525. Six places, more than
  any currency has.
- **`round(D(2, 0..10^10), …, 'half_away)`** is the one place in the program where precision
  is given up, on purpose, and it says three things. *Onto what*: `D(2, …)`, amounts with
  two places. *Within what*: 0 to 10¹⁰. *Which way*: `'half_away`, a half-cent goes up. That
  mode is the tax authority's choice. The default, ties to even, would be the statistician's.
- The rounding **must land in its set**, an obligation. It is proven from a bound on `sum`
  that the loop maintains, and [§29.6](#the-world) removes that bound to show the refusal.

Then three lines of output. `num.decimal(sum, 2)` is the number as text with two places,
`++` joins text ([chapter 10](text.md)), and `io.print_line` is the effect ([chapter 6](effects.md)). The three prints
happen in the order written because effects are never reordered.

`sum + tax` is exact, since both are decimals, so the three numbers printed always add up.
In a program that used doubles they would add up most of the time.

---

## 29.5 The loop

This is the heart: thirty-six lines that turn bytes into a sum.

<!-- part docs/book/code/whole/ledger.oro -->
```oro
fn ledger(src) {
    var digits := 0
    var places := 0
    var point := false
    var qty := 0
    var field := 0
    var sum := 0.0
    var bad := false
```

**Seven cells** ([chapter 15](state.md)). Together they are everything the program remembers while it
reads:

| cell | what it holds |
|---|---|
| `digits` | the digits of the price seen so far on this line, as one integer |
| `places` | how many of those came after the point |
| `point` | whether the point has been seen |
| `qty` | the quantity seen so far |
| `field` | 0 while reading the price, 1 while reading the quantity |
| `sum` | the subtotal of all finished lines: a decimal |
| `bad` | whether any line was malformed |

[Chapter 15](state.md) said a cell is a notation for a loop variable, and that cells are the better
spelling when a value changes on some trips and not others. This loop is that case exactly.
On a typical trip one or two of the seven change. Written with `again(…)` carrying all
seven, every arm would list seven values, six of them unchanged.

<!-- part docs/book/code/whole/ledger.oro -->
```oro
    loop i = 0 {
        i > len(src) -> if bad { io.print_line("a line is not PRICE QUANTITY") } else { report(sum) }
        else -> {
            b = if i < len(src) { src[i] } else { 10 }
```

**One loop variable, `i`**, the position in the file ([chapter 13](loop.md)), and two arms.

The first arm is the exit. Note `i > len(src)`, not `>=`: the loop takes one trip *past* the
end. The line below explains why. At the position one past the last byte, `b` is 10, the
newline character. Many files do not end with a newline, and a last line with none would
never be finished. Pretending there is one more newline closes it, and costs nothing when
the file already had one.

That line is also the proof that `src[i]` is a position ([chapter 14](tables.md)). The guard `i <
len(src)` is right there, and `i` started at 0 and only goes up. Nothing else in the program
reads `src`.

At the exit there are two outcomes: a complaint, or the report.

<!-- part docs/book/code/whole/ledger.oro -->
```oro
            case {
                b == 10 -> {
                    if field == 1 && sum < 10^10 { sum := sum + price(digits, places) * qty }
                    if field == 0 && digits > 0 { bad := true }
                    digits := 0
                    places := 0
                    point := false
                    qty := 0
                    field := 0
                }
```

Inside, a `case` over what the byte is ([chapter 5](choice.md)), tried in order. First, **a newline**:
the line is over.

- If the line got as far as its quantity (`field == 1`), add it in: price times quantity.
  This is the only place `sum` grows. `price(digits, places) * qty` is a decimal times an
  integer, exact.
- If a price was begun and no quantity followed, the line is malformed.
- Then five cells go back to their starting values, ready for the next line.

The `&& sum < 10^10` is a guard of the kind [chapter 13](loop.md) described: a bound stated where the
compiler can lean on it. [§29.6](#the-world) returns to it.

<!-- part docs/book/code/whole/ledger.oro -->
```oro
                b == 32 && field == 0 -> { field := 1 }
                b == 46 && field == 0 && !point -> { point := true }
                digit?(b) && field == 0 && digits < 10^6 && places < 2 -> {
                    digits := digits * 10 + (b - 48)
                    if point { places := places + 1 }
                }
                digit?(b) && field == 1 && qty < 100 -> { qty := qty * 10 + (b - 48) }
                b == 13 -> ()
                else -> { bad := true }
            }
            again(i + 1)
        }
    }
}
```

The other bytes, one arm each:

- **A space** (32), while reading the price: the price is over, the quantity begins.
- **A point** (46), in the price, if there has not been one already.
- **A digit in the price.** `digits * 10 + (b - 48)` is positional notation, [chapter 10](text.md) run
  forwards: shift what you have one place left and add the new digit. `b - 48` is the
  digit's value. If the point has gone by, count a place.
- **A digit in the quantity**: the same step.
- **A carriage return** (13), which Windows puts before each newline: ignored.
- **Anything else**: the line is bad. A letter, a comma, a second point, a third digit after
  the point, a space in the quantity: they all land here, because every arm above is
  guarded by exactly the situation in which its byte is welcome.

Then `again(i + 1)`: on to the next byte.

What you are looking at is a **state machine** ([chapter 11](data.md)): the cells are the state, each
byte is an input, and the arms are the table of what each input does in each state. Every
program that reads text is one, underneath. This one is written out plainly.

### The guards are the proofs

Look again at two of those arms:

```oro
digit?(b) && field == 0 && digits < 10^6 && places < 2 -> { … }
digit?(b) && field == 1 && qty < 100 -> { … }
```

`digits < 10^6` and `places < 2` and `qty < 100` are not there for the parsing. They are
there because of what they make true. With `digits` below 10⁶ before the step, `digits * 10
+ 9` is below 10⁷ after it, and `price` demanded `digits ∈ 0..10^7`. With `places` below 2
before, it is at most 2 after, and `price` demanded `places ∈ 0..2`. With `qty` below 100
before, it is below 1000 after, which bounds the product.

They also do a second job. A price with too many digits, or a quantity over 999, fails its
guard, falls through to `else`, and the line is reported as bad. So **the limit the proof
needs and the limit the user is told about are the same test.** That is [chapter 13](loop.md)'s lesson
in its best form. A program that reads numbers from a file has to have *some* largest number
it accepts. Here the compiler made the author pick one, write it down, and say what happens
past it.

---

## 29.6 The world

<!-- part docs/book/code/whole/ledger.oro -->
```oro
pub fn run(path) {
    case os.ReadFile(path) {
        result.'err(why) -> io.print_line("cannot read that file")
        result.'ok(src) -> if len(src) >= cap_in { io.print_line("file is too large") } else { ledger(src) }
    }
}
```

The last function, and the only `pub` one ([chapter 4](modules.md)): the module's whole interface.

`os.ReadFile(path)` returns a result ([chapter 17](failures.md)), and the `case` answers for both tags.
There is no way to reach `src` except through the `'ok` arm, so there is no way to forget
that the file might not be there.

Two files in the same folder show the two failures. One has a comma where a point should
be:

<!-- file docs/book/code/whole/typo.oro -->
```oro
use ledger

export fn main() {
    ledger.run("docs/book/code/whole/typo.txt")
}
```

<!-- run go docs/book/code/whole/typo.oro -->
```
a line is not PRICE QUANTITY
```

and one does not exist:

<!-- file docs/book/code/whole/missing.oro -->
```oro
use ledger

export fn main() {
    ledger.run("docs/book/code/whole/missing.txt")
}
```

<!-- run go docs/book/code/whole/missing.oro -->
```
cannot read that file
```

<!-- run windows docs/book/code/whole/missing.oro -->
```
cannot read that file
```

Neither is a crash. A program that meets bad input and says so, in a sentence, has done its
job.

---

## 29.7 Taking the guards out

The claim of this book is that those guards are not decoration. The way to check a claim
like that is to remove one and see what happens. Each program below is the ledger with one
change, and all but the last are refused.

**Forget that the file may be missing.** Delete the `'err` arm:

<!-- gen go docs/book/code/whole/no-err.oro -->
```
oro: run, line 69: case on Result is not exhaustive: err is unmatched. Add it a clause, or an `else`
```

[Chapter 11](data.md): a `case` answers for every tag.

**Read one byte past the end.** Replace `b = if i < len(src) { src[i] } else { 10 }` with
`b = src[i]`:

<!-- gen go docs/book/code/whole/no-end.oro -->
```
oro: ledger, line 43: src[i] is an indexing, and i < len(src) does not follow
  known: 0 <= i, i <= 65535
  false at: i = 1
```

[Chapter 14](tables.md). The loop runs while `i <= len(src)`, and at `i == len(src)` there is no byte.

**Let a price have any number of places.** Remove `&& places < 2`:

<!-- gen go docs/book/code/whole/no-places.oro -->
```
oro: ledger, line 46: price's parameter places is in 0..2, which is not proven here
  known: 0 <= i, i <= 65535, 0 <= sum, sum <= 999999999999
  false at: i = 3, sum = 0
```

[Chapter 7](integers.md): a parameter's set is an obligation at the call. Without the guard, `places` can
count as high as the line is long, and `price` has no arm for 3.

**Let the subtotal grow without limit.** Remove `&& sum < 10^10`:

<!-- gen go docs/book/code/whole/no-sum.oro -->
```
oro: report, line 26: round(D(2, 0..10000000000), …)'s value inside its set: not proven (the numerator is [0, 5401313280000000], its set's ends 0..1000000000000) (ADR 0086, numbers.md §3)
```

[Chapter 9](numbers.md): a rounding must land in its set. The message shows the compiler's arithmetic.
Without the guard it bounded the subtotal by multiplying out the worst case, every line of
the largest file at the largest price and quantity, and the tax on *that* is past the 10¹⁰
the tax's set allows. With the guard, the subtotal is below 10¹⁰ plus one line, and its tax
fits.

**Accept a file of any size.** Remove the test against `cap_in`:

<!-- portable docs/book/code/whole/no-size.oro -->
```
portable to go, java, windows — not browser
```

This one is refused nowhere, and that is an answer too. A file of any length has any number
of lines, but they do not all add into `sum`: the guard `sum < 10^10` stops adding at 10¹⁰,
so the subtotal is never past 10¹⁰ plus one line, and that fits in the smallest word of the
four, JavaScript's. The compiler reads the bound from the guard and needs nothing from the
file's size. `cap_in` still bounds what the program holds in memory, and one thing more does rest on
it, which is reported and not refused: that the loop over the file *ends*. With it Go's note says
*2 of 2 loop(s) proven terminating*, and without it *1 of 2*.

Five changes, four refusals, and each refusal pointed at a real hole: a file not there, a
read past the end, a case with no arm, a number too large for where it is going. In most
languages each of those programs compiles, and each of those bugs is found by a user. The
fifth change opened no hole in the answer, because a guard elsewhere already closed it, and removing a
line to see what breaks is how you find which lines carry the proof.

One honest note about the messages. Remove `digits < 10^6` and the refusal comes from far
away, inside the library function that prints the result, which is the first place the
too-large number gets somewhere it does not fit. The compiler tells you where the proof
broke, and that is not always where the cause is. [Chapter 18](claims.md)'s advice applies: state what
you believe near where you believe it, and the refusal moves there.

---

## 29.8 What came out

<!-- gen go docs/book/code/whole/purchases.oro -->
```go
func WholeMain() {
    v2, v3 := os.ReadFile("docs/book/code/whole/purchases.txt")
    if (v3 == nil) {
        if (len(v2) >= 65536) {
            fmt.Println("file is too large")
        } else {
            var v27 int = 0
```

The first seven lines of the Go, and the rest follows the source as closely.

- `os.ReadFile(…)` is Go's own, returning its own `(bytes, error)`, and the `case` on the
  result is the test `v3 == nil`, the bytes `v2` read where it holds. The `result` variant made
  by the call and taken apart at once by the `case` leaves no tag behind ([chapter 11](data.md) [§11.9](data.md#what-a-variant-becomes)):
  the whole rest of the program is that test's first arm, and "cannot read that file" its
  other, at the function's end.
- `cap_in` is `65536`, in the test a few lines further on.
- The seven cells are seven Go variables, declared together before the loop. `sum`, the
  decimal, is an `int`: the subtotal in hundredths. At the loop's exit the tax is that integer
  `* 33` over 400, which is 0.0825 in lowest terms, and the rounding is an integer division
  with a correction for the half.
- The loop is a `for`.

There is one function. `ledger`, `report`, `price`, `digit?` and `run` were all run by the
compiler and written into it, along with `num.decimal`. No function is called except Go's own,
nothing is allocated except the strings that are printed, and no check runs that the source did
not write. The note above that function reads *50 of 50 integer operations bounded; 2 of 2
loop(s) proven terminating*.

It is also long: about 245 lines of Go from 74 of source, because `num.decimal` is written out
at each of its three uses, with its loop. That is the price of writing every call out, it is
the kind of cost this project measures and has not finished bringing down (on Windows such a
definition is already one function, [chapter 3](def.md) [§3.9](def.md#what-reaches-the-host)), and it should be said.

---

## 29.9 What the program is made of

Count the 74 lines by what they are for.

| | lines | chapters |
|---|---|---|
| comments and blank lines | 13 | |
| imports and a constant | 5 | 3, 4 |
| the two helpers | 8 | 5, 7, 9, 10 |
| the report: arithmetic and printing | 6 | 6, 9, 10 |
| the state: seven cells | 7 | 15 |
| the loop and its arms | 29 | 5, 11, 13, 14 |
| the file and its failures | 6 | 4, 17, 20 |

And by a different cut: of the lines that do something, which are about the *problem* and
which are about *proof*?

Almost none are about proof alone. There is no annotation here that exists only to satisfy
the compiler: no invariant, no assertion, no cast. What there is instead are five small
tests (`digits < 10^6`, `places < 2`, `qty < 100`, `sum < 10^10`, `len(src) >= cap_in`), and
each is also a statement of what input the program accepts. The sets on `price`'s header
are two more. That is the whole cost of every guarantee in [§29.7](#taking-the-guards-out).

It is worth saying what those guarantees are, for this one program, as a list:

- It never reads a byte outside the file.
- It never computes a wrong sum by overflow, on any target that accepts it.
- Every amount it prints is exact, and the three always add up.
- A missing file and a malformed line each produce a message, never a crash.
- It stops.

None of those was tested. All of them were proven, each time the program was compiled, for
every file that could ever be given to it.

---

## 29.10 Where to go from here

This book has taught what is decided and built. The repository holds a good deal more.

**Programs to read.** `examples/` has larger ones in the same style: `io/wc.oro` counts
lines, words and characters; `io/freq.oro` counts words and sorts them; `json/` reads JSON
into a table of nodes; `hash/` computes the checksums of [chapter 8](bits.md) over a file; `big/`
computes factorials, Fibonacci numbers and the digits of π, as many as you ask for; `lines/head.oro` is a
command-line tool with an option; `table/` solves a sudoku; and `logic/` holds the programs whose correctness is proven, the sieve of [chapter 20](induction.md) among them.
Each is a few screens,
and each leans on a chapter of this book harder than the chapter's own examples could.

**The specifications.** `docs/spec/` says, for each construct, what it means on every
target. Where this book and a specification disagree, the specification is right and this
book has a bug.

**The decisions.** `docs/decisions/` is more than a hundred short records, one per design
choice, each with a section titled *Why not*: the alternatives that were weighed and
rejected. If something in this language seemed strange to you (no recursion, no string
length, a name that means one thing), the reason is written down there, and so is
the argument against it.

**What is not built.** Concurrency, text you can take apart, a table that grows, a variant that
contains itself. Each is specified or researched and waiting for a program that needs it, and
each chapter ends with its own list. This book's own [README](README.md) lists, by number, every place where writing a
chapter found the compiler doing something other than what the specification says. It is a
long list. A language whose book is checked against its compiler has one.

**Two more programs.** The next two chapters read a program that collects, a word counter,
and a program that waits, a text editor with a window.

---

## What to remember

- **A program is mostly a loop over its input, a little arithmetic, and the handling of what
  can go wrong.**
- **State lives in cells, and the arms of a `case` are a table of what each input does in
  each state.**
- **Bytes in, text out.** Input is examined as a table of bytes. Output is built as text.
- **The limits a program states are its proofs.** One test both bounds the arithmetic and
  rejects the input that would break it.
- **Take a guard out and read the refusal.** It is the fastest way to learn what a line was
  for.
- **Nothing that helped you write the program is left in what runs.**

## Not built yet, and the decisions

What this program had to work around is in its chapters' own lists: text is examined as bytes
([chapter 10](text.md)), a number with a point lives in bindings and cells of a fixed
scale ([chapter 9](numbers.md)), and the file is read whole, with a stated limit.

The decisions the program leans on: exact numbers and one written rounding
([ADR 0086](../decisions/0086-a-number-is-an-element-of-z-tenth-and-a-rounding-is-its-one-lossy-operation.md));
a failure is a value ([0040](../decisions/0040-a-failure-is-a-value-of-a-marked-sum.md)); local
state as cells ([0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md));
portability computed ([0026](../decisions/0026-an-int-is-an-integer.md)).

---

Next: [chapter 30](words.md), a second program: counting words, and an argument from 1986.

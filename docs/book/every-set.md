# 61. A function for every set

Look back at how the programs of this book have written their values out. A person, in [chapter 18](state.md):

```oro
io.print_line(r[i].name ++ " " ++ decimal(r[i].born))
```

A line of this kind was written by hand for every record that was printed, in every chapter. A
record of ten fields takes ten pieces, a table of them takes a loop around that, and the next
record, which differs by one field, takes all of it again.

[§15.1](table-work.md#functions-over-tables) gave a function a set, `fn last(S, t ∈ Array(S))`, and `last` then worked on a table of
anything. But `last` does nothing with an element except hand it back. A function that writes a
value out has to look inside it, and what is inside depends on the set. So the question of this
chapter is: **can one function be written for the values of every set, a record that nobody has
thought of yet among them?**

The answer is two sentences.

> **A set is made from a few sets, `Int`, `Bool` and `String`, in a few ways: a pair, a table, a
> record, a variant.** `case S { … }` has an arm for each way, and in an arm the parts of `S` have
> names.
>
> **In an arm the function may call itself at a part's set.** Each such call is another function,
> made while compiling. When the program runs nothing calls itself, and nothing asks what kind of
> value it holds.

Along the way: the letter that C needs before it can print a number, the language that could print
anything in 1960, a ship written as JSON by five lines, a raise for everyone in a company, and a
claim that was true of everything but an empty table.

The examples are in [code/sets/](code/sets/). `go run docs/book/check.go
docs/book/every-set.md` re-runs every block.


## 61.1 The same line, again

Here are two values, each written the way a program writes it:

<!-- file docs/book/code/sets/by-hand.oro -->
```oro
use io

export fn main() {
    ada = record { name : "Ada", born : 1815 }
    io.print_line("record { born : " ++ decimal(ada.born) ++ ", name : " ++ ada.name ++ " }")
    home = record { lat : 51, lon : 0 }
    io.print_line("record { lat : " ++ decimal(home.lat) ++ ", lon : " ++ decimal(home.lon) ++ " }")
}
```

<!-- run go docs/book/code/sets/by-hand.oro -->
```
record { born : 1815, name : Ada }
record { lat : 51, lon : 0 }
```

The two lines that print are nearly the same line, and neither could be used for the other. Each
knows the names of its record's fields and which of them is a number. Add a field to the record and
the line is wrong without anything saying so: it still compiles, and prints a record with a field
missing.

**This is an old trouble.** In C, a number is printed with `printf("%d", n)`. The `%d` is there
because `printf` is handed some bytes and cannot tell what they are. The programmer tells it, with
a letter: `d` for an integer, `s` for a text. For a record C has no letter at all. Whoever declares
one writes its printing by hand, field by field, and keeps the two in step for as long as the
program lives.

Lisp went the other way, and early. By 1960 it could print any value whatever and read it back,
with two functions that the programmer never had to write. It could because a Lisp value is made in
one way only: it is a pair of two values, or it is a single thing such as a number or a name. A
function that knows what to do with a pair and with a single thing knows what to do with every
value there is.

A language with records, tables and variants has more ways than one. But it has only a few, and
that is the idea this chapter rests on.

## 61.2 Three tries

The function we want takes any value and answers its text. [§15.1](table-work.md#functions-over-tables) says how its header goes: the set
first, then a value of it.

<!-- file docs/book/code/sets/no-decimal.oro -->
```oro
use io

fn text(S, x ∈ S) (String) { decimal(x) }

export fn main() {
    io.print_line(text(1815))
    io.print_line(text("Ada"))
}
```

<!-- gen go docs/book/code/sets/no-decimal.oro -->
```
oro: text, line 3: in argument 1 of io.print_line: in argument 1 of decimal: a string literal is String, but Int is required here
```

The header is accepted for every set. The body is not. `text(1815)` is `text` with `Int` for `S`,
and its body is fine. `text("Ada")` is `text` with `String` for `S`, another function with the same
body, and `decimal` of a text means nothing. A function over `S` may only do what can be done with
every set it is called at.

[§20.2](lending.md#lending-a-buffer) had a way to ask about the set. `S ⊆ Int` is true or false while compiling, so each of the
two functions keeps one side of the `if`:

<!-- file docs/book/code/sets/two-kinds.oro -->
```oro
use io

fn text(S, x ∈ S) (String) { if S ⊆ Int { decimal(x) } else { x } }

export fn main() {
    io.print_line(text(1815))
    io.print_line(text("Ada"))
}
```

<!-- run go docs/book/code/sets/two-kinds.oro -->
```
1815
Ada
```

That is two kinds of value. The third try is the record we started with:

<!-- file docs/book/code/sets/no-record.oro -->
```oro
use io

fn text(S, x ∈ S) (String) { if S ⊆ Int { decimal(x) } else { x } }

export fn main() { io.print_line(text(record { name : "Ada", born : 1815 })) }
```

<!-- gen go docs/book/code/sets/no-record.oro -->
```
oro: main, line 5: in argument 1 of io.print_line: text(record { born ∈ Int, name ∈ String })'s answer is a record, but String is required here
```

A record is not an integer, so it took the `else`, which hands back the value as its text. Asking
`S ⊆ record { name ∈ String, born ∈ Int }` would mend this one record and no other. What the
function needs is to ask *"is `S` a record at all?"*, and then to be told what its fields are.
`⊆` cannot say that.

## 61.3 An arm for each kind of set

`case` has chosen by a value since [chapter 11](data.md). Given a set, it chooses by the set:

<!-- file docs/book/code/sets/cases.oro -->
```oro
use io

fn text(S, x ∈ S) (String) {
    case S {
        Int    -> decimal(x)
        String -> x
        Bool   -> if x { "true" } else { "false" }
    }
}

export fn main() {
    io.print_line(text(1815))
    io.print_line(text("Ada"))
    io.print_line(text(1815 < 1906))
}
```

<!-- run go docs/book/code/sets/cases.oro -->
```
1815
Ada
true
```

Each arm begins with a set, and the arm is taken where `S` is a part of it: `Int ->` is the same
question as `S ⊆ Int`. So far this is the `if` of the last section, written as a list. `S` has to
be a set the function was given. A `case` on any other set is refused.

**The arms are tried in order, and the first that fits is the body.** A narrow set goes before a
wide one:

<!-- file docs/book/code/sets/kind.oro -->
```oro
use io

fn kind(S, x ∈ S) (String) {
    case S {
        0..255 -> "a byte"
        Nat    -> "a count"
        Int    -> "an integer"
        else   -> "something else"
    }
}

export fn main() {
    io.print_line(kind(0..9, 7))
    io.print_line(kind(0..1000, 7))
    io.print_line(kind(-50..50, 7))
    io.print_line(kind(7))
    io.print_line(kind("seven"))
}
```

<!-- run go docs/book/code/sets/kind.oro -->
```
a byte
a count
an integer
an integer
something else
```

The value is 7 in the first four calls, and the answers differ, because the choice is by the set
and never by the value. The fourth call leaves the set out. [§15.1](table-work.md#functions-over-tables) said what it is then: the whole
kind, `Int`, even though 7 would fit in a byte. To get the byte's arm, say `0..9`, and it is owed.

`else` is the arm for every set that came through the others. Without one, a set that no arm takes
is refused:

<!-- file docs/book/code/sets/no-arm.oro -->
```oro
use io

fn text(S, x ∈ S) (String) {
    case S {
        Int    -> decimal(x)
        String -> x
        Bool   -> if x { "true" } else { "false" }
    }
}

export fn main() { io.print_line(text((1815, "Ada"))) }
```

<!-- gen go docs/book/code/sets/no-arm.oro -->
```
oro: main, line 11: text: its `case` on a set has no arm for Int × String
```

That is a better answer than the `else` of [§61.2](#three-tries) gave. A function that has no text for a pair now
says so, at the call that asked for one.

**A number with a point is no `Int`.** The same function, asked for the text of a price:

<!-- file docs/book/code/sets/no-price.oro -->
```oro
use io

fn text(S, x ∈ S) (String) {
    case S {
        Int    -> decimal(x)
        String -> x
    }
}

export fn main() { io.print_line(text(D(2, 0..1000), 12.5)) }
```

<!-- gen go docs/book/code/sets/no-price.oro -->
```
oro: main, line 10: text: its `case` on a set has no arm for D(2, 0..1000)
```

[Chapter 7](numbers.md)'s sets have arms of their own. `D(k, T)` takes a set of numbers with k places, and in
its body `k` is that number of places and `T` the range the set was cut to. `F64` takes the
doubles:

<!-- file docs/book/code/sets/price.oro -->
```oro
use io
use num
use double

fn text(S, x ∈ S) (String) {
    case S {
        Int     -> decimal(x)
        D(k, T) -> num.decimal(x, k)
        F64     -> double.decimal(x)
        String  -> x
    }
}

export fn main() {
    io.print_line(text(D(2, 0..1000), 12.5))
    io.print_line(text(D(3, 0..10), 0.25))
    io.print_line(text(F64, round(F64, 0.1)))
    io.print_line(text(0..9, 7))
}
```

<!-- run go docs/book/code/sets/price.oro -->
```
12.50
0.250
0.1
7
```

A price is written with the places its set has, two for one and three for the other, because the
arm was handed `k`. Nothing in the value 12.5 says how many places to write. The set does.

For these the set has to be written at the call. Left out, an integer's set is `Int`; a number
with a point has no such whole kind to fall back on, and `text(12.5)` is refused, asking for the
set.

## 61.4 A pair, and a function that calls itself

`Int × String` is the set of pairs of an integer and a text ([§12.4](option.md#why-they-are-called-products-and-sums)). There are as many sets of
pairs as there are pairs of sets, so no list of arms can name them all. An arm can say what they
have in common:

```oro
A × B -> …
```

This arm takes any set of pairs, and inside it `A` and `B` are the two sets the pair is made of.
For `Int × String`, `A` is `Int` and `B` is `String`.

Now the text of a pair `(a, b)` is easy to say: a bracket, the text of `a`, a comma, the text of
`b`, a bracket. "The text of `a`" is the function we are writing. So `text` has to call `text`.

The language has refused that since [chapter 9](loop.md):

<!-- file docs/book/code/sets/no-down.oro -->
```oro
use io

fn down(n ∈ Nat) (Nat) { if n == 0 { 0 } else { down(n - 1) } }

export fn main() { io.print_int(down(3)) }
```

<!-- gen go docs/book/code/sets/no-down.oro -->
```
oro: main, line 5: down calls itself, so it is a function of the logic: it is never run (a repetition that runs is a loop, ADR 0014), and stands in a `where`, an `ensure`, an `invariant` or an `assert` (ADR 0268)
```

And yet this compiles, and runs:

<!-- file docs/book/code/sets/pair.oro -->
```oro
use io

fn text(S, x ∈ S) (String) {
    case S {
        Int    -> decimal(x)
        String -> x
        Bool   -> if x { "true" } else { "false" }
        A × B  -> { (a, b) = x; "(" ++ text(A, a) ++ ", " ++ text(B, b) ++ ")" }
    }
}

export fn main() {
    io.print_line(text((1815, "Ada")))
    io.print_line(text(((1, 2), (true, "x"))))
}
```

<!-- run go docs/book/code/sets/pair.oro -->
```
(1815, Ada)
((1, 2), (true, x))
```

**Why this is allowed.** [§15.1](table-work.md#functions-over-tables) said that `last` for `Int` and `last` for `String` are two
functions. The same holds here. `text` for `Int × String` is one function. In its body, `text(A,
a)` is `text` for `Int`, and `text(B, b)` is `text` for `String`: two other functions. Nothing has
called itself. `down(n - 1)` is different: it is `down` again, the same function, called a number
of times that only the run knows.

And it ends. `A` and `B` are parts of `S`, and a part of a set is smaller than the set. A set is
written in a finite number of symbols, so going from a set to its parts stops, and it stops while
compiling. The second call above makes six functions: for `(Int × Int) × (Bool × String)`, for its
two halves, and for the three simple sets under them. Then there is nothing left to make.

What is left of all this in the program? Give the compiler a pair it cannot work out beforehand,
and read the Go:

<!-- file docs/book/code/sets/pair-go.oro -->
```oro
fn text(S, x ∈ S) (String) {
    case S {
        Int    -> decimal(x)
        String -> x
        A × B  -> { (a, b) = x; "(" ++ text(A, a) ++ ", " ++ text(B, b) ++ ")" }
    }
}

export fn pair(n ∈ 0..9, s ∈ String) (String) { text((n, s)) }
```

<!-- gen go docs/book/code/sets/pair-go.oro -->
```go
func SetsPair(v0 int, v1 string) string {
	return (((("(" + (strconv.Itoa(v0))) + ", ") + v1) + ")")
}
```

One line, and it is the line a programmer would have written for this pair by hand. There is no
`case`, no call and no pair. The three functions were made, put inside one another, and what is
left is what they do.

**Only at a part.** The call must be at a set that the arm named. Calling `text` at the whole of
`S` again would never end, and is refused:

<!-- file docs/book/code/sets/no-whole.oro -->
```oro
use io

fn text(S, x ∈ S) (String) {
    case S {
        Int    -> decimal(x)
        String -> x
        A × B  -> { (a, b) = x; "(" ++ text(A, a) ++ ", " ++ text(S, x) ++ ")" }
    }
}

export fn main() { io.print_line(text((1815, "Ada"))) }
```

<!-- gen go docs/book/code/sets/no-whole.oro -->
```
oro: main, line 11: text(Int × String) calls itself at the whole of the set it is given, which would never end: a definition by the cases of its set calls itself at the sets its arm names, each a part of that one (ADR 0317)
```

A part that has no arm is found the same way as a whole that has none. With the `Bool` arm taken
out:

<!-- gen go docs/book/code/sets/no-part.oro -->
```
oro: text, line 7: text: its `case` on a set has no arm for Bool
```

That was `text((1815, ("Ada", true)))`. The pair has an arm, the pair inside it has an arm, and the
`true` at the bottom has none.

## 61.5 A table

A table's arm names the set of its elements:

```oro
Array(T) -> …
```

Its text is the texts of its elements with commas between them. Putting commas between is a small
loop over a table of texts, and it is worth a function of its own, because every arm from here on
needs it:

<!-- file docs/book/code/sets/table.oro -->
```oro
use io

fn joined(t ∈ Array(String)) (String) {
    loop i = 0, s = "" {
        i >= len(t) -> s
        i == 0      -> again(1, t[0])
        else        -> again(i + 1, s ++ ", " ++ t[i])
    }
}

fn text(S, x ∈ S) (String) {
    case S {
        Int      -> decimal(x)
        String   -> x
        Bool     -> if x { "true" } else { "false" }
        A × B    -> { (a, b) = x; "(" ++ text(A, a) ++ ", " ++ text(B, b) ++ ")" }
        Array(T) -> "array { " ++ joined(array { text(T, x[i]) : i ∈ 0..len(x) - 1 }) ++ " }"
    }
}

export fn main() {
    io.print_line(text(array { 3, 1, 4 }))
    io.print_line(text(array { (1, "one"), (2, "two") }))
    io.print_line(text(array { array { 1, 2 }, array { 3 } }))
}
```

<!-- run go docs/book/code/sets/table.oro -->
```
array { 3, 1, 4 }
array { (1, one), (2, two) }
array { array { 1, 2 }, array { 3 } }
```

`array { text(T, x[i]) : i ∈ 0..len(x) - 1 }` is a table by a rule ([§14.4](tables.md#a-table-by-a-rule)): the text of each
element, in order. `text(T, …)` is one function, made once, and the rule calls it for every
element. How many elements there are is the run's to know. What each of them is, the compiler
knows.

The arms work together without being told to. A table of pairs uses the pair's arm for its
elements, and a table of tables uses its own.

## 61.6 A record

A pair has two parts and a table has one kind of part. A record has as many as it has fields, each
with a name and a set of its own. One arm takes them all:

```oro
record { l ∈ T } -> …
```

Read it as *"a record, of fields `l` in sets `T`"*. Inside the arm, `l` and `T` stand for each
field in turn. Before using it for texts, here is the smallest thing it can do, which is to answer
the names:

<!-- file docs/book/code/sets/names.oro -->
```oro
use io

fn names(S, x ∈ S) (Array(String)) {
    case S {
        record { l ∈ T } -> array { l : l }
        else             -> array { "no record" }
    }
}

export fn main() {
    t = names(record { name : "Ada", born : 1815, died : 1852 })
    loop i = 0 { i >= len(t) -> (); else -> { io.print_line(t[i]); again(i + 1) } }
}
```

<!-- run go docs/book/code/sets/names.oro -->
```
born
died
name
```

`array { e : l }` is a table with one entry for each field, and in `e` the name `l` is that
field's name, as a text. Three fields, three entries.

**They come in the order of their names**, `born` before `died` before `name`, and not in the
order the program wrote them. A record is a function on its labels ([chapter 13](records.md)), and `record {
name : "Ada", born : 1815 }` is the same value as `record { born : 1815, name : "Ada" }`. Two
writings of one value must give one answer, so the order cannot be the writing's. The alphabet's
is the one order every record has.

In the arm, `l` has a second use. `x.l` is the value of that field, and `T` is its set. That is
all a text needs:

<!-- part docs/book/code/sets/record.oro -->
```oro
        record { l ∈ T } -> "record { " ++ joined(array { l ++ " : " ++ text(T, x.l) : l }) ++ " }"
```

<!-- part docs/book/code/sets/record.oro -->
```oro
export fn main() {
    ada = record { name : "Ada", born : 1815, loves : array { "engines", "numbers" } }
    io.print_line(text(ada))
    io.print_line(text(record { lat : 51, lon : 0 }))
    io.print_line(text(array { ada, ada with { name : "Grace", born : 1906 } }))
}
```

<!-- run go docs/book/code/sets/record.oro -->
```
record { born : 1815, loves : array { engines, numbers }, name : Ada }
record { lat : 51, lon : 0 }
array { record { born : 1815, loves : array { engines, numbers }, name : Ada }, record { born : 1906, loves : array { engines, numbers }, name : Grace } }
```

The rest of the file is [§61.5](#a-table)'s. One line was added, and it prints the two records of [§61.1](#the-same-line-again), a
record with a table in it, and a table of records. Nobody told `text` about `lat`, or about
`loves`. Add a field to a record tomorrow and the text has it.

## 61.7 A variant

The last way of making a set is by cases, `'circle(Int) ∪ 'square(Int) ∪ 'dot` ([§11.3](data.md#one-of-several)). Its arm is
written with one constructor that stands for each of them:

```oro
'c(T) -> case x { 'c -> …; 'c(y) -> … }
```

Inside, a `case` on the *value* has two arms where a real one would have an arm for each
constructor. `'c ->` is for every constructor that carries nothing, `'c(y) ->` for every one that
carries a value `y` of a set `T`, and `c` is the constructor's name, as a text.

<!-- file docs/book/code/sets/shape.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'dot

fn text(S, x ∈ S) (String) {
    case S {
        Int   -> decimal(x)
        'c(T) -> case x { 'c -> c; 'c(y) -> c ++ " of " ++ text(T, y) }
    }
}

export fn main() {
    io.print_line(text('circle(4)))
    io.print_line(text(Shape, 'square(2)))
    io.print_line(text('dot))
}
```

<!-- run go docs/book/code/sets/shape.oro -->
```
circle of 4
square of 2
dot
```

This `case` on the value does run. Which shape `x` is, only the run knows, so the program tests
its tag, as any `case` on a variant does. What was done while compiling is the writing of that
`case`: three arms, one for each constructor of `Shape`, from the two that the function gave.

`Option(T)` ([§12.1](option.md#something-or-nothing)) is a variant, and may have an arm that names it, for a function that wants to
say something else of it:

<!-- file docs/book/code/sets/option.oro -->
```oro
use io

fn text(S, x ∈ S) (String) {
    case S {
        Int       -> decimal(x)
        Option(T) -> case x { 'none -> "nothing"; 'some(y) -> "just " ++ text(T, y) }
    }
}

fn half(n ∈ Int) (Option(Int)) { if n % 2 == 0 { 'some(n / 2) } else { 'none } }

export fn main() {
    io.print_line(text(Option(Int), half(10)))
    io.print_line(text(Option(Int), half(7)))
}
```

<!-- run go docs/book/code/sets/option.oro -->
```
just 5
nothing
```

These calls write the set. A variant's value does not always say which set it is of: `'none` is in
`Option(Int)` and in `Option(String)`. Where the set is left out and nothing says it, the call is
refused, and the refusal says to write it.

## 61.8 The whole of it

Put the arms in one module, and it is done. This is all of it:

<!-- file docs/book/code/sets/show.oro -->
```oro
// show: any value as a text, spelled as a program spells it

fn joined(t ∈ Array(String)) (String) {
    loop i = 0, s = "" {
        i >= len(t) -> s
        i == 0      -> again(1, t[0])
        else        -> again(i + 1, s ++ ", " ++ t[i])
    }
}

pub fn text(S, x ∈ S) (String) {
    case S {
        Int      -> decimal(x)
        String   -> "\"" ++ x ++ "\""
        Bool     -> if x { "true" } else { "false" }
        A × B    -> { (a, b) = x; "(" ++ text(A, a) ++ ", " ++ text(B, b) ++ ")" }
        Array(T) -> "array { " ++ joined(array { text(T, x[i]) : i ∈ 0..len(x) - 1 }) ++ " }"
        record { l ∈ T } -> "record { " ++ joined(array { l ++ " : " ++ text(T, x.l) : l }) ++ " }"
        'c(T)    -> case x { 'c -> "'" ++ c; 'c(y) -> "'" ++ c ++ "(" ++ text(T, y) ++ ")" }
    }
}
```

Two arms changed. A text is now written between quotes, and a variant with its mark, `'circle(4)`.
With those, what `show.text` answers is what a program would write for the value.

<!-- file docs/book/code/sets/shown.oro -->
```oro
use io
use show

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'dot

export fn main() {
    ada = record { name : "Ada", born : 1815, loves : array { "engines", "numbers" } }
    io.print_line(show.text(ada))
    io.print_line(show.text(array { (1, 'circle(4)), (2, 'dot) }))
    io.print_line(show.text((true, "yes")))
}
```

<!-- run go docs/book/code/sets/shown.oro -->
```
record { born : 1815, loves : array { "engines", "numbers" }, name : "Ada" }
array { (1, 'circle(4)), (2, 'dot) }
(true, "yes")
```

<!-- run windows docs/book/code/sets/shown.oro -->
```
record { born : 1815, loves : array { "engines", "numbers" }, name : "Ada" }
array { (1, 'circle(4)), (2, 'dot) }
(true, "yes")
```

**Put in a program, the text is the value.** Copy the first line of that output into a source file
and compare:

<!-- file docs/book/code/sets/same.oro -->
```oro
use io

export fn main() {
    ada = record { name : "Ada", born : 1815, loves : array { "engines", "numbers" } }
    back = record { born : 1815, loves : array { "engines", "numbers" }, name : "Ada" }
    io.print_line(if ada == back { "the same value" } else { "another value" })
}
```

<!-- run go docs/book/code/sets/same.oro -->
```
the same value
```

That is what Lisp had in 1960, here for records, tables and variants, in twenty lines that are a
program's own. Nothing in the compiler knows the word `show`.

This `show` is short of the real thing in one place. A text that holds a quote or the end of a
line is written wrongly between its quotes, and would not read back. Mending it is a loop over
the text's bytes ([§15.2](table-work.md#bytes-are-a-table)), and nothing in it is about sets.

## What to remember

- **A set is made in a few ways**, and `case S { … }` has an arm for each: a set itself (`Int`,
  `0..255`, `F64`), `D(k, T)`, `A × B`, `Array(T)`, `record { l ∈ T }`, `'c(T)`, `Option(T)`, and `else`.
- **`S` is a set the function was given**, and the arm is chosen while compiling. The first that
  fits is taken. A set that fits none is refused, at the call.
- **In an arm the parts have names**: `A` and `B`, `T`. In a record's arm `l` is each field's
  name and `x.l` its value, and `array { e : l }` and `record { l : e }` have an entry or a field
  for each. They go in the order of the names.
- **The function may call itself at a part's set, and nowhere else.** Each such call is another
  function, and a part is smaller than the whole, so it ends while compiling.
- **In a variant's arm a `case` on a text makes a value by its name**: `'c -> 'c`, `'c(U) ->
  'c(e)` with `e` in `U`, and an `else` for a text that names no constructor.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#a-function-for-every-set). What other languages do about it is in [Coming from another language](languages.md#a-function-for-every-set).

Next: [chapter 62](every-set-more.md), Other functions for every set.

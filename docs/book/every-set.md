# 21. A function for every set

Look back at how the programs of this book have written their values out. A person, in [chapter 15](state.md):

```oro
io.print_line(r[i].name ++ " " ++ decimal(r[i].born))
```

A line of this kind was written by hand for every record that was printed, in every chapter. A
record of ten fields takes ten pieces, a table of them takes a loop around that, and the next
record, which differs by one field, takes all of it again.

[§14.6](tables.md#functions-over-tables) gave a function a set, `fn last(S, t ∈ Array(S))`, and `last` then worked on a table of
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
docs/book/every-set.md` re-runs every block. Checked 2026-12-29.

---

## 21.1 The same line, again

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

## 21.2 Three tries

The function we want takes any value and answers its text. [§14.6](tables.md#functions-over-tables) says how its header goes: the set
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

[§15.6](state.md#lending-a-buffer) had a way to ask about the set. `S ⊆ Int` is true or false while compiling, so each of the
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

## 21.3 An arm for each kind of set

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
and never by the value. The fourth call leaves the set out. [§14.6](tables.md#functions-over-tables) said what it is then: the whole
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

That is a better answer than the `else` of [§21.2](#three-tries) gave. A function that has no text for a pair now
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

[Chapter 9](numbers.md)'s sets have arms of their own. `D(k, T)` takes a set of numbers with k places, and in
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

## 21.4 A pair, and a function that calls itself

`Int × String` is the set of pairs of an integer and a text ([§11.11](data.md#why-they-are-called-products-and-sums)). There are as many sets of
pairs as there are pairs of sets, so no list of arms can name them all. An arm can say what they
have in common:

```oro
A × B -> …
```

This arm takes any set of pairs, and inside it `A` and `B` are the two sets the pair is made of.
For `Int × String`, `A` is `Int` and `B` is `String`.

Now the text of a pair `(a, b)` is easy to say: a bracket, the text of `a`, a comma, the text of
`b`, a bracket. "The text of `a`" is the function we are writing. So `text` has to call `text`.

The language has refused that since [chapter 13](loop.md):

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

**Why this is allowed.** [§14.6](tables.md#functions-over-tables) said that `last` for `Int` and `last` for `String` are two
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

## 21.5 A table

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

## 21.6 A record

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
order the program wrote them. A record is a function on its labels ([chapter 12](records.md)), and `record {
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

The rest of the file is [§21.5](#a-table)'s. One line was added, and it prints the two records of [§21.1](#the-same-line-again), a
record with a table in it, and a table of records. Nobody told `text` about `lat`, or about
`loves`. Add a field to a record tomorrow and the text has it.

## 21.7 A variant

The last way of making a set is by cases, `'circle(Int) ∪ 'square(Int) ∪ 'dot` ([§11.4](data.md#one-of-several)). Its arm is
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

`Option(T)` ([§11.7](data.md#something-or-nothing)) is a variant, and may have an arm that names it, for a function that wants to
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

## 21.8 The whole of it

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
the text's bytes ([§14.9](tables.md#bytes-are-a-table)), and nothing in it is about sets.

## 21.9 Other functions for every set

`text` is one such function. The form is not about texts.

**The sum of every number in a value**, whatever the value is:

<!-- file docs/book/code/sets/total.oro -->
```oro
use io

fn total(S, x ∈ S) (Int) {
    case S {
        Int      -> x
        A × B    -> { (a, b) = x; total(A, a) + total(B, b) }
        Array(T) -> loop i = 0, s = 0 { i >= len(x) -> s; else -> again(i + 1, s + total(T, x[i])) }
        record { l ∈ T } -> {
            parts = array { total(T, x.l) : l }
            loop i = 0, s = 0 { i >= len(parts) -> s; else -> again(i + 1, s + parts[i]) }
        }
        else     -> 0
    }
}

export fn main() {
    io.print_int(total(7))
    io.print_int(total((3, (4, "five"))))
    io.print_int(total(record { item : "tea", price : 12, tips : array { 1, 1, 2 } }))
}
```

<!-- run go docs/book/code/sets/total.oro -->
```
7
7
16
```

Here `else` earns its place: a text, a truth value and a shape have no numbers in them, and count
for nothing.

**A function may answer a value of its set**, and so make a new value of the same shape as the
one it was given. In an arm, `record { l : e }` is a record with every field of `S`, each given by
`e`.

In 2003 Ralf Lämmel and Simon Peyton Jones opened a paper with a small task: a company is a
record of departments, each with a manager and its staff, each of them with a name and a salary.
Raise every salary by ten percent. The work is one multiplication. Written by hand it is a
function for the company, one for a department, one for a manager and one for an employee, each
doing nothing but taking its value apart and putting it together again around the next function.
They called that code *boilerplate*, and the paper *Scrap your boilerplate*. Here is their
company, smaller:

<!-- file docs/book/code/sets/raise.oro -->
```oro
use io
use show

fn raised(S, x ∈ S, k ∈ 0..100) (S) {
    case S {
        Int      -> x + x * k / 100
        Array(T) -> alloc(array { raised(T, x[i], k) : i ∈ 0..len(x) - 1 })
        record { l ∈ T } -> record { l : raised(T, x.l, k) }
        else     -> x
    }
}

export fn main() {
    company = record {
        name  : "Paradise",
        head  : record { name : "Ralf", pay : 8000 },
        staff : array { record { name : "Joost", pay : 1000 }, record { name : "Marlow", pay : 2000 } }
    }
    io.print_line(show.text(raised(company, 10)))
}
```

<!-- run go docs/book/code/sets/raise.oro -->
```
record { head : record { name : "Ralf", pay : 8800 }, name : "Paradise", staff : array { record { name : "Joost", pay : 1100 }, record { name : "Marlow", pay : 2200 } } }
```

The multiplication is in the first arm. The other three arms take a value apart and put it
together, once, for every company there will ever be.

One thing to know before using it on a real company: `raised` raises *every* integer it finds.
Give an employee a year of birth and that goes up by a tenth as well. An arm is chosen by what is
in a set, and a salary and a year are both integers. [§21.11](#what-it-costs-and-what-a-set-cannot-say) comes back to this.

**JSON**, the format most data on the internet travels in ([chapter 22](notations.md) has its story), is `show`
with other punctuation:

<!-- file docs/book/code/sets/json.oro -->
```oro
use io

fn joined(t ∈ Array(String)) (String) {
    loop i = 0, s = "" {
        i >= len(t) -> s
        i == 0      -> again(1, t[0])
        else        -> again(i + 1, s ++ "," ++ t[i])
    }
}

fn json(S, x ∈ S) (String) {
    case S {
        Int      -> decimal(x)
        Bool     -> if x { "true" } else { "false" }
        String   -> "\"" ++ x ++ "\""
        Array(T) -> "[" ++ joined(array { json(T, x[i]) : i ∈ 0..len(x) - 1 }) ++ "]"
        record { l ∈ T } -> "{" ++ joined(array { "\"" ++ l ++ "\":" ++ json(T, x.l) : l }) ++ "}"
    }
}

export fn main() {
    beagle = record { name : "Beagle", at : record { lat : -33, lon : -71 }, crew : array { "FitzRoy", "Darwin" }, sails : true }
    io.print_line(json(beagle))
    io.print_line(json(array { 1831, 1836 }))
}
```

<!-- run go docs/book/code/sets/json.oro -->
```
{"at":{"lat":-33,"lon":-71},"crew":["FitzRoy","Darwin"],"name":"Beagle","sails":true}
[1831,1836]
```

The program says nothing of JSON about the ship. It says what a ship is, and the five arms do the
rest. A pair has no arm here, because JSON has no pairs, and a program that asks for the JSON of
one is told so while compiling.

**Which of two comes first.** So far a function took one value of its set apart. It may take
two, side by side. To sort anything, or to keep equal things together, a program needs to say
which of two values comes first, and for a set made of parts the usual answer is the
dictionary's: by the first part, and by the next where the first are the same. Start with what
has no answer:

<!-- file docs/book/code/sets/no-compared.oro -->
```oro
use io
use order

// the first of t that is not 0
fn first(t ∈ Array(Int)) (Int) { loop i = 0 { i >= len(t) -> 0; t[i] != 0 -> t[i]; else -> again(i + 1) } }

// below 0 where u comes first, 0 where they are the same, above 0 where v does
fn compared(S, u ∈ S, v ∈ S) (Int) {
    case S {
        Int      -> if u < v { -1 } else if u > v { 1 } else { 0 }
        String   -> order.compare_strings(u, v)
        Bool     -> if u == v { 0 } else if u { 1 } else { -1 }
        A × B    -> { (a, b) = u; (c, d) = v; first(array { compared(A, a, c), compared(B, b, d) }) }
        record { l ∈ T } -> first(array { compared(T, u.l, v.l) : l })
    }
}

set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'dot

export fn main() {
    io.print_int(compared(Shape, 'circle(4), 'dot))
}
```

<!-- gen go docs/book/code/sets/no-compared.oro -->
```
oro: main, line 21: compared: its `case` on a set has no arm for Shape
```

Is a circle before a dot? Nothing says so. The marks of a variant are names, and the set does
not put them in a row, so an arm that chose an order would be inventing one. The function has
no arm for a variant, and a program that asks is told while compiling.

For the rest there is an answer:

<!-- part docs/book/code/sets/compared.oro -->
```oro
export fn main() {
    io.print_int(compared(3, 7))
    io.print_int(compared((1969, "July"), (1969, "April")))
    io.print_int(compared(record { name : "Grace", born : 1906 }, record { name : "Alan", born : 1912 }))
    io.print_int(compared(record { name : "Grace", year : 1906 }, record { name : "Alan", year : 1912 }))
}
```

<!-- run go docs/book/code/sets/compared.oro -->
```
-1
1
-1
1
```

- 3 is before 7.
- The two pairs have the same year, so the months decide, as texts: "April" is before "July"
  ([chapter 10](text.md)'s `compare_strings`).
- The last two lines differ in one word and give opposite answers. A record's fields go in the
  order of their names ([§21.6](#a-record)), and that is the only order they have. `born` is before `name`,
  so the first two people are compared by the year, and Grace Hopper, born in 1906, comes first.
  `name` is before `year`, so the same two people are then compared by name, and Alan comes
  first.

So this order is for when any order will do, as long as it is always the same one: to put
equal things next to each other, or to write a table the same way each time. Where a particular
order is meant, by the year and then the name, say it in a function of your own.

**A value from its name.** Everything so far took a value apart, or made one out of another of
the same shape. A program also has to make a value out of what somebody typed. In 1976 Will
Crowther's *Adventure* let a player walk through a cave by typing a word or two, `north`,
`take lamp`, and one magic word, `xyzzy`. The program's first work on each line was to find out
which of its words this one was.

Here the moves of such a game are a variant, and the first try reads the word as if it were one:

<!-- file docs/book/code/sets/no-named.oro -->
```oro
use io

set Move = 'north ∪ 'south ∪ 'east ∪ 'west

fn named(w ∈ String) (Option(Move)) {
    case w { 'north -> 'some('north); 'south -> 'some('south); else -> 'none }
}

export fn main() {
    case named("north") { 'some(m) -> io.print_line("known"); 'none -> io.print_line("unknown") }
}
```

<!-- gen go docs/book/code/sets/no-named.oro -->
```
oro: named, line 6: a `case` reads a variant's tag and its payload, and "north" is a text, which is no variant: a text names a constructor of S in an arm `'c(T)` of a `case S`, with an `else` for one that names none, `case w { 'c -> 'c; 'c(U) -> 'c(e); else -> f }` (ADR 0317)
```

A text is no variant, and `'north` in an arm is a tag to find in a value, which a text has not.
The refusal says where a text may name a constructor: in the variant's arm of a `case S`. There
a `case` on a *text* is the other side of [§21.7](#a-variant)'s `case` on a value:

```oro
'c(T) -> case w { 'c -> …; 'c(U) -> …; else -> … }
```

- `'c ->` is for every constructor that holds nothing, where `w` is its name. In it `'c` is
  that constructor, a value.
- `'c(U) ->` is for every constructor that holds something, where `w` is its name. `U` is the
  set of what it holds, and `'c(e)` is the value that holds `e`.
- `else ->` is for a text that names none of them. It must be there: no set of constructors has
  every text for a name.

<!-- file docs/book/code/sets/named.oro -->
```oro
use io

set Move = 'north ∪ 'south ∪ 'east ∪ 'west ∪ 'wait(0..9)

// the value of S that the word names, n what it holds where it holds a number
fn named(S, w ∈ String, n ∈ Int) (Option(S)) {
    case S {
        'c(T) -> case w { 'c -> 'some('c); 'c(U) -> if n ∈ U { 'some('c(n)) } else { 'none }; else -> 'none }
    }
}

fn said(m ∈ Option(Move)) (String) {
    case m {
        'none    -> "I do not know that word"
        'some(v) -> case v { 'north -> "you go north"; 'south -> "you go south"; 'east -> "you go east"; 'west -> "you go west"; 'wait(k) -> "you wait " ++ decimal(k) ++ " turns" }
    }
}

export fn main() {
    io.print_line(said(named(Move, "north", 0)))
    io.print_line(said(named(Move, "wait", 3)))
    io.print_line(said(named(Move, "wait", 30)))
    io.print_line(said(named(Move, "xyzzy", 0)))
}
```

<!-- run go docs/book/code/sets/named.oro -->
```
you go north
you wait 3 turns
I do not know that word
I do not know that word
```

`named` has two arms and an `else`, and `Move` has five constructors. For `Move` the `case` on
`w` becomes five comparisons of texts, one after another, and what is left over is the `else`.
Give the same function the suits of a deck of cards and it reads those.

The third line is `wait 30`. A `'wait` holds one of `0..9`, so the test `n ∈ U` ([§17.6](failures.md#giving-up-on-purpose-expect)) fails
and the answer is `'none`. The test is owed. With the arm written `'c(U) -> 'some('c(n))`:

<!-- gen go docs/book/code/sets/no-wait.oro -->
```
oro: named(Move), line 6: the body does not establish that its result is in Option(Move)
  false at: n = -1
```

`'wait(-1)` is no move, and the function for `Move` would have made one.

## 21.10 A claim is owed by each of them

A function for every set has one header, and the header may make a claim ([chapter 18](claims.md)). Who proves
it? `count` answers how many simple values a value holds, and claims there is at least one:

<!-- file docs/book/code/sets/no-count.oro -->
```oro
use io

fn count(S, x ∈ S) (r ∈ Nat) ensure r >= 1 {
    case S {
        Int      -> 1
        String   -> 1
        A × B    -> { (a, b) = x; count(A, a) + count(B, b) }
        Array(T) -> loop i = 0, s = 0 { i >= len(x) -> s; else -> again(i + 1, s + count(T, x[i])) }
    }
}

export fn main() {
    io.print_int(count((3, (4, "five"))))
    io.print_int(count(array { 3, 1, 4 }))
}
```

<!-- gen go docs/book/code/sets/no-count.oro -->
```
oro: count(Array(Int)), line 8: the body does not establish its `ensure`, r >= 1
```

Read the name at the front: `count(Array(Int))`. Each function that is made owes the claim, of
its own arm. `count(Int)` answers 1, and 1 is at least 1. `count` of a pair adds two numbers that
are each at least 1, and it knows they are, because the claim it relies on is the one `count(A)`
and `count(B)` have proven. `count` of a table adds one for each element, and a table may have
none. The claim is false, of exactly one way of making a set, and that is the function refused.

A claim that is true of every way goes through:

<!-- part docs/book/code/sets/count.oro -->
```oro
fn count(S, x ∈ S) (r ∈ Nat) {
```

<!-- run go docs/book/code/sets/count.oro -->
```
3
3
```

`r ∈ Nat` is a claim too, and all four kinds of function proved it.

A function nobody calls at tables is never made at tables, and is not asked. The claim is proven
for the sets a program uses, each time one is used, and not once for all sets.

## 21.11 What it costs, and what a set cannot say

**No time when the program runs, to choose.** The choice of arm is made while compiling, and what
is left is the arm. [§21.4](#a-pair-and-a-function-that-calls-itself) showed a pair's text come out as the one line a programmer would write.

**The loops you wrote are still loops.** For a record, the arm makes a table of the fields' texts
and `joined` goes over it. Written by hand, the same text is one line:

<!-- file docs/book/code/sets/hand-go.oro -->
```oro
export fn line(name ∈ String, born ∈ 1000..3000) (String) {
    "record { born : " ++ decimal(born) ++ ", name : \"" ++ name ++ "\" }"
}
```

<!-- gen go docs/book/code/sets/hand-go.oro -->
```go
func SetsLine(v0 string, v1 int) string {
	return (((("record { born : " + (strconv.Itoa(v1))) + ", name : \"") + v0) + "\" }")
}
```

<!-- file docs/book/code/sets/shown-go.oro -->
```oro
use show

export fn line(name ∈ String, born ∈ 1000..3000) (String) {
    show.text(record { name : name, born : born })
}
```

<!-- gen go docs/book/code/sets/shown-go.oro -->
```go
func SetsLine(v0 string, v1 int) string {
	v4 := ("born : " + (strconv.Itoa(v1)))
	v13 := []string{v4, ("name : " + (("\"" + v0) + "\""))}
	var v15 int = 0
	var v16 string = ""
	for {
		if (v15 >= 2) {
			break
		}
		if (v15 == 0) {
			v15, v16 = 1, v4
			continue
		}
		v15, v16 = (v15 + 1), ((v16 + ", ") + v13[v15])
		continue
	}
	return (("record { " + v16) + " }")
}
```

Nothing in the second asks what `v0` and `v1` are: `born` goes through `strconv.Itoa` and `name`
between quotes, each decided before the program existed. But the table of two texts and the loop
that puts a comma between them are there, as written. The answer is the same and the work is a
little more. A function for every set costs what its arms cost.

**A body for each set.** `show.text` at ten sets is ten functions, and one more for every part of
each. That is program size and compile time, paid once for each set and never for each call.

**A set is what is in it.** `Ratio = record { num ∈ Int, den ∈ Int }` and `Point = record { num ∈
Int, den ∈ Int }` are one set with two names, and no arm can tell them apart. So `show` cannot
write a ratio as `3/4` because it "is a `Ratio`", and `raised` cannot leave a year alone because
it "is a `Year`". Where a program wants that, it says so in the value: a variant `'pay(Int)`
differs from `'year(Int)`, and the variant's arm is handed the name.

**A set with a condition has no arm.** [§19.11](proofs.md#a-type-is-a-set) gave a function a set written with a condition,
the even numbers. A function that only moves its elements about takes it. One that goes by the
cases of its set does not:

<!-- file docs/book/code/sets/no-condition.oro -->
```oro
use io

fn kind(S, x ∈ S) (String) { case S { Int -> "a number"; String -> "a text" } }

export fn main() { io.print_line(kind(set { x ∈ Nat : x % 2 == 0 }, 4)) }
```

<!-- gen go docs/book/code/sets/no-condition.oro -->
```
oro: main, line 5: kind is given a set with a condition, which is not built for it: it goes by the cases of its set, says in its body that a value is in it, or is a function of the logic that calls itself and asks of its whole set (ADR 0319)
```

The even numbers are numbers, and `kind(Nat, 4)` is the call to write.

## 21.12 What is not here

- **Three in a row.** `A × B` takes pairs. `(1815, "Ada", 36)` is of `Int × String × Int`, which
  needs an arm of its own, `A × B × C`.
- **A set written with `×` at a call.** `text(Int × String, p)` is refused. A set of pairs is
  given by a name, `set Dated = Int × String`, or left out.
- **Reading back.** `show` writes. The function that reads a text and answers a value of `S`, or
  says that the text is none, is written the same way, by the cases of `S`, and is longer: it has
  to say what happens when the text is wrong. [§21.9](#other-functions-for-every-set)'s `named` is its smallest piece, a variant
  from one word.
- **An entry point is given no set** ([§14.6](tables.md#functions-over-tables)). A function for every set is called from the
  program's own code.

## 21.13 What other languages do

Every language with records has met [§21.1](#the-same-line-again), and there are four answers in use.

**The programmer writes it, each time.** C, as told above, and for many years Java: a method
`toString` on every class, written by hand or by the editor. A
Java object that has none prints as its class's name and a number, such as `Person@1b6d3586`,
which has disappointed every Java programmer once.

**The compiler writes it, for a few functions it knows.** Haskell has had `deriving` since its
first report in 1990: after a type's declaration, `deriving (Show, Eq)` asks the compiler for a
function that prints its values and one that compares them. It is free and it is right. The list
of functions is the compiler's, and JSON is not on it.

**The value is asked what it is, when the program runs.** Java's reflection, Python, and Go's
`fmt`: `fmt.Printf("%+v", p)` prints `{Name:Ada Born:1815}` for a struct it has never been told
about, by reading a description of the type that the program carries with it. Any function can be
written this way. It costs time at every call, and the mistakes come out when the program runs:
Go's `fmt.Printf("%d", "Ada")` compiles, and prints `%!d(string=Ada)`.

**A function is written by the shape of the type, and made while compiling.** This is the answer
here. It was worked out for Haskell in the 1990s: Patrik Jansson and Johan Jeuring's PolyP in
1997, and Ralf Hinze's paper of 2000, which gave the form used in this chapter: a function is
said for the simple types, for pairs and for alternatives, and from that it is known for every
type. Rust reaches the same place by another road, with `#[derive(…)]`: a program that reads the
declaration of a type and writes the function, which is how its libraries for JSON work.

What differs here is small. The thing in the `case` is a set, so an arm can be `0..255`, and the
function is an ordinary one with an ordinary header, whose claims are proven for each set it is
used at.

---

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
- **A claim is owed by each function that is made**, of its own arm.
- **It costs what the arms cost.** The choosing is free, and there is a body for each set.
- **A set is what is in it.** Two names for one set are one set.

## Not built yet, and the decisions

Not built: a set written with `×` as an argument; a text of a module's own for a set of its own,
which would be given to `show` and not found by it; a set with a condition given to a function
that goes by the cases of its set ([§21.11](#what-it-costs-and-what-a-set-cannot-say)); and one proof of a claim for all sets of a function
that goes by cases, as [§19.11](proofs.md#a-type-is-a-set)'s `last` has for being one that only moves its elements.

Three things this chapter met are in the [findings](README.md): a value whose header says
`Option(Int)` still has to have its set written at the call (398), a `case` on a set the function
was not given is refused in words that are the compiler's own (399), and a `case` on a text that
names every constructor of a set is told that its `else` is dead (413).

Decisions: a definition over sets is a family, and a call makes its member
([0311](../decisions/0311-a-definition-over-sets-is-a-family.md)); a condition may ask what a
given set is a part of
([0314](../decisions/0314-a-condition-may-ask-what-its-set-is-a-part-of.md)); a definition may be
by the cases of its set, and may call itself at a part's
([0317](../decisions/0317-a-definition-may-be-by-the-cases-of-its-set.md)); a set given to a call
may have a condition, and where that is refused
([0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md)); recursion is not in
the language ([0014](../decisions/0014-recursion-is-not-in-the-language.md)). The derivation is
[parts-research](../parts-research.md), and what was measured is in
[setcase](../../gauntlet/results/setcase-2026-12-29.md) and, for a value made by its name,
[jsonvariants](../../gauntlet/results/jsonvariants-2026-12-30.md).

Sources. R. Hinze, "A new approach to generic functional programming", POPL 2000, checked. The
rest is from memory and was not looked up again: P. Jansson and J. Jeuring, "PolyP: a polytypic
programming language extension", POPL 1997; R. Lämmel and S. Peyton Jones, "Scrap your
boilerplate: a practical design pattern for generic programming", TLDI 2003, whose company and
whose names the example borrows; J. McCarthy, "Recursive functions of symbolic expressions and
their computation by machine, part I", 1960; the Haskell report of 1990. What Go prints was run:
`{Name:Ada Born:1815}` and `%!d(string=Ada)`. *Adventure*, its year, its commands of a word or
two and `xyzzy` were looked up for this chapter.

---

Next: [chapter 22](notations.md), Notations. Text written in another language, read while compiling.

# 43. What data becomes

A tuple is several values at once and a variant is one of several cases ([chapter 11](data.md)), and
neither exists when the program runs. This chapter shows what is there in their place, and the
one place where they must have a shape a host can see: the program's edge.

The examples are in [code/data/](code/data/). `go run docs/book/check.go docs/book/becomes.md`
re-runs every block.

## 43.1 A tuple is not a thing

In many languages a pair is an object: memory is set aside for it, the two values are copied
in, and later they are read back out. Here a tuple is a way of *writing* a program. Watch what
the compiler, running the program ahead of time (chapters [28](staging.md) and [32](def.md)), does to it. The target is the tutorial one, where `h`, `x` and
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

Two tuples are equal when their parts are, in order: [chapter 4](choice.md)'s diagonal, part by part.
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

The quotients first, and the remainders only if the quotients agreed: `&&` waits ([chapter 4](choice.md)).

**What a tuple cannot do.** It has no "length", and no operations of its own beyond `==` and asking for
a part by its number, written out: `divmod(17, 5)[1]` is 2. A pattern is the usual way in, since it
names the parts. A position that is computed is refused: the parts may be of different kinds, so
which kind would it be? And a tuple cannot be
the set of a *parameter*; a function that wants two values takes two parameters, which is the
same thing. Tuples of tuples, and tuples stored in tables, come with [chapter 14](tables.md).

## 43.2 What a variant becomes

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

**The tag is known: nothing is left.** `fixed` is [chapter 28](staging.md)'s rule. The compiler runs
`area('square(4))`, the `case` sees a square and takes that arm, and `4 * 4` is 16. No tag, no
test.

**The tag depends on the run: at most two integers.** In `through`, `make` builds a shape
depending on `n`, and nobody knows while compiling which. Then the variant is held the cheapest way
there is: one small integer saying *which case*, numbered in the order the cases were declared, and
one slot for *what it carries*. Where the `case` that takes it apart follows the choice that made
it, as in [§12.1](option.md#something-or-nothing)'s `or_zero` and `five`, even those go: the tag chosen by `if n > 4` is that test,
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
The `'amber` arm had to be written ([§11.4](data.md#every-case-or-the-program-is-refused)), and it is gone from the Go: `signal` never makes an
amber, which the compiler sees when the tag it would test is one of two constants.

Whatever tested `n == 0` already knew which case it was making. That is a law, *a `case` applied
to a choice is a choice between `case`s*, the one [§35.10](choice-staged.md#a-choice-moves-to-where-it-is-needed) applies to a function chosen by an `if`,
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

## 43.3 At the program's edge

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

Two values in a tag are two slots more. [§11.5](data.md#a-case-that-carries-a-value)'s rectangle, made at the edge:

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
itself is nowhere, as [§43.1](#a-tuple-is-not-a-thing) promised of every tuple; its parts are two of the results.

So the question "which one is it?" has to be carried: one small integer. The question "what
is inside?" needs room for the largest possibility. That is all a variant ever costs, here or
inside the program.

If you have written Go, `(int, string, int)` with one meaningful slot at a time will look
familiar. Go's own convention for a function that can fail is to return `(value, error)` and
have the caller look at the error first. That is a variant spelled as a tuple: two slots,
where the rule "exactly one of them means something" lives in the programmer's head. Here the
rule is in the declaration, and the tuple is what the compiler emits to honour it.

On JavaScript the same three functions return `{f0: …, f1: …}`, as [§11.2](data.md#a-tuple-in-a-header)'s tuples did.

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
and its variant is handled as [§43.2](#what-a-variant-becomes) said; `x ∈ Option(Int)` is a claim each call's argument must meet:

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

## 43.4 Where did the record go?

Here is what a host receives for two functions over points:

<!-- file docs/book/code/records/header.oro -->
```oro
set Point = record { x ∈ -1000..1000, y ∈ -1000..1000 }

export fn mirror(p ∈ Point) (Point) { record { x : p.y, y : p.x } }

export fn norm1(p ∈ Point) (0..2000) {
    ax = if p.x < 0 { 0 - p.x } else { p.x }
    ay = if p.y < 0 { 0 - p.y } else { p.y }
    ax + ay
}
```

<!-- gen go docs/book/code/records/header.oro -->
```go
func RecordsMirror(v0 int, v1 int) (int, int) {
    return v1, v0
}
…
```

<!-- gen browser docs/book/code/records/header.oro -->
```js
export function recordsMirror(v0, v1) {
    return {f0: v1, f1: v0};
}

export function recordsNorm1(v0, v1) {
    return (((v0 < 0) ? (0 - v0) : v0) + ((v1 < 0) ? (0 - v1) : v1));
}
```

**The record is gone.** A `Point` parameter became two integer parameters, `v0` for `x` and `v1`
for `y`, and a `Point` result became two results on Go. The labels decided which position each
part takes (alphabetical order, so the same on every host, whatever order the program wrote), and
then the labels were no longer needed.

This is [chapter 11](data.md)'s tuple story again. A tuple did not exist at run time either. A record is a
tuple with names, and the names are for the program, not for the machine. `mirror` builds no
object and reads no field: it returns its two arguments the other way round, which is what
mirroring a point is.

(Where a record *is* stored, in a table of records or in a map, it is laid out as its parts side
by side. Chapters [14](tables.md) and [21](maps.md) show it.)

A record inside a tag goes the same way. Two functions over [§13.8](records.md#records-with-tuples-tuples-with-records)'s shapes, one that knows which
shape it has and one that does not:

<!-- file docs/book/code/records/shapes-edge.oro -->
```oro
set Rect = record { width ∈ 0..1000, height ∈ 0..1000 }
set Shape = 'circle(0..1000) ∪ 'rect(Rect) ∪ 'point

fn area(s ∈ Shape) (0..3000000) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(b) -> b.width * b.height
        'point -> 0
    }
}

export fn taller(w ∈ 0..1000, h ∈ 0..999) (0..3000000) {
    area('rect(record { width : w, height : h } with { height : h + 1 }))
}

export fn make(w ∈ 0..1000, h ∈ 0..1000) (Shape) {
    case { w == 0 && h == 0 -> 'point; w == h -> 'circle(w); else -> 'rect(record { width : w, height : h }) }
}
```

<!-- gen go docs/book/code/records/shapes-edge.oro -->
```go
func RecordsTaller(v0 int, v1 int) int {
    return (v0 * (v1 + 1))
}
```

`taller` builds a record, replaces a part of it, wraps it in a tag and hands it to `area`,
which asks which case it has been given and reads two labels. The host receives one
multiplication. The record, the `with`, the tag and the `case` were all settled while
compiling, because every one of them was known.

<!-- gen go docs/book/code/records/shapes-edge.oro -->
```go
func RecordsMake(v0 int, v1 int) (int, int, int, int) {
    if ((v0 == 0) && (v1 == 0)) {
        return 2, 0, 0, 0
    }
    if (v0 == v1) {
        return 0, v0, 0, 0
    }
    return 1, 0, v1, v0
}
```

`make` cannot know the case until it runs, so it answers as [§43.3](#at-the-program-s-edge) said a variant does at the
edge: the tag, then a slot for the circle's radius, then the record's parts. Look at the last
line: `v1, v0`, the height before the width, though the program wrote the width first. It is
the alphabetical order again.

## 43.5 A rule takes no memory

Here is the sentence from the top of the chapter that sounds too good. Add up the first `n`
squares, by making the table of squares and then walking it:

<!-- file docs/book/code/tables/fused.oro -->
```oro
export fn sum_of_squares(n ∈ 0..1000) (Int) {
    sq = array { i * i : i ∈ 0..n-1 }
    loop i = 0, s = 0 {
        i < len(sq) -> again(i + 1, s + sq[i])
        else -> s
    }
}

export fn two_of_them(n ∈ 0..99) (Int) {
    sq = array { i * i : i ∈ 0..99 }
    sq[n] + sq[3]
}
```

<!-- gen go docs/book/code/tables/fused.oro -->
```go
func TablesSumOfSquares(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 < v0) {
            v5 = (v5 + (v4 * v4))
            continue
        }
        break
    }
    return v5
}

func TablesTwoOfThem(v0 int) int {
    return ((v0 * v0) + 9)
}
```

There is no table in either function. No `make`, no storage, nothing filled in.

It follows from [§14.1](tables.md#many-values-of-one-kind): a table is a function. A table given by a rule is a function given by
a formula, and **looking up position `k` in it is calling that function**: put `k` where the
rule has `i`. So `sq[i]` is `i * i`, by [chapter 28](staging.md)'s substitution. `len(sq)` is `n`, because
the rule says so. `sq[3]` is `3 * 3`, which is 9, computed while compiling. The name `sq` was
an abbreviation ([chapter 32](def.md)), and nothing is left of it.

It composes. Double every value, add one to each, and sum:

<!-- file docs/book/code/tables/chain.oro -->
```oro
export fn run(t ∈ Array(0..1000)) (Int) where len(t) <= 10^6 {
    doubled = array { 2 * t[i] : i ∈ 0..len(t)-1 }
    plus_one = array { doubled[i] + 1 : i ∈ 0..len(doubled)-1 }
    loop i = 0, s = 0 {
        i < len(plus_one) -> again(i + 1, s + plus_one[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/chain.oro -->
```go
func TablesRun(v0 []uint16) int {
    v4 := len(v0)
    var v8 int = 0
    var v9 int = 0
    for ; ; v8 = (v8 + 1) {
        if (v8 < v4) {
            v9 = (v9 + ((2 * int(v0[v8])) + 1))
            continue
        }
        break
    }
    return v9
}
```

Three passes in the source: make `doubled`, make `plus_one`, add up. One loop in the Go, which
reads each input value once and computes `2 * x + 1` on the way to the sum. In a language
where each step builds a real list, this program allocates two lists of a million numbers and
throws them away. That saving has a name, **fusion** (or deforestation), and compilers for
other languages work hard to find it. Here it is not an optimization that may or may not
happen. It is what the words mean.

So when *is* a rule stored? When it has to exist as a block of memory: above all, when a
table is the result of an exported function, as in [§14.4](tables.md#a-table-by-a-rule). The caller is outside the program
and cannot be handed a formula. Inside a program a rule is a formula until something
forces the issue.

A rule is recomputed at each lookup. That is the price: `sq[i]` costs a multiplication each
time, where a stored table costs a memory read. For a cheap rule that is a good trade. For a
rule that is expensive and looked up many times, you want it stored, and you say so:
**`alloc(rule)`** is the same table, written out in memory once.

<!-- file docs/book/code/tables/stored.oro -->
```oro
export fn both_ends(n ∈ 0..1000) (Int) {
    sq = alloc(array { k * k : k ∈ 0..n-1 })
    loop i = 0, acc = 0 {
        i < n -> again(i + 1, acc + sq[i] * sq[n - 1 - i])
        else -> acc
    }
}
```

<!-- gen go docs/book/code/tables/stored.oro -->
```go
func TablesBothEnds(v0 int) int {
    var n1 int = v0
    v1 := make([]uint32, n1)
    for v2 := 0; v2 < n1; v2++ {
        var e1 int
        e1 = (v2 * v2)
        v1[v2] = uint32(e1)
    }
…
            v8 = (v8 + (int(v1[v7]) * int(v1[((v0 - 1) - v7)])))
…
```

Now there is a `make`, a loop that fills it, and two reads per trip where the rule alone would
have multiplied twice. Notice the element: a `uint32`. Nobody wrote a width. The squares of
numbers below 1000 are below a million, which fits in 32 bits, and the compiler chose the
narrowest element the proof allows, a quarter of the memory of a table of Go `int`s.

`alloc` changes no answer, only where the work is done, so try the program without it first.
[Chapter 18](state.md) has the other way to get a table in memory: build it a piece at a time.

### A rule that does something

"The rule runs where the table is read" is safe to say only because a rule like `k * k` *does*
nothing. Run it once, twice or never, and no one can tell. A rule may also do something, print
for one ([chapter 34](effects.md)), and then how often it runs is no longer a private matter:

<!-- file docs/book/code/tables/once.oro -->
```oro
use io

export fn main() {
    squares = array { { io.print_int(k); k * k } : k ∈ 0..3 }
    io.print_line("made")
    io.print_int(squares[2])
    io.print_int(squares[2])
}
```

<!-- run go docs/book/code/tables/once.oro -->
```
0
1
2
3
made
4
4
```

The four numbers are printed once each, in order, at the line where the table is written, and
before `made`. The two reads after it print nothing more. A rule that does something happens
once at each position, where it is written, whether the table is read twice, once or not at all.
That is [chapter 34](effects.md)'s rule for every effect, kept here: work that can be seen stays where the
program put it. Only a rule that does nothing is free to wait until it is read.

## What to remember

- **A variant whose tag is known while compiling leaves nothing.** One whose tag depends on the
  run is a tag number and one slot per kind of payload, in local variables, and the same at an
  export's result. It is never allocated.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tuples-and-variants).

Next: Part 3, Proving, which begins with [chapter 44](claims.md).
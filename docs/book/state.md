# 18. A cell

So far nothing has changed. A name is bound once. A string is never altered. A
table is what it was when it was made. [Chapter 9](loop.md) got repetition without change, by binding
the loop's names afresh each time round.

That discipline bought a great deal: any part of a program can hold any value and be sure of
it. But some programs are naturally told as a sequence of changes. "Start the count at zero;
for each word, add one." "Make a row of a thousand zeros; for each number that arrives, mark
its slot." [Chapter 14](tables.md)'s rule fills a table by saying what each position *is*. It cannot say
"for each input, go and change position such-and-such", and a great many algorithms are
that.

So the question of this chapter is: **how does a program build something a piece at a time,
without giving up the guarantee that a value you hold never changes?**

The answer is three sentences.

> **`var x := e` declares a name that may be written again**, with `x := e`.
>
> **A `var` that holds a table is a buffer: it may be written one position at a time**,
> `b[i] := v`. When its scope ends it becomes an ordinary table and never changes again.
>
> **While a buffer can be written it has exactly one name**, so nobody else can be holding it
> when it changes.

This chapter is the first sentence. The second is [chapter 19](buffers.md)'s and the third
[chapter 20](lending.md)'s. Along the way: why "the same variable, later" is a harder idea than it
looks, and what a compiler really does with your variables.

The examples are in [code/state/](code/state/). `go run docs/book/check.go
docs/book/state.md` re-runs every block.


## 18.1 A name that can be written again

<!-- file docs/book/code/state/cell.oro -->
```oro
use io

export fn main() {
    var x := 1
    io.print_int(x)
    x := x + 10
    io.print_int(x)
    x := x * 2
    io.print_int(x)

    var name := "a"
    name := name ++ "b"
    name := name ++ "c"
    io.print_line(name)

    var on := false
    on := !on
    if on { io.print_line("on") }
}
```

<!-- run go docs/book/code/state/cell.oro -->
```
1
11
22
abc
on
```

**`var x := 1`** declares `x` and gives it its first value. **`x := x + 10`** writes a new
value: the right side is computed with the old `x`, and from that line on `x` is the result.
Such a name is called a **cell** here (most languages just say "variable").

There are now two symbols, and they mean different things:

| | | may the name be given another value later? |
|---|---|---|
| `x = e` | *x is e.* A definition, as in mathematics | no |
| `var x := e`, then `x := e` | *put e in x.* An instruction | yes |

In C, Java and Python one sign, `=`, does both jobs, and "is `x = x + 1` an equation?" is
the first thing that confuses every beginner. (As an equation it is false for every number.)
Here `=` is always an equation and `:=` is always an instruction. Most of a program's names
never change, and now you can see at a glance which few do: they say `var`.

Writing to a name that was not declared a `var` is refused:

<!-- file docs/book/code/state/no-write.oro -->
```oro
export fn f(n ∈ 0..100) (Int) {
    x = 1
    x := n
    x
}
```

<!-- gen go docs/book/code/state/no-write.oro -->
```
oro: f, line 3: `:=` writes a `var`, and the place written here, an integer literal, is none: a name bound with `=` is a value, which never changes (ADR 0047). Declare it with `var x := …` where it is bound, or bind the new value to a new name
```

## 18.2 What a cell really is

Here is the surprise. A cell does not add anything to the language. It is a way of
*writing*, and what it stands for is something you already have.

<!-- file docs/book/code/state/cells.oro -->
```oro
export fn bonus(n ∈ 0..100) (Int) {
    var total := 0
    if n > 50 { total := total + 100 }
    total := total + n
    total
}

export fn snapshot(n ∈ 0..100) (Int) {
    var x := 1
    y = x
    x := n
    y + x
}
```

<!-- gen go docs/book/code/state/cells.oro -->
```go
func StateBonus(v0 int) int {
    var v3 int
    if (v0 > 50) {
        v3 = 100
    } else {
        v3 = 0
    }
    return (v3 + v0)
}

func StateSnapshot(v0 int) int {
    return (1 + v0)
}
```

There is no variable called `total` being updated in `bonus`. There are *three values*: the
total at the start (0), the total after the `if` (100 or 0, depending), and the total at the
end. Each is computed once and never altered. The compiler gave each one its own name.

That is the whole meaning of a cell: **each `:=` starts a new name, and every later use of
the cell means the latest one.** A write under an `if` means "the new value on that path, the
old value on the other", and the two are joined after it, one new name for each cell either
path wrote; what comes next is compiled once, after the join. `x := x + 10` does not change a
value. It retires a name.

`snapshot` shows why it matters. `y = x` took the *value* `x` had at that moment, 1. The
later `x := n` gave `x` a new value and could not reach back and alter `y`: the answer is
`1 + n`. A value you have taken stays the value you took. That is the guarantee of the first
twelve chapters, and cells do not weaken it.

A cell written inside a loop becomes one of the loop's variables. [Chapter 9](loop.md)'s sum, written
with a cell:

<!-- file docs/book/code/state/sum.oro -->
```oro
export fn sum_to(n ∈ 0..1000) (Int) {
    var s := 0
    loop i = 1 {
        i <= n -> { s := s + i; again(i + 1) }
        else -> s
    }
}
```

<!-- gen go docs/book/code/state/sum.oro -->
```go
func StateSumTo(v0 int) int {
    var v4 int = 1
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 <= v0) {
            v5 = (v5 + v4)
            continue
        }
        break
    }
    return v5
}
```

The same Go as [chapter 9](loop.md)'s `loop i = 1, s = 0 { … again(i + 1, s + i) … }`. The two
spellings are one program. Use whichever reads better: a second loop variable when a value
changes on every trip, a cell when it changes on some trips and not others.

<!-- file docs/book/code/state/counters.oro -->
```oro
export fn summary(n ∈ 0..100) (Int) {
    var count := 0
    var total := 0
    loop i = 0 {
        i >= n -> total * 1000 + count
        else -> {
            total := total + i
            if i % 3 == 0 { count := count + 1 }
            again(i + 1)
        }
    }
}
```

<!-- gen browser docs/book/code/state/counters.oro -->
```js
export function stateSummary(v0) {
    let v5 = 0;
    let v6 = 0;
    let v7 = 0;
    for (;; v5 = (v5 + 1)) {
        if ((v5 >= v0)) {
            return ((v7 * 1000) + v6);
        }
        v6 = (((((v5 % 3) + 0)) === 0) ? (v6 + 1) : v6);
        v7 = (v7 + v5);
        continue;
    }
}
```

With loop variables this would need `again(i + 1, …, …)` spelled out in two arms, one that
counts and one that does not. With cells, `count` is written where it changes and nowhere
else, and `again(i + 1)` mentions only the counter. Look at the JavaScript: `count := count +
1` under an `if` became `v6 = cond ? v6 + 1 : v6`, a new value on one path and the old one
on the other, exactly as described.

A cell may also be bound inside an arm, before its `again`. Its scope is that one trip: each trip
starts it afresh from its initializer, and what `again` hands on is read from it before the trip
ends.

<!-- file docs/book/code/state/trip.oro -->
```oro
export fn spent(n ∈ 0..100) (Int) {
    loop i = 0, total = 0 {
        i < n -> {
            var cost := i * 3
            if cost > 20 { cost := 20 } else { () }
            again(i + 1, total + cost)
        }
        else -> total
    }
}
```

<!-- gen go docs/book/code/state/trip.oro -->
```go
note: spent: 3 of 3 integer operations bounded; 1 of 1 loop(s) proven terminating
…
        if (v4 < v0) {
            v10 := (v4 * 3)
            var v13 int
            if (v10 > 20) {
                v13 = 20
            } else {
                v13 = v10
            }
            v5 = (v5 + v13)
            continue
        }
```

`cost` is no loop variable: nothing of it crosses from one trip to the next, so it is a value of the
trip, `v13`, chosen by the `if`, and `total` takes it.

Every optimizing compiler for every language does this rewriting to your variables before
it does anything else. It is called *static single assignment*, and it was invented (in
1988) because code in which each name has one value is so much easier to reason about. Here
it is not an internal trick. It is what the notation means.

### A record in a cell

A cell may hold a record, and then each part can be written on its own:

<!-- file docs/book/code/state/pen.oro -->
```oro
use io

set Point = record { x ∈ -100..100, y ∈ -100..100 }

export fn main() {
    var p := zero(Point)
    p.x := 3
    p.y := p.x * 2
    p.x := p.x - 5
    io.print_int(p.x)
    io.print_int(p.y)
}
```

<!-- run go docs/book/code/state/pen.oro -->
```
-2
6
```

`p.x := 3` is [chapter 13](records.md)'s `with`, done in program order: it means `p := p with { x : 3 }`, and
`p.y := p.x * 2` reads the `x` just written. Nothing is changed that anyone else could see,
because only `p`'s own block can name `p`. Every value here is known, so the compiler computed
the program: `main` prints −2 and 6.

The value comes first and the write after it, in whatever `p` then holds. It matters where the value
is a block that writes `p` too:

<!-- file docs/book/code/state/pen-last.oro -->
```oro
use io

set Point = record { x ∈ -100..100, y ∈ -100..100 }

export fn main() {
    var p := zero(Point)
    p.x := { p.y := 7; 5 }
    io.print_int(p.x)
    io.print_int(p.y)
}
```

<!-- run go docs/book/code/state/pen-last.oro -->
```
5
7
```

`p.x := …` writes `x` and nothing else, so the 7 stays. Read as `p := p with { x : … }`, with `p`
taken before the block ran, it would have put the old `y` back.

Several places can be written in one statement. Every value is worked out first, so two parts swap
with no third name:

<!-- file docs/book/code/state/pen-swap.oro -->
```oro
use io

set Point = record { x ∈ -100..100, y ∈ -100..100 }

export fn main() {
    var p := record { x : 3, y : 8 }
    p.x, p.y := p.y, p.x
    io.print_int(p.x)
    io.print_int(p.y)
}
```

<!-- run go docs/book/code/state/pen-swap.oro -->
```
8
3
```

The places must be different ones. A statement that writes one place twice has no answer, so it is
refused:

<!-- file docs/book/code/state/pen-twice.oro -->
```oro
use io

export fn main() {
    var p := record { x : 3, y : 8 }
    p, p.x := record { x : 1, y : 2 }, 9
    io.print_int(p.x)
}
```

<!-- gen go docs/book/code/state/pen-twice.oro -->
```
oro: docs/book/code/state/pen-twice.oro: line 6: p is written twice in one assignment, whose places are distinct (Dijkstra's concurrent assignment; docs/spec/local.md §2.1): write one, and then the other
```

### A cell and a function

A function written inside the cell's block may read the cell and write it:

<!-- file docs/book/code/state/closure.oro -->
```oro
use io

export fn main() {
    var n := 0
    add = fn(x) { n := n + x }
    get = fn() { n }
    add(1)
    io.print_int(get())
    add(2)
    io.print_int(get())
}
```

<!-- run go docs/book/code/state/closure.oro -->
```
1
3
```

What should "the cell" mean inside a function, which is a value and may be called twice, or
never, or from somewhere else? It means **the cell as it is when the function is called.** That
is what you would guess, and [chapter 28](staging.md) is why it can be so: the compiler runs the program in
order, so when it reaches `add(1)` it knows what `n` holds at that moment, runs `add`'s body
there, and `n` moves on. `get()` after it reads what `add` left. Nothing is stored anywhere for
the two functions to share; each call is simply a few more lines in the order the program is
written. Here is everything that is left of the program above:

<!-- gen go docs/book/code/state/closure.oro -->
```go
func StateMain() {
    fmt.Println("1")
    fmt.Println("3")
    return
}
```

This is the one place where the language gives you what looks like an object with methods, a
counter with `add` and `get`, and it costs nothing because it is not one. The limit is the one
[chapter 28](staging.md) set for every function: the compiler must know, at each call, which function is meant.
Within that limit `add` may travel. *A function that makes a counter*, below, hands two such
functions out of the block that declares their cell.

Until December 2026 a function could not mention a cell at all, and before November 2026 the
program above compiled and printed 0 twice, the writes inside `add` lost. The rule was a patch
over that wrong answer. The present one needs no patch, because a compiler that runs the program
has the cell's value in its hand at every call.

A function that writes a cell may be handed to a definition like any other:

<!-- file docs/book/code/state/twice-cell.oro -->
```oro
use io

fn twice(f, x) { f(f(x)) }

export fn main() {
    var n := 0
    y = twice(fn(x) { n := n + 1; x + 3 }, 1)
    io.print_int(y)
    io.print_int(n)
}
```

<!-- run go docs/book/code/state/twice-cell.oro -->
```
7
2
```

`twice` calls its function twice, so `n` is written twice, each write at the moment of its call.
`twice` knows nothing about cells and needs to know nothing.

A table by a rule, [chapter 14](tables.md)'s `array { e : k ∈ … }`, looks like a function written in braces,
and here it differs from one:

<!-- file docs/book/code/state/table-value.oro -->
```oro
use io

export fn main() {
    var n := 1
    get = fn(k) { n + k }
    t = array { n + k : k ∈ 0..3 }
    n := 50
    io.print_int(get(0))
    io.print_int(t[0])
}
```

<!-- run go docs/book/code/state/table-value.oro -->
```
50
1
```

`get` runs when it is called, after the write. `t` is a **table**, and a table is a value, as a
number is: `t` is what it was where it was named, 1, 2, 3, 4, whether you write the four numbers
out or give their rule. A name bound with `=` never changes.

### A function that makes a counter

The counter above lives in `main`. A program that wants two of them would write the `var` and the
two functions twice. What one wants is a function that makes a counter:

<!-- file docs/book/code/state/counter.oro -->
```oro
use io

// a counter: a cell, and two functions that reach it
fn counter(from ∈ 0..1000) {
    var n := from
    record { bump : fn() { n := n + 1 }, value : fn() { n } }
}

export fn main() {
    a = counter(0)
    b = counter(10)
    a.bump()
    b.bump()
    b.bump()
    io.print_int(a.value())
    io.print_int(b.value())
}
```

<!-- run go docs/book/code/state/counter.oro -->
```
1
12
```

`counter` declares a cell and answers a record of two functions that reach it. Then its block
ends, and the functions go on being called. So what became of `n`?

**A cell lives as long as the block that receives the functions that reach it.** `a = counter(0)`
stands in `main`, so that `n` is `main`'s from there on, exactly as if `main` had written
`var n := 0` itself and the record under it. That is all the rule says: the two programs are one
program, written two ways.

```
{ a = { var n := 0; R }; rest }      is      { var n := 0; a = R; rest }
```

`R` is the record, and `rest` is what `main` does afterwards. The `var` has moved out one block,
and nothing else has changed. It may always move, because `rest` cannot be using the name `n` for
this cell: it never saw it.

Three things follow.

**Each call makes a new one.** `a` and `b` are two calls of `counter`, so two cells. Bumping `b`
twice left `a` at 1.

**Nothing is left of it.** No cell is set aside in memory and no function is stored. The whole
program above:

<!-- gen go docs/book/code/state/counter.oro -->
```go
func StateMain() {
    fmt.Println("1")
    fmt.Println("12")
    return
}
```

**Two names are one counter.**

<!-- part docs/book/code/state/second-name.oro -->
```oro
export fn main() {
    a = counter(0)
    d = a
    d.bump()
    d.bump()
    io.print_int(a.value())
}
```

<!-- run go docs/book/code/state/second-name.oro -->
```
2
```

`=` binds a value that never changes, and here the value is the two functions. `d` is a second name
for them, and both names reach the one cell. (A second name for a *buffer* is another matter,
[§20.1](lending.md#one-name-that-writes): that one is the contents at the moment it was named.)

In a loop, the cells are the loop's variables, as any cell written in a loop is:

<!-- part docs/book/code/state/counter-tally.oro -->
```oro
// how many of t are even, and how many odd
export fn tally(t ∈ Array(0..99)) (Int, Int) where len(t) <= 900 {
    even = counter(0)
    odd = counter(0)
    loop i = 0 {
        i >= len(t) -> (even.value(), odd.value())
        t[i] mod 2 == 0 -> { even.bump(); again(i + 1) }
        else -> { odd.bump(); again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/state/counter-tally.oro -->
```go
func StateTally(v0 []byte) (int, int) {
    var v9 int = 0
    var v10 int = 0
    var v11 int = 0
    for ; ; v9 = (v9 + 1) {
        if (v9 >= len(v0)) {
            break
        }
        if ((int(v0[v9]) & 1) == 0) {
            v10 = (v10 + 1)
            continue
        }
        v11 = (v11 + 1)
        continue
    }
    return v10, v11
}
```

Two counters, two integers, and no trace of a record or of `bump`.

**What it may not do** is what no function may do ([§30.1](function-values.md#functions-as-arguments-and-as-results)): be something the *run* decides. The
compiler opens each call of `a.bump()` where it stands, so it has to know which counter `a` is.
Choose one by a value the program is given:

<!-- part docs/book/code/state/no-chosen-counter.oro -->
```oro
export fn pick(high ∈ Bool) (Int) {
    c = if high { counter(10) } else { counter(0) }
    c.bump()
    c.value()
}
```

<!-- gen go docs/book/code/state/no-chosen-counter.oro -->
```
oro: pick, line 9: which function a choice gives is not known before the program runs, and a function is a value of staging (closures-direction.md): apply it in each arm
```

"Apply it in each arm" is the cure: put `c.bump(); c.value()` inside each arm of the `if`, where
which counter it is, is known. And an entry point may not answer one, for the reason [§30.1](function-values.md#functions-as-arguments-and-as-results) gave: the
host would have to hold it.

<!-- part docs/book/code/state/no-answered-counter.oro -->
```oro
export fn make() { counter(0) }
```

<!-- gen go docs/book/code/state/no-answered-counter.oro -->
```
oro: make: a function is a value of staging, and here the program would hold one (closures-direction.md)
```

Where the compiler *can* tell which one is meant, a counter goes anywhere a value goes. Two in a
table, and the second one bumped:

<!-- part docs/book/code/state/two-counters.oro -->
```oro
export fn main() {
    all = array { counter(0), counter(10) }
    all[1].bump()
    io.print_int(all[0].value())
    io.print_int(all[1].value())
}
```

<!-- run go docs/book/code/state/two-counters.oro -->
```
0
11
```

With `all[k].bump()`, `k` a parameter of an entry point, it is the first refusal again.

**Where the idea comes from.** In 1985 the textbook *Structure and Interpretation of Computer
Programs* taught state with a bank account. Its `make-withdraw` is a procedure that makes
"withdrawal processors", each holding a balance of its own that only it can reach, and the book
makes two of them to show that taking money from one leaves the other alone. That is `counter`,
`a` and `b`. In Scheme the balance stays in memory for as long as anything can still call the
procedure, and a garbage collector finds out when that is. In June 2003, on a mailing list about
small languages, Anton van Straaten told the two halves of the lesson as a story: a master tells
his student that "objects are a poor man's closures", and later, when the student has taken it to
heart, that closures are a poor man's objects. They are one thing seen from two sides: a few
functions around something only they can reach.

What is different here is the lifetime. A cell lives as long as the block that received its
functions, and that is known while compiling. So there is no memory to reclaim and no collector to
ask, and the price is the wall above: a counter cannot be put where only the run knows which one it
is.

## 18.3 A loop with no variable

A loop's body may be any one expression that says `again` where it ends ([chapter 10](loop-trust.md)). So a
loop needs no variable when what changes is somewhere else, in a cell. This one counts down:

<!-- file docs/book/code/loop/countdown.oro -->
```oro
use io

export fn main() {
    var left := 3
    loop {
        if left > 0 { io.print_int(left); left := left - 1; again() } else { io.print_int(0) }
    }
}
```

<!-- run go docs/book/code/loop/countdown.oro -->
```
3
2
1
0
```

`loop { … }` has nothing after the word, and `again()` takes nothing. The `if` is the body:
one side ends in `again()`, the other is the loop's answer.

## What to remember

- **`x = e` says what `x` is. `var x := e` makes a cell, and `x := e` writes it.** Only a
  `var` may be written.
- **A cell is a notation.** Each write starts a new name and later uses mean the latest. A
  value taken from a cell, `y = x`, stays what it was.
- **A cell written in a loop is a loop variable.** Use a cell when a value changes on some
  trips and not others.
- **A function may read and write a cell or a buffer of its block**, and means it as it is when
  the function is called.
- **A function may answer a record of functions over a cell of its own.** Each call is a new cell,
  which lives as long as the block that receives the record. Two names for the record are one
  counter. The run may not choose between two of them.

## Exercises

1. Count how many of 4, 7 and 10 are even, with a cell that starts at 0 and is written three
   times.
2. Write `total`, the sum of a table, with a cell for the sum and a loop whose only variable is
   the position.

### Answers

<!-- file docs/book/code/state/ex-evens.oro -->
```oro
use io

fn bit(c) { if c { 1 } else { 0 } }

export fn main() {
    var evens := 0
    evens := evens + bit(4 % 2 == 0)
    evens := evens + bit(7 % 2 == 0)
    evens := evens + bit(10 % 2 == 0)
    io.print_int(evens)
}
```

<!-- run go docs/book/code/state/ex-evens.oro -->
```
2
```

<!-- file docs/book/code/state/ex-total.oro -->
```oro
use io

fn total(t ∈ Array(0..1000)) (Int) where len(t) <= 1000 {
    var s := 0
    loop i = 0 {
        i < len(t) -> { s := s + t[i]; again(i + 1) }
        else -> s
    }
}

export fn main() {
    io.print_int(total(array { 3, 9, 4 }))
}
```

<!-- run go docs/book/code/state/ex-total.oro -->
```
16
```

This is the loop of the chapter on tables with its second variable written as a cell. The two
compile to the same thing: a cell written in a loop is a loop variable.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#state). What other languages do about it is in [Coming from another language](languages.md#state).

Next: [chapter 19](buffers.md), Buffers: a table written one position at a time.

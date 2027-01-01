# 15. State

For twelve chapters nothing has changed. A name is bound once. A string is never altered. A
table is what it was when it was made. [Chapter 13](loop.md) got repetition without change, by binding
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

Along the way: why "the same variable, later" is a harder idea than it looks, the bug that
has two names for one thing, a way of finding primes that is twenty-two centuries old, and
what a compiler really does with your variables.

The examples are in [code/state/](code/state/). `go run docs/book/check.go
docs/book/state.md` re-runs every block. Checked 2026-12-23.

---

## 15.1 A name that can be written again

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

---

## 15.2 What a cell really is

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

A cell written inside a loop becomes one of the loop's variables. [Chapter 13](loop.md)'s sum, written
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

The same Go as [chapter 13](loop.md)'s `loop i = 1, s = 0 { … again(i + 1, s + i) … }`. The two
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

`p.x := 3` is [chapter 12](records.md)'s `with`, done in program order: it means `p := p with { x : 3 }`, and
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
is what you would guess, and [chapter 2](fn.md) is why it can be so: the compiler runs the program in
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
[chapter 2](fn.md) set for every function: the compiler must know, at each call, which function is meant.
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
[§15.5](#one-name-that-writes): that one is the contents at the moment it was named.)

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

**What it may not do** is what no function may do ([§2.10](fn.md#functions-as-arguments-and-as-results)): be something the *run* decides. The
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
which counter it is, is known. And an entry point may not answer one, for the reason [§2.10](fn.md#functions-as-arguments-and-as-results) gave: the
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

---

## 15.3 Building a table in place

A cell holds a number or a string. When a `var` is given a table, it becomes something
stronger: a **buffer**, which can be written one position at a time.

<!-- file docs/book/code/state/squares.oro -->
```oro
export fn squares(n ∈ 0..1000) (Array(Int)) {
    var b := array { 0 : _ ∈ 0..n-1 }
    loop i = 0 {
        i < n -> { b[i] := i * i; again(i + 1) }
        else -> b
    }
}
```

<!-- gen go docs/book/code/state/squares.oro -->
```go
func StateSquares(v0 int) []int {
    v1 := make([]int, v0)
    var v4 int = 0
    v5 := v1
    for ; ; v4 = (v4 + 1) {
        if (v4 < v0) {
            v5[v4] = (v4 * v4)
            continue
        }
        break
    }
    return v5
}
```

- **`var b := array { 0 : _ ∈ 0..n-1 }`** makes a buffer of `n` zeros. It is [chapter 14](tables.md)'s
  rule, "the value at every position is 0". The `_` is a name you write when you do not need
  the name: the rule does not depend on the position.
- **`b[i] := i * i`** is a **store**: put this value at position `i`.
- **`b`**, as the loop's answer, hands the finished table out.

One block of memory was made (`make`), and each store wrote into it directly (`v5[v4] = (v4 *
v4)`). Nothing was copied.

For squares a rule would have done, and better. A buffer earns its keep when *the data
decides where to write*. Count how often each digit occurs:

<!-- file docs/book/code/state/histogram.oro -->
```oro
use io

fn histogram(t) {
    var h := array { 0 : _ ∈ 0..9 }
    loop i = 0 {
        i >= len(t) -> h
        t[i] < 0 || t[i] > 9 -> again(i + 1)
        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }
    }
}

export fn main() {
    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })
    io.print_int(h[1])
    io.print_int(h[5])
    io.print_int(h[7])
    io.print_int(len(h))
}
```

<!-- run go docs/book/code/state/histogram.oro -->
```
2
3
0
10
```

Two 1s, three 5s, no 7s. `h[t[i]] := h[t[i]] + 1` reads the count for the digit `t[i]` and
stores it back one higher. Which position is written depends on the input, and one position
may be written many times. A rule cannot say that: a rule computes position `k` from `k`.
The two have names. A rule is a **gather**: each output position goes and fetches what it
needs. A buffer does **scatter**: each input goes and writes where it belongs.

The second arm matters. `h` has positions 0 to 9, so `h[t[i]]` needs `t[i]` to be in 0..9,
and the arm before it sends everything else round again untouched. Below it, `t[i]` is
proven a digit.

<!-- run browser docs/book/code/state/histogram.oro -->
```
2
3
0
10
```

<!-- run windows docs/book/code/state/histogram.oro -->
```
2
3
0
10
```

### What a buffer is made of

Both buffers so far were made of `0` and then held numbers. The value a buffer is made of says
what it will hold. So a buffer of labels cannot begin as zeros:

<!-- file docs/book/code/state/no-zeros.oro -->
```oro
export fn label(n ∈ 0..3) (String) {
    var b := array { 0 : _ ∈ 0..3 }
    b[n] := "here"
    b[1]
}
```

<!-- gen go docs/book/code/state/no-zeros.oro -->
```
oro: label, line 3: this table is made of 0, a number, and what is stored in it here is String: make it of a value of that set
```

Line 3 is the store. Ask what `label(0)` would answer if it were allowed. The store went to position 0, so position 1 still holds
what the buffer was made of, the number 0, and the header promises a text. There is no text
to give. Languages that fill fresh memory with "the zero of the type" answer the empty text
here, and the program runs on with a value nobody wrote. This compiler answered that too,
until it was caught doing so, by an example written for this page.

The refusal says what to do: make the buffer of a value of the set it will hold.

<!-- file docs/book/code/state/blanks.oro -->
```oro
use io
use os

fn label(n ∈ 0..3) (String) {
    var b := array { "" : _ ∈ 0..3 }
    b[n] := "here"
    b[1]
}

export fn main() {
    io.print_line("[" ++ label(len(os.Args()) % 4) ++ "]")
    io.print_line("[" ++ label(2) ++ "]")
}
```

<!-- run go docs/book/code/state/blanks.oro -->
```
[here]
[]
```

<!-- run windows docs/book/code/state/blanks.oro -->
```
[here]
[]
```

Now the empty text at position 1 is one the program wrote. The rule is the same for every
kind: a buffer of flags is made of `false`, as [§15.7](#the-sieve)'s sieve will make its own, and a buffer
of pairs of `(0, 0)`.

And once made, a buffer holds one kind. A store of another is refused at the store:

<!-- file docs/book/code/state/no-store-kind.oro -->
```oro
export fn total(n ∈ 0..3) (Int) {
    var b := array { 0 : _ ∈ 0..3 }
    b[n] := 7
    b[1] := "seven"
    b[0] + b[1]
}
```

<!-- gen go docs/book/code/state/no-store-kind.oro -->
```
oro: total, line 4: this table is made of 0, a number, and what is stored in it here is String: make it of a value of that set
```

The words are the same as before, and the line is the second store's. The compiler cannot know
which of the two you meant, a table of numbers with one wrong store or a table of texts made
of the wrong thing, so it names both ends and leaves the choice to you.

### A buffer filled from what is known

[Chapter 13](loop.md) said that a loop whose every value is known is run while compiling. A loop that
writes a buffer is no exception, as long as nothing it reads comes from the run:

<!-- file docs/book/code/state/squares-known.oro -->
```oro
use io
use os

// the squares of 0 to 9, written into a buffer one at a time
fn squares() {
    var t := array { 0 : _ ∈ 0..9 }
    loop i = 0 {
        i >= 10 -> t
        else -> { t[i] := i * i; again(i + 1) }
    }
}

export fn main() {
    s = squares()
    io.print_int(s[7])
    io.print_int(s[len(os.Args()) % 10])
}
```

<!-- run go docs/book/code/state/squares-known.oro -->
```
49
1
```

<!-- gen go docs/book/code/state/squares-known.oro -->
```go
var oroStatetbl18f098605a65f40e___byte = [10]byte{0, 1, 4, 9, 16, 25, 36, 49, 64, 81}
…
    fmt.Println((strconv.Itoa(int(v2[(len(v10) % 10)]))))
```

No `make`, no loop and no store are left. The ten stores were done by the compiler, and the
program begins with the finished table as data, read once at a position only the run knows.
This is how a program gets a table that is tedious to type and easy to compute: a checksum's
table of 256 entries, a sine table, the days before each month. Write the loop that fills it,
and what ships is the table.

### A store's position must be inside, too

[Chapter 14](tables.md)'s rule for reading, "`t[i]` only where `i` is proven a position", is the rule for
writing as well, with more at stake: reading past the end leaks a secret, and writing past
the end corrupts whatever is there.

So the compiler proves it, the same way. A buffer of length `n` has positions 0 to `n - 1`,
and this writes one past the last:

<!-- file docs/book/code/state/no-past.oro -->
```oro
export fn seven(n ∈ 1..100) (Int) {
    t = {
        var b := array { 0 : _ ∈ 0..n-1 }
        b[n] := 7
        b
    }
    t[0]
}
```

<!-- gen go docs/book/code/state/no-past.oro -->
```
oro: seven, line 4: b[n] := … is a store, defined only on its table's domain, and n < len(b) is false here
```

"A store, defined only on its table's domain": a table is a function on its positions, and
a store that names a position outside them does not mean anything. In C this line compiles,
runs, and overwrites whatever happens to sit after the buffer. That one mistake, the
**buffer overflow**, has been the most exploited class of defect in software for forty
years. Here it is not a program.

That is why `histogram` has its second arm, and why every store in this chapter stands
under a test that puts its position inside.

A test is one proof that a position is inside. Here is `histogram` without its second arm,
given a table whose last value is 10:

<!-- file docs/book/code/state/no-digits.oro -->
```oro
use io

fn histogram(t) {
    var h := array { 0 : _ ∈ 0..9 }
    loop i = 0 {
        i >= len(t) -> h
        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }
    }
}

export fn main() {
    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5, 10 })
    io.print_int(h[5])
}
```

<!-- gen go docs/book/code/state/no-digits.oro -->
```
oro: histogram, line 7: h[`…`] is an indexing, and `…` < len(h) is false here
  false at: i = 11
```

`histogram` is a definition, so it is checked where it is unfolded ([§3.3](def.md#a-definition-is-unfolded-not-stored)), here at one table
written out. The compiler reads that table's values, 1 to 10, and 10 has no position in `h`.
Drop the 10 and this program compiles as it stands, because every value written is a digit. A
test inside the loop says it for every table, whatever the caller passes. So does a set in the
header, the one [§14.3](tables.md#walking-a-table) put on a table:

<!-- file docs/book/code/state/digits.oro -->
```oro
use io

fn histogram(t ∈ Array(0..9)) {
    var h := array { 0 : _ ∈ 0..9 }
    loop i = 0 {
        i >= len(t) -> h
        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }
    }
}

export fn main() {
    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })
    io.print_int(h[1])
    io.print_int(h[5])
    io.print_int(h[7])
}
```

<!-- run go docs/book/code/state/digits.oro -->
```
2
3
0
```

`t ∈ Array(0..9)` says every value of `t` is in 0..9, which is the same as saying "for every
position k of `t`, `t[k]` is in 0..9". The compiler reads it that second way, so `t[i]` is a
digit at whatever `i` the loop reaches, and `h[t[i]]` is inside `h`. The burden moves to the
caller, where the table is written:

<!-- file docs/book/code/state/no-digit-call.oro -->
```oro
use io

fn histogram(t ∈ Array(0..9)) {
    var h := array { 0 : _ ∈ 0..9 }
    loop i = 0 {
        i >= len(t) -> h
        else -> { h[t[i]] := h[t[i]] + 1; again(i + 1) }
    }
}

export fn main() {
    h = histogram(array { 3, 10 })
    io.print_int(h[5])
}
```

<!-- gen go docs/book/code/state/no-digit-call.oro -->
```
oro: main, line 12: histogram's parameter t is in Array(0..9), and is given a value outside it: the entry at index 1 is 10
```

The claim is checked whether or not `histogram` would ever reach the 10: a set in a header is a
promise about every value, not about the ones a body happens to read.

A function may write a buffer as [§15.2](#what-a-cell-really-is)'s `add` wrote a cell, and means the buffer as it is when
it is called:

<!-- file docs/book/code/state/count.oro -->
```oro
use io

export fn main() {
    var h := array { 0 : _ ∈ 0..9 }
    count = fn(x) { h[x] := h[x] + 1 }
    count(3)
    io.print_int(h[3])
}
```

<!-- run go docs/book/code/state/count.oro -->
```
1
```

So it may be handed to a definition too. `each` applies its
function to every element of a table, in order, as its loop says, and the function counts:

<!-- file docs/book/code/state/each-hist.oro -->
```oro
use io

fn each(a, f) {
    loop i = 0 {
        i < len(a) -> { f(a[i]); again(i + 1) }
        else -> ()
    }
}

fn histogram(t ∈ Array(0..9)) {
    var h := array { 0 : _ ∈ 0..9 }
    each(t, fn(x) { h[x] := h[x] + 1 })
    h
}

export fn main() {
    h = histogram(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })
    io.print_int(h[1])
    io.print_int(h[5])
    io.print_int(h[7])
}
```

<!-- run go docs/book/code/state/each-hist.oro -->
```
2
3
0
```

Before the compiler reads the buffer it puts `each`'s body where the call is, so the function's
store is a store in `each`'s loop, one per element, in the loop's order, and every rule of this
section decides it there. Its position `x` is `t[i]`, a digit by `histogram`'s header. Nothing is
copied: `h` is written in place, as in the loop above.

<!-- run browser docs/book/code/state/each-hist.oro -->
```
2
3
0
```

<!-- run browser docs/book/code/state/digits.oro -->
```
2
3
0
```

<!-- run windows docs/book/code/state/digits.oro -->
```
2
3
0
```

### A buffer of rows

A buffer's elements may be tables ([§14.11](tables.md#lists-records-and-grids-from-tables)). What is stored is then a whole row. A single number inside a
row is not a place you can write:

<!-- file docs/book/code/state/no-cell.oro -->
```oro
use io

export fn main() {
    var g := array { array { 1, 2, 3 }, array { 4, 5, 6 } }
    g[1][2] := 5
    io.print_int(g[1][2])
}
```

<!-- gen go docs/book/code/state/no-cell.oro -->
```
oro: main, line 5: a store into one cell of an element of a table, which is a value: a row of a table of tables, whose store is not built, or a number, which has no cells; store the element, `g[i] := …`
```

`g` changes and its rows are values, like any table you did not declare with `var`. So make the new row and
store that. Often it is what the problem wants anyway. In the triangle named after Blaise Pascal, who wrote
a treatise on it in 1654, and known in China and Persia some six centuries earlier, each number is the sum
of the two above it, and a row is made from the row before:

<!-- file docs/book/code/state/pascal.oro -->
```oro
use io

fn show(row ∈ Array(Int)) {
    io.print_line(loop j = 0, s = "" {
        j >= len(row) -> s
        else -> again(j + 1, s ++ decimal(row[j]) ++ " ")
    })
}

export fn main() {
    var t := array { array { 1 } : _ ∈ 0..6 }
    loop i = 1 {
        i > 6 -> ()
        else -> {
            up = t[i - 1]
            at = fn(j) { if 0 <= j && j < len(up) { up[j] } else { 0 } }
            t[i] := array { at(j - 1) + at(j) : j ∈ 0..i }
            again(i + 1)
        }
    }
    loop i = 0 { i > 6 -> (); else -> { show(t[i]); again(i + 1) } }
}
```

<!-- run go docs/book/code/state/pascal.oro -->
```
1
1 1
1 2 1
1 3 3 1
1 4 6 4 1
1 5 10 10 5 1
1 6 15 20 15 6 1
```

`at(j)` is the number above, or 0 past either end of the row, which is how the ones down the sides come out.
The rows differ in length, and each is stored once. Nothing says how large the numbers may get, so they are
integers of any size: ask for row 100 and its middle number has thirty digits.

---

## 15.4 Freezing

A buffer lives in a **scope**: the block of braces in which its `var` was declared. When the
scope ends and the buffer is given as its value, the buffer becomes a table. It is **frozen**.

<!-- file docs/book/code/state/frozen.oro -->
```oro
export fn seven(n ∈ 1..100) (Int) {
    t = {
        var b := array { 0 : _ ∈ 0..n-1 }
        b[0] := 7
        b
    }
    t[0]
}
```

<!-- gen go docs/book/code/state/frozen.oro -->
```go
func StateSeven(v0 int) int {
    v1 := make([]byte, v0)
    v1[0] = byte(7)
    return int(v1[0])
}
```

Inside the braces `b` is a buffer and may be stored into. The braces end with `b`, and
`t = { … }` names the result. `t` is a table, exactly like one written `array { … }`.
Freezing costs nothing: the Go has one `make`, and `t` is that same memory under a new name.
What changed is only what the program is allowed to do with it:

<!-- file docs/book/code/state/no-frozen.oro -->
```oro
export fn seven(n ∈ 1..100) (Int) {
    t = {
        var b := array { 0 : _ ∈ 0..n-1 }
        b[0] := 7
        b
    }
    t[0] := 8
    t[0]
}
```

<!-- gen go docs/book/code/state/no-frozen.oro -->
```
oro: seven, line 7: `:=` writes a `var`, and what is written here is a table, a value, which never changes (ADR 0018, 0047): make it a buffer where it is bound, `var t := …`
```

Every other name that shares the table would see the write. A table can be passed to ten
functions and stored in ten places, and all of them rely on it staying as it is. So a table
that anyone else might hold cannot be written. A function's table parameter is such a
table:

<!-- file docs/book/code/state/no-param.oro -->
```oro
export fn zero_first(t ∈ Array(Int)) (Array(Int)) where len(t) > 0 {
    t[0] := 0
    t
}
```

<!-- gen go docs/book/code/state/no-param.oro -->
```
oro: zero_first, line 2: `:=` writes a `var`, and what is written here is a table, a value, which never changes (ADR 0018, 0047): make it a buffer where it is bound, `var t := …`
```

The caller still has `t`, and did not ask for it to be altered. The message says what to do
instead: make your own.

<!-- file docs/book/code/state/copy.oro -->
```oro
export fn zero_first(t ∈ Array(Int)) (Array(Int)) where len(t) > 0 {
    var b := array { t[i] : i ∈ 0..len(t)-1 }
    b[0] := 0
    b
}
```

<!-- gen browser docs/book/code/state/copy.oro -->
```js
export function stateZeroFirst(v0) {
    const v4 = v0.length;
    const v5 = new Array(v4).fill(0n);
    let v8 = 0;
    let v9 = v5;
    for (;; v8 = (v8 + 1)) {
        if ((v8 >= v4)) {
            break;
        }
        v9[v8] = v0[v8];
        continue;
    }
    v9[0] = (BigInt(0));
    return v9;
}
```

`var b := array { t[i] : i ∈ 0..len(t)-1 }` is a buffer whose first contents are a copy of
`t`. The copy is in the source, where you can see what it costs. The caller's `t` is
untouched, and the function returns a new table that differs in one place.

So the life of every table has two parts. **First it is a buffer**: one name, writable, not
yet visible to anyone else. **Then it is frozen**: any number of names, never written again.
The order is fixed, and there is no way back.

---

## 15.5 One name that writes

A buffer changes, and a value never does. What happens where the two meet, when a buffer is
given a second name? Here is the program the rule forbids:

<!-- file docs/book/code/state/no-alias.oro -->
```oro
export fn two_names(n ∈ 1..100) (Int) {
    var b := array { 0 : _ ∈ 0..n-1 }
    d = b
    b[0] := 7
    d[0]
}
```

<!-- gen go docs/book/code/state/no-alias.oro -->
```
oro: two_names, line 5: a buffer's contents are read here as they were before a store: keep what is needed of them first, or copy it with alloc (ADR 0205, P3)
```

What should `d[0]` be? If `d = b` means "`d` is the table `b` held at that moment", it is 0.
If `d` and `b` are two names for one block of memory, it is 7. In Python, JavaScript and Java
it is 7, and this is the most common way for one part of a program to break another without
either being wrong on its own:

```
 a = [1, 2, 3]          # Python
 b = a
 b[0] = 99
 print(a[0])            # 99
```

Two names for one changeable thing is called **aliasing**. Every "who changed my list?" bug
is this. [§15.2](#what-a-cell-really-is) said `y = x` takes a value that then stays put, and that has to hold
for tables as well. With a number it is free: the number is copied. With a million-element
buffer there are only three choices. Copy it (slow, and silently so). Let the two names share
it (the bug above). Or say that `d` is the contents *as they were*, and refuse any read of `d`
that comes after a store, since by then those contents are gone. This language takes the third,
and the message says what to do instead: keep what you need of the old contents before writing.

<!-- file docs/book/code/state/alias-read.oro -->
```oro
export fn two_names(n ∈ 1..100) (Int) {
    var b := array { 0 : _ ∈ 0..n-1 }
    d = b
    before = d[0]
    b[0] := 7
    before + b[0]
}
```

<!-- gen go docs/book/code/state/alias-read.oro -->
```go
func StateTwoNames(v0 int) int {
    v1 := make([]byte, v0)
    v3 := int(v1[0])
    v1[0] = byte(7)
    return (v3 + int(v1[0]))
}
```

`d` is a second name and that is fine: it was read before the store, when it still meant what it
said. Nothing was copied.

A second `var` is another matter. It asks for a second thing that can change, so it gets one, a copy:

<!-- file docs/book/code/state/two-lists.oro -->
```oro
use io

export fn main() {
    var a := array { 1, 2, 3 }
    var b := a
    a[0] := 10
    b[1] := 20
    io.print_int(a[0] + a[1])
    io.print_int(b[0] + b[1])
}
```

<!-- run go docs/book/code/state/two-lists.oro -->
```
12
21
```

`a` became 10, 2, 3 and `b` 1, 20, 3. Where the first `var` is not named again there is nobody to notice, and its memory is
taken as it is.

The worst aliasing is between two things running at once. The Therac-25 was a radiation therapy
machine of the 1980s, controlled by one program in which the task that read the operator's
keyboard and the task that set up the beam shared a few variables in memory, with nothing to
stop one reading while the other was half way through writing. An operator who typed a
prescription, noticed a slip and corrected it within about eight seconds could leave the two
tasks believing different things: the screen showed the corrected, gentle mode, and the machine
fired the other, about a hundred times the dose. Six patients were badly overdosed between 1985
and 1987, and at least three died. The earlier model had the same fault in its program and a
mechanical lock that hid it; the Therac-25 had taken the lock out and trusted the software.
Nancy Leveson's report on the accidents is the paper every software engineer should read once.

This language has no tasks yet, so that exact accident cannot be written. The rule that prevents
its small cousin above is the same one a design with tasks will need: something that can change
is written through one name, and nobody is left looking at what it used to be.

That is the full answer to the chapter's question. A value you hold never changes, because
the only things that change are buffers, and a name for a buffer's old contents cannot be read
once they have been written over.

*Reading* a buffer while it is being built is fine, and so is handing it to a function that
only reads:

<!-- file docs/book/code/state/observe.oro -->
```oro
use io

fn total(t) { loop i = 0, s = 0 { i < len(t) -> again(i + 1, s + t[i]); else -> s } }

export fn main() {
    var b := array { 0 : _ ∈ 0..3 }
    b[0] := 5
    io.print_int(total(b))
    b[1] := 6
    io.print_int(total(b))
    b[0] := 0
    io.print_int(total(b))
}
```

<!-- run go docs/book/code/state/observe.oro -->
```
5
11
6
```

`total` looks, answers and is finished before the next store happens. It keeps nothing. Each
call sees the buffer as it is at that moment: 5, then 5 + 6, then 0 + 6.

---

## 15.6 Lending a buffer

A function that only reads a buffer takes it like any table. A function that *writes* one
has to say so in its header:

<!-- file docs/book/code/state/insertion.oro -->
```oro
use io

fn sink(b ∈ Array(Int) inout, start) {
    loop j = start {
        j <= 0 || j >= len(b) -> ()
        b[j - 1] <= b[j] -> ()
        else -> {
            tmp = b[j]
            b[j] := b[j - 1]
            b[j - 1] := tmp
            again(j - 1)
        }
    }
}

fn sort(b ∈ Array(Int) inout) {
    loop i = 1 {
        i >= len(b) -> ()
        else -> { sink(b, i); again(i + 1) }
    }
}

export fn main() {
    var b := array { 3, 1, 4, 1, 5, 9, 2, 6 }
    sort(b)
    loop i = 0 {
        i < len(b) -> { io.print_int(b[i]); again(i + 1) }
        else -> io.print_line("sorted")
    }
}
```

<!-- run go docs/book/code/state/insertion.oro -->
```
1
1
2
3
4
5
6
9
sorted
```

**`b ∈ Array(Int) inout`** says: this function is *lent* a buffer and may store into it.
The word `inout` is a *mode*. It says how the parameter is passed: in, and back out. For the
length of the call the function holds the one name, and when it returns the caller has it back,
with whatever was written. No copy is made in either direction. `sort(b)` in `main` is followed by reads of `b`, and they see it sorted.

This is **insertion sort**, the way most people sort a hand of cards. `sort` walks up the
buffer. For each position `i` it calls `sink`, which takes the value there and swaps it
downward past every larger neighbour until it meets one that is not larger, or reaches the
bottom. Everything below `i` is already in order when `sink` starts, so one value sinking
into place keeps it in order.

The swap is three lines and a name, `tmp`. `tmp = b[j]` takes the *value* at `j`, a number,
which stays what it was when `b[j]` is overwritten on the next line: [§15.2](#what-a-cell-really-is) again.

`sink`'s first arm is its guard and its proof: below it `0 < j` and `j < len(b)`, so both
`b[j]` and `b[j - 1]` are positions.

Sorting by another order is the library's. `sort.by(t, c)` takes the order as a function: `c(x,
y)` negative when `x` goes first, positive when `y` does, and zero when either may. It answers a
new table and leaves `t` as it was. By the last digit:

<!-- file docs/book/code/state/by-digit.oro -->
```oro
use io
use sort

export fn main() {
    t = array { 13, 22, 3, 41, 5, 3, 31, 12 }
    r = sort.by(t, fn(x, y) { x % 10 - y % 10 })
    loop i = 0 {
        i < len(r) -> { io.print_int(r[i]); again(i + 1) }
        else -> io.print_line("by the last digit")
    }
}
```

<!-- run go docs/book/code/state/by-digit.oro -->
```
41
31
22
12
13
3
3
5
by the last digit
```

`41` and `31` both end in 1, and the order cannot tell them apart: it says zero. They come out
as they went in, `41` first, and so do `22` before `12` and `13` before the two `3`s. A sort
that keeps that is **stable**, and this one is. It is why the answer is the same everywhere:

<!-- run browser docs/book/code/state/by-digit.oro -->
```
41
31
22
12
13
3
3
5
by the last digit
```

A sort that is not stable may put `31` before `41` and still be sorted, and which one it does is
its algorithm's choice. Go's own `slices.SortFunc` is such a sort; on forty numbers by their last
digit it put 34 of them somewhere else than its stable sort did. `sort.by` is written in the
language, a merge sort (one step merges two sorted halves, the left one winning a tie), so it is
one program on every target, and its answer is the program's.

And `sort.by` sorts a table of anything ([§14.6](tables.md#functions-over-tables)), since all it ever does with an element is move it and hand
it to your order. People, by the year they were born:

<!-- file docs/book/code/state/by-year.oro -->
```oro
use io
use sort

export fn main() {
    people = array { record { name : "Ada", born : 1815 }, record { name : "Grace", born : 1906 }, record { name : "Alan", born : 1912 },
                     record { name : "Emmy", born : 1882 } }
    r = sort.by(people, fn(p, q) { p.born - q.born })
    loop i = 0 {
        i < len(r) -> { io.print_line(r[i].name ++ " " ++ decimal(r[i].born)); again(i + 1) }
        else -> ()
    }
}
```

<!-- run go docs/book/code/state/by-year.oro -->
```
Ada 1815
Emmy 1882
Grace 1906
Alan 1912
```

The order you give must *be* one: `x % 10 - y % 10 + 1`, which says that 13 comes after 13, is refused at
the call. And the sort's header promises what a sort is, the same elements in your order, so a program
may rely on it without looking. [Chapter 20](induction.md) reads that header, and has `sort.places`, which promises
the order of ties as well.

**A function that is given its set may ask about it.** Does anything occur twice in a table? Of any table, by
comparing each pair. Of a table of bytes there is a quicker way: 256 marks, and one pass.

<!-- file docs/book/code/state/repeats.oro -->
```oro
use io

fn by_marks(t ∈ Array(0..255)) (Bool) {
    var seen := array { false : k ∈ 0..255 }
    loop i = 0 {
        i >= len(t) -> false
        seen[t[i]] -> true
        else -> { seen[t[i]] := true; again(i + 1) }
    }
}

fn by_pairs(S, t ∈ Array(S)) (Bool) {
    loop i = 0, j = 1 {
        i >= len(t) -> false
        j >= len(t) -> again(i + 1, i + 2)
        t[i] == t[j] -> true
        else -> again(i, j + 1)
    }
}

fn repeats(S, t ∈ Array(S)) (Bool) {
    if S ⊆ 0..255 { by_marks(t) } else { by_pairs(t) }
}

export fn main() {
    t = array { 3, 141, 59, 26, 3 }
    io.print_line(if repeats(t) { "twice" } else { "once" })
    io.print_line(if repeats(0..255, t) { "twice" } else { "once" })
}
```

<!-- run go docs/book/code/state/repeats.oro -->
```
twice
twice
```

`S ⊆ 0..255` asks whether every element of `S` is a byte. The compiler knows `S` at each call, so it knows
the answer, and `repeats(0..255, t)` is made of `by_marks` alone. Nothing is tested when the program runs.
The first call leaves the set out, which makes it `Int`, so it compares the pairs. To get the quicker way,
say what you know of the table, and it is owed. `repeats(0..99, t)` of the same table is refused:

<!-- gen go docs/book/code/state/no-repeats.oro -->
```
oro: main, line 28: repeats(0..99)'s parameter t is in Array(0..99), and is given a value outside it: the entry at index 1 is 141
```

Such a question stands where a test does, in an `if` or an arm of a `case`. A set is no value of a running
program, so neither is a question about one. [Chapter 21](every-set.md) asks a set more than what it is a part of: whether it
is a record, and of which fields.

Lending obeys the one-name rule. The same buffer cannot be lent twice in one call:

<!-- file docs/book/code/state/no-twice.oro -->
```oro
fn mix(a ∈ Array(Int) inout, c ∈ Array(Int) inout) { 0 }

export fn both(n ∈ 0..100) (Int) {
    var b := array { 0 : _ ∈ 0..n }
    mix(b, b)
}
```

<!-- gen go docs/book/code/state/no-twice.oro -->
```
oro: both, line 5: one place is lent to one call of mix twice (ADR 0205, P2)
```

Inside `mix`, `a` and `c` would be two names for one buffer: [§15.5](#one-name-that-writes)'s alias, arriving through
the parameter list.

<!-- run browser docs/book/code/state/insertion.oro -->
```
1
1
2
3
4
5
6
9
sorted
```

<!-- run windows docs/book/code/state/insertion.oro -->
```
1
1
2
3
4
5
6
9
sorted
```

### A part of a buffer, lent

[Chapter 14](tables.md)'s `t[lo:hi]` is the part of a table from `lo` up to `hi`. A part of a buffer can be lent as a buffer can, and
then what the function stores, it stores in that part:

<!-- file docs/book/code/state/rotate.oro -->
```oro
use io

fn reverse(b ∈ Array(0..99) inout) {
    loop i = 0 {
        i < len(b) / 2 -> {
            j = len(b) - 1 - i
            x = b[i]
            b[i] := b[j]
            b[j] := x
            again(i + 1)
        }
        else -> ()
    }
}

fn rotate(b ∈ Array(0..99) inout, k ∈ 0..len(b)) {
    reverse(b[0:k])
    reverse(b[k:])
    reverse(b)
}

export fn main() {
    var b := array { 1, 2, 3, 4, 5, 6, 7 }
    rotate(b, 2)
    loop i = 0 {
        i >= len(b) -> ()
        else -> { io.print(decimal(b[i])); again(i + 1) }
    }
    io.print_line("")
}
```

<!-- run go docs/book/code/state/rotate.oro -->
```
3456712
```

<!-- run windows docs/book/code/state/rotate.oro -->
```
3456712
```

`rotate` moves the first `k` values to the end. Inside `reverse(b[0:k])` the table is the part: its length is `k`, and
`b[0]` is the caller's `b[0]`. In `reverse(b[k:])` the length is `len(b) - k`, and `reverse`'s `b[0]` is the caller's
`b[k]`. Nothing is copied and nothing is allocated: where a machine has addresses, a part is an address and a length.

Follow 1 2 3 4 5 6 7 with `k` = 2. Reversing the first two gives 2 1 3 4 5 6 7, reversing the rest 2 1 7 6 5 4 3, and
reversing it all 3 4 5 6 7 1 2. Why it always works is one line of algebra. Write x for the first part and y for the
rest, and x̄ for x reversed. Reversing a concatenation reverses the two and exchanges them, so the reverse of x̄ȳ is yx.

What the function says of its buffer it is owed of the part:

<!-- file docs/book/code/state/no-part.oro -->
```oro
fn first_two(b ∈ Array(0..99) inout) where len(b) >= 2 {
    b[0] := 1
    b[1] := 2
}

export fn f(k ∈ 0..4) (Int) {
    var b := array { 0 : _ ∈ 0..3 }
    first_two(b[k:])
    b[0]
}
```

<!-- gen go docs/book/code/state/no-part.oro -->
```
oro: f, line 8: first_two requires len(b) >= 2, which does not follow here
  known: 0 <= k, k <= 4
  false at: k = 3
  run at k = 3: false there
```

**Some history.** Ken Thompson's text editor moved lines this way in 1971, and he said the trick was folklore then. Jon
Bentley's *Programming Pearls* (1986) tells it, with the other ways people rotate a table and where each goes wrong.

### A cell lent

A cell is lent with the same word. The function may read it and write it, and the caller sees
what was written.

<!-- file docs/book/code/state/bump.oro -->
```oro
use io

fn bump(c ∈ 0..1000 inout, by ∈ 0..10) where c + by <= 1000 { c := c + by }

export fn main() {
    var n := 7
    bump(n, 3)
    bump(n, 3)
    io.print_int(n)
}
```

<!-- run go docs/book/code/state/bump.oro -->
```
13
```

`c ∈ 0..1000 inout` is a claim about the cell's value, as `∈` always is, and `inout` says how it
is passed, as it did of the buffer. A mode is a word about the relation between `c` and the caller's
`n`, and not a set: there is no set of cells, only of values. Each call is a value in and a value
out, and the claim is of both: what `bump` leaves in `c` is in 0..1000 too, decided where `bump` is
written, so its `where` says that `c + by` stays there (without it, 995 and 10 would leave 1005, and
`bump` is refused). So `bump(n, 3)` is `n := n + 3`, and after two calls `n` is 13.

The set may be any, a string's or a table's as well as a range:

<!-- file docs/book/code/state/cell-any.oro -->
```oro
use io

fn shout(s ∈ String inout) { s := s ++ "!" }
fn swap_in(t ∈ Array(0..99) inout, k ∈ 0..99) { t := array { k, k } }

export fn main() {
    var word := "hey"
    shout(word)
    shout(word)
    io.print_line(word)
    var t := alloc(array { 1 : i ∈ 0..4 })
    before = t
    swap_in(t, 7)
    io.print_int(len(t))
    io.print_int(len(before))
}
```

<!-- run go docs/book/code/state/cell-any.oro -->
```
hey!!
2
5
```

`swap_in` does not store into its table. It puts *another* table in the place, `t := array { k, k }`, and the old one, which
`before` still names, is as it was, five long. So a function that is lent a table's place may do either thing with it:
store into the table that is there, entry by entry, as `sort` did, or put another table there. The one word covers
both, and the body says which. A table does not change; a place can hold another.

A cell lent twice to one call would be two copies of one place, and the one written back last
would win. So a call is lent a cell once, as it is a buffer:

<!-- file docs/book/code/state/no-twice-cell.oro -->
```oro
fn both(x ∈ 0..1000 inout, y ∈ 0..1000 inout) { x := 1; y := 2 }

export fn run() (Int) {
    var n := 0
    both(n, n)
    n
}
```

<!-- gen go docs/book/code/state/no-twice-cell.oro -->
```
oro: run, line 5: one place is lent to one call of both twice (ADR 0205, P2)
```

A function given beside the cell may read and write *another* cell, by [§15.2](#what-a-cell-really-is)'s rule: its writes
happen when `inc` calls it.

<!-- file docs/book/code/state/lambda-writes.oro -->
```oro
fn inc(x ∈ 0..1000 inout, f) { f(); if x < 1000 { x := x + 1 } }

export fn run() (Int) {
    var n := 0
    var m := 0
    inc(n, fn() { m := 5 })
    n + m
}
```

<!-- gen go docs/book/code/state/lambda-writes.oro -->
```go
func StateRun() int {
    return 6
}
```

The mode itself is read where the call is written, by the function's name. Handed to another function,
`inc` would be called there as `f`, which has no mode to read:

<!-- file docs/book/code/state/no-handed.oro -->
```oro
fn inc(x ∈ 0..1000 inout) { if x < 1000 { x := x + 1 } }

fn apply(f, n) { var c := n; f(c); c }

export fn run() (Int) { apply(inc, 7) }
```

<!-- gen go docs/book/code/state/no-handed.oro -->
```
oro: apply, line 3: inc's parameter x takes a cell in scope, and is given an integer literal: a definition with a mode is called by its name, with a `var` (spec/local.md §5)
```

This is also how a function that writes a cell carries a claim. [§15.2](#what-a-cell-really-is)'s `twice` was handed a
function writing `n`; give that function a header and it is refused:

<!-- file docs/book/code/state/no-claimed-cell.oro.txt -->
```oro
use io

fn twice(f, x) { f(f(x)) }

export fn main() {
    var n := 0
    y = twice(fn(x ∈ 0..100) (0..200) { n := n + 1; x + 3 }, 1)
    io.print_int(y)
    io.print_int(n)
}
```

<!-- gen go docs/book/code/state/no-claimed-cell.oro.txt -->
```
oro: docs/book/code/state/no-claimed-cell.oro.txt: line 7: the λ claims a set and captures n, which is state (a `var`, a buffer or a map buffer): a λ that claims is a definition, and state reaches a definition only as its parameter, `fn f(n ∈ S inout, …)` for a cell, which an unclaimed λ calls, `fn(…) { f(n, …) }`
```

A function with a header is a definition with a name the compiler gives it ([§7.12](integers.md#a-header-carries-claims)), its claim
decided on its own body, for every argument. A cell is no argument: `n` is a place of `main`'s, and
the definition would see a value where `main` has a place it writes. The working form names the
definition and lends it the cell, and the λ that `twice` applies is a plain one again:

<!-- file docs/book/code/state/bump-cell.oro -->
```oro
use io

fn twice(f, x) { f(f(x)) }

fn bump(n ∈ Int inout, x ∈ 0..100) { n := n + 1; x + 3 }

export fn main() {
    var n := 0
    y = twice(fn(x) { bump(n, x) }, 1)
    io.print_int(y)
    io.print_int(n)
}
```

<!-- run go docs/book/code/state/bump-cell.oro -->
```
7
2
```

### At the program's edge

An exported function that writes a buffer its caller lends says so in its result, with the name
primed:

<!-- file docs/book/code/state/handback.oro -->
```oro
export fn squares(dst ∈ Array(0..10000) inout) (dst' ∈ Array(0..10000)) where len(dst) <= 100 {
    loop i = 0 {
        i < len(dst) -> { dst[i] := i * i; again(i + 1) }
        else -> ()
    }
}
```

<!-- gen go docs/book/code/state/handback.oro -->
```go
func StateSquares(v0 []uint16) []uint16 {
    var v6 int = 0
    v7 := v0
    for ; ; v6 = (v6 + 1) {
        if (v6 < len(v7)) {
            v7[v6] = uint16((v6 * v6))
            continue
        }
        break
    }
    return v7
}
```

`dst'` is read "dst after": the same buffer, handed back written. The result takes no mode: the
prime already says it is the buffer that was lent, and `inout` written there is refused. Go receives its own slice and
gets it back, written in place, with no copy. (`uint16`: every element is proven at most 10000,
so Go stores two bytes each.) Inside a program the handing back goes without saying, as `sort`
showed; at an export the caller is a host, and the header is what it reads.

---

## 15.7 The sieve

[Chapter 13](loop.md) tested one number for primality by trial division. To find *all* the primes up to
a limit there is a far better way, published by Eratosthenes of Cyrene around 240 BC, and it
is the classic scatter.

Write down the numbers from 2 to n. Take the first one not crossed out, 2: it is prime. Cross
out every multiple of it. Take the next one not crossed out, 3: prime. Cross out its
multiples. Go on. Whatever is never crossed out is prime.

<!-- file docs/book/code/state/sieve.oro -->
```oro
use io

fn cross(c ∈ Array(Bool) inout, i ∈ 2..10000, n ∈ 2..10000) {
    loop j = i * i {
        j > n || j >= len(c) -> ()
        else -> { c[j] := true; again(j + i) }
    }
}

fn sieve(n ∈ 2..10000) {
    var composite := array { false : _ ∈ 0..n }
    loop i = 2 {
        i * i > n -> composite
        composite[i] -> again(i + 1)
        else -> { cross(composite, i, n); again(i + 1) }
    }
}

fn count(c) {
    loop k = 2, n = 0 {
        k >= len(c) -> n
        c[k] -> again(k + 1, n)
        else -> again(k + 1, n + 1)
    }
}

export fn main() {
    io.print_int(count(sieve(100)))
    io.print_int(count(sieve(10000)))
}
```

<!-- run go docs/book/code/state/sieve.oro -->
```
25
1229
```

There are 25 primes below 100 and 1229 below 10000.

- `composite` is a buffer of booleans, one for each number from 0 to n, all `false` to begin
  with: nothing crossed out. (A number that is not prime is called *composite*.)
- `sieve` walks `i` upward. If `composite[i]` is already true, `i` is a multiple of something
  smaller: skip it. Otherwise `i` is prime, and `cross` is lent the buffer to cross out its
  multiples.
- `cross` starts at `i * i`, because the smaller multiples (2i, 3i, …) were crossed out when
  2, 3, … had their turn. For the same reason `sieve` stops once `i * i` passes `n`.
- When `sieve` is done it gives `composite` as its answer, frozen, and `count` reads it.

Not one division is performed. Finding the primes below ten thousand this way takes a few
thousand stores, where testing each number by trial division takes hundreds of thousands of
remainders. It only works because a store can land anywhere: crossing out the multiples of 7
writes positions 49, 56, 63, …, scattered across the table.

Two sentences above were reasons, why `cross` may start at `i * i` and why `sieve` may stop early, and you
took them on trust. [Chapter 20](induction.md) ends with this program and a proof of both.

---

## 15.8 A buffer and a count

Often you do not know in advance how many values you will produce. Make the buffer as big as
it could need to be, and keep a cell saying how much of it is used:

<!-- file docs/book/code/state/evens.oro -->
```oro
use io

fn evens(t) {
    var b := array { 0 : _ ∈ 0..9 }
    var n := 0
    loop i = 0 {
        i >= len(t) || n >= 10 -> (b, n)
        t[i] % 2 == 0 -> { b[n] := t[i]; n := n + 1; again(i + 1) }
        else -> again(i + 1)
    }
}

export fn main() {
    (found, n) = evens(array { 3, 1, 4, 1, 5, 9, 2, 6 })
    io.print_int(n)
    io.print_int(found[0])
    io.print_int(found[1])
    io.print_int(found[2])
}
```

<!-- run go docs/book/code/state/evens.oro -->
```
3
4
2
6
```

A buffer `b` and a cell `n`, side by side. Each even value is stored at position `n`, and
`n` goes up. The exit gives both, as [chapter 11](data.md)'s tuple: the table and how much of it means
anything. The first arm stops when the input is used up *or the buffer is full* (`n >= 10`),
and that second half is what proves `b[n]` is a position.

That "or the buffer is full" is worth a moment. The buffer's size is a number in the program,
and the program has to say what happens when it is reached: here, stop. A language where
lists grow by themselves never asks, and the answer it gives silently is "use more memory
until there is none". Neither is wrong. This one makes you write the limit down.

### The two in one record

A buffer and its count belong together, and a record keeps them so. A table inside a record that a `var` holds is
written where it lies, `l.items[i] := v`, as any other part of it is, `l.count := n`:

<!-- file docs/book/code/state/list.oro -->
```oro
use io

set List = record { items ∈ Array(Int), count ∈ Nat }

fn push(l ∈ List inout, x ∈ Int) () {
    if l.count < len(l.items) {
        l.items[l.count] := x
        l.count := l.count + 1
    } else {
        ()
    }
}

export fn main() {
    var l := record { items : array { 0 : _ ∈ 0..2 }, count : 0 }
    push(l, 40)
    push(l, 2)
    l.items[0] := l.items[0] + l.items[1]
    io.print_int(l.items[0])
    io.print_int(l.count)
}
```

<!-- run go docs/book/code/state/list.oro -->
```
42
2
```

`push` is lent one thing now, the list, and its caller cannot give it the count of another. Nothing is paid for that: in what
is emitted the record is gone, and `items` is one buffer, made once.

---

## 15.9 What is not here

- **A cell or a buffer has no name outside its block.** A function may read and write the block's
  `var` ([§15.2](#what-a-cell-really-is), [§15.3](#building-a-table-in-place)), and where a block answers such functions the cell lives on with the block
  that receives them ([§15.2](#what-a-cell-really-is)). Nothing the run decides may hold one: no entry point answers it, and
  no `if` on the program's input chooses it. A function handed to a platform may write one only where the platform promises the order of
  its calls ([§24.6](targets.md#a-function-the-host-calls)). To give state to a definition, lend it, a buffer or a cell, with
  `inout`. (A window procedure, a function Windows calls back with each message, keeps its state
  in a cell of the block around it. [Chapter 27](c.md).)
- **No growing.** A buffer's length is fixed where it is made ([§15.8](#a-buffer-and-a-count)). Appending to a table
  that grows is not in the language.
- **No global variables.** There is nowhere outside a block to put a `var`. Everything a
  function can change is in its parameter list.

That last one is the rule that makes a function's header honest. In a language with global
state, a call `f(x)` may change anything, and you have to read `f`, and everything `f` calls,
to know what. Here a function changes what it is lent and nothing else, and what it is lent
says `inout`.

---

## 15.10 What other languages do

| | a changeable variable | two names for one changeable table | may a function alter its caller's table? | when does a table stop changing? |
|---|---|---|---|---|
| Oroboros | `var`, and it is a notation for new names | the second is the old contents, unreadable after a write | only one lent `inout` | when its scope ends |
| C, Go | every variable | allowed | yes, through a pointer or slice | never |
| Java, Python, JavaScript | every variable | allowed, and the default | yes, always | never (`final`/`const` protect the name, not the contents) |
| Rust | `let mut` | refused while one can write | only through `&mut`, which is exclusive | when no `mut` name is left |
| Haskell | none; state is threaded or put in `ST` | cannot arise | no | at once |
| Clojure | none; "transients" for building | refused for transients | no | when made `persistent!` |

Rust is the nearest relative for the fourth chapter running. Its rule is "any number of
readers, or exactly one writer, never both", checked by the *borrow checker*; `&mut` is this
chapter's `inout`, and the thing it refuses is [§15.5](#one-name-that-writes)'s alias. Rust tracks this for every
value through the whole program, with lifetimes. Here the rule is narrower and needs no
annotations beyond the one word: a buffer is written through one name, in one scope, and then it
is frozen.

Clojure's transients are the closest match for [§15.4](#freezing): build in place under one owner, then
freeze, and the freeze is free.

The idea that a buffer may be updated in place *because* nothing else can see it is from the
language Clean (1987), under the name *uniqueness*, and the theory behind it is linear logic,
which [chapter 6](effects.md) met: a thing that must be used exactly once.

---

## What to remember

- **`x = e` says what `x` is. `var x := e` makes a cell, and `x := e` writes it.** Only a
  `var` may be written.
- **A cell is a notation.** Each write starts a new name and later uses mean the latest. A
  value taken from a cell, `y = x`, stays what it was.
- **A cell written in a loop is a loop variable.** Use a cell when a value changes on some
  trips and not others.
- **A `var` holding a table is a buffer**: `var b := array { 0 : _ ∈ 0..n-1 }`, then
  `b[i] := v`. Stores go into one block of memory, in place.
- **A buffer is made of a value of what it will hold**: `0` for numbers, `""` for texts,
  `false` for flags, `(0, 0)` for pairs. A store of another kind is refused.
- **A rule gathers, a buffer scatters.** Use a buffer when the data decides where to write.
- **A store's position must be inside the buffer**, proven as a read's is. One past the end
  is refused.
- **When its scope ends, a buffer is frozen into a table.** Freezing is free and final. A
  table, a parameter included, cannot be stored into. To change one, copy it into a new
  buffer.
- **A function may read and write a cell or a buffer of its block**, and means it as it is when
  the function is called.
- **A function may answer a record of functions over a cell of its own.** Each call is a new cell,
  which lives as long as the block that receives the record. Two names for the record are one
  counter. The run may not choose between two of them.
- **A buffer is written through one name.** `d = b` is the contents at that moment, and reading
  `d` after a store is refused. That is why a value you hold never changes.
- **A function that writes a buffer takes it `inout`**: lent for the call, written in place,
  and returned. One buffer is not lent twice in one call.
- **For an unknown number of results, keep a buffer and a count**, and say what happens when
  it is full.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A table that grows.** A buffer's length is fixed where it is made.
- **A number with a point in a buffer** ([chapter 9](numbers.md)). A cell holds one.
- **A store into one cell of a buffer of tables**, `g[1][2] := 5`: store the row.
- **A borrow that a later call ends**, such as a lock held until an unlock, and a buffer handed
  to something that keeps it; [chapter 27](c.md) has the one case built, a window's state.
- **Two things writing one buffer at the same time.** There is no way to say it. A program does
  many things at once as processes that share nothing and send each other messages, and a `var`
  never crosses from one to another: [chapter 28](processes.md).

Deliberately not in the language: a global variable, and a second name for a cell or a buffer.
(Two names for the functions that reach a cell are two names for one thing, [§15.2](#what-a-cell-really-is).)

A place, a cell or a buffer, is a value the compiler holds while it runs the program, under three
rules: it does not leave its block, it is not lent twice to one call, and a buffer's old contents
are not read once written over
([ADR 0205](../decisions/0205-a-place-is-a-static-value.md)). That decision replaced the five
older restrictions this chapter used to teach. The first rule was amended on 2026-12-27: a place
lives to the end of the innermost block in which a function reaches it
([ADR 0307](../decisions/0307-a-blocks-cell-lives-with-what-reaches-it.md)), which is the
associativity of a block's bindings. Until then `counter` was refused, *a place is read out of its
scope*, and a library lent its cell to a function it was given.

The bank account is in Abelson, Sussman and Sussman, *Structure and Interpretation of Computer
Programs* (MIT Press, 1985), [§3.1](def.md#naming-a-term).1, "Local State Variables": `make-withdraw` and the two
processors `W1` and `W2`. Anton van Straaten's story is a message to the ll1-discuss list in the
thread "What's so cool about Scheme?", early June 2003; its master is named Qc Na, after Christian
Queinnec and Norman Adams, to whom the two sayings are credited.

The decisions behind the chapter, each with what was rejected: values do not change, and one
scoped buffer does ([ADR 0018](../decisions/0018-immutable-values-linear-buffers.md),
[0020](../decisions/0020-uniqueness-on-parameters.md)); local state is a scope and a cell is a
loop's variable
([0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md),
[0054](../decisions/0054-let-and-local-are-one-scope.md)); a buffer and a map buffer, written in
program order ([0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md), with
[storeorder-research.md](../storeorder-research.md)); a store owes its position
([0119](../decisions/0119-a-store-owes-its-tables-domain.md)); lending: `inout`, of a
buffer as of a cell ([0268](../decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md)),
a part of a buffer, and what a call gives back
([0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md),
[0074](../decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md),
[0135](../decisions/0135-a-cell-parameter-is-the-mode-inout-not-the-set-cell.md),
[0140](../decisions/0140-a-lent-buffer-handed-back-is-a-primed-result.md),
[0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md)); a function that writes a cell
([0144](../decisions/0144-a-definition-applied-to-a-lambda-is-expanded-before-the-state-translation.md));
a conditional that writes ([0198](../decisions/0198-a-conditional-that-writes-is-a-join-point.md));
a table held position by position
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); the sort
([0173](../decisions/0173-a-sort-by-a-comparator-is-the-languages-and-stable.md)). The
specification is [spec/local.md](../spec/local.md).

---

Next: [chapter 16](maps.md), Maps. A table whose positions are not 0, 1, 2 but whatever you
choose: a number, a word.

# 15. State

For twelve chapters nothing has changed. A name is bound once. A string is never altered. A
table is what it was when it was made. Chapter 13 got repetition without change, by binding
the loop's names afresh each time round.

That discipline bought a great deal: any part of a program can hold any value and be sure of
it. But some programs are naturally told as a sequence of changes. "Start the count at zero;
for each word, add one." "Make a row of a thousand zeros; for each number that arrives, mark
its slot." Chapter 14's rule fills a table by saying what each position *is*. It cannot say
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
docs/book/15-state.md` re-runs every block. Checked 2026-12-01.

---

## 15.1 A name that can be written again

<!-- file docs/book/code/state/cell.oro -->
```go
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
```go
export fn f(n ∈ 0..100) (Int) {
    x = 1
    x := n
    x
}
```

<!-- gen go docs/book/code/state/no-write.oro -->
```
gen: state-f: `:=` writes a `var`, and the place written here, 1, is none: a name bound with `=` is a value, which never changes (ADR 0047). Declare it with `var x := …` where it is bound, or bind the new value to a new name
```

---

## 15.2 What a cell really is

Here is the surprise. A cell does not add anything to the language. It is a way of
*writing*, and what it stands for is something you already have.

<!-- file docs/book/code/state/cells.oro -->
```go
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
    v10 := (v0 > 50)
    var v11 int
    if v10 {
        v11 = 100
    } else {
        v11 = 0
    }
    v16 := (v11 + v0)
    return v16
}

func StateSnapshot(v0 int) int {
    v10 := (1 + v0)
    return v10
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

A cell written inside a loop becomes one of the loop's variables. Chapter 13's sum, written
with a cell:

<!-- file docs/book/code/state/sum.oro -->
```go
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
    var v12 int = 0
    var v13 int = 1
    for ; ; v13 = (v13 + 1) {
        v14 := (v13 <= v0)
        if v14 {
            v17 := (v12 + v13)
            v12 = v17
            continue
        }
        break
    }
    return v12
}
```

The same Go as chapter 13's `loop i = 1, s = 0 { … again(i + 1, s + i) … }`. The two
spellings are one program. Use whichever reads better: a second loop variable when a value
changes on every trip, a cell when it changes on some trips and not others.

<!-- file docs/book/code/state/counters.oro -->
```go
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
    let v13 = 0;
    let v14 = 0;
    let v15 = 0;
    for (;; v15 = (v15 + 1)) {
        if ((v15 >= v0)) {
            return ((v14 * 1000) + v13);
        }
        v13 = (((((v15 % 3) + 0)) === 0) ? (v13 + 1) : v13);
        v14 = (v14 + v15);
        continue;
    }
}
```

With loop variables this would need `again(i + 1, …, …)` spelled out in two arms, one that
counts and one that does not. With cells, `count` is written where it changes and nowhere
else, and `again(i + 1)` mentions only the counter. Look at the JavaScript: `count := count +
1` under an `if` became `v13 = cond ? v13 + 1 : v13`, a new value on one path and the old one
on the other, exactly as described.

Every optimizing compiler for every language does this rewriting to your variables before
it does anything else. It is called *static single assignment*, and it was invented (in
1988) because code in which each name has one value is so much easier to reason about. Here
it is not an internal trick. It is what the notation means.

### A record in a cell

A cell may hold a record, and then each part can be written on its own:

<!-- file docs/book/code/state/pen.oro -->
```go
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

`p.x := 3` is chapter 12's `with`, done in program order: it means `p := p with { x : 3 }`, and
`p.y := p.x * 2` reads the `x` just written. Nothing is changed that anyone else could see,
because only `p`'s own block can name `p`. Every value here is known, so the compiler computed
the program: `main` prints −2 and 6.

The value comes first and the write after it, in whatever `p` then holds. It matters where the value
is a block that writes `p` too:

<!-- file docs/book/code/state/pen-last.oro -->
```go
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
```go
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
```go
use io

export fn main() {
    var p := record { x : 3, y : 8 }
    p, p.x := record { x : 1, y : 2 }, 9
    io.print_int(p.x)
}
```

<!-- gen go docs/book/code/state/pen-twice.oro -->
```
gen: docs/book/code/state/pen-twice.oro: line 6: p is written twice in one assignment, whose places are distinct (Dijkstra's concurrent assignment; docs/spec/local.md §2.1): write one, and then the other
```

### A cell and a function

A function written inside the cell's block may not mention the cell:

<!-- file docs/book/code/state/no-closure.oro -->
```go
use io

export fn main() {
    var n := 0
    add = fn(x) { n := n + x }
    add(1)
    add(2)
    io.print_int(n)
}
```

<!-- gen go docs/book/code/state/no-closure.oro -->
```
gen: docs/book/code/state/no-closure.oro: main: a function that mentions a cell (n): fn(x) { n := n + x } may run any number of times, or later, so the cell's order would not be the program's. A cell may be read and written in the scope, a case arm, a loop and a host call's continuation; a λ at a callback's field may capture one it passes to a step's cell parameter (ADR 0133), a λ at a host's callback parameter may write one where the host promises the order of its calls (ADR 0143), and a λ given to a definition of the program's may write one (ADR 0144) (spec/local.md §3)
```

The reading above says why. Each `:=` starts a new name, and a later use means the latest one,
*in the order the program is written*. `add` is a value: it could be applied twice, or never, or
handed to something that applies it later. Where `add` is written, "the latest `n`" has no
answer. Of the functions met so far, a loop's body is the one that may mention a cell, because
`loop` applies it in an order the program states, and `again` passes the cell's next value as it
passes the counter's. Chapter 19 meets one more, a window procedure, for the same kind of reason.

The working form says what `add` meant: take the value in, give the new one back, and let the
block write it.

<!-- file docs/book/code/state/add.oro -->
```go
use io

fn add(n, x) { n + x }

export fn main() {
    var n := 0
    n := add(n, 1)
    n := add(n, 2)
    io.print_int(n)
}
```

<!-- run go docs/book/code/state/add.oro -->
```
3
```

Until 2026-11-20 the first program compiled and printed 0, the writes inside `add` lost. A
function *read* the cell no better: `get = fn() { n }` gave the cell's
first value, whatever had been written since.

The same function may write the cell when it is handed straight to a definition:

<!-- file docs/book/code/state/twice-cell.oro -->
```go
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

Here the question "the latest `n`" has an answer. The function is not a value someone may apply
later: it is an argument of `twice`, and `twice` is written in this program, its body `f(f(x))` in
plain view. Before the compiler reads the cell it puts `twice`'s body where the call is, so the
function's two applications are two blocks, one after the other, and each `:=` is a write in the
program's order, as a loop's are. A definition is the most predictable caller a function can
have: it applies it where its body says, as many times as its body says, and no other time.

---

## 15.3 Building a table in place

A cell holds a number or a string. When a `var` is given a table, it becomes something
stronger: a **buffer**, which can be written one position at a time.

<!-- file docs/book/code/state/squares.oro -->
```go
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
    v10 := make([]int, v0)
    var v9 []int
    v13 := v10
    var v14 int = 0
    for ; ; v14 = (v14 + 1) {
        v15 := (v14 < v0)
        if v15 {
            v18 := (v14 * v14)
            v13[v14] = v18
            continue
        }
        break
    }
    v9 = v13
    return v9
}
```

- **`var b := array { 0 : _ ∈ 0..n-1 }`** makes a buffer of `n` zeros. It is chapter 14's
  rule, "the value at every position is 0". The `_` is a name you write when you do not need
  the name: the rule does not depend on the position.
- **`b[i] := i * i`** is a **store**: put this value at position `i`.
- **`b`**, as the loop's answer, hands the finished table out.

One block of memory was made (`make`), and each store wrote into it directly (`v13[v14] =
v18`). Nothing was copied.

For squares a rule would have done, and better. A buffer earns its keep when *the data
decides where to write*. Count how often each digit occurs:

<!-- file docs/book/code/state/histogram.oro -->
```go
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

### A store's position must be inside, too

Chapter 14's rule for reading, "`t[i]` only where `i` is proven a position", is the rule for
writing as well, with more at stake: reading past the end leaks a secret, and writing past
the end corrupts whatever is there.

So the compiler proves it, the same way. A buffer of length `n` has positions 0 to `n - 1`,
and this writes one past the last:

<!-- file docs/book/code/state/no-past.oro -->
```go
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
gen: state-seven: b[n] := … is a store, defined only on its table's domain, and n < len(b) does not follow
  known: assumed -n + +1 <= 0, assumed n + -100 <= 0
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
```go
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
gen: state-main: #vh[t(i)] := … is a store, defined only on its table's domain, and t(i) < len(#vh) does not follow
  known: assumed -len(t) <= 0 (fact len-nonneg), assumed (utf8-valid t), 0 <= i, assumed i + -len(t) + +1 <= 0, assumed i + -len(t) + +1 <= 0
  A table is a function with a finite domain, so 0 <= i < len is the
  condition for the application to be DEFINED — not a check bolted on
  (docs/spec/tables.md §6).
```

`histogram` is a definition, so it is checked where it is unfolded (§3.3), here at one table
written out. The compiler reads that table's values, 1 to 10, and 10 has no position in `h`.
Drop the 10 and this program compiles as it stands, because every value written is a digit. A
test inside the loop says it for every table, whatever the caller passes. So does a set in the
header, the one §14.3 put on a table:

<!-- file docs/book/code/state/digits.oro -->
```go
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
```go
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
gen: state-main: histogram takes a table in Array(0..9), and an element of `array`(3, 10) is not proven in 0..9 at a call
  A table's set is a claim on every element: t ∈ Array(S) is ∀ k ∈ 0..len(t) - 1 : t[k] ∈ S,
  owed of the argument at the call, whatever the body reads (the book's finding 135).
```

The claim is checked whether or not `histogram` would ever reach the 10: a set in a header is a
promise about every value, not about the ones a body happens to read.

A function may not write a buffer any more than §15.2's `add` could write a cell:

<!-- file docs/book/code/state/no-count.oro -->
```go
use io

export fn main() {
    var h := array { 0 : _ ∈ 0..9 }
    count = fn(x) { h[x] := h[x] + 1 }
    count(3)
    io.print_int(h[3])
}
```

<!-- gen go docs/book/code/state/no-count.oro -->
```
gen: docs/book/code/state/no-count.oro: main: R3: the buffer h is mentioned by a function (no closure over a buffer; spec/local.md §2.1, ADR 0052): fn(x) { h := store(h, x, h(x) + 1) }
```

and for `twice`'s reason it may when it is handed straight to a definition. `each` applies its
function to every element of a table, in order, as its loop says, and the function counts:

<!-- file docs/book/code/state/each-hist.oro -->
```go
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

---

## 15.4 Freezing

A buffer lives in a **scope**: the block of braces in which its `var` was declared. When the
scope ends and the buffer is given as its value, the buffer becomes a table. It is **frozen**.

<!-- file docs/book/code/state/frozen.oro -->
```go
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
    v10 := make([]byte, v0)
    v10[0] = byte(7)
    v15 := int(v10[0])
    return v15
}
```

Inside the braces `b` is a buffer and may be stored into. The braces end with `b`, and
`t = { … }` names the result. `t` is a table, exactly like one written `array { … }`.
Freezing costs nothing: the Go has one `make`, and `t` is that same memory under a new name.
What changed is only what the program is allowed to do with it:

<!-- file docs/book/code/state/no-frozen.oro -->
```go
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
gen: state-seven: a store writes into t, which is a frozen table, not a buffer.
  A store writes a LIVE buffer, one a scope such as `var b := array { 0 : _ ∈ 0..n-1 }` is still filling. A frozen
  table is immutable (ADR 0018), and every other name that shares it would see the
  write (tables.md §2.5, S). For a changed copy, copy the table into a new buffer and
  store there: a buffer initialized from a table, `var c := array { t[k] : k ∈ 0..len(t)-1 }`
  (spec/local.md §1).
```

"Every other name that shares it would see the write." A table can be passed to ten
functions and stored in ten places, and all of them rely on it staying as it is. So a table
that anyone else might hold cannot be written. A function's table parameter is such a
table:

<!-- file docs/book/code/state/no-param.oro -->
```go
export fn zero_first(t ∈ Array(Int)) (Array(Int)) where len(t) > 0 {
    t[0] := 0
    t
}
```

<!-- gen go docs/book/code/state/no-param.oro -->
```
gen: state-zero-first: a store writes into t, which is a frozen table, not a buffer.
```

The caller still has `t`, and did not ask for it to be altered. The message says what to do
instead: make your own.

<!-- file docs/book/code/state/copy.oro -->
```go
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
    const v6 = new Array(v4).fill(0n);
    let v5;
    let v9 = 0;
    let v10 = v6;
    for (;; v9 = (v9 + 1)) {
        if ((v9 >= v4)) {
            break;
        }
        v10[v9] = v0[v9];
        continue;
    }
    v10[0] = (BigInt(0));
    v5 = v10;
    return v5;
}
```

`var b := array { t[i] : i ∈ 0..len(t)-1 }` is a buffer whose first contents are a copy of
`t`. The copy is in the source, where you can see what it costs. The caller's `t` is
untouched, and the function returns a new table that differs in one place.

So the life of every table has two parts. **First it is a buffer**: one name, writable, not
yet visible to anyone else. **Then it is frozen**: any number of names, never written again.
The order is fixed, and there is no way back.

---

## 15.5 One name only

Why exactly one name? Here is the program the rule forbids:

<!-- file docs/book/code/state/no-alias.oro -->
```go
export fn two_names(n ∈ 1..100) (Int) {
    var b := array { 0 : _ ∈ 0..n-1 }
    d = b
    b[0] := 7
    d[0]
}
```

<!-- gen go docs/book/code/state/no-alias.oro -->
```
gen: docs/book/code/state/no-alias.oro: two-names: R1: the buffer b is bound to another name (a buffer is named only by its binder; spec/local.md §2.1, ADR 0052): { d = b; b := store(b, 0, 7); d(0) }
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
is this. §15.2 said `y = x` takes a value that then stays put, and that has to hold
for tables as well. With a number it is free: the number is copied. With a million-element
buffer there are only three choices. Copy it (slow, and silently so). Let the two names share
it (the bug above). Or refuse the second name while writing is possible. This language takes
the third.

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
has one name, and whoever has the name is the only one who can be looking.

That is the full answer to the chapter's question. A value you hold never changes, because
the only things that change are buffers, and nobody but the one name that is filling a
buffer can hold it.

*Reading* a buffer while it is being built is fine, and so is handing it to a function that
only reads:

<!-- file docs/book/code/state/observe.oro -->
```go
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
```go
use io

fn sink(b ∈ Array(Int) linear, start) {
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

fn sort(b ∈ Array(Int) linear) {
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

**`b ∈ Array(Int) linear`** says: this function is *lent* a buffer and may store into it.
The word `linear` means "exactly one": for the length of the call the function holds the one
name, and when it returns the caller has it back, with whatever was written. No copy is made
in either direction. `sort(b)` in `main` is followed by reads of `b`, and they see it sorted.

This is **insertion sort**, the way most people sort a hand of cards. `sort` walks up the
buffer. For each position `i` it calls `sink`, which takes the value there and swaps it
downward past every larger neighbour until it meets one that is not larger, or reaches the
bottom. Everything below `i` is already in order when `sink` starts, so one value sinking
into place keeps it in order.

The swap is three lines and a name, `tmp`. `tmp = b[j]` takes the *value* at `j`, a number,
which stays what it was when `b[j]` is overwritten on the next line: §15.2 again.

`sink`'s first arm is its guard and its proof: below it `0 < j` and `j < len(b)`, so both
`b[j]` and `b[j - 1]` are positions.

Sorting by another order is the library's. `sort.by(t, c)` takes the order as a function: `c(x,
y)` negative when `x` goes first, positive when `y` does, and zero when either may. It answers a
new table and leaves `t` as it was. By the last digit:

<!-- file docs/book/code/state/by-digit.oro -->
```go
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

Lending obeys the one-name rule. The same buffer cannot be lent twice in one call:

<!-- file docs/book/code/state/no-twice.oro -->
```go
fn mix(a ∈ Array(Int) linear, c ∈ Array(Int) linear) { 0 }

export fn both(n ∈ 0..100) (Int) {
    var b := array { 0 : _ ∈ 0..n }
    mix(b, b)
}
```

<!-- gen go docs/book/code/state/no-twice.oro -->
```
gen: docs/book/code/state/no-twice.oro: both: R2: the buffer b is handed to one call twice (a call borrows a buffer once; spec/local.md §2.1, ADR 0052): mix(b, b)
```

Inside `mix`, `a` and `c` would be two names for one buffer: §15.5's alias, arriving through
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

Chapter 14's `t[lo:hi]` is the part of a table from `lo` up to `hi`. A part of a buffer can be lent as a buffer can, and
then what the function stores, it stores in that part:

<!-- file docs/book/code/state/rotate.oro -->
```go
use io

fn reverse(b ∈ Array(0..99) linear) {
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

fn rotate(b ∈ Array(0..99) linear, k ∈ 0..len(b)) {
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
```go
fn first_two(b ∈ Array(0..99) linear) where len(b) >= 2 {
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
gen: state-f: first_two requires (0 <= k && k <= len(b) && len(b) <= len(b)) && len(b) - k >= 2 at a call, which does not follow
```

**Some history.** Ken Thompson's text editor moved lines this way in 1971, and he said the trick was folklore then. Jon
Bentley's *Programming Pearls* (1986) tells it, with the other ways people rotate a table and where each goes wrong.

### A cell lent: `inout`

A buffer is lent with `linear`. A cell is lent with `inout`: the function may read it and write
it, and the caller sees what was written.

<!-- file docs/book/code/state/bump.oro -->
```go
use io

fn bump(c ∈ 0..1000 inout, by ∈ 0..10) { c := c + by }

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
is passed: in, and back out. It is a *mode*, a word about the relation between `c` and the caller's
`n`, and not a set: there is no set of cells, only of values. Each call is a value in and a value
out, so `bump(n, 3)` is `n := n + 3`, and after two calls `n` is 13.

The set may be any, a string's or a table's as well as a range:

<!-- file docs/book/code/state/cell-any.oro -->
```go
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

`t ∈ Array(0..99) inout` and `b ∈ Array(0..99) linear` are two different things, and the difference is what is lent. With
`inout` it is the *place*: `swap_in` puts another table there, and the old one, which `before` still names, is as it was.
With `linear` it is the table's own *memory*, and the function writes its entries, one by one. A table does not
change; a place can hold another.

A cell lent twice to one call would be two copies of one place, and the one written back last
would win. So a call is lent a cell once, as it is a buffer:

<!-- file docs/book/code/state/no-twice-cell.oro -->
```go
fn both(x ∈ 0..1000 inout, y ∈ 0..1000 inout) { x := 1; y := 2 }

export fn run() (Int) {
    var n := 0
    both(n, n)
    n
}
```

<!-- gen go docs/book/code/state/no-twice-cell.oro -->
```
gen: docs/book/code/state/no-twice-cell.oro: run: R2: one cell is lent to one call twice, as arguments 1 and 2 of both (a call is lent a place once; spec/local.md §5, ADR 0052)
```

A function given beside the cell may read another cell, and may write none: the call's own body would
have to be the order of its writes, and a call that lends a place is not taken apart that way
(§15.2's `twice`, which lends none, is).

<!-- file docs/book/code/state/no-lambda-writes.oro -->
```go
fn inc(x ∈ 0..1000 inout, f) { f(); if x < 1000 { x := x + 1 } }

export fn run() (Int) {
    var n := 0
    var m := 0
    inc(n, fn() { m := 5 })
    n + m
}
```

<!-- gen go docs/book/code/state/no-lambda-writes.oro -->
```
gen: docs/book/code/state/no-lambda-writes.oro: run: the λ that is argument 2 of inc writes m, and inc lends a place: such a call is not expanded (ADR 0144), so the write would reach nothing (spec/local.md §5). Write m after the call, from its result, or lend it too
```

And the mode is read where the call is written, by the function's name. Handed to another function,
`inc` would be called there as `f`, which has no mode to read:

<!-- file docs/book/code/state/no-handed.oro -->
```go
fn inc(x ∈ 0..1000 inout) { if x < 1000 { x := x + 1 } }

fn apply(f, n) { var c := n; f(c); c }

export fn run() (Int) { apply(inc, 7) }
```

<!-- gen go docs/book/code/state/no-handed.oro -->
```
gen: docs/book/code/state/no-handed.oro: run: inc takes a place (`inout`), and a mode is read at a call: it is called by its name, and not bound to another or handed on, where its write would reach nothing (spec/local.md §5)
```

This is also how a function that writes a cell carries a claim. §15.2's `twice` was handed a
function writing `n`; give that function a header and it is refused:

<!-- file docs/book/code/state/no-claimed-cell.oro.txt -->
```go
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
gen: docs/book/code/state/no-claimed-cell.oro.txt: line 7: the λ claims a set and captures n, which is state (a `var`, a buffer or a map buffer): a λ that claims is a definition, and state reaches a definition only as its parameter, `fn f(n ∈ S inout, …)` for a cell, which an unclaimed λ calls, `fn(…) { f(n, …) }`
```

A function with a header is a definition with a name the compiler gives it (§7.12), its claim
decided on its own body, for every argument. A cell is no argument: `n` is a place of `main`'s, and
the definition would see a value where `main` has a place it writes. The working form names the
definition and lends it the cell, and the λ that `twice` applies is a plain one again:

<!-- file docs/book/code/state/bump-cell.oro -->
```go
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
```go
export fn squares(dst ∈ Array(0..10000) linear) (dst' ∈ Array(0..10000) linear) where len(dst) <= 100 {
    loop i = 0 {
        i < len(dst) -> { dst[i] := i * i; again(i + 1) }
        else -> ()
    }
}
```

<!-- gen go docs/book/code/state/handback.oro -->
```go
func StateSquares(v0 []uint16) []uint16 {
    v6 := v0
    var v7 int = 0
    for ; ; v7 = (v7 + 1) {
        v8 := len(v6)
        v9 := (v7 < v8)
        if v9 {
            v12 := (v7 * v7)
            v6[v7] = uint16(v12)
            continue
        }
        break
    }
    return v6
}
```

`dst'` is read "dst after": the same buffer, handed back written. Go receives its own slice and
gets it back, written in place, with no copy. (`uint16`: every element is proven at most 10000,
so Go stores two bytes each.) Inside a program the handing back goes without saying, as `sort`
showed; at an export the caller is a host, and the header is what it reads.

---

## 15.7 The sieve

Chapter 13 tested one number for primality by trial division. To find *all* the primes up to
a limit there is a far better way, published by Eratosthenes of Cyrene around 240 BC, and it
is the classic scatter.

Write down the numbers from 2 to n. Take the first one not crossed out, 2: it is prime. Cross
out every multiple of it. Take the next one not crossed out, 3: prime. Cross out its
multiples. Go on. Whatever is never crossed out is prime.

<!-- file docs/book/code/state/sieve.oro -->
```go
use io

fn cross(c ∈ Array(Bool) linear, i ∈ 2..10000, n ∈ 2..10000) {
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

---

## 15.8 A buffer and a count

Often you do not know in advance how many values you will produce. Make the buffer as big as
it could need to be, and keep a cell saying how much of it is used:

<!-- file docs/book/code/state/evens.oro -->
```go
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
`n` goes up. The exit gives both, as chapter 11's tuple: the table and how much of it means
anything. The first arm stops when the input is used up *or the buffer is full* (`n >= 10`),
and that second half is what proves `b[n]` is a position.

That "or the buffer is full" is worth a moment. The buffer's size is a number in the program,
and the program has to say what happens when it is reached: here, stop. A language where
lists grow by themselves never asks, and the answer it gives silently is "use more memory
until there is none". Neither is wrong. This one makes you write the limit down.

---

## 15.9 Maps

A table's positions are 0, 1, 2, … in a row. Often the thing you want to look up *by* is not
like that: a customer number, an error code, a year. A **map** is a table whose positions,
called **keys**, are whatever integers you put in, or whatever strings (below).

<!-- file docs/book/code/state/map.oro -->
```go
use io

fn look(m, k) { case m[k] { 'some(v) -> v; 'none -> -1 } }

export fn main() {
    m = {
        var m := map(8)
        m[42] := 1
        m[7] := 2
        m[42] := 3
        m
    }
    io.print_int(look(m, 42))
    io.print_int(look(m, 7))
    io.print_int(look(m, 5))
    io.print_int(len(m))

    codes = map { 200 : 1, 404 : 2, 500 : 3 }
    io.print_int(look(codes, 404))
    io.print_int(look(codes, 418))
}
```

<!-- run go docs/book/code/state/map.oro -->
```
3
2
-1
2
2
-1
```

- **`var m := map(8)`** is an empty map buffer with room declared for 8 keys.
- **`m[42] := 1`** stores under the key 42. A second store under the same key replaces the
  first, so `m[42]` ends as 3 and the map has two keys, not three.
- **`map { 200 : 1, 404 : 2, 500 : 3 }`** writes a map out, as `array { … }` writes a table.
- **`m[k]`** looks a key up, and here is the difference from a table.

A table's positions are known from its length, so the compiler can *prove* `t[i]` is there.
A map's keys are whatever was stored, and nothing can know while compiling whether 418 is
among them. So `m[k]` does not give a value. It gives chapter 11's "something or nothing":
**`'some(v)`** if the key is there, **`'none`** if it is not. You cannot use the answer
without a `case`, and the `case` must say what to do about `'none`. `look` says "−1".

Chapter 14 called a table a function on its positions. A map is a function on its keys, and
each kind of function pays for "is this argument allowed?" in its own way:

| | defined on | how you know the argument is allowed |
|---|---|---|
| a function | every member of its parameter's set | the caller proves it, while compiling |
| a table | positions 0 to len − 1 | you prove `0 <= i < len`, while compiling |
| a map | the keys stored | you cannot know: the answer is `'some` or `'none`, at run time |

<!-- file docs/book/code/state/lookup.oro -->
```go
export fn lookup(k ∈ 0..1000) (Int) {
    m = map { 1 : 10, 2 : 20, 5 : 50 }
    case m[k] { 'some(v) -> v; 'none -> 0 }
}
```

<!-- gen go docs/book/code/state/lookup.oro -->
```go
func StateLookup(v0 int) int {
    v15 := map[int]int{1: 10, 2: 20, 5: 50}
    v17, ok16 := v15[v0]
    v16 := 1
    if ok16 {
        v16 = 0
    }
    v19 := (v16 == 0)
    if v19 {
        return v17
    }
    return 0
}
```

<!-- gen browser docs/book/code/state/lookup.oro -->
```js
export function stateLookup(v0) {
    const v15 = {1: 10, 2: 20, 5: 50};
    const r1 = v15[v0];
    const v16 = r1 === undefined ? 1 : 0;
    const v17 = r1 ?? 0;
    if ((v16 === 0)) {
        return v17;
    }
    return 0;
}
```

(The key is `0..1000` and not `Int`. A map's keys are held in words, as a table's elements are,
and a key of any size, `k ∈ Int`, is refused at the read, though its answer outside the word is
plainly `'none`; that is not built.)

On Go a map is Go's own `map`, and the lookup is Go's two-result form, `v, ok := m[k]`, which
is the same "something or nothing" with the flag carried beside the value. JavaScript has
nothing of the kind: a missing key gives `undefined`, and the compiler turns that into the
flag, and the value into 0, what Go's `v` holds for a missing key. A `'none` has no value, but
its place holds the same 0 wherever a `'none` comes from, so two `'none`s compare equal
(chapter 11) whether one was looked up and the other written.

A map is filled the way §15.3's histogram was, and it removes the histogram's restriction to
digits. Count how often each value occurs, whatever the values are:

<!-- file docs/book/code/state/tally.oro -->
```go
use io

fn look(m, k) { case m[k] { 'some(v) -> v; 'none -> 0 } }

fn tally(t) {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> m
        else -> {
            c = look(m, t[i])
            m[t[i]] := if 0 <= c && c < 1000000 { c + 1 } else { c }
            again(i + 1)
        }
    }
}

export fn main() {
    m = tally(array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 })
    io.print_int(len(m))
    io.print_int(look(m, 5))
    io.print_int(look(m, 7))
    ks = keys(m)
    loop j = 0 {
        j < len(ks) -> { io.print_int(ks[j]); again(j + 1) }
        else -> io.print_line("end")
    }
}
```

<!-- run go docs/book/code/state/tally.oro -->
```
7
3
0
1
2
3
4
5
6
9
end
```

Seven different values, 5 seen three times, 7 never. `look(m, t[i])` reads the count so far
(0 if the key is new), and the store writes it back one higher. The `if` around `c + 1` is
chapter 13's stated bound: a value that comes out of a map could be anything, so the program
says how high a count may go before it stops counting.

**`keys(m)`** is a table of the map's keys, **in ascending order**. That is a decision worth
knowing. Most languages hand back a map's keys in whatever order their hash table happens to
hold them, and it differs from run to run and from one machine to another: Go even shuffles
it on purpose so that nobody relies on it. A program whose output depended on that order
would not mean one thing. Sorted keys cost a sort, and the same program prints the same lines
everywhere.

On windows there is no map to borrow: the target is LLVM, and LLVM has integers and memory.
The compiler builds the map from a table and the program does not change:

<!-- run windows docs/book/code/state/tally.oro -->
```
7
3
0
1
2
3
4
5
6
9
end
```

### The capacity is a promise

The 16 in `map(16)` is the most keys the map will ever hold. Go's maps and JavaScript's
grow without limit, so why say it? Because a map that grows is an allocation nobody wrote,
somewhere in the middle of a loop, and because on a target with no map of its own the
compiler builds one from a table, and a table has a length. One declared number makes the
map the same thing everywhere.

And a promise in this language is proven. Three keys do not go into a map of two:

<!-- file docs/book/code/state/no-full.oro -->
```go
use io

export fn main() {
    var m := map(2)
    m[1] := 10
    m[2] := 20
    m[3] := 30
    io.print_int(len(m))
}
```

<!-- gen go docs/book/code/state/no-full.oro -->
```
gen: state-main: a map's capacity requires len(#vm1) < 2 at a call, which does not follow
```

(`#vm1` is the compiler's name for the map as it stands after the second store.) Before each
store the compiler must know that there is room: that the map holds fewer keys than its
capacity. It counts. An empty map has none, and a store adds at most one: at most, because
storing to a key already present adds nothing. After two stores there may be two, and two
is not less than two.

In a loop the count is the loop's:

<!-- file docs/book/code/state/distinct.oro -->
```go
export fn distinct(t ∈ Array(0..10^6)) (Int) where len(t) <= 16 {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> len(m)
        else -> { m[t[i]] := 1; again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/state/distinct.oro -->
```go
note: state-distinct: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func StateDistinct(v0 []uint32) int {
    v6 := make(map[int]int, 16)
    var v5 int
    v9 := v6
    var v10 int = 0
    var v8 int
    for ; ; v10 = (v10 + 1) {
        v11 := len(v0)
        v12 := (v10 >= v11)
        if v12 {
            v15 := len(v9)
            v8 = v15
            break
        }
        v18 := int(v0[v10])
        v9[v18] = 1
        continue
    }
    v5 = v8
    return v5
}
```

How many different values are in a table? Store each as a key and count the keys. The
header says the table has at most 16 values. After `i` trips the map has at most `i` keys
(the compiler finds that for itself: it is true at the start and each trip keeps it), `i`
is less than `len(t)` inside the arm, and `len(t)` is at most 16. So there is room, every
time, and the Go has no test for it. `make(map[int]int, 16)` is Go being told the size in
advance.

Let the table be one longer and the same loop is refused:

<!-- file docs/book/code/state/no-distinct.oro -->
```go
export fn distinct(t ∈ Array(0..10^6)) (Int) where len(t) <= 17 {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> len(m)
        else -> { m[t[i]] := 1; again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/state/no-distinct.oro -->
```
gen: state-distinct: a map's capacity requires len(#vm) < 16 at a call, which does not follow
```

Seventeen different values would be seventeen keys. When nothing bounds the input, ask the
map itself, and decide what the program does when it is full:

<!-- file docs/book/code/state/distinct-guard.oro -->
```go
export fn distinct(t ∈ Array(0..10^6)) (Int) {
    var m := map(16)
    loop i = 0 {
        i >= len(t) -> len(m)
        len(m) < 16 -> { m[t[i]] := 1; again(i + 1) }
        else -> -1
    }
}
```

<!-- gen go docs/book/code/state/distinct-guard.oro -->
```go
note: state-distinct: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
```

`len(m) < 16` is the fact the store needs, tested where it is needed, and the `else` arm is
the program's answer to "too many": here −1. That is not a way round the rule. It is what
the rule is for: the question "what if there are more than I planned for?" has to be
answered by somebody, and the only choice is whether it is answered in the source or
discovered in production.

`tally` above needed neither a header nor a test, because it is called on a table written
out in the program, eleven values long, and the compiler can count to eleven.

A map's values may be records, read with chapter 12's dot after the `case` has found one:

<!-- file docs/book/code/state/mapped.oro -->
```go
use io

set Stock = record { count ∈ 0..1000, price ∈ 0..100 }

fn value(m, k) { case m[k] { 'some(s) -> s.count * s.price; 'none -> -1 } }

export fn main() {
    m = {
        var m := map(4)
        m[7] := record { count : 3, price : 20 }
        m[9] := record { count : 10, price : 5 }
        m[7] := record { count : 4, price : 20 }
        m
    }
    io.print_int(value(m, 7))
    io.print_int(value(m, 9))
    io.print_int(value(m, 8))
}
```

<!-- run go docs/book/code/state/mapped.oro -->
```
80
50
-1
```

<!-- run windows docs/book/code/state/mapped.oro -->
```
80
50
-1
```

Item 7 was written twice, and the second record replaced the first: 4 at 20 is 80. Go keeps the
records as `struct`s in its own `map`; Windows, which has no map of its own, keeps each record's
two parts side by side in the slots of a table the program's own code manages.

A map can be read while it is still being filled, and that is what makes it a **memo**: a table
of answers already found. The Collatz map sends an even n to n/2 and an odd one to 3n + 1, and
the number of steps to reach 1 obeys L(2k) = L(k) + 1. So for an even n the answer is one more
than the one already stored for n/2:

<!-- file docs/book/code/state/memo.oro -->
```go
use io

fn steps(n ∈ 1..100) (Nat) {
    loop x = n, k = 0 {
        x > 1 && k < 1000 && x < 100000000 -> again(if x % 2 == 0 { x / 2 } else { 3 * x + 1 }, k + 1)
        else -> k
    }
}

export fn main() {
    var m := map(32)
    m[1] := 0
    loop n = 2 {
        n <= 20 -> {
            l = if n % 2 == 0 {
                case m[n / 2] { 'some(x) -> if x < 1000 { x + 1 } else { x }; 'none -> steps(n) }
            } else { steps(n) }
            m[n] := l
            again(n + 1)
        }
        else -> ()
    }
    io.print_int(case m[9] { 'some(x) -> x; 'none -> -1 })
    io.print_int(case m[18] { 'some(x) -> x; 'none -> -1 })
}
```

<!-- run go docs/book/code/state/memo.oro -->
```
19
20
```

<!-- run windows docs/book/code/state/memo.oro -->
```
19
20
```

Each pass reads `m[n / 2]` and then stores `m[n]`. The read changes nothing, so the map after it
is the map before it, and the store is proven to have room: one key per pass, nineteen passes,
32 places. L(9) = 19 was computed by `steps`, and L(18) = 20 was found in the map.

Two maps are equal when they have the same keys and the same value at each: the diagonal again,
for a function defined on finitely many keys. The order the keys went in is not part of it:

<!-- file docs/book/code/state/same-map.oro -->
```go
use io

fn pair(a ∈ 1..3, b ∈ 1..3) {
    var m := map(8)
    m[a] := 10 * a
    m[b] := 10 * b
    m
}

fn yes(b ∈ Bool) (String) { if b { "equal" } else { "different" } }

export fn main() {
    io.print_line(yes(pair(1, 2) == pair(2, 1)))
    io.print_line(yes(pair(1, 2) == pair(1, 3)))
    io.print_line(yes(pair(2, 2) == pair(2, 2)))
}
```

<!-- run go docs/book/code/state/same-map.oro -->
```
equal
different
equal
```

<!-- run windows docs/book/code/state/same-map.oro -->
```
equal
different
equal
```

Go compares with `maps.Equal` and the JVM with its map's `equals`. On Windows a map is a table
of places, and where a key lands depends on what was inserted before it, so two equal maps can
be two different tables: there `==` is a loop in the language, over the keys of one, looking
each up in the other, after comparing how many keys each has.

### Words as keys

A key may also be a string, and then a map counts words:

<!-- file docs/book/code/state/words.oro -->
```go
use io

fn count(ws ∈ Array(String)) where len(ws) <= 100 {
    var m := map(100)
    loop i = 0 {
        i >= len(ws) -> ()
        else -> {
            m[ws[i]] := (case m[ws[i]] { 'some(n) -> n; 'none -> 0 }) + 1
            again(i + 1)
        }
    }
    m
}

fn show(m, k) { io.print_line(k ++ " " ++ (case m[k] { 'some(n) -> decimal(n); 'none -> "never" })) }

export fn main() {
    m = count(array { "the", "cat", "saw", "the", "toString", "the" })
    show(m, "the")
    show(m, "toString")
    show(m, "constructor")
    ks = keys(m)
    loop i = 0 {
        i >= len(ks) -> ()
        else -> { io.print(ks[i] ++ " "); again(i + 1) }
    }
    io.print_line("")
}
```

<!-- run go docs/book/code/state/words.oro -->
```
the 3
toString 1
constructor never
cat saw the toString
```

<!-- run windows docs/book/code/state/words.oro -->
```
the 3
toString 1
constructor never
cat saw the toString
```

`toString` and `constructor` are there on purpose. On JavaScript the first dictionary anyone
reaches for is an object, and an object answers for names nobody stored: `m["constructor"]` is
a function. The word was never counted, and a program that asked would be told it was. The
language's map answers for what was stored and for nothing else, on every host: Go's
`map[string]int`, the JVM's `HashMap`, JavaScript's `Map`, and on Windows the program's own
table, where a word is found by a **hash**, a number computed from its letters, so that two
equal words begin looking in the same place. `keys` are in the order on strings (chapter 10).

Nothing here needed a guard. A count starts at 1 and grows by one each time round, and the loop
goes round at most a hundred times, so `n + 1` is proven: what is read back from a map is
bounded by what was stored in it.

**Some history.** Hashing is Hans Peter Luhn's idea, in an IBM memorandum of January 1953, for
finding a word by arithmetic on its letters; Arnold Dumey printed it first, in 1956. The hash
here is Fowler, Noll and Vo's (1991), a multiplication and an exclusive or for each byte.

A hash table is fast only while its keys land in different places, and somebody who knows the
hash function can choose keys that do not. In December 2011 two researchers showed that a single
web request carrying a few hundred kilobytes of chosen form-field names would keep a server busy
for minutes, on PHP, Java, Python, Ruby and most of the rest at once, because every one of them
put the names into a hash table with a function anyone could read. The languages answered by
mixing a secret, chosen when the program starts, into the hash. On Go, Java and JavaScript the
map here is the host's own and has the host's defences. On Windows it is the table described
above, with a plain FNV, and a program that takes its keys from strangers should bound how many
it accepts, which `map(c)` makes it say anyway.

A key of any other kind is refused:

<!-- file docs/book/code/state/no-bool-key.oro -->
```go
export fn flags(b ∈ Bool) (Int) {
    var m := map(4)
    m[b] := 1
    len(m)
}
```

<!-- gen go docs/book/code/state/no-bool-key.oro -->
```
gen: state-flags: a map's key is an integer or a string, and this one's is Bool: a lookup needs a dictionary whose equality is the key's on every target, built for the two alone (maps.md §2, ADR 0189)
```

What maps do not do today, plainly:

- **Keys are integers and strings.** A key needs `==`, which every first-order value has, and on
  every host a dictionary that decides by it, which is built for those two. A pair, a record or
  a Boolean is no key yet.
- **A value is bounded by its loop, where the loop is.** Counted in one loop it needs no guard;
  a map handed to a function and stored into there is bounded by what that function says.

---

## 15.10 What is not here

- **A function captures a cell or a buffer only where its caller is predictable.** A `fn` bound
  to a name cannot write the block's `var`; one handed straight to a definition can write a cell
  (15.2) or a buffer (15.3), and one handed to a platform that promises the order of its calls a
  cell or a buffer (18.6). One handed to any platform may read a buffer (18.6). State is
  otherwise passed: a buffer is lent with `linear`, and a cell with `inout`. (A window
  procedure, a function Windows calls back with each message, keeps its state in a cell of the
  block around it. Chapter 19.)
- **No growing.** A buffer's length is fixed where it is made (§15.8). Appending to a table
  that grows is not in the language.
- **No global variables.** There is nowhere outside a block to put a `var`. Everything a
  function can change is in its parameter list.

That last one is the rule that makes a function's header honest. In a language with global
state, a call `f(x)` may change anything, and you have to read `f`, and everything `f` calls,
to know what. Here a function changes what it is lent and nothing else, and what it is lent
says `linear`.

---

## 15.11 What other languages do

| | a changeable variable | two names for one changeable table | may a function alter its caller's table? | when does a table stop changing? |
|---|---|---|---|---|
| Oroboros | `var`, and it is a notation for new names | refused | only one lent `linear` | when its scope ends |
| C, Go | every variable | allowed | yes, through a pointer or slice | never |
| Java, Python, JavaScript | every variable | allowed, and the default | yes, always | never (`final`/`const` protect the name, not the contents) |
| Rust | `let mut` | refused while one can write | only through `&mut`, which is exclusive | when no `mut` name is left |
| Haskell | none; state is threaded or put in `ST` | cannot arise | no | at once |
| Clojure | none; "transients" for building | refused for transients | no | when made `persistent!` |

Rust is the nearest relative for the fourth chapter running. Its rule is "any number of
readers, or exactly one writer, never both", checked by the *borrow checker*; `&mut` is this
chapter's `linear`, and the thing it refuses is §15.5's alias. Rust tracks this for every
value through the whole program, with lifetimes. Here the rule is narrower and needs no
annotations beyond the one word: a buffer has one name, in one scope, and then it is frozen.

Clojure's transients are the closest match for §15.4: build in place under one owner, then
freeze, and the freeze is free.

The idea that a buffer may be updated in place *because* nothing else can see it is from the
language Clean (1987), under the name *uniqueness*, and the theory behind the word `linear`
is the logic chapter 6 met: a thing that must be used exactly once.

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
- **A rule gathers, a buffer scatters.** Use a buffer when the data decides where to write.
- **A store's position must be inside the buffer**, proven as a read's is. One past the end
  is refused.
- **When its scope ends, a buffer is frozen into a table.** Freezing is free and final. A
  table, a parameter included, cannot be stored into. To change one, copy it into a new
  buffer.
- **A buffer has exactly one name while it can be written.** `d = b` is refused. That is why
  a value you hold never changes.
- **A function that writes a buffer takes it `linear`**: lent for the call, written in place,
  and returned. One buffer is not lent twice in one call.
- **For an unknown number of results, keep a buffer and a count**, and say what happens when
  it is full.
- **A map is a table with keys you choose, integers or strings.** `m[k] := v` stores, `m[k]` gives
  `'some(v)` or `'none`, `keys(m)` is the keys in ascending order.
- **`map(c)` holds at most `c` keys, and each store is proven to have room**: from a bound on
  the input, or under `len(m) < c`.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A table that grows.** A buffer's length and a map's capacity are fixed where they are made.
- **A map read at a key of any size** (§15.9): `m[k]` with `k ∈ Int` is refused as an operand
  above the word, though no such key can be in the map and the answer is `'none`.
- **A key that is neither an integer nor text**: a pair, a record, a table.
- **A number with a point in a cell, a buffer or a map** (chapter 9).
- **A borrow that a later call ends**, such as a lock held until an unlock, and a buffer handed
  to something that keeps it; chapter 19 has the one case built, a window's state.
- **Tasks.** Nothing here runs at the same time as anything else. Concurrency is designed, as
  processes that share nothing and send each other messages
  ([ADR 0081](../decisions/0081-concurrency-is-typed-processes.md)), and not built.

Deliberately not in the language: a global variable, and a second name for something that can
change.

The decisions behind the chapter, each with what was rejected: values do not change, and one
scoped buffer does ([ADR 0018](../decisions/0018-immutable-values-linear-buffers.md),
[0020](../decisions/0020-uniqueness-on-parameters.md)); local state is a scope and a cell is a
loop's variable
([0047](../decisions/0047-local-state-is-a-scope-and-a-cell-is-a-loop-variable.md),
[0054](../decisions/0054-let-and-local-are-one-scope.md)); a buffer and a map buffer, written in
program order ([0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md),
[0058](../decisions/0058-a-map-buffer-is-a-state-binder-holding-a-map.md), with
[storeorder-research.md](../storeorder-research.md)); a store owes its position
([0119](../decisions/0119-a-store-owes-its-tables-domain.md)); a map's capacity is a claim
([0121](../decisions/0121-a-maps-capacity-is-a-claim-on-its-len.md)); lending: `linear`,
`inout`, a part of a buffer, and what a call gives back
([0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md),
[0074](../decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md),
[0135](../decisions/0135-a-cell-parameter-is-the-mode-inout-not-the-set-cell.md),
[0140](../decisions/0140-a-lent-buffer-handed-back-is-a-primed-result.md),
[0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md)); a function that writes a cell
([0144](../decisions/0144-a-definition-applied-to-a-lambda-is-expanded-before-the-state-translation.md));
a conditional that writes ([0198](../decisions/0198-a-conditional-that-writes-is-a-join-point.md));
a table and a map held position by position, and a map keyed by text
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); the sort
([0173](../decisions/0173-a-sort-by-a-comparator-is-the-languages-and-stable.md)). The
specifications are [spec/local.md](../spec/local.md) and [spec/maps.md](../spec/maps.md).

---

Next: [chapter 16](16-failures.md), Failures. What a function says when it cannot do what it was asked.

# 20. Lending a buffer

While a buffer can be written it has exactly one name, so nobody else can be holding it when it
changes. This chapter is about that one name, the bug that has two names for one thing, and how a
function is given a buffer to write without a second name coming to exist: it is lent.

The examples are in [code/state/](code/state/). `go run docs/book/check.go docs/book/lending.md`
re-runs every block.

## 20.1 One name that writes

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
is this. [§18.2](state.md#what-a-cell-really-is) said `y = x` takes a value that then stays put, and that has to hold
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

## 20.2 Lending a buffer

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
which stays what it was when `b[j]` is overwritten on the next line: [§18.2](state.md#what-a-cell-really-is) again.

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

And `sort.by` sorts a table of anything ([§15.1](table-work.md#functions-over-tables)), since all it ever does with an element is move it and hand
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
may rely on it without looking. [Chapter 52](induction.md) reads that header, and has `sort.places`, which promises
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
program, so neither is a question about one. [Chapter 61](every-set.md) asks a set more than what it is a part of: whether it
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

Inside `mix`, `a` and `c` would be two names for one buffer: [§20.1](#one-name-that-writes)'s alias, arriving through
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

A function given beside the cell may read and write *another* cell, by [§18.2](state.md#what-a-cell-really-is)'s rule: its writes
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

This is also how a function that writes a cell carries a claim. [§18.2](state.md#what-a-cell-really-is)'s `twice` was handed a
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

A function with a header is a definition with a name the compiler gives it ([§6.5](refusals.md#a-header-carries-claims)), its claim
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

A single number may be lent at the edge too. Go has no place of this language to lend, so it gives
what the place held and is answered what is left in it, before the function's own answer:

<!-- file docs/book/code/state/step.oro -->
```oro
export fn step(n ∈ 0..9 inout, by ∈ 1..3) (Bool) {
    if n + by <= 9 { n := n + by; true } else { n := 0; false }
}
```

<!-- gen go docs/book/code/state/step.oro -->
```go
func StateStep(v0 int, v1 int) (int, bool) {
    if ((v0 + v1) <= 9) {
        return (v0 + v1), true
    }
    return 0, false
}
```

That is what `inout` means everywhere: a function from what was there to what is left. There is no
pointer in it, here or on any target.

## What to remember

- **A buffer is written through one name.** `d = b` is the contents at that moment, and reading
  `d` after a store is refused. That is why a value you hold never changes.
- **A function that writes a buffer takes it `inout`**: lent for the call, written in place,
  and returned. One buffer is not lent twice in one call.

## Exercises

1. Write `fill`, which is lent a buffer and writes one value at every position. Make a buffer of
   four zeros, fill it with 7, and print the sum of its first and last.

### Answers

<!-- file docs/book/code/state/ex-fill.oro -->
```oro
use io

fn fill(b ∈ Array(Int) inout, v ∈ 0..9) {
    loop i = 0 {
        i < len(b) -> { b[i] := v; again(i + 1) }
        else -> ()
    }
}

export fn main() {
    var b := array { 0 : _ ∈ 0..3 }
    fill(b, 7)
    io.print_int(b[0] + b[3])
}
```

<!-- run go docs/book/code/state/ex-fill.oro -->
```
14
```

`fill` answers nothing. What it did is in the buffer it was lent, which is `main`'s again when the
call is over.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#state).

Next: [chapter 21](maps.md), Maps: a table with keys you choose.

# 19. Buffers

A rule fills a table by saying what each position is. It cannot say "for each input, go and
change position such-and-such", and a great many algorithms are that. This chapter is about the
table that can: a cell that holds a table, written one position at a time, and frozen into an
ordinary table when it is done. Along the way: a way of finding primes that is twenty-two
centuries old.

The examples are in [code/state/](code/state/). `go run docs/book/check.go docs/book/buffers.md`
re-runs every block.

## 19.1 Building a table in place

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
kind: a buffer of flags is made of `false`, as [§19.3](#the-sieve)'s sieve will make its own, and a buffer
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

[Chapter 9](loop.md) said that a loop whose every value is known is run while compiling. A loop that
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

`histogram` is a definition, so it is checked where it is unfolded ([§28.6](staging.md#a-definition-is-unfolded-not-stored)), here at one table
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

A function may write a buffer as [§18.2](state.md#what-a-cell-really-is)'s `add` wrote a cell, and means the buffer as it is when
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

A buffer's elements may be tables ([§17.1](rows.md#lists-records-and-grids-from-tables)). What is stored is then a whole row. A single number inside a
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

## 19.2 Freezing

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

## 19.3 The sieve

[Chapter 9](loop.md) tested one number for primality by trial division. To find *all* the primes up to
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
took them on trust. [Chapter 47](induction.md) ends with this program and a proof of both.

## 19.4 A buffer and a count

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

## What to remember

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
- **For an unknown number of results, keep a buffer and a count**, and say what happens when
  it is full.

## Exercises

1. Write `doubled`, which takes a table and answers a table of the same length with every value
   twice as large, by filling a buffer.

### Answers

<!-- file docs/book/code/state/ex-doubled.oro -->
```oro
use io

fn doubled(t ∈ Array(0..1000)) (Array(Int)) {
    var b := array { 0 : _ ∈ 0..len(t)-1 }
    loop i = 0 {
        i < len(t) -> { b[i] := 2 * t[i]; again(i + 1) }
        else -> b
    }
}

export fn main() {
    d = doubled(array { 3, 9, 4 })
    io.print_int(d[0])
    io.print_int(d[1])
    io.print_int(d[2])
}
```

<!-- run go docs/book/code/state/ex-doubled.oro -->
```
6
18
8
```

The buffer has the table's length, so a position of the one is a position of the other, and the
loop's test proves both. A rule would say the same in one line, `array { 2 * t[i] : i ∈
0..len(t)-1 }`: a buffer is for when the data decides where to write.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#state).

Next: [chapter 20](lending.md), Lending a buffer.

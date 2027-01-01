# 15. Working with tables

[Chapter 14](tables.md) made a table and walked it. This chapter is about the functions a program
writes over tables, one function for tables of any kind, and the table every program meets
sooner or later: bytes.

The examples are in [code/tables/](code/tables/). `go run docs/book/check.go docs/book/table-work.md`
re-runs every block.

## 15.1 Functions over tables

Tables are values and functions take values, so the walks of this chapter can be written
once and named:

<!-- file docs/book/code/tables/library.oro -->
```oro
use io

fn total(t) { loop i = 0, s = 0 { i < len(t) -> again(i + 1, s + t[i]); else -> s } }

fn each(f, t) { array { f(t[i]) : i ∈ 0..len(t)-1 } }

fn reversed(t) { array { t[len(t) - 1 - i] : i ∈ 0..len(t)-1 } }

export fn main() {
    t = array { 3, 1, 4, 1, 5, 9, 2, 6 }
    io.print_int(total(t))
    io.print_int(total(each(fn(x) { x * x }, t)))
    io.print_int(total(each(fn(x) { if x % 2 == 0 { x } else { 0 } }, t)))
    r = reversed(t)
    io.print_int(r[0])
    io.print_int(r[7])
}
```

<!-- run go docs/book/code/tables/library.oro -->
```
31
173
12
6
3
```

`each(f, t)` is the table you get by applying `f` at every position of `t`: other languages
call it `map`. It takes a *function* as an argument ([chapter 28](staging.md)), and it is three lines of
ordinary code, not something built into the language. The sum of the squares is 173. The
third line sums only the even values, by turning the odd ones into 0.

All of it fuses. `total(each(fn(x) { x * x }, t))` runs as one loop with a multiplication in
it, and no function is called at run time: `each`, the little function passed to it, and
`total` were all run while compiling.

<!-- run browser docs/book/code/tables/library.oro -->
```
31
173
12
6
3
```

<!-- run windows docs/book/code/tables/library.oro -->
```
31
173
12
6
3
```

Two tables are equal when they have the same length and are equal at every position: chapter
5's diagonal once more, here for a function on `0..n-1`. So a law about tables can be run:

<!-- file docs/book/code/tables/twice.oro -->
```oro
use io

fn reversed(t) { array { t[len(t) - 1 - i] : i ∈ 0..len(t)-1 } }

fn yes(b ∈ Bool) (String) { if b { "equal" } else { "different" } }

export fn main() {
    t = array { 3, 1, 4, 1, 5 }
    io.print_line(yes(reversed(reversed(t)) == t))
    io.print_line(yes(reversed(t) == t))
    io.print_line(yes(reversed(array { 1, 2, 1 }) == array { 1, 2, 1 }))
}
```

<!-- run go docs/book/code/tables/twice.oro -->
```
equal
different
equal
```

<!-- run windows docs/book/code/tables/twice.oro -->
```
equal
different
equal
```

Reversing twice changes nothing, reversing once does here, and `1, 2, 1` reads the same both
ways. No reversed table is ever built: `reversed(t)` is a rule ([§43.5](becomes.md#a-rule-takes-no-memory)), and comparing a rule with a
table reads both at each position, so the comparison is one loop over `t`. Where two stored tables
are compared, each host's own comparison does it (Go's `slices.Equal`, the JVM's
`Arrays.equals`), and on a host with none, a loop written in the language.

Which of two tables comes first is the dictionary's rule on numbers: the first position where
they differ decides, and a table that runs out first comes first. `order.compare(a, b)`, from
the library's `order` module, says it as −1, 0 or 1:

<!-- file docs/book/code/tables/lex.oro -->
```oro
use io
use order

fn reversed(t) { array { t[len(t) - 1 - i] : i ∈ 0..len(t)-1 } }

export fn main() {
    t = array { 3, 1, 4, 1, 5 }
    io.print_int(order.compare(t, array { 3, 1, 5 }))
    io.print_int(order.compare(t, array { 3, 1 }))
    io.print_int(order.compare(reversed(t), t))
    io.print_int(order.compare(reversed(reversed(t)), t))
}
```

<!-- run go docs/book/code/tables/lex.oro -->
```
-1
1
1
0
```

<!-- run windows docs/book/code/tables/lex.oro -->
```
-1
1
1
0
```

`3, 1, 4, …` comes before `3, 1, 5` at the third position, and after `3, 1`, which runs out
first. `reversed(t)` starts with 5, so it comes after `t`. Reversing twice gives `t` back, and
`compare` says 0 exactly when `==` says equal. `order.compare` is ordinary code in the
language, a loop of `len`, `==` and `<`, the same on every platform, and measured faster than Go's
own `slices.Compare`. A rule is compared as it is read, so no reversed table is built here
either. [Chapter 8](text.md)'s order on strings is this one, applied to two strings' UTF-8 bytes.

### A table of prices

[Chapter 7](numbers.md)'s numbers with a point go into a table as integers do. A set for the elements says
how many places they have, and the first thing to try is a price with one place too many:

<!-- file docs/book/code/tables/no-price.oro -->
```oro
use io
use num

fn first(t ∈ Array(D(2, 0..1000))) (D(2, 0..1000)) where len(t) > 0 { t[0] }

export fn main() {
    io.print_line(num.decimal(first(array { 12.50, 3.995 }), 2))
}
```

<!-- gen go docs/book/code/tables/no-price.oro -->
```
oro: main, line 7: first's parameter `t[1]` is declared in D(2, 0..1000), and 3.995 is not in it
```

`D(2, 0..1000)` is the amounts with two places ([§7.5](numbers.md#rounding-a-grid-and-a-direction)), and 3.995 has three. The refusal names
the entry. With prices that are prices:

<!-- file docs/book/code/tables/prices.oro -->
```oro
use io
use num

fn total(t ∈ Array(D(2, 0..1000))) (D(2, 0..100000)) where len(t) <= 100 {
    loop i = 0, s = 0.00 {
        i >= len(t) -> s
        else        -> again(i + 1, s + t[i])
    }
}

export fn main() {
    prices = array { 12.50, 3.99, 0.25 }
    io.print_line(num.decimal(total(prices), 2))
    io.print_line(num.decimal(prices[1] * 2, 2))
}
```

<!-- run go docs/book/code/tables/prices.oro -->
```
16.74
7.98
```

<!-- run windows docs/book/code/tables/prices.oro -->
```
16.74
7.98
```

Nothing about the loop is new. `t[i]` is a number with a point, `s + t[i]` is exact, and the
sum is 16.74 and not 16.740000000000002.

[§40.1](doubles.md#how-a-machine-holds-12-50) said how one such number is held: as a whole number of hundredths, the hundred known to
the compiler and written nowhere. **A table of them is a table of those whole numbers, and the
whole table has one denominator.** Here is `total` as an entry point, with a second function
that halves a table of integers:

<!-- file docs/book/code/tables/prices-gen.oro -->
```oro
export fn total(t ∈ Array(D(2, 0..1000))) (D(2, 0..100000)) where len(t) <= 100 {
    loop i = 0, s = 0.00 {
        i >= len(t) -> s
        else        -> again(i + 1, s + t[i])
    }
}

export fn halves(t ∈ Array(0..1000)) (Array(D(1, 0..500))) {
    array { t[i] ÷ 2 : i ∈ 0..len(t) - 1 }
}
```

<!-- gen go docs/book/code/tables/prices-gen.oro -->
```go
func TablesHalves(v0 []uint16) []uint16 {
    var n2 int = len(v0)
    v2 := make([]uint16, n2)
    for v3 := 0; v3 < n2; v3++ {
        var e2 int
        e2 = (int(v0[v3]) * 5)
        v2[v3] = uint16(e2)
    }
    return v2
}
…
func TablesTotal(v0 []uint32) int {
    var v8 int = 0
    var v9 int = 0
    for ; ; v8 = (v8 + 1) {
        if (v8 >= len(v0)) {
            break
        }
        v9 = (v9 + int(v0[v8]))
        continue
    }
    return v9
}
```

`TablesTotal` takes a `[]uint32`, the prices in cents, and adds integers. No entry carries its
denominator, and no division is anywhere. `TablesHalves` is odder at first sight: to halve, it
multiplies by 5. Its answer is declared in tenths, so 7 ÷ 2, which is 3.5, is held as 35, and
35 is 7 × 5.

One denominator for the whole table is a rule, and it can be broken. Two tables on different
grids cannot be one table:

<!-- file docs/book/code/tables/no-grids.oro -->
```oro
export fn first(cheap ∈ Bool, a ∈ Array(D(2, 0..1000)), b ∈ Array(D(3, 0..1000))) (D(3, 0..1000))
    where len(a) > 0 && len(b) > 0 {
    t = if cheap { a } else { b }
    t[0]
}
```

<!-- gen go docs/book/code/tables/no-grids.oro -->
```
oro: first, line 3: a table of numbers is declared on the grid 10⁻²ℤ, and what is stored in it is on 10⁻³ℤ: round it there (ADR 0318)
```

`t` is `a` or `b`, one in hundredths and the other in thousandths. Two single numbers could meet
here, since the compiler would multiply the coarser one by ten. A table cannot be multiplied
without making a copy of it, which nobody wrote, so the program is refused, and the words `round
it there` say what to write: a rule that rounds each entry onto the other grid, `array {
round(D(3, 0..1000), a[i]) : i ∈ 0..len(a) - 1 }`.

Doubles go into a table too, and so does C's `float` ([§40.2](doubles.md#doubles)):

<!-- file docs/book/code/tables/readings.oro -->
```oro
use num

set Reading = set { x ∈ F64 : -1000 <= x && x <= 1000 }

export fn mean(t ∈ Array(Reading)) (F64) where len(t) > 0 && len(t) <= 1000 {
    loop i = 0, s = round(F64, 0) {
        i >= len(t) -> round(F64, s ÷ len(t))
        else        -> again(i + 1, round(F64, s + t[i]))
    }
}

export fn third(t ∈ Array(num.F32)) (num.F32) where len(t) > 2 { t[2] }
```

<!-- gen go docs/book/code/tables/readings.oro -->
```go
func TablesMean(v0 []float64) float64 {
    var v11 int = 0
    var v12 float64 = 0.0
    var v10 float64
    for ; ; v11 = (v11 + 1) {
        if (v11 >= len(v0)) {
            v10 = (v12 / (float64(len(v0))))
            break
        }
        v12 = (v12 + v0[v11])
        continue
    }
    return (v10 + 0.0)
}
```

A table of doubles is Go's `[]float64`, and the loop is the one a Go programmer writes. The set
`Reading` is there for [§40.2](doubles.md#doubles)'s reason: a sum of a thousand doubles must be proven not to
overflow, and a thousand readings of at most a thousand cannot.

On Go a table of `num.F32` is a `[]float64` as well. On Windows it is what C calls an array of
`float`, four bytes an entry, and each one is widened to a double as it is read:

<!-- gen windows docs/book/code/tables/readings.oro -->
```llvm
  %.f3 = load float, ptr %.e2
  %v6 = fpext float %.f3 to double
```

So a table of a million floats takes four megabytes there and not eight, and it can be handed to a
C function that asks for a `float *` as it stands. [Chapter 63](c.md) does that.

### One function for any kind of table

`total` and `each` above have no header. They are checked where they are called, and promise
nothing. To say what one asks and gives, its header needs a set for the elements, and `last` is
to work on any:

<!-- file docs/book/code/tables/no-last.oro -->
```oro
use io

fn last(t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

export fn main() { io.print_int(last(array { 3, 1, 4 })) }
```

<!-- gen go docs/book/code/tables/no-last.oro -->
```
oro: last: its header's parameter t names S, which is no set: not one of the language's and not declared by target go (spec/typevalues.md §1a, ADR 0073). Declare it, import the module that does, or correct the name
```

`S` is no set the program has. So the function is given one, as it is given its table:

<!-- file docs/book/code/tables/of-any.oro -->
```oro
use io

fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

fn count(S, t ∈ Array(S), x ∈ S) (Nat) {
    loop i = 0, n = 0 {
        i >= len(t) -> n
        t[i] == x   -> again(i + 1, n + 1)
        else        -> again(i + 1, n)
    }
}

export fn main() {
    io.print_int(last(Int, array { 3, 1, 4 }))
    io.print_line(last(array { "one", "two" }))
    io.print_int(count(array { "a", "b", "a" }, "a"))
}
```

<!-- run go docs/book/code/tables/of-any.oro -->
```
4
two
2
```

<!-- run windows docs/book/code/tables/of-any.oro -->
```
4
two
2
```

A parameter with no set of its own, which the header uses as one, *is* a set. `last(Int, …)` is
`last` with `Int` wherever it says `S`, a function like any other: what it asks is owed at the
call, and what it promises is proven once. `last` for `Int` and `last` for `String` are two
functions, each made because something calls it.

The second call leaves the set out. The compiler sees a table of strings, so `S` is `String`.
What it finds is always the whole kind, `Int` and never `0..9`, even where every number in the
table is a digit. To claim more, write the set, and then it is owed:

<!-- file docs/book/code/tables/no-digit.oro -->
```oro
use io

fn beside(S, t ∈ Array(S), x ∈ S) (Array(S)) { alloc(array { if i < len(t) { t[i] } else { x } : i ∈ 0..len(t) }) }

export fn main() {
    t = beside(0..9, array { 3, 1 }, 12)
    io.print_int(t[2])
}
```

<!-- gen go docs/book/code/tables/no-digit.oro -->
```
oro: main, line 6: beside(0..9)'s parameter x is declared in 0..9, and a call passes 12
```

And one `S` is one set. A count of the number 1 in a table of strings is a slip:

<!-- file docs/book/code/tables/no-two-kinds.oro -->
```oro
use io

fn count(S, t ∈ Array(S), x ∈ S) (Nat) { loop i = 0, n = 0 { i >= len(t) -> n; else -> again(i + 1, if t[i] == x { n + 1 } else { n }) } }

export fn main() { io.print_int(count(array { "a", "b" }, 1)) }
```

<!-- gen go docs/book/code/tables/no-two-kinds.oro -->
```
oro: main, line 5: S is left out of this call, and it is String by t and Int by x: no one set is both
```

The set need not be written with numbers, either. `order` below holds places in `names`, and
the set of those is `0..len(names) - 1`:

<!-- file docs/book/code/tables/no-place.oro -->
```oro
use io

fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

export fn main() {
    names = array { "Ada", "Grace", "Edsger" }
    order = array { 2, 0, 3 }                     // places in names, one of them wrong
    io.print_int(last(0..len(names) - 1, order))
}
```

<!-- gen go docs/book/code/tables/no-place.oro -->
```
oro: main, line 8: last(0..2)'s parameter t is in Array(0..2), and is given a value outside it: the entry at index 2 is 3
```

There are three names, so the places are 0, 1 and 2, and the third entry of `order` is no place.
With a table of places the call stands, and what `last` answers is a place, so `names[place]`
needs no test:

<!-- file docs/book/code/tables/place.oro -->
```oro
use io

fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

export fn main() {
    names = array { "Ada", "Grace", "Edsger" }
    order = array { 2, 0, 1 }                     // places in names
    place = last(0..len(names) - 1, order)
    io.print_int(place)
    io.print_line(names[place])
}
```

<!-- run go docs/book/code/tables/place.oro -->
```
1
Grace
```

Here the compiler knew `len(names)`. Where a table arrives when the program runs, its length is
known only then, and `0..len(names) - 1` is still a set that may be given. What the caller owes
is the same, that every entry is in it, and saying *that* of a table whose entries are not known
takes a claim about all of them, which is [chapter 46](proofs.md)'s ([§51.1](type-set.md#a-type-is-a-set)).

A set is given to a function only while compiling. An `export` cannot ask for one, since no
program in another language has a set to give.

**Where it comes from.** In August 1967 Christopher Strachey gave a course of lectures at a summer
school in Copenhagen, and in them he told two things apart that had gone under one name. A function
such as `+`, which does one thing to integers and another to decimals, he called *ad hoc*
polymorphic. A function such as `last`, which does the same thing whatever the elements are, he
called *parametric*: its kind of element is a parameter. The notes were passed from hand to hand
for thirty years before they were printed, and the two words are still the ones in use.

Languages then split on how to build it. ML worked the set out by itself and kept one piece of code
for every kind, each value in a box of the same size. C++ and later Rust make a new copy of the
function for each kind it is used at, as here, and pay for it in the size of the program and the
time to compile. Java added it in 2004 by checking the kinds and then forgetting them. Go went
without for its first twelve years, on the argument that every way of doing it cost either the
programmer, the compiler or the running program something, and added it in March 2022.

Here the set is an ordinary parameter, written first, and it need not be a kind: `last(0..9, t)` is
as good a call as `last(Int, t)`. That is what the others do not have. In those languages the thing
in the brackets is a type, and a type cannot say "a digit".

## 15.2 Bytes are a table

[Chapter 8](text.md) said: text a program must examine is handled as bytes, and becomes a `String` at
the end. Bytes are a table of numbers from 0 to 255, and everything in this chapter applies.

<!-- file docs/book/code/tables/bytes.oro -->
```oro
use io

fn count(b, x) {
    loop i = 0, n = 0 {
        i >= len(b) -> n
        b[i] == x -> again(i + 1, n + 1)
        else -> again(i + 1, n)
    }
}

export fn main() {
    text = array { 104, 101, 108, 108, 111 }
    io.print_line(utf8_decode(text))
    io.print_int(len(text))
    io.print_int(count(text, 108))
    io.print_line(ascii(text, 1, 3))
}
```

<!-- run go docs/book/code/tables/bytes.oro -->
```
hello
5
2
ell
```

There are the things a `String` would not do. A length: five bytes. A count: two `l`s (108).
A piece: `ascii(text, 1, 3)` is three bytes from position 1. Comparison is `==` on numbers.
They are all definite, because a byte table has no question of encoding left in it: its
length is its number of bytes, on every target.

A piece is also `utf8_decode(text[1:4])`, the segment's bytes as text. [Chapter 8](text.md)'s `utf8_decode`
needs bytes that are valid UTF-8, and here nothing was tested: the compiler knows every byte of
`text` is below 128, and a byte below 128 is a whole character by itself, so any bytes below 128
are valid UTF-8, a segment's or a rule's:

<!-- file docs/book/code/tables/ascii-text.oro -->
```oro
use io

export fn main() {
    text = array { 104, 101, 108, 108, 111 }
    io.print_line(utf8_decode(text[1:4]))
    io.print_line(utf8_decode(array { 97 + k : k ∈ 0..5 }))
}
```

<!-- run go docs/book/code/tables/ascii-text.oro -->
```
ell
abcdef
```

The rule's bytes are `97 + k` for `k` from 0 to 5, so 97 to 102, all below 128. A rule that
could reach 128, `array { 120 + k : k ∈ 0..9 }`, is refused there, as an unchecked byte from a
file is: it may be the start of a longer character.

<!-- file docs/book/code/tables/word.oro -->
```oro
export fn first_space(b ∈ Array(0..255)) (Int) {
    loop i = 0 {
        i >= len(b) -> i
        b[i] == 32 -> i
        else -> again(i + 1)
    }
}
```

<!-- gen go docs/book/code/tables/word.oro -->
```go
func TablesFirstSpace(v0 []byte) int {
    var v3 int = 0
    for ; ; v3 = (v3 + 1) {
        if (v3 >= len(v0)) {
            break
        }
        if (int(v0[v3]) == 32) {
            break
        }
        continue
    }
    return v3
}
```

`Array(0..255)` is Go's `[]byte`, and this loop is how every tokenizer, parser and word
counter begins: walk the bytes until one is a space (32).

---

### A whole message

[Chapter 8](text.md) enciphered Caesar's letters one at a time, because a program cannot walk along a
string. It can walk along bytes. Here is the cipher for a whole message, any shift:

<!-- file docs/book/code/tables/caesar.oro -->
```oro
use io

fn shift(c ∈ 0..127, k ∈ 0..25) (0..127) {
    case {
        65 <= c && c <= 90  -> 65 + (c - 65 + k) % 26
        97 <= c && c <= 122 -> 97 + (c - 97 + k) % 26
        else                -> c
    }
}

fn caesar(message ∈ Array(0..127), k ∈ 0..25) (String) {
    coded = alloc(array { shift(message[i], k) : i ∈ 0..len(message)-1 })
    ascii(coded, 0, len(coded))
}

export fn main() {
    // "Veni, vidi, vici"
    plain = array { 86, 101, 110, 105, 44, 32, 118, 105, 100, 105, 44, 32, 118, 105, 99, 105 }
    io.print_line(caesar(plain, 3))
    io.print_line(caesar(plain, 13))
    io.print_line(caesar(plain, 0))
}
```

<!-- run go docs/book/code/tables/caesar.oro -->
```
Yhql, ylgl, ylfl
Irav, ivqv, ivpv
Veni, vidi, vici
```

<!-- run windows docs/book/code/tables/caesar.oro -->
```
Yhql, ylgl, ylfl
Irav, ivqv, ivpv
Veni, vidi, vici
```

The coded message is a table by a rule, one `shift` per position, stored with `alloc` because
`ascii` needs real bytes to make text from. Capitals and small letters each go round their own
alphabet, and the commas and spaces fall to the last arm and pass through. A shift of 13 is
[chapter 1](tour.md)'s ROT13, and a shift of 0 is the proof that nothing else was changed. `ascii` asks that
every byte be below 128 ([chapter 8](text.md)), and `shift`'s result set, `(0..127)`, is what tells it so.

### Bytes in a tag

A web server answers a request with a page, or with a number that says why there is no page,
404 being the one everybody has met. A page is bytes, so the answer is a variant with a table
in one of its cases. [Chapter 11](data.md)'s tags carried a number or a pair, and a tag carries a table
the same way. What the table holds is part of the set, and is owed like any claim:

<!-- file docs/book/code/tables/no-reply.oro -->
```oro
use io

set Reply = 'body(Array(0..255)) ∪ 'status(100..599) ∪ 'silence

// how many bytes the reply puts on the wire
fn size(r ∈ Reply) (Nat) {
    case r {
        'body(b) -> len(b)
        'status(_) -> 3
        'silence -> 0
    }
}

fn first(r ∈ Reply) (0..599) {
    case r {
        'body(b) -> if len(b) > 0 { b[0] } else { 0 }
        'status(c) -> c
        'silence -> 0
    }
}

export fn main() {
    r = 'body(array { 72, 305, 33 })
    io.print_int(size(r))
    io.print_int(first(r))
    io.print_int(first('status(404)))
}
```

<!-- gen go docs/book/code/tables/no-reply.oro -->
```
oro: main, line 24: what `'body` carries in size's parameter r is in Array(0..255), and is given a value outside it: the entry at index 1 is 305
```

305 is not a byte, and the message says where it is: entries are counted from 1, as written.
With `105` in its place:

<!-- file docs/book/code/tables/reply.oro -->
```oro
use io

set Reply = 'body(Array(0..255)) ∪ 'status(100..599) ∪ 'silence

// how many bytes the reply puts on the wire
fn size(r ∈ Reply) (Nat) {
    case r {
        'body(b) -> len(b)
        'status(_) -> 3
        'silence -> 0
    }
}

fn first(r ∈ Reply) (0..599) {
    case r {
        'body(b) -> if len(b) > 0 { b[0] } else { 0 }
        'status(c) -> c
        'silence -> 0
    }
}

export fn main() {
    r = 'body(array { 72, 105, 33 })
    io.print_int(size(r))
    io.print_int(first(r))
    io.print_int(first('status(404)))
}
```

<!-- run go docs/book/code/tables/reply.oro -->
```
3
72
404
```

In the `'body(b)` arm `b` is the table, with everything a table has: `len(b)`, `b[0]` where the
position is proven, and its elements known to be bytes, which is what proves `first`'s
`0..599`.

What does carrying a table cost? Give the choice to the run and read the Go:

<!-- file docs/book/code/tables/reply-edge.oro -->
```oro
set Reply = 'body(Array(0..255)) ∪ 'status(100..599) ∪ 'silence

fn first(r ∈ Reply) (0..599) {
    case r {
        'body(b) -> if len(b) > 0 { b[0] } else { 0 }
        'status(c) -> c
        'silence -> 0
    }
}

export fn answer(page ∈ Array(0..255), found ∈ Bool) (0..599) {
    first(if found { 'body(page) } else { 'status(404) })
}
```

<!-- gen go docs/book/code/tables/reply-edge.oro -->
```go
func TablesAnswer(v0 []byte, v1 bool) int {
    var v2 []byte
    var v3 int
    if v1 {
        v2, v3 = v0, 0
    } else {
        v2, v3 = nil, 404
    }
    var v9 int
    if v1 {
        var v13 int
        if (len(v2) > 0) {
            v13 = int(v2[0])
        } else {
            v13 = 0
        }
        v9 = v13
    } else {
        v9 = v3
    }
    return v9
}
```

The reply is two local variables, a slice for the body and an integer for the status, and the
tag is `found` itself. `v2 = v0` names the page; no byte of it is copied, and where there is
no page the slot holds `nil`. This is [§14.6](tables.md#part-of-a-table)'s lesson once more: a table handed on is a name
for the same bytes.

## What to remember

- **A header may be given its set**: `fn last(S, t ∈ Array(S)) (S)` works on tables of anything.
  A call may leave the set out, and it is then the whole kind of what is given.
- **A table of numbers with a point is a table of whole numbers over one denominator**, the
  set's: `Array(D(2, 0..1000))` is cents. Two tables on different grids are not one table.
  `Array(F64)` is a table of doubles, and `Array(num.F32)` takes four bytes an entry on Windows.
- **The set a function is given may end at a length**, `last(0..len(names) - 1, order)`: the
  answer is then a place in `names`.
- **Bytes are `Array(0..255)`**, and text a program examines is handled as bytes.
- **A tag carries a table**, `'body(Array(0..255))`: what the table holds is owed where the
  value is said to be in the variant, and nothing is copied.
- **A table's elements may be a variant**, `Array(Step)`, its cases carrying what they like. Each
  entry owes what its tag carries.

## Exercises

1. Write `count_of`, how often a byte stands in a table of bytes.
2. Write `all_below`, whether every value of a table is below a limit. It can answer as soon as
   it meets one that is not.

### Answers

<!-- file docs/book/code/tables/ex-count.oro -->
```oro
use io

fn count_of(t ∈ Array(0..255), x ∈ 0..255) (Int) where len(t) <= 10^6 {
    loop i = 0, c = 0 {
        i >= len(t) -> c
        t[i] == x -> again(i + 1, c + 1)
        else -> again(i + 1, c)
    }
}

export fn main() {
    io.print_int(count_of(array { 1, 2, 1, 3, 1 }, 1))
    io.print_int(count_of(array { 1, 2, 1, 3, 1 }, 7))
}
```

<!-- run go docs/book/code/tables/ex-count.oro -->
```
3
0
```

<!-- file docs/book/code/tables/ex-all-below.oro -->
```oro
use io

fn all_below(t ∈ Array(0..1000), limit ∈ 0..1001) (Bool) {
    loop i = 0 {
        i >= len(t) -> true
        t[i] >= limit -> false
        else -> again(i + 1)
    }
}

fn word(b) { if b { "yes" } else { "no" } }

export fn main() {
    io.print_line(word(all_below(array { 3, 9, 4 }, 10)))
    io.print_line(word(all_below(array { 3, 9, 4 }, 9)))
}
```

<!-- run go docs/book/code/tables/ex-all-below.oro -->
```
yes
no
```

The second arm leaves the loop at the first value that is not below the limit. Every value of an
empty table is below any limit, and the first arm says so.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tables).

Next: [chapter 16](search.md), Searching a table.

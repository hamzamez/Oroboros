# 14. Tables

A tuple holds a few values, and you know how many when you write the program. Real data comes
in quantities nobody knows in advance: the bytes of a file, the lines of a report, a million
measurements. [Chapter 9](loop.md) gave the way to *do* something many times. This chapter gives the
thing to do it *to*.

Every language has this, under the name array, list, slice or vector. And in most of them it
is the single largest source of serious bugs there has ever been: reading or writing a
position that is not there. So the question of this chapter is: **how does a program hold
many values of one kind, and how does it know that a position exists before it looks?**

The answer is three sentences.

> **A table is a function on the positions 0, 1, …, len − 1.** `t[i]` is its value at `i`,
> and `len(t)` is how many positions it has.
>
> **A table is written two ways: by listing its values, or by giving a rule for position
> `i`.** A rule takes no memory until something needs it stored.
>
> **`t[i]` compiles only where `i` is proven to be a position of `t`.** Nothing is checked
> when the program runs. (Unless you ask: `-checked` makes a test of what was not proven, [§6.6](refusals.md#three-ways-to-clear-a-refusal).)

Along the way: why counting starts at zero, and the bug that leaked the internet's passwords in
2014. The three chapters after this one work with tables, search them, and build lists and grids
of them.

The examples are in [code/tables/](code/tables/). `go run docs/book/check.go
docs/book/tables.md` re-runs every block.


## 14.1 Many values of one kind

<!-- file docs/book/code/tables/first.oro -->
```oro
use io

export fn main() {
    primes = array { 2, 3, 5, 7, 11 }
    io.print_int(primes[0])
    io.print_int(primes[4])
    io.print_int(len(primes))

    days = array { "mon", "tue", "wed", "thu", "fri", "sat", "sun" }
    io.print_line(days[1])
    io.print_line(days[len(days) - 1])

    io.print_int(len(array { }))
}
```

<!-- run go docs/book/code/tables/first.oro -->
```
2
11
5
tue
sun
0
```

**`array { 2, 3, 5, 7, 11 }` is a table**: five values in a row. ([Chapter 8](text.md) used one to write
bytes down, with a promise to explain.) **`primes[0]`** is the value at position 0, and
**`len(primes)`** is the number of positions, 5.

The positions are numbered **from 0**. The first value is `primes[0]` and the last is
`primes[4]`, which is `primes[len(primes) - 1]`. With five values, 5 itself is not a
position.

Counting from zero trips everyone once. The reason for it is that a position is a
*distance from the start*: the first value is zero steps in. It makes the arithmetic of
this chapter come out clean: the positions of a table of length n are exactly the numbers
`i` with `0 <= i < n`, there are `n` of them, and a table split at position `k` has `k`
values before the split. With counting from one, each of those sentences needs a "+ 1"
somewhere, and a forgotten "+ 1" is a bug.

All the values of a table are of one kind: integers, or strings, or booleans. That is the
difference from a tuple, which has a fixed number of parts of any kinds. An empty table,
`array { }`, has length 0 and no positions at all.

A table is a value like any other. It never changes ([chapter 18](state.md) is about the things that
do), so it can be passed around and shared freely.

### A table is a function

`days[1]` looks like a function call with square brackets, and that is what it is. A table
*is* a function: give it a position, it gives you the value there. It differs from an
ordinary function in one respect. An ordinary function is defined for every argument of its
set. A table is defined only on the positions 0 to len − 1.

So a table can be applied the way a function is, with parentheses, and the answer is the same:

<!-- file docs/book/code/tables/apply.oro -->
```oro
use io

export fn main() {
    primes = array { 2, 3, 5, 7, 11 }
    io.print_int(primes[2])
    io.print_int(primes(2))
}
```

<!-- run go docs/book/code/tables/apply.oro -->
```
5
5
```

Write the brackets: they tell a reader that the thing is a table. But the compiler thinks of
both as one, and when it quotes a claim about a table back to you in a refusal, it may write
`p(i)` where your program said `p[i]`.

The classic use is a function too awkward to compute, written out as its list of answers:

<!-- file docs/book/code/tables/month.oro -->
```oro
export fn days_in(month ∈ 1..12) (28..31) {
    array { 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31 }[month - 1]
}
```

<!-- gen go docs/book/code/tables/month.oro -->
```go
func TablesDaysIn(v0 int) int {
    v3 := oroTablestbl4471b1b48894c63f___byte[:]
    return int(v3[(v0 - 1)])
}
```

There is no formula for the days in a month, so the function is a lookup. Three things were
proven here, all while compiling:

- `month - 1` is in 0..11, and the table has 12 positions, so the lookup is inside.
- Every value in the table is between 28 and 31, so the result's claim `(28..31)` holds.
- Every value fits in a byte, so Go was given a `[12]byte`: twelve bytes, not twelve words. (The name before `[:]`
  is that array, a variable of the Go file, and `[:]` is all of it, as Go writes a table.)

## 14.2 A position must be proven

Ask for a position that is not there:

<!-- file docs/book/code/tables/no-outside.oro -->
```oro
use io

export fn main() {
    primes = array { 2, 3, 5, 7, 11 }
    io.print_int(primes[5])
}
```

<!-- build go docs/book/code/tables/no-outside.oro -->
```
oro: main, line 5: array { 2, 3, 5, 7, 11 }[5] is an indexing, and its index is outside it
```

The message says it the way this chapter does: a table is a function with a finite domain,
and `primes[5]` is that function applied outside its domain. It is the same kind of mistake
as dividing by zero ([chapter 5](integers.md)), and it is treated the same way: the program is refused.

What do other languages do with `primes[5]`?

| | reading past the end |
|---|---|
| Go | stops the program with a panic |
| Java, Python | throw an exception |
| JavaScript | gives `undefined`, and carries on |
| C, C++ | reads whatever is in memory after the table, and carries on |

The last row is the famous one. In 2014 a bug called Heartbleed was found in the software
that secures most of the web. A client could say "here are 5 bytes, send them back, and by
the way their length is 65535". The server copied 65535 bytes starting at those 5, and so
handed over whatever was next to them in its memory: passwords, private keys. One missing
comparison of an index against a length. The first internet worm, in 1988, spread through
the same mistake in the other direction, *writing* past the end of a table.

Go and Java are safe because they check every access as the program runs. That works, and
it costs a comparison on every read. Here the comparison is done once, by the compiler, and
the program that runs contains none.

So how do you prove a position?

<!-- file docs/book/code/tables/no-at.oro -->
```oro
export fn at(t ∈ Array(Int), i ∈ Int) (Int) { t[i] }
```

<!-- gen go docs/book/code/tables/no-at.oro -->
```
oro: at, line 1: t[i] is an indexing, and 0 <= i does not follow
```

`Array(Int)` is the set of tables of integers, of any length and of integers of any size: at an
export Go hands over its own, a `[]*big.Int`, as it hands a single `Int` over as a `*big.Int`
([chapter 5](integers.md)). A table of words says so, `Array(0..10^6)`. With `t` any table and `i` any
integer, nothing is known, and the function is refused. There are three ways to supply what
is missing, and they are [chapter 5](integers.md)'s three ways.

<!-- file docs/book/code/tables/at.oro -->
```oro
export fn promised(t ∈ Array(Int), i ∈ Int) (Int) where 0 <= i && i < len(t) { t[i] }

export fn tested(t ∈ Array(Int), i ∈ Int) (Int) {
    if 0 <= i && i < len(t) { t[i] } else { 0 }
}

export fn maybe(t ∈ Array(Int), i ∈ Int) (Int) {
    found = if 0 <= i && i < len(t) { 'some(t[i]) } else { 'none }
    case found { 'some(v) -> v; 'none -> -1 }
}

export fn first(t ∈ Array(Int)) (Int) where len(t) > 0 { t[0] }

export fn last(t ∈ Array(Int)) (Int) where len(t) > 0 { t[len(t) - 1] }
```

<!-- gen go docs/book/code/tables/at.oro -->
```go
func TablesFirst(v0 []*big.Int) *big.Int {
    return v0[0]
}

func TablesLast(v0 []*big.Int) *big.Int {
    return v0[(len(v0) - 1)]
}

func TablesMaybe(v0 []*big.Int, v1 *big.Int) *big.Int {
    v3 := (big.NewInt(int64(0)))
    if ((v3.Cmp(v1) <= 0) && (v1.Cmp((big.NewInt(int64(len(v0))))) < 0)) {
        return v0[(int(v1.Int64()))]
    }
    return new(big.Int).Set(oroTablesBig1)
}

func TablesPromised(v0 []*big.Int, v1 int) *big.Int {
    return v0[v1]
}
…
```

- **`promised` puts the condition in its header**, with `where`. The caller must prove it,
  and the body may then assume it. The Go is one line, and `i` is an `int`: a length is at most
  the largest table the target holds, so `i < len(t)` keeps `i` inside the word.
- **`tested` tests.** Inside the `if`, the condition is a fact. The test is in the Go,
  because you wrote it and it does something: it decides what to return.
- **`maybe` answers "something or nothing"** ([chapter 11](data.md)), which is the honest result of a
  lookup that can fail. In the Go no variant is left: its `case` is taken apart inside the test
  that chose it ([chapter 11](data.md) [§32.2](becomes.md#what-a-variant-becomes)), and the element is returned where it is read. Its
  `i ∈ Int` is any integer, since nothing in the header bounds it, so Go hands over a
  `*big.Int`: the test compares one, and inside it `i` is proven a valid position and comes back
  into an `int` to index. `tested` is the same. An index is a word; `i ∈ -2^63..2^63-1` would
  have said so.
- **`first` and `last`** show that even position 0 is not free: an empty table has no first
  value.

<!-- file docs/book/code/tables/no-first.oro -->
```oro
export fn first(t ∈ Array(Int)) (Int) { t[0] }
```

<!-- gen go docs/book/code/tables/no-first.oro -->
```
oro: first, line 1: t[0] is an indexing, and 0 < len(t) does not follow
  false at: len(t) = 0
```

Half of the "impossible" crashes in everyday software are this one: taking the first element
of a list that turned out to be empty.

## 14.3 Walking a table

[Chapter 9](loop.md)'s loop, with a table in it:

<!-- file docs/book/code/tables/total.oro -->
```oro
export fn total(t ∈ Array(0..1000)) (Int) where len(t) <= 10^6 {
    loop i = 0, s = 0 {
        i < len(t) -> again(i + 1, s + t[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/total.oro -->
```go
func TablesTotal(v0 []uint16) int {
    var v7 int = 0
    var v8 int = 0
    for ; ; v7 = (v7 + 1) {
        if (v7 < len(v0)) {
            v8 = (v8 + int(v0[v7]))
            continue
        }
        break
    }
    return v8
}
```

`i` starts at 0 and steps by 1 while `i < len(t)`. Inside the arm, then, `0 <= i` (it started
at 0 and only went up) and `i < len(t)` (the guard just said so). That is exactly the
condition for `t[i]`. **The loop's own test is the proof**, and no other test is needed or
emitted. This is why the idiom "for i from 0 while i < len" is worth learning by heart.

Get the test wrong by one character:

<!-- file docs/book/code/tables/no-off-by-one.oro -->
```oro
export fn total(t ∈ Array(0..1000)) (Int) where len(t) <= 10^6 {
    loop i = 0, s = 0 {
        i <= len(t) -> again(i + 1, s + t[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/no-off-by-one.oro -->
```
oro: total, line 3: t[i] is an indexing, and i < len(t) does not follow
  known: len(t) <= 1000000, 0 <= i, i <= 1000000, i <= len(t)
  false at: t = array { 2, 1, 1000 }, i = 3
```

`<=` lets `i` reach `len(t)`, one past the end. This is the **off-by-one error**, the most
common bug there is in loops over tables, and Heartbleed's whole family. Here it is a
message at compile time that names the access.

Two more things in the header are doing work.

**`Array(0..1000)`** says every value in the table is between 0 and 1000. A table's set
includes the set of its elements, and `t[i]` is known to be in it. It also chose the storage:
Go got `[]uint16`, two bytes per value. (You did not ask for 16 bits. You said what the
values are, and the compiler picked the smallest thing that holds them, as in [chapter 5](integers.md).)

**`where len(t) <= 10^6`** is [chapter 9](loop.md)'s lesson about sums. Leave it out, and see what it
bought:

<!-- file docs/book/code/tables/no-long.oro -->
```oro
export fn total(t ∈ Array(0..1000)) (Int) {
    loop i = 0, s = 0 {
        i < len(t) -> again(i + 1, s + t[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/no-long.oro -->
```go
note: total: 2 operation(s) in arbitrary precision
…
        if (v8 < len(v0)) {
            v21l, v21c := bits.Add64(v10, uint64(int(v0[v8])), 0)
            v21h := v21c
            v24 := int(v9)
            v26 := int(v21h)
            v27 := (v24 + v26)
            v9, v10 = uint64(v27), v21l
            continue
        }
…
    return (new(big.Int).Add((new(big.Int).Mul((big.NewInt(int64(((int(v9) * 4294967296) + v51)))), v62)), (big.NewInt(int64((int(v10) & 4294967295))))))
}
```

A table could in principle have 2⁶³ − 1 positions, and that many values of up to 1000 do
not fit in a word: the sum can reach 1000 · (2⁶³ − 1), about 2⁷³. It does fit in two words, the
double word of [chapter 5](integers.md), so the loop carries `s` as two of them, `v9` the high one and `v10` the low,
and each step is an addition with its carry, the carry then added to the high word. The result is claimed `Int`, every integer, so at the end
the sum becomes Go's `*big.Int` once, from its digits: the *2 operations in arbitrary precision*
the note counts are that last multiplication and addition. `where len(t) <= 10^6` makes the
sum one word and each step one machine addition. Nobody has a table of 2⁶³ − 1 positions, so
say how long yours can be.

The same shape of loop finds the largest value, a position, a count:

<!-- file docs/book/code/tables/walks.oro -->
```oro
export fn biggest(t ∈ Array(0..1000)) (0..1000) {
    loop i = 0, m = 0 {
        i >= len(t) -> m
        t[i] > m -> again(i + 1, t[i])
        else -> again(i + 1, m)
    }
}

export fn position(t ∈ Array(Int), x ∈ Int) (Int) {
    loop i = 0 {
        i >= len(t) -> -1
        t[i] == x -> i
        else -> again(i + 1)
    }
}

export fn how_many(t ∈ Array(Bool)) (Int) where len(t) <= 10^6 {
    loop i = 0, n = 0 {
        i >= len(t) -> n
        t[i] -> again(i + 1, n + 1)
        else -> again(i + 1, n)
    }
}
```

<!-- gen browser docs/book/code/tables/walks.oro -->
```js
export function tablesBiggest(v0) {
    let v4 = 0;
    let v5 = 0;
    for (;; v4 = (v4 + 1)) {
        if ((v4 >= v0.length)) {
            return v5;
        }
        if ((v0[v4] > v5)) {
            v5 = v0[v4];
            continue;
        }
        continue;
    }
}
```

In these the exit is the first arm, `i >= len(t)`. [Chapter 9](loop.md) said a guard's opposite is a
fact in the arms below it: below that arm, `i < len(t)`, so `t[i]` is proven in both. The
claim `(0..1000)` on `biggest` is proven too: `m` starts at 0 and is only ever replaced by an
element, and elements are in 0..1000.

---

### A check you have used: the last digit of a card number

The last digit of a credit card number is not part of the account. It is computed from the
others, so that a mistyped number is almost never another valid number. The method is Hans Peter
Luhn's, an engineer at IBM, who patented it in 1960 for a hand-held mechanical device. Walk the
digits from the right. Double every second one, and if doubling gives two digits, add them
together. Sum everything. A valid number's sum ends in 0.

<!-- file docs/book/code/tables/luhn.oro -->
```oro
use io

// One digit's share of the sum: every second digit, counting from the right, is doubled,
// and a doubled digit above 9 has its own two digits added, which is the same as taking 9 off.
fn share(x ∈ 0..9, doubled ∈ Bool) (0..9) {
    case {
        !doubled  -> x
        x * 2 > 9 -> x * 2 - 9
        else      -> x * 2
    }
}

fn luhn?(d ∈ Array(0..9)) (Bool) {
    n = len(d)
    total = loop i = 0, sum = 0 {
        i < n -> again(i + 1, sum + share(d[n - 1 - i], i % 2 == 1))
        else -> sum
    }
    total % 10 == 0
}

fn says(ok ∈ Bool) (String) { if ok { "a possible card number" } else { "mistyped" } }

export fn main() {
    io.print_line(says(luhn?(array { 4, 5, 3, 9, 1, 4, 8, 8, 0, 3, 4, 3, 6, 4, 6, 7 })))
    io.print_line(says(luhn?(array { 4, 5, 3, 9, 1, 4, 8, 8, 0, 3, 4, 3, 6, 4, 7, 6 })))
    io.print_line(says(luhn?(array { 4, 5, 3, 9, 1, 4, 8, 8, 0, 3, 4, 3, 6, 4, 6, 8 })))
}
```

<!-- run go docs/book/code/tables/luhn.oro -->
```
a possible card number
mistyped
mistyped
```

The second number has its last two digits swapped and the third has one digit wrong, the two
mistakes people make most. Three things in it are this chapter's:

- **The walk is from the right**, `d[n - 1 - i]`. The compiler has to see that `n - 1 - i` is a
  position: at least 0 because `i < n`, and below `n` because `i` is at least 0. Both follow from
  the guard, and nothing is checked when it runs.
- **`d ∈ Array(0..9)`** says every element is a digit, so `share` may claim its argument is in
  `0..9`, and the call proves it from the table's set alone.
- **The sum is an ordinary machine integer**, with no limit written: each share is at most 9,
  and the compiler knows that no table has more positions than a machine can address, so nine
  times that many still fits a word.

## 14.4 A table by a rule

Listing values is fine for twelve months. For the first thousand squares you want to say
*how to get* the value at each position:

<!-- file docs/book/code/tables/rule.oro -->
```oro
export fn squares(n ∈ 0..1000) (Array(Int)) { array { i * i : i ∈ 0..n-1 } }
```

Read `array { i * i : i ∈ 0..n-1 }` as mathematics writes a set: *the table whose value at
`i` is `i * i`, for `i` from 0 to n − 1*. The part after the colon names the position and
says how many there are. The part before it is any expression in that name.

<!-- gen go docs/book/code/tables/rule.oro -->
```go
func TablesSquares(v0 int) []int {
    var n1 int = v0
    v1 := make([]int, n1)
    for v2 := 0; v2 < n1; v2++ {
        var e1 int
        e1 = (v2 * v2)
        v1[v2] = e1
    }
    return v1
}
```

Storage for `n` integers, and a loop that fills it. You wrote neither. A rule says *what*
each position holds, and the order in which the positions are filled is nobody's business:
each depends only on its own `i`. (That independence is what lets a rule be computed in
parallel, or a few positions at a time in one wide instruction.)

A rule can read other tables:

<!-- file docs/book/code/tables/rules.oro -->
```oro
export fn doubled(t ∈ Array(0..1000)) (Array(Int)) { array { 2 * t[i] : i ∈ 0..len(t)-1 } }

export fn reversed(t ∈ Array(Int)) (Array(Int)) { array { t[len(t) - 1 - i] : i ∈ 0..len(t)-1 } }

export fn gaps(t ∈ Array(0..1000)) (Array(Int)) where len(t) >= 2 {
    array { t[i + 1] - t[i] : i ∈ 0..len(t)-2 }
}

export fn evens(n ∈ 0..1000) (Array(Bool)) { array { i % 2 == 0 : i ∈ 0..n-1 } }
```

<!-- gen browser docs/book/code/tables/rules.oro -->
```js
export function tablesGaps(v0) {
    const n1 = ((v0.length - 2) + 1);
    const v9 = new Array(n1).fill(0);
    for (let v10 = 0; v10 < n1; v10++) {
        let e2;
        e2 = (v0[(v10 + 1)] - v0[v10]);
        v9[v10] = e2;
    }
    return v9;
}

export function tablesReversed(v0) {
    const n1 = v0.length;
    const v2 = new Array(n1).fill(0n);
    for (let v3 = 0; v3 < n1; v3++) {
        let e2;
        e2 = v0[((v0.length - 1) - v3)];
        v2[v3] = e2;
    }
    return v2;
}
```

Inside a rule, the position's name carries its range as a fact: `i` is in `0..len(t)-1`. So
`t[i]` in `doubled` is proven with no test. In `reversed`, `len(t) - 1 - i` runs from
len − 1 down to 0, all inside. `gaps` reads `t[i + 1]`, so its positions stop one short, at
`len(t)-2`. Let them run to the end and the last one reaches past it:

<!-- file docs/book/code/tables/no-gaps.oro -->
```oro
export fn gaps(t ∈ Array(0..1000)) (Array(Int)) {
    array { t[i + 1] - t[i] : i ∈ 0..len(t)-1 }
}
```

<!-- gen go docs/book/code/tables/no-gaps.oro -->
```
oro: gaps, line 2: t[i + 1] is an indexing, and i + 1 < len(t) does not follow
  known: 0 <= i, i <= 9223372036854775806, i < len(t)
  false at: i = 0, len(t) = 1
```

The positions of a table start at 0, so a rule's range does too:

<!-- file docs/book/code/tables/no-from-one.oro.txt -->
```oro
export fn count_up(n ∈ 0..100) (Array(Int)) { array { k : k ∈ 1..n } }
```

<!-- gen go docs/book/code/tables/no-from-one.oro.txt -->
```
oro: docs/book/code/tables/no-from-one.oro.txt: line 1: a table's index ranges over 0..n-1, so its binder's set starts at 0
```

(The numbers 1 to n are `array { k + 1 : k ∈ 0..n-1 }`.)

## 14.5 Two tables at once

The dot product: multiply two tables position by position and add up.

<!-- file docs/book/code/tables/dot.oro -->
```oro
export fn dot(a ∈ Array(0..1000), b ∈ Array(0..1000)) (Int) where len(a) == len(b) && len(a) <= 10^6 {
    loop i = 0, s = 0 {
        i < len(a) -> again(i + 1, s + a[i] * b[i])
        else -> s
    }
}
```

The loop's guard is about `a`. It proves `a[i]`. What proves `b[i]`? Only the header's
`len(a) == len(b)`. Take that out:

<!-- file docs/book/code/tables/no-dot.oro -->
```oro
export fn dot(a ∈ Array(0..1000), b ∈ Array(0..1000)) (Int) where len(a) <= 10^6 {
    loop i = 0, s = 0 {
        i < len(a) -> again(i + 1, s + a[i] * b[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/no-dot.oro -->
```
oro: dot, line 3: b[i] is an indexing, and i < len(b) does not follow
  known: 0 <= i, i <= 999999, i < len(a), len(a) <= 1000000
  false at: a = array { 2, 1, 1000 }, b = array { 517, 8 }, i = 2
```

A function that walks two tables in step is making an assumption about their lengths. In
most languages that assumption is a comment, if it is written at all. Here it is part of the
header, and every caller must prove it.

<!-- gen go docs/book/code/tables/dot.oro -->
```go
func TablesDot(v0 []uint16, v1 []uint16) int {
    v11 := v1[:len(v0)]
    var v13 int = 0
    var v14 int = 0
    for ; ; v13 = (v13 + 1) {
        if (v13 < len(v0)) {
            v14 = (v14 + (int(v0[v13]) * int(v11[v13])))
            continue
        }
        break
    }
    return v14
}
```

One odd line: `v11 := v1[:len(v0)]`. Go checks every access at run time, and its compiler removes
a check only when it can see for itself that the index is in range. It can see that for
`v0[v13]`, from the loop's test. It cannot see it for `v1`, because Go knows nothing of our
`where`. That line re-cuts `v1` to the length of `v0`, which changes nothing and lets Go's
compiler see what ours already proved. It is what an expert Go programmer writes by hand to
make such a loop fast.

## 14.6 Part of a table

**`t[lo:hi]`** is the part of `t` from position `lo` up to, not including, `hi`. Leave `hi`
out, `t[lo:]`, for "to the end". It is called a **segment** (or a slice).

<!-- file docs/book/code/tables/segment.oro -->
```oro
export fn all_but_first(t ∈ Array(0..1000)) (Int) where 0 < len(t) && len(t) <= 10^6 {
    rest = t[1:]
    loop i = 0, s = 0 {
        i < len(rest) -> again(i + 1, s + rest[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/segment.oro -->
```go
func TablesAllButFirst(v0 []uint16) int {
    v7 := len(v0)
    var v11 int = 0
    var v12 int = 0
    for ; ; v11 = (v11 + 1) {
        if (v11 < (v7 - 1)) {
            v12 = (v12 + int(v0[(1 + v11)]))
            continue
        }
        break
    }
    return v12
}
```

`rest` is a table in its own right: its positions start at 0 again, and its length is
`len(t) - 1`. And nothing was copied. A segment is a rule, "position `i` of `rest` is
position `1 + i` of `t`", and it fused like any rule: the Go reads `v0[(1 + v11)]` directly.

Half-open ranges, "from `lo` up to but not including `hi`", are the convention for the same
reason counting starts at zero. `t[lo:hi]` has `hi - lo` values, `t[0:k]` and `t[k:]` split
a table with nothing lost and nothing doubled, and an empty segment is `t[k:k]`.

A part's positions are proven against the part, not against the table it came from. Here the
table has eight values and position 5 of it exists, but the part has four:

<!-- file docs/book/code/tables/no-past-part.oro -->
```oro
export fn sixth(t ∈ Array(0..255)) (Int) where len(t) == 8 {
    front = t[0:4]
    front[5]
}
```

<!-- gen go docs/book/code/tables/no-past-part.oro -->
```
oro: sixth, line 3: front[5] is an indexing, and its index is outside it
```

The refusal names the part as the program named it, `front`.

### A part that is chosen

A part is a value like any other, so it can be what a choice gives. A preview shows the first
`q` values of a table, or all of them when the table is shorter than that:

<!-- file docs/book/code/tables/at-most.oro -->
```oro
export fn preview(t ∈ Array(0..255), q ∈ 0..64) (Int) where len(t) <= 64 {
    head = if q < len(t) { t[0:q] } else { t }
    loop i = 0, s = 0 {
        i < len(head) -> again(i + 1, s + head[i])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/at-most.oro -->
```go
func TablesPreview(v0 []byte, v1 int) int {
    var v7 int
    if (v1 < len(v0)) {
        v7 = v1
    } else {
        v7 = len(v0)
    }
    var v16 int = 0
    var v17 int = 0
    for ; ; v16 = (v16 + 1) {
        if (v16 < v7) {
            v17 = (v17 + int(v0[v16]))
            continue
        }
        break
    }
    return v17
}
```

One side of the `if` is a part and the other the whole table, and that is no clash: a whole
table is the part of itself from 0 to its length. So the choice is between two ends, `q` and
`len(t)`, and the Go chooses exactly that, one number, `v7`. No table was chosen, and none was
copied. The law, for the record: a choice between two parts of one table is the part between
the chosen ends.

## What to remember

- **A table is many values of one kind in a row**: `array { 2, 3, 5 }`. It never changes.
- **`t[i]` is the value at position `i`; `len(t)` is the number of positions.** Positions are
  0 to len − 1. A table is a function on them.
- **`t[i]` must be proven inside**: by a `where` in the header, by a test, or by a loop's own
  guard. Nothing is checked at run time, unless you build with `-checked`.
- **Walk a table with `loop i = 0 { i < len(t) -> … t[i] … again(i + 1) }`.** The guard is the
  proof. `<=` there is refused.
- **`Array(S)` is the set of tables with elements in `S`**, and `S` picks the storage: a table
  of `0..255` is bytes.
- **Say how long a table can be** when you sum over it: `where len(t) <= 10^6`.
- **A rule, `array { e : i ∈ 0..n-1 }`, gives the value at each position.** Looking it up is
  calling it, so a rule used inside a program takes no memory, and chains of rules become one
  loop.
- **Two tables walked together need `where len(a) == len(b)`.**
- **`t[lo:hi]` is a segment**: positions `lo` up to, not including, `hi`. Nothing is copied.
  A part is a value: a choice may give one, and a loop may go round with one, as two numbers.

## Exercises

1. Write `largest`, the largest value of a table that has at least one, and claim its result.
2. Make the table of the squares of 0 to 9 by a rule, and print how long it is, its entry at 7,
   and the sum of its first and last.

### Answers

<!-- file docs/book/code/tables/ex-largest.oro -->
```oro
use io

fn largest(t ∈ Array(0..1000)) (0..1000) where 1 <= len(t) {
    loop i = 1, m = t[0] {
        i < len(t) -> again(i + 1, if t[i] > m { t[i] } else { m })
        else -> m
    }
}

export fn main() {
    io.print_int(largest(array { 3, 9, 4 }))
    io.print_int(largest(array { 7 }))
}
```

<!-- run go docs/book/code/tables/ex-largest.oro -->
```
9
7
```

`t[0]` needs a table that has a position 0, and the `where` says it has. The loop starts at 1,
since the first value is already the largest so far.

<!-- file docs/book/code/tables/ex-squares.oro -->
```oro
use io

export fn main() {
    squares = array { i * i : i ∈ 0..9 }
    io.print_int(len(squares))
    io.print_int(squares[7])
    io.print_int(squares[0] + squares[9])
}
```

<!-- run go docs/book/code/tables/ex-squares.oro -->
```
10
49
81
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tables). What other languages do about it is in [Coming from another language](languages.md#tables).

Next: [chapter 15](table-work.md), Working with tables.

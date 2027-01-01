# 14. Tables

A tuple holds a few values, and you know how many when you write the program. Real data comes
in quantities nobody knows in advance: the bytes of a file, the lines of a report, a million
measurements. [Chapter 13](loop.md) gave the way to *do* something many times. This chapter gives the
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
> when the program runs. (Unless you ask: `-checked` makes a test of what was not proven, [§7.8](integers.md#three-ways-to-clear-a-refusal).)

Along the way: why counting starts at zero, the bug that leaked the internet's passwords in
2014, why a chain of table operations can cost one loop, a search that finds one name among a
billion in thirty steps, and how to build lists and grids when there are no pointers.

The examples are in [code/tables/](code/tables/). `go run docs/book/check.go
docs/book/tables.md` re-runs every block. Checked 2026-12-23.

---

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

**`array { 2, 3, 5, 7, 11 }` is a table**: five values in a row. ([Chapter 10](text.md) used one to write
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

A table is a value like any other. It never changes ([chapter 15](state.md) is about the things that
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

---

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
as dividing by zero ([chapter 7](integers.md)), and it is treated the same way: the program is refused.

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
([chapter 7](integers.md)). A table of words says so, `Array(0..10^6)`. With `t` any table and `i` any
integer, nothing is known, and the function is refused. There are three ways to supply what
is missing, and they are [chapter 7](integers.md)'s three ways.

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
  that chose it ([chapter 11](data.md) [§11.9](data.md#what-a-variant-becomes)), and the element is returned where it is read. Its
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

---

## 14.3 Walking a table

[Chapter 13](loop.md)'s loop, with a table in it:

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
values are, and the compiler picked the smallest thing that holds them, as in [chapter 7](integers.md).)

**`where len(t) <= 10^6`** is [chapter 13](loop.md)'s lesson about sums. Leave it out, and see what it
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
double word of [chapter 7](integers.md), so the loop carries `s` as two of them, `v9` the high one and `v10` the low,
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

In these the exit is the first arm, `i >= len(t)`. [Chapter 13](loop.md) said a guard's opposite is a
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

---

## 14.5 A rule takes no memory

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

It follows from [§14.1](#many-values-of-one-kind): a table is a function. A table given by a rule is a function given by
a formula, and **looking up position `k` in it is calling that function**: put `k` where the
rule has `i`. So `sq[i]` is `i * i`, by [chapter 2](fn.md)'s substitution. `len(sq)` is `n`, because
the rule says so. `sq[3]` is `3 * 3`, which is 9, computed while compiling. The name `sq` was
an abbreviation ([chapter 3](def.md)), and nothing is left of it.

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
table is the result of an exported function, as in [§14.4](#a-table-by-a-rule). The caller is outside the program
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
[Chapter 15](state.md) has the other way to get a table in memory: build it a piece at a time.

### A rule that does something

"The rule runs where the table is read" is safe to say only because a rule like `k * k` *does*
nothing. Run it once, twice or never, and no one can tell. A rule may also do something, print
for one ([chapter 6](effects.md)), and then how often it runs is no longer a private matter:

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
That is [chapter 6](effects.md)'s rule for every effect, kept here: work that can be seen stays where the
program put it. Only a rule that does nothing is free to wait until it is read.

---

## 14.6 Functions over tables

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
call it `map`. It takes a *function* as an argument ([chapter 2](fn.md)), and it is three lines of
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
ways. No reversed table is ever built: `reversed(t)` is a rule ([§14.5](#a-rule-takes-no-memory)), and comparing a rule with a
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
either. [Chapter 10](text.md)'s order on strings is this one, applied to two strings' UTF-8 bytes.

### A table of prices

[Chapter 9](numbers.md)'s numbers with a point go into a table as integers do. A set for the elements says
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

`D(2, 0..1000)` is the amounts with two places ([§9.5](numbers.md#rounding-a-grid-and-a-direction)), and 3.995 has three. The refusal names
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

[§9.10](numbers.md#how-a-machine-holds-12-50) said how one such number is held: as a whole number of hundredths, the hundred known to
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

Doubles go into a table too, and so does C's `float` ([§9.11](numbers.md#doubles)):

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
`Reading` is there for [§9.11](numbers.md#doubles)'s reason: a sum of a thousand doubles must be proven not to
overflow, and a thousand readings of at most a thousand cannot.

On Go a table of `num.F32` is a `[]float64` as well. On Windows it is what C calls an array of
`float`, four bytes an entry, and each one is widened to a double as it is read:

<!-- gen windows docs/book/code/tables/readings.oro -->
```llvm
  %.f3 = load float, ptr %.e2
  %v6 = fpext float %.f3 to double
```

So a table of a million floats takes four megabytes there and not eight, and it can be handed to a
C function that asks for a `float *` as it stands. [Chapter 27](c.md) does that.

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
takes a claim about all of them, which is [chapter 19](proofs.md)'s ([§19.11](proofs.md#a-type-is-a-set)).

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

---

## 14.7 Two tables at once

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

---

## 14.8 Part of a table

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

---

## 14.9 Bytes are a table

[Chapter 10](text.md) said: text a program must examine is handled as bytes, and becomes a `String` at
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

A piece is also `utf8_decode(text[1:4])`, the segment's bytes as text. [Chapter 10](text.md)'s `utf8_decode`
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

[Chapter 10](text.md) enciphered Caesar's letters one at a time, because a program cannot walk along a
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
every byte be below 128 ([chapter 10](text.md)), and `shift`'s result set, `(0..127)`, is what tells it so.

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
no page the slot holds `nil`. This is [§14.8](#part-of-a-table)'s lesson once more: a table handed on is a name
for the same bytes.

## 14.10 Thirty steps to search a billion

To find a name in a phone book you do not start at page one. You open in the middle, see
whether your name is before or after, and throw away half the book. Then again with the half
that is left. A book of a billion names takes thirty openings, because halving a billion
thirty times leaves one.

That is **binary search**, and it needs the table to be *sorted*.

<!-- file docs/book/code/tables/search.oro -->
```oro
use io

fn half(lo, hi) { lo + (hi - lo) / 2 }

fn search(t, x) {
    loop lo = 0, hi = len(t), m = len(t) / 2 {
        lo >= hi -> -1
        lo < 0 || m < lo || m >= hi || hi > len(t) -> -1
        t[m] < x -> again(m + 1, hi, half(m + 1, hi))
        t[m] > x -> again(lo, m, half(lo, m))
        else -> m
    }
}

export fn main() {
    primes = array { 2, 3, 5, 7, 11, 13, 17, 19, 23, 29 }
    io.print_int(search(primes, 17))
    io.print_int(search(primes, 2))
    io.print_int(search(primes, 29))
    io.print_int(search(primes, 18))
    io.print_int(search(array { }, 5))
}
```

<!-- run go docs/book/code/tables/search.oro -->
```
6
0
9
-1
-1
```

17 is at position 6. 18 is not in the table, and neither is anything in an empty one.

The loop keeps a segment still worth searching, positions `lo` up to (not including) `hi`,
and `m`, a position in the middle of it. If `t[m]` is too small, the answer can only be
after `m`: search `m + 1` to `hi`. If too big, only before: search `lo` to `m`. Otherwise
`m` is it. When `lo` meets `hi`, nothing is left and the answer is "not there".

`half(lo, hi)` is `lo + (hi - lo) / 2` and not `(lo + hi) / 2`. They are the same number, and
the second overflows when the table is huge. That was a bug in Java's own library for nine
years, found in 2006, and [chapter 7](integers.md) told the story.

Now the second arm, which is this language talking. It is a guard of [chapter 13](loop.md)'s kind: it
says what is true of `lo`, `m` and `hi` every time round (`0 <= lo <= m < hi <= len(t)`), and
it is never false. It hands the compiler, as facts, what it needs to prove `t[m]`. It is not
needed any more. Written the obvious way, without `m` and with only the first guard, the
search compiles and answers the same:

<!-- file docs/book/code/tables/search-plain.oro -->
```oro
use io

fn search(t, x) {
    loop lo = 0, hi = len(t) {
        lo < 0 || hi > len(t) || lo >= hi -> -1
        t[lo + (hi - lo) / 2] < x -> again(lo + (hi - lo) / 2 + 1, hi)
        t[lo + (hi - lo) / 2] > x -> again(lo, lo + (hi - lo) / 2)
        else -> lo + (hi - lo) / 2
    }
}

export fn main() {
    primes = array { 2, 3, 5, 7, 11, 13, 17, 19, 23, 29 }
    io.print_int(search(primes, 17))
    io.print_int(search(primes, 2))
    io.print_int(search(primes, 29))
    io.print_int(search(primes, 18))
    io.print_int(search(array { }, 5))
}
```

<!-- run go docs/book/code/tables/search-plain.oro -->
```
6
0
9
-1
-1
```

The middle position is written four times there. Since an arm may end in a choice whose sides
each go round ([chapter 13](loop.md) [§13.5](loop.md#where-again-may-stand)), it can be bound once, and this is the form to write:

<!-- file docs/book/code/tables/search-once.oro -->
```oro
use io

fn search(t, x) {
    loop lo = 0, hi = len(t) {
        lo < 0 || hi > len(t) || lo >= hi -> -1
        else -> {
            m = lo + (hi - lo) / 2
            case {
                t[m] < x -> again(m + 1, hi)
                t[m] > x -> again(lo, m)
                else -> m
            }
        }
    }
}

export fn main() {
    primes = array { 2, 3, 5, 7, 11, 13, 17, 19, 23, 29 }
    io.print_int(search(primes, 17))
    io.print_int(search(primes, 2))
    io.print_int(search(primes, 29))
    io.print_int(search(primes, 18))
    io.print_int(search(array { }, 5))
}
```

<!-- run go docs/book/code/tables/search-once.oro -->
```
6
0
9
-1
-1
```

The three forms are one search, and the arithmetic below is about all of them.

Past the first arm, `0 <= lo`, `lo < hi` and `hi <= len(t)`. The index is lo + q with
d = hi − lo ≥ 1 and q = ⌊d/2⌋, so 2q ≤ d, and q ≤ d − 1 because d ≥ 1. Then
lo ≤ lo + q ≤ lo + d − 1 = hi − 1 < len(t): the index is in the table. Intervals cannot see it,
because `lo` occurs twice, in lo + q and inside q, and the box of each forgets the other.
[Chapter 7](integers.md) [§7.9](integers.md#the-other-half-of-the-word-and-a-famous-bug) showed what the compiler does there: it writes the index as a formula of
Presburger arithmetic and decides it. Until 2026-11-21 it did not, this search was refused,
and the chapter carried `m` and the guard to hand it the facts. The guarded form above is kept
because it shows how to supply a fact the compiler cannot find, which is the next loop's
problem when it is not this one.

And one more honest line. Here is what it says about the version that compiles:

<!-- file docs/book/code/tables/search-gen.oro -->
```oro
fn half(lo, hi) { lo + (hi - lo) / 2 }

export fn search(t ∈ Array(Int), x ∈ Int) (Int) where len(t) <= 10^9 {
    loop lo = 0, hi = len(t), m = len(t) / 2 {
        lo >= hi -> -1
        lo < 0 || m < lo || m >= hi || hi > len(t) -> -1
        t[m] < x -> again(m + 1, hi, half(m + 1, hi))
        t[m] > x -> again(lo, m, half(lo, m))
        else -> m
    }
}
```

<!-- gen go docs/book/code/tables/search-gen.oro -->
```
note: search: 2 operation(s) in arbitrary precision
note: search: 6 of 6 integer operations bounded; 1 of 1 loop(s) proven terminating
```

Every access proven, every operation on positions in the word, and **1 of 1 loops proven
terminating**. (The two operations in arbitrary precision are `t[m] < x` and `t[m] > x`: `x ∈
Int` is any integer, so each compares a word with a `*big.Int`. Give `x` the elements' set and
they are machine comparisons.)
The measure is `hi - lo`, which at least halves each trip. Both `again`s shrink it, one by raising `lo`
past `m` and one by lowering `hi` to `m`. The compiler finds that in both forms, from different facts.
Above, where the middle is bound once, it reads the arithmetic: where `lo < hi`, the middle
`lo + (hi - lo) / 2` is below `hi`. Here the middle was computed a trip earlier and is carried as `m`, so
it reads the guard: past it `m >= lo` and `m < hi`, so `m + 1` is above `lo`. [Chapter 13](loop.md) said to read that
count and look again at any loop it does not vouch for.

Binary search is famous for being easy to describe and hard to get right. A study in the
1980s found that most professional programmers, given hours, wrote it with a bug. The usual
ones are an access one past the end and a loop that never ends. The first of those cannot
happen here. The second shows in the count: write `again(m, hi)` for `again(m + 1, hi)` in the plain
form, the classic mistake, and the count no longer says that every loop is proven.

### Going on with the half

The phone book was not searched with two numbers. You threw half of it away and went on with
the half that was left. Since a part of a table is a value, a loop's variable can be one, and
the search can be written the way it was told:

<!-- file docs/book/code/tables/has.oro -->
```oro
use io

fn has(t, x) {
    loop s = t {
        len(s) == 0 -> false
        else -> {
            m = len(s) / 2
            case {
                s[m] < x -> again(s[m + 1:])
                s[m] > x -> again(s[0:m])
                else -> true
            }
        }
    }
}

fn say(found) { io.print_line(if found { "there" } else { "not there" }) }

export fn main() {
    primes = array { 2, 3, 5, 7, 11, 13, 17, 19, 23, 29 }
    say(has(primes, 17))
    say(has(primes, 18))
    say(has(array { }, 5))
}
```

<!-- run go docs/book/code/tables/has.oro -->
```
there
not there
not there
```

`s` is what is still worth searching. It starts as the whole table. Each trip looks at its
middle and goes round with the part after the middle, `s[m + 1:]`, or the part before it,
`s[0:m]`. When `s` is empty the number is not there. There is no `lo`, no `hi` and no
`lo + (hi - lo) / 2`: the middle of `s` is `len(s) / 2`, because every part starts at 0.

It reads as if each trip made a new, smaller table. Look at what it is in Go:

<!-- file docs/book/code/tables/has-gen.oro -->
```oro
export fn has(t ∈ Array(0..10^6), x ∈ 0..10^6) (Bool) where len(t) <= 10^9 {
    loop s = t {
        len(s) == 0 -> false
        else -> {
            m = len(s) / 2
            case {
                s[m] < x -> again(s[m + 1:])
                s[m] > x -> again(s[0:m])
                else -> true
            }
        }
    }
}
```

<!-- gen go docs/book/code/tables/has-gen.oro -->
```go
func TablesHas(v0 []uint32, v1 int) bool {
    var v8 int = 0
    var v9 int = len(v0)
    var v7 bool
    for {
        if (v9 <= v8) {
            v7 = false
            break
        }
        v15 := ((v9 - v8) >> 1)
        if (int(v0[(v8 + v15)]) < v1) {
            v8 = (v8 + (v15 + 1))
            continue
        }
        if (int(v0[(v8 + v15)]) > v1) {
            v9 = (v8 + v15)
            continue
        }
        v7 = true
        break
    }
    return v7
}
```

<!-- gen go docs/book/code/tables/has-gen.oro -->
```
note: has: 8 of 8 integer operations bounded; 1 of 1 loop(s) proven terminating
```

`v8` and `v9` are `lo` and `hi`. The compiler made them: a part is its table and two ends, the
table never changes, so the loop carries the two ends and nothing else. The middle is
`(v9 - v8) >> 1` added to `v8`, the form that cannot overflow, which you did not have to
remember. Every read is proven inside the table and the loop is proven to end, as before.
This is the search of the three forms above, written by the compiler from the sentence "go on
with the half".

One thing the half does not know is where it was. Its positions start at 0 again, so `m` is a
position in `s`, not in `t`. A search that must answer *where* carries the start of `s` beside
it:

<!-- file docs/book/code/tables/search-half.oro -->
```oro
use io

fn search(t, x) {
    loop s = t, from = 0 {
        len(s) == 0 -> -1
        else -> {
            m = len(s) / 2
            case {
                s[m] < x -> again(s[m + 1:], from + m + 1)
                s[m] > x -> again(s[0:m], from)
                else -> from + m
            }
        }
    }
}

export fn main() {
    primes = array { 2, 3, 5, 7, 11, 13, 17, 19, 23, 29 }
    io.print_int(search(primes, 17))
    io.print_int(search(primes, 2))
    io.print_int(search(primes, 29))
    io.print_int(search(primes, 18))
    io.print_int(search(array { }, 5))
}
```

<!-- run go docs/book/code/tables/search-half.oro -->
```
6
0
9
-1
-1
```

<!-- run browser docs/book/code/tables/search-half.oro -->
```
6
0
9
-1
-1
```

<!-- run windows docs/book/code/tables/search-half.oro -->
```
6
0
9
-1
-1
```

The same five answers as the search with `lo` and `hi`.

The classic mistake has a spelling here too: `again(s[m:])` for `again(s[m + 1:])` keeps the
middle in the half, a half of one value is itself, and the count says **0 of 1 loops proven
terminating**. And the difficulty is old. The method was described in print in 1946; by
Donald Knuth's account, a version that was right for a table of every length was not
published until 1962.

---

## 14.11 Lists, records and grids, from tables

[Chapter 11](data.md) left a debt and [chapter 12](records.md) another: a variant may not contain itself, and neither
may a record. Both are paid the same way, and so is a third thing, a great many records of one
kind.

First, records and tables together. A table's elements may be records, given by a rule like any
table's:

<!-- file docs/book/code/tables/squares.oro -->
```oro
use io

set Square = record { side ∈ 0..9, area ∈ 0..81 }

fn total(t) {
    loop i = 0, s = 0 {
        i < len(t) -> again(i + 1, s + t[i].area)
        else -> s
    }
}

export fn main() {
    squares = array { record { side : k, area : k * k } : k ∈ 0..9 }
    io.print_int(squares[7].area)
    io.print_int(total(squares))
}
```

<!-- run go docs/book/code/tables/squares.oro -->
```
49
285
```

<!-- gen go docs/book/code/tables/squares.oro -->
```go
…
func TablesMain() {
    fmt.Println("49")
    fmt.Println("285")
    return
}
```

`t[i].area` reads a record out of a table and a part out of the record. And look at what ran:
no table at all, no `side`, and no loop. Every value is known, so the compiler ran `total`'s
loop itself ([chapter 13](loop.md) [§13.10](loop.md#where-staging-stops-in-a-loop)) and printed 285; given a table it cannot know, the loop is code,
and [§14.5](#a-rule-takes-no-memory)'s rule still takes no memory: the loop asks only for `area`, and `k * k` is computed
where it is read. A table of records written as a list of values,
`array { record { … }, record { … } }`, works the same way, and where it must be stored it is
stored as its parts, one table for each.

Then the debts.

> **Where another language would hold a pointer to a thing, hold the thing's position in a
> table.**

[Chapter 11](data.md)'s rectangle carried its own width and height. A program with many rectangles has
another choice: keep all the widths in one table and all the heights in another, and let the
variant carry which one.

<!-- file docs/book/code/tables/shapes.oro -->
```oro
use io

set Shape = 'circle(Int) ∪ 'rect(Int) ∪ 'point

fn area(s, widths, heights) {
    case s {
        'circle(r) -> 3 * r * r
        'rect(k) -> if 0 <= k && k < len(widths) && k < len(heights) { widths[k] * heights[k] } else { 0 }
        'point -> 0
    }
}

export fn main() {
    widths = array { 3, 10 }
    heights = array { 4, 2 }
    io.print_int(area('rect(0), widths, heights))
    io.print_int(area('rect(1), widths, heights))
    io.print_int(area('circle(2), widths, heights))
    io.print_int(area('rect(7), widths, heights))
}
```

<!-- run go docs/book/code/tables/shapes.oro -->
```
12
20
12
0
```

`'rect(0)` is "rectangle number 0": 3 by 4. A record with fields *width* and *height* has
become two tables named `widths` and `heights`, and one rectangle is one position across
both. Programmers call this layout "a struct of arrays", and the ones who care about speed
choose it on purpose: a loop over all the widths touches only widths, packed side by side in
memory.

`'rect(7)` names a rectangle that does not exist, and the `if` says what to do about it. A
position is only a number, so unlike a pointer it can be checked, and here it has to be.

A linked list: each item says which item comes next.

<!-- file docs/book/code/tables/list.oro -->
```oro
use io

fn walk(value, next, start) {
    loop at = start, s = 0, steps = 0 {
        at < 0 || at >= len(next) || at >= len(value) || steps >= 1000 -> s
        else -> again(next[at], s + value[at], steps + 1)
    }
}

export fn main() {
    value = array { 30, 10, 20 }
    next = array { -1, 2, 0 }
    io.print_int(walk(value, next, 1))
    io.print_int(walk(value, next, 0))
    io.print_int(walk(value, next, 7))
}
```

<!-- run go docs/book/code/tables/list.oro -->
```
60
30
0
```

```
 position    0     1     2
 value      30    10    20
 next       -1     2     0

 start at 1:   10  →  (next is 2)  20  →  (next is 0)  30  →  (next is -1)  stop
```

Starting at position 1 the walk visits 10, 20, 30 and adds up 60. −1 is not a position, and
that is how the list says it has ended. The items sit in the table in one order and are
*linked* in another, which is the whole point of a linked list: reorder by changing `next`,
without moving anything.

The same picture with two `next` tables, `left` and `right`, is a tree. This is how a
variant "contains itself" here: it holds the position of another node.

Look at `steps >= 1000`. A list whose `next` values go round in a circle would be walked
forever. In a language with pointers that is a hang nobody can prevent. Here the walk counts
its steps, [chapter 13](loop.md)'s way of making a loop stop when there is no other measure, and so it
is proven to end.

A grid of rows and columns is one table, with the rows laid end to end:

<!-- file docs/book/code/tables/grid.oro -->
```oro
export fn cell(grid ∈ Array(Int), width ∈ 1..1000, row ∈ 0..999, col ∈ 0..999) (Int) {
    k = row * width + col
    if 0 <= k && k < len(grid) { grid[k] } else { 0 }
}
```

<!-- gen go docs/book/code/tables/grid.oro -->
```go
func TablesCell(v0 []*big.Int, v1 int, v2 int, v3 int) *big.Int {
    v5 := ((v2 * v1) + v3)
    if ((0 <= v5) && (v5 < len(v0))) {
        return v0[v5]
    }
    return new(big.Int).Set(oroTablesBig0)
}
```

Row 2, column 1 of a grid 3 wide is position 2 × 3 + 1 = 7. Every image, every spreadsheet
and every matrix in every program is stored this way underneath. The position is tested
against the length here because nothing says how long the table is. (If the header says that the grid
has `height * width` cells and that `row < height` and `col < width`, no test is needed. [Chapter 20](induction.md)
shows why.)

### Pairs in a table

A table's elements may be tuples. Such a table arrives from outside or is built in memory
([chapter 15](state.md)), and its elements are read with a second index for the part:

<!-- file docs/book/code/tables/pairs.oro -->
```oro
export fn area(sides ∈ Array(0..100 × 0..100)) (Int) where len(sides) <= 1000 {
    loop i = 0, s = 0 {
        i < len(sides) -> again(i + 1, s + sides[i][0] * sides[i][1])
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/pairs.oro -->
```go
…
func TablesArea(v0 []byte) int {
…
        if (v9 < (len(v0) >> 1)) {
            v10 = (v10 + (int(v0[(2 * v9)]) * int(v0[((2 * v9) + 1)])))
…
```

`sides[i][0]` is the first part of pair `i`, and `sides[i][1]` the second. `0..100 × 0..100`
is [chapter 11](data.md)'s product set. Look at what Go received: one flat `[]byte`, the pairs laid end
to end. Pair `i` is at positions `2 * i` and `2 * i + 1`, and the number of pairs is the
byte count halved (`>> 1`). It is [§14.11](#lists-records-and-grids-from-tables)'s grid, two wide, worked out for you, with every
index proven from the one guard `i < len(sides)`.

The sum is a plain `int`. It is at most a thousand pairs of at most 10,000 each, ten million,
and the compiler knows it: the header's `len(sides) <= 1000` is about the table of pairs, which
is the byte count halved, so it bounds the byte count too, `len(v0) <= 2001` (a half is at most
1000 exactly when the whole is at most 2 · 1000 + 1). From that bound come the loop's trips, and
from the trips the sum's.

[Chapter 11](data.md)'s pattern takes a pair apart by name, here as anywhere:

<!-- file docs/book/code/tables/pairs-named.oro -->
```oro
export fn area(sides ∈ Array(0..100 × 0..100)) (Int) where len(sides) <= 1000 {
    loop i = 0, s = 0 {
        i < len(sides) -> { (w, h) = sides[i]; again(i + 1, s + w * h) }
        else -> s
    }
}
```

<!-- gen go docs/book/code/tables/pairs-named.oro -->
```go
…
func TablesArea(v0 []byte) int {
…
        if (v9 < (len(v0) >> 1)) {
            v10 = (v10 + (int(v0[(2 * v9)]) * int(v0[((2 * v9) + 1)])))
…
```

`(w, h) = sides[i]` names the two parts, and the Go is the same two reads. No pair was
built in order to be taken apart: a pattern on a table's element is its two positions.

A table of pairs may also be written out as a list, and read at any position. The shoelace
formula gives twice a polygon's signed area from its corners in order,
2A = Σ (x_i · y_{i+1} − x_{i+1} · y_i), the last corner followed by the first:

<!-- file docs/book/code/tables/shoelace.oro -->
```oro
use io

fn area(p) {
    loop i = 0, s = 0 {
        i < len(p) && i < 1000 -> {
            j = if i + 1 < len(p) { i + 1 } else { 0 }
            (x, y) = p[i]
            (u, v) = p[j]
            again(i + 1, s + x * v - u * y)
        }
        else -> s
    }
}

export fn main() {
    io.print_int(area(array { (0, 0), (4, 0), (0, 3) }))
    io.print_int(area(array { (0, 0), (0, 5), (5, 5), (5, 0) }))
}
```

<!-- run go docs/book/code/tables/shoelace.oro -->
```
12
-50
```

The 3-4-5 triangle has area 6, so 12; the square of side 5 walked clockwise has −50. The list is
one table of coordinates, x then y for each corner, as if the program had built it.

A pair's two halves need not be of one set. Written out, such a list is two tables read at one
index, because no table holds both a string and an integer, and because a function into pairs *is* a
pair of functions:

<!-- file docs/book/code/tables/planets.oro -->
```oro
use io

fn show(p ∈ Array((String, Int))) {
    loop i = 0 {
        i >= len(p) -> ()
        else -> {
            (name, moons) = p[i]
            io.print_line(name)
            io.print_int(moons)
            again(i + 1)
        }
    }
}

export fn main() {
    show(array { ("Mars", 2), ("Jupiter", 95), ("Saturn", 146) })
}
```

<!-- gen go docs/book/code/tables/planets.oro -->
```go
func TablesMain() {
    v4 := []string{"Mars", "Jupiter", "Saturn"}
    v5 := oroTablestblb8403e8c7de7a078___byte[:]
    var v6 int = 0
    for ; ; v6 = (v6 + 1) {
        if (v6 >= 3) {
            break
        }
        fmt.Println(v4[v6])
        fmt.Println((strconv.Itoa(int(v5[v6]))))
        continue
    }
    return
}
```

### A table of cases

In 1843 Ada Lovelace published her notes on Charles Babbage's Analytical Engine, a machine that was
designed and never built. The last of them, Note G, ends in a table. Each row is one operation,
×, −, + or ÷, with the two columns of the machine it takes its numbers from and the column that
receives the result. Gone through from the top, with rows 13 to 23 gone through again, it
computes a Bernoulli number. It is often called the first published program, and it is a table
whose rows are cases: this operation or that one, each carrying what it works on.

A table's elements may be a variant ([chapter 11](data.md)), and the cases may carry something. Here is a
small table of steps for a machine with one number in it. What a tag carries is owed by every
entry, as everywhere:

<!-- file docs/book/code/tables/no-step.oro -->
```oro
use io

set Step = 'add(0..9) ∪ 'times(0..9) ∪ 'stop

fn run(steps ∈ Array(Step)) (0..999) {
    loop i = 0, n = 0 {
        case (if i < len(steps) { steps[i] } else { 'stop }) {
            'add(k)   -> again(i + 1, (n + k) % 1000)
            'times(k) -> again(i + 1, (n * k) % 1000)
            'stop     -> n
        }
    }
}

export fn main() {
    io.print_int(run(array { 'add(3), 'times(70), 'stop }))
}
```

<!-- gen go docs/book/code/tables/no-step.oro -->
```
oro: main, line 16: run's parameter steps is in Array(Step), and is given a value outside it: in the entry at index 1, `'times` carries 70, outside 0..9
```

`'times` carries a digit, and 70 is none. With steps that are in the set:

<!-- file docs/book/code/tables/steps.oro -->
```oro
use io

set Step = 'add(0..9) ∪ 'times(0..9) ∪ 'stop

fn run(steps ∈ Array(Step)) (0..999) {
    loop i = 0, n = 0 {
        case (if i < len(steps) { steps[i] } else { 'stop }) {
            'add(k)   -> again(i + 1, (n + k) % 1000)
            'times(k) -> again(i + 1, (n * k) % 1000)
            'stop     -> n
        }
    }
}

export fn main() {
    io.print_int(run(array { 'add(3), 'times(7), 'add(1), 'stop, 'add(9) }))
    io.print_int(run(array { 'add(9), 'times(9), 'times(9) }))
}
```

<!-- run go docs/book/code/tables/steps.oro -->
```
22
729
```

The first table stops at its `'stop`, so the `'add(9)` after it is never read: 3, times 7, and 1
is 22. The second has no `'stop`, and the loop supplies one when the table is over. That is the
`if` inside the `case`: a position is read where it is proven to be there ([§14.2](#a-position-must-be-proven)), and past the
end the answer is the case that ends the run. Nine times nine times nine is 729.

`run` is a definition of the program, and it takes the table as any other. What is not built is
such a table at the program's edge:

<!-- file docs/book/code/tables/no-steps-entry.oro -->
```oro
set Step = 'add(0..9) ∪ 'times(0..9) ∪ 'stop

export fn run(steps ∈ Array(Step)) (0..999) {
    loop i = 0, n = 0 {
        case (if i < len(steps) { steps[i] } else { 'stop }) {
            'add(k)   -> again(i + 1, (n + k) % 1000)
            'times(k) -> again(i + 1, (n * k) % 1000)
            'stop     -> n
        }
    }
}
```

<!-- gen go docs/book/code/tables/no-steps-entry.oro -->
```
oro: docs/book/code/tables/no-steps-entry.oro: run's parameter steps ∈ Array(Step) is a table of a variant, and run is an entry point: such a table crosses none yet. Inside the program a definition may take one
```

A host has no table of "an addition or a multiplication or a stop", so what crosses would have
to be decided for each host, and it has not been.

### A table of tables

A table's elements may be tables. Written out, it is a square as its rows. Lo Shu, the magic
square of order 3, has every row, column and diagonal summing to 15:

<!-- file docs/book/code/tables/loshu.oro -->
```oro
use io

export fn main() {
    sq = array { array { 4, 9, 2 }, array { 3, 5, 7 }, array { 8, 1, 6 } }
    lines = loop i = 0, n = 0 {
        i < 3 -> {
            row = sq[i][0] + sq[i][1] + sq[i][2]
            col = sq[0][i] + sq[1][i] + sq[2][i]
            again(i + 1, n + (if row == 15 { 1 } else { 0 }) + (if col == 15 { 1 } else { 0 }))
        }
        else -> n
    }
    io.print_int(lines)
}
```

<!-- run go docs/book/code/tables/loshu.oro -->
```
6
```

`sq[i]` at an `i` the loop chooses is one of three rows, and the compiler writes it that way: if
`i` is 0 the first row, if 1 the second, else the third. Each row is a table written out, so each
read of it is checked against its own length. `i` must still be proven in 0..2, as any index is.

A rule makes one too, a rule of rules. The rows need not have one length. A multiplication table needs
only its lower half, since 7 × 12 is 12 × 7:

<!-- file docs/book/code/tables/triangle.oro -->
```oro
use io

// row i has i + 1 entries: i * 0, i * 1, …, i * i
fn times_table() (Array(Array(0..144))) {
    alloc(array { array { i * j : j ∈ 0..i } : i ∈ 0..12 })
}

export fn main() {
    t = times_table()
    row = t[12]
    io.print_int(len(t[7]))
    io.print_int(if len(row) > 11 { row[11] } else { 0 })
}
```

<!-- run go docs/book/code/tables/triangle.oro -->
```
8
132
```

The inner rule's end, `0..i`, is the outer rule's position. `times_table`'s header says the entries are in
0..144 and says nothing of how long a row is, so `main` asks before it reads `row[11]`.

A function may be handed such a table, and a host too. On Go it is a slice of slices:

<!-- file docs/book/code/tables/received.oro -->
```oro
export fn corner(g ∈ Array(Array(0..9))) (0..9) where len(g) > 0 {
    top = g[0]
    if len(top) > 0 { top[0] } else { 0 }
}
```

<!-- gen go docs/book/code/tables/received.oro -->
```go
func TablesCorner(v0 [][]byte) int {
    v5 := v0[0]
    if (len(v5) > 0) {
        return int(v5[0])
    }
    return 0
}
```

A test of `len(g[0])` is as good, if you would rather not name the row. What it tells is of that row
only: nothing follows for `g[1]`, which may have another length or none.

Two tables of tables are equal when they have the same rows in the same order, and `==` asks that:

<!-- file docs/book/code/tables/equal.oro -->
```oro
use io

export fn main() {
    a = array { array { 1, 2 }, array { 3 } }
    b = array { array { 1, 2 }, array { 3 } }
    io.print_line(if a == b { "the same" } else { "not the same" })
}
```

<!-- run go docs/book/code/tables/equal.oro -->
```
the same
```

In Java `==` on these asks whether they are one object, and answers no. In JavaScript too. Go refuses to
compare slices at all.

---

## 14.12 What is not here

- **A table cannot be changed.** Building one a piece at a time, or updating a position, is
  [chapter 15](state.md).
- **A table does not grow.** Its length is fixed when it is made.
- **A table of a variant does not cross the program's edge.** A definition takes one; an entry
  point does not yet ([§14.11](#lists-records-and-grids-from-tables)).

---

## 14.13 What other languages do

| | a position outside the table | where the check happens | a chain of maps | the first position |
|---|---|---|---|---|
| Oroboros | the program is refused | when compiling | one loop, always | 0 |
| C, C++ | reads or writes other memory | never | what you write by hand | 0 |
| Go | panic | at run time, each access | what you write by hand | 0 |
| Java, C# | exception | at run time, each access | streams: objects per stage | 0 |
| Python | exception; negative counts from the end | at run time | a new list per stage, or generators | 0 |
| JavaScript | `undefined` | none | a new array per `.map` | 0 |
| Rust | panic, or `get` returns an `Option` | at run time, removed where the compiler can | iterators: usually one loop | 0 |
| Haskell | exception | at run time | one loop where the rules fire | 0 |
| Fortran, Lua, MATLAB | varies | varies | varies | 1 |

Rust is the nearest again: `t.get(i)` returning `Option` is this chapter's `maybe`, and its
iterators are fused by construction. The difference is that `t[i]` in Rust still compiles
with an unproven index and checks at run time.

The table-as-function idea is from the mathematical specification languages (Z, TLA+), and
the rule that takes no memory until needed is from APL (1962) and its descendants.

---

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
- **A header may be given its set**: `fn last(S, t ∈ Array(S)) (S)` works on tables of anything.
  A call may leave the set out, and it is then the whole kind of what is given.
- **Say how long a table can be** when you sum over it: `where len(t) <= 10^6`.
- **A rule, `array { e : i ∈ 0..n-1 }`, gives the value at each position.** Looking it up is
  calling it, so a rule used inside a program takes no memory, and chains of rules become one
  loop.
- **Two tables walked together need `where len(a) == len(b)`.**
- **`t[lo:hi]` is a segment**: positions `lo` up to, not including, `hi`. Nothing is copied.
  A part is a value: a choice may give one, and a loop may go round with one, as two numbers.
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
- **Binary search**: keep a segment and halve it each time, as `lo` and `hi` or as the half
  itself, `again(s[m + 1:])`. Carry the facts the compiler cannot find as a guard, and check
  termination yourself where it says "0 of 1".
- **For records, lists, trees and grids, hold positions where others hold pointers.** A table of
  tables may be written out, made by a rule or received; its rows may differ in length.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A store into one cell of a table of tables**, `g[1][2] := 5` ([chapter 15](state.md)): a whole row is stored at a
  time.
- **A fold run several elements at a time.** A sum or a comparison over a table is the kind of
  loop a processor's vector instructions do four or eight elements at once; the rule that says
  when that is correct is decided
  ([ADR 0085](../decisions/0085-a-vector-is-a-representation-of-a-table-and-a-fold-vectorizes-iff-it-is-a-homomorphism.md))
  and not built.
- **A part of a buffer as a loop's variable** ([§14.10](#thirty-steps-to-search-a-billion)): a part of a table is a value and may
  be one; a buffer, [chapter 15](state.md)'s table that is written, is a place, and its part may not yet
  ([spec/tables.md](../spec/tables.md) §14.5).
- **A table of a variant at an entry point** ([§14.11](#lists-records-and-grids-from-tables)): what crosses is not decided for each host.
- **A loop over a table's elements without an index**, and the comprehensions other languages
  have (filter, group), are researched and wait for programs that ask
  ([formers-research.md](../formers-research.md)).

The decisions behind the chapter, each with what was rejected: a table is a function on its
positions, and every data form is a function with a different domain
([spec/tables.md](../spec/tables.md), [spec/data.md](../spec/data.md)); one former for
collections ([ADR 0059](../decisions/0059-a-tag-is-a-quoted-symbol-and-collections-have-one-former.md));
a rule is stored at the program's edge, or where the author writes `alloc`
([0115](../decisions/0115-a-rule-at-an-exports-boundary-is-its-extension.md),
[0176](../decisions/0176-a-rule-at-a-hosts-argument-is-its-extension.md)); a table's set is a
claim about each element, owed at a call
([0170](../decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md)); each element is held
as narrowly as its set is proven
([0189](../decisions/0189-a-table-is-represented-position-by-position.md)); a part of a table
([0074](../decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md)); the
midpoint decided in Presburger arithmetic
([0148](../decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md)); the
order on tables ([0187](../decisions/0187-utf-8-is-an-isomorphism-and-the-order-is-its-pullback.md));
a table of numbers has one denominator
([0318](../decisions/0318-a-table-of-numbers-has-one-denominator.md)).

The table of [§14.11](#lists-records-and-grids-from-tables) is in Note G of A. A. Lovelace's notes to her translation of L. F. Menabrea,
"Sketch of the Analytical Engine Invented by Charles Babbage", *Scientific Memoirs* 3, 1843.

A set as a function's parameter is [ADR 0311](../decisions/0311-a-definition-over-sets-is-a-family.md),
and one that ends at a length or has a condition is
[0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md).
Strachey's notes are *Fundamental Concepts in Programming Languages*, lectures at the International
Summer School in Computer Programming, Copenhagen, August 1967, first printed in *Higher-Order and
Symbolic Computation* 13, 2000. Go's argument is Russ Cox's note *The Generic Dilemma* of 2009, and
generics came with Go 1.18 on 15 March 2022. What ML, C++, Rust and Java do I state from use, and did
not look up.

---

Next: [chapter 15](state.md), State. Building a table a piece at a time, and why a table still never
changes under you.

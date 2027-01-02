# 53. The sum of a table

A function of the logic says what a thing is ([chapter 52](induction.md)). This chapter uses one on the
loop every program has: the sum of a table. It ties the loop to its meaning with an invariant,
proves a fact about every sum, and does the same for a power computed quickly.

The examples are in [code/induction/](code/induction/). `go run docs/book/check.go docs/book/sums.md` re-runs every block.

## 53.1 The sum of a table

The last chapter's list of things that could not be said began with "the sum of this table is …". Here
it is said:

<!-- file docs/book/code/induction/sum.oro -->
```oro
use io

fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {
    loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
}

export fn main() { io.print_int(total(array { 71, 100, 58, 93 })) }
```

<!-- run go docs/book/code/induction/sum.oro -->
```
322
```

`sum(t, n)` is the sum of the first n elements, and `total`'s promise is that its answer is the sum of
all of them. No theorem is needed: the loop walks the table in the order `sum` does, so each turn is
`sum`'s equation, once.

[Chapter 14](tables.md) said the commonest mistake in a loop is being off by one. Start this one at 1 instead of 0:

<!-- part docs/book/code/induction/no-skip.oro -->
```oro
    loop i = 1, s = 0 invariant i <= len(t) && s == sum(t, i) {
```

<!-- gen go docs/book/code/induction/no-skip.oro -->
```
oro: total, line 6: a loop's invariant does not hold on entry: 1 <= len(t) && 0 == sum(t, 1)
```

This is a different kind of refusal from [chapter 14](tables.md)'s. Every index in that loop is inside the table.
The loop stops. It is perfectly safe, and it computes the wrong number. Only a program that says what
it *means* can be told so.

### Before the invariant is written

Nobody writes the loop and its invariant in one stroke. The loop comes first, and for a while the
invariant says only the easy half:

<!-- file docs/book/code/induction/no-half.oro -->
```oro
use io

fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

// the invariant says where i is, and not yet what s is
fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {
    loop i = 0, s = 0 invariant i <= len(t) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
}

export fn main() { io.print_int(total(array { 71, 100, 58, 93 })) }
```

<!-- gen go docs/book/code/induction/no-half.oro -->
```
oro: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t))
```

That is right, and it is also in the way: you would like to see the loop print 322 before you
spend an hour on what `s` is. [Chapter 46](proofs.md) had a flag for a claim not proven yet, `-checked`, which
tests it where it stands. It cannot test this one:

<!-- gen go docs/book/code/induction/no-half.oro -checked -->
```
oro: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t)), and -checked cannot run it: it speaks of sum, a function of the logic
```

`sum` is never run ([§52.2](induction.md#saying-what-a-thing-is)), so there is nothing to test `r` against. Nearly every claim in this
chapter speaks of such a function, which makes this the chapter where [chapter 46](proofs.md)'s other flag,
`-draft`, earns its place:

<!-- gen go docs/book/code/induction/no-half.oro -draft -->
```
note: main: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
note: a draft: 0 claim(s) are run where they stand, 1 are not checked
note:   not checked: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t)): it speaks of sum, a function of the logic
```

<!-- run go docs/book/code/induction/no-half.oro -draft -->
```
322
```

The draft is built and it runs. It says what it owes, by name: one claim, not checked. The rest
is held as strictly as ever. That `t[i]` is inside the table and that the loop ends are proven
here, with half an invariant, and would have been refused if they were not.

What does "not checked" let through? Give the draft the loop that starts at 1, with an invariant
that says as little:

<!-- part docs/book/code/induction/no-half-skip.oro -->
```oro
    loop i = 1, s = 0 invariant 0 <= i {
```

<!-- gen go docs/book/code/induction/no-half-skip.oro -draft -->
```
oro: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t))
```

It is refused, draft or not. For `main`'s four marks the loop gives 251 and their sum is 322, so
the claim is false, and the compiler found that out. A draft goes on past a claim that is *not
proven*. It does not go on past one that was *seen to be false*.

So a draft that builds has said two things. What it names may still be wrong, and nothing may
lean on it: a function that used `total(t)` as a place in another table, on the strength of that
claim, has the place tested when the program runs, as [chapter 46](proofs.md)'s `pick` had. And what it does
not name is proven. When the list is empty the flag changes nothing, and can go.

### A fact about every sum

Four marks out of 100, and their average. Can the average pass 100?

<!-- file docs/book/code/induction/no-average.oro -->
```oro
fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

export fn average(t ∈ Array(0..100)) (r ∈ Int) where 1 <= len(t) && len(t) <= 1000 ensure r <= 100 {
    s = loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
    s / len(t)
}
```

<!-- gen go docs/book/code/induction/no-average.oro -->
```
oro: average, line 8: the body does not establish its `ensure`, r <= 100
```

It cannot, and the reason is an induction: a sum of n marks is at most 100·n, since it was so for n − 1 of
them and one more adds at most 100. So that is the theorem:

<!-- file docs/book/code/induction/average.oro -->
```oro
fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

fn bounded(t ∈ Array(0..100), n ∈ Nat) () where n <= len(t) ensure 0 <= sum(t, n) && sum(t, n) <= 100 * n {
    if n > 0 { assert bounded(t, n - 1) }
}

export fn average(t ∈ Array(0..100)) (r ∈ Int) where 1 <= len(t) && len(t) <= 1000 ensure 0 <= r && r <= 100 {
    s = loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
    assert bounded(t, len(t))
    s / len(t)
}
```

<!-- gen go docs/book/code/induction/average.oro -->
```
note: average: 3 of 3 integer operations bounded; 1 of 1 loop(s) proven terminating
```

`bounded`'s table is an `Array(0..100)`, and that is part of the theorem. Used on a table of other
numbers it owes its set, as any call does:

<!-- part docs/book/code/induction/no-premise.oro -->
```oro
export fn f(t ∈ Array(0..1000)) (Int) {
    assert bounded(t, len(t))
    0
}
```

<!-- gen go docs/book/code/induction/no-premise.oro -->
```
oro: f, line 8: bounded's parameter t is in Array(0..100), which is not proven here
  false at: len(t) = 1
```

### A bank statement

A loop that fills a table can promise something of each position. After every entry of a bank
statement stands the balance, the sum so far:

<!-- file docs/book/code/induction/statement.oro -->
```oro
use io

fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

// b[j] is the balance after the first j + 1 entries
fn balances(t ∈ Array(-100..100)) (b ∈ Array(Int))
    where len(t) <= 1000
    ensure len(b) == len(t) && (∀ j ∈ 0..len(b) - 1 : b[j] == sum(t, j + 1))
{
    var b := array { 0 : _ ∈ 0..len(t) - 1 }
    loop i = 0, s = 0
        invariant 0 <= i && i <= len(t) && len(b) == len(t) && s == sum(t, i) &&
            (∀ j ∈ 0..i - 1 : b[j] == sum(t, j + 1))
    {
        i >= len(t) -> b
        else -> {
            b[i] := s + t[i]
            again(i + 1, s + t[i])
        }
    }
}

export fn main() {
    b = balances(array { 100, -30, -5, 60 })
    loop i = 0 {
        i >= len(b) -> ()
        else -> { io.print_int(b[i]); again(i + 1) }
    }
}
```

<!-- run go docs/book/code/induction/statement.oro -->
```
100
70
65
125
```

The invariant has two parts that speak of the sum, one of the running total and one of every balance
already written. It is [chapter 46](proofs.md)'s running maximum with a word for what is being kept.

### Any operation, once

The largest mark, the product of the marks and their sum are one loop with another operation in it, and so is what each of them means. [Chapter 46](proofs.md) named the operations a loop like this can take: a *monoid*, a
value and an operation that groups as one likes. `total` takes one, as any definition does, and is a function of the logic all the same:

<!-- file docs/book/code/induction/folds.oro -->
```oro
use io

set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }

fn total(m ∈ Monoid(Int), t ∈ Array(Int), n ∈ Nat) (Int) {
    if n == 0 { m.unit } else { m.op(total(m, t, n - 1), t[n - 1]) }
}

fn fold(m ∈ Monoid(Int), t ∈ Array(Int)) (r ∈ Int) ensure r == total(m, t, len(t)) {
    loop i = 0, a = m.unit invariant i <= len(t) && a == total(m, t, i) {
        i >= len(t) -> a
        else -> again(i + 1, m.op(a, t[i]))
    }
}

fn from(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) (Int) {
    if n == 0 { m.unit } else { m.op(from(m, t, k, n - 1), t[k + n - 1]) }
}

fn split(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) ()
    ensure total(m, t, k + n) == m.op(total(m, t, k), from(m, t, k, n))
{
    if n > 0 { split(m, t, k, n - 1) }
}

export fn main() {
    marks = array { 71, 100, 58, 93 }
    io.print_int(fold(record { unit : 0, op : fn(a, b) { a + b } }, marks))
    io.print_int(fold(record { unit : 1, op : fn(a, b) { a * b } }, marks))
}
```

<!-- run go docs/book/code/induction/folds.oro -->
```
322
38297400
```

`split` is the theorem worth having. The fold of a table is the operation of the folds of its two parts, wherever it is cut, so two workers may take a half each. It is proven once, of every monoid there is and
of those no one has thought of, by an induction whose step is the law of grouping.

Two papers lean on this theorem without stating it. In 2004 Jeffrey Dean and Sanjay Ghemawat
described *MapReduce*, the way Google folded more text than one machine holds on thousands of
machines: each machine folds its part, and the parts' answers are folded together. The paper asks
one thing of the operation where machines combine partial answers, that it be associative and
commutative. In 2009 Guy Steele told a conference of functional programmers that the fold from left
to right, the first loop they all learn, was "slightly harmful" for the same reason: it fixes an
order that an associative operation does not need, and a machine with many processors wants the
table cut. Both ask the programmer to see to the law. Here the law is the record's set, and the
cutting is a theorem a definition may use:

<!-- part docs/book/code/induction/halves.oro -->
```oro
// the fold of the first k
fn first(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat) (r ∈ Int) where k <= len(t) ensure r == total(m, t, k) {
    loop i = 0, a = m.unit invariant i <= k && a == total(m, t, i) {
        i >= k -> a
        else -> again(i + 1, m.op(a, t[i]))
    }
}

// the fold of the rest, from k on
fn rest(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat) (r ∈ Int) where k <= len(t) ensure r == from(m, t, k, len(t) - k) {
    loop i = 0, a = m.unit invariant i <= len(t) - k && a == from(m, t, k, i) {
        i >= len(t) - k -> a
        else -> again(i + 1, m.op(a, t[k + i]))
    }
}

// two workers, a half each, and their answers put together
fn halves(m ∈ Monoid(Int), t ∈ Array(Int)) (r ∈ Int) ensure r == total(m, t, len(t)) {
    k = len(t) / 2
    split(m, t, k, len(t) - k)
    m.op(first(m, t, k), rest(m, t, k))
}

export fn main() {
    marks = array { 71, 100, 58, 93 }
    io.print_int(halves(record { unit : 0, op : fn(a, b) { a + b } }, marks))
    io.print_int(halves(record { unit : 1, op : fn(a, b) { a * b } }, marks))
}
```

<!-- run go docs/book/code/induction/halves.oro -->
```
322
38297400
```

`first` and `rest` are the two workers, and each promises what it folded, in `total`'s and `from`'s
words. `halves` claims that their two answers, put together, are the fold of the whole table. The
line `split(m, t, k, len(t) - k)` is the theorem called at the cut, and it is the proof. Take the
line out, and the claim is what it would be in any other language, a hope:

<!-- gen go docs/book/code/induction/no-halves.oro -->
```
oro: halves, line 47: the body does not establish its `ensure`, r == total(m, t, len(t))
```

Nothing here runs on two processors: the halves are folded one after the other. What is proven is
that they may be, for every monoid, and that is the part the two papers left to the programmer.

The two parts keep their order, and a claim that forgets it says too much:

<!-- part docs/book/code/induction/no-swap.oro -->
```oro
    ensure total(m, t, k + n) == m.op(from(m, t, k, n), total(m, t, k))
```

<!-- gen go docs/book/code/induction/no-swap.oro -->
```
oro: split, line 25: the body does not establish its `ensure`, total(m, t, k + n) == m.op(from(m, t, k, n), total(m, t, k))
```

Of a sum it would be true. Putting one text after another is a monoid too, and there the second half
first is another text. A law that not every monoid has is no law of a monoid.

### The grid

[Chapter 14](tables.md) laid a grid out as one table, row after row: cell (row, col) is at position
`row * width + col`, and the program *tested* that this is inside. Surely it must be, if the table has
`height * width` cells, `row` is below `height` and `col` below `width`. It must, and it needs no
induction:

<!-- file docs/book/code/induction/grid.oro -->
```oro
export fn cell(grid ∈ Array(0..255), height ∈ 1..1000, width ∈ 1..1000, row ∈ 0..999, col ∈ 0..999) (Int)
    where len(grid) == height * width && row < height && col < width
{
    grid[row * width + col]
}
```

<!-- gen go docs/book/code/induction/grid.oro -->
```go
func InductionCell(v0 []byte, v1 int, v2 int, v3 int, v4 int) int {
    _ = v1
    return int(v0[((v3 * v2) + v4)])
}
```

The reason is that *more rows are at least as many cells*. `row + 1 <= height` is a fact and
`0 <= width` is another, and two facts may be multiplied: (row + 1)·width is at most height·width, the
number of cells. And `row * width + col` is below (row + 1)·width because `col < width`. The compiler
multiplies so where two products **share a factor**, as `row * width` and `height * width` do, and
where they do not it does not guess:

<!-- file docs/book/code/induction/no-squares.oro -->
```oro
export fn area(a ∈ 0..1000, b ∈ 0..1000) (Int) where a <= b {
    assert a * a <= b * b
    b * b - a * a
}
```

<!-- gen go docs/book/code/induction/no-squares.oro -->
```
oro: area, line 2: an `assert` does not follow at its point: a * a <= b * b
  known: 0 <= a, a <= 1000, 0 <= b, b <= 1000, a <= b
```

A square on the longer side is the larger one, and the compiler has been told that a ≤ b. But `a * a` and
`b * b` have no factor in common. Say the one that stands between them, which has one in common with each:

<!-- file docs/book/code/induction/squares.oro -->
```oro
export fn area(a ∈ 0..1000, b ∈ 0..1000) (Int) where a <= b {
    assert a * a <= a * b
    assert a * a <= b * b
    b * b - a * a
}
```

<!-- gen go docs/book/code/induction/squares.oro -->
```go
func InductionArea(v0 int, v1 int) int {
    return ((v1 * v1) - (v0 * v0))
}
```

So the first row of [§50.1](edge.md#the-edge-of-the-method)'s table of walls has a door in it: a step in the middle. An induction is for what
no number of such steps reaches, as every sum of [§53.1](#the-sum-of-a-table) was.

## 53.2 A power, quickly

To raise x to the 100th, multiply a hundred times:

<!-- file docs/book/code/induction/power.oro -->
```oro
use io

fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }

fn powers(x ∈ Int, a ∈ Nat, b ∈ Nat) () ensure pow(x, a + b) == pow(x, a) * pow(x, b) {
    if b > 0 { assert powers(x, a, b - 1) }
}

fn power(x ∈ Int, n ∈ 0..1000) (r ∈ Int) ensure r == pow(x, n) {
    loop i = 0, r = 1 invariant 0 <= i && i <= n && r == pow(x, i) {
        i >= n -> r
        else -> again(i + 1, r * x)
    }
}

export fn main() { io.print_int(power(3, 100)) }
```

<!-- run go docs/book/code/induction/power.oro -->
```
515377520732011331036461129765621272702107522001
```

(`powers` is the law of exponents from school, x^(a+b) = x^a · x^b. Nothing here uses it. It is in the
file because it is one line.)

There is a better way. x¹⁰⁰ is (x²)⁵⁰, which is (x⁴)²⁵, which is x⁴ · (x⁸)¹². Each step halves what is
left, so a hundred multiplications become ten. The rule is in Pingala's treatise on Sanskrit verse,
written before 200 BC, for counting the metres a line of n syllables can have. It is used today in
most web connections, with exponents of hundreds of digits, where a multiplication per unit would not
finish before the sun does.

It is also easy to get subtly wrong, and nothing in it looks like `pow`. The variable `b` is a base
that keeps changing, `k` an exponent that halves, `r` a product of a few odd-looking pieces. What stays
true is one equation: **what is done, times what is left, is the answer.**

<!-- file docs/book/code/induction/no-fast.oro -->
```oro
use io

fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }

fn power(x ∈ Int, n ∈ 0..1000) (r ∈ Int) ensure r == pow(x, n) {
    loop b = x, k = n, r = 1 invariant 0 <= k && r * pow(b, k) == pow(x, n) {
        k <= 0 -> r
        k % 2 == 0 -> again(b * b, k / 2, r)
        else -> again(b * b, k / 2, r * b)
    }
}

export fn main() { io.print_int(power(3, 100)) }
```

<!-- gen go docs/book/code/induction/no-fast.oro -->
```
oro: power, line 6: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= k && r * pow(b, k) == pow(x, n)
  known: 2 < b, 0 < r, 0 < k, k <= 100
```

The invariant is right and the program is right. What is missing is the idea the method rests on, that
x to the 2k is x·x to the k. `pow` takes one step at a time and the loop takes k steps at once, so
somebody must say that they meet, and it takes an induction to say it:

<!-- file docs/book/code/induction/fast.oro -->
```oro
use io

fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }

// x to the 2k is x times x, to the k
fn halves(x ∈ Int, k ∈ Nat) () ensure pow(x, 2 * k) == pow(x * x, k) {
    if k > 0 { assert halves(x, k - 1) }
}

fn power(x ∈ Int, n ∈ 0..1000) (r ∈ Int) ensure r == pow(x, n) {
    loop b = x, k = n, r = 1 invariant 0 <= k && r * pow(b, k) == pow(x, n) {
        k <= 0 -> r
        k % 2 == 0 -> { assert halves(b, k / 2); again(b * b, k / 2, r) }
        else -> { assert halves(b, k / 2); again(b * b, k / 2, r * b) }
    }
}

export fn main() { io.print_int(power(3, 100)) }
```

<!-- run go docs/book/code/induction/fast.oro -->
```
515377520732011331036461129765621272702107522001
```

An `assert` may stand in an arm before its `again`, as here: the step is proven and then the loop goes
round. This is how most real proofs look. You write the invariant, it is refused, you ask
*which idea of mine does the compiler not know*, and you write that idea down as a theorem. The
loop computes what it computed before. What changed is what is known about it.

`examples/logic/horner.oro` does the same for a polynomial: what it means, with a power in every term,
and Horner's rule for computing it, with none.

## What to remember

- **An invariant that says `s == f(i)`** ties a loop to its meaning. When it is refused and you
  believe it, the missing idea is a theorem.
- **While the invariant is not written, `-draft`** builds the program and names the claim it could
  not check. `-checked` cannot help: a function of the logic is never run.
- **A proof's last step may be a choice**, by any claim: a proof by cases.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#induction).

Next: [chapter 54](sorted.md), A sort and a sieve, proven.

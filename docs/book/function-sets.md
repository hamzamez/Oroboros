# 49. Sets of functions

A function may be a parameter, and its set is written as an arrow ([chapter 46](proofs.md)). This chapter
names such sets, puts several functions in one record with the laws they keep, and says a law once
for every function that should keep it.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go docs/book/function-sets.md` re-runs every block.

## 49.1 Naming a set of functions

A law written in every header that needs it is a law written many times. A set can be named with
parameters, `set F(S) = e`, and `F(Int)` is then e with `Int` for S, as a `set` without parameters
is its right side. A separation may range over functions, so the comparisons obeying the law are a
set like any other:

<!-- file docs/book/code/claims/no-before3.oro -->
```oro
use io

set Antisym(S) = set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure : ∀ u ∈ S : ∀ v ∈ S : c(u, v) == -c(v, u) }

fn before3(a ∈ Int, b ∈ Int, d ∈ Int, c ∈ Antisym(Int)) (Int)
    where c(a, b) <= 0 && c(b, d) <= 0
    ensure c(a, d) <= 0
{
    a
}

export fn main() {
    io.print_int(before3(1, 2, 3, fn(u, v) { u - v }))
}
```

<!-- gen go docs/book/code/claims/no-before3.oro -->
```
oro: before3, line 9: the body does not establish its `ensure`, c(a, d) <= 0
```

The message shows the name unfolded: the set is its law. And the law is not enough, since "a is
not after b, b is not after d" says nothing of a and d unless "not after" is transitive, a second
law. The two together make c a *total preorder*, and the library names that set once,
`Preorder(S)` in `lib/order.oro`:

<!-- file docs/book/code/claims/before3.oro -->
```oro
use io
use order

fn before3(a ∈ Int, b ∈ Int, d ∈ Int, c ∈ order.Preorder(Int)) (Int)
    where c(a, b) <= 0 && c(b, d) <= 0
    ensure c(a, d) <= 0
{
    a
}

export fn main() {
    io.print_int(before3(1, 2, 3, fn(u, v) { u - v }))
    io.print_int(before3(5, 2, 1, fn(u, v) { v - u }))
}
```

<!-- run go docs/book/code/claims/before3.oro -->
```
1
5
```

A total preorder is a ranking: there is a number for each value, its rank, and c compares the
ranks. So where a definition only compares c's answers with 0, as here, the compiler reads c(a, b)
≤ 0 as "a's rank is at most b's" and transitivity is the integers' own; a chain of sixteen
comparisons is decided at once, where reading the second law at every three of its seventeen
values would be 4,913 instances. It reads c that way only after proving, from c's laws and nothing
else, that they make it a total preorder: the name `Preorder` is a convenience, and a set spelled
differently with the same laws is read the same way, while `Antisym` is not.

A comparison need not range over every integer. `order.Preorder(0..9)` holds the comparisons whose
laws hold on 0..9, and says nothing of any other value. So the ranking is used only where the
compiler knows both arguments are in the set: here `b` may be any integer, and the chain through
it proves nothing:

<!-- file docs/book/code/claims/no-outside.oro -->
```oro
use io
use order

fn before3(a ∈ 0..9, b ∈ Int, d ∈ 0..9, c ∈ order.Preorder(0..9)) (Int)
    where c(a, b) <= 0 && c(b, d) <= 0
    ensure c(a, d) <= 0
{
    a
}

export fn main() {
    io.print_int(before3(1, 2, 3, fn(u, v) { u - v }))
}
```

<!-- gen go docs/book/code/claims/no-outside.oro -->
```
oro: before3, line 8: the body does not establish its `ensure`, c(a, d) <= 0
```

With `b ∈ 0..9` it is proven, as `before3` was over `Int`.

Here is the ranking at work on a whole algorithm: two tables, each sorted by c, merged into one
sorted by c. The merge takes the smaller head each step, the left table's on a tie. Its invariant
says what is placed so far is sorted, and is at most everything neither table has given yet:

<!-- file docs/book/code/claims/merge.oro -->
```oro
use io
use order

fn merge(x ∈ Array(Int), y ∈ Array(Int), c ∈ order.Preorder(Int)) (r ∈ Array(Int))
    where (∀ p ∈ 0..len(x) - 1 : ∀ q ∈ 0..len(x) - 1 : p <= q ⇒ c(x[p], x[q]) <= 0) &&
          (∀ p ∈ 0..len(y) - 1 : ∀ q ∈ 0..len(y) - 1 : p <= q ⇒ c(y[p], y[q]) <= 0)
    ensure len(r) == len(x) + len(y) &&
           (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ c(r[p], r[q]) <= 0)
{
    var b := array { 0 : _ ∈ 0..len(x) + len(y) - 1 }
    loop i = 0, j = 0
        invariant 0 <= i && i <= len(x) && 0 <= j && j <= len(y) &&
            (∀ p ∈ 0..i + j - 1 : ∀ q ∈ 0..i + j - 1 : p <= q ⇒ c(b[p], b[q]) <= 0) &&
            (∀ p ∈ 0..i + j - 1 : ∀ s ∈ i..len(x) - 1 : c(b[p], x[s]) <= 0) &&
            (∀ p ∈ 0..i + j - 1 : ∀ s ∈ j..len(y) - 1 : c(b[p], y[s]) <= 0)
    {
        i < len(x) && j < len(y) && c(x[i], y[j]) <= 0 -> { b[i + j] := x[i]; again(i + 1, j) }
        i < len(x) && j < len(y) -> { b[i + j] := y[j]; again(i, j + 1) }
        i < len(x) -> { b[i + j] := x[i]; again(i + 1, j) }
        j < len(y) -> { b[i + j] := y[j]; again(i, j + 1) }
        else -> b
    }
}

export fn main() {
    r = merge(array { 1, 4, 9 }, array { 2, 3, 10, 11 }, fn(u, v) { u - v })
    loop k = 0 {
        k < len(r) -> { io.print_int(r[k]); again(k + 1) }
        else -> ()
    }
    // by the last digit, ties to the left table: 21 before 31 before 11
    s = merge(array { 10, 21, 31 }, array { 11, 2 }, fn(u, v) { u % 10 - v % 10 })
    loop k = 0 {
        k < len(s) -> { io.print_int(s[k]); again(k + 1) }
        else -> ()
    }
}
```

<!-- run go docs/book/code/claims/merge.oro -->
```
1
2
3
4
9
10
11
10
21
31
11
2
```

The `ensure` is proven once, for every comparison in `order.Preorder(Int)`, and each call owes only
the `where`: its two tables sorted by the λ it passes. The second call sorts by the last digit, and
21, 31 and 11 tie: the merge keeps them in order, the left table's first, which is what makes a sort
built from it stable.

A whole sort needs one more idea. The library's `sort.by` ([chapter 18](state.md)) merges runs of width 1, then 2, 4, …, and a run starts
at a multiple of the width: "w divides s" for an unknown w is not linear, so no claim over the
positions alone says where the runs are. A table can: `rs[i]`, the start of the run position i is
in, written beside each merge, makes "a run is sorted" the linear `i <= j && rs[i] == rs[j] ⇒
c(a[i], a[j]) <= 0`. [lib/sort.oro](../../lib/sort.oro) is written so, and `sort.by` promises that its result
is in order, proven once for every order there is. Nothing the program computes reads `rs`: only its
invariants and assertions do. A table only the claims read is the logic's, and the logic never
prints, so once every claim is decided the compiler takes the table out with what wrote it, and
the Go it prints is the sort without its proof: two tables, and no trace of `rs`. (A sort promises
more than order, that nothing is lost. Saying that takes a way to *count*, and [chapter 52](induction.md) has it.)

### A record of functions, with its laws

Some laws are about more than one thing. Adding up a table needs an operation and a place to start, and the two belong together: 0 changes nothing when it is added, 1 changes nothing when it is multiplied by. A
value and an operation with those laws, and with the grouping of the operands free, are a *monoid*. It is a record, and its set is a separation over records:

<!-- file docs/book/code/claims/monoid.oro -->
```oro
use io

set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }

fn combine(t ∈ Array(Int), m ∈ Monoid(Int)) (Int) {
    loop i = 0, a = m.unit { i == len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }
}

fn regrouped(x ∈ Int, y ∈ Int, z ∈ Int, m ∈ Monoid(Int)) (r ∈ Int)
    ensure r == m.op(x, m.op(y, z))
{
    m.op(m.op(x, y), z)
}

sum = record { unit : 0, op : fn(a, b) { a + b } }
product = record { unit : 1, op : fn(a, b) { a * b } }

export fn main() {
    io.print_int(combine(array { 3, 4, 5 }, sum))
    io.print_int(combine(array { 3, 4, 5 }, product))
    io.print_int(regrouped(1, 2, 3, sum))
}
```

<!-- run go docs/book/code/claims/monoid.oro -->
```
12
60
6
```

`regrouped` is proven from the law of grouping, once, for every monoid. A call owes the laws of the record it gives. Start the product at 0, and every total would be 0; the call that would answer it is refused:

<!-- part docs/book/code/claims/no-monoid.oro -->
```oro
product = record { unit : 0, op : fn(a, b) { a * b } }
```

<!-- gen go docs/book/code/claims/no-monoid.oro -->
```
oro: main, line 22: combine's `where` is false at a call: combine requires ∀ a ∈ Int : m.op(m.unit, a) == a && m.op(a, m.unit) == a, which does not hold
```

The word is algebra's, and programmers took it with the thing. Haskell's library has a class called
`Monoid`, an operation and a unit, and its page lists the same two laws under the words "instances
should satisfy the following". They are sentences on a page. No compiler reads them, and a programmer
who declares a monoid that is none is told nothing. Here the laws are the set, so they are asked of
each record at the call that gives it.

The laws catch the operations that only look like the others. The largest of a table is a loop of the
same shape, and it is tempting to start it at 0:

<!-- part docs/book/code/claims/no-largest.oro -->
```oro
largest = record { unit : 0, op : fn(a, b) { if a >= b { a } else { b } } }
```

<!-- gen go docs/book/code/claims/no-largest.oro -->
```
oro: main, line 22: combine's `where` is false at a call: combine requires ∀ a ∈ Int : m.op(m.unit, a) == a && m.op(a, m.unit) == a, which does not hold
```

It is the first law again, and it is right: the larger of 0 and −5 is 0, so 0 changes something. A
table of debts would have answered 0 for its largest, a number that is not in it. Over all the
integers the larger of two has no unit at all, since there is no smallest integer to start from. Over
the numbers from 0 up it has one, and `Monoid` takes the set as its argument for exactly this:

<!-- file docs/book/code/claims/largest.oro -->
```oro
use io

set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }

// the same loop, over the numbers from 0 up
fn combine(t ∈ Array(Nat), m ∈ Monoid(Nat)) (Nat) {
    loop i = 0, a = m.unit { i == len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }
}

largest = record { unit : 0, op : fn(a, b) { if a >= b { a } else { b } } }

export fn main() {
    io.print_int(combine(array { 3, 14, 5 }, largest))
}
```

<!-- run go docs/book/code/claims/largest.oro -->
```
14
```

The same record, refused as a `Monoid(Int)`, is a `Monoid(Nat)`: whether a thing is a monoid depends
on the set it is one over. The loop answers a `Nat` and says no invariant: the record's own header
says that `op` answers in `Nat`, and what a function claims of its answer is tried as its loop's
invariant.

The second law has its own catch. Subtraction has no unit on the left, since 0 − 5 is not 5. Give it
one by hand, so that 0 on either side changes nothing, and the first law holds:

<!-- part docs/book/code/claims/no-minus.oro -->
```oro
minus = record { unit : 0, op : fn(a, b) { if a == 0 { b } else { if b == 0 { a } else { a - b } } } }
```

<!-- gen go docs/book/code/claims/no-minus.oro -->
```
oro: main, line 22: combine requires ∀ a ∈ Int : ∀ b ∈ Int : ∀ c ∈ Int : m.op(m.op(a, b), c) == m.op(a, m.op(b, c)), which does not follow here
```

(5 − 3) − 1 is 1 and 5 − (3 − 1) is 3, so the grouping is not free, and a total would depend on which
end of the table the loop began at. The message says *does not follow* where the first said *does
not hold*: there the compiler had a number that breaks the law, and here it has no proof of it, which
is as much of a refusal ([§50.2](edge.md#sound-and-not-complete)).

### A law said once

`Monoid` above writes its two laws out in full. A second set that wanted the same two and one more
would write them out again, and a refusal quotes a whole formula back. A law can be given a name
instead:

<!-- file docs/book/code/claims/laws.oro -->
```oro
use io

// each law said once: a formula with a name
fn neutral(S, unit, op) { ∀ a ∈ S : op(unit, a) == a && op(a, unit) == a }
fn associative(S, op) { ∀ a, b, c ∈ S : op(op(a, b), c) == op(a, op(b, c)) }
fn commuting(S, op) { ∀ a, b ∈ S : op(a, b) == op(b, a) }

// a set is its record and the names of its laws
set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } : neutral(S, m.unit, m.op) && associative(S, m.op) }
set Commutative(S) = set { m ∈ Monoid(S) : commuting(S, m.op) }

fn combine(t ∈ Array(Int), m ∈ Monoid(Int)) (Int) {
    loop i = 0, a = m.unit { i >= len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }
}

// the order of two may be turned, where the law says so
fn turned(x ∈ Int, y ∈ Int, m ∈ Commutative(Int)) (r ∈ Int) ensure r == m.op(y, x) { m.op(x, y) }

sum = record { unit : 0, op : fn(a, b) { a + b } }
product = record { unit : 1, op : fn(a, b) { a * b } }
either = record { unit : 0, op : fn(a, b) { a | b } }

export fn main() {
    io.print_int(combine(array { 3, 4, 5 }, sum))
    io.print_int(combine(array { 3, 4, 5 }, product))
    io.print_int(combine(array { 3, 4, 5 }, either))
    io.print_int(turned(2, 5, sum))
}
```

<!-- run go docs/book/code/claims/laws.oro -->
```
12
60
7
7
```

Three things are new in the first lines.

- **A function whose body is a formula.** `neutral(S, unit, op)` answers yes or no. Nothing ever
  runs it, and nothing could: "for every `a` in `Int`" has no end. It exists to be named in a set,
  and in a refusal.
- **A set as an argument.** Its first parameter is the set the law is about, so the same three
  lines serve `Monoid(Int)` and `Monoid(Nat)`.
- **`∀ a, b, c ∈ S`** is "for every `a`, `b` and `c` in `S`": one `∀` may name several things.

The sets then read as sentences. `Monoid(S)`: the records whose unit is neutral and whose `op` is
associative. `Commutative(S)`: the monoids whose `op` commutes. The second adds a law to the first
and writes nothing twice.

A refusal names the law. The product started at 0 again:

<!-- gen go docs/book/code/claims/no-laws.oro -->
```
oro: main, line 25: combine's `where` is false at a call: combine requires neutral(Int, 0, m.op), which does not hold
```

In the parentheses is what the law was asked of: the integers, the unit 0, and the record's `op`.
And an operation whose order matters, "the first of two that is not 0", given to `turned`:

<!-- gen go docs/book/code/claims/no-laws-order.oro -->
```
oro: main, line 27: turned's `where` is false at a call: turned requires commuting(Int, m.op), which does not hold
```

The third record, `either`, joins numbers by `|`, [chapter 38](bits.md)'s "or" of bits. Its laws are decided for
numbers of any size, because a law written with `&`, `|` and `⊕` alone is true of numbers exactly
when it is true of one bit, and one bit has two values to try.

Such a record is given to a definition and is nothing more: it is no value of the running program, so it goes in no table and no definition gives one back. Nothing is paid for it either. Where the table is
known only while the program runs, the Go that `combine` becomes is a loop with an addition in it, and no record, no function and no call.

## What to remember

- **A law is said once**, as a function whose body is a formula, `fn associative(S, op) { ∀ a, b, c
  ∈ S : … }`, and a set is its record and the names of its laws. A refusal names the law.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#proofs).

Next: [chapter 50](edge.md), The edge of the method.

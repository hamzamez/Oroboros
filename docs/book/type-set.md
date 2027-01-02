# 51. A type is a set

Part 1 wrote `n ∈ 0..9` and `s ∈ String` in the same place and never said they were the same kind of
thing. They are. This chapter is the one sentence behind every header in the book: a type is a set,
and a type error is the coarsest kind of refused membership.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go docs/book/type-set.md` re-runs every block.

## 51.1 A type is a set

One more thing was quietly true all along. This book has never used the word *type* for
something separate from *set*. In `fn f(n ∈ 0..9, s ∈ String, t ∈ Array(Int))`, the three
things after `∈` are all sets, written in the same place in the same way: a range, a named
set, a set of tables. There is no second language for types.

The coarse sets are checked first, and a mismatch between them is what other languages call
a type error:

<!-- file docs/book/code/claims/no-text.oro -->
```oro
export fn plus(n ∈ 0..9) (Int) { n + "one" }
```

<!-- gen go docs/book/code/claims/no-text.oro -->
```
oro: plus, line 1: in argument 2 of `+`: a string literal is String, but Int is required here
```

<!-- file docs/book/code/claims/no-number.oro -->
```oro
export fn name(n ∈ 0..9) (String) { n }
```

<!-- gen go docs/book/code/claims/no-number.oro -->
```
oro: name: its answer: n is Int, but String is required here
```

<!-- file docs/book/code/claims/no-table.oro -->
```oro
export fn bump(t ∈ Array(Int)) (Int) { t + 1 }
```

<!-- gen go docs/book/code/claims/no-table.oro -->
```
oro: bump, line 1: in argument 1 of `+`: t is a table, but Int is required here
```

"`n` is Int, but String is required here": a number is not a member of the set of strings. That
is the same *kind* of statement as "5 is not a member of 0..3", only coarser, and settled by
a cheaper check that needs no arithmetic. A classical type system is the part of this
chapter that stops at the coarse sets. This language keeps going.

Sets are built with the notation [chapter 5](integers.md) began:

| written | the set |
|---|---|
| `Int`, `Nat`, `Bool`, `String`, `F64` | the basic ones |
| `lo..hi`, `lo..`, `..hi` | a range of integers |
| `D(k, lo..hi)` | decimals with `k` places ([chapter 7](numbers.md)) |
| `Array(S)` | tables with elements in `S` |
| `S × T` | pairs ([chapter 11](data.md)) |
| `'a ∪ 'b(T)` | a variant ([chapter 11](data.md)) |
| `set { x ∈ S : φ }` | the members of `S` for which φ holds |
| `set { e : x ∈ S }` | the values of `e`, as x ranges over `S` |

The last two are the general ones, and they are how mathematics writes a set. The first of them is by
a property:

<!-- file docs/book/code/claims/types.oro -->
```oro
set Small = set { n ∈ Int : 0 <= n && n < 10 }

export fn twice(n ∈ Small) (0..18) { n + n }
```

<!-- gen go docs/book/code/claims/types.oro -->
```go
func ClaimsTwice(v0 int) int {
    return (v0 + v0)
}
```

`Small` is "the integers `n` with `0 <= n < 10`", and the compiler read it as the range
0..9: `n + n` was proven in 0..18. A set written by a property is a claim like any other.
Its formula becomes a fact where a value is known to be in the set, and an obligation where
a value must be shown to be.

The other is by a formula for the elements. The even numbers up to 100 are twice the numbers up to
50:

<!-- file docs/book/code/claims/multiples.oro -->
```oro
set Even = set { 2 * k : k ∈ 0..50 }

export fn half(n ∈ Even) (r ∈ 0..50) ensure 2 * r == n { n / 2 }

export fn both(a ∈ Even, b ∈ Even) (set { 2 * k : k ∈ 0..100 }) { a + b }
```

<!-- gen go docs/book/code/claims/multiples.oro -->
```
note: half: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
…
note: both: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
```

`half` loses nothing, and is proven to lose nothing, because `n` is even. `both` proves that two even
numbers make an even number. And a caller that may hold an odd number is told what is missing, as
arithmetic:

<!-- file docs/book/code/claims/no-multiples.oro -->
```oro
set Even = set { 2 * k : k ∈ 0..50 }

fn half(n ∈ Even) (r ∈ 0..50) ensure 2 * r == n { n / 2 }

export fn next(n ∈ 0..20) (Int) { half(n + 1) }
```

<!-- gen go docs/book/code/claims/no-multiples.oro -->
```
oro: next, line 5: half requires n % 2 == 0, which does not follow here
  known: 0 <= n, n <= 20
  false at: n = 0
  run at n = 0: false there
```

Membership is a test as well, [chapter 5](integers.md)'s `∈`, so `if n + 1 ∈ Even { half(n + 1) } else { 0 }` compiles.

A set with a property may stand inside another set. The sudoku's `Option(Board)` is *a table of exactly 81
digits, or nothing*, and a table one cell short is not in it:

<!-- file docs/book/code/claims/no-board.oro -->
```oro
set Board = set { b ∈ Array(0..9) : len(b) == 81 }

fn blank(d ∈ 0..9) (Option(Board)) { if d == 0 { 'none } else { 'some(array { d : _ ∈ 0..79 }) } }

export fn count(d ∈ 0..9) (Int) { case blank(d) { 'some(b) -> b[80]; 'none -> 0 } }
```

<!-- gen go docs/book/code/claims/no-board.oro -->
```
oro: blank, line 3: the body does not establish its `ensure`, result ∈ Option(set { b ∈ Array(0..9) : len(b) == 81 })
```

With `0..80` it compiles, and then `b[80]` in `count` needs no test: whoever holds a `Board` knows its
length.

### Sets put together

Three signs make a set of two sets, and each has one meaning, said by membership:

| written | `x` is in it when |
|---|---|
| `A ∪ B` | `x` is in `A` or in `B` |
| `A ∩ B` | `x` is in `A` and in `B` |
| `A ∖ B` | `x` is in `A` and not in `B` |

[Chapter 5](integers.md) used `∖` on ranges, `-9..9 ∖ 0..0`, and [chapter 11](data.md) used `∪` to list a variant's tags. They are
the same three signs on every kind of set. Two sets by a property:

<!-- file docs/book/code/claims/no-joined-sets.oro -->
```oro
use io

set Even = set { n ∈ Int : n mod 2 == 0 }
set Third = set { n ∈ Int : n mod 3 == 0 }

fn sixth(n ∈ Even ∩ Third) (Int) { n / 6 }          // in both
fn either(n ∈ Even ∪ Third) (Int) { n }             // in one of them, or both
fn even_only(n ∈ Even ∖ Third) (Int) { n }          // in the first and not in the second

export fn main() {
    io.print_int(sixth(4))
    io.print_int(either(9))
    io.print_int(even_only(4))
}
```

<!-- gen go docs/book/code/claims/no-joined-sets.oro -->
```
oro: main, line 11: sixth's `where` is false at a call: sixth requires n mod 3 == 0, which is false, with n = 4
```

4 is even and no multiple of 3, so it is not in both, and the refusal names the half that fails. With
`sixth(12)`:

<!-- run go docs/book/code/claims/joined-sets.oro -->
```
2
9
4
```

There is nothing new for the compiler to learn here. `n ∈ Even ∩ Third` is `n ∈ Even && n ∈ Third`,
which is [chapter 4](choice.md)'s `&&` over two claims it already knew how to ask and how to use. `∪` is `||`,
and `∖` is `&& !`.

On a variant, a difference takes tags away:

<!-- file docs/book/code/claims/no-colours.oro -->
```oro
use io

set Colour = 'red ∪ 'green ∪ 'blue
set Warm = Colour ∖ 'blue

fn name(c ∈ Warm) (String) { case c { 'red -> "red"; 'green -> "green" } }

export fn main() { io.print_line(name('blue)) }
```

<!-- gen go docs/book/code/claims/no-colours.oro -->
```
oro: main, line 8: name's `where` is false at a call: name requires c != 'blue, which does not hold
```

With `name('green)` it prints `green`.

Look at the `case`: two arms, for a variant of three tags, and no `else`. That the arms cover the
value is a claim like any other, and here the set proves it: no value of `Warm` is `'blue`, so no
arm for it is owed. An arm that *is* owed is still asked for. Without `'green`:

<!-- part docs/book/code/claims/no-colours-arm.oro -->
```oro
fn name(c ∈ Warm) (String) { case c { 'red -> "red" } }
```

<!-- gen go docs/book/code/claims/no-colours-arm.oro -->
```
oro: name, line 6: case on Colour is not exhaustive: green is unmatched. Add it a clause, or an `else`
```

On records, an intersection narrows each part, since a record is in a set of records when each part
is in its own set ([§13.3](records.md#each-label-once-every-label-given)):

<!-- file docs/book/code/claims/no-record-meet.oro -->
```oro
use io

set Small = record { width ∈ 0..9, height ∈ 0..9 }
set Wide = record { width ∈ 5..99, height ∈ 0..99 }

fn area(s ∈ Small ∩ Wide) (Int) { s.width * s.height }

export fn main() { io.print_int(area(record { width : 3, height : 2 })) }
```

<!-- gen go docs/book/code/claims/no-record-meet.oro -->
```
oro: main, line 8: area's parameter s.width is declared in 5..9, and a call passes 3
```

The compiler worked the two ranges out: a width in 0..9 and in 5..99 is in 5..9. A width of 7 is
accepted, and the program prints 14.

An intersection never *adds* a label. A set of records means exactly its labels ([§13.4](records.md#the-order-is-not-part-of-it)), so nothing
is in two of them with different labels, and the compiler says so where the header is written:

<!-- file docs/book/code/claims/no-record-labels.oro -->
```oro
use io

fn both(r ∈ record { a ∈ Int } ∩ record { b ∈ Int }) (Int) { r.a }

export fn main() { io.print_int(both(record { a : 1, b : 2 })) }
```

<!-- gen go docs/book/code/claims/no-record-labels.oro -->
```
oro: both: its header's parameter r is in both record { a ∈ Int } and record { b ∈ Int }, and nothing is: they are sets of different kinds, so the set is empty (ADR 0308)
```

A record with both labels is written as one, `record { a ∈ Int, b ∈ Int }`.

The same holds of any two sets of different kinds. Nothing is both a number and a text, so
`Int ∩ String` is empty and refused in the same words. And the union of two kinds is refused for
another reason:

<!-- file docs/book/code/claims/no-either-kind.oro -->
```oro
use io

fn show(x ∈ Int ∪ String) () { io.print_int(1) }

export fn main() { show(3) }
```

<!-- gen go docs/book/code/claims/no-either-kind.oro -->
```
oro: show: its header's parameter x is a value of Int or of String, and those are sets of different kinds: which of them it is of has to be said when the program runs, by a constructor each, `set Either = 'one(Int) ∪ 'other(String)` (ADR 0308)
```

A number and a text are kept differently in memory, so a value that may be either has to carry a
mark saying which. That mark is a tag, and [chapter 11](data.md)'s variant is how a program writes it. The
refusal gives the line.

### A set given to a call

[Chapter 14](tables.md) gave a function its set, `last(Int, t)` and `last(0..9, t)`, and ended on a set whose
end is a length, `0..len(names) - 1`, with a promise that this chapter would say what a caller
owes for it when the tables arrive at run time. It owes what it always owed, that every entry is
in the set, and here nothing says so:

<!-- file docs/book/code/claims/no-places.oro -->
```oro
fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

export fn winner(names ∈ Array(String), order ∈ Array(0..1000)) (String) where len(order) > 0 {
    names[last(0..len(names) - 1, order)]
}
```

<!-- gen go docs/book/code/claims/no-places.oro -->
```
oro: winner, line 4: last requires t ∈ Array(S), which does not follow here
  known: 0 < len(order)
  false at: len(names) = 0, len(order) = 1
```

`S` is the header's name for the set that was given, the places in `names`. The counter-example is
the plainest there is: no names at all and one entry in `order`, which then cannot be a place.
The caller of `winner` has to promise that each entry is one, and [§48.1](table-claims.md#claims-about-a-table)'s `∀` says it:

<!-- file docs/book/code/claims/places.oro -->
```oro
fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

export fn winner(names ∈ Array(String), order ∈ Array(0..1000)) (String)
    where len(order) > 0 && (∀ i ∈ 0..len(order) - 1 : order[i] < len(names)) {
    names[last(0..len(names) - 1, order)]
}
```

<!-- gen go docs/book/code/claims/places.oro -->
```go
func ClaimsWinner(v0 []string, v1 []uint16) string {
    return v0[int(v1[(len(v1) - 1)])]
}
```

`last` answers a member of the set it was given, so its answer is a place in `names`, and the
indexing is proven. Nothing of the set is in the Go. A set is given only while compiling
([§15.1](table-work.md#functions-over-tables)), and that stays true of one whose end is known to the run alone: the number `len(names)`
is the program's, and "is at most `len(names) - 1`" is a condition, which is erased like any
other claim.

The set may be any that is written with a condition. Here is a table of even numbers, with one
that is not:

<!-- file docs/book/code/claims/no-even-given.oro -->
```oro
use io

fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }

export fn main() {
    io.print_int(last(set { x ∈ Nat : x % 2 == 0 }, array { 4, 10, 43 }))
}
```

<!-- gen go docs/book/code/claims/no-even-given.oro -->
```
oro: main, line 6: last's `where` is false at a call: last requires t ∈ Array(S), which is false, with t = array { 4, 10, 43 }
```

And with 42 for 43, the answer of `last` is even, which is exactly what `half` asks:

<!-- file docs/book/code/claims/even-given.oro -->
```oro
use io

fn last(S, t ∈ Array(S)) (S) where len(t) > 0 { t[len(t) - 1] }
fn half(n ∈ set { x ∈ Nat : x % 2 == 0 }) (Nat) { n / 2 }

export fn main() {
    io.print_int(half(last(set { x ∈ Nat : x % 2 == 0 }, array { 4, 10, 42 })))
}
```

<!-- run go docs/book/code/claims/even-given.oro -->
```
21
```

How can `last` be right for a set its author never saw? It was proven once, for every set at
once, and the proof never looked inside an element: `last` only moves one out of the table. A
function that does no more than move, compare for equality and store its elements cannot make a
new one, so whatever was true of every element of the table is true of its answer. John Reynolds
proved that in 1983, and Philip Wadler's 1989 paper gave it the name it goes by, *Theorems for
free!*: from a function's header alone, with its set left open, a theorem about what it can do.
A function that asks what its set is, as [chapter 61](every-set.md)'s do, is not covered by it, and [§62.3](every-set-more.md#what-it-costs-and-what-a-set-cannot-say) shows
the refusal.

## What to remember

- **A type is a set.** A type error is the coarsest kind of refused membership. A set may be given
  by a property, `set { x ∈ S : φ }`, or by a formula, `set { e : x ∈ S }`, and stand inside another.
- **`∪`, `∩` and `∖` mean "or", "and" and "and not" of membership**, on every kind of set. Two sets
  of different kinds meet in nothing, and their union needs a tag.
- **A set given to a call may have a condition**, `last(set { x ∈ Nat : x % 2 == 0 }, t)`, or end
  at a length. The caller owes that every element is in it, and the answer is in it.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#proofs).

Next: [chapter 52](induction.md), Theorems with names.

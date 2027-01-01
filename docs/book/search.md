# 16. Searching a table

To find a value in a table, look at every position: a million looks for a million values. Where
the table is in order there is a better way, as old as the dictionary, and this chapter is about
it: what it is, why it is hard to get right, and what the compiler proves of it.

The examples are in [code/tables/](code/tables/). `go run docs/book/check.go docs/book/search.md`
re-runs every block.

## 16.1 Thirty steps to search a billion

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
years, found in 2006, and [chapter 5](integers.md) told the story.

Now the second arm, which is this language talking. It is a guard of [chapter 9](loop.md)'s kind: it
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
each go round ([chapter 9](loop.md) [§10.1](loop-trust.md#where-again-may-stand)), it can be bound once, and this is the form to write:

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
[Chapter 5](integers.md) [§34.1](unsigned.md#the-other-half-of-the-word-and-a-famous-bug) showed what the compiler does there: it writes the index as a formula of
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
it reads the guard: past it `m >= lo` and `m < hi`, so `m + 1` is above `lo`. [Chapter 9](loop.md) said to read that
count and look again at any loop it does not vouch for.

Binary search is famous for being easy to describe and hard to get right. A study in the
1980s found that most professional programmers, given hours, wrote it with a bug. The usual
ones are an access one past the end and a loop that never ends. The first of those cannot
happen here. The second shows in the count: write `again(m, hi)` for `again(m + 1, hi)` in the plain
form, the classic mistake, and the count no longer says that every loop is proven.

## 16.2 Going on with the half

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

## What to remember

- **Binary search**: keep a segment and halve it each time, as `lo` and `hi` or as the half
  itself, `again(s[m + 1:])`. Carry the facts the compiler cannot find as a guard, and check
  termination yourself where it says "0 of 1".

## Exercises

1. Write `position`, which looks at every position of a table and answers where a value first
   stands, or nothing. Print the answer for a value that is there and for one that is not.

### Answers

<!-- file docs/book/code/tables/ex-position.oro -->
```oro
use io

fn position(t ∈ Array(0..1000), x ∈ 0..1000) {
    loop i = 0 {
        i >= len(t) -> 'none
        t[i] == x -> 'some(i)
        else -> again(i + 1)
    }
}

fn show(p) {
    case p {
        'some(i) -> io.print_int(i)
        'none -> io.print_line("not there")
    }
}

export fn main() {
    show(position(array { 30, 10, 20 }, 20))
    show(position(array { 30, 10, 20 }, 5))
}
```

<!-- run go docs/book/code/tables/ex-position.oro -->
```
2
not there
```

This is the search that needs no order, and it is the one to write until a table is large.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#tables).

Next: [chapter 17](rows.md), Tables of records, and grids.

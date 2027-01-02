# 48. Claims about tables

A claim with `∀` speaks of every value of a set ([chapter 46](proofs.md)). The set it is most often said
of is a table's positions: *every element before `i` is smaller*, *this table is sorted*. This chapter
is about such claims, a search proven with them, and a table that a function fills.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go docs/book/table-claims.md` re-runs every block.

## 48.1 Claims about a table

A `∀` may range over a table's positions, and say something about the elements there. A table is
*sorted* when every element is at most every element after it:

    ∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j]

Then its first element is its least. As a `where`, the sortedness is owed at every call, and the
table here is not sorted:

<!-- file docs/book/code/claims/no-least.oro -->
```oro
use io

fn least(a ∈ Array(Int)) (r ∈ Int)
    where len(a) >= 1 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])
    ensure ∀ k ∈ 0..len(a)-1 : r <= a[k]
{
    a[0]
}

export fn main() { io.print_int(least(array { 3, 1, 2 })) }
```

<!-- gen go docs/book/code/claims/no-least.oro -->
```
oro: main, line 10: least's `where` is false at a call: least requires 0 <= 1 ⇒ a(0) <= a(1), which is false, with a = array { 3, 1, 2 }
```

In a message a read `a[i]` shows as `a(i)`, since a table is a function of its positions (chapter
14). At i = 0 and j = 1, 3 <= 1 is false. With a sorted
table:

<!-- file docs/book/code/claims/least.oro -->
```oro
use io

fn least(a ∈ Array(Int)) (r ∈ Int)
    where len(a) >= 1 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])
    ensure ∀ k ∈ 0..len(a)-1 : r <= a[k]
{
    a[0]
}

export fn main() { io.print_int(least(array { 1, 2, 3 })) }
```

<!-- run go docs/book/code/claims/least.oro -->
```
1
```

How the `ensure` is proven, for a table of any length. "For every k" to be proven is one k about
which nothing is known, as before. The sortedness is a "for every" that is *known*, and a known
"for every" is used by choosing where to apply it. The compiler applies it at the positions the
claim reads, here 0 and k: i = 0 and j = k give `0 <= k ⇒ a[0] <= a[k]`, which is the claim. That
those positions always suffice, when every read inside the `∀` is at its own variable, is a
theorem (Bradley, Manna and Sipma, 2006), and so the method is complete there.

A loop's invariant ([§45.2](facts.md#where-facts-come-from)) may be such a statement too. A table's greatest element is kept in `m`
while `i` walks the table, and the invariant says `m` is at least everything walked so far. Here
the step keeps the smaller one, a mistake:

<!-- file docs/book/code/claims/no-max.oro -->
```oro
use io

fn max(a ∈ Array(Int)) (r ∈ Int)
    where len(a) >= 1
    ensure ∀ k ∈ 0..len(a)-1 : a[k] <= r
{
    loop i = 1, m = a[0] invariant ∀ j ∈ 0..i-1 : a[j] <= m {
        i < len(a) -> again(i + 1, if a[i] > m { m } else { a[i] })
        else -> m
    }
}

export fn main() { io.print_int(max(array { 3, 1, 4, 1, 5, 9, 2, 6 })) }
```

<!-- gen go docs/book/code/claims/no-max.oro -->
```
oro: max, line 7: a loop's invariant does not hold at every iteration: it is not kept by every `again`, ∀ j ∈ 0..i - 1 : a(j) <= m
```

With the greater one kept:

<!-- file docs/book/code/claims/max.oro -->
```oro
use io

fn max(a ∈ Array(Int)) (r ∈ Int)
    where len(a) >= 1
    ensure ∀ k ∈ 0..len(a)-1 : a[k] <= r
{
    loop i = 1, m = a[0] invariant ∀ j ∈ 0..i-1 : a[j] <= m {
        i < len(a) -> again(i + 1, if a[i] > m { a[i] } else { m })
        else -> m
    }
}

export fn main() { io.print_int(max(array { 3, 1, 4, 1, 5, 9, 2, 6 })) }
```

<!-- run go docs/book/code/claims/max.oro -->
```
9
```

Three things are proven, each with the invariant applied at the positions read:
- on entry, i = 1 and m = a[0], and the only position walked is 0;
- each step: a position j below i + 1 is either below i, where the invariant before the step
  gives a[j] <= m, or i itself, where the new m is at least a[i];
- at the end, i >= len(a), so "everything walked" is the whole table: the `ensure`.

### The search, proven

[Chapter 14](tables.md) told the history of binary search: published in 1946, first published without a bug
in 1962, and written wrongly by most of the professional programmers Jon Bentley asked in the
1980s. It is the standard example of a short program that is hard to get right, which makes it
the right place to see what a proof buys. Its promise has two halves, and the second is the one
tests cannot check: *if it answers a position, the target is there; and if it answers −1, the
target is nowhere in the table.*

<!-- file docs/book/code/claims/bsearch.oro -->
```oro
use io

fn search(a ∈ Array(Int), t ∈ Int) (r ∈ Int)
    where len(a) <= 1000000 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])
    ensure (r >= 0 ⇒ r < len(a) && a[r] == t) && (r < 0 ⇒ ∀ k ∈ 0..len(a)-1 : a[k] != t)
{
    loop lo = 0, hi = len(a)
        invariant 0 <= lo && lo <= hi && hi <= len(a) &&
            (∀ k ∈ 0..lo-1 : a[k] < t) && (∀ k ∈ hi..len(a)-1 : t < a[k])
    {
        lo >= hi -> -1
        else -> {
            m = lo + (hi - lo) / 2
            case {
                a[m] < t -> again(m + 1, hi)
                a[m] > t -> again(lo, m)
                else -> m
            }
        }
    }
}

export fn main() {
    a = array { 1, 3, 5, 8, 13, 21 }
    io.print_int(search(a, 8))
    io.print_int(search(a, 1))
    io.print_int(search(a, 21))
    io.print_int(search(a, 4))
}
```

<!-- run go docs/book/code/claims/bsearch.oro -->
```
3
0
5
-1
```

Read the header first. The `where` is this section's *sorted*, owed by every caller. The
`ensure` is the two halves: a result that is not negative is a position holding `t`, and a
negative one means every position holds something else.

The loop keeps a part of the table still to be searched, from `lo` up to but not including
`hi`, and each turn binds `m`, its midpoint. The invariant is the whole idea of the algorithm, written as two
`∀`s: **everything left of `lo` is too small, and everything from `hi` on is too large.**
Nothing in the part between has been looked at yet.

- If `a[m]` is too small, so is everything left of it, because the table is sorted: the
  sortedness applied at each `k` and at `m`. So `lo` may move to `m + 1`, and the first `∀`
  still holds.
- If `a[m]` is too large, so is everything right of it, and `hi` may move to `m`.
- Otherwise `a[m]` is `t`, and `m` is the answer: the first half of the promise.
- When the part between is empty, `lo >= hi`, the two `∀`s together cover the whole table:
  every position is too small or too large. That is the second half.

Now make a classic mistake. In the arm for "too large" write `again(lo, m - 1)` for `again(lo,
m)`. It looks symmetrical with the other arm's `m + 1`, and it is wrong, because `hi` is the
first position *not* in the part still to search, and `m - 1` has not been looked at.

<!-- gen go docs/book/code/claims/no-bsearch.oro -->
```
oro: search, line 7: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= lo && lo <= hi && hi <= len(a) && (∀ k ∈ 0..lo - 1 : a(k) < t) && (∀ k ∈ hi..len(a) - 1 : t < a(k))
  false at: a = array { 1 }, t = 0, lo = 0, hi = -1
```

Refused, with a table of one number at which it goes wrong. With `hi` at `m - 1` the second `∀` would claim that `a[m - 1]` is too large, and
nothing says so: the search has skipped a square it never read. A test finds this bug only if
the target happens to sit on the skipped square.

It is worth knowing what this proof does *not* say. It is about what the search answers, and
says nothing about whether it answers. Write `again(m, hi)` for `again(m + 1, hi)` in the other
arm: every statement in the invariant still holds, so the search would never answer falsely,
and on a part of two elements it would go round forever. [Chapter 9](loop.md)'s count of loops is where
that half is kept, and it tells the two apart: every loop is proven to end with this search, and one
is not with `again(m, hi)`.

Until December 2026 this program needed two crutches. The midpoint had to be carried as a third
loop variable, and the first arm had to test five things the invariant already ruled out,
because the analysis that keeps arithmetic inside the machine word did not read invariants. It
does now, and the program above is the one you would write.

The table may also be one the loop is filling, a buffer ([chapter 18](state.md)). Its invariant speaks of the
part already written. A running maximum stores, at each position, the greatest element so far,
and its `ensure` says each stored value is at least the element there. Store the smaller one by
mistake:

<!-- file docs/book/code/claims/no-pmax.oro -->
```oro
use io

fn pmax(t ∈ Array(Int)) (r ∈ Array(Int))
    where len(t) >= 1
    ensure len(r) == len(t) && (∀ j ∈ 0..len(r) - 1 : r[j] >= t[j])
{
    var m := array { 0 : _ ∈ 0..len(t) - 1 }
    m[0] := t[0]
    loop i = 1 invariant ∀ j ∈ 0..i - 1 : m[j] >= t[j] {
        i < len(t) -> {
            c = m[i - 1]
            m[i] := if t[i] > c { c } else { t[i] }
            again(i + 1)
        }
        else -> m
    }
}

export fn main() {
    m = pmax(array { 3, 1, 4, 1, 5 })
    loop i = 0 {
        i < len(m) -> { io.print_int(m[i]); again(i + 1) }
        else -> ()
    }
}
```

<!-- gen go docs/book/code/claims/no-pmax.oro -->
```
oro: pmax, line 9: a loop's invariant does not hold at every iteration: it is not kept by every `again`, ∀ j ∈ 0..i - 1 : m(j) >= t(j)
  false at: t = array { 0, 1 }, i = 2
```

With the greater one stored:

<!-- file docs/book/code/claims/pmax.oro -->
```oro
use io

fn pmax(t ∈ Array(Int)) (r ∈ Array(Int))
    where len(t) >= 1
    ensure len(r) == len(t) && (∀ j ∈ 0..len(r) - 1 : r[j] >= t[j])
{
    var m := array { 0 : _ ∈ 0..len(t) - 1 }
    m[0] := t[0]
    loop i = 1 invariant ∀ j ∈ 0..i - 1 : m[j] >= t[j] {
        i < len(t) -> {
            c = m[i - 1]
            m[i] := if t[i] > c { t[i] } else { c }
            again(i + 1)
        }
        else -> m
    }
}

export fn main() {
    m = pmax(array { 3, 1, 4, 1, 5 })
    loop i = 0 {
        i < len(m) -> { io.print_int(m[i]); again(i + 1) }
        else -> ()
    }
}
```

<!-- run go docs/book/code/claims/pmax.oro -->
```
3
3
4
4
5
```

The `m` in the invariant is the buffer as it is at the top of each turn, the version the loop
carries. The step stores at `i`, so the buffer after it differs from the one before only there:
reading position j of it gives the stored value if j is `i`, and the old `m[j]` otherwise (John
McCarthy's rule for an update, 1962). So the invariant one position longer splits into the old
positions, where it held before, and the new one, where the stored value is at least `t[i]`. At
the end `i` is `len(t)`, and the invariant is the `ensure`.

A "there is" over a table's positions goes the other way. To prove one, the compiler looks for a
position that works: one of the positions the claim and the facts read, or an end of the range,
and proves the claim there. Here the 0 is promised at the last position, and the claim looks for it
one position short:

<!-- file docs/book/code/claims/no-zero.oro -->
```oro
use io

fn last_zero(a ∈ Array(Int)) (Int) where len(a) >= 2 && a[len(a) - 1] == 0 {
    assert ∃ i ∈ 0..len(a) - 2 : a[i] == 0
    len(a)
}

export fn main() { io.print_int(last_zero(array { 3, 1, 0 })) }
```

<!-- gen go docs/book/code/claims/no-zero.oro -->
```
oro: last_zero, line 4: an `assert` is false: ∃ i ∈ 0..len(a) - 2 : a(i) == 0
  false at: a = array { 1, 0 }
```

Over the whole table, the last position is the range's end, and there the `where` gives the 0:

<!-- file docs/book/code/claims/zero.oro -->
```oro
use io

fn last_zero(a ∈ Array(Int)) (Int) where len(a) >= 2 && a[len(a) - 1] == 0 {
    assert ∃ i ∈ 0..len(a) - 1 : a[i] == 0
    len(a)
}

export fn main() { io.print_int(last_zero(array { 3, 1, 0 })) }
```

<!-- run go docs/book/code/claims/zero.oro -->
```
3
```

A "there is" that is *known*, as a promise of one, names its position: a position about which
exactly that is known, and nothing else. The C chapter's buffers are proven so ([§79.1](windows-text.md#text-from-windows)): Windows
promises a 0 somewhere in the path it wrote, and that position is the one the claim is proven at.

## 48.2 A table a function fills

A function that is lent a buffer returns nothing for what it did to it. What it did is the buffer, after the call.
In an `ensure`, `b'` is that: the buffer b handed back.

<!-- file docs/book/code/claims/no-fill.oro -->
```oro
use io

fn fill(b ∈ Array(0..9) inout, v ∈ 0..9) () ensure ∀ i ∈ 0..len(b) - 1 : b'[i] == v {
    loop k = 1 invariant 0 <= k && k <= len(b) + 1 && (∀ i ∈ 1..k - 1 : b[i] == v) {
        k >= len(b) -> ()
        else -> { b[k] := v; again(k + 1) }
    }
}

export fn main() {
    var b := array { 0 : _ ∈ 0..4 }
    fill(b, 7)
    io.print_int(b[0])
}
```

<!-- build go docs/book/code/claims/no-fill.oro -->
```
oro: fill, line 4: the body does not establish its `ensure`, ∀ i ∈ 0..len(b) - 1 : b'(i) == v
```

The loop begins at 1, so `b[0]` is whatever it was. Begun at 0, the invariant at the loop's end is the claim:

<!-- file docs/book/code/claims/fill.oro -->
```oro
use io

fn fill(b ∈ Array(0..9) inout, v ∈ 0..9) () ensure ∀ i ∈ 0..len(b) - 1 : b'[i] == v {
    loop k = 0 invariant 0 <= k && k <= len(b) && (∀ i ∈ 0..k - 1 : b[i] == v) {
        k >= len(b) -> ()
        else -> { b[k] := v; again(k + 1) }
    }
}

export fn main() {
    var b := array { 0 : _ ∈ 0..4 }
    fill(b, 7)
    assert b[3] == 7
    b[3] := 1
    assert b[2] + b[3] == 8
    io.print_int(b[2] + b[3])
}
```

<!-- run go docs/book/code/claims/fill.oro -->
```
8
```

`main` never sees the loop's invariant. It sees the header: after `fill(b, 7)`, every element of `b` is 7. The
assignment `b[3] := 1` then makes another table, whose element 3 is 1 and whose other elements are what they were,
and the second assertion is of that one. An assertion is a claim and is never run, so its condition may not write
anything.

### What a function leaves alone

A claim about a buffer usually has two halves, and the second is easy to forget: what the function wrote, and what
it did *not* write. Here is a small format that needs both. A packet is a length in one byte, and after it that many
bytes. The length is written first and the body after it:

<!-- file docs/book/code/claims/no-packet.oro -->
```oro
use io

// fill a buffer's bytes: v, v + 1, v + 2, …
fn body(b ∈ Array(0..255) inout, v ∈ 0..255) {
    loop i = 0 {
        i >= len(b) -> ()
        else -> { b[i] := (v + i) mod 256; again(i + 1) }
    }
}

// a packet: its length in the first byte, then that many bytes
fn packet(b ∈ Array(0..255) inout, n ∈ 1..60, v ∈ 0..255) where n < len(b) ensure b'[0] == n {
    b[0] := n
    body(b, v)
}

export fn main() {
    var b := array { 0 : _ ∈ 0..63 }
    packet(b[0:32], 20, 7)
    packet(b[32:64], 31, 100)
    assert b[0] == 20 && b[32] == 31
    io.print_int(b[0])
    io.print_int(b[20])
    io.print_int(b[32])
    io.print_int(b[63])
}
```

<!-- build go docs/book/code/claims/no-packet.oro -->
```
oro: packet, line 14: the body does not establish its `ensure`, b'(0) == n
```

The refusal is right. `packet` stores the length in `b[0]` and then lends the *whole* buffer to `body`, which
writes every byte of it, the first included. The length is gone by the time the function returns.

The body belongs after the length, in `b[1]` to `b[n]`. Lend `body` that part and no more:

<!-- file docs/book/code/claims/packet.oro -->
```oro
use io

// fill a buffer's bytes: v, v + 1, v + 2, …
fn body(b ∈ Array(0..255) inout, v ∈ 0..255) {
    loop i = 0 {
        i >= len(b) -> ()
        else -> { b[i] := (v + i) mod 256; again(i + 1) }
    }
}

// a packet: its length in the first byte, then that many bytes
fn packet(b ∈ Array(0..255) inout, n ∈ 1..60, v ∈ 0..255) where n < len(b) ensure b'[0] == n {
    b[0] := n
    body(b[1:n + 1], v)
}

export fn main() {
    var b := array { 0 : _ ∈ 0..63 }
    packet(b[0:32], 20, 7)
    packet(b[32:64], 31, 100)
    assert b[0] == 20 && b[32] == 31
    io.print_int(b[0])
    io.print_int(b[20])
    io.print_int(b[32])
    io.print_int(b[63])
}
```

<!-- run go docs/book/code/claims/packet.oro -->
```
20
26
31
130
```

Nothing in `body` says "I leave `b[0]` alone". It could not: it was never given `b[0]`. It was lent the part from 1,
a function writes only inside what it is lent, and so everything outside that part is as it was. That is the whole
argument, and the compiler makes it without being asked: the length stored before the call is still the length
after it, and `ensure b'[0] == n` is proven.

`main` leans on the same argument twice more. The second packet is written into `b[32:64]`, so the first, in
`b[0:32]`, is untouched, and the assertion about both lengths holds after both calls.

A loop gets the same treatment by the range of positions it writes. A loop that stores from 1 up leaves position 0
as it was. But the range is all the compiler looks at:

<!-- file docs/book/code/claims/no-skip.oro -->
```oro
// write every byte but the first, by a test inside the loop
fn rest(b ∈ Array(0..255) inout, v ∈ 0..255) where len(b) > 0 ensure b'[0] == b[0] {
    loop i = 0 {
        i >= len(b) -> ()
        i == 0 -> again(i + 1)
        else -> { b[i] := v; again(i + 1) }
    }
}

export fn main() (Int) {
    var b := array { 5 : _ ∈ 0..7 }
    rest(b, 9)
    b[0]
}
```

<!-- gen go docs/book/code/claims/no-skip.oro -->
```
oro: rest, line 3: the body does not establish its `ensure`, b'(0) == b(0)
```

This claim is true. The loop steps over position 0 by a test, and never stores there. But its positions run from 0,
and the compiler does not follow the test to see that one of them is skipped. Start the loop at 1 and drop the test,
and the same claim is proven. Where you mean "this part and not that", say it with where the loop starts and stops,
or with the part you lend.

## What to remember

- **A `∀` over a table's positions** is proven by applying the known ones at the positions read:
  sortedness in a `where`, and an invariant over the part of a table a loop has walked. A chain
  of steps, each element against the next, needs induction: [chapter 52](induction.md).

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#proofs).

Next: [chapter 49](function-sets.md), Sets of functions.

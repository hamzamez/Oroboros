# 19. Proofs

[Chapter 18](18-claims.md) showed how the compiler proves the claims a program makes almost
without noticing: this number is in that range, this position is inside that table. Those
claims are all of one shape, a value and a set. Programs are right or wrong about more than
that. *The result is the larger of the two arguments. This table is sorted. Every element
before position i is smaller than the one I am looking for.* None of those is a range.

The idea of writing such statements into a program is older than programming languages. In
June 1949, at a conference in Cambridge, Alan Turing gave a three-page talk called *Checking a
Large Routine*. "How can one check a routine in the sense of making sure that it is right?" he
asked, and answered: the programmer should make "a number of definite assertions which can be
checked individually, and from which the correctness of the whole programme easily follows."
He then did it, for a routine computing a factorial on a machine with no multiplier. Nobody
followed him up for nearly twenty years. The word he used is still the keyword.

So the question of this chapter is: **what can a program state about itself beyond a range,
and how is such a statement proven?**

The answer is three sentences.

> **`ensure` says what a function promises about its result, and `assert` says what is true at
> a point in a body.** Either may be a formula, with `∀` (*for every*) and `∃` (*for some*) over
> a set.
>
> **A statement is proven when the program is compiled, for every input the headers allow, and
> then erased.** No `assert` runs.
>
> **The compiler never accepts a false statement, and it sometimes refuses a true one.** The
> last sections say exactly where, and why that cannot be otherwise.

Along the way: the leap year proven and a wrong one caught, a sorted table and a search of it,
what it means for a function to obey a law, the theorem that says where every such checker
must stop, and what all of this costs when the program runs, which is nothing.

The examples are in [code/claims/](code/claims/), with chapter 18's. `go run docs/book/check.go
docs/book/19-proofs.md` re-runs every block. Checked 2026-12-01.

---

## 19.1 `ensure`

A header's `ensure` states something about the result by name:

<!-- file docs/book/code/claims/ensure.oro -->
```go
export fn abs(n ∈ -1000..1000) (r ∈ Int) ensure r >= 0 {
    if n < 0 { -n } else { n }
}
```

<!-- gen go docs/book/code/claims/ensure.oro -->
```go
func ClaimsAbs(v0 int) int {
    v10 := (v0 < 0)
    if v10 {
        v13 := (0 - v0)
        return v13
    }
    return v0
}
```

In the first branch `n < 0`, so `-n` is positive. In the second `n >= 0`. Either way the
result is not negative, and the interval of the result shows it.

`ensure` may also relate the result to the parameters. `clamp` promises a result between
`lo` and `hi`:

<!-- file docs/book/code/claims/clamp.oro -->
```go
export fn clamp(x ∈ Int, lo ∈ Int, hi ∈ Int) (r ∈ Int) where lo <= hi ensure lo <= r && r <= hi {
    case { x < lo -> lo; x > hi -> hi; else -> x }
}
```

<!-- gen go docs/book/code/claims/clamp.oro -->
```go
func ClaimsClamp(v0 *big.Int, v1 *big.Int, v2 *big.Int) *big.Int {
    v3 := (v0.Cmp(v1) < 0)
    if v3 {
        return v1
    }
    v4 := (v0.Cmp(v2) > 0)
    if v4 {
        return v2
    }
    return v0
}
```

(`Int` is every integer, so a host hands `clamp` three `*big.Int`s, chapter 7's rule; the claim
is the same at any size.) The claim is about the three branches at once, and the compiler takes it apart the same way. In
the first, `x < lo` and the result is `lo`. In the second, `x > hi` and it is `hi`. In the third,
the two failed tests leave `lo <= x <= hi`. Each case is a question of the kind §18.4 answers.

A function with several results names each, and a claim may relate them. Half of a number, rounded down, and
the rest of it:

<!-- file docs/book/code/claims/no-split.oro -->
```go
use io

fn split(n ∈ 0..1000) (a ∈ 0..1000, b ∈ 0..1000) ensure a <= b && a + b == n {
    (n - n / 2, n / 2)
}

export fn main() {
    (a, b) = split(7)
    io.print_int(a * 10 + b)
}
```

<!-- build go docs/book/code/claims/no-split.oro -->
```
build: split: split: the body does not establish its `ensure`: 0 <= n && n <= 1000 ⇒ n - n / 2 <= n / 2 && n - n / 2 + n / 2 == n does not follow from the parameters' sets and its `where`
```

The two came in the wrong order, and the claim says so: with `a` the rest and `b` the half, `a <= b` would be
`n - n / 2 <= n / 2`, which an odd `n` breaks. The other way round it holds for every `n`:

<!-- file docs/book/code/claims/split.oro -->
```go
use io

fn split(n ∈ 0..1000) (a ∈ 0..1000, b ∈ 0..1000) ensure a <= b && a + b == n {
    (n / 2, n - n / 2)
}

export fn main() {
    (a, b) = split(7)
    io.print_int(a * 10 + b)
}
```

<!-- run go docs/book/code/claims/split.oro -->
```
34
```

## 19.2 Claims with `∀` and `∃`

A claim may say "for every" and "there is":
- `∀ x ∈ S : φ`: φ holds for every x in the set S;
- `∃ x ∈ S : φ`: φ holds for at least one;
- `φ ⇒ ψ`: if φ, then ψ;
- `φ ⇔ ψ`: φ exactly when ψ.

The set after `∈` is always written, as a parameter's is, and `x ∈ Int` ranges over all the
integers. The rest of a formula is written as a condition is, with `&&`, `||`, `!` and `==`. `∀`
is typed `\A` and `∃` is typed `\E`, as in TLA+.

The calendar's rule is such a statement. Since 1582 a year is a leap year when 4 divides it and
100 does not, or when 400 divides it. "d divides y" is `∃ k ∈ Int : y == d * k`. Here is the rule
with a mistake in it, 200 for 100:

<!-- file docs/book/code/claims/no-leap.oro -->
```go
use io

fn leap(y ∈ 1..9999) (r ∈ Bool)
    ensure r ⇔ ((∃ k ∈ Int : y == 4 * k) && !(∃ k ∈ Int : y == 200 * k)) || (∃ k ∈ Int : y == 400 * k)
{
    y % 4 == 0 && (y % 100 != 0 || y % 400 == 0)
}

export fn main() { io.print_int(if leap(2024) { 1 } else { 0 }) }
```

<!-- gen go docs/book/code/claims/no-leap.oro -->
```
gen: leap: leap: the body does not establish its `ensure`: 1 <= y && y <= 9999 ⇒ (y % 400 == 0 ⇔ (∃ k ∈ `Int` : y == 4 * k) && !(∃ k ∈ `Int` : y == 200 * k) || (∃ k ∈ `Int` : y == 400 * k)) does not follow from the parameters' sets and its `where`
```

The year that shows the mistake is 1900: 100 divides it and 200 does not, so the body says "not a
leap year" and the claim says "leap year". The message names the place: the claim is decided at
each value the body can end in, and the one refused is where 4 and 100 both divide y and the
answer is `y % 400 == 0`. The compiler did not try years. It decided the formula
for every y in 1..9999 at once. The rule as the calendar states it:

<!-- file docs/book/code/claims/leap.oro -->
```go
use io

fn leap(y ∈ 1..9999) (r ∈ Bool)
    ensure r ⇔ ((∃ k ∈ Int : y == 4 * k) && !(∃ k ∈ Int : y == 100 * k)) || (∃ k ∈ Int : y == 400 * k)
{
    y % 4 == 0 && (y % 100 != 0 || y % 400 == 0)
}

export fn main() { io.print_int(if leap(2024) { 1 } else { 0 }) }
```

<!-- run go docs/book/code/claims/leap.oro -->
```
1
```

How it is decided. A formula about integers with `+`, `-`, multiplication by constants,
comparisons and the quantifiers is in **Presburger arithmetic**, and every such formula can be
decided, true or false (Presburger, 1929). Two steps make it practical:
- **"For every" in what is to be proven costs nothing.** To show φ for every k, show it for one k
  about which nothing is known. The quantifier becomes a name.
- **"There is" in what is to be proven is the hard case.** The compiler removes it by Cooper's
  method (1972), which turns `∃ k ∈ Int : y == 4 * k` into "4 divides y". What is left has no
  quantifier, and is decided by the method of §18.4 with integers instead of fractions (the Omega
  test, 1991).

`y % 4`, a remainder, is read exactly here, as `y = 4 · q + m` with `0 <= m <= 3`, which §19.9's
table says the facts cannot do. A formula is the place to say it.

## 19.3 `assert`

`assert φ` in a block claims φ at that point. It is proven from the facts there, or the program is
refused, and after it φ is one more fact. A midpoint that is exactly halfway is a mistake when
`lo + hi` is odd:

<!-- file docs/book/code/claims/no-assert.oro -->
```go
use io

fn mid(lo ∈ 0..1000, hi ∈ 0..1000) (Int) where lo <= hi {
    m = lo + (hi - lo) / 2
    assert 2 * m == lo + hi
    m
}

export fn main() {
    loop k = 0 {
        k < 4 -> { io.print_int(mid(k, 10)); again(k + 1) }
        else -> ()
    }
}
```

<!-- gen go docs/book/code/claims/no-assert.oro -->
```
gen: claims-main: an `assert` does not follow at its point: 2 * m == k + 10
```

For k = 1, `lo + hi` is 11, and no m has 2m = 11: the midpoint is 5. What does hold is that m is between the two,
and that every number from `lo` to `m` is at most halfway:

<!-- file docs/book/code/claims/assert.oro -->
```go
use io

fn mid(lo ∈ 0..1000, hi ∈ 0..1000) (Int) where lo <= hi {
    m = lo + (hi - lo) / 2
    assert lo <= m && m <= hi
    assert ∀ j ∈ lo..m : 2 * j <= lo + hi
    m
}

export fn main() {
    loop k = 0 {
        k < 4 -> { io.print_int(mid(k, 10)); again(k + 1) }
        else -> ()
    }
}
```

<!-- run go docs/book/code/claims/assert.oro -->
```
5
5
6
6
```

`m` is a name for `lo + (hi - lo) / 2`, and a claim about `m` is a claim about that term. Like
every claim, an `assert` costs nothing at run time: it is erased once proven.

## 19.4 Claims about a table

A `∀` may range over a table's positions, and say something about the elements there. A table is
*sorted* when every element is at most every element after it:

    ∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j]

Then its first element is its least. As a `where`, the sortedness is owed at every call, and the
table here is not sorted:

<!-- file docs/book/code/claims/no-least.oro -->
```go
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
gen: claims-main: least requires ∀ i ∈ 0..2 : ∀ j ∈ 0..2 : i <= j ⇒ `array`(3, 1, 2)(i) <= `array`(3, 1, 2)(j) at a call, which does not follow
  known: nothing
  A definition's declared parameter range and `where` are obligations at every call it is
  inlined into (ADR 0028). Prove the argument in range — narrow it, or declare the range of
  what it comes from — or widen the declaration if the definition is right outside it.
```

In a message a read `a[i]` shows as `a(i)`, since a table is a function of its positions (chapter
14), and the literal as `` `array`(3, 1, 2) ``. At i = 0 and j = 1, 3 <= 1 is false. With a sorted
table:

<!-- file docs/book/code/claims/least.oro -->
```go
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

A loop's invariant (§18.5) may be such a statement too. A table's greatest element is kept in `m`
while `i` walks the table, and the invariant says `m` is at least everything walked so far. Here
the step keeps the smaller one, a mistake:

<!-- file docs/book/code/claims/no-max.oro -->
```go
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
gen: max: max: a loop's invariant does not hold at every iteration: it is not kept by every `again`, ∀ j ∈ 0..i - 1 : a(j) <= m
  known: assumed -len(a) + +1 <= 0, assumed -len(a) <= 0 (fact len-nonneg)
  `invariant I` is Hoare's rule (j.md §2.8): I holds on entry and is kept by every `again`,
  assuming I; then it holds at every iteration. Prove it, strengthen it until it is kept, or
  drop it.
```

With the greater one kept:

<!-- file docs/book/code/claims/max.oro -->
```go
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

Chapter 14 told the history of binary search: published in 1946, first published without a bug
in 1962, and written wrongly by most of the professional programmers Jon Bentley asked in the
1980s. It is the standard example of a short program that is hard to get right, which makes it
the right place to see what a proof buys. Its promise has two halves, and the second is the one
tests cannot check: *if it answers a position, the target is there; and if it answers −1, the
target is nowhere in the table.*

<!-- file docs/book/code/claims/bsearch.oro -->
```go
use io

fn search(a ∈ Array(Int), t ∈ Int) (r ∈ Int)
    where len(a) <= 1000000 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])
    ensure (r >= 0 ⇒ r < len(a) && a[r] == t) && (r < 0 ⇒ ∀ k ∈ 0..len(a)-1 : a[k] != t)
{
    loop lo = 0, hi = len(a), m = len(a) / 2
        invariant 0 <= lo && lo <= hi && hi <= len(a) && m == lo + (hi - lo) / 2 &&
            (∀ k ∈ 0..lo-1 : a[k] < t) && (∀ k ∈ hi..len(a)-1 : t < a[k])
    {
        lo < 0 || lo >= hi || hi > len(a) || m < lo || m >= hi -> -1
        a[m] < t -> again(m + 1, hi, m + 1 + (hi - (m + 1)) / 2)
        a[m] > t -> again(lo, m, lo + (m - lo) / 2)
        else -> m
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
`hi`, and `m` is its midpoint. The invariant is the whole idea of the algorithm, written as two
`∀`s: **everything left of `lo` is too small, and everything from `hi` on is too large.**
Nothing in the part between has been looked at yet.

- If `a[m]` is too small, so is everything left of it, because the table is sorted: the
  sortedness applied at each `k` and at `m`. So `lo` may move to `m + 1`, and the first `∀`
  still holds.
- If `a[m]` is too large, so is everything right of it, and `hi` may move to `m`.
- Otherwise `a[m]` is `t`, and `m` is the answer: the first half of the promise.
- When the part between is empty, `lo >= hi`, the two `∀`s together cover the whole table:
  every position is too small or too large. That is the second half.

Now make the classic mistake. In the second arm write `again(m, hi, …)` for `again(m + 1,
hi, …)`: keep the midpoint in the part still to search, although it has just been ruled out.

<!-- gen go docs/book/code/claims/no-bsearch.oro -->
```
gen: search: search: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= lo && lo <= hi && hi <= len(a) && m == lo + (hi - lo) / 2 && (∀ k ∈ 0..lo - 1 : a(k) < t) && (∀ k ∈ hi..len(a) - 1 : t < a(k))
…
```

Refused. The third value handed to `again` is still the midpoint of `m + 1` and `hi`, which is
no longer the midpoint of the part the first two describe, so the invariant's
`m == lo + (hi - lo) / 2` breaks.

It is worth knowing what this proof does *not* say. It is about what the search answers, and
says nothing about whether it answers. A search that kept the midpoint and recomputed it
consistently would never answer falsely, and on a part of two elements it would go round
forever. Chapter 13's count of loops is where that half is kept, and for this search the count
says *not proven*: the part between shrinks from both ends, which the termination check does
not follow.

Two lines of the program are there for the compiler and not for you. The midpoint is carried
as a third loop variable, so that the invariant can speak of it, instead of being bound in the
arm as chapter 14 §14.10's last form does. And the first arm tests five things the invariant
already rules out. Both are because the analysis that keeps
arithmetic inside the machine word reads ranges and not invariants: it has to see `lo < hi`
as a test to know that `m` is a position. That is a gap in the compiler, and it is on the list
at the end of this chapter. The first arm can never run, the invariant proves that it cannot,
and a book that hid it would leave you guessing at the next dead line you meet.

The table may also be one the loop is filling, a buffer (chapter 15). Its invariant speaks of the
part already written. A running maximum stores, at each position, the greatest element so far,
and its `ensure` says each stored value is at least the element there. Store the smaller one by
mistake:

<!-- file docs/book/code/claims/no-pmax.oro -->
```go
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
gen: pmax: pmax: a loop's invariant does not hold at every iteration: it is not kept by every `again`, ∀ j ∈ 0..i - 1 : m(j) >= t(j)
```

With the greater one stored:

<!-- file docs/book/code/claims/pmax.oro -->
```go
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
```go
use io

fn last_zero(a ∈ Array(Int)) (Int) where len(a) >= 2 && a[len(a) - 1] == 0 {
    assert ∃ i ∈ 0..len(a) - 2 : a[i] == 0
    len(a)
}

export fn main() { io.print_int(last_zero(array { 3, 1, 0 })) }
```

<!-- gen go docs/book/code/claims/no-zero.oro -->
```
gen: claims-main: an `assert` does not follow at its point: ∃ i ∈ 0..len(a) - 2 : a(i) == 0
  known: assumed -len(a) <= 0 (fact len-nonneg), assumed (utf8-valid a)
  An assertion is a claim the program makes there (ADR 0062, 0145), decided from the facts in scope, every quantifier by its polarity: proven, or the program is refused.
```

Over the whole table, the last position is the range's end, and there the `where` gives the 0:

<!-- file docs/book/code/claims/zero.oro -->
```go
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
exactly that is known, and nothing else. The C chapter's buffers are proven so (§21.9): Windows
promises a 0 somewhere in the path it wrote, and that position is the one the claim is proven at.

## 19.5 A table a function fills

A function that is lent a buffer returns nothing for what it did to it. What it did is the buffer, after the call.
In an `ensure`, `b'` is that: the buffer b handed back.

<!-- file docs/book/code/claims/no-fill.oro -->
```go
use io

fn fill(b ∈ Array(0..9) linear, v ∈ 0..9) () ensure ∀ i ∈ 0..len(b) - 1 : b'[i] == v {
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
build: fill: fill: the body does not establish its `ensure`: 0 <= v && v <= 9 ⇒ (∀ i ∈ 0..len(b) - 1 : #vb(i) == v) does not follow from the parameters' sets and its `where`
```

The loop begins at 1, so `b[0]` is whatever it was. Begun at 0, the invariant at the loop's end is the claim:

<!-- file docs/book/code/claims/fill.oro -->
```go
use io

fn fill(b ∈ Array(0..9) linear, v ∈ 0..9) () ensure ∀ i ∈ 0..len(b) - 1 : b'[i] == v {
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

## 19.6 The set of what a function gives back

`Array(0..9)` in a header says "every element is in 0..9" wherever it stands. At a parameter the call owes it
(chapter 15). As a result, the body does:

<!-- file docs/book/code/claims/no-digits.oro -->
```go
fn digits(a ∈ 0..1000, b ∈ 0..1000) (Array(0..9)) { array { a / 111, b } }

export fn first(a ∈ 0..1000) (Int) { digits(a, 4)[0] }
```

<!-- gen go docs/book/code/claims/no-digits.oro -->
```
gen: digits: the body does not establish that its result is in Array(0..9): its elements are [0, 1000]
```

`a / 111` is at most 9, and `b` may be anything up to 1000. The last digit of `b` is one:

<!-- file docs/book/code/claims/digits.oro -->
```go
use io

fn digits(a ∈ 0..1000, b ∈ 0..1000) (Array(0..9)) { array { a / 111, b % 10 } }

export fn main() {
    t = digits(700, 94)
    io.print_int(t[0] * 10 + t[1])
}
```

<!-- run go docs/book/code/claims/digits.oro -->
```
64
```

A buffer that is lent is given back, so its set is owed twice. The caller owes it when it lends the buffer:

<!-- file docs/book/code/claims/no-lend.oro -->
```go
fn total(b ∈ Array(0..9) linear) (Int) where len(b) > 1 { b[0] + b[1] }

export fn pair(n ∈ 0..1000) (Int) {
    var t := array { n : _ ∈ 0..1 }
    total(t)
}
```

<!-- gen go docs/book/code/claims/no-lend.oro -->
```
gen: claims-pair: total takes a table in Array(0..9), and an element of t1 is not proven in 0..9 at a call
```

and the function owes it of what it leaves there. A buffer of nines is in `Array(0..9)`, and one element more than
nine is not:

<!-- file docs/book/code/claims/no-bump.oro -->
```go
fn bump(b ∈ Array(0..9) linear, i ∈ 0..len(b)-1) { b[i] := b[i] + 1 }

export fn third() (Int) {
    var t := array { 9 : _ ∈ 0..3 }
    bump(t, 2)
    t[2]
}
```

<!-- gen go docs/book/code/claims/no-bump.oro -->
```
gen: bump: the body does not establish that what it leaves in the buffer it is lent is in Array(0..9): its elements are [0, 10]
```

A map's set reads the same way, of its values: `Map(Int, 0..9)` is every map whose values are digits.

It matters on both sides, because each side relies on the other. The body of `total` is checked with its elements in
0..9, and what that proves, its `ensure` with it, the caller may use. A caller that did not owe the elements would be
using a proof about a table it does not have.

## 19.7 Claims about a function

A parameter may be a function. Its set is written the way a λ's header is, without the body: `c ∈
fn(u ∈ Int, v ∈ Int) (Int) pure` is every function from two integers to an integer, and `pure` keeps
only those that give the same answer whenever they are given the same arguments. A comparison is
such a function: it answers above 0, 0 or below 0 as its first argument comes after, beside or before
its second. Here is the larger of two values under a comparison:

<!-- file docs/book/code/claims/no-larger.oro -->
```go
use io

fn larger(x ∈ Int, y ∈ Int, c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (r ∈ Int)
    ensure c(r, x) >= 0 && c(r, y) >= 0
{
    if c(x, y) >= 0 { x } else { y }
}

export fn main() {
    io.print_int(larger(3, 7, fn(u, v) { u - v }))
    io.print_int(larger(3, 7, fn(u, v) { v - u }))
}
```

<!-- gen go docs/book/code/claims/no-larger.oro -->
```
gen: larger: larger: the body does not establish its `ensure`: c(x, x) >= 0 && c(x, y) >= 0 does not follow from the parameters' sets and its `where`
  known: assumed -c(x, y) <= 0, assumed -c(x, y) <= 0
```

The `ensure` is decided once, at the definition, for every function the set holds, so the compiler
knows nothing of c but its name. When `x` wins, the claim needs c(x, x) ≥ 0, and a function could
answer anything there. What every comparison obeys is a law: comparing the other way round turns
the answer over. State it, and it is assumed:

<!-- file docs/book/code/claims/larger.oro -->
```go
use io

fn larger(x ∈ Int, y ∈ Int, c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (r ∈ Int)
    where ∀ u ∈ Int : ∀ v ∈ Int : c(u, v) == -c(v, u)
    ensure c(r, x) >= 0 && c(r, y) >= 0
{
    if c(x, y) >= 0 { x } else { y }
}

export fn main() {
    io.print_int(larger(3, 7, fn(u, v) { u - v }))
    io.print_int(larger(3, 7, fn(u, v) { v - u }))
}
```

<!-- run go docs/book/code/claims/larger.oro -->
```
7
3
```

With u and v both x, the law says c(x, x) is its own negative, so 0. The compiler reads the law at
every pair of the values c is applied to in the step, x and y here, and that is all it needs (with a
third law, "after and after is after", it reads every three). The second call passes a comparison
that turns the order over, so the larger is 3.

A call owes the `where` with c the function it passes, as it owes any `where`. A "comparison" that
answers its first argument breaks the law:

<!-- file docs/book/code/claims/no-larger-call.oro -->
```go
use io

fn larger(x ∈ Int, y ∈ Int, c ∈ fn(u ∈ Int, v ∈ Int) (Int) pure) (r ∈ Int)
    where ∀ u ∈ Int : ∀ v ∈ Int : c(u, v) == -c(v, u)
    ensure c(r, x) >= 0 && c(r, y) >= 0
{
    if c(x, y) >= 0 { x } else { y }
}

export fn main() {
    io.print_int(larger(3, 7, fn(u, v) { u - v }))
    io.print_int(larger(3, 7, fn(u, v) { u }))
}
```

<!-- gen go docs/book/code/claims/no-larger-call.oro -->
```
gen: claims-main: larger requires ∀ u ∈ `Int` : ∀ v ∈ `Int` : u == 0 - v at a call, which does not follow
```

The call also owes `pure`: a λ that writes a cell, or prints, is refused there, since its two answers
to the same arguments could differ. And the call owes nothing else of the body: whatever the
definition proves inside it, a loop's invariant included, is proven once for every function its
`where` admits, so it holds for the one the call passes. A result set on the function, `(0..9)`, is a claim of the same
kind: every answer for every argument in its parameters' sets, owed by the λ at the call and assumed
in the body wherever c is applied inside those sets.

## 19.8 Naming a set of functions

A law written in every header that needs it is a law written many times. A set can be named with
parameters, `set F(S) = e`, and `F(Int)` is then e with `Int` for S, as a `set` without parameters
is its right side. A separation may range over functions, so the comparisons obeying the law are a
set like any other:

<!-- file docs/book/code/claims/no-before3.oro -->
```go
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
gen: before3: before3: the body does not establish its `ensure`: (∀ u ∈ `Int` : ∀ v ∈ `Int` : c(u, v) == 0 - c(v, u)) && c(a, b) <= 0 && c(b, d) <= 0 ⇒ c(a, d) <= 0 does not follow from the parameters' sets and its `where`
  known: assumed c(a, b) <= 0, assumed c(b, d) <= 0
  A declared result is a claim decided at its definition (ADR 0072), a formula by the logic's own procedures (ADR 0145): every quantifier taken by its polarity, the rest by the Omega test. Fix the body, or the claim, or narrow a parameter's set.
```

The message shows the name unfolded: the set is its law. And the law is not enough, since "a is
not after b, b is not after d" says nothing of a and d unless "not after" is transitive, a second
law. The two together make c a *total preorder*, and the library names that set once,
`Preorder(S)` in `lib/order.oro`:

<!-- file docs/book/code/claims/before3.oro -->
```go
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
```go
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
gen: before3: before3: the body does not establish its `ensure`: ((((∀ u ∈ 0..9 : ∀ v ∈ 0..9 : c(u, v) == 0 - c(v, u)) && (∀ u ∈ 0..9 : ∀ v ∈ 0..9 : ∀ w ∈ 0..9 : c(u, v) <= 0 && c(v, w) <= 0 ⇒ c(u, w) <= 0)) && c(a, b) <= 0 && c(b, d) <= 0) && 0 <= a && a <= 9) && 0 <= d && d <= 9 ⇒ c(a, d) <= 0 does not follow from the parameters' sets and its `where`
  known: assumed c(a, b) <= 0, assumed c(b, d) <= 0, assumed -a <= 0, assumed a + -9 <= 0, assumed -d <= 0, assumed d + -9 <= 0
  A declared result is a claim decided at its definition (ADR 0072), a formula by the logic's own procedures (ADR 0145): every quantifier taken by its polarity, the rest by the Omega test. Fix the body, or the claim, or narrow a parameter's set.
```

With `b ∈ 0..9` it is proven, as `before3` was over `Int`.

Here is the ranking at work on a whole algorithm: two tables, each sorted by c, merged into one
sorted by c. The merge takes the smaller head each step, the left table's on a tie. Its invariant
says what is placed so far is sorted, and is at most everything neither table has given yet:

<!-- file docs/book/code/claims/merge.oro -->
```go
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

---

## 19.9 The edge of the method

Chapter 18's two methods, intervals and facts, and this chapter's formulas over them, are
strong on one kind of statement: sums of unknowns, each multiplied by a constant, compared with
`<=`, `<`, `==`. That is called **linear** arithmetic. Outside it
the compiler knows less than you do, and it is worth collecting, in one place, every wall
this book has walked into.

| the true thing | why it is not found | seen in |
|---|---|---|
| `row * width + col >= 0` | a product of two unknowns is not linear | chapter 14 |
| `a != b` gives `a - b != 0` | "not equal" is two cases, not one inequality | below |
| `n < 0xD800 \|\| n > 0xDFFF` | an "or" in a fact is two cases | chapter 10 |
| `hi - lo` shrinks from both ends | termination looks for one variable moving | chapter 13, §19.4 |
| each `a[i] <= a[i+1]` gives `a[0] <= a[n-1]` | a chain of n steps: induction, not one instance | below |

One product is not on the list, and it shows how a wall is taken down:

<!-- file docs/book/code/claims/square.oro -->
```go
export fn square(n ∈ -1000..1000) (r ∈ Int) ensure r >= 0 { n * n }
```

<!-- gen go docs/book/code/claims/square.oro -->
```go
func ClaimsSquare(v0 int) int {
    v9 := (v0 * v0)
    return v9
}
```

A square is never negative, and a child knows it, and both methods know it now. Intervals take
`n * n` as one number times itself: the image of −1000..1000 under squaring is 0..1000000, where
two *independent* factors from −1000..1000 would give −1000000..1000000. The image of
any interval lo..hi is m²..M², M the larger of |lo| and |hi| and m the smallest |n| in it, 0 when
the interval holds 0. The facts know one thing about products: `n * n` is an unknown of its own,
with the fact `0 <= n * n` attached, a theorem stated once for every square. So this `ensure` and
a result's set `(0..1000000)` are both proven.

Any other product of two unknowns is still outside, in both: the theorem is about a square, and
an interval of a product of two names is the box of their corners:

<!-- file docs/book/code/claims/no-product.oro -->
```go
export fn product(x ∈ -1000..1000, y ∈ -1000..1000) (0..1000000) { x * y }
```

<!-- gen go docs/book/code/claims/no-product.oro -->
```
gen: product: the body does not establish 0 <= result && result <= 1000000; its result is [-1000000, 1000000]
```

which is right: `x * y` is −1000000 at x = 1000, y = −1000.

A second law is stated the same way, and it was on the list until it was written down. Chapter 7
said `mod` is the remainder that is *never negative*: for n ≥ 1, `x mod n` is in 0..n−1 whatever x
is. So a table of two is read at it, for an `n` on either side of zero:

<!-- file docs/book/code/claims/mod.oro -->
```go
export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n mod 2] }
```

<!-- gen go docs/book/code/claims/mod.oro -->
```go
func ClaimsParity(v0 int, v1 []*big.Int) *big.Int {
    v17 := (v0 & 1)
    v18 := v1[v17]
    return v18
}
```

The other remainder takes the dividend's sign, so −1 % 2 is −1, and the same program with it is
refused, rightly:

<!-- file docs/book/code/claims/no-rem.oro -->
```go
export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n % 2] }
```

<!-- gen go docs/book/code/claims/no-rem.oro -->
```
gen: claims-parity: t[n % 2] is an indexing, and 0 <= n % 2 does not follow
```

<!-- file docs/book/code/claims/no-unequal.oro -->
```go
export fn ratio(a ∈ 0..9, b ∈ 0..9) (Int) where a != b { 100 / (a - b) }
```

<!-- gen go docs/book/code/claims/no-unequal.oro -->
```
gen: claims-ratio: `/` requires a - b != 0, which does not follow
  known: assumed ne(a,b), assumed -a <= 0, assumed a + -9 <= 0, assumed -b <= 0, assumed b + -9 <= 0
```

The fact is right there in the list, `ne(a,b)`, and the goal is the same statement moved
across the equals sign. "Not equal" means "less *or* greater", two cases, and the method
works with single inequalities. Write `a < b` (§18.4's `strict`) and it is one.

<!-- file docs/book/code/claims/no-steps.oro -->
```go
use io

fn ends(a ∈ Array(Int)) (r ∈ Bool)
    where len(a) >= 1 && (∀ i ∈ 0..len(a)-2 : a[i] <= a[i+1])
    ensure r
{
    a[0] <= a[len(a) - 1]
}

export fn main() { io.print_int(if ends(array { 1, 2, 3 }) { 1 } else { 0 }) }
```

<!-- gen go docs/book/code/claims/no-steps.oro -->
```
gen: ends: ends: the body does not establish its `ensure`: len(a) >= 1 && (∀ i ∈ 0..len(a) - 2 : a(i) <= a(i + 1)) ⇒ a(0) <= a(len(a) - 1) does not follow from the parameters' sets and its `where`
  known: assumed -len(a) + +1 <= 0, assumed -len(a) <= 0 (fact len-nonneg)
  A declared result is a claim decided at its definition (ADR 0072), a formula by the logic's own procedures (ADR 0145): every quantifier taken by its polarity, the rest by the Omega test. Fix the body, or the claim, or narrow a parameter's set.
```

"Each element at most the next" is a true way to say *sorted*, and from it the first is at most
the last. But that takes one step per position, `a[0] <= a[1] <= … <= a[n-1]`, as many steps as
the table is long: an induction, and applying the `∀` at a few chosen positions never makes one.
The read `a[i+1]` is not at the `∀`'s own variable, which is exactly where the theorem above stops.
Say *sorted* the way §19.4 does, every pair, and it is one step.

Some of these are gaps that will close, as the square's and `mod`'s did. But the wall as a
whole is not an accident, and the next section is why.

---

## 19.10 Sound, and not complete

Two words describe any checker.

It is **sound** if everything it accepts is true. It is **complete** if everything true is
accepted.

This compiler aims to be sound and makes no attempt to be complete. That is a choice, and
it is forced. In 1929 Mojżesz Presburger proved that statements of linear arithmetic over
the whole numbers, the kind in §18.4, can *always* be decided: there is a procedure that
answers true or false for every one. Add multiplication of unknowns and the picture
changes completely. In 1970 Yuri Matiyasevich finished the proof that no procedure can
decide whether an equation in whole numbers with multiplication has a solution. And in 1953
Henry Rice had shown the general case: *every* interesting question about what a program
computes is undecidable. Chapter 13's halting problem was the first instance.

So any checker for a real language faces the same three-way choice, and can have only two:

| | accepts only true claims | accepts every true claim | always answers |
|---|---|---|---|
| a checker that guesses | no | yes | yes |
| a prover that searches forever | yes | yes | no |
| **this compiler** | **yes** | **no** | **yes** |

It always answers, quickly, and "proven" is always right. The price is the third thing: it
sometimes answers "does not follow" about something true.

That changes how to read a refusal. **"Does not follow" is not "this is wrong".** It is "I
could not show this from what I have". Sometimes the program is wrong, and the compiler has
just saved you (§18.4's `no-strict`, every off-by-one in chapter 14). Sometimes the program
is right and the compiler is short of a fact or of a method. You have three responses, and
you have used all three.

**Say more in a header.** Narrow a parameter's set, add a `where`. It costs nothing at run
time and makes the function's assumptions part of its interface. Most refusals end here.

**Test.** Write the condition as a guard: `if 0 <= k && k < len(t) { … } else { … }`. The
test runs, so it costs a comparison, and it makes the program say what happens when the
condition is false. Chapter 13's "a guard you are sure of" and chapter 14's binary search
are this. It is the right answer when the fact comes from outside, and an honest answer
when it is true but beyond the method.

**Ask for a trap.** Where a value must be held in a word, as an argument of Go's own function must, and the
proof that it fits fails, the `-checked` flag emits the host's own overflow check in place of
the proof:

<!-- file docs/book/code/claims/no-add.oro -->
```go
use go
use go/strconv

export fn sum_text(a ∈ go.Word, b ∈ go.Word) (String) { strconv.Itoa(a + b) }
```

<!-- gen go docs/book/code/claims/no-add.oro -->
```
gen: claims-sum-text: 1 of 1 integer operation(s) cannot be proven to stay inside the word of target go, [-9223372036854775808, 9223372036854775807] and [0, 18446744073709551615]
  + [-18446744073709551616, 18446744073709551614] in a + b
```

<!-- gen go docs/book/code/claims/no-add.oro -checked -->
```go
	v2 := int(v0 + v1)
	v3 := (v2 ^ v0)
	v4 := (v2 ^ v1)
	v5 := (v3 & v4)
	v7 := (v5 < 0)
	var v8 int
	if v7 {
		panic("int overflow")
	} else {
		v8 = v2
	}
	v10 := (strconv.Itoa(v8))
	return v10
```

Two words may add to more than a word holds, and Go's `Itoa` takes a word, so without
the flag the function is refused. (The language's `decimal` takes any integer, and is not.) With it, the addition is done and then checked, and the program stops if it
wrapped. Go's `+` wraps, so the check is a fact about the wrapped sum: it left the word exactly when
its sign is unlike both operands' signs, `((s ^ a) & (s ^ b)) < 0`. That is
chapter 17's `expect`, supplied by the build line: the program still never computes a wrong
number, it has only traded a proof for a possible stop. `-checked` covers arithmetic and
nothing else. A position in a table or a divisor is proven, or guarded by a test you write, and a claim
in a header is proven: `-checked` does not make `no-digits` above compile.

The order of those three is the order to try them in.

---

## 19.11 A type is a set

One more thing was quietly true all along. This book has never used the word *type* for
something separate from *set*. In `fn f(n ∈ 0..9, s ∈ String, t ∈ Array(Int))`, the three
things after `∈` are all sets, written in the same place in the same way: a range, a named
set, a set of tables. There is no second language for types.

The coarse sets are checked first, and a mismatch between them is what other languages call
a type error:

<!-- file docs/book/code/claims/no-text.oro -->
```go
export fn plus(n ∈ 0..9) (Int) { n + "one" }
```

<!-- gen go docs/book/code/claims/no-text.oro -->
```
gen: plus: in argument 2 of `+`: a string literal is String, but Int is required here
```

<!-- file docs/book/code/claims/no-number.oro -->
```go
export fn name(n ∈ 0..9) (String) { n }
```

<!-- gen go docs/book/code/claims/no-number.oro -->
```
gen: name: n is 0..9, but String is required here
```

<!-- file docs/book/code/claims/no-table.oro -->
```go
export fn bump(t ∈ Array(Int)) (Int) { t + 1 }
```

<!-- gen go docs/book/code/claims/no-table.oro -->
```
gen: bump: in argument 1 of `+`: t is Array(Int), but Int is required here
```

"`n` is 0..9, but String is required": a number is not a member of the set of strings. That
is the same *kind* of statement as "5 is not a member of 0..3", only coarser, and settled by
a cheaper check that needs no arithmetic. A classical type system is the part of this
chapter that stops at the coarse sets. This language keeps going.

Sets are built with the notation chapter 7 began:

| written | the set |
|---|---|
| `Int`, `Nat`, `Bool`, `String`, `F64` | the basic ones |
| `lo..hi`, `lo..`, `..hi` | a range of integers |
| `D(k, lo..hi)` | decimals with `k` places (chapter 9) |
| `Array(S)` | tables with elements in `S` |
| `S × T` | pairs (chapter 11) |
| `'a ∪ 'b(T)` | a variant (chapter 11) |
| `set { x ∈ S : φ }` | the members of `S` for which φ holds |

The last is the general one, and it is how mathematics writes a set by a property:

<!-- file docs/book/code/claims/types.oro -->
```go
set Small = set { n ∈ Int : 0 <= n && n < 10 }

export fn twice(n ∈ Small) (0..18) { n + n }
```

<!-- gen go docs/book/code/claims/types.oro -->
```go
func ClaimsTwice(v0 int) int {
    v9 := (v0 + v0)
    return v9
}
```

`Small` is "the integers `n` with `0 <= n < 10`", and the compiler read it as the range
0..9: `n + n` was proven in 0..18. A set written by a property is a claim like any other.
Its formula becomes a fact where a value is known to be in the set, and an obligation where
a value must be shown to be.

---

## 19.12 What it costs

Go back through the emitted code of this chapter and the last and look for the claims. `chain`'s three-part
`where` is one table read. `gap`'s claim on a binding is one subtraction. `third`'s header,
the call's obligation and `at`'s range are `v0[2]`. `twice`'s set is `v0 + v0`.

**A claim that is proven is erased.** It is used once, while compiling, and then it is
gone. The program that runs is the program you would have written in C with no checks at
all, and the difference is that someone checked.

The industry has changed its mind about that price more than once, and each time after a bill.
Intel paid 475 million dollars for the Pentium's division (chapter 9) and afterwards began proving
its processors' arithmetic correct instead of only testing it. The software that flies the Paris
Métro's driverless line 14, running since 1998, was developed with 27,000 proved lemmas and no
unit tests. A complete operating system kernel, seL4, was proved in 2009 to do what its
specification says, at a cost of about twenty person-years for under ten thousand lines of C.
Those are heroic efforts with specialist tools. The bet of this language is a modest one: that a
compiler can prove the small, common things, every index and every overflow, for everybody, with
no tool to learn.

That is the other half of chapter 7's bargain. A language that checks at run time (Go's
index checks, Java's exceptions) pays a little on every operation, forever, and still finds
the bug only when the bad input arrives, in production. A language that does not check (C)
pays nothing and finds the bug when an attacker does. Proof is the one arrangement that
costs nothing at run time and finds the bug before the program exists. What it costs is
this chapter: a compiler that sometimes needs to be told a thing you consider obvious.

---

## 19.13 What other languages do

| | what can be stated | who checks | when | if it cannot be shown |
|---|---|---|---|---|
| Oroboros | sets, ranges, linear relations, and `∀` and `∃` over them | the compiler's own procedures | compiling | refused; add a fact, a test or `-checked` |
| C, Go, Java | coarse types | a type checker | compiling | n/a: finer facts cannot be stated |
| Eiffel, and `assert` anywhere | any condition | the running program | at run time | the program stops |
| Ada SPARK, Dafny, Why3 | any formula | an external theorem prover (SMT) | compiling | a timeout or "unknown"; add annotations |
| Liquid Haskell, F* | types refined by formulas | an SMT solver | compiling | the same |
| Rust | types, ownership, lifetimes | the compiler | compiling | refused for ownership; bounds are checked at run time |
| Coq, Lean, Agda | anything | a small trusted kernel | compiling | you write the proof yourself |

The nearest relatives are in the fourth and fifth rows: languages where a claim is a
formula and a machine proves it. They state far more than this language can (loop
invariants of any shape, properties of data structures), and they pay with an external
solver whose answers depend on its version and its time limit. A proof that went through
yesterday can time out today.

This language chose the other side of that trade. It decides a smaller class of statements,
with procedures that are part of the compiler, always finish and give the same answer every
time. What it cannot decide it says so, in a message that lists what it knew.

The idea that a type can be a set with a formula attached, checked by a decision procedure,
is called *refinement types* and dates from 1991 (Freeman and Pfenning). The procedure for
linear integer arithmetic that the compiler's is checked against is William Pugh's *Omega
test* (1991), a descendant of Fourier's.

---

## What to remember

- **`ensure` names the result and states something about it**, proven at the definition for
  every argument the header admits, and a fact at every call.
- **`ensure` and `assert` may say `∀`, `∃`, `⇒` and `⇔`**, over integers, the program's values
  and remainders by constants. Every quantifier ranges over a set you write, and is decided for
  all its values at once.
- **An `assert` never runs.** It is proven where it stands, or the program is refused.
- **A `∀` over a table's positions** is proven by applying the known ones at the positions read:
  sortedness in a `where`, and an invariant over the part of a table a loop has walked. A chain
  of steps, each element against the next, needs induction, which this does not do.
- **A function may be a parameter**, its set an arrow, `c ∈ fn(u ∈ S, v ∈ S) (Int) pure`, and a
  law it must obey a named set of functions; a call owes the law of what it passes.
- **The methods are for linear arithmetic.** Products of unknowns, quotients, `mod`, "not
  equal" and "or" are where true things get refused.
- **The compiler is sound and not complete.** "Does not follow" means "I could not show
  it". Then: say more in a header; or test, and say what happens otherwise; or, for
  arithmetic, build with `-checked`.
- **A type is a set.** A type error is the coarsest kind of refused membership.
- **A proven claim is erased.** It costs nothing at run time.

## Not built yet, and the decisions

Not built, each waiting for its turn in the plan or for a program that needs it:

- **`spec` and `lemma`**: a definition that exists only to be reasoned about, and a statement
  proven once, by its steps, by induction where it needs it, and then used. Without them a
  claim that needs induction, such as "the sum of this table is …", cannot be stated.
- **`-checked` for a bounded `∀`**: running the statement as a loop where it could not be proven.
- **A quantifier over several names at once.**
- **A sort's promise.** `sort.by` is used in this book and its result is sorted, but the
  statement that it is, and is a rearrangement of its input, is not yet a claim the compiler has
  proven of it; the merge inside it is (§19.8).
- **Sets of text.** A claim such as "this string is a date" needs sets of strings described by
  patterns, which are in the research and not in the language.
- **An invariant does not feed the range analysis.** A bound that an invariant proves must be
  repeated as a test for the arithmetic to be kept in the machine word (§19.4's search), and a
  result bounded only by an invariant relating three values is not seen as bounded at all.
- **A dead guard** is not refused (chapter 5).

The decisions behind the chapter, each with what was rejected: the logic's formulas, `assert`,
and what is proven by which procedure
([ADR 0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md),
with [logic-research.md](../logic-research.md)); a table's set is a statement about each element
([0170](../decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md)); a function as
a parameter, its set an arrow, and a pure one something the logic can reason about
([0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md));
a named set of functions, an order read through its rank, and what a sort owes
([0180](../decisions/0180-a-preorder-is-read-through-its-rank-licensed-by-a-proof.md),
[0181](../decisions/0181-a-sort-owes-its-comparators-law-over-its-elements.md),
[0177](../decisions/0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md)); a square
is one number twice ([0110](../decisions/0110-a-square-is-the-products-quadratic-form-by-polarization.md));
own decision procedures and no external prover, with what that gives up
([0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md)).

---

Next: [chapter 20](20-targets.md), Targets. Where `io.print_line` comes from, and how to describe a host's
function so that the compiler can check what you say about it.

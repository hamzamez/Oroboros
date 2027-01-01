# 19. Proofs

[Chapter 18](claims.md) showed how the compiler proves the claims a program makes almost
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
> then erased.** No `assert` runs, unless you ask for the ones that were not proven to be run.
>
> **The compiler never accepts a false statement, and it sometimes refuses a true one.** The
> last sections say exactly where, and why that cannot be otherwise.

Along the way: the leap year proven and a wrong one caught, a sorted table and a search of it,
what it means for a function to obey a law, the theorem that says where every such checker
must stop, and what all of this costs when the program runs, which is nothing.

The examples are in [code/claims/](code/claims/), with [chapter 18](claims.md)'s. `go run docs/book/check.go
docs/book/proofs.md` re-runs every block. Checked 2026-12-27.

---

## 19.1 `ensure`

A header's `ensure` states something about the result by name:

<!-- file docs/book/code/claims/ensure.oro -->
```oro
export fn abs(n ∈ -1000..1000) (r ∈ Int) ensure r >= 0 {
    if n < 0 { -n } else { n }
}
```

<!-- gen go docs/book/code/claims/ensure.oro -->
```go
func ClaimsAbs(v0 int) int {
    if (v0 < 0) {
        return (0 - v0)
    }
    return v0
}
```

In the first branch `n < 0`, so `-n` is positive. In the second `n >= 0`. Either way the
result is not negative, and the interval of the result shows it.

`ensure` may also relate the result to the parameters. `clamp` promises a result between
`lo` and `hi`:

<!-- file docs/book/code/claims/clamp.oro -->
```oro
export fn clamp(x ∈ Int, lo ∈ Int, hi ∈ Int) (r ∈ Int) where lo <= hi ensure lo <= r && r <= hi {
    case { x < lo -> lo; x > hi -> hi; else -> x }
}
```

<!-- gen go docs/book/code/claims/clamp.oro -->
```go
func ClaimsClamp(v0 *big.Int, v1 *big.Int, v2 *big.Int) *big.Int {
    if (v0.Cmp(v1) < 0) {
        return v1
    }
    if (v0.Cmp(v2) > 0) {
        return v2
    }
    return v0
}
```

(`Int` is every integer, so a host hands `clamp` three `*big.Int`s, [chapter 7](integers.md)'s rule; the claim
is the same at any size.) The claim is about the three branches at once, and the compiler takes it apart the same way. In
the first, `x < lo` and the result is `lo`. In the second, `x > hi` and it is `hi`. In the third,
the two failed tests leave `lo <= x <= hi`. Each case is a question of the kind [§18.4](claims.md#the-second-method-facts) answers.

A function with several results names each, and a claim may relate them. Half of a number, rounded down, and
the rest of it:

<!-- file docs/book/code/claims/no-split.oro -->
```oro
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
oro: split, line 4: the body does not establish its `ensure`, a <= b
```

The two came in the wrong order, and the claim says so: with `a` the rest and `b` the half, `a <= b` would be
`n - n / 2 <= n / 2`, which an odd `n` breaks. The other way round it holds for every `n`:

<!-- file docs/book/code/claims/split.oro -->
```oro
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
```oro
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
oro: leap, line 6: the body does not establish its `ensure`, r ⇔ (∃ k ∈ Int : y == 4 * k) && !(∃ k ∈ Int : y == 200 * k) || (∃ k ∈ Int : y == 400 * k)
```

The year that shows the mistake is 1900: 100 divides it and 200 does not, so the body says "not a
leap year" and the claim says "leap year". The message names the place: the claim is decided at
each value the body can end in, and the one refused is where 4 and 100 both divide y and the
answer is `y % 400 == 0`. The compiler did not try years. It decided the formula
for every y in 1..9999 at once. The rule as the calendar states it:

<!-- file docs/book/code/claims/leap.oro -->
```oro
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
  quantifier, and is decided by the method of [§18.4](claims.md#the-second-method-facts) with integers instead of fractions (the Omega
  test, 1991).

`y % 4`, a remainder, is read exactly here, as `y = 4 · q + m` with `0 <= m <= 3`, which [§19.9](#the-edge-of-the-method)'s
table says the facts cannot do. A formula is the place to say it.

### A claim about an answer that may be nothing

An `ensure` may name an answer that may be nothing, or a failure, and say when it is which.
[Chapter 11](data.md)'s `digit_of` answered a digit or nothing. Its header can say exactly when:

<!-- file docs/book/code/claims/no-digit.oro -->
```oro
export fn digit(c ∈ 0..127) (o ∈ Option(0..9)) ensure 48 <= c && c <= 57 ⇒ o == 'some(c - 48) {
    if c > 48 && c <= 57 { 'some(c - 48) } else { 'none }
}
```

<!-- gen go docs/book/code/claims/no-digit.oro -->
```
oro: digit, line 2: the body does not establish its `ensure`, 48 <= c && c <= 57 ⇒ o == 'some(c - 48)
```

The body tests `c > 48`, and character 48 is `0`: the function would say that zero is no digit.
The set of the result, `Option(0..9)`, could not catch that, since `'none` is in it. The sentence
does. With `>=`, and the other half said too:

<!-- file docs/book/code/claims/digit.oro -->
```oro
use io

fn digit(c ∈ 0..127) (o ∈ Option(0..9)) ensure (48 <= c && c <= 57 ⇒ o == 'some(c - 48)) && (c < 48 || c > 57 ⇒ o == 'none) {
    if c >= 48 && c <= 57 { 'some(c - 48) } else { 'none }
}

export fn main() {
    case digit(55) { 'some(d) -> io.print_int(d); 'none -> io.print_line("not a digit") }
    case digit(65) { 'some(d) -> io.print_int(d); 'none -> io.print_line("not a digit") }
}
```

<!-- run go docs/book/code/claims/digit.oro -->
```
7
not a digit
```

`o == 'some(c - 48)` is [chapter 11](data.md)'s equality of variants, the tag and then what it carries, used
as a claim. [Chapter 24](targets.md) meets the same shape on a host's function, where "no error" has to mean
"all of it was written".

## 19.3 `assert`

`assert φ` in a block claims φ at that point. It is proven from the facts there, or the program is
refused, and after it φ is one more fact. A midpoint that is exactly halfway is a mistake when
`lo + hi` is odd:

<!-- file docs/book/code/claims/no-assert.oro -->
```oro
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
oro: mid, line 5: an `assert` does not follow at its point: 2 * m == lo + hi
  known: 0 <= k, k <= 3
  false at: m = 5, lo = 1, k = 1
```

The second round calls `mid(1, 10)`: `lo + hi` is 11, and no m has 2m = 11. The midpoint is 5. What does hold is that m is between the two,
and that every number from `lo` to `m` is at most halfway:

<!-- file docs/book/code/claims/assert.oro -->
```oro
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

An `assert` before an `again` can say why a loop stops. [Chapter 13](loop.md) left one at *0 of 1 loop(s)
proven terminating*, the odd part of a number ([§13.8](loop.md#does-it-stop)): its author knew that half of `x` is less
than `x`, and the page did not say it. Say what falls, where it falls:

<!-- file docs/book/code/claims/odd-part.oro -->
```oro
export fn odd_part(n ∈ 1..10^9) (1..10^9) {
    loop x = n {
        x % 2 == 0 -> { assert x / 2 < x; again(x / 2) }
        else -> x
    }
}
```

<!-- gen go docs/book/code/claims/odd-part.oro -->
```
note: odd-part: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

The `assert` is proven where it stands, from what is known of `x` there, and then it is a fact at
the `again`, which is where the compiler asks whether the loop's number falls ([§18.5](claims.md#where-facts-come-from)). An
`assert` that is false is refused as any other, so a loop cannot be talked into ending.

## 19.4 Claims about a table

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

A loop's invariant ([§18.5](claims.md#where-facts-come-from)) may be such a statement too. A table's greatest element is kept in `m`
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
  known: 0 <= lo, lo <= 0
  false at: lo = 0, hi = 0
```

Refused. With `hi` at `m - 1` the second `∀` would claim that `a[m - 1]` is too large, and
nothing says so: the search has skipped a square it never read. A test finds this bug only if
the target happens to sit on the skipped square.

It is worth knowing what this proof does *not* say. It is about what the search answers, and
says nothing about whether it answers. Write `again(m, hi)` for `again(m + 1, hi)` in the other
arm: every statement in the invariant still holds, so the search would never answer falsely,
and on a part of two elements it would go round forever. [Chapter 13](loop.md)'s count of loops is where
that half is kept, and it tells the two apart: every loop is proven to end with this search, and one
is not with `again(m, hi)`.

Until December 2026 this program needed two crutches. The midpoint had to be carried as a third
loop variable, and the first arm had to test five things the invariant already ruled out,
because the analysis that keeps arithmetic inside the machine word did not read invariants. It
does now, and the program above is the one you would write.

The table may also be one the loop is filling, a buffer ([chapter 15](state.md)). Its invariant speaks of the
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
  false at: i = 3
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
exactly that is known, and nothing else. The C chapter's buffers are proven so ([§27.9](c.md#text-from-windows)): Windows
promises a 0 somewhere in the path it wrote, and that position is the one the claim is proven at.

## 19.5 A table a function fills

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

## 19.6 The set of what a function gives back

`Array(0..9)` in a header says "every element is in 0..9" wherever it stands. At a parameter the call owes it
([chapter 15](state.md)). As a result, the body does:

<!-- file docs/book/code/claims/no-digits.oro -->
```oro
fn digits(a ∈ 0..1000, b ∈ 0..1000) (Array(0..9)) { array { a / 111, b } }

export fn first(a ∈ 0..1000) (Int) { digits(a, 4)[0] }
```

<!-- gen go docs/book/code/claims/no-digits.oro -->
```
oro: digits, line 1: the body does not establish that its result is in Array(0..9)
```

`a / 111` is at most 9, and `b` may be anything up to 1000. The last digit of `b` is one:

<!-- file docs/book/code/claims/digits.oro -->
```oro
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
```oro
fn total(b ∈ Array(0..9) inout) (Int) where len(b) > 1 { b[0] + b[1] }

export fn pair(n ∈ 0..1000) (Int) {
    var t := array { n : _ ∈ 0..1 }
    total(t)
}
```

<!-- gen go docs/book/code/claims/no-lend.oro -->
```
oro: pair, line 5: total's parameter b is in buffer(0..9), which is not proven here
  false at: n = 43
  run at n = 43: false there
```

and the function owes it of what it leaves there. A buffer of nines is in `Array(0..9)`, and one element more than
nine is not:

<!-- file docs/book/code/claims/no-bump.oro -->
```oro
fn bump(b ∈ Array(0..9) inout, i ∈ 0..len(b)-1) { b[i] := b[i] + 1 }

export fn third() (Int) {
    var t := array { 9 : _ ∈ 0..3 }
    bump(t, 2)
    t[2]
}
```

<!-- gen go docs/book/code/claims/no-bump.oro -->
```
oro: bump, line 1: the body does not establish that what it leaves in the buffer it is lent is in Array(0..9): its elements are [0, 10]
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
```oro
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
oro: larger, line 6: the body does not establish its `ensure`, c(r, x) >= 0
```

The `ensure` is decided once, at the definition, for every function the set holds, so the compiler
knows nothing of c but its name. When `x` wins, the claim needs c(x, x) ≥ 0, and a function could
answer anything there. What every comparison obeys is a law: comparing the other way round turns
the answer over. State it, and it is assumed:

<!-- file docs/book/code/claims/larger.oro -->
```oro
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
```oro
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
oro: main, line 12: larger's `where` is false at a call: larger requires ∀ u ∈ Int : ∀ v ∈ Int : c(u, v) == 0 - c(v, u), which does not hold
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

A whole sort needs one more idea. The library's `sort.by` ([chapter 15](state.md)) merges runs of width 1, then 2, 4, …, and a run starts
at a multiple of the width: "w divides s" for an unknown w is not linear, so no claim over the
positions alone says where the runs are. A table can: `rs[i]`, the start of the run position i is
in, written beside each merge, makes "a run is sorted" the linear `i <= j && rs[i] == rs[j] ⇒
c(a[i], a[j]) <= 0`. [lib/sort.oro](../../lib/sort.oro) is written so, and `sort.by` promises that its result
is in order, proven once for every order there is. Nothing the program computes reads `rs`: only its
invariants and assertions do. A table only the claims read is the logic's, and the logic never
prints, so once every claim is decided the compiler takes the table out with what wrote it, and
the Go it prints is the sort without its proof: two tables, and no trace of `rs`. (A sort promises
more than order, that nothing is lost. Saying that takes a way to *count*, and [chapter 20](induction.md) has it.)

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
is as much of a refusal ([§19.10](#sound-and-not-complete)).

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

The third record, `either`, joins numbers by `|`, [chapter 8](bits.md)'s "or" of bits. Its laws are decided for
numbers of any size, because a law written with `&`, `|` and `⊕` alone is true of numbers exactly
when it is true of one bit, and one bit has two values to try.

Such a record is given to a definition and is nothing more: it is no value of the running program, so it goes in no table and no definition gives one back. Nothing is paid for it either. Where the table is
known only while the program runs, the Go that `combine` becomes is a loop with an addition in it, and no record, no function and no call.

---

## 19.9 The edge of the method

[Chapter 18](claims.md)'s two methods, intervals and facts, and this chapter's formulas over them, are
strong on one kind of statement: sums of unknowns, each multiplied by a constant, compared with
`<=`, `<`, `==`. That is called **linear** arithmetic. Outside it
the compiler knows less than you do, and it is worth collecting, in one place, every wall
this book has walked into.

| the true thing | why it is not found | seen in |
|---|---|---|
| `a <= b` gives `a * a <= b * b` | a product of two unknowns is not linear, and these two share no factor | [chapter 20](induction.md) |
| `n < 0xD800 \|\| n > 0xDFFF` | an "or" in a fact is two cases | [chapter 10](text.md) |
| each `a[i] <= a[i+1]` gives `a[0] <= a[n-1]` | a chain of n steps: induction, not one instance | below, and [chapter 20](induction.md) |

One product is not on the list, and it shows how a wall is taken down:

<!-- file docs/book/code/claims/square.oro -->
```oro
export fn square(n ∈ -1000..1000) (r ∈ Int) ensure r >= 0 { n * n }
```

<!-- gen go docs/book/code/claims/square.oro -->
```go
func ClaimsSquare(v0 int) int {
    return (v0 * v0)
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
```oro
export fn product(x ∈ -1000..1000, y ∈ -1000..1000) (0..1000000) { x * y }
```

<!-- gen go docs/book/code/claims/no-product.oro -->
```
oro: product, line 1: the body does not establish 0 <= result && result <= 1000000; its result is [-1000000, 1000000]
```

which is right: `x * y` is −1000000 at x = 1000, y = −1000.

What the facts do know of products is how to multiply out. A product of sums is written as a sum of
products before anything is compared, so an identity of school algebra is proven as it stands:

<!-- file docs/book/code/claims/identity.oro -->
```oro
export fn gap(a ∈ 0..1000, b ∈ 0..1000) (r ∈ Int) ensure r == a * a - b * b {
    (a + b) * (a - b)
}
```

<!-- gen go docs/book/code/claims/identity.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    return ((v0 + v1) * (v0 - v1))
}
```

A second law is stated the same way, and it was on the list until it was written down. [Chapter 7](integers.md)
said `mod` is the remainder that is *never negative*: for n ≥ 1, `x mod n` is in 0..n−1 whatever x
is. So a table of two is read at it, for an `n` on either side of zero:

<!-- file docs/book/code/claims/mod.oro -->
```oro
export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n mod 2] }
```

<!-- gen go docs/book/code/claims/mod.oro -->
```go
func ClaimsParity(v0 int, v1 []*big.Int) *big.Int {
    return v1[(v0 & 1)]
}
```

The other remainder takes the dividend's sign, so −1 % 2 is −1, and the same program with it is
refused, rightly:

<!-- file docs/book/code/claims/no-rem.oro -->
```oro
export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n % 2] }
```

<!-- gen go docs/book/code/claims/no-rem.oro -->
```
oro: parity, line 1: t[n % 2] is an indexing, and 0 <= n % 2 does not follow
  known: 0 <= n + 100, n <= 100
  false at: n = -1
```

"Not equal" is a harder fact than it looks, since it means "less *or* greater", two cases, and
the method of [§18.4](claims.md#the-second-method-facts) works with single inequalities. The compiler splits it for you:

<!-- file docs/book/code/claims/unequal.oro -->
```oro
export fn ratio(a ∈ 0..9, b ∈ 0..9) (Int) where a != b { 100 / (a - b) }
```

<!-- gen go docs/book/code/claims/unequal.oro -->
```
note: ratio: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
```

The goal, `a - b != 0`, is the fact `a != b` moved across the equals sign, proven once for
`a < b` and once for `a > b`.

<!-- file docs/book/code/claims/no-steps.oro -->
```oro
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
oro: ends, line 7: the body does not establish its `ensure`, r
```

"Each element at most the next" is a true way to say *sorted*, and from it the first is at most
the last. But that takes one step per position, `a[0] <= a[1] <= … <= a[n-1]`, as many steps as
the table is long: an induction, and applying the `∀` at a few chosen positions never makes one.
The read `a[i+1]` is not at the `∀`'s own variable, which is exactly where the theorem above stops.
Say *sorted* the way [§19.4](#claims-about-a-table) does, every pair, and it is one step. Or make the induction yourself:
[chapter 20](induction.md) gives a proof a name and lets it use itself, and this very program is its first example.

Some of these are gaps that will close, as the square's and `mod`'s did, and some are yours to
close, with a proof of your own. But the wall as a whole is not an accident, and the next section is
why.

---

## 19.10 Sound, and not complete

Two words describe any checker.

It is **sound** if everything it accepts is true. It is **complete** if everything true is
accepted.

This compiler aims to be sound and makes no attempt to be complete. That is a choice, and
it is forced. In 1929 Mojżesz Presburger proved that statements of linear arithmetic over
the whole numbers, the kind in [§18.4](claims.md#the-second-method-facts), can *always* be decided: there is a procedure that
answers true or false for every one. Add multiplication of unknowns and the picture
changes completely. In 1970 Yuri Matiyasevich finished the proof that no procedure can
decide whether an equation in whole numbers with multiplication has a solution. And in 1953
Henry Rice had shown the general case: *every* interesting question about what a program
computes is undecidable. [Chapter 13](loop.md)'s halting problem was the first instance.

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
just saved you ([§18.4](claims.md#the-second-method-facts)'s `no-strict`, every off-by-one in [chapter 14](tables.md)). Sometimes the program
is right and the compiler is short of a fact or of a method. The `run at` line tells you which,
where there is one ([§18.4](claims.md#the-second-method-facts)): *false there* is a bug with its input attached, *it holds there* is a
gap, and *not decided there either* says the run could not tell. Here is that third one:

<!-- file docs/book/code/claims/no-ones.oro -->
```oro
use go/math/bits

// how many of n's binary digits are 1: never more than n itself
export fn ones(n ∈ 0..20) (Int) {
    k = bits.OnesCount64(n)
    assert k <= n
    k
}
```

<!-- gen go docs/book/code/claims/no-ones.oro -->
```
oro: ones, line 6: an `assert` does not follow at its point: k <= n
  known: 0 <= n, n <= 20
  false at: n = 0, for all that is known of `go/math/bits`.OnesCount64
  run at n = 0: not decided there either
```

The claim is true: a number has no more 1 digits than its own size. But `bits.OnesCount64` is Go's, and all the
compiler knows of its answer is the set its declaration gives, 0 to 64: that is what *for all that is known of* it
says. So 0 looks like a place where `k <= n` could
fail, and when the compiler goes to run the function at 0, it stops at the call it cannot make. It does not say
*false there*, which it has not shown, nor *it holds there*, which it has not seen.

You have three responses, and you have used the first two.

**Say more in a header.** Narrow a parameter's set, add a `where`. It costs nothing at run
time and makes the function's assumptions part of its interface. Most refusals end here.

**Test.** Write the condition as a guard: `if 0 <= k && k < len(t) { … } else { … }`. The
test runs, so it costs a comparison, and it makes the program say what happens when the
condition is false. [Chapter 13](loop.md)'s "a guard you are sure of" and [chapter 14](tables.md)'s binary search
are this. It is the right answer when the fact comes from outside, and an honest answer
when it is true but beyond the method.

**Have it checked while the program runs.** Build with the flag `-checked`, and every claim that is not
proven becomes a test at the place where it is stated. The program goes on if it is true and stops if
it is false. Here is a promise that the elements of a table are digits, and tables for which it is
true at first:

<!-- file docs/book/code/claims/no-small.oro -->
```oro
use io

fn first(t ∈ Array(0..255)) (0..9) where len(t) > 0 {
    assert ∀ i ∈ 0..len(t) - 1 : t[i] <= 9
    t[0]
}

export fn main() {
    loop n = 1 {
        n > 20 -> ()
        else -> { io.print_int(first(alloc(array { n * 3, n }))); again(n + 1) }
    }
}
```

<!-- gen go docs/book/code/claims/no-small.oro -->
```
oro: first, line 4: an `assert` does not follow at its point: ∀ i ∈ 0..len(t) - 1 : t(i) <= 9
  known: 2 < 3 * n, 3 * n <= 60
  false at: n = 4
```

<!-- run go docs/book/code/claims/no-small.oro -checked -->
```
3
6
9
panic: an `assert` is false: ∀ i ∈ 0..len(t) - 1 : t(i) <= 9
…
```

The `∀` has become a loop over the table. At n = 4 the first element is 12, and the program stops
*before* it uses it, with the sentence that was false. The compiler says how many claims it left
to be tested:

<!-- gen go docs/book/code/claims/no-small.oro -checked -->
```
note: main: 3 of 3 integer operations bounded; 2 of 2 loop(s) proven terminating
note: -checked: 1 claim(s) are checks, not proofs
```

An `assert`, a `where` at a call, a result's set, a position in a table, a divisor: whatever is stated
and not proven is tested, and whatever *is* proven costs nothing, flag or no flag. After a test the
claim is a fact, so what follows from it is proven and not tested again. Two kinds are refused all the same. One
is a claim the compiler knows to be false: there is nothing to wait for. The other is a claim that
no loop could finish testing:

<!-- file docs/book/code/claims/no-every.oro -->
```oro
export fn f(a ∈ 0..9, b ∈ 0..9) (Int) {
    assert ∀ k ∈ Int : k * a != k * b + 1
    a
}
```

<!-- gen go docs/book/code/claims/no-every.oro -checked -->
```
oro: f, line 2: an `assert` does not follow at its point: ∀ k ∈ Int : k * a != k * b + 1, and -checked cannot run it: it is of every integer, or of a set without end
```

Arithmetic is tested the same way. Where a value must be held in a word, as an argument of Go's own
function must, and the proof that it fits fails, the flag emits the host's own overflow check:

<!-- file docs/book/code/claims/no-add.oro -->
```oro
use go
use go/strconv

export fn sum_text(a ∈ go.Word, b ∈ go.Word) (String) { strconv.Itoa(a + b) }
```

<!-- gen go docs/book/code/claims/no-add.oro -->
```
oro: sum-text: 1 of 1 integer operation(s) cannot be proven to stay inside the word of target go, [-9223372036854775808, 9223372036854775807] and [0, 18446744073709551615]
  + [-18446744073709551616, 18446744073709551614] in a + b, line 4
```

<!-- gen go docs/book/code/claims/no-add.oro -checked -->
```go
	v2 := int(v0 + v1)
	if (((v2 ^ v0) & (v2 ^ v1)) < 0) {
		panic("int overflow")
	}
	return (strconv.Itoa(v2))
```

Two words may add to more than a word holds, and Go's `Itoa` takes a word, so without
the flag the function is refused. (The language's `decimal` takes any integer, and is not.) With it, the addition is done and then checked, and the program stops if it
wrapped. Go's `+` wraps, so the check is a fact about the wrapped sum: it left the word exactly when
its sign is unlike both operands' signs, `((s ^ a) & (s ^ b)) < 0`. That is
[chapter 17](failures.md)'s `expect`, supplied by the build line: the program still never computes a wrong
number, it has only traded a proof for a possible stop.

The order of those three is the order to try them in.

**And while you are still writing it, a draft.** A program half written has claims you will prove tomorrow, and one that
`-checked` cannot test refuses the whole of it today. `-draft` goes on: what is proven is proven, what can be
tested is tested, and what is left is *named*. The claim above, which no loop could finish:

<!-- gen go docs/book/code/claims/no-every.oro -draft -->
```
note: a draft: 0 claim(s) are run where they stand, 1 are not checked
note:   not checked: line 2: an `assert` does not follow at its point: ∀ k ∈ Int : k * a != k * b + 1: it is of every integer, or of a set without end
```

What is the harm in going on past a claim that may be false? None, if nobody relies on it, and a draft sees to
that: *a claim not checked is not known*. Here `pick` asks, in a roundabout way, that `i` be a place of its table, and
`main` calls it with an `i` that is not:

<!-- file docs/book/code/claims/no-yet.oro -->
```oro
use io

// the numbers past i are more than the places of t
fn pick(t ∈ Array(0..9), i ∈ Nat) (0..9) where ∀ k ∈ Nat : k >= len(t) ⇒ i < k { t[i] }

export fn main() {
    loop i = 0 {
        i > 5 -> ()
        else -> { io.print_int(pick(array { 4, 7, 1 }, i)); again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/claims/no-yet.oro -draft -->
```
note: main: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
note: a draft: 1 claim(s) are run where they stand, 1 are not checked
note:   not checked: line 9: pick requires ∀ k ∈ Nat : k >= len(t) ⇒ i < k, which does not follow here: it is of every integer, or of a set without end
```

<!-- run go docs/book/code/claims/no-yet.oro -draft -->
```
4
7
1
panic: array { 4, 7, 1 }[i] is an indexing, and (0 <= i && i < 3) is false here
…
```

Why is a claim *run* that nobody wrote? `t[i]` needed no test inside `pick`: its proof rested on the `where`. This call does not
keep the `where`, as far as anyone knows, so the proof is worth nothing here, and the index is tested instead. A draft
may stop. It never reads past the end of a table, and a claim seen to be false is refused as ever. When
every claim is proven, the draft is the program, the same code, and the flag can go.

### An answer that is easier to check than to find

Sometimes the test is the better tool, and not a retreat. A sudoku is a board of 81 cells, some
filled in, to be completed so that each digit from 1 to 9 stands in every row, every column and every
box of nine. Finding the answer is a search, with guesses taken back. Proving that the search is right
would take pages. But an *answer* is 81 digits, and whether they are right can be seen at a glance.
So state that, as a set:

<!-- part examples/table/certified.oro -->
```oro
set Board = set { b ∈ Array(0..9) : len(b) == 81 }
…
// every digit in every line
set Solved = set { b ∈ Board : ∀ n ∈ 0..26 : ∀ d ∈ 1..9 : ∃ k ∈ 0..8 : b[at(n, k)] == d }
```

*In each of the 27 lines, for each digit, there is a place that holds it.* (`at(n, k)` is the k-th cell of
the n-th line.) The solver's header says that what it gives back, if anything, is in that set:

<!-- part examples/table/certified.oro -->
```oro
fn solve(given ∈ Board) (r ∈ Option(Solved)) {
```

The compiler cannot prove it, and says so:

<!-- gen go examples/table/certified.oro -->
```
oro: solve, line 56: the body does not establish its `ensure`, result ∈ Option(set { b ∈ Array(0..9) : len(b) == 81 && (∀ n ∈ 0..26 : ∀ d ∈ 1..9 : ∃ k ∈ 0..8 : b(at(n, k)) == d) })
```

Built with `-checked` it runs, and the board is tested once, at the one place where `solve` gives it
out:

<!-- run go examples/table/certified.oro -checked -->
```
534678912
672195348
198342567
859761423
426853791
713924856
961537284
287419635
345286179
```

There may still be a bug in the search. If there is, the program stops instead of printing a wrong board, and
everything after `solve` takes a `Solved` for what it says. Such a program is said to **certify** its
answer. (That a program should check its own work, where checking is easier than working, was proposed by
Manuel Blum and Sampath Kannan in 1989.)

---

## 19.11 A type is a set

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

Sets are built with the notation [chapter 7](integers.md) began:

| written | the set |
|---|---|
| `Int`, `Nat`, `Bool`, `String`, `F64` | the basic ones |
| `lo..hi`, `lo..`, `..hi` | a range of integers |
| `D(k, lo..hi)` | decimals with `k` places ([chapter 9](numbers.md)) |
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

Membership is a test as well, [chapter 7](integers.md)'s `∈`, so `if n + 1 ∈ Even { half(n + 1) } else { 0 }` compiles.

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

[Chapter 7](integers.md) used `∖` on ranges, `-9..9 ∖ 0..0`, and [chapter 11](data.md) used `∪` to list a variant's tags. They are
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
which is [chapter 5](choice.md)'s `&&` over two claims it already knew how to ask and how to use. `∪` is `||`,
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
is in its own set ([§12.3](records.md#each-label-once-every-label-given)):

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

An intersection never *adds* a label. A set of records means exactly its labels ([§12.4](records.md#the-order-is-not-part-of-it)), so nothing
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
The caller of `winner` has to promise that each entry is one, and [§19.4](#claims-about-a-table)'s `∀` says it:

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
([§14.6](tables.md#functions-over-tables)), and that stays true of one whose end is known to the run alone: the number `len(names)`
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
A function that asks what its set is, as [chapter 21](every-set.md)'s do, is not covered by it, and [§21.11](every-set.md#what-it-costs-and-what-a-set-cannot-say) shows
the refusal.

---

## 19.12 What it costs

Go back through the emitted code of this chapter and the last and look for the claims. `chain`'s three-part
`where` is one table read. `gap`'s claim on a binding is one subtraction. `third`'s header,
the call's obligation and `at`'s range are `v0[2]`. `twice`'s set is `v0 + v0`.

**A claim that is proven is erased.** It is used once, while compiling, and then it is
gone. The program that runs is the program you would have written in C with no checks at
all, and the difference is that someone checked.

The industry has changed its mind about that price more than once, and each time after a bill.
Intel paid 475 million dollars for the Pentium's division ([chapter 9](numbers.md)) and afterwards began proving
its processors' arithmetic correct instead of only testing it. The software that flies the Paris
Métro's driverless line 14, running since 1998, was developed with 27,000 proved lemmas and no
unit tests. A complete operating system kernel, seL4, was proved in 2009 to do what its
specification says, at a cost of about twenty person-years for under ten thousand lines of C.
Those are heroic efforts with specialist tools. The bet of this language is a modest one: that a
compiler can prove the small, common things, every index and every overflow, for everybody, with
no tool to learn.

That is the other half of [chapter 7](integers.md)'s bargain. A language that checks at run time (Go's
index checks, Java's exceptions) pays a little on every operation, forever, and still finds
the bug only when the bad input arrives, in production. A language that does not check (C)
pays nothing and finds the bug when an attacker does. Proof is the one arrangement that
costs nothing at run time and finds the bug before the program exists. What it costs is
this chapter: a compiler that sometimes needs to be told a thing you consider obvious.

---

## 19.13 What other languages do

| | what can be stated | who checks | when | if it cannot be shown |
|---|---|---|---|---|
| Oroboros | sets, ranges, linear relations, `∀` and `∃` over them, and functions defined by recursion ([chapter 20](induction.md)) | the compiler's own procedures | compiling | refused; add a fact, a proof, a test or `-checked` |
| C, Go, Java | coarse types | a type checker | compiling | n/a: finer facts cannot be stated |
| Eiffel, and `assert` anywhere | any condition | the running program | at run time | the program stops |
| Ada SPARK, Dafny, Why3 | any formula | an external theorem prover (SMT) | compiling | a timeout or "unknown"; add annotations |
| Liquid Haskell, F* | types refined by formulas | an SMT solver | compiling | the same |
| Rust | types, ownership, lifetimes | the compiler | compiling | refused for ownership; bounds are checked at run time |
| Coq, Lean, Agda | anything | a small trusted kernel | compiling | you write the proof yourself |

The nearest relatives are in the fourth and fifth rows: languages where a claim is a
formula and a machine proves it. They state more than this language can (sets and sequences
as values of a proof, properties of linked structures), and they pay with an external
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
- **An `assert` is proven where it stands, or the program is refused.** It does not run.
- **A `∀` over a table's positions** is proven by applying the known ones at the positions read:
  sortedness in a `where`, and an invariant over the part of a table a loop has walked. A chain
  of steps, each element against the next, needs induction: [chapter 20](induction.md).
- **A function may be a parameter**, its set an arrow, `c ∈ fn(u ∈ S, v ∈ S) (Int) pure`, and a
  law it must obey a named set of functions; a call owes the law of what it passes.
- **A law is said once**, as a function whose body is a formula, `fn associative(S, op) { ∀ a, b, c
  ∈ S : … }`, and a set is its record and the names of its laws. A refusal names the law.
- **The methods are for linear arithmetic.** Products of unknowns, quotients, `mod`, "not
  equal" and "or" are where true things get refused.
- **The compiler is sound and not complete.** "Does not follow" means "I could not show
  it". Then: say more in a header; or test, and say what happens otherwise; or build with
  `-checked`, and every claim not proven is tested where it stands. While a program is being written, `-draft`
  also goes on past a claim that no test can decide, names it, and takes it as known nowhere.
- **A type is a set.** A type error is the coarsest kind of refused membership. A set may be given
  by a property, `set { x ∈ S : φ }`, or by a formula, `set { e : x ∈ S }`, and stand inside another.
- **`∪`, `∩` and `∖` mean "or", "and" and "and not" of membership**, on every kind of set. Two sets
  of different kinds meet in nothing, and their union needs a tag.
- **A set given to a call may have a condition**, `last(set { x ∈ Nat : x % 2 == 0 }, t)`, or end
  at a length. The caller owes that every element is in it, and the answer is in it.
- **A proven claim is erased.** It costs nothing at run time.

## Not built yet, and the decisions

Not built, each waiting for its turn in the plan or for a program that needs it:

- **A set with a property among a map's values**, or in a constructor you declare: give the variant a
  parameter, as `Option` has, and put the set there.
- **Sets of text.** A claim such as "this string is a date" needs sets of strings described by
  patterns, which are in the research and not in the language.
- **A dead guard** is not refused ([chapter 5](choice.md)).
- **An order of texts in a claim.** `<` and `+` take numbers in a claim as in a program, and
  between two texts they are refused. [Chapter 10](text.md)'s `order.compare_strings` is the order of texts.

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
a record of functions with its laws
([0298](../decisions/0298-a-record-of-functions-with-laws-is-a-parameters-set.md)); a law said once by its name, the
set operators by membership on every kind of set, and a set of records exact
([0308](../decisions/0308-a-record-set-is-exact-and-a-law-is-said-once.md), hamza's decisions of 2026-12-27); own decision procedures and no external prover, with what that gives up
([0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md)); a claim not proven is run where it can
be, when asked ([0232](../decisions/0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md)), and a draft
names what cannot be ([0321](../decisions/0321-a-draft-runs-what-is-not-quickly-proven.md)); a set with a
property inside another, and a set by its elements' formula
([0228](../decisions/0228-a-separation-inside-a-former-is-its-predicate-lifted.md),
[0229](../decisions/0229-a-replacement-is-a-separation-of-the-least-set-that-holds-its-image.md));
a set given to a call may have a condition, and why one proof serves every such set
([0319](../decisions/0319-a-set-given-to-a-call-may-have-a-condition.md)).

Haskell's laws for `Monoid` are in the documentation of `Data.Monoid`, in its `base` library. That the
loop over a `Monoid(Nat)` had to say `a >= 0` until 2026-12-28 is finding 392 in the [index](README.md),
and the `case` over a difference is finding 396. That a law of `&`, `|` and `⊕` is decided on one bit
is the compiler's result `onebit-2026-12-28`.

The theorem behind [§19.11](#a-type-is-a-set)'s last pages is J. C. Reynolds, "Types, Abstraction and Parametric
Polymorphism", *Information Processing 83*, 1983, and its name is from P. Wadler, "Theorems for
free!", *Functional Programming Languages and Computer Architecture*, 1989.

---

Next: [chapter 20](induction.md), Induction. Over the wall of [§19.9](#the-edge-of-the-method): proofs with a name, and a way to
say what a loop computes.

# 46. `ensure`, `∀` and `assert`

[Chapter 44](claims.md) showed how the compiler proves the claims a program makes almost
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

The examples are in [code/claims/](code/claims/), with [chapter 44](claims.md)'s. `go run docs/book/check.go
docs/book/proofs.md` re-runs every block.


## 46.1 `ensure`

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

(`Int` is every integer, so a host hands `clamp` three `*big.Int`s, [chapter 5](integers.md)'s rule; the claim
is the same at any size.) The claim is about the three branches at once, and the compiler takes it apart the same way. In
the first, `x < lo` and the result is `lo`. In the second, `x > hi` and it is `hi`. In the third,
the two failed tests leave `lo <= x <= hi`. Each case is a question of the kind [§45.1](facts.md#the-second-method-facts) answers.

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

## 46.2 Claims with `∀` and `∃`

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
  quantifier, and is decided by the method of [§45.1](facts.md#the-second-method-facts) with integers instead of fractions (the Omega
  test, 1991).

`y % 4`, a remainder, is read exactly here, as `y = 4 · q + m` with `0 <= m <= 3`, which [§50.1](edge.md#the-edge-of-the-method)'s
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
as a claim. [Chapter 65](targets.md) meets the same shape on a host's function, where "no error" has to mean
"all of it was written".

## 46.3 `assert`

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
oro: mid, line 5: an `assert` is false: 2 * m == lo + hi
  false at: lo = 0, hi = 1, m = 0
```

`lo + hi` is 1, and no m has 2m = 1. The program never calls `mid(0, 1)`, and that changes nothing: **an
`assert` is a statement about the function, at every value its header takes**, as a loop's invariant is
([chapter 45](facts.md)). What is true by the callers alone is the header's to say, as a `where`.

What does hold is that m is between the two, and that every number from `lo` to `m` is at most halfway:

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

An `assert` before an `again` can say why a loop stops; [chapter 47](stops.md) shows it.

## 46.4 The set of what a function gives back

`Array(0..9)` in a header says "every element is in 0..9" wherever it stands. At a parameter the call owes it
([chapter 18](state.md)). As a result, the body does:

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

## 46.5 Claims about a function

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

## What to remember

- **`ensure` names the result and states something about it**, proven at the definition for
  every argument the header admits, and a fact at every call.
- **`ensure` and `assert` may say `∀`, `∃`, `⇒` and `⇔`**, over integers, the program's values
  and remainders by constants. Every quantifier ranges over a set you write, and is decided for
  all its values at once.
- **An `assert` is proven where it stands, or the program is refused.** It does not run. It is said of every value the header takes, and one that is false at some of them is refused whatever the calls are.
- **A function may be a parameter**, its set an arrow, `c ∈ fn(u ∈ S, v ∈ S) (Int) pure`, and a
  law it must obey a named set of functions; a call owes the law of what it passes.
- **A proven claim is erased.** It costs nothing at run time.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#proofs). What other languages do about it is in [Coming from another language](languages.md#proofs).

Next: [chapter 47](stops.md), Does it stop?

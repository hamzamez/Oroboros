# 18. Claims

Since [chapter 7](integers.md) this book has leaned on one sentence: *the compiler proves it, or refuses the
program.* An addition fits the word. A divisor is not zero. A position is inside its table. A
rounding lands in its set. A string has no zero in it. Each time the text said "proven" and
moved on, and each refusal said only that something "does not follow".

This chapter opens the box. The question is: **when the compiler says "proven" or "does not
follow", what did it actually do, and what can you do when it is wrong to refuse?**

The answer is three sentences.

> **Every claim becomes an obligation**: a statement that must be true at one place in the
> program, for every input the headers allow.
>
> **The compiler gathers facts and tries two methods**: intervals, which track the range of
> each value, and linear arithmetic, which combines facts like `i < n` and `n <= len`.
>
> **It never accepts a false claim, and it sometimes refuses a true one.** When it does, you
> tell it more.

Along the way: three ways of knowing a program is right and what each is worth, a method for
solving inequalities that is two hundred years old, a sorting method that was wrong for
thirteen years, and a way to find out what the compiler knows.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go
docs/book/claims.md` re-runs every block. Checked 2026-12-23.

---

## 18.1 Three ways of knowing

How do you know a function is right?

**You can test it.** Run it on some inputs and look. Every working programmer does, and it
catches a great deal. Its limit was put in one sentence by Edsger Dijkstra in 1969: *testing
shows the presence of bugs, never their absence.* A function with two 64-bit parameters has
more possible inputs than there are atoms in a mountain. You tried twelve.

**You can give it a type.** Say `n` is an `int` and `s` is a `string`, and the compiler
refuses `n + s` for every input at once, without running anything. That is knowledge of a
different kind: about *all* inputs. Its limit is that the statements are coarse. "This is an
integer" does not say "this is a valid position in that table", and the bugs that hurt are
of the second kind.

**You can prove it.** State exactly what must hold, `0 <= i < len(t)`, and show it follows
from what is known. This is as strong as a type and as fine as you like. Its limit is that
proofs are work, and that some true things are hard to prove.

This language's bet is that the third kind can be made nearly as cheap as the second, for
the statements that matter most in ordinary programs, if the compiler does the proving and
the statements are kept to a kind it is good at. That kind is what this chapter describes.

---

## 18.2 What gets proven

Here is every obligation this book has met, in one table. Each row is something that must
be true at a particular place, and each was a refusal you have seen.

| where | what must hold | chapter |
|---|---|---|
| `a + b`, `a * b`, `a - b`, where a word must hold it | the value fits the target's word | 7 |
| `a / b`, `a % b` | `b` is not zero | 7 |
| `a << k`, `a >> k` | `k` is not negative | 8 |
| a result declared `(S)` | the body's value is in `S` | 7 |
| `ensure ψ` | ψ holds of the result | 7 |
| a call `f(e)` where `f(x ∈ S)` | `e` is in `S` | 7 |
| a call of `f … where φ` | φ holds of the arguments | 7 |
| `round(S, e)` | the rounded value is in `S` | 9 |
| `round(F64, x + y)` | the sum is within the doubles' range | 9 |
| `string_of(n)` | `n` is a scalar value | 10 |
| a call needing `nulfree(s)` | `s` has no character 0 | 10 |
| `t[i]` | `0 <= i` and `i < len(t)` | 14 |
| `x ∈ S = e` | `e` is in `S` | this chapter |

They look different and are one thing. Each is a *formula*, a statement that is true or
false, about the values at that point. An **obligation** is a formula the compiler must show
to be true there, whatever the inputs. If it can, the program is accepted and the formula is
thrown away: nothing of it reaches the emitted code. If it cannot, the program is refused,
and the message names the formula.

Where a claim is checked depends on which side of it you are on:

- A function's **parameter sets and `where`** are obligations at every place it is *called*,
  and facts *inside* its body.
- Its **result set and `ensure`** are obligations inside its body, and facts for the caller that names the result: `x = f(a)`,
  `(x, y) = f(a)`, or the call as a statement.
- For an **exported** function the caller is outside the program, where nothing can be
  checked. So an export's parameter claims are simply assumed, and they are the program's
  statement to the outside world of what it accepts.

A parameter's set is owed at the call whether or not the body reads the parameter. The
header is the claim, and a body that ignores its argument does not make the claim true:

<!-- file docs/book/code/claims/unread.oro -->
```oro
use io

fn label(s ∈ String) (Int) { 7 }

export fn main() {
    io.print_int(label(3))
    ignore(label(4))
}
```

<!-- build go docs/book/code/claims/unread.oro -->
```
oro: main, line 6: in argument 1 of io.print_int: label's s: an integer literal is Int, but String is required here
```

The message names the call you wrote, `label`, and its argument. `ignore(label(4))` owes the
same claim: discarding a value drops the value, not what the program said about it. Given a
string, the call holds:

<!-- file docs/book/code/claims/unread-ok.oro -->
```oro
use io

fn label(s ∈ String) (Int) { 7 }

export fn main() {
    io.print_int(label("x"))
}
```

<!-- run go docs/book/code/claims/unread-ok.oro -->
```
7
```

Nor is a set so wide that a claim of it goes without saying. `-2^63..2^63-1` is every integer a machine word
holds, and an `Int` is any integer at all, so a call owes it as it would owe `0..9`:

<!-- file docs/book/code/claims/no-word.oro -->
```oro
fn grade(v ∈ -2^63..2^63-1) (Int) { v / 10 }

export fn top(n ∈ 0..9) (Int) { grade(2^63 + n) }
```

<!-- gen go docs/book/code/claims/no-word.oro -->
```
oro: top, line 3: grade's parameter v is in -2^63..2^63-1, and is given a value outside it
```

---

## 18.3 The first method: intervals

[Chapter 7](integers.md) introduced this, and it is worth doing once slowly. For every value in the program
the compiler keeps the smallest and largest it could be.

<!-- file docs/book/code/claims/mix.oro -->
```oro
export fn mix(a ∈ 0..10, b ∈ 5..7, c ∈ Bool) (-8..33) {
    s = a + b
    d = if c { s * 2 } else { 3 - a }
    d - 1
}
```

<!-- gen go docs/book/code/claims/mix.oro -->
```
note: mix: 4 of 4 integer operations bounded; 0 of 0 loop(s) proven terminating
```

Follow it by hand:

| value | reasoning | interval |
|---|---|---|
| `a` | its header | 0..10 |
| `b` | its header | 5..7 |
| `s = a + b` | smallest plus smallest, largest plus largest | 5..17 |
| `s * 2` | both ends doubled | 10..34 |
| `3 - a` | 3 minus the *largest* `a`, 3 minus the *smallest* | −7..3 |
| `d` | either branch: the smallest of both, the largest of both | −7..34 |
| `d - 1` | | −8..33 |

and −8..33 is what the header claims, so the claim holds. Each operation has a small rule
for how intervals pass through it. Subtraction crosses the ends over. An `if` takes the
*union* of its branches, because the compiler does not know which one runs. A condition
narrows: inside `if n < 10 { … }`, the interval of `n` is cut off at 9.

Intervals are fast, simple and good enough for most of the arithmetic obligations in a
program: "does it fit the word" is a question about how big a value can get, and that is
what an interval records. The count in the note line, *4 of 4 integer operations bounded*,
is intervals at work. (`oro check -v FILE` prints that count for a file,
with every operation it could not bound.)

They have one blind spot, and it is a large one. **An interval describes each value alone.**
It cannot record that two values are related.

<!-- file docs/book/code/claims/through.oro -->
```oro
export fn gap(a ∈ 0..100, b ∈ 0..100, c ∈ 0..100) (0..100) where a <= c && c <= b { b - a }
```

`b - a`, with `a <= c` and `c <= b`, is plainly between 0 and 100. But as intervals, `b` is
0..100 and `a` is 0..100, and 0..100 minus 0..100 is −100..100: the smallest `b` minus the
largest `a`. The facts that make the claim true are relations *between* names, and an interval
has nowhere to put them. It compiles all the same:

<!-- gen go docs/book/code/claims/through.oro -->
```
note: gap: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
```

because a claim that intervals do not establish is not refused yet: it goes to the second
method, facts ([§18.4](#the-second-method-facts)), which reads `a <= c` and `c <= b` together and finds `a <= b`.

Intervals themselves do keep two kinds of relation, the ones a program writes as a single
comparison of two names. A `where` is one, everywhere in the function:

<!-- file docs/book/code/claims/where-gap.oro -->
```oro
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) where a <= b { b - a }
```

<!-- gen go docs/book/code/claims/where-gap.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    return (v1 - v0)
}
```

`a <= b` is the statement `b - a >= 0`, a bound on a *difference*, and the compiler keeps it
beside the intervals: `b - a` meets it and is 0..100. A table of such bounds, one per pair of
names, is what the literature calls a **zone** (Antoine Miné, 2001), and the compiler keeps
only the entries a program wrote. The two names may be one record's fields, which a header reads
as a body does:

<!-- file docs/book/code/claims/rec-gap.oro -->
```oro
export fn gap(p ∈ record { lo ∈ 0..100, hi ∈ 0..100 }) (0..100) where p.lo <= p.hi { p.hi - p.lo }
```

<!-- gen go docs/book/code/claims/rec-gap.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    return (v0 - v1)
}
```

Go's function takes the fields in their alphabetical order, `hi` and then `lo`, so `v0 - v1` is
`p.hi - p.lo`. A branch's condition is the other kind, inside its branch:

<!-- file docs/book/code/claims/guard-gap.oro -->
```oro
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) { if a <= b { b - a } else { a - b } }
```

<!-- gen go docs/book/code/claims/guard-gap.oro -->
```
note: gap: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
```

Inside `if a <= b`, each name carries the comparison that let it in, and `b - a` meets it: with
`a <= b`, `b - a` is at least 0, and at most 100 − 0. In the other branch, `a > b`, so `a - b` is
at least 1. This is the one entry of a zone that a condition writes down, and it is enough for
Euclid's oldest form, which subtracts:

<!-- file docs/book/code/claims/subtract.oro -->
```oro
export fn gcd(a ∈ 1..1000, b ∈ 1..1000) (1..1000) {
    loop p = a, q = b {
        p == q -> p
        p > q -> again(p - q, q)
        else -> again(p, q - p)
    }
}
```

<!-- gen go docs/book/code/claims/subtract.oro -->
```
note: gcd: 2 of 2 integer operations bounded; 0 of 1 loop(s) proven terminating
```

Each difference is at least 1 under its arm's comparison, so `p` and `q` stay in 1..1000 and so
does the answer. (That the loop stops is true and not proven yet: **0 of 1**. [§18.5](#where-facts-come-from) comes back
to it.)

---

## 18.4 The second method: facts

For relations the compiler keeps a second thing: a list of **facts**, formulas known to be
true at a point. Here is the same function, with the claim moved onto a binding:

<!-- file docs/book/code/claims/gap.oro -->
```oro
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) where a <= b {
    d ∈ 0..100 = b - a
    d
}
```

<!-- gen go docs/book/code/claims/gap.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    return (v1 - v0)
}
```

`d ∈ 0..100 = b - a` is a binding with a claim: *`d` is `b - a`, and I say it is in 0..100.*
A claim on a binding is decided by the second method, which can use `a <= b`. It is proven,
`d` is then known to be in 0..100, and the result claim follows. ([§18.6](#a-claim-on-a-binding) is about this
construct.)

Take the `where` away to see what the compiler was working with:

<!-- file docs/book/code/claims/no-gap-fact.oro -->
```oro
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) {
    d ∈ 0..100 = b - a
    d
}
```

<!-- gen go docs/book/code/claims/no-gap-fact.oro -->
```
oro: gap, line 2: the claim d ∈ 0..100 is not proven: (b - a >= 0 && b - a <= 100) does not follow
  known: 0 <= a, a <= 100, 0 <= b, b <= 100
  false at: a = 1, b = 0
  run at a = 1, b = 0: false there
```

You have met this second line since [chapter 2](fn.md). Here is what it is. The first line gives the
goal, the two inequalities the set stands for. The `known:` line gives what the goal was set
against: the facts in force at that place, written in the program's own names. Here there are
four, all from the header. Inside, the compiler keeps each in one standard shape, *something
`<= 0`*:

| the fact, as printed | as the compiler holds it | from |
|---|---|---|
| `0 <= a` | `-a <= 0` | `a ∈ 0..100` |
| `a <= 100` | `a - 100 <= 0` | `a ∈ 0..100` |
| `0 <= b` | `-b <= 0` | `b ∈ 0..100` |
| `b <= 100` | `b - 100 <= 0` | `b ∈ 0..100` |

From these four, `0 <= b - a` does not follow: the `false at:` line has found `a` 1 and `b` 0, which obey all
four. With the `where`, a fifth fact joins the list, `a - b <= 0`, which is `a <= b`, which is the goal itself.

When you meet a refusal, read this line first, and ask whether the goal follows from what it
lists. The fix is nearly always to add the one fact that is missing.

The `known:` line is not everything the compiler knows. It lists the facts that touch the goal's values,
directly or through another fact, the nearest first. It stops at eight and says how many it
left out. It also leaves out what is always true, such as a length being at least 0. So a fact
you expected may be absent because it has nothing to do with the goal, or because the compiler
never had it. [§18.6](#a-claim-on-a-binding) shows how to ask about one fact directly.

### A fault in the program, or a gap in the compiler

The last two lines answer the question a refusal always raises: *is it me, or is it you?*

**`false at:`** comes from the facts. The compiler looked for values that make every known fact true and
the goal false, and here they are. If there are none, the goal follows, and there is no refusal. So the line
is a counterexample to the *argument*: from these facts alone, nobody could conclude the goal.

That does not yet make it a counterexample to the *program*. The facts are what the compiler knows, and
they may be less than what is true. So where it can, it goes and looks. **`run at`** is the function run at
those values, by the compiler, and what came of it. For `gap` it is *false there*: call it with 1 and 0,
and `d` is −1. The fault is the program's.

Now a division that can never go wrong:

<!-- file docs/book/code/claims/no-root.oro -->
```oro
export fn share(n ∈ 0..10) (Int) { 100 / ((n & 6) - 1) }
```

<!-- gen go docs/book/code/claims/no-root.oro -->
```
oro: share, line 1: `/` requires n & 6 - 1 != 0, which does not follow here
  known: 0 <= n, n <= 10
  false at: n = 1
  run at n = 1: it holds there: what the compiler knows does not decide it
```

The divisor is 0 only where `n & 6` is 1. But `n & 6` keeps the bits worth 2 and 4 and no other ([chapter 8](bits.md)),
so it is always even, and never 1. The compiler does not know that. To its second method `n & 6` is a number
somewhere in a range, and for all it can tell it might be 1. It offered n = 1, ran `share(1)`, and got a divisor
of −1. So it says so: *it holds there*. The refusal stands, since one good run proves nothing about the
others, but now you know its kind. The program is not wrong at the value the compiler suspected, and what is
wanted is a fact or a test, not a repair.

There is a third answer, *not decided there either*. The compiler says *false there* only when it has shown the
claim false at those values, and a run can stop short of that, for one where it meets a host's function, whose
answer the compiler cannot compute. Then the line tells you only that the run did not settle it. ([§19.10](proofs.md#sound-and-not-complete) shows
one.)

Where the values speak of a table there is no `run at` line, and there are two cases. `len(t) = 0` says how
long a table is and not what is in it, so there is nothing to run. And since December 2026 the line may give a
whole table, as [chapter 14](tables.md)'s off-by-one does: `false at: t = array { 2, 1, 1000 }, i = 3`. Those values were
not reasoned out of the facts. Before it looks for a proof, the compiler runs the function on arguments it
draws within the header, tables among them, and a run in which the requirement fails ends the search: the
line *is* the run, so it needs no second line to confirm it. That is also why a wrong line is refused in
seconds where its proof would have been sought for minutes.

And there is no `false at:` where the compiler could not find whole values in the effort it allows itself.
Then the `known:` line is what you have.

### Combining facts

The method earns its keep when no single fact is the goal and several together are.

<!-- file docs/book/code/claims/chain.oro -->
```oro
export fn chain(i ∈ Int, n ∈ Int, t ∈ Array(Int)) (Int) where 0 <= i && i < n && n <= len(t) {
    t[i]
}
```

<!-- gen go docs/book/code/claims/chain.oro -->
```go
func ClaimsChain(v0 int, v1 int, v2 []*big.Int) *big.Int {
    _ = v1
    return v2[v0]
}
```

`t[i]` needs `i < len(t)`. Nothing says that. What is known is `i < n` and `n <= len(t)`,
and the conclusion follows from the two *together*: `i` is below `n`, which is at most
`len(t)`.

How does a program find that? By adding inequalities, the way you would solve them on
paper. In whole numbers `i < n` is `i + 1 <= n`. Write the two facts with everything on the
left:

```
   i - n + 1  <=  0            (i < n)
   n - len    <=  0            (n <= len)
   ─────────────────  add them: the n cancels
   i - len + 1  <=  0          which is  i < len
```

To prove a goal, the compiler *assumes the opposite* and looks for a contradiction, adding
facts so as to cancel one unknown at a time. If it reaches something absurd, like `1 <= 0`,
the opposite was impossible and the goal holds. If every unknown is eliminated and no
absurdity appears, the goal does not follow. The method is **Fourier–Motzkin elimination**:
Joseph Fourier described it in 1826 and Theodore Motzkin rediscovered it in 1936. It is
schoolroom algebra, done exhaustively.

Weaken one fact by one character and the proof is gone:

<!-- file docs/book/code/claims/no-chain.oro -->
```oro
export fn chain(i ∈ Int, n ∈ Int, t ∈ Array(Int)) (Int) where 0 <= i && i <= n && n <= len(t) {
    t[i]
}
```

<!-- gen go docs/book/code/claims/no-chain.oro -->
```
oro: chain, line 2: t[i] is an indexing, and i < len(t) does not follow
  known: 0 <= i, i <= n, n <= len(t), 0 <= n
  false at: i = 0, len(t) = 0, n = 0
```

The `known:` line shows the chain, `i <= n` and `n <= len(t)`. With `i <= n` the sum of the
two facts gives only `i <= len(t)`, which allows `i == len(t)`,
one past the end. The refusal is correct, and it is [chapter 14](tables.md)'s off-by-one again.

Facts may carry multipliers, as long as each term is a number times an unknown:

<!-- file docs/book/code/claims/combine.oro -->
```oro
export fn combine(x ∈ 0..100, y ∈ 0..100, t ∈ Array(Int)) (Int) where 2 * x + 3 * y < len(t) {
    t[x + y]
}

export fn strict(a ∈ 0..100, b ∈ 0..100) (Int) where a < b { 1000 / (b - a) }
```

<!-- gen go docs/book/code/claims/combine.oro -->
```go
func ClaimsCombine(v0 int, v1 int, v2 []*big.Int) *big.Int {
    return v2[(v0 + v1)]
}

func ClaimsStrict(v0 int, v1 int) int {
    return (1000 / (v1 - v0))
}
```

- `combine`: is `x + y < len(t)`? Known: `2x + 3y < len(t)`, and `x` and `y` are not
  negative. Then `x + y <= 2x + 3y`, since the right side only adds more of each. Proven.
- `strict`: is `b - a` nonzero? Known: `a < b`, so `b - a >= 1`. Proven.

And each fails the moment the facts stop reaching:

<!-- file docs/book/code/claims/no-combine.oro -->
```oro
export fn combine(x ∈ 0..100, y ∈ 0..100, t ∈ Array(Int)) (Int) where x + y < len(t) {
    t[2 * x]
}
```

<!-- gen go docs/book/code/claims/no-combine.oro -->
```
oro: combine, line 2: t[2 * x] is an indexing, and 2 * x < len(t) does not follow
  known: 0 < len(t), 0 <= x, x <= 100, x + y < len(t), 0 <= y, y <= 100
  false at: len(t) = 2, x = 1, y = 0
```

<!-- file docs/book/code/claims/no-strict.oro -->
```oro
export fn strict(a ∈ 0..100, b ∈ 0..100) (Int) where a <= b { 1000 / (b - a) }
```

<!-- gen go docs/book/code/claims/no-strict.oro -->
```
oro: strict, line 1: `/` requires b - a != 0, which does not follow here
  known: 0 <= a, a <= 100, 0 <= b, b <= 100, a <= b
  false at: a = 0, b = 0
  run at a = 0, b = 0: false there
```

`x + y < len` says nothing about `2 * x` when `y` is 0 and `x` is large. And `a <= b` allows
`a == b`, a division by zero. Both programs are wrong, and the compiler found the input that
shows it without running anything.

---

## 18.5 Where facts come from

You have written facts in headers. Most of them the compiler collects for itself.

<!-- file docs/book/code/claims/sources.oro -->
```oro
fn at(t ∈ Array(Int), i ∈ 0..len(t)-1) (Int) { t[i] }

export fn third(t ∈ Array(Int)) (Int) where len(t) >= 3 { at(t, 2) }

export fn either(n ∈ 0..100, t ∈ Array(Int)) (Int) where len(t) >= 51 {
    if n > 50 { t[n - 50] } else { t[n] }
}

export fn equation(x ∈ 0..100) (Int) {
    y = x + 1
    z = y - x
    array { 10, 20 }[z]
}

export fn element(t ∈ Array(0..9)) (0..18) where len(t) > 0 { t[0] * 2 }

export fn counted(n ∈ 0..1000) (0..1000) {
    loop i = 0 {
        i < n -> again(i + 1)
        else -> i
    }
}
```

<!-- gen go docs/book/code/claims/sources.oro -->
```go
func ClaimsEither(v0 int, v1 []*big.Int) *big.Int {
    if (v0 > 50) {
        return v1[(v0 - 50)]
    }
    return v1[v0]
}

func ClaimsElement(v0 []byte) int {
    return (int(v0[0]) * 2)
}

func ClaimsEquation(v0 int) int {
    v4 := oroClaimstbledd3ceb7c8489272___byte[:]
    return int(v4[((v0 + 1) - v0)])
}

func ClaimsThird(v0 []*big.Int) *big.Int {
    return v0[2]
}
```

Five sources, one function each.

**Headers.** `at` says its `i` is in `0..len(t)-1`. A set's end may mention an earlier
parameter: the range of `i` depends on `t`. Inside `at` that is a fact, and `t[i]` is
proven. At the call `at(t, 2)` it is an obligation, `2 <= len(t) - 1`, and `third`'s own
`where len(t) >= 3` proves it. Ask for position 2 of a table known only to have two values:

<!-- file docs/book/code/claims/no-third.oro -->
```oro
fn at(t ∈ Array(Int), i ∈ 0..len(t)-1) (Int) { t[i] }

export fn third(t ∈ Array(Int)) (Int) where len(t) >= 2 { at(t, 2) }
```

<!-- gen go docs/book/code/claims/no-third.oro -->
```
oro: third, line 3: at requires 2 <= len(t) - 1, which does not follow here
  known: 1 < len(t)
  false at: len(t) = 2
```

A result's set may mention the parameters, and a result before it, and so may a table's elements. `split` cuts `n`
things into two shares, the first the larger; and `ends` says of its answer what its caller needs to use it:

<!-- file docs/book/code/claims/share.oro -->
```oro
fn split(n ∈ 2..1000) (big ∈ 1..n - 1, small ∈ 1..big) { (n - n / 2, n / 2) }

fn ends(n ∈ 1..1000) (Array(0..n - 1)) { array { 0, n - 1 } }

export fn picked(t ∈ Array(Int)) (Int) where 2 <= len(t) && len(t) <= 1000 {
    (big, small) = split(len(t))
    e = ends(len(t))
    t[big] + t[big - small] + t[e[1]]
}
```

Every lookup in `picked` is proven from the two headers alone: `big` from `big ∈ 1..n - 1`, `big - small` from
`small ∈ 1..big` beside it, and `e[1]` because each element of `e` is in `0..n - 1`. The two functions owe it in their
bodies. An odd number has no two equal shares, and it matters which
of them takes the one left over:

<!-- file docs/book/code/claims/no-share.oro -->
```oro
fn split(n ∈ 2..1000) (big ∈ 1..n - 1, small ∈ 1..big) { (n / 2, n - n / 2) }

export fn first(n ∈ 2..1000) (Int) { (big, small) = split(n); big }
```

<!-- gen go docs/book/code/claims/no-share.oro -->
```
oro: split, line 1: the body does not establish its `ensure`, small ∈ 1..big
```

**Conditions.** In `either`, the `if` splits the facts. In the first branch `n > 50`, so
`n - 50` is in 1..50. In the second `n <= 50`. With `len(t) >= 51` both lookups are inside.
Every `if`, every `case` arm and every loop guard adds a fact to its own branch and the
opposite fact to what follows.

**Equations.** `y = x + 1` is a fact too, an exact one. So `z = y - x` is known to be
exactly 1, whatever `x` is, and position 1 of a two-element table is inside. Intervals alone
would say `z` is somewhere in −99..101.

**The data's own laws.** A length is never negative, and the compiler knows it without being
told. `element` uses
another: a value read from an `Array(0..9)` is in 0..9, so twice it is in 0..18.

**Loops.** `counted` claims its result is in 0..1000, and the result is `i` on the way out.
What is known about a loop variable? It is different every time round. The compiler looks
for something true *every* time: an **invariant**. It guesses candidates of simple shapes
(`0 <= i`, `i <= n`), checks that each holds on entry and that each trip round preserves
it, and keeps the ones that survive. Here both do: `i` starts at 0, and it is increased only
when `i < n`, so it never passes `n`. With `n <= 1000`, the claim follows. This is what was
happening in [chapter 13](loop.md) every time a sum in a loop was "bounded by the number of trips", and
in [chapter 14](tables.md) when "the loop's own test is the proof".

### Stating an invariant yourself

The compiler's guesses come from what it sees in the loop: a variable against a constant, a
variable against another, one variable growing some fixed number of times as fast as another.
They go a long way. A counter moves along a board of 201 squares. Each square holds a digit, and
the digit says how far to move: two squares if it is more than 4, one otherwise. Where is the
counter after some number of turns, at most 100?

<!-- file docs/book/code/claims/walk-plain.oro -->
```oro
export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0 {
        i >= turns -> s
        board[s] > 4 -> again(i + 1, s + 2)
        else -> again(i + 1, s + 1)
    }
}
```

<!-- gen go docs/book/code/claims/walk-plain.oro -->
```
note: walk: 4 of 4 integer operations bounded; 1 of 1 loop(s) proven terminating
```

Proven, with nothing said. You can see why it is safe: the counter moves at most two squares a
turn, so after `i` turns it is at most at square `2 * i`, and with at most 100 turns that is
square 200, the last one. The compiler found the same thing, "`s` is at most twice `i`", by
noticing that every way round adds 1 to `i` and at most 2 to `s`.

Sometimes what is true every time round is spread over several variables, and no one of them
shows it. Change the game: a high digit does not move the counter, it *saves* two squares for
later, and a low digit moves one square plus everything saved.

<!-- file docs/book/code/claims/no-saved.oro -->
```oro
export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0, saved = 0 {
        i >= turns -> s
        board[s + saved] > 4 -> again(i + 1, s, saved + 2)
        else -> again(i + 1, s + saved + 1, 0)
    }
}
```

<!-- gen go docs/book/code/claims/no-saved.oro -->
```
oro: walk, line 4: board[s + saved] is an indexing, and s + saved < len(board) does not follow
  known: 0 <= s, s <= 20100, 0 <= saved, saved <= 200, 201 == len(board)
  false at: len(board) = 201, s = 201, saved = 0
```

The program is not wrong. Look at the values: `s` is 201 on turn 0, and on turn 0 `s` is 0. No run of this
loop gets there, and the board is a table, so the compiler could not run it to see. It only knows that `s` is
somewhere in 0..20100.

It is as safe as before, for nearly the same reason: each turn adds at most two to the counter
*and the savings together*. But `s` alone can now jump by any amount in one turn, and `saved`
alone goes up and down, so neither has a simple bound against `i`. What is bounded is their sum,
and the compiler did not think to try it.

So say it. A loop may state its invariant, after its variables and before its brace:

<!-- file docs/book/code/claims/saved.oro -->
```oro
use io

export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0, saved = 0 invariant 0 <= s && 0 <= saved && s + saved <= 2 * i {
        i >= turns -> s
        board[s + saved] > 4 -> again(i + 1, s, saved + 2)
        else -> again(i + 1, s + saved + 1, 0)
    }
}

export fn main() {
    board = array { (k * 7) % 10 : k ∈ 0..200 }
    io.print_int(walk(board, 7))
    io.print_int(walk(board, 100))
}
```

<!-- run go docs/book/code/claims/saved.oro -->
```
10
141
```

`invariant 0 <= s && 0 <= saved && s + saved <= 2 * i` is a claim like every other in this
chapter: proven, or the program is refused. The proof has two parts, and they are the two parts
of every proof by induction you have ever seen.

- **It holds on entry.** All three start at 0, and `0 + 0 <= 2 * 0`.
- **Every `again` keeps it.** Suppose it holds now, `s + saved <= 2 * i`. One arm goes round
  with `i + 1`, the same `s`, and `saved + 2`: the sum grew by 2, and so did `2 * i`. The other
  goes round with `s + saved + 1` and nothing saved: the sum grew by 1.

True at the start, and never broken by a step: so true every time. And then it is a *fact*
inside the loop. With `i < turns` (the first arm was not taken) and `turns <= 100`, `s + saved`
is at most 198, and `board[s + saved]` is inside.

<!-- gen go docs/book/code/claims/saved.oro -->
```go
note: walk: 6 of 6 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func ClaimsWalk(v0 []byte, v1 int) int {
    var v9 int = 0
    var v10 int = 0
    var v11 int = 0
    for ; ; v9 = (v9 + 1) {
        if (v9 >= v1) {
            break
        }
        if (int(v0[(v10 + v11)]) > 4) {
            v11 = (v11 + 2)
            continue
        }
        v10, v11 = ((v10 + v11) + 1), 0
        continue
    }
    return v10
}
```

The invariant is nowhere in the Go. It is not a test that runs: it was a statement to the
compiler, checked once, and then it was gone. That is the difference from [chapter 13](loop.md)'s
stated bounds, `b <= 4 * 10^18` in `fib`, which are real tests in the loop and which stop it
early if they are ever false. A guard says "stop if this fails". An invariant
says "this does not fail", and has to be right.

Each half of the proof can go wrong, and each has its own refusal. Go back to the first game,
two squares or one, and state an invariant for it by hand. Claim too much, that the counter
moves at most one square a turn:

<!-- file docs/book/code/claims/no-kept.oro -->
```oro
export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0 invariant 0 <= s && s <= i {
        i >= turns -> s
        board[s] > 4 -> again(i + 1, s + 2)
        else -> again(i + 1, s + 1)
    }
}
```

<!-- gen go docs/book/code/claims/no-kept.oro -->
```
oro: walk, line 2: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= s && s <= i
```

It holds on entry, and the arm that adds 2 breaks it. Or claim something false from the
first moment:

<!-- file docs/book/code/claims/no-entry.oro -->
```oro
export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0 invariant 1 <= s && s <= 2 * i {
        i >= turns -> s
        board[s] > 4 -> again(i + 1, s + 2)
        else -> again(i + 1, s + 1)
    }
}
```

<!-- gen go docs/book/code/claims/no-entry.oro -->
```
oro: walk, line 2: a loop's invariant does not hold on entry: 1 <= 0 && 0 <= 2 * 0
```

The message has put the starting values in for you: `s` is 0, and 1 is not at most 0.

Finding the invariant is the hard part of proving anything about a loop, and it is a skill.
The statement must be *weak enough to be true at the start*, *strong enough to give what
you want at the end*, and *of a shape each step preserves*. Robert Floyd in 1967 and Tony
Hoare in 1969 made this the foundation of reasoning about programs, and it is still how
every proof of a loop goes, by hand or by machine. Most loops in this book needed no stated
invariant because the compiler found theirs. When a loop of yours is refused, ask what is true
every time round, write it after the word `invariant`, and let the compiler tell you which half
of the proof fails.

The skill pays even when the program already works. Timsort is the sorting method of Python,
of Java and of Android, written by Tim Peters in 2002 and run uncountably often since. In 2015
five researchers set out to prove Java's version correct with a proof tool, expecting a formality.
They could not find an invariant that the code kept. The method holds a short stack of sorted
runs waiting to be merged and relies on their lengths growing in a certain way, and the code
that restored that property after a merge looked at the top three runs where four could be
out of order. So the stated invariant was false, and from the way it was false they built an
input, a table of sixty-seven million elements arranged just so, that made Java's standard sort
stop with an index out of range. Thirteen years of testing had not found it. Asking *what is
true every time round* found it, and the repair was one more comparison.

An invariant here is linear arithmetic over the loop's variables, like every fact in this
chapter. It may also speak of what a buffer the loop fills *holds*, which needs a `∀` over its
positions, so it waits for [chapter 19](proofs.md) ([§19.4](proofs.md#claims-about-a-table)). And it may say what the loop has computed so far,
"`p` is the factorial of `i - 1`", which needs a word for *factorial* that no formula here has:
[chapter 20](induction.md) gives it.

**An invariant may also be why a loop ends.** [§18.3](#the-first-method-intervals) left Euclid's subtracting loop at *0 of 1
loop(s) proven terminating*. On one way back `p` becomes `p - q` and `q` stays; on the other `q`
becomes `q - p` and `p` stays. So one number falls and the other does not rise, whichever way is
taken, provided that what is subtracted is at least 1. The compiler asks exactly that of a loop
whose end it does not see, of each number and each `again`: does it fall, does it stay, is it never
below 0? And it answers from what the program has claimed there. The loop had claimed nothing.
With its invariant:

<!-- file docs/book/code/claims/subtract-ends.oro -->
```oro
export fn gcd(a ∈ 1..1000, b ∈ 1..1000) (1..1000) {
    loop p = a, q = b invariant 1 <= p && 1 <= q {
        p == q -> p
        p > q -> again(p - q, q)
        else -> again(p, q - p)
    }
}
```

<!-- gen go docs/book/code/claims/subtract-ends.oro -->
```
note: gcd: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

With `1 <= q`, `p - q` is less than `p`; with `1 <= p`, `q - p` is less than `q`. Two numbers of
which one falls at every step while the other stays cannot go on for ever, since neither goes
below 1. Write the invariant as `0 <= p && 0 <= q`, which is also true, and the count is 0 of 1
again: subtracting 0 makes nothing fall.

---

## 18.6 A claim on a binding

`x ∈ S = e` binds `x` to `e` and claims `e` is in `S`. [§18.4](#the-second-method-facts) used one to get a
relational fact to a result. It has a second use that is worth more. A refusal's `known:` line shows
the facts round one goal, and only when something is refused. A claim on a binding is how you
*ask the compiler what it knows*, about anything, anywhere.

<!-- file docs/book/code/claims/lemma.oro -->
```oro
export fn total(n ∈ 0..100, m ∈ 0..100) (Int) {
    s ∈ 0..200 = n + m
    s
}
```

<!-- gen go docs/book/code/claims/lemma.oro -->
```go
func ClaimsTotal(v0 int, v1 int) int {
    return (v0 + v1)
}
```

The claim was checked and has left no trace: there is no test in the Go. Now claim something false:

<!-- file docs/book/code/claims/no-lemma.oro -->
```oro
export fn total(n ∈ 0..100, m ∈ 0..100) (Int) {
    s ∈ 0..150 = n + m
    s
}
```

<!-- gen go docs/book/code/claims/no-lemma.oro -->
```
oro: total, line 2: the claim s ∈ 0..150 is not proven: (n + m >= 0 && n + m <= 150) does not follow
  known: 0 <= n, n <= 100, 0 <= m, m <= 100
  false at: m = 51, n = 100
  run at n = 100, m = 51: false there
```

When a refusal deep in a function puzzles you, this is the tool. Somewhere above it, write
down a thing you believe as a claim on a binding. If it is accepted, your belief is right
and the trouble is further down. If it is refused, you have found where your picture and
the compiler's part ways: the line just above is the last thing you both believe.

Mathematicians do the same and call the intermediate statement a *lemma*: a small thing
proven on the way to a larger one. Proving the lemma once, and then using it, is often what
turns a proof that will not go through into one that does. (When the small thing is wanted in
several places, or is true of every length, it gets a name and a proof of its own: [chapter 20](induction.md).)

The set's ends may mention other values, as a header's may. This claims that `i` lies in a
window of the table, and nothing says so:

<!-- file docs/book/code/claims/no-between.oro -->
```oro
export fn pick(t ∈ Array(Int), lo ∈ Int, hi ∈ Int, i ∈ Int) (Int) where 0 <= lo && lo <= hi && hi <= len(t) {
    k ∈ lo..hi-1 = i
    t[k]
}
```

<!-- gen go docs/book/code/claims/no-between.oro -->
```
oro: pick, line 2: the claim k ∈ lo..hi - 1 is not proven
  known: 0 <= lo, lo <= hi, hi <= len(t), 0 <= hi
  false at: i = -1, lo = 0, hi = 0, len(t) = 0
```

Add `lo <= i && i < hi`
to the `where` and the claim is proven, and with it `t[k]`.

And a claim is checked whether or not anything uses the name:

<!-- file docs/book/code/claims/no-idle.oro -->
```oro
export fn f(n ∈ 0..100) (Int) {
    k ∈ 0..5 = n
    0
}
```

<!-- gen go docs/book/code/claims/no-idle.oro -->
```
oro: f, line 2: the claim k ∈ 0..5 is not proven: (n >= 0 && n <= 5) does not follow
  known: 0 <= n, n <= 100
  false at: n = 6
  run at n = 6: false there
```

`k` is never read, and the answer is 0 whatever `n` is. The program is refused anyway,
because it says something false. A claim is not a comment: every one in the source is true,
or there is no program.

---

## What to remember

- **Every claim is an obligation**: a formula that must hold at one place for every input
  the headers allow. Proven, or the program is refused.
- **Parameter sets and `where` are obligations at calls and facts in the body.** Result sets
  and `ensure` are the reverse. An export's parameter claims are assumed.
- **Intervals** track each value's least and greatest. They decide most arithmetic, and a
  function's result claim. They cannot see that two values are related.
- **Facts** are formulas known at a point. The compiler combines them by adding inequalities
  to cancel unknowns. A refusal's `known:` line prints the ones that touch its goal, `false at:` gives
  values they allow and the goal does not, and `run at` says whether the program really fails there. A claim
  on a binding asks about any other.
- **Facts come from** headers, conditions, equations (`y = x + 1`), the data's own laws
  (`len(t) >= 0`, an element's set), and loop invariants the compiler finds.
- **`loop … invariant I { … }`** states an invariant the compiler did not find, usually one
  spread over several variables. It must
  hold on entry and be kept by every `again`. Then it is a fact in the loop, and it never
  runs.
- **`x ∈ S = e` claims a binding.** Use it to get a relational fact to a result, and to ask
  the compiler what it knows.

## Not built yet, and the decisions

Not built: an invariant that speaks of a cell's value across a loop, and a word for a measure
that is none of the loop's own numbers ([chapter 13](loop.md)). What a claim can say beyond a range is the next two
chapters'.

The decisions behind the chapter, each with what was rejected: types are sets, and the claims
are a second language that never runs
([ADR 0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md), with
[settypes-research.md](../settypes-research.md)); a header is a statement of membership
([0062](../decisions/0062-a-header-is-a-membership-statement-and-the-logic-has-three-definitions.md));
a parameter's set is owed at each call and a result's decided at its definition
([0028](../decisions/0028-a-definitions-contract-is-checked-at-its-calls.md),
[0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md),
[0197](../decisions/0197-a-headers-set-is-a-claim-whatever-it-is-of.md)); every obligation is in
the program and decided by one procedure
([0037](../decisions/0037-a-programs-obligations-are-in-its-residual.md)); a claim on a binding
is checked whoever reads it ([0137](../decisions/0137-an-unread-binders-typing-claim-is-checked.md));
a condition narrows what is known, case by case
([0183](../decisions/0183-a-condition-is-refined-as-the-join-of-its-disjuncts.md)); where
intervals forget a relation, Presburger arithmetic decides
([0148](../decisions/0148-where-the-box-forgets-a-relation-presburger-arithmetic-decides.md));
a loop's end is asked of what the program claims
([0329](../decisions/0329-a-loops-end-is-a-claim.md)).
What may be claimed, who owes it and what each refusal says is
[spec/claims.md](../spec/claims.md).

Running a function on drawn arguments before proving anything of it is the idea of QuickCheck (Claessen
and Hughes, 2000); what it gave here is measured in the compiler's result `runfalse-2026-12-29`. A
refusal whose `false at:` stood under a claim that is true was finding 395 in the [index](README.md);
such a line now ends *for all that is known of* the function whose value it leaves free ([§19.10](proofs.md#sound-and-not-complete)).

---

Next: [chapter 19](proofs.md), Proofs. Saying more than a range: what a function promises
about its result, statements about every element of a table, and where the method stops.

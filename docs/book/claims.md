# 44. Claims

Since [chapter 5](integers.md) this book has leaned on one sentence: *the compiler proves it, or refuses the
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
docs/book/claims.md` re-runs every block.


## 44.1 Three ways of knowing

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

## 44.2 What gets proven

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

## 44.3 The first method: intervals

[Chapter 5](integers.md) introduced this, and it is worth doing once slowly. For every value in the program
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
method, facts ([§45.1](facts.md#the-second-method-facts)), which reads `a <= c` and `c <= b` together and finds `a <= b`.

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
does the answer. (That the loop stops is true and not proven yet: **0 of 1**. [§45.2](facts.md#where-facts-come-from) comes back
to it.)

## What to remember

- **Every claim is an obligation**: a formula that must hold at one place for every input
  the headers allow. Proven, or the program is refused.
- **Parameter sets and `where` are obligations at calls and facts in the body.** Result sets
  and `ensure` are the reverse. An export's parameter claims are assumed.
- **Intervals** track each value's least and greatest. They decide most arithmetic, and a
  function's result claim. They cannot see that two values are related.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#claims).

Next: [chapter 45](facts.md), Facts, and where they come from.

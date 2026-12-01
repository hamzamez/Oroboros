# 17. Claims

Since chapter 7 this book has leaned on one sentence: *the compiler proves it, or refuses the
program.* An addition fits the word. A divisor is not zero. A position is inside its table. A
rounding lands in its set. A string has no zero in it. Each time the text said "proven" and
moved on, and each refusal ended with a line beginning `known:` that was never explained.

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
solving inequalities that is two hundred years old, the theorem that says where every such
checker must stop, and a way to ask the compiler what it knows.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go
docs/book/17-claims.md` re-runs every block. Checked 2026-12-01.

---

## 17.1 Three ways of knowing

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

## 17.2 What gets proven

Here is every obligation this book has met, in one table. Each row is something that must
be true at a particular place, and each was a refusal you have seen.

| where | what must hold | chapter |
|---|---|---|
| `a + b`, `a * b`, `a - b` | the result fits the target's word | 6 |
| `a / b`, `a % b` | `b` is not zero | 6 |
| `a << k`, `a >> k` | `k` is not negative | 7 |
| a result declared `(S)` | the body's value is in `S` | 6 |
| `ensure ψ` | ψ holds of the result | 6 |
| a call `f(e)` where `f(x ∈ S)` | `e` is in `S` | 6 |
| a call of `f … where φ` | φ holds of the arguments | 6 |
| `round(S, e)` | the rounded value is in `S` | 8 |
| `round(F64, x + y)` | the sum is within the doubles' range | 8 |
| `string_of(n)` | `n` is a scalar value | 9 |
| a call needing `nulfree(s)` | `s` has no character 0 | 9 |
| `t[i]` | `0 <= i` and `i < len(t)` | 12 |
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
```go
use io

fn label(s ∈ String) (Int) { 7 }

export fn main() {
    io.print_int(label(3))
    ignore(label(4))
}
```

<!-- build go docs/book/code/claims/unread.oro -->
```
build: main: in argument 1 of label: 3 is Int, but String is required here
```

The message names the call you wrote, `label`, and its argument. `ignore(label(4))` owes the
same claim: discarding a value drops the value, not what the program said about it. Given a
string, the call holds:

<!-- file docs/book/code/claims/unread-ok.oro -->
```go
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
```go
fn grade(v ∈ -2^63..2^63-1) (Int) { v / 10 }

export fn top(n ∈ 0..9) (Int) { grade(2^63 + n) }
```

<!-- gen go docs/book/code/claims/no-word.oro -->
```
gen: claims-top: grade's parameter v, declared in -2^63..2^63-1, requires 9223372036854775808 + n <= 9223372036854775807 at a call, which does not follow
```

---

## 17.3 The first method: intervals

Chapter 7 introduced this, and it is worth doing once slowly. For every value in the program
the compiler keeps the smallest and largest it could be.

<!-- file docs/book/code/claims/mix.oro -->
```go
export fn mix(a ∈ 0..10, b ∈ 5..7, c ∈ Bool) (-8..33) {
    s = a + b
    d = if c { s * 2 } else { 3 - a }
    d - 1
}
```

<!-- gen go docs/book/code/claims/mix.oro -->
```
note: claims-mix: 4 of 4 integer operations bounded; 0 of 0 loop(s) proven terminating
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
is intervals at work. (`go run ./cmd/intervals -v FILE TARGET` prints that count for a file,
with every operation it could not bound.)

They have one blind spot, and it is a large one. **An interval describes each value alone.**
It cannot record that two values are related.

<!-- file docs/book/code/claims/through.oro -->
```go
export fn gap(a ∈ 0..100, b ∈ 0..100, c ∈ 0..100) (0..100) where a <= c && c <= b { b - a }
```

`b - a`, with `a <= c` and `c <= b`, is plainly between 0 and 100. But as intervals, `b` is
0..100 and `a` is 0..100, and 0..100 minus 0..100 is −100..100: the smallest `b` minus the
largest `a`. The facts that make the claim true are relations *between* names, and an interval
has nowhere to put them. It compiles all the same:

<!-- gen go docs/book/code/claims/through.oro -->
```
note: claims-gap: 1 of 1 integer operations bounded; 0 of 0 loop(s) proven terminating
```

because a claim that intervals do not establish is not refused yet: it goes to the second
method, facts (§17.4), which reads `a <= c` and `c <= b` together and finds `a <= b`.

Intervals themselves do keep two kinds of relation, the ones a program writes as a single
comparison of two names. A `where` is one, everywhere in the function:

<!-- file docs/book/code/claims/where-gap.oro -->
```go
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) where a <= b { b - a }
```

<!-- gen go docs/book/code/claims/where-gap.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    v31 := (v1 - v0)
    return v31
}
```

`a <= b` is the statement `b - a >= 0`, a bound on a *difference*, and the compiler keeps it
beside the intervals: `b - a` meets it and is 0..100. A table of such bounds, one per pair of
names, is what the literature calls a **zone** (Antoine Miné, 2001), and the compiler keeps
only the entries a program wrote. The two names may be one record's fields, which a header reads
as a body does:

<!-- file docs/book/code/claims/rec-gap.oro -->
```go
export fn gap(p ∈ record { lo ∈ 0..100, hi ∈ 0..100 }) (0..100) where p.lo <= p.hi { p.hi - p.lo }
```

<!-- gen go docs/book/code/claims/rec-gap.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    v31 := (v0 - v1)
    return v31
}
```

Go's function takes the fields in their alphabetical order, `hi` and then `lo`, so `v0 - v1` is
`p.hi - p.lo`. A branch's condition is the other kind, inside its branch:

<!-- file docs/book/code/claims/guard-gap.oro -->
```go
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) { if a <= b { b - a } else { a - b } }
```

<!-- gen go docs/book/code/claims/guard-gap.oro -->
```
note: claims-gap: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
```

Inside `if a <= b`, each name carries the comparison that let it in, and `b - a` meets it: with
`a <= b`, `b - a` is at least 0, and at most 100 − 0. In the other branch, `a > b`, so `a - b` is
at least 1. This is the one entry of a zone that a condition writes down, and it is enough for
Euclid's oldest form, which subtracts:

<!-- file docs/book/code/claims/subtract.oro -->
```go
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
note: claims-gcd: 2 of 2 integer operations bounded; 0 of 1 loop(s) proven terminating
```

Each difference is at least 1 under its arm's comparison, so `p` and `q` stay in 1..1000 and so
does the answer. (That the loop stops is true and not proven: the larger of `p` and `q` falls
every trip, a measure chapter 13's check does not look for.)

---

## 17.4 The second method: facts

For relations the compiler keeps a second thing: a list of **facts**, formulas known to be
true at a point. Here is the same function, with the claim moved onto a binding:

<!-- file docs/book/code/claims/gap.oro -->
```go
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) where a <= b {
    d ∈ 0..100 = b - a
    d
}
```

<!-- gen go docs/book/code/claims/gap.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    v31 := (v1 - v0)
    return v31
}
```

`d ∈ 0..100 = b - a` is a binding with a claim: *`d` is `b - a`, and I say it is in 0..100.*
A claim on a binding is decided by the second method, which can use `a <= b`. It is proven,
`d` is then known to be in 0..100, and the result claim follows. (§17.6 is about this
construct.)

Take the `where` away to see what the compiler was working with:

<!-- file docs/book/code/claims/no-gap-fact.oro -->
```go
export fn gap(a ∈ 0..100, b ∈ 0..100) (0..100) {
    d ∈ 0..100 = b - a
    d
}
```

<!-- gen go docs/book/code/claims/no-gap-fact.oro -->
```
gen: claims-gap: the claim d ∈ 0..100 is not proven: 0 <= b - a does not follow
  known: assumed -a <= 0, assumed a + -100 <= 0, assumed -b <= 0, assumed b + -100 <= 0
```

That is the `known:` line, and now it can be read. It lists the facts in force, each
rewritten into one standard shape, *something `<= 0`*:

| as printed | as you would write it | from |
|---|---|---|
| `-a <= 0` | `0 <= a` | `a ∈ 0..100` |
| `a + -100 <= 0` | `a <= 100` | `a ∈ 0..100` |
| `-b <= 0` | `0 <= b` | `b ∈ 0..100` |
| `b + -100 <= 0` | `b <= 100` | `b ∈ 0..100` |

"assumed" means *taken from a header*, as opposed to derived. The goal was `0 <= b - a`, and
from these four facts it does not follow: `a` could be 100 and `b` 0. With the `where`, a
fifth fact joins the list, `a + -b <= 0`, which is `a <= b`, which is the goal itself.

When you meet a refusal, read this line first. It tells you exactly what the compiler knew.
The fix is nearly always to add the one fact that is missing.

### Combining facts

The method earns its keep when no single fact is the goal and several together are.

<!-- file docs/book/code/claims/chain.oro -->
```go
export fn chain(i ∈ Int, n ∈ Int, t ∈ Array(Int)) (Int) where 0 <= i && i < n && n <= len(t) {
    t[i]
}
```

<!-- gen go docs/book/code/claims/chain.oro -->
```go
func ClaimsChain(v0 int, v1 int, v2 []*big.Int) *big.Int {
    _ = v1
    v17 := v2[v0]
    return v17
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
```go
export fn chain(i ∈ Int, n ∈ Int, t ∈ Array(Int)) (Int) where 0 <= i && i <= n && n <= len(t) {
    t[i]
}
```

<!-- gen go docs/book/code/claims/no-chain.oro -->
```
gen: claims-chain: t[i] is an indexing, and i < len(t) does not follow
  known: assumed -i <= 0, assumed i + -n <= 0, assumed -len(t) + n <= 0
```

With `i <= n` the sum of the two facts gives only `i <= len(t)`, which allows `i == len(t)`,
one past the end. The refusal is correct, and it is chapter 14's off-by-one again.

Facts may carry multipliers, as long as each term is a number times an unknown:

<!-- file docs/book/code/claims/combine.oro -->
```go
export fn combine(x ∈ 0..100, y ∈ 0..100, t ∈ Array(Int)) (Int) where 2 * x + 3 * y < len(t) {
    t[x + y]
}

export fn strict(a ∈ 0..100, b ∈ 0..100) (Int) where a < b { 1000 / (b - a) }
```

<!-- gen go docs/book/code/claims/combine.oro -->
```go
func ClaimsCombine(v0 int, v1 int, v2 []*big.Int) *big.Int {
    v34 := (v0 + v1)
    v35 := v2[v34]
    return v35
}

func ClaimsStrict(v0 int, v1 int) int {
    v32 := (v1 - v0)
    v33 := (1000 / v32)
    return v33
}
```

- `combine`: is `x + y < len(t)`? Known: `2x + 3y < len(t)`, and `x` and `y` are not
  negative. Then `x + y <= 2x + 3y`, since the right side only adds more of each. Proven.
- `strict`: is `b - a` nonzero? Known: `a < b`, so `b - a >= 1`. Proven.

And each fails the moment the facts stop reaching:

<!-- file docs/book/code/claims/no-combine.oro -->
```go
export fn combine(x ∈ 0..100, y ∈ 0..100, t ∈ Array(Int)) (Int) where x + y < len(t) {
    t[2 * x]
}
```

<!-- gen go docs/book/code/claims/no-combine.oro -->
```
gen: claims-combine: t[2 * x] is an indexing, and 2 * x < len(t) does not follow
  known: assumed -len(t) + x + y + +1 <= 0, assumed -x <= 0, assumed x + -100 <= 0, assumed -y <= 0, assumed y + -100 <= 0
```

<!-- file docs/book/code/claims/no-strict.oro -->
```go
export fn strict(a ∈ 0..100, b ∈ 0..100) (Int) where a <= b { 1000 / (b - a) }
```

<!-- gen go docs/book/code/claims/no-strict.oro -->
```
gen: claims-strict: `/` requires b - a != 0, which does not follow
  known: assumed a + -b <= 0, assumed -a <= 0, assumed a + -100 <= 0, assumed -b <= 0, assumed b + -100 <= 0
```

`x + y < len` says nothing about `2 * x` when `y` is 0 and `x` is large. And `a <= b` allows
`a == b`, a division by zero. Both programs are wrong, and the compiler found the input that
shows it without running anything.

---

## 17.5 Where facts come from

You have written facts in headers. Most of them the compiler collects for itself.

<!-- file docs/book/code/claims/sources.oro -->
```go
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
    v17 := (v0 > 50)
    if v17 {
        v20 := (v0 - 50)
        v21 := v1[v20]
        return v21
    }
    v23 := v1[v0]
    return v23
}

func ClaimsElement(v0 []byte) int {
    v5 := int(v0[0])
    v7 := (v5 * 2)
    return v7
}

func ClaimsEquation(v0 int) int {
    v11 := []byte{10, 20}
    v13 := (v0 + 1)
    v14 := (v13 - v0)
    v15 := int(v11[v14])
    return v15
}

func ClaimsThird(v0 []*big.Int) *big.Int {
    v5 := v0[2]
    return v5
}
```

Five sources, one function each.

**Headers.** `at` says its `i` is in `0..len(t)-1`. A set's end may mention an earlier
parameter: the range of `i` depends on `t`. Inside `at` that is a fact, and `t[i]` is
proven. At the call `at(t, 2)` it is an obligation, `2 <= len(t) - 1`, and `third`'s own
`where len(t) >= 3` proves it. Ask for position 2 of a table known only to have two values:

<!-- file docs/book/code/claims/no-third.oro -->
```go
fn at(t ∈ Array(Int), i ∈ 0..len(t)-1) (Int) { t[i] }

export fn third(t ∈ Array(Int)) (Int) where len(t) >= 2 { at(t, 2) }
```

<!-- gen go docs/book/code/claims/no-third.oro -->
```
gen: claims-third: at requires 2 <= len(t) - 1 at a call, which does not follow
  known: assumed -len(t) + +2 <= 0, assumed -len(t) <= 0 (fact len-nonneg)
```

**Conditions.** In `either`, the `if` splits the facts. In the first branch `n > 50`, so
`n - 50` is in 1..50. In the second `n <= 50`. With `len(t) >= 51` both lookups are inside.
Every `if`, every `case` arm and every loop guard adds a fact to its own branch and the
opposite fact to what follows.

**Equations.** `y = x + 1` is a fact too, an exact one. So `z = y - x` is known to be
exactly 1, whatever `x` is, and position 1 of a two-element table is inside. Intervals alone
would say `z` is somewhere in −99..101.

**The data's own laws.** The message above shows one: `-len(t) <= 0 (fact len-nonneg)`. A
length is never negative, and the compiler knows it without being told. `element` uses
another: a value read from an `Array(0..9)` is in 0..9, so twice it is in 0..18.

**Loops.** `counted` claims its result is in 0..1000, and the result is `i` on the way out.
What is known about a loop variable? It is different every time round. The compiler looks
for something true *every* time: an **invariant**. It guesses candidates of simple shapes
(`0 <= i`, `i <= n`), checks that each holds on entry and that each trip round preserves
it, and keeps the ones that survive. Here both do: `i` starts at 0, and it is increased only
when `i < n`, so it never passes `n`. With `n <= 1000`, the claim follows. This is what was
happening in chapter 13 every time a sum in a loop was "bounded by the number of trips", and
in chapter 14 when "the loop's own test is the proof".

### Stating an invariant yourself

The compiler's guesses have simple shapes: a variable against a constant, a variable against
another variable. Sometimes what is true every time round has a shape it does not guess. A
counter moves along a board of 201 squares. Each square holds a digit, and the digit says
how far to move: two squares if it is more than 4, one otherwise. Where is the counter after
some number of turns, at most 100?

<!-- file docs/book/code/claims/no-walk.oro -->
```go
export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0 {
        i >= turns -> s
        board[s] > 4 -> again(i + 1, s + 2)
        else -> again(i + 1, s + 1)
    }
}
```

<!-- gen go docs/book/code/claims/no-walk.oro -->
```
gen: claims-walk: board[s] is an indexing, and s < len(board) does not follow
  known: assumed -turns <= 0, assumed turns + -100 <= 0, 0 <= i, 0 <= s, assumed i + -turns <= 0, assumed i + -s <= 0, assumed i + -turns + +1 <= 0, assumed i + -turns + +1 <= 0
```

You can see why it is safe. The counter moves at most two squares a turn, so after `i` turns
it is at most at square `2 * i`, and with at most 100 turns that is square 200, the last
one. Now look at what the compiler found on its own, in the `known:` line: `0 <= i`,
`0 <= s`, and `i + -s <= 0`, which is `i <= s`, the counter has moved at least one square a
turn. All true, and none of them is the one that matters. "At most *twice* `i`" has a 2 in
it, and the compiler does not try every multiplier there is.

So say it. A loop may state its invariant, after its variables and before its brace:

<!-- file docs/book/code/claims/walk.oro -->
```go
use io

export fn walk(board ∈ Array(0..9), turns ∈ 0..100) (Int) where len(board) == 201 {
    loop i = 0, s = 0 invariant 0 <= s && s <= 2 * i {
        i >= turns -> s
        board[s] > 4 -> again(i + 1, s + 2)
        else -> again(i + 1, s + 1)
    }
}

export fn main() {
    board = array { k % 10 : k ∈ 0..200 }
    io.print_int(walk(board, 7))
    io.print_int(walk(board, 100))
}
```

<!-- run go docs/book/code/claims/walk.oro -->
```
9
142
```

`invariant 0 <= s && s <= 2 * i` is a claim like every other in this chapter: proven, or
the program is refused. The proof has two parts, and they are the two parts of every proof
by induction you have ever seen.

- **It holds on entry.** `i` and `s` start at 0, and `0 <= 0 && 0 <= 2 * 0`.
- **Every `again` keeps it.** Suppose it holds now, `s <= 2 * i`. One arm goes round with
  `i + 1` and `s + 2`: is `s + 2 <= 2 * (i + 1)`? That is `s + 2 <= 2 * i + 2`, which is what
  was supposed. The other goes round with `s + 1`, which is smaller still.

True at the start, and never broken by a step: so true every time. And then it is a *fact*
inside the loop. With `i < turns` (the first arm was not taken) and `turns <= 100`, `s` is
at most 198, and `board[s]` is inside.

<!-- gen go docs/book/code/claims/walk.oro -->
```go
note: claims-main: 8 of 8 integer operations bounded; 2 of 2 loop(s) proven terminating
note: claims-walk: 4 of 4 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func ClaimsWalk(v0 []byte, v1 int) int {
    var v19 int = 0
    var v20 int = 0
    for ; ; v19 = (v19 + 1) {
        v23 := (v19 >= v1)
        if v23 {
            break
        }
        v28 := int(v0[v20])
        v30 := (v28 > 4)
        if v30 {
            v34 := (v20 + 2)
            v20 = v34
            continue
        }
        v38 := (v20 + 1)
        v20 = v38
        continue
    }
    return v20
}
```

The invariant is nowhere in the Go. It is not a test that runs: it was a statement to the
compiler, checked once, and then it was gone. That is the difference from chapter 13's
stated bounds, `b <= 4 * 10^18` in `fib`, which are real tests in the loop and which stop it
early if they are ever false. A guard says "stop if this fails". An invariant
says "this does not fail", and has to be right.

Each half of the proof can go wrong, and each has its own refusal. Claim too much, that the
counter moves at most one square a turn:

<!-- file docs/book/code/claims/no-kept.oro -->
```go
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
gen: claims-walk: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= s && s <= i
```

It holds on entry, and the arm that adds 2 breaks it. Or claim something false from the
first moment:

<!-- file docs/book/code/claims/no-entry.oro -->
```go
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
gen: claims-walk: a loop's invariant does not hold on entry: 1 <= 0 && 0 <= 2 * 0
```

The message has put the starting values in for you: `s` is 0, and 1 is not at most 0.

Finding the invariant is the hard part of proving anything about a loop, and it is a skill.
The statement must be *weak enough to be true at the start*, *strong enough to give what
you want at the end*, and *of a shape each step preserves*. Robert Floyd in 1967 and Tony
Hoare in 1969 made this the foundation of reasoning about programs, and it is still how
every proof of a loop goes, by hand or by machine. Most loops in this book needed no stated
invariant because theirs was one of the simple shapes. When a loop of yours is refused, ask
what is true every time round, and whether the `known:` line has it.

The skill pays even when the program already works. Timsort is the sorting method of Python,
of Java and of Android, written by Tim Peters in 2002 and run uncountably often since. In 2015
five researchers set out to prove Java's version correct with a proof tool, expecting a formality.
They could not find an invariant that the code kept. The method holds a short stack of sorted
runs waiting to be merged and relies on their lengths growing in a certain way, and the code
that restored that property after a merge looked at the top three runs where four could be
out of order. So the stated invariant was false, and from the way it was false they built an
input, a table of sixty-seven million elements arranged just so, that made the standard sort of
a billion devices stop with an index out of range. Thirteen years of testing had not found it.
Asking *what is true every time round* found it in weeks, and the repair was one more comparison.

An invariant here is linear arithmetic over the loop's variables, like every fact in this
chapter. The factorial's real invariant, "`p` is the factorial of `i - 1`", is not that, so
chapter 13's guard stays a guard. An invariant may also speak of what a buffer the loop fills
*holds*, which needs a `∀` over its positions, so it waits for §17.7.

---

## 17.6 A claim on a binding

`x ∈ S = e` binds `x` to `e` and claims `e` is in `S`. §17.4 used one to get a
relational fact to a result. It has a second use that is worth more: it is how you *ask the
compiler what it knows*.

<!-- file docs/book/code/claims/lemma.oro -->
```go
export fn total(n ∈ 0..100, m ∈ 0..100) (Int) {
    s ∈ 0..200 = n + m
    s
}
```

<!-- gen go docs/book/code/claims/lemma.oro -->
```go
func ClaimsTotal(v0 int, v1 int) int {
    v23 := (v0 + v1)
    return v23
}
```

The claim was checked and has left no trace. It is not an `assert` that runs: there is no
test in the Go. Now claim something false:

<!-- file docs/book/code/claims/no-lemma.oro -->
```go
export fn total(n ∈ 0..100, m ∈ 0..100) (Int) {
    s ∈ 0..150 = n + m
    s
}
```

<!-- gen go docs/book/code/claims/no-lemma.oro -->
```
gen: claims-total: the claim s ∈ 0..150 is not proven: n + m <= 150 does not follow
  known: assumed -n <= 0, assumed n + -100 <= 0, assumed -m <= 0, assumed m + -100 <= 0
```

When a refusal deep in a function puzzles you, this is the tool. Somewhere above it, write
down a thing you believe as a claim on a binding. If it is accepted, your belief is right
and the trouble is further down. If it is refused, you have found where your picture and
the compiler's part ways, and the `known:` line shows the compiler's.

Mathematicians do the same and call the intermediate statement a *lemma*: a small thing
proven on the way to a larger one. Proving the lemma once, and then using it, is often what
turns a proof that will not go through into one that does.

The set's ends may mention other values, as a header's may. This claims that `i` lies in a
window of the table, and nothing says so:

<!-- file docs/book/code/claims/no-between.oro -->
```go
export fn pick(t ∈ Array(Int), lo ∈ Int, hi ∈ Int, i ∈ Int) (Int) where 0 <= lo && lo <= hi && hi <= len(t) {
    k ∈ lo..hi-1 = i
    t[k]
}
```

<!-- gen go docs/book/code/claims/no-between.oro -->
```
gen: claims-pick: the claim k ∈ lo..hi - 1 is not proven: lo <= i && i <= hi - 1 does not follow
  known: assumed -lo <= 0, assumed -hi + lo <= 0, assumed hi + -len(t) <= 0
```

The message turns the set into the two inequalities it stands for. Add `lo <= i && i < hi`
to the `where` and the claim is proven, and with it `t[k]`.

And a claim is checked whether or not anything uses the name:

<!-- file docs/book/code/claims/no-idle.oro -->
```go
export fn f(n ∈ 0..100) (Int) {
    k ∈ 0..5 = n
    0
}
```

<!-- gen go docs/book/code/claims/no-idle.oro -->
```
gen: claims-f: the claim k ∈ 0..5 is not proven: 0 <= n && n <= 5 does not follow
  known: assumed -n <= 0, assumed n + -100 <= 0
```

`k` is never read, and the answer is 0 whatever `n` is. The program is refused anyway,
because it says something false. A claim is not a comment: every one in the source is true,
or there is no program.

---

## 17.7 `ensure`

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
the two failed tests leave `lo <= x <= hi`. Each case is a question of the kind §17.4 answers.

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

### Claims with `∀` and `∃`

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
  quantifier, and is decided by the method of §17.4 with integers instead of fractions (the Omega
  test, 1991).

`y % 4`, a remainder, is read exactly here, as `y = 4 · q + m` with `0 <= m <= 3`, which §17.8's
table says the facts cannot do. A formula is the place to say it.

### `assert`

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

### Claims about a table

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

A loop's invariant (§17.5) may be such a statement too. A table's greatest element is kept in `m`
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

Binary search, whose claim is "found at r, or in no position at all", is proven the same way,
from the sortedness and an invariant with a `∀` on each side of the part still searched; it is
`examples/logic/bsearch.oro`.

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
exactly that is known, and nothing else. The C chapter's buffers are proven so (19.9): Windows
promises a 0 somewhere in the path it wrote, and that position is the one the claim is proven at.

### A table a function fills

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

### The set of what a function gives back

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

### Claims about a function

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

### Naming a set of functions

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

## 17.8 The edge of the method

The two methods are strong on one kind of statement: sums of unknowns, each multiplied by a
constant, compared with `<=`, `<`, `==`. That is called **linear** arithmetic. Outside it
the compiler knows less than you do, and it is worth collecting, in one place, every wall
this book has walked into.

| the true thing | why it is not found | seen in |
|---|---|---|
| `row * width + col >= 0` | the same | 12 |
| `a != b` gives `a - b != 0` | "not equal" is two cases, not one inequality | below |
| `n < 0xD800 \|\| n > 0xDFFF` | an "or" in a fact is two cases | 9 |
| `hi - lo` shrinks from both ends | termination looks for one variable moving | 12 |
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
works with single inequalities. Write `a < b` (§17.4's `strict`) and it is one.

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
Say *sorted* the way §17.7 does, every pair, and it is one step.

Some of these are gaps that will close: nothing deep stops a compiler learning that a
square is not negative. But the wall as a whole is not an accident, and the next section is
why.

---

## 17.9 Sound, and not complete

Two words describe any checker.

It is **sound** if everything it accepts is true. It is **complete** if everything true is
accepted.

This compiler aims to be sound and makes no attempt to be complete. That is a choice, and
it is forced. In 1929 Mojżesz Presburger proved that statements of linear arithmetic over
the whole numbers, the kind in §17.4, can *always* be decided: there is a procedure that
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
just saved you (§17.4's `no-strict`, every off-by-one in chapter 14). Sometimes the program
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
chapter 16's `expect`, supplied by the build line: the program still never computes a wrong
number, it has only traded a proof for a possible stop. `-checked` covers arithmetic and
nothing else. A position in a table or a divisor is proven, or guarded by a test you write, and a claim
in a header is proven: `-checked` does not make `no-digits` above compile.

The order of those three is the order to try them in.

---

## 17.10 A type is a set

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

## 17.11 What it costs

Go back through this chapter's emitted code and look for the claims. `chain`'s three-part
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

## 17.12 What other languages do

| | what can be stated | who checks | when | if it cannot be shown |
|---|---|---|---|---|
| Oroboros | sets, ranges, linear relations | the compiler's own procedures | compiling | refused; add a fact, a test or `-checked` |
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

- **Every claim is an obligation**: a formula that must hold at one place for every input
  the headers allow. Proven, or the program is refused.
- **Parameter sets and `where` are obligations at calls and facts in the body.** Result sets
  and `ensure` are the reverse. An export's parameter claims are assumed.
- **Intervals** track each value's least and greatest. They decide most arithmetic, and a
  function's result claim. They cannot see that two values are related.
- **Facts** are formulas known at a point, shown on the `known:` line in the form `… <= 0`.
  The compiler combines them by adding inequalities to cancel unknowns.
- **Facts come from** headers, conditions, equations (`y = x + 1`), the data's own laws
  (`len(t) >= 0`, an element's set), and loop invariants the compiler finds.
- **`loop … invariant I { … }`** states an invariant the compiler did not guess. It must
  hold on entry and be kept by every `again`. Then it is a fact in the loop, and it never
  runs.
- **`x ∈ S = e` claims a binding.** Use it to get a relational fact to a result, and to ask
  the compiler what it knows.
- **`ensure` and `assert` may say `∀`, `∃`, `⇒` and `⇔`**, over integers, the program's values
  and remainders by constants. Every quantifier ranges over a set you write, and is decided for
  all its values at once.
- **A `∀` over a table's positions** is proven by applying the known ones at the positions read:
  sortedness in a `where`, and an invariant over the part of a table a loop has walked. A chain
  of steps, each element against the next, needs induction, which this does not do.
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
- **A quantifier over several names at once**, and a claim about a cell's value across a loop.
- **A sort's promise.** `sort.by` is used in this book and its result is sorted, but the
  statement that it is, and is a rearrangement of its input, is not yet a claim the compiler has
  proven of it; the merge inside it is (§17.7).
- **Sets of text.** A claim such as "this string is a date" needs sets of strings described by
  patterns, which are in the research and not in the language.
- **A dead guard** is not refused (chapter 5).

The decisions behind the chapter, each with what was rejected: types are sets and the logic is
a second language that never runs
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
the logic's formulas, `assert`, and what is proven by which procedure
([0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md),
with [logic-research.md](../logic-research.md)); a table's set is a statement about each element
([0170](../decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md)); a function as
a parameter, its set an arrow, and a pure one something the logic can reason about
([0178](../decisions/0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md));
a named set of functions, an order read through its rank, and what a sort owes
([0180](../decisions/0180-a-preorder-is-read-through-its-rank-licensed-by-a-proof.md),
[0181](../decisions/0181-a-sort-owes-its-comparators-law-over-its-elements.md),
[0177](../decisions/0177-the-sorts-ensure-is-a-theorem-in-the-theory-of-a-preorder.md)); a square
is one number twice ([0110](../decisions/0110-a-square-is-the-products-quadratic-form-by-polarization.md)).

---

Next: [chapter 18](18-targets.md), Targets. Where `io.print_line` comes from, and how to describe a host's
function so that the compiler can check what you say about it.

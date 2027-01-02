# 45. Facts, and where they come from

Intervals know a value's least and greatest, and nothing of how two values stand to each other
([chapter 44](claims.md)). This chapter is the compiler's second method, which does: facts, how they
are combined, where they come from, and how a program states one the compiler did not find.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go docs/book/facts.md` re-runs every block.

## 45.1 The second method: facts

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
`d` is then known to be in 0..100, and the result claim follows. ([§45.3](#a-claim-on-a-binding) is about this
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

You have met this second line since [chapter 28](staging.md). Here is what it is. The first line gives the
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
never had it. [§45.3](#a-claim-on-a-binding) shows how to ask about one fact directly.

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

The divisor is 0 only where `n & 6` is 1. But `n & 6` keeps the bits worth 2 and 4 and no other ([chapter 38](bits.md)),
so it is always even, and never 1. The compiler does not know that. To its second method `n & 6` is a number
somewhere in a range, and for all it can tell it might be 1. It offered n = 1, ran `share(1)`, and got a divisor
of −1. So it says so: *it holds there*. The refusal stands, since one good run proves nothing about the
others, but now you know its kind. The program is not wrong at the value the compiler suspected, and what is
wanted is a fact or a test, not a repair.

There is a third answer, *not decided there either*. The compiler says *false there* only when it has shown the
claim false at those values, and a run can stop short of that, for one where it meets a host's function, whose
answer the compiler cannot compute. Then the line tells you only that the run did not settle it. ([§50.2](edge.md#sound-and-not-complete) shows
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

## 45.2 Where facts come from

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
happening in [chapter 9](loop.md) every time a sum in a loop was "bounded by the number of trips", and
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
compiler, checked once, and then it was gone. That is the difference from [chapter 9](loop.md)'s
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

**An invariant is a statement about the function, not about today's calls of it.** This sum of the
numbers below `n` is called once, with 3, and there it is true that `s` never passes 20:

<!-- file docs/book/code/claims/no-every-call.oro -->
```oro
use io

fn below(n ∈ 0..10) (Int) {
    loop i = 0, s = 0 invariant s <= 20 {
        i >= n -> s
        else -> again(i + 1, s + i)
    }
}

export fn main() {
    io.print_int(below(3))
}
```

<!-- gen go docs/book/code/claims/no-every-call.oro -->
```
oro: below, line 4: a loop's invariant does not hold at every iteration: it is not kept by every `again`, s <= 20
  false at: n = 7, s = 21, after the round where i = 6
```

The header allows 7, and there, after the round in which `i` is 6, `s` is 21. Somebody reading `below` would believe the line, and
the next call might lean on it. So the compiler tries it at values the header allows, and refuses it
where it is written.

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
positions, so it waits for [chapter 46](proofs.md) ([§48.1](table-claims.md#claims-about-a-table)). And it may say what the loop has computed so far,
"`p` is the factorial of `i - 1`", which needs a word for *factorial* that no formula here has:
[chapter 52](induction.md) gives it.

An invariant may also be why a loop ends; [chapter 47](stops.md) shows it.

## 45.3 A claim on a binding

`x ∈ S = e` binds `x` to `e` and claims `e` is in `S`. [§45.1](#the-second-method-facts) used one to get a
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
several places, or is true of every length, it gets a name and a proof of its own: [chapter 52](induction.md).)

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

## What to remember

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

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#claims).

Next: [chapter 46](proofs.md), `ensure`, `∀` and `assert`: saying more than a range.

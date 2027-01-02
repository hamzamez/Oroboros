# 10. A loop you can trust

[Chapter 9](loop.md) ended its three sentences with a promise: the compiler tries to prove two things
about every loop, that its arithmetic fits and that it stops. This chapter is about those two,
and about one rule of form that comes before them: where an `again` may stand.

Along the way: why a loop is a function that calls itself *last*, what Turing proved about
questions like "does this stop?", a music player that froze for a day, and a loop a child can
understand that no mathematician can prove ends.

The examples are in [code/loop/](code/loop/). `go run docs/book/check.go docs/book/loop-trust.md`
re-runs every block.

## 10.1 Where `again` may stand

`again` is not a function, though it is written like a call. It is a **jump**: go back to the
top with these values. A jump has to be the last thing an arm does, because nothing can
happen after it. So it is allowed in one place, the end of an arm, and each of the following
is refused.

Inside an expression:

<!-- file docs/book/code/loop/no-inside.oro.txt -->
```oro
export fn count(n ∈ 0..9) (Int) {
    loop i = 0 {
        i < n -> 1 + again(i + 1)
        else -> 0
    }
}
```

<!-- gen go docs/book/code/loop/no-inside.oro.txt -->
```
oro: docs/book/code/loop/no-inside.oro.txt: line 2: `again` is a jump, and stands only in a tail: a clause's body, a block's end, or an arm of a choice in one; not inside an expression
```

`1 + again(…)` asks to go round again *and then* add 1 to what comes back. Nothing comes
back from a jump. (What you meant is an accumulator: carry the count in a second variable.)

An `if` at the end of an arm may have an `again` at the end of either side, and so may a `case`: whichever
side runs, it is the last thing the arm does. What may not happen is that something waits for its value:

<!-- file docs/book/code/loop/no-under-if.oro.txt -->
```oro
export fn count(n ∈ 0..9) (Int) {
    loop i = 0 {
        else -> 1 + if i < n { again(i + 1) } else { i }
    }
}
```

<!-- gen go docs/book/code/loop/no-under-if.oro.txt -->
```
oro: docs/book/code/loop/no-under-if.oro.txt: line 3: a choice (`case`, `if`) with an arm that jumps is a tail, and stands only where a tail may, a clause's body or the body of a binding in one (ADR 0076, 0202)
```

Without the `1 +` it compiles. A loop's own arms are still the better place for a decision that needs nothing computed first: they
are a list of what the loop can do, every way round and every way out, in one flat column. An `if` inside an arm is for a decision
that reads what the arm has just bound, as a binary search reads its middle element.

Here is such a decision. The square root of a whole number, rounded down, can be found the way
a word is found in a dictionary: keep two numbers the answer lies between, look at the middle,
and throw away the half it is not in.

<!-- file docs/book/code/loop/isqrt.oro -->
```oro
use io

// the largest r with r * r <= n
fn isqrt(n ∈ 0..10^12) (Int) {
    loop lo = 0, hi = 1000001 {
        hi - lo <= 1 -> lo
        else -> {
            mid = lo + (hi - lo) / 2
            if mid * mid <= n { again(mid, hi) } else { again(lo, mid) }
        }
    }
}

export fn main() {
    io.print_int(isqrt(0))
    io.print_int(isqrt(15))
    io.print_int(isqrt(16))
    io.print_int(isqrt(2000000))
    io.print_int(isqrt(10^12))
}
```

<!-- run go docs/book/code/loop/isqrt.oro -->
```
0
3
4
1414
1000000
```

The loop keeps `lo` and `hi` with `lo * lo <= n` and `hi * hi > n`. Each turn it binds the
middle, `mid`, once, and then *chooses how to go round*: the `if` is the last thing the arm does,
and each side is an `again`. Without a choice in that place the middle would have to be written
out in two guards and again in each `again`, four times. Twenty turns find the root of a
million million, since each halves what is left.

With the wrong number of values:

<!-- file docs/book/code/loop/no-arity.oro.txt -->
```oro
export fn count(n ∈ 0..9) (Int) {
    loop i = 0, s = 0 {
        i < n -> again(i + 1)
        else -> s
    }
}
```

<!-- gen go docs/book/code/loop/no-arity.oro.txt -->
```
oro: docs/book/code/loop/no-arity.oro.txt: line 2: again takes 2 argument(s), one per loop variable, given 1
```

With a value of another kind. A variable is one thing all the way round, a number or a text and
not sometimes each:

<!-- file docs/book/code/loop/no-sort.oro -->
```oro
export fn count(n ∈ 0..9) (Int) {
    loop i = 0 {
        i >= n -> i
        else -> again("x")
    }
}
```

<!-- gen go docs/book/code/loop/no-sort.oro -->
```
oro: count, line 2: a loop's variable is an integer literal, Int, and a back edge brings a string literal, String: a value is of one sort
```

("Back edge" is the compiler's word for the jump an `again` makes, back to the top.)

And a loop with no `else` has a case it does not answer:

<!-- file docs/book/code/loop/no-else.oro.txt -->
```oro
export fn count(n ∈ 0..9) (Int) {
    loop i = 0 {
        i < n -> again(i + 1)
    }
}
```

<!-- gen go docs/book/code/loop/no-else.oro.txt -->
```
oro: docs/book/code/loop/no-else.oro.txt: line 2: the last arm of loop must be `else`, and only the last, so that every path out of the loop is one of its arms (ADR 0015)
```

### A body that is not arms

Every loop so far had the same shape inside: guards, each with an arrow, and `else` last. That
is the common shape and not the only one. **A loop's body may be any one expression that says
`again` where it ends**, and then that expression is the whole body. What it may not be is an
expression that never says `again` at all, since that is no loop:

<!-- file docs/book/code/loop/no-again.oro -->
```oro
use io

export fn main() {
    loop i = 0 {
        io.print_int(i)
    }
}
```

<!-- gen go docs/book/code/loop/no-again.oro -->
```
oro: docs/book/code/loop/no-again.oro: line 6: "}" where "->" was expected
```

The reader saw a body that was not `again` in a tail, took it for the start of a guard, and
asked for the arrow.

The `if` that ended `isqrt`'s arm was such an expression. Later chapters have a loop with no
variable at all, and one whose whole body is a `case`.

### A loop is a function that calls itself last

Here is the program a newcomer from most languages writes first:

<!-- file docs/book/code/loop/no-recursion.oro -->
```oro
fn count(n) { if n == 0 { 0 } else { 1 + count(n - 1) } }

export fn run(n ∈ 0..9) (Int) { count(n) }
```

<!-- gen go docs/book/code/loop/no-recursion.oro -->
```
oro: docs/book/code/loop/no-recursion.oro: count is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015).
  If the self-reference was not deliberate, this definition is shadowing the count you meant.
```

A function that calls itself has to *remember* what to do when the call returns: here, "add
1". Each call that is waiting takes memory, on what is called the stack, and the stack is a
different size on every host: a recursion a million deep runs on one and crashes on another.
That alone is reason to leave it out of a language that promises one meaning everywhere.

But one kind of self-call needs no memory: a call that is the *last* thing the function
does, with nothing left to do afterwards. There is nothing to remember, so the call can be a
plain jump back to the top with new arguments. Guy Steele showed in 1977 that this is all a
loop ever was, in a paper titled *Lambda: The Ultimate GOTO*.

That is what `loop` and `again` are. `loop i = 1, s = 0 { … }` is a function of `i` and `s`,
called at once with 1 and 0. `again(a, b)` is that function calling itself, allowed only in
the last position, where the call costs nothing. The rule of this section, "`again` only at
the end of an arm", is the rule "only the free kind of recursion".

And it explains the first puzzle. Nothing changes its value, yet the loop makes progress,
for the same reason a recursive function does: each call has its own `i`.

## 10.2 The word, in a loop

[Chapter 5](integers.md)'s rule has not gone anywhere: an operation computes the integer it means, in the
machine's word where that is proven to hold it, and a value claimed in a set it is not proven to
be in is refused. A loop makes the proof harder, because an operation in a loop is not done once.
Take the first example, loosen its header, and claim the word for its result:

<!-- file docs/book/code/loop/no-bound.oro -->
```oro
export fn sum_to(n ∈ Int) (-2^63..2^63-1) {
    loop i = 1, s = 0 {
        i <= n -> again(i + 1, s + i)
        else -> s
    }
}
```

<!-- gen go docs/book/code/loop/no-bound.oro -->
```
oro: sum-to, line 2: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807; its result is [0, +inf]
```

With `n` any integer the loop may go round any number of times, so `i` and `s` may grow
without limit, and the claim is false. (Claim `Int` instead and it compiles, `i` and `s` held as
Go's `*big.Int`: exact, and slower. The loop reuses the objects of the trip before, so it does not
allocate a new one every time round.) With `n ∈ 0..1000` it compiled in the word,
and here is the reasoning the compiler did:

- `i` starts at 1 and goes up by 1 while `i <= n`. So inside the arm `i` is at most 1000, and
  `i + 1` at most 1001.
- The loop therefore goes round at most 1000 times.
- `s` starts at 0 and gains at most 1000 each time. After at most 1000 trips it is at most a
  million.

A bound on the *number of trips* turned into a bound on the *accumulator*. That works for
sums, because adding the same bounded amount a bounded number of times is a multiplication.

It works for products too, by an argument of its own. Claim more than is true, and see it:

<!-- file docs/book/code/loop/no-fact.oro -->
```oro
export fn fact(n ∈ 0..21) (-2^63..2^63-1) {
    loop i = 1, p = 1 {
        i <= n -> again(i + 1, p * i)
        else -> p
    }
}
```

<!-- gen go docs/book/code/loop/no-fact.oro -->
```
oro: fact, line 2: the body does not establish -9223372036854775808 <= result && result <= 9223372036854775807; its result is [1, 51090942171709440000]
```

21 factorial is 51090942171709440000, past Go's word, and the refusal names it. The compiler
counts the trips: `i` starts at 1, rises by one each time round and must stay at most `n`, so the
loop goes round at most 21 times. Each time round `p` is multiplied by `i`, which on the k-th trip
is at most k. So `p` is at most 1 · 2 · … · 21, and that product is computed exactly. With `n` at
most 20 the same product is 20!, 2432902008176640000, which fits with a little to spare:

<!-- file docs/book/code/loop/fact.oro -->
```oro
export fn fact(n ∈ 0..20) (-2^63..2^63-1) {
    loop i = 1, p = 1 {
        i <= n -> again(i + 1, p * i)
        else -> p
    }
}
```

<!-- gen go docs/book/code/loop/fact.oro -->
```go
note: fact: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func LoopFact(v0 int) int {
    var v4 int = 1
    var v5 int = 1
    for ; ; v4 = (v4 + 1) {
        if (v4 <= v0) {
            v5 = (v5 * v4)
            continue
        }
        break
    }
    return v5
}
```

The function is the loop as written, and `p * i` is a machine multiplication, proven not to
overflow. Where a step's size is not counted like this, a bound you are sure of can be written
into the loop as a guard, as `fib`'s `b <= 4 * 10^18` was. Be
honest with yourself about such a guard. If it *could* be false, the loop stops early and returns
a wrong answer without a word. Writing it is a claim that it cannot, and the claim is yours.

**Or leave the word.** [Chapter 5](integers.md)'s other answer: claim `Int`, or a result that does not fit,
and the value is held with as many digits as it needs.

<!-- file docs/book/code/loop/fact-run.oro -->
```oro
use io

fn fact(n ∈ 0..20) (Int) {
    loop i = 1, p = 1 {
        i <= n -> again(i + 1, p * i)
        else -> p
    }
}

fn big_fact(n ∈ 0..30) (Nat) {
    loop i = 1, p = 1 {
        i <= n -> again(i + 1, p * i)
        else -> p
    }
}

export fn main() {
    io.print_int(fact(5))
    io.print_int(fact(20))
    io.print_line(decimal(big_fact(25)))
}
```

<!-- run go docs/book/code/loop/fact-run.oro -->
```
120
2432902008176640000
15511210043330985984000000
```

`big_fact` has no guard and needs none: `Nat` has no upper end, so there is nothing to
overflow. 25 factorial has 26 digits. It costs what big numbers cost, and it is exact.

## 10.3 Does it stop?

Every `oro gen` in this chapter has printed a line you may have skimmed:

```
note: loop-sum-to: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
```

"1 of 1 loop(s) proven terminating." The compiler tries to prove that each loop ends, for
every input the header allows. Here are four it proves, each for a different reason:

<!-- file docs/book/code/loop/stops.oro -->
```oro
export fn up(n ∈ 0..1000) (Int) {
    loop i = 0 {
        i < n -> again(i + 1)
        else -> i
    }
}

export fn down(n ∈ 0..1000) (Int) {
    loop i = n, s = 0 {
        i > 0 -> again(i - 1, s + i)
        else -> s
    }
}

export fn halvings(n ∈ 1..10^9) (Int) {
    loop x = n, k = 0 {
        x > 1 -> again(x / 2, k + 1)
        else -> k
    }
}

export fn meet(n ∈ 0..100) (Int) {
    loop i = 0, j = n {
        i < j -> again(i + 1, j - 1)
        else -> i
    }
}
```

<!-- gen go docs/book/code/loop/stops.oro -->
```
note: up: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
note: down: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
note: halvings: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
note: meet: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
```

The argument is the same each time, and it is the only argument there is for a loop ending:

> **Find a whole number that gets strictly smaller every time round, and that cannot go below
> some floor.** A whole number cannot go down forever.

- `up`: the distance `n - i` shrinks by 1 each trip and the guard `i < n` keeps it above 0.
- `down`: `i` itself shrinks and the guard keeps it above 0.
- `halvings`: `x / 2` is less than `x` when `x > 1`.
- `meet`: the gap `j - i` shrinks by 2.
- And Euclid's loop from [§9.3](loop.md#euclid): `x % y` is always less than `y`, so `y` shrinks, and it cannot
  go below 0. That is Euclid's own proof that his method ends.

Such a number is called a **measure** (or a variant, or a ranking function). When you write a
loop, ask what its measure is. If you cannot name one, you do not yet know that it stops.

Now a loop with none:

<!-- file docs/book/code/loop/stuck.oro -->
```oro
export fn stuck(n ∈ 0..9) (Int) {
    loop i = 0 {
        i < n -> again(i)
        else -> i
    }
}
```

<!-- gen go docs/book/code/loop/stuck.oro -->
```go
note: stuck: 0 of 0 integer operations bounded; 0 of 1 loop(s) proven terminating
…
func LoopStuck(v0 int) int {
    for {
        if (0 < v0) {
            continue
        }
        break
    }
    return 0
}
```

`again(i)`, not `again(i + 1)`: a one-character slip, and for any `n` above 0 this goes round
forever. The note says **0 of 1**, and the program compiled anyway.

That is deliberate, and it is the one place in this book where the compiler reports a doubt
without refusing. The reason is a theorem. In 1936 Alan Turing proved that no program can
decide, for every program, whether it stops: the **halting problem**. Any checker must
sometimes answer "I cannot tell" about a loop that is in fact fine. If "I cannot tell" meant
"refused", there would be correct programs you could never compile. So an unproven overflow
is refused, because you can always fix it by saying more, and an unproven termination is
counted and shown. Read the count. **A loop the compiler could not prove is a loop to look at
again.**

A loop to look at again once shipped in a music player. On the last day of 2008 every
Zune 30, Microsoft's music player, froze at its start-up screen and stayed frozen until its
battery ran flat. Its clock kept time as a count of days since 1 January 1980, and at start-up
turned the count into a year with a loop. Here it is, arm for arm:

<!-- file docs/book/code/loop/zune.oro -->
```oro
use io

fn leap(y ∈ 1980..2300) (Bool) { y % 4 == 0 && (y % 100 != 0 || y % 400 == 0) }

// The year that holds day number `days`, counting 1 January 1980 as day 1, as the player's
// clock did.
export fn year_of(days ∈ 1..100000) (1980..2300) {
    loop d = days, y = 1980 {
        y >= 2300 -> y
        d > 366 && leap(y) -> again(d - 366, y + 1)
        d > 365 && !leap(y) -> again(d - 365, y + 1)
        d > 365 -> again(d, y)
        else -> y
    }
}
```

<!-- gen go docs/book/code/loop/zune.oro -->
```
note: year-of: 4 of 4 integer operations bounded; 0 of 1 loop(s) proven terminating
…
```

While more than a year of days is left, take a year off: 366 days if it is a leap year, 365 if
not. The fourth arm is the one the original hid inside an `if` with no `else`. It is reached when
the year is a leap year and exactly 366 days are left, which is the 31st of December of a leap
year, and it goes round again with nothing changed. In C that case was simply a path on which
nothing happened; written as an arm it has to say what the next values are, and they are the
ones it started with. **0 of 1 proven**: no measure shrinks on that arm, because nothing does.

The players came back to life at midnight, when the count of days became 367 for that year.
The repair is to notice that day 366 of a leap year is in that year, which the last arm already
says, so the stuck arm goes:

<!-- file docs/book/code/loop/zune-fixed.oro -->
```oro
use io

fn leap(y ∈ 1980..2300) (Bool) { y % 4 == 0 && (y % 100 != 0 || y % 400 == 0) }

export fn year_of(days ∈ 1..100000) (1980..2300) {
    loop d = days, y = 1980 {
        y >= 2300 -> y
        d > 366 && leap(y) -> again(d - 366, y + 1)
        d > 365 && !leap(y) -> again(d - 365, y + 1)
        else -> y
    }
}

export fn main() {
    io.print_int(year_of(1))
    io.print_int(year_of(366))
    io.print_int(year_of(367))
    io.print_int(year_of(10593))
    io.print_int(year_of(10594))
}
```

<!-- run go docs/book/code/loop/zune-fixed.oro -->
```
1980
1980
1981
2008
2009
```

<!-- gen go docs/book/code/loop/zune-fixed.oro -->
```
note: year-of: 4 of 4 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

Day 10593 is the day the players froze, and it is in 2008. **1 of 1 proven** now: on every arm
that goes round, `d` shrinks, and it cannot pass below 1. (The first arm, `y >= 2300 -> y`, is there for the other
proof, that `y + 1` stays in the range the header claims; [§10.2](#the-word-in-a-loop).)

Here is a loop no one can prove, in any language:

<!-- file docs/book/code/loop/collatz-run.oro -->
```oro
use io

fn collatz(n ∈ 1..10^6) (Int) {
    loop x = n, steps = 0 {
        x == 1 -> steps
        x > 10^15 || steps >= 10000 -> -1
        x % 2 == 0 -> again(x / 2, steps + 1)
        else -> again(3 * x + 1, steps + 1)
    }
}

export fn main() {
    io.print_int(collatz(1))
    io.print_int(collatz(6))
    io.print_int(collatz(27))
    io.print_int(collatz(837799))
}
```

<!-- run go docs/book/code/loop/collatz-run.oro -->
```
0
8
111
524
```

Take a number. If it is even, halve it. If it is odd, triple it and add one. Repeat until
you reach 1. Starting from 6: 3, 10, 5, 16, 8, 4, 2, 1, eight steps. Starting from 27 it
climbs as high as 9232 before falling, 111 steps in all.

Does this reach 1 from every starting number? Lothar Collatz asked in 1937. It has been
checked by machine for every start up to about 3 × 10²⁰. Nobody has a proof, and Paul Erdős
said mathematics is not yet ready for such problems. There is no measure anyone can name: `x`
goes up as well as down.

So how did this version get "proven terminating"? Look at its second arm. It gives up, with
−1, if `x` passes 10¹⁵ or after 10000 steps. That arm is the measure: `10000 - steps` shrinks
every trip. It also bounds `x`, which the arithmetic needed. This is the practical answer to
the halting problem. You cannot always prove your loop stops for the reason you believe. You
can always *make* it stop, by counting, and then the proof is trivial and the doubt has
become a visible −1.

## What to remember

- **A body may be one expression that says `again` in its tails**, with no arms: an `if`, or a
  `case` by patterns. `loop { … }` has no variable, and its `again()` takes nothing.
- **`again` is a jump and stands only at the end of an arm**, or of a side of an `if` or a `case` that
  ends one: not inside an expression.
- **Arithmetic in a loop must still be proven to fit.** A bound on the number of trips bounds
  a sum, and a product whose factors are counted. Otherwise state a bound as a guard, or claim a
  result above the word.
- **Every loop is checked for stopping**: a whole number that shrinks each trip and has a
  floor. The count "n of m loop(s) proven terminating" is printed. An unproven loop still
  compiles: look at it again.
- **When no measure exists, make one**: count the steps and give up at a limit.

## Exercises

1. Write `sum_of_squares`, 1² + 2² + … + n² for an n up to 1000, and claim a set for its result
   that the compiler accepts. How large can one square be, and how many are added?
2. This loop counts how many threes can be taken from a number. Compile it and read the notes:
   what do they say, and which character is wrong?

   ```oro
   export fn threes(n ∈ 0..999) (Int) {
       loop i = n, c = 0 {
           i > 0 -> again(i + 3, c + 1)
           else -> c
       }
   }
   ```

### Answers

<!-- file docs/book/code/loop/ex-squares.oro -->
```oro
use io

fn sum_of_squares(n ∈ 0..1000) (0..10^10) {
    loop i = 1, s = 0 {
        i <= n -> again(i + 1, s + i * i)
        else -> s
    }
}

export fn main() {
    io.print_int(sum_of_squares(3))
    io.print_int(sum_of_squares(1000))
}
```

<!-- run go docs/book/code/loop/ex-squares.oro -->
```
14
333833500
```

One square is at most a million and at most a thousand of them are added, so the sum is at most
10⁹. A claim of 10¹⁰ is true and accepted; so is one of 10⁹.

<!-- file docs/book/code/loop/ex-no-threes.oro -->
```oro
export fn threes(n ∈ 0..999) (Int) {
    loop i = n, c = 0 {
        i > 0 -> again(i + 3, c + 1)
        else -> c
    }
}
```

<!-- gen go docs/book/code/loop/ex-no-threes.oro -->
```
note: threes: 2 operation(s) past every word and the double word, held exactly: line 3: i + 3; c + 1
note: threes: 3 operation(s) in arbitrary precision
note: threes: 0 of 0 integer operations bounded; 0 of 1 loop(s) proven terminating
…
```

Two notes are warnings. `i + 3` and `c + 1` have no bound, so they are held as integers of any
size, and the loop is not proven to end: nothing shrinks. The `+` should be a `-`:

<!-- file docs/book/code/loop/ex-threes.oro -->
```oro
export fn threes(n ∈ 0..999) (Int) {
    loop i = n, c = 0 {
        i > 0 -> again(i - 3, c + 1)
        else -> c
    }
}
```

<!-- gen go docs/book/code/loop/ex-threes.oro -->
```
note: threes: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#loop).

Next: [chapter 11](data.md), Tuples and variants. Two values at once, and one value out of several
kinds.

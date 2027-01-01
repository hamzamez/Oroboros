# 13. `loop`

Twelve chapters, and not one program has done anything more than a fixed number of times.
[Chapter 8](bits.md) hashed the three letters of `abc` by writing the step out three times. [Chapter 10](text.md)
turned a two-digit number into text and stopped at two digits. Each time the text said "that
needs [chapter 13](loop.md)".

The usual ways to repeat are closed here. A function may not call itself: [chapter 3](def.md) refused
that, because a definition is an abbreviation and an abbreviation of itself has no end. And
there is no variable to count with, because a name is bound once and never changes. So the
question of this chapter is: **how does a program do something an unknown number of times,
when nothing can call itself and nothing can change?**

The answer is three sentences.

> **`loop` names some variables and gives each a starting value.** Its arms are tried in
> order, as in `case`.
>
> **An arm either gives the loop's answer, or says `again(…)` with the variables' next
> values.** Nothing is changed: each time round, the names are bound afresh.
>
> **The compiler tries to prove two things about every loop: that its arithmetic fits, and
> that it stops.** The first is required. The second is reported.

Along the way: the oldest algorithm still in use, why a loop is a function that calls itself
*last*, what Turing proved about questions like "does this stop?", and a loop a child can
understand that no mathematician can prove ends.

The examples are in [code/loop/](code/loop/). `go run docs/book/check.go docs/book/loop.md`
re-runs every block. Checked 2026-12-23.

---

## 13.1 Adding up

The sum of the numbers from 1 to n.

<!-- file docs/book/code/loop/sum.oro -->
```oro
export fn sum_to(n ∈ 0..1000) (Int) {
    loop i = 1, s = 0 {
        i <= n -> again(i + 1, s + i)
        else -> s
    }
}
```

There is a story about this sum that every mathematician is told. In the 1780s a schoolmaster in
Brunswick, wanting an hour's quiet, set his class to add the numbers from 1 to 100. A boy of
about nine wrote one number on his slate and put it on the desk: 5050. Carl Friedrich Gauss had
seen that 1 and 100, 2 and 99, 3 and 98 each make 101, and there are fifty such pairs. He had a
formula. A machine does not need one, and the rest of the class's method is the first loop
anyone writes.

Read it aloud. *Start with `i` as 1 and `s` as 0. If `i` is at most `n`, go round again with
`i + 1` for `i` and `s + i` for `s`. Otherwise the answer is `s`.*

Follow it for `n` = 4. Each row is one time round: the values the two names have, which arm
is chosen, and what it says.

| `i` | `s` | `i <= 4`? | the arm says |
|---|---|---|---|
| 1 | 0 | yes | `again(2, 1)` |
| 2 | 1 | yes | `again(3, 3)` |
| 3 | 3 | yes | `again(4, 6)` |
| 4 | 6 | yes | `again(5, 10)` |
| 5 | 10 | no | the answer is 10 |

<!-- file docs/book/code/loop/sum-run.oro -->
```oro
use io

fn sum_to(n ∈ 0..1000) (Int) {
    loop i = 1, s = 0 {
        i <= n -> again(i + 1, s + i)
        else -> s
    }
}

export fn main() {
    io.print_int(sum_to(4))
    io.print_int(sum_to(100))
    io.print_int(sum_to(0))
}
```

<!-- run go docs/book/code/loop/sum-run.oro -->
```
10
5050
0
```

`sum_to(0)` never goes round at all: 1 is not at most 0, so the first test fails and the
answer is the starting `s`.

The parts:

- **`loop i = 1, s = 0`** introduces the **loop variables** and their first values.
- **The arms** are [chapter 5](choice.md)'s guarded choice: a condition, `->`, a body, tried from the top,
  and the last arm is `else`.
- **`again(i + 1, s + i)`** means *start the loop over*, with these as the new values, in the
  order the variables were declared.
- **An arm with no `again`** is an exit: its value is the value of the whole `loop`.

A `loop` is an expression. It has a value like `if` and `case` do, and here that value is the
function's result.

What does a machine do with it?

<!-- gen go docs/book/code/loop/sum.oro -->
```go
func LoopSumTo(v0 int) int {
    var v4 int = 1
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 <= v0) {
            v5 = (v5 + v4)
            continue
        }
        break
    }
    return v5
}
```

A `for` loop with two variables that are overwritten each time round, which is what a Go
programmer would have written. `again` became `continue`, and the exit became `break`. At the
machine's level the storage for `i` is reused. At the program's level you never see a name
change its value, because each trip round is a fresh binding of the names.

---

## 13.2 All at once

<!-- file docs/book/code/loop/fib.oro -->
```oro
use io

fn fib(n ∈ 0..90) (Int) {
    loop i = 0, a = 0, b = 1 {
        i < n && b <= 4 * 10^18 -> again(i + 1, b, a + b)
        else -> a
    }
}

export fn main() {
    io.print_int(fib(0))
    io.print_int(fib(1))
    io.print_int(fib(2))
    io.print_int(fib(10))
    io.print_int(fib(90))
}
```

<!-- run go docs/book/code/loop/fib.oro -->
```
0
1
1
55
2880067194370816120
```

The Fibonacci numbers: 0, 1, 1, 2, 3, 5, 8, … each the sum of the two before. The loop keeps
two neighbours, `a` and `b`, and steps them along. (The `b <= 4 * 10^18` is there for the
compiler, and [§13.7](#the-word-in-a-loop) explains it. For `n` up to 90 it is never false.)

Look at `again(i + 1, b, a + b)`. The new `a` is the old `b`. The new `b` is the old `a` plus
the old `b`. **All of `again`'s arguments are computed from the current values, and then all
the variables are rebound together.** In a language with assignment you would write

```
a = b
b = a + b      ← wrong: a has already changed
```

and get it wrong, then fix it with a temporary variable. Here there is no order to get wrong,
because `again` is a call with three arguments, and a call's arguments are all evaluated
before anything is bound. The compiler writes the temporary, where the host needs one:

<!-- file docs/book/code/loop/gcd-gen.oro -->
```oro
export fn gcd(a ∈ 0..10^9, b ∈ 0..10^9) (Int) {
    loop x = a, y = b {
        y == 0 -> x
        else -> again(y, x % y)
    }
}
```

<!-- gen go docs/book/code/loop/gcd-gen.oro -->
```go
func LoopGcd(v0 int, v1 int) int {
    var v3 int = v0
    var v4 int = v1
    for {
        if (v4 == 0) {
            break
        }
        v3, v4 = v4, (v3 % v4)
        continue
    }
    return v3
}
```

<!-- gen browser docs/book/code/loop/gcd-gen.oro -->
```js
export function loopGcd(v0, v1) {
    let v3 = v0;
    let v4 = v1;
    for (;;) {
        if ((v4 === 0)) {
            return v3;
        }
        const u1 = v3;
        v3 = v4;
        v4 = (((u1 % v4) + 0));
        continue;
    }
}
```

Go can assign two variables at once (`v3, v4 = v4, (v3 % v4)`). JavaScript cannot, so there is
`u1`, holding the old value across the overwrite.

---

## 13.3 Euclid

That last function deserves a proper look. It is the oldest algorithm still in daily use:
Euclid wrote it down around 300 BC, and every secure connection your computer opens runs it.

The **greatest common divisor** of two numbers is the largest number that divides both. Of 48
and 18 it is 6. Euclid's observation: anything that divides both `x` and `y` also divides the
remainder of `x` by `y`, and the other way round. So the pair (x, y) has the same common
divisors as the pair (y, x % y), and the second pair is smaller.

| `x` | `y` | the arm says |
|---|---|---|
| 48 | 18 | `again(18, 12)` |
| 18 | 12 | `again(12, 6)` |
| 12 | 6 | `again(6, 0)` |
| 6 | 0 | the answer is 6 |

<!-- file docs/book/code/loop/gcd.oro -->
```oro
use io

fn gcd(a ∈ 0..10^9, b ∈ 0..10^9) (Int) {
    loop x = a, y = b {
        y == 0 -> x
        else -> again(y, x % y)
    }
}

export fn main() {
    io.print_int(gcd(48, 18))
    io.print_int(gcd(17, 5))
    io.print_int(gcd(1000000000, 999999937))
    io.print_int(gcd(0, 7))
}
```

<!-- run go docs/book/code/loop/gcd.oro -->
```
6
1
1
7
```

Two things to notice. The exit is the *first* arm here and the `again` is in the `else`:
either order is fine, and you write whichever reads better. And nobody can say in advance
how many times this loop goes round. For 48 and 18 it is three. For two neighbouring
Fibonacci numbers it is as many as it can possibly be. That is the kind of repetition a fixed
number of written-out steps can never do.

`x % y` needs `y` not to be zero ([chapter 7](integers.md)). It is proven: the first arm took the case
`y == 0`, so in the `else` arm the compiler knows `y` is not zero. An arm's guard is a fact in
that arm and its opposite is a fact in every arm below it.

---

## 13.4 Doing things

A loop's body can have effects ([chapter 6](effects.md)), and then each trip round does them:

<!-- file docs/book/code/loop/count.oro -->
```oro
use io

export fn main() {
    loop i = 1 {
        i <= 3 -> {
            io.print_int(i)
            again(i + 1)
        }
        else -> io.print_line("done")
    }
}
```

<!-- run go docs/book/code/loop/count.oro -->
```
1
2
3
done
```

An arm's body may be a block: statements, and then, last, either `again` or a value.

A loop can build text, a piece at a time:

<!-- file docs/book/code/loop/stars.oro -->
```oro
use io

fn stars(n ∈ 0..80) (String) {
    loop i = 0, s = "" {
        i < n -> again(i + 1, s ++ "*")
        else -> s
    }
}

export fn main() {
    io.print_line(stars(1))
    io.print_line(stars(2))
    io.print_line(stars(3))
    io.print_line(stars(10))
    io.print_line("[" ++ stars(0) ++ "]")
}
```

<!-- run go docs/book/code/loop/stars.oro -->
```
*
**
***
**********
[]
```

Programmers who have used other languages may wince at that loop, and they have a story for why.
In December 2001 Joel Spolsky wrote of Shlemiel, who paints the dotted line down the middle of
a road. Each day he paints less than the day before. Asked why, he says that every day he is
farther from the paint can. C's `strcat` is Shlemiel: to add a piece to a
text it walks the whole text to find its end, every time, so adding n pieces walks 1 + 2 + … +
n letters, about n²/2. A text here is a value ([chapter 10](text.md)), and `s ++ "*"` is a new text,
so the loop above looks like the same painter: each round would copy all the stars so far to
make room for one more.

It does not, and the compiler's output says why. Here is the same function for an `n` that
only the run knows, so that the loop cannot be run while compiling:

<!-- file docs/book/code/loop/many-stars.oro -->
```oro
// n stars, for an n that only the run knows
export fn stars(n ∈ 0..80) (String) {
    loop i = 0, s = "" {
        i < n -> again(i + 1, s ++ "*")
        else -> s
    }
}
```

<!-- gen go docs/book/code/loop/many-stars.oro -->
```go
func LoopStars(v0 int) string {
    v3 := ([]byte(nil))
    var v5 int = 0
    var v4 string
    for ; ; v5 = (v5 + 1) {
        if (v5 < v0) {
            v3 = append(v3, "*"...)
            continue
        }
        v16 := (unsafe.String(unsafe.SliceData(v3), len(v3)))
        v4 = v16
        break
    }
    return v4
}
```

This is what a Go programmer who knows the story writes by hand: one piece of memory that
grows, and each `append` puts its letters at the end. Go's own `strings.Builder` is these same
lines behind a name, and its last one, which reads the bytes as a text and copies nothing, is
where the word `unsafe` comes from: it is safe here, for nobody writes them again. The compiler
chose it because of what the loop does with `s`. Each round uses the text it was handed exactly once,
to make the next one, and nobody else ever sees the old one. So the old text and the new one
can be the same memory, and nothing can tell. The paint can moves with the painter.

You write the loop that says what you mean, `s ++ "*"`, and the bill is n and not n². It is so
on Go and on windows; a browser's JavaScript engine already did as much for its own strings. A
loop that *does* look at an old text after making a longer one is still right, and is copied
as it always was.

`s` starts as the empty string, [chapter 10](text.md)'s "value that changes nothing", and each trip joins
one more star to it. This is the shape of nearly every loop you will write: one variable that
counts, and one that **accumulates** an answer, starting from the value that changes nothing
for the operation in use. 0 for a sum. 1 for a product. `""` for a join.

---

## 13.5 Where `again` may stand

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

The braces of a rounding ([§9.11](numbers.md#doubles)) may hold an `again` too, where they are the last thing the arm
does. As with an `if`, nothing may wait for their value:

<!-- file docs/book/code/loop/no-round-waits.oro.txt -->
```oro
export fn halves(n ∈ 0..99) (F64) {
    loop i = 0, s = 0.0 {
        i >= n -> s
        else -> 1 + round(F64) { again(i + 1, s * 0.5 + 1) }
    }
}
```

<!-- gen go docs/book/code/loop/no-round-waits.oro.txt -->
```
oro: docs/book/code/loop/no-round-waits.oro.txt: line 4: round(S) { … } is a value, so its body does not jump: write the `again` outside it
```

Without the `1 +` the braces are the arm's end. They round each operation written inside them, and
what an `again` hands on is written inside them:

<!-- file docs/book/code/loop/halves.oro -->
```oro
use double
use io

// n rounds of: half of it, and 1
fn halves(n ∈ 0..99) (F64) {
    loop i = 0, s = 0.0 {
        i >= n -> s
        else -> round(F64) { again(i + 1, s * 0.5 + 1) }
    }
}

export fn main() {
    io.print_line(double.decimal(halves(1)))
    io.print_line(double.decimal(halves(4)))
    io.print_line(double.decimal(halves(50)))
    io.print_line(double.decimal(halves(99)))
}
```

<!-- run go docs/book/code/loop/halves.oro -->
```
1
1.875
1.9999999999999982
2
```

`s * 0.5 + 1` is rounded twice, once at the `*` and once at the `+`, and `i + 1` not at all, being a whole
number. The sum never reaches 2. The double nearest to it does, after 54 rounds.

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

Two things follow from the rule. A loop needs no variable when what changes is somewhere else,
in a cell say ([chapter 15](state.md) is where cells are taught; this one counts down):

<!-- file docs/book/code/loop/countdown.oro -->
```oro
use io

export fn main() {
    var left := 3
    loop {
        if left > 0 { io.print_int(left); left := left - 1; again() } else { io.print_int(0) }
    }
}
```

<!-- run go docs/book/code/loop/countdown.oro -->
```
3
2
1
0
```

`loop { … }` has nothing after the word, and `again()` takes nothing. The `if` is the body:
one side ends in `again()`, the other is the loop's answer.

And the body may be a `case` by patterns ([chapter 11](data.md)), which is the natural way
to loop on something that may be missing. A letter is sent to a house whose people have moved,
and moved again; a map says where each address forwards to ([chapter 16](maps.md)):

<!-- file docs/book/code/loop/chain.oro -->
```oro
use io

// where a letter for `from` ends up, each address forwarding to the next, and after how many hops
fn deliver(forward ∈ Map(Int, Int), from ∈ Int) (Int, 0..100) {
    loop at = from, hops = 0 {
        case forward[at] {
            'some(next) if hops < 100 -> again(next, hops + 1)
            'some(_) -> (at, hops)
            'none    -> (at, hops)
        }
    }
}

export fn main() {
    forward = map { 12 : 40, 40 : 7, 7 : 93 }
    (house, hops) = deliver(forward, 12)
    io.print_int(house)
    io.print_int(hops)
    (same, none) = deliver(forward, 5)
    io.print_int(same)
    io.print_int(none)
}
```

<!-- run go docs/book/code/loop/chain.oro -->
```
93
3
5
0
```

Each trip looks the address up. `'some(next)` goes round again from `next`; `'none` is a house
that forwards nowhere, and the answer. The guard `if hops < 100` is what makes the loop end: a
map may say that 1 forwards to 2 and 2 to 1, and without the guard that letter would travel for
ever. With it, `hops` is in `0..100`, as the header claims.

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

---

## 13.6 More than one way out, and any kind of answer

Is 91 prime? Try dividing by 2, 3, 4, … If something divides it, that is its smallest
divisor. If you get past its square root with no luck, it has none, and it is prime.

<!-- file docs/book/code/loop/prime.oro -->
```oro
use io

fn smallest_divisor(n ∈ 2..10^12) (Int) {
    loop d = 2 {
        d * d > n -> n
        n % d == 0 -> d
        else -> again(d + 1)
    }
}

fn bit(c ∈ Bool) (0..1) { if c { 1 } else { 0 } }

fn prime?(n ∈ 2..10^12) (Bool) { smallest_divisor(n) == n }

export fn main() {
    io.print_int(smallest_divisor(91))
    io.print_int(smallest_divisor(97))
    io.print_int(bit(prime?(97)))
    io.print_int(bit(prime?(1000000007)))
    io.print_int(smallest_divisor(999999999989))
}
```

<!-- run go docs/book/code/loop/prime.oro -->
```
7
97
1
1
999999999989
```

91 is 7 × 13. 97, a billion and seven, and 999999999989 are prime. The last one made the
loop go round a million times, and it printed at once.

Two arms leave this loop and one goes round. In a language with `while`, a loop has one
exit condition at the top, and leaving from the middle takes a `break` or a flag variable.
Here an exit is just an arm that does not say `again`, and there can be as many as the
problem has. (Nothing in it says how large `d` can get. The compiler finds it: past the first arm
`d * d <= n`, and `n` is at most 10¹², so `d` is at most 10⁶.)

A loop's answer can be any value. A tuple, a variant:

<!-- file docs/book/code/loop/values.oro -->
```oro
use io

fn divmod(a ∈ 0..10^6, b ∈ 1..10^6) {
    loop q = 0, r = a {
        r >= b -> again(q + 1, r - b)
        else -> (q, r)
    }
}

fn root(n ∈ 0..10^6) {
    loop r = 0 {
        r > 1000 -> 'none
        r * r == n -> 'some(r)
        r * r > n -> 'none
        else -> again(r + 1)
    }
}

fn show(found) {
    case found {
        'some(r) -> io.print_int(r)
        'none -> io.print_int(-1)
    }
}

export fn main() {
    (q, r) = divmod(17, 5)
    io.print_int(q)
    io.print_int(r)
    show(root(144))
    show(root(145))
}
```

<!-- run go docs/book/code/loop/values.oro -->
```
3
2
12
-1
```

`divmod` is division the way you first learned it: keep taking `b` away, counting, until what
is left is smaller than `b`. Its exit gives [chapter 11](data.md)'s pair. `root` searches for an exact
square root and answers `'some(r)` or `'none`: a search is the natural home of [chapter 11](data.md)'s
"something or nothing".

And now [chapter 10](text.md)'s promise can be kept. A number of any size, as text:

<!-- file docs/book/code/loop/digits.oro -->
```oro
use io

fn digits(n ∈ 0..10^15) (String) {
    loop m = n, s = "" {
        m >= 10 -> again(m / 10, string_of(48 + m % 10) ++ s)
        else -> string_of(48 + m) ++ s
    }
}

export fn main() {
    io.print_line(digits(0))
    io.print_line(digits(7))
    io.print_line(digits(1234567890))
    io.print_line("total: " ++ digits(40 + 2) ++ " items")
}
```

<!-- run go docs/book/code/loop/digits.oro -->
```
0
7
1234567890
total: 42 items
```

`m % 10` is the last digit and `m / 10` is everything before it. Each trip peels the last
digit off `m` and puts its character on the *front* of `s`, so the digits come out in the
right order though they were found backwards. This is how `io.print_int` works inside, on
every computer there is.

<!-- run browser docs/book/code/loop/digits.oro -->
```
0
7
1234567890
total: 42 items
```

<!-- run windows docs/book/code/loop/digits.oro -->
```
0
7
1234567890
total: 42 items
```

---

## 13.7 The word, in a loop

[Chapter 7](integers.md)'s rule has not gone anywhere: an operation computes the integer it means, in the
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

The bound can lie past the word and still be a bound. With `n ∈ 0..2^40` and the result
claimed `Int`, `s` is at most n(n + 1)/2, below 2⁸⁰: past the word, inside the double word of
[chapter 7](integers.md), two words side by side. So the loop carries `s` as two words, each trip an addition
with its carry, and only the end makes it the `*big.Int` the claim asks for:

<!-- file docs/book/code/loop/wide-sum.oro -->
```oro
export fn sum_to(n ∈ 0..2^40) (Int) {
    loop i = 1, s = 0 {
        i <= n -> again(i + 1, s + i)
        else -> s
    }
}
```

<!-- gen go docs/book/code/loop/wide-sum.oro -->
```go
…
    v9 := uint64(0)
    v10 := uint64(0)
    for ; ; v8 = (v8 + 1) {
        if (v8 <= v0) {
            v19l, v19c := bits.Add64(v10, uint64(v8), 0)
            v19h := v19c
            v22 := int(v9)
            v24 := int(v19h)
            v25 := (v22 + v24)
            v9, v10 = uint64(v25), v19l
            continue
        }
        break
    }
…
    v60 := (big.NewInt(int64(4294967296)))
    return (new(big.Int).Add((new(big.Int).Mul((big.NewInt(int64(((int(v9) * 4294967296) + v49)))), v60)), (big.NewInt(int64((int(v10) & 4294967295))))))
}
```

`v9` is the high word and `v10` the low one. Each trip adds `i` to the low word with
`bits.Add64`, which hands back the carry, and adds the carry to the high word. The end takes the
two words apart into three pieces (the high word, and the low word's two halves of 32 bits) and
puts them together as an integer, `(h·2³² + m)·2³² + l`, which is the same number written in
base 2³².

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

**Or leave the word.** [Chapter 7](integers.md)'s other answer: claim `Int`, or a result that does not fit,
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

### When only the end is cut

A third kind of loop has a number that grows without end and a result that does not. [Chapter 8](bits.md)'s
random-number generators are made so: multiply by a constant, add another, and keep 32 bits. There
the `mod 2^32` was written in every round. Here it is written once, where the number is read:

<!-- file docs/book/code/loop/generator.oro -->
```oro
use io

fn step(seed ∈ 0..2^32-1, n ∈ 0..1000000) (0..2^32-1) {
    loop s = seed, i = 0 {
        i >= n -> s mod 2^32
        else -> again(s * 1103515245 + 12345, i + 1)
    }
}

export fn main() {
    loop k = 1 {
        k > 3 -> ()
        else -> { io.print_int(step(42, k)); again(k + 1) }
    }
}
```

<!-- run go docs/book/code/loop/generator.oro -->
```
3397979675
3263785912
3148160401
```

As written, `s` is a number of thirty million bits after a million rounds. This is the Go:

<!-- gen go docs/book/code/loop/generator.oro -->
```go
note: main: 3 of 3 integer operations bounded; 2 of 2 loop(s) proven terminating
…
            if (v10 >= v1) {
                v8 = (v9 & 4294967295)
                break
            }
            v19 := (v9 * 1103515245)
            v21 := (v19 + 12345)
            v9 = v21
            continue
```

One machine multiply and one add, which wrap, and nothing is refused. The only reader of `s` at the
end asks for 32 bits, and each round's `s` is read by the next through a product and a sum, which ask
no more of it than is asked of them ([chapter 8](bits.md), [§8.8](bits.md#wrapping-on-purpose)). So 32 low bits are all that any round owes the
next, and a word has them. Change the last `s mod 2^32` to `s / 2^20` and every bit is asked for:
the number is then held as large as it grows.

---

## 13.8 Does it stop?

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
- And Euclid's loop from [§13.3](#euclid): `x % y` is always less than `y`, so `y` shrinks, and it cannot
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
proof, that `y + 1` stays in the range the header claims; [§13.7](#the-word-in-a-loop).)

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

And here is a loop in which no subtraction and no halving shows what shrinks. [Chapter 8](bits.md)'s `x & (x
- 1)` clears the lowest 1 of `x`, so counting how often it can be done before `x` is 0 counts the
ones (Peter Wegner, 1960):

<!-- file docs/book/code/loop/ones.oro -->
```oro
use io

fn ones(v ∈ Nat) (Nat) {
    loop x = v, c = 0 { x == 0 -> c; else -> again(x & (x - 1), c + 1) }
}

export fn main() {
    io.print_line(decimal(ones(255)))
    io.print_line(decimal(ones(3^1000)))
}
```

<!-- run go docs/book/code/loop/ones.oro -->
```
8
758
```

<!-- gen go docs/book/code/loop/ones.oro -->
```
note: main: 0 of 0 integer operations bounded; 1 of 1 loop(s) proven terminating
…
```

3¹⁰⁰⁰ is a number of 1585 bits, held exactly ([chapter 7](integers.md)), and 758 of them are ones. The measure
is `x` itself: a number with one of its ones cleared is a smaller number, and it cannot go below
0. Where the compiler sees nothing shrink by the shape of the arithmetic, it asks the question
outright of each of the loop's numbers, at each `again`: is the new value less than the old, and
is it never below 0? Here both are so, by what it knows of `&`. In this program it did not need
to ask. Both calls give `ones` a number the program wrote, so every value the loop takes is known
while compiling, and the compiler runs the loop itself ([§13.10](#where-staging-stops-in-a-loop)): a run that ends is a proof that
the loop ends from that start, and the Go it prints is two `Println`s of 8 and 758. Given a number
read at run time, the same loop is code again, and is proven by the question.

The question is answered from what the program says, and a program may not have said enough. The
odd part of a number is what is left when every factor of two is taken out:

<!-- file docs/book/code/loop/odd-part.oro -->
```oro
export fn odd_part(n ∈ 1..10^9) (1..10^9) {
    loop x = n {
        x % 2 == 0 -> again(x / 2)
        else -> x
    }
}
```

<!-- gen go docs/book/code/loop/odd-part.oro -->
```
note: odd-part: 1 of 1 integer operations bounded; 0 of 1 loop(s) proven terminating
…
```

Half of `x` is less than `x`, for an `x` of at least 1. And `x` is at least 1 every time round: it
starts so, and an even number that is at least 1 is at least 2, whose half is at least 1 again.
That is a proof, and it is yours. Its middle step is a statement about the loop that nothing on the
page makes, so **0 of 1**: the loop is right, and the count is honest about who proved it, you.
[Chapter 19](proofs.md) has the word that says such a step ([§19.3](proofs.md#assert)), and with it the count is 1 of 1.

---

## 13.9 Loops inside loops

A loop is an expression, so it can stand anywhere a value can, including inside another
loop's arm:

<!-- file docs/book/code/loop/nested.oro -->
```oro
export fn pairs(n ∈ 0..100) (Int) {
    loop i = 0, total = 0 {
        i < n -> {
            row = loop j = 0, s = 0 {
                j < i -> again(j + 1, s + j)
                else -> s
            }
            again(i + 1, total + row)
        }
        else -> total
    }
}
```

<!-- gen go docs/book/code/loop/nested.oro -->
```go
note: pairs: 4 of 4 integer operations bounded; 2 of 2 loop(s) proven terminating
…
func LoopPairs(v0 int) int {
    var v4 int = 0
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 < v0) {
            var v12 int = 0
            var v13 int = 0
            for ; ; v12 = (v12 + 1) {
                if (v12 < v4) {
                    v13 = (v13 + v12)
                    continue
                }
                break
            }
            v5 = (v5 + v13)
            continue
        }
        break
    }
    return v5
}
```

The inner loop runs to completion, its value is named `row`, and the outer arm carries on.
Each `again` belongs to the nearest loop around it: the inner one restarts the inner loop,
the outer one the outer. Both loops are proven to stop, and all four additions to fit, the
inner bound depending on the outer variable.

When a loop body grows, the cleaner habit is [§13.4](#doing-things)'s: give the inner loop a name by making it
a function (`stars`), and call it.

An inner loop may give several values, which a tuple pattern takes apart before the outer loop
goes on:

<!-- file docs/book/code/loop/digitsums.oro -->
```oro
use io

export fn main() {
    // the digit sums and the digit counts of 1 to 1000, all at once
    (sum, count) = loop i = 1, sum = 0, count = 0 {
        i <= 1000 -> {
            (s, d) = loop m = i, s = 0, d = 0 {
                m > 0 -> again(m / 10, s + m % 10, d + 1)
                else -> (s, d)
            }
            again(i + 1, sum + s, count + d)
        }
        else -> (sum, count)
    }
    io.print_int(sum)
    io.print_int(count)
}
```

<!-- run go docs/book/code/loop/digitsums.oro -->
```
13501
2893
```

<!-- gen go docs/book/code/loop/digitsums.oro -->
```
note: main: 0 of 0 integer operations bounded; 2 of 2 loop(s) proven terminating
…
```

`(s, d) = loop …` is [chapter 11](data.md)'s pattern over a loop's value, and `again` after it belongs to the
outer loop. Both loops stop, `m / 10` shrinking `m` and `i` climbing to 1000.

---

## 13.10 Where staging stops in a loop

Chapters [2](fn.md) to [5](choice.md) had a refrain: the compiler runs the program, and whatever it knows, it computes.
A call of a known function is made, an `if` on a known condition picks its branch. A loop too,
up to a point, and the point is the subject of this section.

<!-- file docs/book/code/loop/static.oro -->
```oro
export fn three() (Int) {
    loop i = 0, s = 0 {
        i < 3 -> again(i + 1, s + i)
        else -> s
    }
}

export fn once(n ∈ 0..9) (Int) {
    loop i = n {
        else -> i + 1
    }
}
```

<!-- gen go docs/book/code/loop/static.oro -->
```go
func LoopOnce(v0 int) int {
    return (v0 + 1)
}

func LoopThree() int {
    return 3
}
```

Everything about `three` is known: it goes round three times and its answer is 3, and the
emitted Go is `return 3`. **A loop whose every value is known is run while compiling**, round
after round, as anything else known is computed. The danger is plain: compiling could take as
long as running, or never finish (think of `stuck`). The answer is the run itself. A run that
reaches its exit is a proof that the loop ends from where it started, which is all that is
asked; so the compiler gives a loop 4,096 rounds, and one that has not reached its exit by then,
or that meets a value it cannot know (a parameter, something read), is written down as a loop,
exactly as it would have been. Nothing is lost but the work, which is then the machine's.

Rounds are one limit. Size is the other, because a round can be as expensive as you like:

<!-- file docs/book/code/loop/long.oro -->
```oro
use io

export fn main() {
    x = loop i = 0, x = 3 {
        i == 20 -> x
        else -> again(i + 1, x * x)
    }
    io.print_int(x % 1000)
}
```

Twenty rounds, far under 4,096, and everything is known. But each round squares `x`, which
doubles its length: after twenty rounds it is 3 to the power 1,048,576, a number of about half
a million decimal digits. Forty-five rounds would ask for a number that fills seven thousand
gigabytes. So a number that is being computed while compiling may grow to 2¹⁸ bits, some 79,000
decimal digits, and the product that would pass that is left in the program:

<!-- gen go docs/book/code/loop/long.oro -->
```go
    for ; ; v6 = (v6 + 1) {
        if (v6 == 20) {
            break
        }
        v15 := (v8.Mul(v7, v7))
        v7, v8 = v15, v7
        continue
    }
```

<!-- run go docs/book/code/loop/long.oro -->
```
921
```

The loop is there in the Go, over Go's integers of any size, and the answer is the one the
compiler would have reached. Where the work is done changed. What the program means did not,
which is the rule of this whole section.

What it does with a loop it writes down is go through the body once or twice, with the
variables unknown, to find out which of them an `again` really changes, and write the loop
down.

`once` shows the other edge. A `loop` in which nothing says `again` is not a loop: it is a
block that binds `i` and gives an answer, and it is run like one.

On the tutorial target, where staging is all there is, a loop comes back as it went in:

<!-- file docs/book/code/loop/residual.oro -->
```oro
export fn fold(u) {
    loop i = 0, s = u {
        i < 3 -> again(i + 1, h(s, i))
        else -> s
    }
}
```

<!-- oro tutorial docs/book/code/loop/residual.oro -->
```oro
fold =
fn(u) { loop i = 0, s = u { i < 3 -> again(i + 1, h(s, i)); else -> s } }
```

This gives the language its two levels, which [chapter 2](fn.md) hinted at. Functions, tuples,
variants and `case` on known things belong to the level that is gone by the time the program
runs. A `loop` over values that arrive at run time is the level that remains.

---

## 13.11 What other languages do

| | repetition | what changes | may leave from the middle? | is stopping checked? |
|---|---|---|---|---|
| Oroboros | `loop` / `again` | nothing; variables are rebound together | yes: any arm without `again` | proven where possible, and counted |
| C, Java, Go, JavaScript | `while`, `for` | variables are assigned, one at a time | `break`, `return` | no |
| Python | `while`, `for … in` | assignment | `break` | no |
| Scheme, Haskell, ML | a function calling itself | nothing | it is a function's result | no (Haskell, ML); proper tail calls are guaranteed in Scheme |
| Clojure | `loop` / `recur` | nothing; rebound together | yes | no |
| Rust | `loop`, `while`, `for` | assignment, checked by the borrow rules | `break` with a value | no |
| Coq, Agda, Lean | recursion on a shrinking argument | nothing | — | **required**: a function that is not proven to stop is refused |

Clojure's `loop` and `recur` are the same construct as this chapter's, for the same reason:
its host, the JVM, cannot make a self-call free, so the language gives the free kind its own
keyword and refuses it anywhere but last. Scheme's "named `let`" is the ancestor of both.

The proof assistants at the bottom take the other road on Turing's theorem: every function
*must* come with a proof that it stops, and the price is that some ordinary programs need a
real mathematical argument before they compile. This language sits between them and the
rest: it proves what it can, lets the program run either way, and tells you the score. Only where
a *claim* rests on a loop must the loop be proven to stop ([chapter 20](induction.md)).

---

## What to remember

- **`loop x = a, y = b { … }`** binds loop variables to starting values and tries its arms in
  order. The last arm is `else`.
- **`again(a', b')`** goes round with new values, one per variable, in order. All are computed
  from the current values, then bound together.
- **A body may be one expression that says `again` in its tails**, with no arms: an `if`, or a
  `case` by patterns. `loop { … }` has no variable, and its `again()` takes nothing.
- **An arm without `again` is an exit**, and its value is the loop's value. There may be
  several exits. The value may be a number, text, a tuple, a variant.
- **`again` is a jump and stands only at the end of an arm**, or of a side of an `if` or a `case` that
  ends one: not inside an expression.
- **Nothing changes.** A loop is a function that calls itself last, which costs no memory.
  Ordinary recursion is refused.
- **Most loops count with one variable and accumulate with another**, starting from the value
  that changes nothing: 0, 1, `""`.
- **Arithmetic in a loop must still be proven to fit.** A bound on the number of trips bounds
  a sum, and a product whose factors are counted. Otherwise state a bound as a guard, or claim a
  result above the word.
- **Every loop is checked for stopping**: a whole number that shrinks each trip and has a
  floor. The count "n of m loop(s) proven terminating" is printed. An unproven loop still
  compiles: look at it again.
- **When no measure exists, make one**: count the steps and give up at a limit.
- **The compiler runs a loop only when everything in it is known** ([§13.10](#where-staging-stops-in-a-loop)), for 4,096 rounds
  and until a number passes 2¹⁸ bits. The others are what is left for the machine.
- **A text built with `++` in a loop is written in place** where each round only adds to it:
  n pieces cost n, not n².

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A measure that is none of the loop's own numbers.** The compiler asks of each number a loop
  carries whether it falls, knowing what the program has claimed ([§18.5](claims.md#where-facts-come-from), [§19.3](proofs.md#assert)). A loop that stops
  because some other quantity falls has to carry that quantity: there is no word yet for *this
  falls each trip*.
- **A pattern in a loop's arm**, as `case` has them, and a loop over the elements of a table
  without an index.
- **An unproven loop is reported and not refused** ([§13.8](#does-it-stop)), except where a claim rests on it; there is
  no flag yet that refuses it.

Deliberately not in the language: `break`, `continue`, `while`, `for`, and recursion.

The decisions behind the chapter, each with what was rejected: recursion is not in the language
([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)); `loop` and `again`
([0015](../decisions/0015-loop-and-again.md)), a loop's variables bound as a function's
parameters are ([0055](../decisions/0055-a-loop-variable-is-bound-by-application.md)); where
`again` may stand ([0027](../decisions/0027-a-host-calls-continuation-is-a-tail.md),
[0041](../decisions/0041-a-success-arm-is-a-tail.md),
[0076](../decisions/0076-a-case-in-a-tail-is-a-tail-when-its-arms-are.md),
[0139](../decisions/0139-a-tuple-pattern-over-a-loop-is-a-let-of-several-names.md)); a loop's
variable held in the double word
([0153](../decisions/0153-the-double-word-holds-a-loops-variable.md)); a text that grows in a
loop is written in place
([0295](../decisions/0295-a-text-that-grows-is-written-in-place.md), measured in
[concat-2026-12-25](../../gauntlet/results/concat-2026-12-25.md): 10,000 rounds of four letters
took 83 ms on Go before it and 0.07 after); where nothing is seen to shrink, a loop's end is a
question asked of what the program claims
([0329](../decisions/0329-a-loops-end-is-a-claim.md)). That what a compile computes is bounded by its
digits as well as its rounds is
[digits-2026-12-25](../../gauntlet/results/digits-2026-12-25.md): squared forty-five times, a
constant had the compiler never end.

Shlemiel the painter is from J. Spolsky, "Back to Basics", *Joel on Software*, 11 December
2001.

---

Next: [chapter 14](tables.md), Tables. Many values of one kind, and how an index is proven to be inside.

# 9. `loop`

Every program so far did a fixed number of things. One chapter turned a one-digit number into
text and stopped at one digit, and said the rest needed a loop.

The usual ways to repeat are closed here. A function may not call itself: [chapter 2](functions.md)
refused that. And there is no variable to count with, because a name is bound once and never
changes. So the question of this chapter is: **how does a program do something an unknown number
of times, when nothing can call itself and nothing can change?**

The answer is three sentences.

> **`loop` names some variables and gives each a starting value.** Its arms are tried in
> order, as in `case`.
>
> **An arm either gives the loop's answer, or says `again(…)` with the variables' next
> values.** Nothing is changed: each time round, the names are bound afresh.
>
> **The compiler tries to prove two things about every loop: that its arithmetic fits, and
> that it stops.** The first is required. The second is reported.

Along the way: a schoolboy of the 1780s, the oldest algorithm still in use, and a painter who
walks back to his paint can. The next chapter is about the third sentence.

The examples are in [code/loop/](code/loop/). `go run docs/book/check.go docs/book/loop.md`
re-runs every block.


## 9.1 Adding up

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
- **The arms** are [chapter 4](choice.md)'s guarded choice: a condition, `->`, a body, tried from the top,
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

## 9.2 All at once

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
compiler, and [§10.2](loop-trust.md#the-word-in-a-loop) explains it. For `n` up to 90 it is never false.)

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

## 9.3 Euclid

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

`x % y` needs `y` not to be zero ([chapter 5](integers.md)). It is proven: the first arm took the case
`y == 0`, so in the `else` arm the compiler knows `y` is not zero. An arm's guard is a fact in
that arm and its opposite is a fact in every arm below it.

## 9.4 Doing things

A loop's body can have effects ([chapter 29](effects.md)), and then each trip round does them:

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
n letters, about n²/2. A text here is a value ([chapter 8](text.md)), and `s ++ "*"` is a new text,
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

`s` starts as the empty string, [chapter 8](text.md)'s "value that changes nothing", and each trip joins
one more star to it. This is the shape of nearly every loop you will write: one variable that
counts, and one that **accumulates** an answer, starting from the value that changes nothing
for the operation in use. 0 for a sum. 1 for a product. `""` for a join.

## 9.5 More than one way out, and any kind of answer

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

And now [chapter 8](text.md)'s promise can be kept. A number of any size, as text:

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

## 9.6 Loops inside loops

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

When a loop body grows, the cleaner habit is [§9.4](#doing-things)'s: give the inner loop a name by making it
a function (`stars`), and call it.

## What to remember

- **`loop x = a, y = b { … }`** binds loop variables to starting values and tries its arms in
  order. The last arm is `else`.
- **`again(a', b')`** goes round with new values, one per variable, in order. All are computed
  from the current values, then bound together.
- **An arm without `again` is an exit**, and its value is the loop's value. There may be
  several exits. The value may be a number, text, a tuple, a variant.
- **Nothing changes.** A loop is a function that calls itself last, which costs no memory.
  Ordinary recursion is refused.
- **Most loops count with one variable and accumulate with another**, starting from the value
  that changes nothing: 0, 1, `""`.
- **A text built with `++` in a loop is written in place** where each round only adds to it:
  n pieces cost n, not n².

## Exercises

1. Write `power`, a base of 0 to 10 raised to an exponent of 0 to 9, by multiplying in a loop,
   and claim its result. Print 2⁸, 10⁹ and 7⁰.
2. Write `digits_in`, the number of digits of a whole number up to 10¹⁵, by dividing by 10 until
   one digit is left. Claim its result, and see what the compiler says of your claim.
3. Write `ruler`, the text `1 2 3 … n` with one space between the numbers, for an n of at least 1.

### Answers

<!-- file docs/book/code/loop/ex-power.oro -->
```oro
use io

fn power(base ∈ 0..10, e ∈ 0..9) (0..10^9) {
    loop i = 0, p = 1 {
        i < e -> again(i + 1, p * base)
        else -> p
    }
}

export fn main() {
    io.print_int(power(2, 8))
    io.print_int(power(10, 9))
    io.print_int(power(7, 0))
}
```

<!-- run go docs/book/code/loop/ex-power.oro -->
```
256
1000000000
1
```

`p` starts at 1, the value that changes nothing for a product. The loop goes round at most 9
times and multiplies by at most 10 each time, so 10⁹ bounds the result, and the compiler did
that sum.

<!-- file docs/book/code/loop/ex-count-digits.oro -->
```oro
use io

fn digits_in(n ∈ 0..10^15) (1..17) {
    loop m = n, c = 1 {
        m >= 10 -> again(m / 10, c + 1)
        else -> c
    }
}

export fn main() {
    io.print_int(digits_in(0))
    io.print_int(digits_in(7))
    io.print_int(digits_in(1234567890))
}
```

<!-- run go docs/book/code/loop/ex-count-digits.oro -->
```
1
1
10
```

A number up to 10¹⁵ has at most 16 digits, and a claim of `(1..16)` is true. It is refused all
the same, *its result is [1, 17]*: the compiler counts how often a number can be divided by 10
before it is below 10, and its count is one more than the truth. A bound the compiler proves is
a bound, not always the least one. Claim what it can see, as here, or say more; the next chapter
and Part 3 are about saying more.

<!-- file docs/book/code/loop/ex-ruler.oro -->
```oro
use io

fn ruler(n ∈ 1..20) (String) {
    loop i = 2, s = "1" {
        i <= n -> again(i + 1, s ++ " " ++ decimal(i))
        else -> s
    }
}

export fn main() {
    io.print_line(ruler(5))
    io.print_line(ruler(12))
}
```

<!-- run go docs/book/code/loop/ex-ruler.oro -->
```
1 2 3 4 5
1 2 3 4 5 6 7 8 9 10 11 12
```

Starting from `"1"` and putting the space before each later number leaves none at the end.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#loop). What other languages do about it is in [Coming from another language](languages.md#loop).

Next: [chapter 10](loop-trust.md), A loop you can trust: where `again` may stand, whether a loop's
numbers fit, and whether it stops.

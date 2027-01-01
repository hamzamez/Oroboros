# 20. Induction

[Chapter 19](proofs.md) ended at a wall. A table in which *each element is at most the next* has
a first element that is at most its last. Anybody can see it. The compiler refused it, and said
why: the reason is a chain, `a[0] <= a[1] <= a[2] <= …`, with as many links as the table is long,
and no fixed number of facts makes a chain of every length.

Mathematics met the same wall, and has a tool for it. In 1575 Francesco Maurolico, an abbot and
astronomer in Sicily, printed a book of arithmetic in which he added up the odd numbers: 1 is 1,
1 + 3 is 4, 1 + 3 + 5 is 9, 1 + 3 + 5 + 7 is 16. The sums are the squares. He did not stop at
noticing. He showed that *if* it is so as far as one odd number, *then* it is so as far as the next,
and it is so at the start. Blaise Pascal, eighty years later, said plainly what such an argument
is worth: the statement has infinitely many cases, and two lines prove them all.

You have used it already. A loop's `invariant` ([chapter 18](claims.md)) is proven by those two lines: true on
entry, and kept by every `again`. The question of this chapter is: **how do you prove something
about every length when there is no loop to carry it, and how do you say what a loop computes?**

The answer is three sentences, and no new word: everything in this chapter is written `fn`.

> **A theorem is a function that answers nothing.** Its `where` is the premise, its `ensure` the
> conclusion, its result `()`, and its body is its proof. It may use itself at something smaller,
> and that is induction.
>
> **A function that calls itself is a function of the logic.** Claims may speak of it and no
> program runs it. It says what a thing *is*, by itself at something smaller; a loop says how to
> compute it, and the compiler proves that the two agree.
>
> **Neither leaves anything in the program.** A proof is read once, by the compiler.

Along the way: the abbot's odd numbers, why all horses are not the same colour, a fast way to raise a
number to a power that is older than zero, what a sort promises, a machine that sorts without
comparing, and the sieve of Eratosthenes with nothing left to trust.

The examples are in [code/induction/](code/induction/). `go run docs/book/check.go
docs/book/induction.md` re-runs every block. Checked 2026-12-27.

---

## 20.1 A theorem with a name

Here is the wall again, and the way over it:

<!-- file docs/book/code/induction/climb.oro -->
```oro
use io

fn climb(a ∈ Array(Int), n ∈ Nat) ()
    where n < len(a) && (∀ i ∈ 0..len(a)-2 : a[i] <= a[i+1])
    ensure a[0] <= a[n]
{
    if n > 0 { assert climb(a, n - 1) }
}

fn ends(a ∈ Array(Int)) (r ∈ Bool)
    where len(a) >= 1 && (∀ i ∈ 0..len(a)-2 : a[i] <= a[i+1])
    ensure r
{
    assert climb(a, len(a) - 1)
    a[0] <= a[len(a) - 1]
}

export fn main() { io.print_int(if ends(array { 1, 2, 3 }) { 1 } else { 0 }) }
```

<!-- run go docs/book/code/induction/climb.oro -->
```
1
```

`ends` is [chapter 19](proofs.md)'s function, refused there and accepted here. What changed is one line in it,
`assert climb(a, len(a) - 1)`, and the function `climb` above it.

`climb` is a theorem, written as a function. Its `where` is what must be true for the theorem to
apply, its `ensure` is what the theorem says, and its result is `()`, nothing, because a theorem is
not a value. Read it aloud: *for every table a and every position n of it, if each element is at
most the next, then the first is at most the n-th.*

Nothing but its shape says that `climb` is a theorem, and the shape is enough for you and for the
compiler: it says the set of every parameter, it answers `()`, it has an `ensure`, and its body
does nothing but reason.

Its body is the proof, and it is one line: *if n is not 0, use this theorem at n − 1.* Follow it as
the compiler does, for an n about which nothing is known.

- **If n is 0**, the conclusion is `a[0] <= a[0]`. Nothing needs to be said, and the body says nothing.
- **If n is above 0**, the theorem at `n - 1` gives `a[0] <= a[n - 1]`. The premise, read at
  position `n - 1`, gives `a[n - 1] <= a[n]`. The two together are the conclusion.

`assert climb(a, n - 1)` is a use of the theorem. It owes what a call owes: the argument's sets and the
`where`, here `n - 1 < len(a)`. And it gives what a call gives, the `ensure`, as a fact from there on.
So a theorem is used in a program as it is used in its own proof, and `ends` uses it once, at the last
position. It *is* a call, and `climb(a, n - 1)` alone says the same. This book writes the `assert`, so
that a line which proves is told at a glance from a line which computes.

Using a theorem inside its own proof looks like cheating. It is not, because `n - 1` is smaller than
`n`. If you doubt the theorem at 5, it rests on the theorem at 4, which rests on 3, on 2, on 1 and on
0, and 0 rests on nothing. Every number is some finite number of steps above 0, so every case
is paid for. That is **induction**, and the usual picture is a row of dominoes: the first one falls,
and each one knocks down the next.

### Three ways to get it wrong

Take away the step, and the first domino falls alone:

<!-- file docs/book/code/induction/no-step.oro -->
```oro
fn climb(a ∈ Array(Int), n ∈ Nat) ()
    where n < len(a) && (∀ i ∈ 0..len(a)-2 : a[i] <= a[i+1])
    ensure a[0] <= a[n]
{ }

export fn main() (Int) { 0 }
```

<!-- gen go docs/book/code/induction/no-step.oro -->
```
oro: climb, line 4: the body does not establish its `ensure`, a(0) <= a(n)
```

A theorem is proven whether or not anything uses it, so a program with a false or unproven one does not
compile.

Use the theorem at the same n, and the proof says "it is true because it is true":

<!-- file docs/book/code/induction/no-self.oro -->
```oro
fn odds(n ∈ Nat) (Int) { if n == 0 { 0 } else { odds(n - 1) + 2 * n - 1 } }

fn square(n ∈ Nat) () ensure odds(n) == n * n + 1 {
    assert square(n)
}

export fn main() (Int) { 0 }
```

<!-- gen go docs/book/code/induction/no-self.oro -->
```
oro: square is a theorem defined by itself, and no parameter of it falls at every mention: an induction is on an integer parameter with a least value, `n ∈ Nat`, given a smaller one at each (ADR 0230)
```

(`odds`, on the first line, is [§20.2](#saying-what-a-thing-is)'s. The theorem claims one too many, and is false.) The message
states the rule. One parameter must have a least value, as `Nat` has 0, and every mention of the
theorem in its own proof must give that parameter something smaller. Going up is refused with the
reason:

<!-- part docs/book/code/induction/no-up.oro -->
```oro
fn square(n ∈ Nat) () ensure odds(n) == n * n + 1 {
    assert square(n + 1)
}
```

<!-- gen go docs/book/code/induction/no-up.oro -->
```
oro: square, line 4: square uses itself where n does not fall: n + 1 < n is false, so this is no induction (ADR 0230)
```

The third mistake is the famous one. *All horses are the same colour.* One horse has the colour of
itself. Now take n horses. Leave out the last: the rest are n − 1 horses, so of one colour. Leave
out the first: the rest are of one colour too. So all n are of one colour. George Pólya set a
version of this in 1954 for students to take apart. Here it is for the compiler, a table of colours
for the horses:

<!-- file docs/book/code/induction/no-horses.oro -->
```oro
// any n horses, the colours t[lo] … t[lo + n - 1], are of one colour
fn same(t ∈ Array(Int), lo ∈ Nat, n ∈ 1..) ()
    where lo + n <= len(t)
    ensure ∀ i ∈ lo..lo + n - 1 : t[i] == t[lo]
{
    if n > 1 {
        assert same(t, lo, n - 1)
        assert same(t, lo + 1, n - 1)
    }
}

export fn main() (Int) { 0 }
```

<!-- gen go docs/book/code/induction/no-horses.oro -->
```
oro: same, line 8: the body does not establish its `ensure`, ∀ i ∈ lo..lo + n - 1 : t(i) == t(lo)
```

Both uses are allowed, since n falls. The case of one horse is right. The step from 99 horses to 100
is right too. What fails is one step, from 1 to 2: with two horses, "all but the last" is the first,
"all but the first" is the second, and no horse is in both groups to carry the colour across. One
domino is missing, the second, and everything after it stands.

A person can miss that, and many have. The compiler cannot, because it never looks at "the step" in
general terms. It asks whether the conclusion follows for *every* n of the set, 2 included. Give it
the missing link, that every two neighbours are alike, and the same two lines are a proof:

<!-- part docs/book/code/induction/horses.oro -->
```oro
// if every two neighbours are of one colour, any n horses are
fn same(t ∈ Array(Int), lo ∈ Nat, n ∈ 1..) ()
    where lo + n <= len(t) && (∀ i ∈ 0..len(t) - 2 : t[i] == t[i + 1])
    ensure ∀ i ∈ lo..lo + n - 1 : t[i] == t[lo]
{
    if n > 1 {
        assert same(t, lo, n - 1)
        assert same(t, lo + 1, n - 1)
    }
}
```

---

## 20.2 Saying what a thing is

What did the abbot prove? That the sum of the first n odd numbers is n². To state it you need a
word for "the sum of the first n odd numbers", and no formula of [chapter 19](proofs.md) is one: it is a sum of n
terms, and n is not known. A function that calls itself gives the word:

<!-- file docs/book/code/induction/odds.oro -->
```oro
use io

fn odds(n ∈ Nat) (Int) { if n == 0 { 0 } else { odds(n - 1) + 2 * n - 1 } }

fn square(n ∈ Nat) () ensure odds(n) == n * n {
    if n > 0 { assert square(n - 1) }
}

fn add_odds(n ∈ 0..1000) (r ∈ Int) ensure r == n * n {
    loop k = 0, s = 0 invariant 0 <= k && k <= n && s == odds(k) {
        k >= n -> { assert square(n); s }
        else -> again(k + 1, s + 2 * k + 1)
    }
}

export fn main() {
    io.print_int(add_odds(3))
    io.print_int(add_odds(1000))
}
```

<!-- run go docs/book/code/induction/odds.oro -->
```
9
1000000
```

`odds` is defined the way a mathematician defines it. The sum of no odd numbers is 0. The sum of
n of them is the sum of n − 1 of them and the n-th, which is 2n − 1. It calls itself, which
[chapter 2](fn.md) said a function may not do. That is still so for a function that runs. One that calls
itself is therefore not run: it is a **function of the logic**, a thing that claims speak of.
Asking for its value is refused:

<!-- part docs/book/code/induction/no-run.oro -->
```oro
export fn main() { io.print_int(odds(3)) }
```

<!-- gen go docs/book/code/induction/no-run.oro -->
```
oro: main, line 5: odds calls itself, so it is a function of the logic: it is never run (a repetition that runs is a loop, ADR 0014), and stands in a `where`, an `ensure`, an `invariant` or an `assert` (ADR 0268)
```

There is no loop hidden in `odds`, no stack, and no cost. It is an equation, and the compiler uses it
as one: wherever a claim speaks of `odds(n)`, it knows that `odds(n)` is 0 if n is 0 and
`odds(n - 1) + 2 * n - 1` otherwise.

Only a function that calls itself is set apart so. One that does not, `fn double(n ∈ Int) (Int) { 2 * n }`,
may stand in a claim too, where the compiler reads its body, and it runs where a program calls it.

Now the proof. At n above 0 the theorem one step down gives `odds(n - 1) == (n - 1) * (n - 1)`.
The equation turns `odds(n)` into `(n - 1) * (n - 1) + 2 * n - 1`. Multiply out: n² − 2n + 1 + 2n − 1,
which is n². [Chapter 19](proofs.md) said a product of two unknowns is outside the method, and it is, but
*multiplying out* is not: the compiler writes every product of sums as a sum of products, the way you
would on paper, and compares what is left.

### The loop and its meaning

`add_odds` is the program, and the interesting line is its invariant: `s == odds(k)`. It says what the
loop has computed so far, in words that are not the loop's. The two halves of [chapter 18](claims.md)'s proof are
then small. On entry, `s` is 0 and `odds(0)` is 0. One turn adds `2 * k + 1`, which is the equation of
`odds` at `k + 1`. And on the way out `k` is n, so `s` is `odds(n)`, and the theorem, used on that arm,
makes it `n * n`.

Three functions say the same thing in three ways: `odds` says what is meant, the loop in `add_odds` says how
it is computed, and `square` says what it comes to. They are checked against each other once. Both calls
here are known while compiling, so the loop is run there, as [chapter 13](loop.md)'s loops over known values are,
and the Go that is left is the two answers:

<!-- gen go docs/book/code/induction/odds.oro -->
```go
note: main: 0 of 0 integer operations bounded; 1 of 1 loop(s) proven terminating
…
    v3 := (strconv.Itoa(9))
    fmt.Println(v3)
    v9 := (strconv.Itoa(1000000))
    fmt.Println(v9)
```

### When an equation defines nothing

Not every equation defines something. "`bad(n)` is one more than `bad(n - 1)`" has no start:

<!-- file docs/book/code/induction/no-spec-base.oro -->
```oro
fn bad(n ∈ Nat) (Int) { bad(n - 1) + 1 }

export fn main() (Int) { 0 }
```

<!-- gen go docs/book/code/induction/no-spec-base.oro -->
```
oro: bad uses itself where n does not fall to a smaller one of its set: (n - 1) < n does not follow, so its equation may define nothing (ADR 0230)
```

At n = 0 it asks for `bad(-1)`, which is outside `Nat`. This matters more than it looks. An equation
the compiler accepts is a *fact* it will use, and a contradictory one, `f(n) == f(n) + 1`, would prove
anything at all. So a function of the logic obeys the theorem's rule: one parameter with a least value,
falling at every mention. Then there is exactly one function that satisfies the equation, and using it is
safe. Its sets are all its header may say, the set of its values among them, which the same induction
proves once: `(Nat)` for a count that never falls below nothing. A `where` or an `ensure` on it is
refused, since what else is true of such a function is a theorem's to say.

And the equation speaks only of the arguments the header admits. Here is division by counting
subtractions, with a divisor of at least 1:

<!-- file docs/book/code/induction/no-outside.oro -->
```oro
fn times(n ∈ Nat, k ∈ 1..) (Int) { if n < k { 0 } else { times(n - k, k) + 1 } }

export fn f(n ∈ 0..9) (Int) {
    assert times(0, 2) == 0
    assert times(0, 0) == 0
    n
}
```

<!-- gen go docs/book/code/induction/no-outside.oro -->
```
oro: f, line 5: an `assert` does not follow at its point: times(0, 0) == 0
```

The first assertion holds. The second asks how often 0 can be taken from 0, and the header said that
is not a question. (With the equation applied there, `times(0, 0)` would be `times(0, 0) + 1`, and
the compiler would believe that 0 is 1.)

### A question, said the same way

`odds` answers a number. A function of the logic may answer yes or no as well, and then it is the
word for a property that no formula of [chapter 19](proofs.md) could spell out step by step. "The first n
entries are in order" is one: the first n − 1 are, and the last two of them are. Here it is, with
a loop that claims to compute it and does not:

<!-- file docs/book/code/induction/no-in-order.oro -->
```oro
// are the first n entries in order?
fn sorted(t ∈ Array(Int), n ∈ Nat) (Bool) {
    if n <= 1 { true } else { sorted(t, n - 1) && t[n - 2] <= t[n - 1] }
}

export fn in_order(t ∈ Array(-1000..1000)) (r ∈ Bool) ensure r == sorted(t, len(t)) {
    loop i = 0, ok = true invariant 0 <= i && i <= len(t) && ok == sorted(t, i) {
        i >= len(t) -> ok
        else -> again(i + 1, i == 0 || t[i - 1] <= t[i])
    }
}
```

<!-- gen go docs/book/code/induction/no-in-order.oro -->
```
oro: in-order, line 7: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= i && i <= len(t) && ok == sorted(t, i)
  false at: t = array { 1, -996, 1 }, i = 3, ok = true
```

The loop keeps only the last comparison. In the table 1, −996, 1 the last pair is in order and
the first is not, so `ok` ends as true and `sorted(t, 3)` is false. The compiler found that table
by itself. Every turn has to carry what the turns before found:

<!-- file docs/book/code/induction/in-order.oro -->
```oro
// are the first n entries in order?
fn sorted(t ∈ Array(Int), n ∈ Nat) (Bool) {
    if n <= 1 { true } else { sorted(t, n - 1) && t[n - 2] <= t[n - 1] }
}

export fn in_order(t ∈ Array(-1000..1000)) (r ∈ Bool) ensure r == sorted(t, len(t)) {
    loop i = 0, ok = true invariant 0 <= i && i <= len(t) && ok == sorted(t, i) {
        i >= len(t) -> ok
        else -> again(i + 1, ok && (i == 0 || t[i - 1] <= t[i]))
    }
}
```

<!-- gen go docs/book/code/induction/in-order.oro -->
```go
func InductionInOrder(v0 []int16) bool {
    var v4 int = 0
    var v5 bool = true
    for ; ; v4 = (v4 + 1) {
        if (v4 >= len(v0)) {
            break
        }
        v5 = (v5 && ((v4 == 0) || (int(v0[(v4 - 1)]) <= int(v0[v4]))))
        continue
    }
    return v5
}
```

`sorted` is nowhere in the Go, as `odds` was nowhere. Its equation is read the same way: wherever
a claim says `sorted(t, n)`, the compiler knows it is true if n is at most 1, and otherwise
`sorted(t, n - 1)` and one comparison. The invariant `ok == sorted(t, i)` is an equality of two
truth values, which holds where both are true or both are false.

### The set of its values

`odds` said `(Int)` and `sorted` said `(Bool)`. A function of the logic may say more than `(Int)`:
any set of integers, and the set may speak of the function's own parameters. It matters as soon
as a program does something with the number. Here is a count, the marks of 50 or more among the
first n of a table, and a function that turns the count into a rate out of a hundred:

<!-- file docs/book/code/induction/no-rate.oro -->
```oro
// how many of the first n marks are 50 or more?
fn passes(t ∈ Array(0..100), n ∈ 0..len(t)) (Int) {
    if n == 0 { 0 } else if t[n - 1] >= 50 { passes(t, n - 1) + 1 } else { passes(t, n - 1) }
}

// of a hundred, how many passed: c is the count, made by whoever counted
export fn rate(t ∈ Array(0..100), c ∈ 0..1000000) (0..100) where len(t) > 0 && c == passes(t, len(t)) {
    100 * c / len(t)
}
```

<!-- gen go docs/book/code/induction/no-rate.oro -->
```
oro: rate, line 8: the body does not establish 0 <= result && result <= 100; its result is [0, 100000000]
  known: 0 <= c, c <= 1000000
```

The compiler took the largest `c` its set allows, multiplied by 100, and stopped. It knows that
`c` is `passes(t, len(t))`, and it knows the equation of `passes`. What it does not know is what
you see at once: nobody counts more passes than there are marks. That is a fact about every n,
so it is an induction, and [§20.1](#a-theorem-with-a-name)'s way is to write it as a theorem and name it here, and again
at the next place that needs it.

The header can say it instead. One line changes:

<!-- part docs/book/code/induction/rate.oro -->
```oro
fn passes(t ∈ Array(0..100), n ∈ 0..len(t)) (0..n) {
```

<!-- gen go docs/book/code/induction/rate.oro -->
```go
func InductionRate(v0 []byte, v1 int) int {
    return ((100 * v1) / len(v0))
}
```

`(0..n)` says that the count among the first n is between 0 and n. So `c` is at most `len(t)`,
a hundred times it is at most a hundred times `len(t)`, and the quotient is at most 100.

The compiler proved the set once, where `passes` is defined, by the induction the definition
already is. At n = 0 the value is 0, which is in `0..0`. Above that it supposes that
`passes(t, n - 1)` is in `0..n - 1`, and the same number, or one more, is in `0..n`. From then on
the set is known wherever `passes` is written, with no theorem to name.

A set that the equation does not keep to is refused at the definition. Count each pass twice:

<!-- part docs/book/code/induction/no-set.oro -->
```oro
fn passes(t ∈ Array(0..100), n ∈ 0..len(t)) (0..n) {
    if n == 0 { 0 } else if t[n - 1] >= 50 { passes(t, n - 1) + 2 } else { passes(t, n - 1) }
}
```

<!-- gen go docs/book/code/induction/no-set.oro -->
```
oro: passes, line 2: its header says of each of its values, result, that result <= n, which does not follow from its equation, those of smaller arguments lying in it (ADR 0320)
```

`result` is the refusal's word for the function's value. With two for every pass the value at n
may be 2n, and supposing that the smaller ones are in their sets does not bring it back inside
`0..n`.

Two limits. The values are integers, truths or texts: a function of the logic that answers a table
is refused. And a set says where each value lies and nothing more. That `passes(t, n)`
never falls as n grows is a relation between two values, and is still a theorem's to say.

---

## 20.3 The sum of a table

The last chapter's list of things that could not be said began with "the sum of this table is …". Here
it is said:

<!-- file docs/book/code/induction/sum.oro -->
```oro
use io

fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {
    loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
}

export fn main() { io.print_int(total(array { 71, 100, 58, 93 })) }
```

<!-- run go docs/book/code/induction/sum.oro -->
```
322
```

`sum(t, n)` is the sum of the first n elements, and `total`'s promise is that its answer is the sum of
all of them. No theorem is needed: the loop walks the table in the order `sum` does, so each turn is
`sum`'s equation, once.

[Chapter 14](tables.md) said the commonest mistake in a loop is being off by one. Start this one at 1 instead of 0:

<!-- part docs/book/code/induction/no-skip.oro -->
```oro
    loop i = 1, s = 0 invariant i <= len(t) && s == sum(t, i) {
```

<!-- gen go docs/book/code/induction/no-skip.oro -->
```
oro: total, line 6: a loop's invariant does not hold on entry: 1 <= len(t) && 0 == sum(t, 1)
```

This is a different kind of refusal from [chapter 14](tables.md)'s. Every index in that loop is inside the table.
The loop stops. It is perfectly safe, and it computes the wrong number. Only a program that says what
it *means* can be told so.

### Before the invariant is written

Nobody writes the loop and its invariant in one stroke. The loop comes first, and for a while the
invariant says only the easy half:

<!-- file docs/book/code/induction/no-half.oro -->
```oro
use io

fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

// the invariant says where i is, and not yet what s is
fn total(t ∈ Array(0..100)) (r ∈ Int) where len(t) <= 1000 ensure r == sum(t, len(t)) {
    loop i = 0, s = 0 invariant i <= len(t) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
}

export fn main() { io.print_int(total(array { 71, 100, 58, 93 })) }
```

<!-- gen go docs/book/code/induction/no-half.oro -->
```
oro: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t))
```

That is right, and it is also in the way: you would like to see the loop print 322 before you
spend an hour on what `s` is. [Chapter 19](proofs.md) had a flag for a claim not proven yet, `-checked`, which
tests it where it stands. It cannot test this one:

<!-- gen go docs/book/code/induction/no-half.oro -checked -->
```
oro: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t)), and -checked cannot run it: it speaks of sum, a function of the logic
```

`sum` is never run ([§20.2](#saying-what-a-thing-is)), so there is nothing to test `r` against. Nearly every claim in this
chapter speaks of such a function, which makes this the chapter where [chapter 19](proofs.md)'s other flag,
`-draft`, earns its place:

<!-- gen go docs/book/code/induction/no-half.oro -draft -->
```
note: main: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
note: a draft: 0 claim(s) are run where they stand, 1 are not checked
note:   not checked: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t)): it speaks of sum, a function of the logic
```

<!-- run go docs/book/code/induction/no-half.oro -draft -->
```
322
```

The draft is built and it runs. It says what it owes, by name: one claim, not checked. The rest
is held as strictly as ever. That `t[i]` is inside the table and that the loop ends are proven
here, with half an invariant, and would have been refused if they were not.

What does "not checked" let through? Give the draft the loop that starts at 1, with an invariant
that says as little:

<!-- part docs/book/code/induction/no-half-skip.oro -->
```oro
    loop i = 1, s = 0 invariant 0 <= i {
```

<!-- gen go docs/book/code/induction/no-half-skip.oro -draft -->
```
oro: total, line 7: the body does not establish its `ensure`, r == sum(t, len(t))
```

It is refused, draft or not. For `main`'s four marks the loop gives 251 and their sum is 322, so
the claim is false, and the compiler found that out. A draft goes on past a claim that is *not
proven*. It does not go on past one that was *seen to be false*.

So a draft that builds has said two things. What it names may still be wrong, and nothing may
lean on it: a function that used `total(t)` as a place in another table, on the strength of that
claim, has the place tested when the program runs, as [chapter 19](proofs.md)'s `pick` had. And what it does
not name is proven. When the list is empty the flag changes nothing, and can go.

### A fact about every sum

Four marks out of 100, and their average. Can the average pass 100?

<!-- file docs/book/code/induction/no-average.oro -->
```oro
fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

export fn average(t ∈ Array(0..100)) (r ∈ Int) where 1 <= len(t) && len(t) <= 1000 ensure r <= 100 {
    s = loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
    s / len(t)
}
```

<!-- gen go docs/book/code/induction/no-average.oro -->
```
oro: average, line 8: the body does not establish its `ensure`, r <= 100
```

It cannot, and the reason is an induction: a sum of n marks is at most 100·n, since it was so for n − 1 of
them and one more adds at most 100. So that is the theorem:

<!-- file docs/book/code/induction/average.oro -->
```oro
fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

fn bounded(t ∈ Array(0..100), n ∈ Nat) () where n <= len(t) ensure 0 <= sum(t, n) && sum(t, n) <= 100 * n {
    if n > 0 { assert bounded(t, n - 1) }
}

export fn average(t ∈ Array(0..100)) (r ∈ Int) where 1 <= len(t) && len(t) <= 1000 ensure 0 <= r && r <= 100 {
    s = loop i = 0, s = 0 invariant i <= len(t) && s == sum(t, i) {
        i >= len(t) -> s
        else -> again(i + 1, s + t[i])
    }
    assert bounded(t, len(t))
    s / len(t)
}
```

<!-- gen go docs/book/code/induction/average.oro -->
```
note: average: 3 of 3 integer operations bounded; 1 of 1 loop(s) proven terminating
```

`bounded`'s table is an `Array(0..100)`, and that is part of the theorem. Used on a table of other
numbers it owes its set, as any call does:

<!-- part docs/book/code/induction/no-premise.oro -->
```oro
export fn f(t ∈ Array(0..1000)) (Int) {
    assert bounded(t, len(t))
    0
}
```

<!-- gen go docs/book/code/induction/no-premise.oro -->
```
oro: f, line 8: bounded's parameter t is in Array(0..100), which is not proven here
  false at: len(t) = 1
```

### A bank statement

A loop that fills a table can promise something of each position. After every entry of a bank
statement stands the balance, the sum so far:

<!-- file docs/book/code/induction/statement.oro -->
```oro
use io

fn sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }

// b[j] is the balance after the first j + 1 entries
fn balances(t ∈ Array(-100..100)) (b ∈ Array(Int))
    where len(t) <= 1000
    ensure len(b) == len(t) && (∀ j ∈ 0..len(b) - 1 : b[j] == sum(t, j + 1))
{
    var b := array { 0 : _ ∈ 0..len(t) - 1 }
    loop i = 0, s = 0
        invariant 0 <= i && i <= len(t) && len(b) == len(t) && s == sum(t, i) &&
            (∀ j ∈ 0..i - 1 : b[j] == sum(t, j + 1))
    {
        i >= len(t) -> b
        else -> {
            b[i] := s + t[i]
            again(i + 1, s + t[i])
        }
    }
}

export fn main() {
    b = balances(array { 100, -30, -5, 60 })
    loop i = 0 {
        i >= len(b) -> ()
        else -> { io.print_int(b[i]); again(i + 1) }
    }
}
```

<!-- run go docs/book/code/induction/statement.oro -->
```
100
70
65
125
```

The invariant has two parts that speak of the sum, one of the running total and one of every balance
already written. It is [chapter 19](proofs.md)'s running maximum with a word for what is being kept.

### Any operation, once

The largest mark, the product of the marks and their sum are one loop with another operation in it, and so is what each of them means. [Chapter 19](proofs.md) named the operations a loop like this can take: a *monoid*, a
value and an operation that groups as one likes. `total` takes one, as any definition does, and is a function of the logic all the same:

<!-- file docs/book/code/induction/folds.oro -->
```oro
use io

set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }

fn total(m ∈ Monoid(Int), t ∈ Array(Int), n ∈ Nat) (Int) {
    if n == 0 { m.unit } else { m.op(total(m, t, n - 1), t[n - 1]) }
}

fn fold(m ∈ Monoid(Int), t ∈ Array(Int)) (r ∈ Int) ensure r == total(m, t, len(t)) {
    loop i = 0, a = m.unit invariant i <= len(t) && a == total(m, t, i) {
        i >= len(t) -> a
        else -> again(i + 1, m.op(a, t[i]))
    }
}

fn from(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) (Int) {
    if n == 0 { m.unit } else { m.op(from(m, t, k, n - 1), t[k + n - 1]) }
}

fn split(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) ()
    ensure total(m, t, k + n) == m.op(total(m, t, k), from(m, t, k, n))
{
    if n > 0 { split(m, t, k, n - 1) }
}

export fn main() {
    marks = array { 71, 100, 58, 93 }
    io.print_int(fold(record { unit : 0, op : fn(a, b) { a + b } }, marks))
    io.print_int(fold(record { unit : 1, op : fn(a, b) { a * b } }, marks))
}
```

<!-- run go docs/book/code/induction/folds.oro -->
```
322
38297400
```

`split` is the theorem worth having. The fold of a table is the operation of the folds of its two parts, wherever it is cut, so two workers may take a half each. It is proven once, of every monoid there is and
of those no one has thought of, by an induction whose step is the law of grouping.

Two papers lean on this theorem without stating it. In 2004 Jeffrey Dean and Sanjay Ghemawat
described *MapReduce*, the way Google folded more text than one machine holds on thousands of
machines: each machine folds its part, and the parts' answers are folded together. The paper asks
one thing of the operation where machines combine partial answers, that it be associative and
commutative. In 2009 Guy Steele told a conference of functional programmers that the fold from left
to right, the first loop they all learn, was "slightly harmful" for the same reason: it fixes an
order that an associative operation does not need, and a machine with many processors wants the
table cut. Both ask the programmer to see to the law. Here the law is the record's set, and the
cutting is a theorem a definition may use:

<!-- part docs/book/code/induction/halves.oro -->
```oro
// the fold of the first k
fn first(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat) (r ∈ Int) where k <= len(t) ensure r == total(m, t, k) {
    loop i = 0, a = m.unit invariant i <= k && a == total(m, t, i) {
        i >= k -> a
        else -> again(i + 1, m.op(a, t[i]))
    }
}

// the fold of the rest, from k on
fn rest(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat) (r ∈ Int) where k <= len(t) ensure r == from(m, t, k, len(t) - k) {
    loop i = 0, a = m.unit invariant i <= len(t) - k && a == from(m, t, k, i) {
        i >= len(t) - k -> a
        else -> again(i + 1, m.op(a, t[k + i]))
    }
}

// two workers, a half each, and their answers put together
fn halves(m ∈ Monoid(Int), t ∈ Array(Int)) (r ∈ Int) ensure r == total(m, t, len(t)) {
    k = len(t) / 2
    split(m, t, k, len(t) - k)
    m.op(first(m, t, k), rest(m, t, k))
}

export fn main() {
    marks = array { 71, 100, 58, 93 }
    io.print_int(halves(record { unit : 0, op : fn(a, b) { a + b } }, marks))
    io.print_int(halves(record { unit : 1, op : fn(a, b) { a * b } }, marks))
}
```

<!-- run go docs/book/code/induction/halves.oro -->
```
322
38297400
```

`first` and `rest` are the two workers, and each promises what it folded, in `total`'s and `from`'s
words. `halves` claims that their two answers, put together, are the fold of the whole table. The
line `split(m, t, k, len(t) - k)` is the theorem called at the cut, and it is the proof. Take the
line out, and the claim is what it would be in any other language, a hope:

<!-- gen go docs/book/code/induction/no-halves.oro -->
```
oro: halves, line 47: the body does not establish its `ensure`, r == total(m, t, len(t))
```

Nothing here runs on two processors: the halves are folded one after the other. What is proven is
that they may be, for every monoid, and that is the part the two papers left to the programmer.

The two parts keep their order, and a claim that forgets it says too much:

<!-- part docs/book/code/induction/no-swap.oro -->
```oro
    ensure total(m, t, k + n) == m.op(from(m, t, k, n), total(m, t, k))
```

<!-- gen go docs/book/code/induction/no-swap.oro -->
```
oro: split, line 25: the body does not establish its `ensure`, total(m, t, k + n) == m.op(from(m, t, k, n), total(m, t, k))
```

Of a sum it would be true. Putting one text after another is a monoid too, and there the second half
first is another text. A law that not every monoid has is no law of a monoid.

### The grid

[Chapter 14](tables.md) laid a grid out as one table, row after row: cell (row, col) is at position
`row * width + col`, and the program *tested* that this is inside. Surely it must be, if the table has
`height * width` cells, `row` is below `height` and `col` below `width`. It must, and it needs no
induction:

<!-- file docs/book/code/induction/grid.oro -->
```oro
export fn cell(grid ∈ Array(0..255), height ∈ 1..1000, width ∈ 1..1000, row ∈ 0..999, col ∈ 0..999) (Int)
    where len(grid) == height * width && row < height && col < width
{
    grid[row * width + col]
}
```

<!-- gen go docs/book/code/induction/grid.oro -->
```go
func InductionCell(v0 []byte, v1 int, v2 int, v3 int, v4 int) int {
    _ = v1
    return int(v0[((v3 * v2) + v4)])
}
```

The reason is that *more rows are at least as many cells*. `row + 1 <= height` is a fact and
`0 <= width` is another, and two facts may be multiplied: (row + 1)·width is at most height·width, the
number of cells. And `row * width + col` is below (row + 1)·width because `col < width`. The compiler
multiplies so where two products **share a factor**, as `row * width` and `height * width` do, and
where they do not it does not guess:

<!-- file docs/book/code/induction/no-squares.oro -->
```oro
export fn area(a ∈ 0..1000, b ∈ 0..1000) (Int) where a <= b {
    assert a * a <= b * b
    b * b - a * a
}
```

<!-- gen go docs/book/code/induction/no-squares.oro -->
```
oro: area, line 2: an `assert` does not follow at its point: a * a <= b * b
  known: 0 <= a, a <= 1000, 0 <= b, b <= 1000, a <= b
```

A square on the longer side is the larger one, and the compiler has been told that a ≤ b. But `a * a` and
`b * b` have no factor in common. Say the one that stands between them, which has one in common with each:

<!-- file docs/book/code/induction/squares.oro -->
```oro
export fn area(a ∈ 0..1000, b ∈ 0..1000) (Int) where a <= b {
    assert a * a <= a * b
    assert a * a <= b * b
    b * b - a * a
}
```

<!-- gen go docs/book/code/induction/squares.oro -->
```go
func InductionArea(v0 int, v1 int) int {
    return ((v1 * v1) - (v0 * v0))
}
```

So the first row of [§19.9](proofs.md#the-edge-of-the-method)'s table of walls has a door in it: a step in the middle. An induction is for what
no number of such steps reaches, as every sum of [§20.3](#the-sum-of-a-table) was.

---

## 20.4 A power, quickly

To raise x to the 100th, multiply a hundred times:

<!-- file docs/book/code/induction/power.oro -->
```oro
use io

fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }

fn powers(x ∈ Int, a ∈ Nat, b ∈ Nat) () ensure pow(x, a + b) == pow(x, a) * pow(x, b) {
    if b > 0 { assert powers(x, a, b - 1) }
}

fn power(x ∈ Int, n ∈ 0..1000) (r ∈ Int) ensure r == pow(x, n) {
    loop i = 0, r = 1 invariant 0 <= i && i <= n && r == pow(x, i) {
        i >= n -> r
        else -> again(i + 1, r * x)
    }
}

export fn main() { io.print_int(power(3, 100)) }
```

<!-- run go docs/book/code/induction/power.oro -->
```
515377520732011331036461129765621272702107522001
```

(`powers` is the law of exponents from school, x^(a+b) = x^a · x^b. Nothing here uses it. It is in the
file because it is one line.)

There is a better way. x¹⁰⁰ is (x²)⁵⁰, which is (x⁴)²⁵, which is x⁴ · (x⁸)¹². Each step halves what is
left, so a hundred multiplications become ten. The rule is in Pingala's treatise on Sanskrit verse,
written before 200 BC, for counting the metres a line of n syllables can have. It is used today in
most web connections, with exponents of hundreds of digits, where a multiplication per unit would not
finish before the sun does.

It is also easy to get subtly wrong, and nothing in it looks like `pow`. The variable `b` is a base
that keeps changing, `k` an exponent that halves, `r` a product of a few odd-looking pieces. What stays
true is one equation: **what is done, times what is left, is the answer.**

<!-- file docs/book/code/induction/no-fast.oro -->
```oro
use io

fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }

fn power(x ∈ Int, n ∈ 0..1000) (r ∈ Int) ensure r == pow(x, n) {
    loop b = x, k = n, r = 1 invariant 0 <= k && r * pow(b, k) == pow(x, n) {
        k <= 0 -> r
        k % 2 == 0 -> again(b * b, k / 2, r)
        else -> again(b * b, k / 2, r * b)
    }
}

export fn main() { io.print_int(power(3, 100)) }
```

<!-- gen go docs/book/code/induction/no-fast.oro -->
```
oro: power, line 6: a loop's invariant does not hold at every iteration: it is not kept by every `again`, 0 <= k && r * pow(b, k) == pow(x, n)
  known: 2 < b, 0 < r, 0 < k, k <= 100
```

The invariant is right and the program is right. What is missing is the idea the method rests on, that
x to the 2k is x·x to the k. `pow` takes one step at a time and the loop takes k steps at once, so
somebody must say that they meet, and it takes an induction to say it:

<!-- file docs/book/code/induction/fast.oro -->
```oro
use io

fn pow(x ∈ Int, n ∈ Nat) (Int) { if n == 0 { 1 } else { pow(x, n - 1) * x } }

// x to the 2k is x times x, to the k
fn halves(x ∈ Int, k ∈ Nat) () ensure pow(x, 2 * k) == pow(x * x, k) {
    if k > 0 { assert halves(x, k - 1) }
}

fn power(x ∈ Int, n ∈ 0..1000) (r ∈ Int) ensure r == pow(x, n) {
    loop b = x, k = n, r = 1 invariant 0 <= k && r * pow(b, k) == pow(x, n) {
        k <= 0 -> r
        k % 2 == 0 -> { assert halves(b, k / 2); again(b * b, k / 2, r) }
        else -> { assert halves(b, k / 2); again(b * b, k / 2, r * b) }
    }
}

export fn main() { io.print_int(power(3, 100)) }
```

<!-- run go docs/book/code/induction/fast.oro -->
```
515377520732011331036461129765621272702107522001
```

An `assert` may stand in an arm before its `again`, as here: the step is proven and then the loop goes
round. This is how most real proofs look. You write the invariant, it is refused, you ask
*which idea of mine does the compiler not know*, and you write that idea down as a theorem. The
loop computes what it computed before. What changed is what is known about it.

`examples/logic/horner.oro` does the same for a polynomial: what it means, with a power in every term,
and Horner's rule for computing it, with none.

---

## 20.5 What a sort promises

[Chapter 15](state.md) sorted a table, and [chapter 19](proofs.md) proved that a merge gives a table in order. "In order" is not
enough. Here is a sorting function whose answer is always in order:

<!-- file docs/book/code/induction/no-lost.oro -->
```oro
use sort

fn firsts(t ∈ Array(0..9)) (r ∈ Array(Int))
    ensure len(r) == len(t) && (∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x))
{
    alloc(array { t[0] : _ ∈ 0..len(t) - 1 })
}

export fn main() (Int) { 0 }
```

It answers its first element, over and over. The table is sorted, has the right length, and every
element in it came from `t`. What is wrong is that the others are *gone*. A sort must give back the same
elements, each as many times as it was there, in another order. The library has the word for that:
`sort.count(t, n, x)`, how many of the first n elements of t are x. It calls itself, so it is spoken of
and never run:

<!-- part lib/sort.oro -->
```oro
pub fn count(S, t ∈ Array(S), n ∈ Nat, x ∈ S) (Int) { if n == 0 { 0 } else { count(S, t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }
```

`S` is the set the table is of ([§14.6](tables.md#functions-over-tables)), and a call leaves it out: `sort.count(r, len(r), x)` is of the integers, because `r` is.

The impostor does not keep the count:

<!-- gen go docs/book/code/induction/no-lost.oro -->
```
oro: firsts, line 6: the body does not establish its `ensure`, ∀ x ∈ Int : sort.count(r, len(r), x) == sort.count(t, len(t), x)
```

`sort.by` does. Its header is the whole of what a sort is, and it has been proven once, for every table
and every order:

<!-- part lib/sort.oro -->
```oro
pub fn by(S, t ∈ Array(S), c ∈ order.Preorder(elems(t))) (r ∈ Array(S))
    ensure len(r) == len(t) && (∀ p ∈ 0..len(r) - 1 : r[p] ∈ elems(t)) && (∀ x ∈ S : count(S, r, len(r), x) == count(S, t, len(t), x)) &&
        (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ c(r[p], r[q]) <= 0)
```

Four promises: as long as `t`, made of `t`'s elements, each as often as in `t`, and in `c`'s order.
`elems(t)` is the set of t's elements, and it is what `c` is asked to order: not every element of S, only
those that are there. So the function you give must *be* an order of them ([§19.8](proofs.md#naming-a-set-of-functions)), and one that is not is
refused where you call:

<!-- file docs/book/code/induction/no-order.oro -->
```oro
use io
use sort

export fn main() {
    r = sort.by(array { 503, 87, 512 }, fn(u, v) { u - v + 1 })
    io.print_int(r[0])
}
```

<!-- gen go docs/book/code/induction/no-order.oro -->
```
oro: main, line 5: sort.by(Int)'s `where` is false at a call: sort.by(Int) requires ∀ u ∈ elems(t) : ∀ v ∈ elems(t) : c(u, v) == 0 - c(v, u), which does not hold
```

`u - v + 1` says that 503 comes after itself. Given such a comparison, sorts in other languages
answer in some order or other, and a few read outside the table. C's `qsort` leaves what happens
undefined. Java's may stop with *Comparison method violates its general contract!*, if it
happens to notice.

### Using the promise

A promise is worth what it lets the caller prove. [Chapter 19](proofs.md)'s `least` asks for a table in order and
answers its first element. Sort a table first, the wrong way round:

<!-- file docs/book/code/induction/no-unsorted.oro -->
```oro
use sort

fn least(a ∈ Array(0..1000)) (r ∈ Int)
    where len(a) >= 1 && (∀ i ∈ 0..len(a)-1 : ∀ j ∈ 0..len(a)-1 : i <= j ⇒ a[i] <= a[j])
    ensure ∀ k ∈ 0..len(a)-1 : r <= a[k]
{
    a[0]
}

export fn lowest(t ∈ Array(0..1000)) (Int) where len(t) >= 1 {
    least(sort.by(t, fn(u, v) { v - u }))
}
```

<!-- gen go docs/book/code/induction/no-unsorted.oro -->
```
oro: lowest, line 11: least requires ∀ i ∈ 0..len(a) - 1 : ∀ j ∈ 0..len(a) - 1 : i <= j ⇒ a(i) <= a(j), which does not follow here
  known: 0 < len(t)
  false at: len(t) = 2
```

`v - u` puts the greatest first. With `fn(u, v) { u - v }` it compiles. The compiler has connected the
two headers, the sort's `ensure` and `least`'s `where`, through the comparison you wrote between them.
`examples/logic/lookup.oro` goes one further, and gives the sorted table to [chapter 19](proofs.md)'s binary search:
a search that answers wrongly on an unsorted table cannot be given one.

Counting answers questions by itself, too. Two words are **anagrams** when each letter is as often in
one as in the other, *listen* and *silent*. The program in `examples/logic/anagram.oro` sorts the letters of
both and compares, and what it promises is the definition:

<!-- part examples/logic/anagram.oro -->
```oro
fn anagrams(a ∈ Array(0..255), b ∈ Array(0..255)) (r ∈ Bool)
    ensure r ⇒ len(a) == len(b) && (∀ x ∈ Int : sort.count(a, len(a), x) == sort.count(b, len(b), x))
```

Its proof uses one theorem of the library, `sort.alike`: two tables with the same elements in the same
places hold each x as often.

### Ties

[Chapter 15](state.md)'s sort by the last digit kept 41 before 31, because it came first, and called that **stable**.
The order calls the two equal, so "in order" says nothing of which comes first, and `sort.by`'s header
does not either. When you need it promised, ask for the *positions*:

<!-- file docs/book/code/induction/places.oro -->
```oro
use io
use sort

export fn main() {
    people = array { "Ada", "Bob", "Cleo", "Dan", "Eve" }
    ages   = array { 36, 41, 36, 29, 41 }
    p = sort.places(ages, fn(u, v) { u - v })
    loop i = 0 {
        i >= len(p) -> ()
        else -> { io.print_line(people[p[i]] ++ " " ++ decimal(ages[p[i]])); again(i + 1) }
    }
}
```

<!-- run go docs/book/code/induction/places.oro -->
```
Dan 29
Ada 36
Cleo 36
Bob 41
Eve 41
```

`sort.places(t, c)` answers where each element of the sorted table *was*: the youngest is at position 3,
the next at 0. So it can order one table by another, as here, names by ages. And its `ensure` says that
of two elements the order calls equal, the one that stood first stands first: Ada before Cleo, Bob
before Eve. Positions have no ties, so for them there is nothing left unsaid.

---

## 20.6 A machine that never compares

The 1890 census of the United States was counted by Herman Hollerith's machines, from holes in cards,
and the sorters that grew out of them were in offices for the next seventy years. A sorter looks at *one
column* of each card and drops the card into one of ten pockets, by the digit punched there. To sort a
deck by a three-digit number you run it through three times. And you start with the **last** digit.

That seems backwards. After the first run the deck is in order by its units, and the second run, by
tens, scatters it again. Here are twenty numbers, as dealt, and after the first, second and third run:

<!-- run go examples/logic/cards.oro -->
```
0 389 778 167 556 945 334 723 112 501 890 279 668 57 446 835 224 613 2 391
0 890 501 391 112 2 723 613 334 224 945 835 556 446 167 57 778 668 389 279
0 501 2 112 613 723 224 334 835 945 446 556 57 167 668 778 279 389 890 391
0 2 57 112 167 224 279 334 389 391 446 501 556 613 668 723 778 835 890 945
```

It works because of ties. In the second run, 613 and 112 and 2 are dropped by their tens, and any two
cards that fall in the same pocket keep the order they came in, which was the order of their units. So
within a pocket they are sorted already. After the last run the hundreds are in order, and within one
hundred the tens, and within one ten the units, and that is what it means to be sorted.

The argument is an induction on the runs, and the program states one run as a function. `d` is the digit
a run looks at, `k` is whatever the deck was already in order by:

<!-- part examples/logic/cards.oro -->
```oro
// one run: a deck in order by k comes out in order by (d, k), the same cards
fn run(a ∈ Array(0..999), d ∈ fn(x ∈ 0..999) (0..9) pure, k ∈ fn(x ∈ 0..999) (0..999) pure) (r ∈ Array(0..999))
    where ∀ p ∈ 0..len(a) - 1 : ∀ q ∈ 0..len(a) - 1 : p <= q ⇒ k(a[p]) <= k(a[q])
    ensure len(r) == len(a) &&
        (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ d(r[p]) < d(r[q]) || d(r[p]) == d(r[q]) && k(r[p]) <= k(r[q])) &&
        (∀ x ∈ 0..999 : sort.count(r, len(r), x) == sort.count(a, len(a), x))
```

*In order by d, ties in order by k, and the same cards.* Then the sort is three calls, and each call's
promise is the next one's premise:

<!-- part examples/logic/cards.oro -->
```oro
fn sorted(a ∈ Array(0..999)) (r ∈ Array(0..999))
    ensure len(r) == len(a) && (∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ r[p] <= r[q]) &&
        (∀ x ∈ 0..999 : sort.count(r, len(r), x) == sort.count(a, len(a), x))
{
    ones = run(a, fn(x) { x % 10 }, fn(x) { 0 })
    tens = run(ones, fn(x) { x / 10 % 10 }, fn(x) { x % 10 })
    assert ∀ p ∈ 0..len(tens) - 1 : tens[p] % 100 == tens[p] / 10 % 10 * 10 + tens[p] % 10
    all = run(tens, fn(x) { x / 100 }, fn(x) { x % 100 })
    assert ∀ p ∈ 0..len(all) - 1 : all[p] == all[p] / 100 * 100 + all[p] % 100
    all
}
```

The two assertions are arithmetic, that a number is its digits. Run the columns in the other order and
the second call is refused: the deck is not in order by what it claims. The whole program, with the
four theorems `run` needs, is [cards.oro](../../examples/logic/cards.oro).

---

## 20.7 The sieve, with nothing to trust

[Chapter 15](state.md) crossed out multiples to find the primes, and gave two reasons in prose. Crossing out may
start at i·i, "because the smaller multiples were crossed out when 2, 3, … had their turn". And the whole
thing may stop once i·i passes n. Both are true. Both are exactly the kind of sentence that is
written in a comment, believed, and one day found wrong by one.

[eratosthenes.oro](../../examples/logic/eratosthenes.oro) is the sieve with every such sentence proven. It is
the longest proof in this book, and you can read it now. First, what does "k divides n" mean, to
something that only knows recursion? Take k away as often as you can, and see what is left:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn left(n ∈ Nat, k ∈ 1..) (Int) { if n < k { n } else { left(n - k, k) } }
fn many(n ∈ Nat, k ∈ 1..) (Int) { if n < k { 0 } else { many(n - k, k) + 1 } }

// 1 where nothing in 2..k divides n, and 0 where something does: n is prime where clean(n, n - 1) is 1
fn clean(n ∈ Nat, k ∈ Nat) (Int) { if k < 2 { 1 } else if left(n, k) == 0 { 0 } else { clean(n, k - 1) } }
```

`k` divides `n` where `left(n, k)` is 0. A number is prime where nothing from 2 up to one below it
divides it, `clean(n, n - 1) == 1`. (`clean` could answer true and false, as [§20.2](#saying-what-a-thing-is)'s `sorted` does. It answers 1
and 0 because those are the numbers the sieve's table holds, so the claim below is a plain equality.) Nothing
here is efficient, and nothing has to be. It is the definition, as short as it can be made, because
the definition is the one part nobody can check for you.

The promise is then one line. `t[i]` is 1 exactly where i is prime:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn sieve(n ∈ 2..10000000) (t ∈ Array(0..1)) ensure len(t) == n && (∀ i ∈ 2..n - 1 : t[i] == clean(i, i - 1))
```

Between the two are nineteen theorems, half of them one line. Some are what a child knows and a machine
must be told, such as *what divides a divisor of n divides n*:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn through(n ∈ Nat, k ∈ 1.., q ∈ 1..) () where left(n, k) == 0 && left(k, q) == 0 ensure left(n, q) == 0
{
    if n >= k { assert less(n, k); assert through(n - k, k, q); assert sum(n - k, k, q) }
}
```

And this is the sentence about i·i. A multiple of p below p·p has another factor, and that factor
is below p, so the number was crossed out on an earlier turn:

<!-- part examples/logic/eratosthenes.oro -->
```oro
fn small(i ∈ 2.., p ∈ 2.., k ∈ 1..) () where i < p * p && k < i && p <= k && left(i, k) == 0 ensure clean(i, p - 1) == 0
{
    if clean(i, p - 1) == 1 {
        assert other(i, k)
        assert whole(i, k)
        assert least(many(i, k), k)
        assert most(many(i, k), k, p)
        assert below(i, p - 1, many(i, k))
    } else { assert bit(i, p - 1) }
}
```

Two things in it are new. The `if` asks a question no program could, whether `clean(i, p - 1)` is 1,
and `clean` is never run. In a proof nothing is run, so this is not a test. It is a **proof by
cases**: suppose it is 1, and the five steps end in a contradiction; suppose it is not, and it is 0.
Each case owes the conclusion at its end. And the theorems in the first case are used *at* `many(i, k)`,
the other factor itself, which no variable holds.

The program at the bottom is [chapter 15](state.md)'s, two loops and a store:

<!-- run go examples/logic/eratosthenes.oro -->
```
2 3 5 7 11 13 17 19 23 29 31 37 41 43 47 53 59 61 67 71 73 79 83 89 97
78498
```

There are 78,498 primes below a million. That number can be looked up. What cannot be looked up, and
is now known, is that the program would be right for any bound you gave it.

---

## 20.8 What a proof may not do

**It must end.** A loop that never ends makes every claim after it true, since nothing comes after it. In a
program that is harmless: the program hangs, and the false claim is never reached. A proof is not run, so
there is nothing to hang, and the false claim would be believed. Each loop in a proof, and in anything a
proof calls, must be *proven* to stop:

<!-- file docs/book/code/induction/no-loop.oro -->
```oro
fn spin(n ∈ Int) (r ∈ Int) ensure n < r - 1000 && r <= 100 {
    loop i = 0, h = 0 invariant i == 2 * h && 0 <= h && h <= 50 {
        i % 2 == 1 -> i
        h >= 50 -> again(0, 0)
        else -> again(i + 2, h + 1)
    }
}

fn negative(n ∈ Int) () ensure n < 0 {
    x = spin(n)
    assert x <= 100 && n < x - 1000
}

export fn at(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) == 10 {
    assert negative(n)
    t[n + 50]
}
```

<!-- gen go docs/book/code/induction/no-loop.oro -->
```
oro: negative: a loop in a proof is not proven to end, and a proof is never run: what is known after a loop is so only where it has an end (ADR 0230)
```

`spin` waits for an even number to be odd. It never answers, so its `ensure` can say what it likes of the
answer. Through it, `negative` proves that every integer is below 0, and `at` would read
position 59 of a table of 10. The compiler accepted such a program once, for part of a day in
December 2026, until somebody asked what a proof that never ends had proven.

**It must do nothing.** A proof prints nothing and writes nothing, and an `abandon` in it proves nothing.
Stopping is how a program avoids a case; a proof that stopped would have avoided it without saying so.
A function with a theorem's header whose steps *do* something, print a line say, is no proof. It is an
ordinary function: it runs where it is called, its `ensure` is proven of it as of any other, and it may
not call itself.

**It is not a value.** A theorem used where a number is wanted is refused:

<!-- file docs/book/code/induction/no-value.oro -->
```oro
fn fine(n ∈ Nat) () ensure n + 1 > n { }

export fn f(n ∈ 0..9) (Int) { fine(n) }
```

<!-- gen go docs/book/code/induction/no-value.oro -->
```
oro: f: its header says it answers Int, and its body answers nothing, ()
```

**And there are no axioms.** A theorem with no proof is refused, so there is no way to write "trust me" in
a program. What is believed without proof comes from one place only, the host's own functions, and that
is [chapter 24](targets.md).

---

## 20.9 What other languages do

| | a function only proofs use | a theorem | who finds the steps |
|---|---|---|---|
| Oroboros | a `fn` that calls itself | a `fn` that answers `()` and has an `ensure` | you, and the compiler fills in the arithmetic |
| Dafny | `ghost function` | `lemma` | you, and a solver fills in what it can |
| Coq, Lean, Agda | any function | a theorem, proven by a term or tactics | you, every step checked by a small kernel |
| SPARK | a ghost function | a ghost procedure | you, and several solvers |
| C, Go, Java | a comment | a comment | nobody |

Dafny (Rustan Leino, 2009) is the nearest, and a reader of it will find this chapter familiar. Dafny has a
word for each column. Here both are `fn`, and what a definition is can be read off it: one that calls itself is
never run, and one that answers `()` has nothing to run for. The other difference is what fills the gaps. Dafny hands them to a general solver, which can do more and may, on another day or
another version, do less. Here the steps between two `assert`s are linear arithmetic, a table's reads, a
definition's equation and multiplying out, always the same way. You may have to write more steps. Once it is
proven it stays proven.

In the last row the theorem is there too. Every loop anyone has ever trusted had an invariant, and every
recursive definition a meaning. They were in somebody's head.

---

## What to remember

- **`fn L(x ∈ S) () where φ ensure ψ { steps }`** is a theorem: for every x, if φ then ψ. It is proven
  once, used or not. What makes it one is its shape: every parameter's set, the result `()`, an `ensure`,
  and steps that do nothing.
- **`assert L(e)` uses it**, and so does `L(e)` alone: the premise is owed at `e`, and the conclusion is a
  fact from there.
- **A theorem may use itself at a smaller argument.** One parameter has a least value and falls at every
  mention. That is induction. The case where nothing is smaller must hold by itself.
- **`fn f(x ∈ S) (Int) { e }`, where `e` calls `f`**, is a function of the logic, and so is one in `(Bool)`. It names what a thing
  *is*, by an equation that mentions itself at something smaller. It is never run, and stands only in claims.
- **Its header may say the set of its values**, `(0..n)` for a count among the first n. The set is proven once, by the same
  induction, and known at every use.
- **An invariant that says `s == f(i)`** ties a loop to its meaning. When it is refused and you
  believe it, the missing idea is a theorem.
- **While the invariant is not written, `-draft`** builds the program and names the claim it could
  not check. `-checked` cannot help: a function of the logic is never run.
- **A proof's last step may be a choice**, by any claim: a proof by cases.
- **`sort.by` promises** the same elements, each as often, in your order, and asks that it be one.
  **`sort.places`** promises the order of ties as well.
- **A proof must end and must do nothing**, and leaves nothing in the program.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **A function of the logic whose values are tables, or anything but numbers, truths and texts.**
- **Two functions of the logic that use each other**, and an induction in which several parameters fall
  together.
- **A choice before a proof's end.** The cases of a proof are its last step.

The decisions behind the chapter, each with what was rejected: a function of the logic may take
a function ([ADR 0299](../decisions/0299-a-function-of-the-logic-may-take-a-function.md)); it says the set of its
values ([0320](../decisions/0320-a-function-of-the-logic-says-the-set-of-its-values.md)); a function of the logic is a name with its
equation, and a theorem a definition never run ([ADR 0230](../decisions/0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md),
which gave each a word of its own, `spec` and `lemma`); both are written `fn`, and the old words are refused
with the new spelling ([0268](../decisions/0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md));
what a sort asks of its comparison, and that a body is proven once
([0231](../decisions/0231-a-sort-owes-an-order-of-its-own-elements-and-a-body-is-proven-once.md)); that it gives
back its table's own elements ([0233](../decisions/0233-a-spec-has-a-frame-and-a-sort-promises-its-elements.md)); ties,
and the positions ([0236](../decisions/0236-a-stable-sort-is-a-sort-of-the-positions.md)); an equation speaks of its
header's sets only, and a proof may be by cases
([0237](../decisions/0237-a-specs-equation-is-of-its-sets-and-a-proof-may-be-by-cases.md)); no axioms in a program
([0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)); a draft, and
what it names ([0321](../decisions/0321-a-draft-runs-what-is-not-quickly-proven.md)). The rules and every
refusal are in [spec/claims.md](../spec/claims.md) §7 and §8.

MapReduce is Dean and Ghemawat, *MapReduce: Simplified Data Processing on Large Clusters*, OSDI 2004;
its section on the combiner function is where the operation is asked to be commutative and
associative. Steele's talk is *Organizing Functional Code for Parallel Execution; or, foldl and foldr
Considered Slightly Harmful*, ICFP 2009.

---

Next: [chapter 21](every-set.md), A function for every set. One function that writes out a value of any set, made while compiling.

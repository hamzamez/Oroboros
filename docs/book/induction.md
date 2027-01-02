# 52. Theorems with names

[Chapter 50](edge.md) ended at a wall. A table in which *each element is at most the next* has
a first element that is at most its last. Anybody can see it. The compiler refused it, and said
why: the reason is a chain, `a[0] <= a[1] <= a[2] <= …`, with as many links as the table is long,
and no fixed number of facts makes a chain of every length.

Mathematics met the same wall, and has a tool for it. In 1575 Francesco Maurolico, an abbot and
astronomer in Sicily, printed a book of arithmetic in which he added up the odd numbers: 1 is 1,
1 + 3 is 4, 1 + 3 + 5 is 9, 1 + 3 + 5 + 7 is 16. The sums are the squares. He did not stop at
noticing. He showed that *if* it is so as far as one odd number, *then* it is so as far as the next,
and it is so at the start. Blaise Pascal, eighty years later, said plainly what such an argument
is worth: the statement has infinitely many cases, and two lines prove them all.

You have used it already. A loop's `invariant` ([chapter 44](claims.md)) is proven by those two lines: true on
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
docs/book/induction.md` re-runs every block.


## 52.1 A theorem with a name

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

`ends` is [chapter 46](proofs.md)'s function, refused there and accepted here. What changed is one line in it,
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

(`odds`, on the first line, is [§52.2](#saying-what-a-thing-is)'s. The theorem claims one too many, and is false.) The message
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

## 52.2 Saying what a thing is

What did the abbot prove? That the sum of the first n odd numbers is n². To state it you need a
word for "the sum of the first n odd numbers", and no formula of [chapter 46](proofs.md) is one: it is a sum of n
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
[chapter 28](staging.md) said a function may not do. That is still so for a function that runs. One that calls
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
which is n². [Chapter 46](proofs.md) said a product of two unknowns is outside the method, and it is, but
*multiplying out* is not: the compiler writes every product of sums as a sum of products, the way you
would on paper, and compares what is left.

### The loop and its meaning

`add_odds` is the program, and the interesting line is its invariant: `s == odds(k)`. It says what the
loop has computed so far, in words that are not the loop's. The two halves of [chapter 44](claims.md)'s proof are
then small. On entry, `s` is 0 and `odds(0)` is 0. One turn adds `2 * k + 1`, which is the equation of
`odds` at `k + 1`. And on the way out `k` is n, so `s` is `odds(n)`, and the theorem, used on that arm,
makes it `n * n`.

Three functions say the same thing in three ways: `odds` says what is meant, the loop in `add_odds` says how
it is computed, and `square` says what it comes to. They are checked against each other once. Both calls
here are known while compiling, so the loop is run there, as [chapter 9](loop.md)'s loops over known values are,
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
word for a property that no formula of [chapter 46](proofs.md) could spell out step by step. "The first n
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
  known: 0 < len(t), 0 <= c, c <= 1000000
```

The compiler took the largest `c` its set allows, multiplied by 100, and stopped. It knows that
`c` is `passes(t, len(t))`, and it knows the equation of `passes`. What it does not know is what
you see at once: nobody counts more passes than there are marks. That is a fact about every n,
so it is an induction, and [§52.1](#a-theorem-with-a-name)'s way is to write it as a theorem and name it here, and again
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

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#induction). What other languages do about it is in [Coming from another language](languages.md#induction).

Next: [chapter 53](sums.md), The sum of a table.

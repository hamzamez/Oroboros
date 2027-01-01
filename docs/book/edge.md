# 50. The edge of the method

Every method has a place where it stops. This chapter finds the place where the compiler's does:
what it cannot prove, what it means that it is sound and not complete, and what a proof costs.

The examples are in [code/claims/](code/claims/). `go run docs/book/check.go docs/book/edge.md` re-runs every block.

## 50.1 The edge of the method

[Chapter 44](claims.md)'s two methods, intervals and facts, and this chapter's formulas over them, are
strong on one kind of statement: sums of unknowns, each multiplied by a constant, compared with
`<=`, `<`, `==`. That is called **linear** arithmetic. Outside it
the compiler knows less than you do, and it is worth collecting, in one place, every wall
this book has walked into.

| the true thing | why it is not found | seen in |
|---|---|---|
| `a <= b` gives `a * a <= b * b` | a product of two unknowns is not linear, and these two share no factor | [chapter 52](induction.md) |
| `n < 0xD800 \|\| n > 0xDFFF` | an "or" in a fact is two cases | [chapter 8](text.md) |
| each `a[i] <= a[i+1]` gives `a[0] <= a[n-1]` | a chain of n steps: induction, not one instance | below, and [chapter 52](induction.md) |

One product is not on the list, and it shows how a wall is taken down:

<!-- file docs/book/code/claims/square.oro -->
```oro
export fn square(n ∈ -1000..1000) (r ∈ Int) ensure r >= 0 { n * n }
```

<!-- gen go docs/book/code/claims/square.oro -->
```go
func ClaimsSquare(v0 int) int {
    return (v0 * v0)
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
```oro
export fn product(x ∈ -1000..1000, y ∈ -1000..1000) (0..1000000) { x * y }
```

<!-- gen go docs/book/code/claims/no-product.oro -->
```
oro: product, line 1: the body does not establish 0 <= result && result <= 1000000; its result is [-1000000, 1000000]
```

which is right: `x * y` is −1000000 at x = 1000, y = −1000.

What the facts do know of products is how to multiply out. A product of sums is written as a sum of
products before anything is compared, so an identity of school algebra is proven as it stands:

<!-- file docs/book/code/claims/identity.oro -->
```oro
export fn gap(a ∈ 0..1000, b ∈ 0..1000) (r ∈ Int) ensure r == a * a - b * b {
    (a + b) * (a - b)
}
```

<!-- gen go docs/book/code/claims/identity.oro -->
```go
func ClaimsGap(v0 int, v1 int) int {
    return ((v0 + v1) * (v0 - v1))
}
```

A second law is stated the same way, and it was on the list until it was written down. [Chapter 5](integers.md)
said `mod` is the remainder that is *never negative*: for n ≥ 1, `x mod n` is in 0..n−1 whatever x
is. So a table of two is read at it, for an `n` on either side of zero:

<!-- file docs/book/code/claims/mod.oro -->
```oro
export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n mod 2] }
```

<!-- gen go docs/book/code/claims/mod.oro -->
```go
func ClaimsParity(v0 int, v1 []*big.Int) *big.Int {
    return v1[(v0 & 1)]
}
```

The other remainder takes the dividend's sign, so −1 % 2 is −1, and the same program with it is
refused, rightly:

<!-- file docs/book/code/claims/no-rem.oro -->
```oro
export fn parity(n ∈ -100..100, t ∈ Array(Int)) (Int) where len(t) == 2 { t[n % 2] }
```

<!-- gen go docs/book/code/claims/no-rem.oro -->
```
oro: parity, line 1: t[n % 2] is an indexing, and 0 <= n % 2 does not follow
  known: 0 <= n + 100, n <= 100
  false at: n = -1
```

"Not equal" is a harder fact than it looks, since it means "less *or* greater", two cases, and
the method of [§45.1](facts.md#the-second-method-facts) works with single inequalities. The compiler splits it for you:

<!-- file docs/book/code/claims/unequal.oro -->
```oro
export fn ratio(a ∈ 0..9, b ∈ 0..9) (Int) where a != b { 100 / (a - b) }
```

<!-- gen go docs/book/code/claims/unequal.oro -->
```
note: ratio: 2 of 2 integer operations bounded; 0 of 0 loop(s) proven terminating
```

The goal, `a - b != 0`, is the fact `a != b` moved across the equals sign, proven once for
`a < b` and once for `a > b`.

<!-- file docs/book/code/claims/no-steps.oro -->
```oro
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
oro: ends, line 7: the body does not establish its `ensure`, r
```

"Each element at most the next" is a true way to say *sorted*, and from it the first is at most
the last. But that takes one step per position, `a[0] <= a[1] <= … <= a[n-1]`, as many steps as
the table is long: an induction, and applying the `∀` at a few chosen positions never makes one.
The read `a[i+1]` is not at the `∀`'s own variable, which is exactly where the theorem above stops.
Say *sorted* the way [§48.1](table-claims.md#claims-about-a-table) does, every pair, and it is one step. Or make the induction yourself:
[chapter 52](induction.md) gives a proof a name and lets it use itself, and this very program is its first example.

Some of these are gaps that will close, as the square's and `mod`'s did, and some are yours to
close, with a proof of your own. But the wall as a whole is not an accident, and the next section is
why.

## 50.2 Sound, and not complete

Two words describe any checker.

It is **sound** if everything it accepts is true. It is **complete** if everything true is
accepted.

This compiler aims to be sound and makes no attempt to be complete. That is a choice, and
it is forced. In 1929 Mojżesz Presburger proved that statements of linear arithmetic over
the whole numbers, the kind in [§45.1](facts.md#the-second-method-facts), can *always* be decided: there is a procedure that
answers true or false for every one. Add multiplication of unknowns and the picture
changes completely. In 1970 Yuri Matiyasevich finished the proof that no procedure can
decide whether an equation in whole numbers with multiplication has a solution. And in 1953
Henry Rice had shown the general case: *every* interesting question about what a program
computes is undecidable. [Chapter 9](loop.md)'s halting problem was the first instance.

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
just saved you ([§45.1](facts.md#the-second-method-facts)'s `no-strict`, every off-by-one in [chapter 14](tables.md)). Sometimes the program
is right and the compiler is short of a fact or of a method. The `run at` line tells you which,
where there is one ([§45.1](facts.md#the-second-method-facts)): *false there* is a bug with its input attached, *it holds there* is a
gap, and *not decided there either* says the run could not tell. Here is that third one:

<!-- file docs/book/code/claims/no-ones.oro -->
```oro
use go/math/bits

// how many of n's binary digits are 1: never more than n itself
export fn ones(n ∈ 0..20) (Int) {
    k = bits.OnesCount64(n)
    assert k <= n
    k
}
```

<!-- gen go docs/book/code/claims/no-ones.oro -->
```
oro: ones, line 6: an `assert` does not follow at its point: k <= n
  known: 0 <= n, n <= 20
  false at: n = 0, for all that is known of `go/math/bits`.OnesCount64
  run at n = 0: not decided there either
```

The claim is true: a number has no more 1 digits than its own size. But `bits.OnesCount64` is Go's, and all the
compiler knows of its answer is the set its declaration gives, 0 to 64: that is what *for all that is known of* it
says. So 0 looks like a place where `k <= n` could
fail, and when the compiler goes to run the function at 0, it stops at the call it cannot make. It does not say
*false there*, which it has not shown, nor *it holds there*, which it has not seen.

You have three responses, and you have used the first two.

**Say more in a header.** Narrow a parameter's set, add a `where`. It costs nothing at run
time and makes the function's assumptions part of its interface. Most refusals end here.

**Test.** Write the condition as a guard: `if 0 <= k && k < len(t) { … } else { … }`. The
test runs, so it costs a comparison, and it makes the program say what happens when the
condition is false. [Chapter 9](loop.md)'s "a guard you are sure of" and [chapter 14](tables.md)'s binary search
are this. It is the right answer when the fact comes from outside, and an honest answer
when it is true but beyond the method.

**Have it checked while the program runs.** Build with the flag `-checked`, and every claim that is not
proven becomes a test at the place where it is stated. The program goes on if it is true and stops if
it is false. Here is a promise that the elements of a table are digits, and tables for which it is
true at first:

<!-- file docs/book/code/claims/no-small.oro -->
```oro
use io

fn first(t ∈ Array(0..255)) (0..9) where len(t) > 0 {
    assert ∀ i ∈ 0..len(t) - 1 : t[i] <= 9
    t[0]
}

export fn main() {
    loop n = 1 {
        n > 20 -> ()
        else -> { io.print_int(first(alloc(array { n * 3, n }))); again(n + 1) }
    }
}
```

<!-- gen go docs/book/code/claims/no-small.oro -->
```
oro: first, line 4: an `assert` does not follow at its point: ∀ i ∈ 0..len(t) - 1 : t(i) <= 9
  known: 2 < 3 * n, 3 * n <= 60
  false at: n = 4
```

<!-- run go docs/book/code/claims/no-small.oro -checked -->
```
3
6
9
panic: an `assert` is false: ∀ i ∈ 0..len(t) - 1 : t(i) <= 9
…
```

The `∀` has become a loop over the table. At n = 4 the first element is 12, and the program stops
*before* it uses it, with the sentence that was false. The compiler says how many claims it left
to be tested:

<!-- gen go docs/book/code/claims/no-small.oro -checked -->
```
note: main: 3 of 3 integer operations bounded; 2 of 2 loop(s) proven terminating
note: -checked: 1 claim(s) are checks, not proofs
```

An `assert`, a `where` at a call, a result's set, a position in a table, a divisor: whatever is stated
and not proven is tested, and whatever *is* proven costs nothing, flag or no flag. After a test the
claim is a fact, so what follows from it is proven and not tested again. Two kinds are refused all the same. One
is a claim the compiler knows to be false: there is nothing to wait for. The other is a claim that
no loop could finish testing:

<!-- file docs/book/code/claims/no-every.oro -->
```oro
export fn f(a ∈ 0..9, b ∈ 0..9) (Int) {
    assert ∀ k ∈ Int : k * a != k * b + 1
    a
}
```

<!-- gen go docs/book/code/claims/no-every.oro -checked -->
```
oro: f, line 2: an `assert` does not follow at its point: ∀ k ∈ Int : k * a != k * b + 1, and -checked cannot run it: it is of every integer, or of a set without end
```

Arithmetic is tested the same way. Where a value must be held in a word, as an argument of Go's own
function must, and the proof that it fits fails, the flag emits the host's own overflow check:

<!-- file docs/book/code/claims/no-add.oro -->
```oro
use go
use go/strconv

export fn sum_text(a ∈ go.Word, b ∈ go.Word) (String) { strconv.Itoa(a + b) }
```

<!-- gen go docs/book/code/claims/no-add.oro -->
```
oro: sum-text: 1 of 1 integer operation(s) cannot be proven to stay inside the word of target go, [-9223372036854775808, 9223372036854775807] and [0, 18446744073709551615]
  + [-18446744073709551616, 18446744073709551614] in a + b, line 4
```

<!-- gen go docs/book/code/claims/no-add.oro -checked -->
```go
	v2 := int(v0 + v1)
	if (((v2 ^ v0) & (v2 ^ v1)) < 0) {
		panic("int overflow")
	}
	return (strconv.Itoa(v2))
```

Two words may add to more than a word holds, and Go's `Itoa` takes a word, so without
the flag the function is refused. (The language's `decimal` takes any integer, and is not.) With it, the addition is done and then checked, and the program stops if it
wrapped. Go's `+` wraps, so the check is a fact about the wrapped sum: it left the word exactly when
its sign is unlike both operands' signs, `((s ^ a) & (s ^ b)) < 0`. That is
[chapter 23](failures.md)'s `expect`, supplied by the build line: the program still never computes a wrong
number, it has only traded a proof for a possible stop.

The order of those three is the order to try them in.

**And while you are still writing it, a draft.** A program half written has claims you will prove tomorrow, and one that
`-checked` cannot test refuses the whole of it today. `-draft` goes on: what is proven is proven, what can be
tested is tested, and what is left is *named*. The claim above, which no loop could finish:

<!-- gen go docs/book/code/claims/no-every.oro -draft -->
```
note: a draft: 0 claim(s) are run where they stand, 1 are not checked
note:   not checked: line 2: an `assert` does not follow at its point: ∀ k ∈ Int : k * a != k * b + 1: it is of every integer, or of a set without end
```

What is the harm in going on past a claim that may be false? None, if nobody relies on it, and a draft sees to
that: *a claim not checked is not known*. Here `pick` asks, in a roundabout way, that `i` be a place of its table, and
`main` calls it with an `i` that is not:

<!-- file docs/book/code/claims/no-yet.oro -->
```oro
use io

// the numbers past i are more than the places of t
fn pick(t ∈ Array(0..9), i ∈ Nat) (0..9) where ∀ k ∈ Nat : k >= len(t) ⇒ i < k { t[i] }

export fn main() {
    loop i = 0 {
        i > 5 -> ()
        else -> { io.print_int(pick(array { 4, 7, 1 }, i)); again(i + 1) }
    }
}
```

<!-- gen go docs/book/code/claims/no-yet.oro -draft -->
```
note: main: 1 of 1 integer operations bounded; 1 of 1 loop(s) proven terminating
note: a draft: 1 claim(s) are run where they stand, 1 are not checked
note:   not checked: line 9: pick requires ∀ k ∈ Nat : k >= len(t) ⇒ i < k, which does not follow here: it is of every integer, or of a set without end
```

<!-- run go docs/book/code/claims/no-yet.oro -draft -->
```
4
7
1
panic: array { 4, 7, 1 }[i] is an indexing, and (0 <= i && i < 3) is false here
…
```

Why is a claim *run* that nobody wrote? `t[i]` needed no test inside `pick`: its proof rested on the `where`. This call does not
keep the `where`, as far as anyone knows, so the proof is worth nothing here, and the index is tested instead. A draft
may stop. It never reads past the end of a table, and a claim seen to be false is refused as ever. When
every claim is proven, the draft is the program, the same code, and the flag can go.

### An answer that is easier to check than to find

Sometimes the test is the better tool, and not a retreat. A sudoku is a board of 81 cells, some
filled in, to be completed so that each digit from 1 to 9 stands in every row, every column and every
box of nine. Finding the answer is a search, with guesses taken back. Proving that the search is right
would take pages. But an *answer* is 81 digits, and whether they are right can be seen at a glance.
So state that, as a set:

<!-- part examples/table/certified.oro -->
```oro
set Board = set { b ∈ Array(0..9) : len(b) == 81 }
…
// every digit in every line
set Solved = set { b ∈ Board : ∀ n ∈ 0..26 : ∀ d ∈ 1..9 : ∃ k ∈ 0..8 : b[at(n, k)] == d }
```

*In each of the 27 lines, for each digit, there is a place that holds it.* (`at(n, k)` is the k-th cell of
the n-th line.) The solver's header says that what it gives back, if anything, is in that set:

<!-- part examples/table/certified.oro -->
```oro
fn solve(given ∈ Board) (r ∈ Option(Solved)) {
```

The compiler cannot prove it, and says so:

<!-- gen go examples/table/certified.oro -->
```
oro: solve, line 56: the body does not establish its `ensure`, result ∈ Option(set { b ∈ Array(0..9) : len(b) == 81 && (∀ n ∈ 0..26 : ∀ d ∈ 1..9 : ∃ k ∈ 0..8 : b(at(n, k)) == d) })
```

Built with `-checked` it runs, and the board is tested once, at the one place where `solve` gives it
out:

<!-- run go examples/table/certified.oro -checked -->
```
534678912
672195348
198342567
859761423
426853791
713924856
961537284
287419635
345286179
```

There may still be a bug in the search. If there is, the program stops instead of printing a wrong board, and
everything after `solve` takes a `Solved` for what it says. Such a program is said to **certify** its
answer. (That a program should check its own work, where checking is easier than working, was proposed by
Manuel Blum and Sampath Kannan in 1989.)

## 50.3 What it costs

Go back through the emitted code of this chapter and the last and look for the claims. `chain`'s three-part
`where` is one table read. `gap`'s claim on a binding is one subtraction. `third`'s header,
the call's obligation and `at`'s range are `v0[2]`. `twice`'s set is `v0 + v0`.

**A claim that is proven is erased.** It is used once, while compiling, and then it is
gone. The program that runs is the program you would have written in C with no checks at
all, and the difference is that someone checked.

The industry has changed its mind about that price more than once, and each time after a bill.
Intel paid 475 million dollars for the Pentium's division ([chapter 7](numbers.md)) and afterwards began proving
its processors' arithmetic correct instead of only testing it. The software that flies the Paris
Métro's driverless line 14, running since 1998, was developed with 27,000 proved lemmas and no
unit tests. A complete operating system kernel, seL4, was proved in 2009 to do what its
specification says, at a cost of about twenty person-years for under ten thousand lines of C.
Those are heroic efforts with specialist tools. The bet of this language is a modest one: that a
compiler can prove the small, common things, every index and every overflow, for everybody, with
no tool to learn.

That is the other half of [chapter 5](integers.md)'s bargain. A language that checks at run time (Go's
index checks, Java's exceptions) pays a little on every operation, forever, and still finds
the bug only when the bad input arrives, in production. A language that does not check (C)
pays nothing and finds the bug when an attacker does. Proof is the one arrangement that
costs nothing at run time and finds the bug before the program exists. What it costs is
this chapter: a compiler that sometimes needs to be told a thing you consider obvious.

## What to remember

- **The methods are for linear arithmetic.** Products of unknowns, quotients, `mod`, "not
  equal" and "or" are where true things get refused.
- **The compiler is sound and not complete.** "Does not follow" means "I could not show
  it". Then: say more in a header; or test, and say what happens otherwise; or build with
  `-checked`, and every claim not proven is tested where it stands. While a program is being written, `-draft`
  also goes on past a claim that no test can decide, names it, and takes it as known nowhere.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#proofs).

Next: [chapter 51](type-set.md), A type is a set.

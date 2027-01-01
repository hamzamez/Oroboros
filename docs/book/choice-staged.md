# 31. Choice, staged

Three bricks so far: a [function](fn.md), a [name](def.md) for one, and a
[place](modules.md) for the name. With those a program can only ever do one thing: the same
steps, whatever it is given. `fn(n) { h(n, n) }` does to 7 what it does to 8.

This chapter is the fourth brick: **doing one thing or another.** It is the smallest piece of data
there is, a value that is one of two, and the one thing you can do with such a value, which is
choose.

It is also where the book starts to teach a little computer science along the way. The ideas here
are old and they are everywhere: Boole's algebra of 1854, the conditional expression McCarthy
invented in 1960, and a trick the compiler does with a known condition that has had a name,
*partial evaluation*, since the 1970s.

The examples are in [code/choice/](code/choice/). Those about the *shape* of a choice run on the
`tutorial` target, as before, with `f`, `g`, `h` and `shout` standing for things we know nothing
about. Those that compare real integers are compiled for Go, and their headers say which integers
they take: `score ∈ 0..100` reads *score is one of 0 to 100*, and `p ∈ Bool` reads *p is true or
false*. [Chapter 5](integers.md) is about that notation; here it is only a label.
`go run docs/book/check.go docs/book/choice-staged.md` re-runs every block. Checked 2026-12-23.

---

## 31.1 Two values

<!-- file docs/book/code/choice/values.oro -->
```oro
export fn yes() { true }

export fn smaller() { 3 < 4 }

export fn larger() { 4 < 3 }

export fn unknown() { x() < y() }
```

<!-- oro tutorial docs/book/code/choice/values.oro -->
```oro
yes =
fn() { true }
smaller =
fn() { true }
larger =
fn() { false }
unknown =
fn() { x() < y() }
```

`true` and `false` are values, as `7` is a value. There are exactly two of them, and the set of
the two is called `Bool`, after George Boole. They are literals, as `7` is.

Where do they come from? Mostly from **comparisons**. `3 < 4` is not a statement that something
is so; it is an expression, with a value, and the value is `true`. The compiler worked two of
them out, since both sides were literals ([§28.3](fn.md#what-is-computed-and-what-waits)), and left the third for run time.

The comparisons on integers are `<`, `<=`, `>`, `>=`, `==` and `!=`.

## 31.2 `if` chooses

<!-- file docs/book/code/choice/if.oro -->
```oro
export fn taken() { if true { f(1) } else { g(1) } }

export fn not_taken() { if false { f(1) } else { g(1) } }

export fn computed() { if 3 < 4 { f(1) } else { g(1) } }

export fn waits(c) { if c { f(1) } else { g(1) } }

export fn waits_too() { if x() < y() { f(1) } else { g(1) } }
```

<!-- oro tutorial docs/book/code/choice/if.oro -->
```oro
taken =
fn() { f(1) }
not_taken =
fn() { g(1) }
computed =
fn() { f(1) }
waits =
fn(c) { if c { f(1) } else { g(1) } }
waits_too =
fn() { if x() < y() { f(1) } else { g(1) } }
```

`if c { a } else { b }` is `a` when `c` is `true` and `b` when it is `false`. Those are its two
rules, and they are all it is:

```
if true  { a } else { b }   ⟶   a
if false { a } else { b }   ⟶   b
```

Two things to see in the output.

- **When the condition is known, the `if` is gone**, and so is the branch not taken. `taken` is
  `f(1)`; there is no test in it and no `g`. In `computed` the comparison was worked out first,
  then the choice.
- **When it is not known, the `if` stays**, and it is what runs.

**An `if` is an expression.** It has a value, the value of whichever branch is chosen, and it can
stand anywhere a value can:

<!-- file docs/book/code/choice/shape.oro -->
```oro
export fn in_parentheses(c) { if (c) { 1 } else { 2 } }

export fn with_a_block(c) {
    if c {
        a = f(1)
        h(a, a)
    } else {
        0
    }
}

export fn as_an_operand(c) { 10 + (if c { 1 } else { 2 }) }

export fn as_an_argument(c) { h(if c { 1 } else { 2 }, 3) }
```

<!-- oro tutorial docs/book/code/choice/shape.oro -->
```oro
in_parentheses =
fn(c) { if c { 1 } else { 2 } }
with_a_block =
fn(c) { if c { a = f(1); h(a, a) } else { 0 } }
as_an_operand =
fn(c) { 10 + (if c { 1 } else { 2 }) }
as_an_argument =
fn(c) { h(if c { 1 } else { 2 }, 3) }
```

- The condition needs no parentheses, and may have them.
- A branch is a block ([§28.12](fn.md#a-block-is-a-function-applied)): it may bind names, and its value is its last expression.
- The braces are not optional, and there is no `c ? a : b`. `if` already is that:

<!-- file docs/book/code/choice/no-braces.oro.txt -->
```oro
export fn run(c) { if c 1 else 2 }
```

<!-- oro tutorial docs/book/code/choice/no-braces.oro.txt -->
```
oro: docs/book/code/choice/no-braces.oro.txt: line 1: "1" where "{" was expected
```

<!-- file docs/book/code/choice/no-ternary.oro.txt -->
```oro
export fn run(c) { c ? 1 : 2 }
```

<!-- oro tutorial docs/book/code/choice/no-ternary.oro.txt -->
```
oro: docs/book/code/choice/no-ternary.oro.txt: line 1: "?" starts no token
```

> **Statements and expressions.** Fortran's `IF` (1957) and C's `if` are *statements*: they do
> something, and have no value, which is why C needed a second conditional, `?:`, for use inside
> an expression. McCarthy's conditional *expression* (1960, for Lisp) has a value, so one form
> does both jobs. This language has no statements of that kind at all ([§28.12](fn.md#a-block-is-a-function-applied)), so its `if` is
> McCarthy's.

Because the braces are always there, one famous ambiguity cannot be written. In C,
`if (a) if (b) x(); else y();` leaves a reader to wonder which `if` the `else` belongs to, the
*dangling else*. Here each `else` follows the closing brace of its own `if`.

Optional braces have done worse than puzzle readers. In February 2014 Apple shipped a fix for the
code that checks a secure connection's signature on every iPhone and Mac. The function was a run
of checks, each in C's brace-less form:

```c
if ((err = SSLHashSHA1.update(&hashCtx, &signedParams)) != 0)
    goto fail;
    goto fail;
if ((err = SSLHashSHA1.final(&hashCtx, &hashOut)) != 0)
    goto fail;
```

The second `goto fail` is indented like the first and belongs to no `if`. It always runs, with
`err` still zero, which means *no error*; the checks below it, the one that verifies the signature
among them, were never reached. For about a year and a half anyone between a user and a server
could pass for the server. Nobody knows whether it was a merge gone wrong or a slip of the
editor. With required braces the duplicated line is inside the `if` or visibly outside it, and
either way a reader sees which.

## 31.3 Only a `Bool` chooses

In C, `if (n)` means *if n is not zero*. In Python and JavaScript an empty string, an empty list
and zero are all "falsy". Here a condition is a `Bool`, and nothing else is one:

<!-- file docs/book/code/choice/no-truthy.oro -->
```oro
export fn run(n ∈ 0..9) (Int) { if n { 1 } else { 0 } }
```

<!-- gen go docs/book/code/choice/no-truthy.oro -->
```
oro: run, line 1: in a condition: n is 0..9, but Bool is required here
```

<!-- file docs/book/code/choice/no-truthy-text.oro -->
```oro
export fn run(s ∈ String) (Int) { if s { 1 } else { 0 } }
```

<!-- gen go docs/book/code/choice/no-truthy-text.oro -->
```
oro: run, line 1: in a condition: s is String, but Bool is required here
```

Say what you mean: `if n != 0 { … }`. The rule costs four characters, and it removes a whole
family of bugs in which a value that *happened* to be zero or empty was read as "no". The family
is large. In Python, midnight was "falsy" until version 3.5, so `if start_time:` skipped
appointments at 00:00 and at no other minute of the day. In JavaScript `[] == ![]` is `true`, and
`if ("0")` takes the branch while `if (0)` and `if ("")` do not. Each of those rules was somebody's
convenience once.

**The two branches must be the same kind of thing**, since the `if` has one value and whoever
uses it must know what it is:

<!-- file docs/book/code/choice/no-mixed.oro -->
```oro
export fn run(c ∈ Bool) { if c { 1 } else { "two" } }
```

<!-- gen go docs/book/code/choice/no-mixed.oro -->
```
oro: run, line 1: the branches of a conditional are Int and String
```

## 31.4 `if` is not a function

[Chapter 29](def.md) built booleans out of functions: `yes(t, e)` gave back `t`, `no(t, e)` gave back `e`
([§29.10](def.md#everything-from-nothing)). So why is `if` part of the language? Could it not be a function of three arguments?

<!-- file docs/book/code/choice/lazy.oro -->
```oro
fn choose(c, a, b) { if c { a } else { b } }

export fn with_if(c) { if c { shout(1) } else { shout(2) } }

export fn with_a_function(c) { choose(c, shout(1), shout(2)) }

export fn pure_arguments(c) { choose(c, f(1), g(2)) }
```

<!-- oro tutorial docs/book/code/choice/lazy.oro -->
```oro
with_if =
fn(c) { if c { shout(1) } else { shout(2) } }
with_a_function =
fn(c) { a = shout(1); b = shout(2); if c { a } else { b } }
pure_arguments =
fn(c) { if c { f(1) } else { g(2) } }
```

`with_if` shouts once, `1` or `2`. `with_a_function` shouts **twice**, and then chooses between
the two answers. That is [§28.11](fn.md#how-often-is-an-argument-evaluated)'s rule: `shout(1)` and `shout(2)` were written as arguments, and an
argument with an effect is evaluated exactly once, where it was written.

> **An `if` evaluates only the branch it takes. A function evaluates all of its arguments.**

That is the whole reason `if` is not a function. A choice that performed both alternatives and
then picked one could not guard anything: `if b != 0 { a / b } else { 0 }` would divide by zero
before deciding not to. Every language in which arguments are evaluated before the call (which
is nearly all of them) needs its conditional to be special for this reason.

When the arguments have no effects, as in `pure_arguments`, the difference cannot be observed,
and the compiler moved each into its branch: neither is computed unless it is chosen.

## 31.5 And, or, not

Three operators combine `Bool`s, and each is an `if`:

| written | means | read |
|---|---|---|
| `p && q` | `if p { q } else { false }` | p and q |
| `p \|\| q` | `if p { true } else { q }` | p or q |
| `!p` | `if p { false } else { true }` | not p |

That is not a manner of speaking. Write them out as functions and the result is the same term:

<!-- file docs/book/code/choice/connectives.oro -->
```oro
fn and(p, q) { if p { q } else { false } }

fn or(p, q) { if p { true } else { q } }

fn not(p) { if p { false } else { true } }

export fn written_out(p ∈ Bool, q ∈ Bool, r ∈ Bool) { and(p, or(q, not(r))) }

export fn built_in(p ∈ Bool, q ∈ Bool, r ∈ Bool) { p && (q || !r) }
```

<!-- oro tutorial docs/book/code/choice/connectives.oro -->
```oro
written_out =
fn(p, q, r) { p && (q || !r) }
built_in =
fn(p, q, r) { p && (q || !r) }
```

A `Bool` that has been tested is known where the test has decided it: inside `p`'s arm `p` is true,
so `q || !p` is `q` there.

<!-- file docs/book/code/choice/decided.oro -->
```oro
export fn both(p ∈ Bool, q ∈ Bool) { p && (q || !p) }
```

<!-- oro tutorial docs/book/code/choice/decided.oro -->
```oro
both =
fn(p, q) { p && q }
```

The functions can take the connectives' own names because `&&`, `||` and `!` are not those names:
each is an `if`, written with a symbol, and a definition of `and` takes nothing from `&&`.

Since each is an `if`, and an `if` on a known condition takes its branch while compiling, the compiler can fill in the
**truth tables** itself:

<!-- file docs/book/code/choice/tables.oro -->
```oro
export fn and_tt() { true && true }

export fn and_tf() { true && false }

export fn and_ft() { false && true }

export fn and_ff() { false && false }

export fn or_tt() { true || true }

export fn or_tf() { true || false }

export fn or_ft() { false || true }

export fn or_ff() { false || false }

export fn not_t() { !true }

export fn not_f() { !false }
```

<!-- oro tutorial docs/book/code/choice/tables.oro -->
```oro
and_tt =
fn() { true }
and_tf =
fn() { false }
and_ft =
fn() { false }
and_ff =
fn() { false }
or_tt =
fn() { true }
or_tf =
fn() { true }
or_ft =
fn() { true }
or_ff =
fn() { false }
not_t =
fn() { false }
not_f =
fn() { true }
```

*And* is true only when both are; *or* is false only when both are. That table, and the laws that
follow from it, are **Boolean algebra**: Boole's discovery that reasoning with "and", "or" and
"not" is a kind of arithmetic on two values. A century later Shannon (1937) showed that switching
circuits obey the same algebra, which is why the thing computing this page is built of *and* and
*or* gates.

Some of its laws the compiler applies, because they are just what running an `if` gives:

<!-- file docs/book/code/choice/laws.oro -->
```oro
export fn and_true(c) { c && true }

export fn true_and(c) { true && c }

export fn and_false(c) { c && false }

export fn or_false(c) { c || false }

export fn or_true(c) { c || true }

export fn if_true_false(c) { if c { true } else { false } }

export fn if_false_true(c) { if c { false } else { true } }

export fn same_branches(c) { if c { f(1) } else { f(1) } }

export fn double_negation(c) { !!c }

export fn de_morgan_left(p, q) { !(p && q) }

export fn de_morgan_right(p, q) { !p || !q }
```

<!-- oro tutorial docs/book/code/choice/laws.oro -->
```oro
and_true =
fn(c) { c }
true_and =
fn(c) { c }
and_false =
fn(c) { false }
or_false =
fn(c) { c }
or_true =
fn(c) { true }
if_true_false =
fn(c) { c }
if_false_true =
fn(c) { !c }
same_branches =
fn(c) { f(1) }
double_negation =
fn(c) { !!c }
de_morgan_left =
fn(p, q) { !(p && q) }
de_morgan_right =
fn(p, q) { !p || !q }
```

- `c && true` is `c`; `c && false` is `false`; `c || false` is `c`; `c || true` is `true`.
- `if c { true } else { false }` is just `c`. Beginners write that `if` in every language; it
  says "if it is true then true, otherwise false".
- An `if` whose branches are the same is that branch: the test decided nothing.
- **`!!c` stayed `!!c`, and De Morgan's two sides stayed different.** `!(p && q)` and `!p || !q`
  are *equal*: they have the same truth table. But staging is not a search for equal things. It
  runs what can be run and writes the rest down as written. Nothing here is wrong; the host's
  compiler will tidy `!!c`, and you should write whichever side reads better.

`!` binds tightest, then `&&`, then `||`, as in C; parentheses say otherwise:

<!-- file docs/book/code/choice/precedence.oro -->
```oro
export fn and_first(p, q, r) { p || q && r }

export fn grouped(p, q, r) { (p || q) && r }

export fn not_first(p, q) { !p && q }

export fn not_grouped(p, q) { !(p && q) }
```

<!-- oro tutorial docs/book/code/choice/precedence.oro -->
```oro
and_first =
fn(p, q, r) { p || q && r }
grouped =
fn(p, q, r) { (p || q) && r }
not_first =
fn(p, q) { !p && q }
not_grouped =
fn(p, q) { !(p && q) }
```

The printer writes parentheses only where they are needed, so `and_first` came back without any:
`p || q && r` *is* `p || (q && r)`.

## 31.6 The right side waits

`p && q` is `if p { q } else { false }`, and an `if` evaluates only the branch it takes. So:

<!-- file docs/book/code/choice/shortcut.oro -->
```oro
export fn and_waits(c) { c && shout(1) < 2 }

export fn or_waits(c) { c || shout(1) < 2 }

export fn never_reached() { false && shout(1) < 2 }

export fn never_needed() { true || shout(1) < 2 }

fn both(p, q) { if p { q } else { false } }

export fn a_function_is_eager(c) { both(c, shout(1) < 2) }
```

<!-- oro tutorial docs/book/code/choice/shortcut.oro -->
```oro
and_waits =
fn(c) { c && shout(1) < 2 }
or_waits =
fn(c) { c || shout(1) < 2 }
never_reached =
fn() { false }
never_needed =
fn() { true }
a_function_is_eager =
fn(c) { q = shout(1) < 2; c && q }
```

**The right side of `&&` is evaluated only if the left is true; the right side of `||` only if
the left is false.** This is *short-circuit evaluation*, and it follows from the definition; it
is not an extra rule.

- In `never_reached` the `shout` is gone. That does not break [§28.11](fn.md#how-often-is-an-argument-evaluated)'s promise that an effect is
  never dropped. There the effect was an *argument*, which is evaluated. Here it is a *branch*
  that is not taken, which is not.
- `a_function_is_eager` is [§31.4](#if-is-not-a-function) again: pass the same thing to a function, and it is evaluated
  first, whatever `c` is.

Short-circuiting is not only about effects. It is how one test protects the next, and the
compiler understands that:

<!-- file docs/book/code/choice/guard.oro -->
```oro
export fn safe(a ∈ 0..100, b ∈ 0..100) (Bool) { b != 0 && a / b > 2 }
```

<!-- gen go docs/book/code/choice/guard.oro -->
```go
func ChoiceSafe(v0 int, v1 int) bool {
    return ((!(v1 == 0)) && ((v0 / v1) > 2))
}
```

The division is reached only where `b != 0` is true, so it cannot divide by zero, and the
compiler accepted it for that reason: `/` owes a divisor that is not zero wherever it is used
([§6.2](refusals.md#dividing-by-zero)). Turn the two halves round and it does not:

<!-- file docs/book/code/choice/no-guard.oro -->
```oro
export fn unsafe(a ∈ 0..100, b ∈ 0..100) (Bool) { a / b > 2 && b != 0 }
```

<!-- gen go docs/book/code/choice/no-guard.oro -->
```
oro: unsafe, line 1: `/` requires b != 0, which does not follow here
  known: 0 <= b, b <= 100
  false at: b = 0
  run at a = 0, b = 0: false there
```

The division comes first here, so nothing has been said of `b` yet, and the compiler has run the call
that shows it, `b = 0`.

`&&` is commutative in Boole's algebra: `p && q` and `q && p` have the same table. In a program
they are not the same, because the left side is a *fact* the right side may rely on. **Inside
`if c { … }`, and to the right of `c &&`, the compiler knows `c`.** That one idea is most of how
[chapter 1](tour.md)'s proofs worked, and it starts here.

## 31.7 Equality is one value, twice

`x == y` is true exactly when `x` and `y` are the same value. Mathematics calls the set of such
pairs the *diagonal*: draw every value along both sides of a square, and the pairs that are equal
lie on the line from corner to corner. Each side of the square is one kind of value, so `==` asks
its question about two values of one kind, and a `Bool` against an integer has no answer to give:

<!-- file docs/book/code/choice/no-equal.oro -->
```oro
export fn same(p ∈ Bool, n ∈ 0..1) (Bool) { p == n }
```

<!-- gen go docs/book/code/choice/no-equal.oro -->
```
oro: same, line 1: Δ_S is a relation on one sort S, and these are a Bool and an integer, which no value is both of (ADR 0186)
```

(`Δ_S` is the diagonal of a set `S`, and a *sort* is a kind of value.) Many languages answer
`true == 1` anyway, by turning one side into the other first. Here the two would have to be one
value, and no value is both a `Bool` and a number.

Two `Bool`s are compared as you would expect:

<!-- file docs/book/code/choice/equal.oro -->
```oro
export fn same(p ∈ Bool, q ∈ Bool) (Bool) { p == q }

export fn differ(p ∈ Bool, q ∈ Bool) (Bool) { p != q }

export fn implies(p ∈ Bool, q ∈ Bool) (Bool) { !p || q }
```

<!-- gen go docs/book/code/choice/equal.oro -->
```go
func ChoiceDiffer(v0 bool, v1 bool) bool {
    return (!((v0 == v1)))
}
```

For a `Bool` the diagonal could have been written with the choices of 5.2: `p == q` is
`if p { q } else { !q }`, true when both hold and when neither does. `differ` is *exclusive or*:
one or the other, not both. `implies` is the logician's *if p then q*, false only when `p` holds
and `q` does not.

Every kind of value the coming chapters build has an equality, and it is always the same
idea: two values are equal when they are built the same way from equal parts. Text is equal
when it has the same characters in the same order ([chapter 8](text.md)), a pair when both its parts are
([chapter 11](data.md)), and so on. One kind has none, the function:

<!-- file docs/book/code/choice/no-fn-equal.oro -->
```oro
export fn same(a ∈ Int) (Bool) {
    f = fn(x) { x + a }
    g = fn(x) { a + x }
    f == g
}
```

<!-- gen go docs/book/code/choice/no-fn-equal.oro -->
```
oro: same, line 4: two functions are compared, and equality of functions is extensional, f = g iff f(x) = g(x) for every x, which no procedure decides (Rice): `==` is the diagonal of every first-order sort, and a function's is not computable (ADR 0186)
```

`f` and `g` are the same function: each adds `a`. But to know that, a compiler would have to
know that two programs give the same answer for every input, and no procedure can decide that
for every pair of programs (Rice's theorem, 1953). So the language does not pretend to.

Comparisons do not chain, either. Mathematics writes *a < b < c*; here `a < b` is a `Bool`, and
`<` compares integers:

<!-- file docs/book/code/choice/no-chain.oro -->
```oro
export fn between(a ∈ 0..9, b ∈ 0..9, c ∈ 0..9) (Bool) { a < b < c }
```

<!-- gen go docs/book/code/choice/no-chain.oro -->
```
oro: between, line 1: in argument 1 of `<`: a < b is Bool, but Int is required here
```

Write `a < b && b < c`. (C accepts the chain, and compares 0 or 1 with `c`.) `<` is the integers'
order. An order on other kinds of values is the library's, `order.compare` for tables and
`order.compare_strings` for strings (chapters [14](tables.md) and [8](text.md)), and `<` stays the integers'.

## 31.8 More than two ways

A choice among several things is a choice inside a choice:

<!-- file docs/book/code/choice/chain.oro -->
```oro
export fn nested(c ∈ Bool, d ∈ Bool) { if c { 1 } else { if d { 2 } else { 3 } } }

export fn else_if(c ∈ Bool, d ∈ Bool) { if c { 1 } else if d { 2 } else { 3 } }

export fn guards(c ∈ Bool, d ∈ Bool) {
    case {
        c    -> 1
        d    -> 2
        else -> 3
    }
}

export fn on_one_line(c ∈ Bool, d ∈ Bool) { case { c -> 1; d -> 2; else -> 3 } }
```

<!-- oro tutorial docs/book/code/choice/chain.oro -->
```oro
nested =
fn(c, d) { case { c -> 1; d -> 2; else -> 3 } }
else_if =
fn(c, d) { case { c -> 1; d -> 2; else -> 3 } }
guards =
fn(c, d) { case { c -> 1; d -> 2; else -> 3 } }
on_one_line =
fn(c, d) { case { c -> 1; d -> 2; else -> 3 } }
```

Four spellings, one term. `else if` is an `if` in the `else` branch, written without the extra
braces. And **`case { … }` is the same chain written as a table**: each line is a *guard*, an
arrow, and a value. Read it top to bottom:

> **The first guard that is true gives the value. `else` is what is left.**

Use `if` for two ways and `case` for more; the table is easier to read than a staircase, and
easier to check, because every way out is a line you can point at.

**Order matters**, since the first true guard wins:

<!-- file docs/book/code/choice/grade.oro -->
```oro
export fn grade(score ∈ 0..100) (String) {
    case {
        score >= 90 -> "A"
        score >= 80 -> "B"
        score >= 70 -> "C"
        else        -> "F"
    }
}

export fn wrong_order(score ∈ 0..100) (String) {
    case {
        score >= 70 -> "C"
        score >= 80 -> "B"
        score >= 90 -> "A"
        else        -> "F"
    }
}
```

<!-- gen go docs/book/code/choice/grade.oro -->
```go
func ChoiceGrade(v0 int) string {
    if (v0 >= 90) {
        return "A"
    }
    if (v0 >= 80) {
        return "B"
    }
    if (v0 >= 70) {
        return "C"
    }
    return "F"
}
```

`grade` reads `score >= 80` on its second line, and by then `score >= 90` is known to be false,
so the line means *80 to 89* without saying so. `wrong_order` has the same four lines and gives
everybody from 70 up a C: a 95 is `>= 70`, and that guard comes first. Its second and third arms
can never be reached. It compiles, and nothing warns you: a guard whose every value an earlier
guard takes is not refused yet. (A `case` on patterns refuses such an arm, [chapter 11](data.md); for
guards it is not built.) When guards overlap, put the narrowest first.

**The last arm is `else`, always.** A chain with no `else` would have no value when every guard
failed, so it is refused, and so is an arm after the `else`, which could never be reached:

<!-- file docs/book/code/choice/no-else.oro.txt -->
```oro
export fn run(c, d) { case { c -> 1; d -> 2 } }
```

<!-- oro tutorial docs/book/code/choice/no-else.oro.txt -->
```
oro: docs/book/code/choice/no-else.oro.txt: line 1: the last arm of case must be `else`, and only the last, so that the choice has a value whatever its guards are (choice.md §2)
```

<!-- file docs/book/code/choice/no-else-first.oro.txt -->
```oro
export fn run(c) { case { else -> 2; c -> 1 } }
```

<!-- oro tutorial docs/book/code/choice/no-else-first.oro.txt -->
```
oro: docs/book/code/choice/no-else-first.oro.txt: line 1: the last arm of case must be `else`, and only the last, so that the choice has a value whatever its guards are (choice.md §2)
```

A function that has an answer for every input is called **total**. C's `switch` with no
`default`, and an `if` chain with no final `else`, are how functions quietly stop being total;
here the shape of the form does not let it happen.

The best-known failure of the other shape is C's `switch`, where each arm must end in `break` or
fall into the next, and a `break` leaves whichever `switch` or loop is nearest. On 15 January 1990
the long-distance telephone network of AT&T stopped connecting about half its calls for nine
hours. The cause was one `break` in the recovery code of its switches: written inside an `if`
inside a `switch`, it was meant to leave the `if` and left the `switch`, skipping the lines that
would have reset some data. A switch that recovered sent its neighbours a message that made them
do the same, and the fault went round the network for the rest of the day. A form in which every
arm has one value and one way out has no place to put that `break`.

This is McCarthy's `cond` (1960) exactly: guards tried in order, the first true one taken.
Dijkstra's *guarded commands* (1975) look the same and differ in one deep way: there, when two
guards are true, either may be taken, and a correct program must not care. Ours always takes the
first.

Guards the compiler can decide disappear, as an `if`'s condition does:

<!-- file docs/book/code/choice/known.oro -->
```oro
export fn first_is_true(c ∈ Bool) { case { true -> 1; c -> 2; else -> 3 } }

export fn first_is_false(c ∈ Bool) { case { false -> 1; c -> 2; else -> 3 } }

export fn only_else() { case { else -> 3 } }

fn sign(n) {
    case {
        n < 0 -> 0 - 1
        0 < n -> 1
        else  -> 0
    }
}

export fn sign_of_five() { sign(5) }

export fn sign_of(n ∈ -2^63..2^63-1) { sign(n) }
```

<!-- oro tutorial docs/book/code/choice/known.oro -->
```oro
first_is_true =
fn(c) { 1 }
first_is_false =
fn(c) { if c { 2 } else { 3 } }
only_else =
fn() { 3 }
sign_of_five =
fn() { 1 }
sign_of =
fn(n) { case { n < 0 -> -1; 0 < n -> 1; else -> 0 } }
```

A `case` can do one more thing, take a value apart by what it *is* and not by a test on it:
`case m { 2 -> …; 4 -> …; else -> … }`. That form needs a kind of data this book has not introduced
and is [chapter 11](data.md), which also shows it refusing `wrong_order`'s mistake ([§12.2](option.md#a-pattern-is-a-set)).

## 31.9 An `if` with no `else`

<!-- file docs/book/code/choice/one-arm.oro -->
```oro
export fn then_more(c) { if c { shout(1) }; 7 }

export fn quiet(c) { if c { ignore(shout(1)) } }
```

<!-- oro tutorial docs/book/code/choice/one-arm.oro -->
```oro
then_more =
fn(c) { if c { shout(1); () } else { () }; 7 }
quiet =
fn(c) { if c { shout(1); () } else { () }; () }
```

An `if` with one branch is an `if` whose other branch is `()`, nothing ([§28.4](fn.md#parameters)). It is for doing
something or not, where the something is done for its effect and nobody wants a value: here, to
shout or stay quiet. `then_more` is how it is used: on a line of its own, followed by what comes
next. The printed form shows what that means: on a line of its own the branch's value is thrown
away, so both sides end in `()`.

Where the `if` is the *last* thing in a body, its value is the function's value, and then the two
sides must agree. `shout(1)` gives a number and the missing side gives `()`:

<!-- file docs/book/code/choice/no-alone.oro -->
```oro
export fn alone(c) { if c { shout(1) } }
```

<!-- oro tutorial docs/book/code/choice/no-alone.oro -->
```oro
alone =
oro: docs/book/code/choice/no-alone.oro: alone, line 1: one arm of a choice gives N and another (): no set holds both
```

Read the end of the message as a statement about sets. `N` is what this chapter's target calls
a number, the set `shout` answers in. `()` belongs to a set of its own, which holds `()` and
nothing else, and shares no member with the numbers or with any other set. So no set can be
the answer to "what does `alone` give?". `quiet` says what was meant: `ignore(e)` runs `e` and
throws its value away on purpose, and now both sides give `()`.

So a one-armed `if` is not a way to produce a number sometimes. Its value is either the branch's
or `()`, and `()` is not an integer:

<!-- file docs/book/code/choice/no-one-arm.oro -->
```oro
export fn sometimes(c ∈ Bool) (Int) { if c { 1 } }
```

<!-- gen go docs/book/code/choice/no-one-arm.oro -->
```
oro: sometimes, line 1: one arm of a choice gives Int and another (): no set holds both
```

C would return whatever was lying in a register, and Go refuses with *missing return*. The reason
here is the same as Go's, said as a fact about values: the function claims an `Int`, and on one
path it has nothing to give.

## 31.10 A choice moves to where it is needed

Staging rearranges choices as it writes them down, and each rearrangement is a small theorem
about `if`. They hold of the compiled code on every target, not only of what `oro` prints.

<!-- file docs/book/code/choice/moves.oro -->
```oro
export fn applied(c) { (if c { f } else { g })(7) }

export fn if_of_if(c, d) { if (if c { d } else { false }) { f(1) } else { g(1) } }

export fn used_once(c) { v = if c { 1 } else { 2 }; f(v) }

export fn used_twice(c) { v = if c { 1 } else { 2 }; h(v, v) }

export fn same_test_twice(c) { if c { if c { f(1) } else { g(1) } } else { g(2) } }

export fn same_comparison_twice(n) { if n < 3 { if n < 3 { f(1) } else { g(1) } } else { g(2) } }
```

<!-- oro tutorial docs/book/code/choice/moves.oro -->
```oro
applied =
fn(c) { if c { f(7) } else { g(7) } }
if_of_if =
fn(c, d) { if c && d { f(1) } else { g(1) } }
used_once =
fn(c) { f(if c { 1 } else { 2 }) }
used_twice =
fn(c) { v = if c { 1 } else { 2 }; h(v, v) }
same_test_twice =
fn(c) { if c { f(1) } else { g(2) } }
same_comparison_twice =
fn(n) { if n < 3 { if n < 3 { f(1) } else { g(1) } } else { g(2) } }
```

- **Applying a choice is choosing between applications.** `(if c { f } else { g })(7)` became
  `if c { f(7) } else { g(7) }`. The application moved *into* the branches, where each one meets
  a function it knows. This is why [§28.10](fn.md#functions-as-arguments-and-as-results) could say no function is ever a run-time value, even
  when which function is called is decided at run time.
- A choice whose condition is a choice is one choice on both conditions.
- A choice bound to a name follows [§28.11](fn.md#how-often-is-an-argument-evaluated): used once, it goes where it is used; used twice, it is
  made once.
- `same_test_twice` tests `c` again inside a branch where `c` is already known to be true, and the
  inner test is decided: this is [§31.5](#and-or-not)'s `p && (q || !p)`, for any two branches. It holds for a
  `Bool` with a name. A comparison written twice, `same_comparison_twice`, is tested twice:
  staging knows a named `Bool` inside its branches, and does not carry a comparison's answer into
  them. The analysis that proves things does ([§31.6](#the-right-side-waits)), and a host's compiler will remove the second
  test, but it is still better not to write it.

## 31.11 A choice made at compile time

Put the pieces together: definitions unfold ([chapter 29](def.md)), arithmetic on literals is worked out
([§28.3](fn.md#what-is-computed-and-what-waits)), and a choice on a known condition keeps one branch ([§31.2](#if-chooses)).

<!-- file docs/book/code/choice/clamp.oro -->
```oro
fn max(a, b) { if a < b { b } else { a } }

fn min(a, b) { if a < b { a } else { b } }

fn clamp(v, lo, hi) { max(lo, min(v, hi)) }

export fn all_known() { clamp(15, 0, 10) }

export fn one_unknown(v ∈ -2^63..2^63-1) { clamp(v, 0, 10) }
```

<!-- oro tutorial docs/book/code/choice/clamp.oro -->
```oro
all_known =
fn() { 10 }
one_unknown =
fn(v) { b = if v < 10 { v } else { 10 }; if 0 < b { b } else { 0 } }
```

`clamp(15, 0, 10)` is `10`. Three function calls, two comparisons and two choices, all decided
before the program exists. With `v` unknown, what is left is exactly the part that depends on
`v`: two tests, with the `0` and the `10` already in place.

> **Partial evaluation.** A program has inputs. Give a compiler some of them early, and it can
> perform every step that depends only on those, leaving a smaller program that waits for the
> rest. The idea is Futamura's (1971); the textbook is Jones, Gomard and Sestoft (1993). Most
> compilers do a little of it and call the pieces *constant folding*, *inlining* and *dead-code
> elimination*. Here it is not an optimization laid over the language. It is how the language
> runs: staging *is* partial evaluation, and "the branch not taken is removed" is the
> dead-code elimination, with nothing left to eliminate.

It is the reason a general function costs no more than a special one. `clamp` is written once,
for any bounds, and each use is compiled as if it had been written for its own.

A real one, to end on. The rule for leap years is a choice of three tests:

<!-- file docs/book/code/choice/leap.oro -->
```oro
export fn leap(y ∈ 1..9999) (Bool) { y % 4 == 0 && (y % 100 != 0 || y % 400 == 0) }
```

<!-- gen go docs/book/code/choice/leap.oro -->
```go
func ChoiceLeap(v0 int) bool {
    if ((v0 & 3) == 0) {
        return ((!((v0 % 100) == 0)) || ((v0 % 400) == 0))
    }
    return false
}
```

The rule itself is a repair. Julius Caesar's calendar had a leap year every fourth year, which
makes the year eleven minutes too long, and by the sixteenth century the calendar had slipped ten
days against the sun. Pope Gregory XIII's reform of 1582 dropped the ten days and three leap years
in every four hundred: a century year is a leap year only if 400 divides it. So 1900 was not one
and 2000 was:

<!-- file docs/book/code/choice/leap-years.oro -->
```oro
use io

fn leap(y ∈ 1..9999) (Bool) { y % 4 == 0 && (y % 100 != 0 || y % 400 == 0) }

fn says(y ∈ 1..9999) (String) { decimal(y) ++ (if leap(y) { " is a leap year" } else { " is not" }) }

export fn main() {
    io.print_line(says(1900))
    io.print_line(says(2000))
    io.print_line(says(2024))
    io.print_line(says(2100))
}
```

<!-- run go docs/book/code/choice/leap-years.oro -->
```
1900 is not
2000 is a leap year
2024 is a leap year
2100 is not
```

(`io.print_line` prints a line and `decimal` is a number's text; both are [chapter 1](tour.md)'s.) Programs
get the middle test wrong in both directions. Lotus 1-2-3, the spreadsheet of the 1980s, treated
1900 as a leap year; Microsoft Excel copied the mistake on purpose so that Lotus files would open
with the same dates, and to this day Excel has a 29 February 1900 that never happened. [Chapter 42](proofs.md)
comes back to this function and proves a claim about it.

Every piece of this chapter is in that output. The `&&` is an `if`, with `false` for its other
branch. The right side waits: a year not divisible by 4 never has its remainder by 100 taken.
The `||` is Go's own, which short-circuits too. And `y % 4` became `y & 3`, because for a year
that cannot be negative they are the same, and the second is cheaper; [chapter 35](bits.md) is about why.

---

## 31.12 Where staging stops in a loop

Chapters [28](fn.md) to [4](choice.md) had a refrain: the compiler runs the program, and whatever it knows, it computes.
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

This gives the language its two levels, which [chapter 28](fn.md) hinted at. Functions, tuples,
variants and `case` on known things belong to the level that is gone by the time the program
runs. A `loop` over values that arrive at run time is the level that remains.


## What to remember

- **`true` and `false` are the two values of `Bool`**, and comparisons make them.
- **`if c { a } else { b }` is an expression.** It is `a` when `c` is true and `b` when it is
  false, and it evaluates only the one it takes. There is no `?:`, and the braces are required.
- **Only a `Bool` is a condition.** Zero and the empty string are not "false".
- **`&&`, `||` and `!` are each an `if`**, so the right side of `&&` and `||` waits for the left,
  and to the right of `c &&` the compiler knows `c`.
- **`==` is the diagonal**: two values of one kind, equal when they are the same value. A `Bool`
  against an integer is refused, and a function has no `==`. Comparisons do not chain.
- **`case { guard -> value; …; else -> value }` is an `if` chain written as a table.** The first
  true guard wins, so order matters; the last arm is always `else`, so there is always a value.
- **A condition known at compile time is decided at compile time**, and the other branch is
  gone. That is partial evaluation, and with unfolding it is why a general definition costs
  nothing.
- **An `if` is not a function**: a function evaluates all its arguments before it can choose.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#choice).

Next: [effects](effects.md), what it means for an expression to *do* something, and why that
is the one thing staging may not move.

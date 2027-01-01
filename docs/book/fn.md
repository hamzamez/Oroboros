# 21. `fn`

The book builds the language one brick at a time, and this is the first. A program is made of seven
kinds of thing ([spec/state.md §1](../spec/state.md)): a name, an integer, a numeral, a string,
`true` or `false`, a function, and an application of one thing to others. Five of those are
leaves. **`fn` makes a function, and application uses one; everything the language does, it does
with those two.** A block, a `loop`, a `case` and a module's definition are all, underneath, a `fn`
and an application, and later chapters show each being taken apart into them.

So this chapter is small in vocabulary and long in examples: one form, and every corner of it.

## How to read the examples

Each example is a file in [code/fn/](code/fn/), and what is printed under it is what the compiler
gave. Most are run with `oro stage`. [Chapter 0](compiling.md) said what the compiler does with a program: it runs it,
before the program's inputs exist, and writes down whatever it could not do. `oro stage` prints what was
written down for each `export`, in the language's own notation:

```bash
oro stage -target=tutorial apply.oro
```

Three things about that line.

- **`export fn name() { … }`** is only scaffolding here. A file holds named things, `oro stage` prints
  the exported ones, and naming is [chapter 22](def.md). `export fn one() { e }` is a function of
  nothing whose body is `e`, so its output reads `fn() { … }` with what `e` became inside.
- **`tutorial` is a target that exists to teach**
  ([targets/tutorial.oro](../../targets/tutorial.oro)). It supplies arithmetic, and six names we
  know nothing about: `f` and `g` take one argument, `h` takes two, and `x()`, `y()`, `z()` stand
  for a value from outside. The compiler cannot run them, so they stay in the output and show
  its *shape*. It also has `shout`, which has a side effect, for [§21.11](#how-often-is-an-argument-evaluated).
- **A file whose name begins `no-` is meant to be refused**, and its refusal is printed. One the
  *reader* refuses, before any meaning is involved, ends in `.oro.txt`.

`go run docs/book/check.go docs/book/fn.md` re-runs every block in this chapter and compares.
Checked 2026-12-23.

---

## 21.1 A function is a value

```oro
fn(n) { n * n }
```

Read it *given n, the value of n × n*. `n` is the **parameter**, the braces hold the **body**, and
the body's value is its last expression. There is no `return`.

<!-- file docs/book/code/fn/value.oro -->
```oro
export fn square(n) { n * n }

export cube = fn(n) { n * n * n }

export fn make() { fn(n) { n * n } }
```

<!-- oro tutorial docs/book/code/fn/value.oro -->
```oro
square =
fn(n) { n * n }
cube =
fn(n) { n * n * n }
make =
fn() { fn(n) { n * n } }
```

Nothing happened, and that is the point: **a function on its own is already a value**, like `7`.
There is nothing to run until somebody calls it. Two things to notice.

- `fn square(n) { … }` and `square = fn(n) { … }` are the same declaration in two spellings. A
  named function is a name and a function; the function has no name of its own.
- `make` is a function whose value is a function. Functions can be made, passed and returned like
  any value, which is [§21.10](#functions-as-arguments-and-as-results).

This is the λ of Alonzo Church's λ-calculus, `λn. n × n`, with the binder spelled `fn` and the body
in braces. Church published it in 1936 as an answer to a question in logic, what it means for a
function to be computable at all, a few months before Alan Turing, who then came to study under
him, answered the same question with a machine. Nobody had a computer to run either on. Every programming language since
has had Church's two ideas in it somewhere; this one has almost nothing else.

## 21.2 Applying it

Put arguments in parentheses after a function:

<!-- file docs/book/code/fn/apply.oro -->
```oro
export fn one() { fn(n) { h(n, n) }(7) }

export fn two() { fn(a, b) { h(a, b) }(2, 3) }

export fn nullary() { fn() { h(1, 2) }() }

fn pair(a, b) { h(a, b) }

export fn named() { pair(2, 3) }
```

<!-- oro tutorial docs/book/code/fn/apply.oro -->
```oro
one =
fn() { h(7, 7) }
two =
fn() { h(2, 3) }
nullary =
fn() { h(1, 2) }
named =
fn() { h(2, 3) }
```

The compiler called each function. Calling one is what you expect from any language: the
parameter stands for the argument, and the body is run. Logicians call the step **β** and write
it as a rewriting:

```
fn(x) { B }(a)   ⟶   B with a for x
```

It is the only thing a function is for. In `one`, the function and its application are both gone
and `h(7, 7)` is left. `h` is the target's and the compiler cannot run it, so it wrote the call
down, and that is what would be emitted.

- The thing applied need not be a name. `fn(n) { h(n, n) }(7)` applies a function written on the
  spot, as JavaScript's `(n => h(n, n))(7)` does.
- A function of no parameters is applied to no arguments, `fn() { … }()`. A program's `main` is
  one.
- `pair(2, 3)` went the same way: the name stands for its function, and the function was called.
  **Calling a function you defined leaves no call.**

## 21.3 What is computed, and what waits

<!-- file docs/book/code/fn/fold.oro -->
```oro
export fn literal() { fn(n) { n * n }(7) }

export fn unknown() { fn(n) { n * n }(x()) }

export fn by_zero() { 7 / 0 }

export fn too_big() { 2^62 * 4 }
```

<!-- oro tutorial docs/book/code/fn/fold.oro -->
```oro
literal =
fn() { 49 }
unknown =
fn() { n = x(); n * n }
by_zero =
fn() { 7 / 0 }
too_big =
fn() { 18446744073709551616 }
```

- **Integer arithmetic on literals is done now.** `7 * 7` is `49`, and `2^62 * 4` is
  `18446744073709551616`, past the machine's 64-bit word: an integer is an integer at any size,
  so `2^62 · 4 = 2^64` is as true as `7 · 7 = 49`, and the program would compute the same
  integer.
- **Nothing else is.** `x()` is the target's, so `n * n` waits for run time. `f`, `g`, `h` and
  every host function wait the same way: only the host knows what they do.
- **Computing ahead of time never changes an answer**,
  and `7 / 0` has none, so it is left as written. What `oro` shows here is not what runs: compiled
  for a target, `7 / 0` is refused, since dividing by zero is not defined ([chapter 5](integers.md), [§6.2](refusals.md#dividing-by-zero)).

`unknown` did something worth a second look. The argument `x()` was not copied into both places
`n` stands; it was bound once, as `n = x()`. [§21.11](#how-often-is-an-argument-evaluated) is about exactly when that happens.

## 21.4 Parameters

A parameter is a **name**: a letter or `_`, then letters, digits and `_`, with an optional final
`?`. Letters are Unicode's, and case distinguishes names without meaning anything.

<!-- file docs/book/code/fn/names.oro -->
```oro
export fn greek() { fn(Δ) { Δ * 2 } }

export fn predicate() { fn(ok?) { h(ok?, 1) } }

export fn snake() { fn(sub_total) { sub_total + 1 } }

export fn cased() { fn(x1, X1) { h(x1, X1) } }

export fn ignored() { fn(_, b) { b } }

export fn both_ignored() { fn(_, _) { 7 }(1, 2) }

export fn spread_out() {
    fn(
        first,
        second,
    ) { h(first, second) }
}
```

<!-- oro tutorial docs/book/code/fn/names.oro -->
```oro
greek =
fn() { fn(Δ) { Δ * 2 } }
predicate =
fn() { fn(ok?) { h(ok?, 1) } }
snake =
fn() { fn(sub_total) { sub_total + 1 } }
cased =
fn() { fn(x1, X1) { h(x1, X1) } }
ignored =
fn() { fn(_, b) { b } }
both_ignored =
fn() { 7 }
spread_out =
fn() { fn(first, second) { h(first, second) } }
```

- `_` is the parameter you do not intend to use, and it may appear more than once.
- A parameter list may run over several lines and end in a comma.

What a parameter may not be, each refused by the reader:

**A literal.**

<!-- file docs/book/code/fn/no-number.oro.txt -->
```oro
export fn run() { fn(1) { 1 + 1 } }
```

<!-- oro tutorial docs/book/code/fn/no-number.oro.txt -->
```
oro: docs/book/code/fn/no-number.oro.txt: line 1: "1" in a λ's parameters, which are names, each with an optional set `∈ S`, separated by ","
```

**The same name twice.** Which argument would `x` be?

<!-- file docs/book/code/fn/no-twice.oro.txt -->
```oro
export fn run() { fn(x, x) { x } }
```

<!-- oro tutorial docs/book/code/fn/no-twice.oro.txt -->
```
oro: docs/book/code/fn/no-twice.oro.txt: line 1: fn binds x twice; a binder group may not repeat a name, because the second would silently shadow the first
```

**A qualified name.** `a.b` is member `b` of module `a`, and a function cannot bind into a module.

<!-- file docs/book/code/fn/no-qualified.oro.txt -->
```oro
export fn run() { fn(a.b) { a.b + 1 } }
```

<!-- oro tutorial docs/book/code/fn/no-qualified.oro.txt -->
```
oro: docs/book/code/fn/no-qualified.oro.txt: line 1: "." in a λ's parameters, which are names, each with an optional set `∈ S`, separated by ","
```

What a parameter may carry is **a set**, after `∈`: the parameter says which values it accepts,
and a result in parentheses after the parameters says which values the function gives. A function
written without a name carries them as one written with a name does, since the two differ only by
the name ([chapter 22](def.md)):

<!-- file docs/book/code/fn/claimed.oro -->
```oro
export fn run() { fn(n ∈ Int) { n }(1) }

export fn digit_twice() { fn(d ∈ 0..9) (0..18) { d * 2 }(4) }
```

<!-- oro tutorial docs/book/code/fn/claimed.oro -->
```oro
run =
fn() { 1 }
digit_twice =
fn() { 8 }
```

`Int` is the integers and `0..9` the integers from 0 to 9. A set is a **claim**: the compiler checks
that each argument is in its parameter's set and that the body gives a result in the result's set,
for every argument the parameter accepts, and refuses the program where it cannot. The tutorial
target shows only what is left to run; what a set is, and how a claim is checked on a real target, is
[chapter 5](integers.md)'s ([§6.5](refusals.md#a-header-carries-claims)).

And the body is always in braces. There is no `fn(n) n * n` and no arrow form:

<!-- oro tutorial docs/book/code/fn/no-body.oro.txt -->
```
oro: docs/book/code/fn/no-body.oro.txt: line 1: "n" where "{" was expected
```

An empty body is allowed, and its value is `()`, the empty tuple, which is what "nothing" is here:

<!-- file docs/book/code/fn/empty.oro -->
```oro
export fn nothing() { }

export fn nothing_of(n ∈ -2^63..2^63-1) { }
```

<!-- oro tutorial docs/book/code/fn/empty.oro -->
```oro
nothing =
fn() { () }
nothing_of =
fn(n) { () }
```

## 21.5 Bound and free

Inside a body, a name is **bound** if a `fn` around it has it as a parameter, and **free**
otherwise.

<!-- file docs/book/code/fn/free.oro -->
```oro
export fn run() { fn(n) { n + y() } }
```

<!-- oro tutorial docs/book/code/fn/free.oro -->
```oro
run =
fn() { fn(n) { n + y() } }
```

`n` is bound. `y` is free, and that is fine, because the target supplies it. A free name is legal
exactly when something supplies it. When nothing does:

<!-- file docs/book/code/fn/no-unbound.oro -->
```oro
export fn run() { fn(n) { n + q } }
```

<!-- oro tutorial docs/book/code/fn/no-unbound.oro -->
```
oro: docs/book/code/fn/no-unbound.oro: in run, line 1: q is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

The message lists the three things a name can be. Usually the answer is a typo; sometimes a
missing `use`; and sometimes the name is one this target does not have, which is the compiler
telling you the program does not run there.

Every name is checked, in code that is never called too:

<!-- file docs/book/code/fn/no-typo.oro -->
```oro
fn never_called(n) { n + totl }

export fn run() { 7 }
```

<!-- oro tutorial docs/book/code/fn/no-typo.oro -->
```
oro: docs/book/code/fn/no-typo.oro: in never_called, line 1: totl is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

## 21.6 Shadowing, and what a name really is

An inner `fn` may use a name an outer one already uses. From there inward, the inner one is meant.

<!-- file docs/book/code/fn/shadow.oro -->
```oro
export fn twice() { fn(n) { fn(n) { n * 2 } } }

export fn thrice() { fn(a) { fn(a) { fn(a) { h(a, a) } } } }

export fn inner_wins() { fn(a) { fn(a) { a } }(1)(2) }

export fn a_primitive() { fn(h) { h(1, 2) } }
```

<!-- oro tutorial docs/book/code/fn/shadow.oro -->
```oro
twice =
fn() { fn(n) { fn(n1) { n1 * 2 } } }
thrice =
fn() { fn(a) { fn(a1) { fn(a2) { h(a2, a2) } } } }
inner_wins =
fn() { 2 }
a_primitive =
fn() { fn(h) { h(1, 2) } }
```

- **The compiler renamed the inner parameters**, `n1`, `a1`, `a2`. The function you wrote and the
  one printed are the same function: which name a parameter has does not matter, only where it is
  bound and where it is used. That is **α-equivalence**, and it is why a name is called a *hint*.
  What the compiler writes down has its binders named apart along each chain of scopes, so that
  every later pass may identify a variable by its name.
- `inner_wins` applies to `1`, then to `2`, and the answer is `2`: the inner `a`.
- **A parameter may shadow a name**, the target's `h` included. In `a_primitive` the body's `h`
  is the parameter, an unknown value applied to `1` and `2`.

**Not a name of the language's own.** `1 + 2` is an application of the name `+`. A name that is not
an identifier, letters, digits and `_`, is written in backquotes, and the backquotes are only its
spelling: `` `x` `` is the name `x`, and `` `+` `` the name `+`, the one `1 + 2` is written with:

<!-- file docs/book/code/fn/quoted.oro -->
```oro
export fn plain() { fn(`x`) { x + 1 }(1) }

export fn quoted() { fn(x) { `x` + 1 }(1) }

export fn applied() { `+`(1, 2) }
```

<!-- oro tutorial docs/book/code/fn/quoted.oro -->
```oro
plain =
fn() { 2 }
quoted =
fn() { 2 }
applied =
fn() { 3 }
```

A parameter written `` `x` `` is the body's `x`, and the other way round; `` `+` `` applied to two
arguments is addition, `1 + 2` written as a call. So a parameter named `+` would make the
`1 + 2` in its body an application of the parameter, so `+` would no longer mean addition there, and
`if c { a } else { b }` would no longer be a choice under a parameter named `if`. A binder
introduces a fresh name, and renaming it with its uses changes nothing (α-equivalence); `1 + 2` is
no use of a variable, so a binder of `+` is refused, as a definition of one is:

<!-- file docs/book/code/fn/no-operator.oro.txt -->
```oro
export fn an_operator() { fn(`+`) { 1 + 2 } }
```

<!-- oro tutorial docs/book/code/fn/no-operator.oro.txt -->
```
oro: docs/book/code/fn/no-operator.oro.txt: a binder in an_operator names `+`, which is the language's own: J's reader writes its constructs with these names (`a + b` is `+`, `if c { a } else { b }` is `if`), so the binder would capture each of them in its scope. A binder introduces a fresh name; choose another
```

The names the language owns are its operators, `if`, `len`, `array` and a few more that its
constructs are written with. A function to pass in place of an operator is a parameter with a name of its own, and `+` keeps its meaning beside it:

<!-- file docs/book/code/fn/operator.oro -->
```oro
export fn a_function() { fn(plus) { plus(1, 2) } }

export fn addition() { fn(plus) { 1 + 2 } }
```

<!-- oro tutorial docs/book/code/fn/operator.oro -->
```oro
a_function =
fn() { fn(plus) { plus(1, 2) } }
addition =
fn() { fn(plus) { 3 } }
```

Shadowing is legal in source and occasionally reads well. If you did it by accident, it is a bug
that reads as correct code; prefer distinct names.

## 21.7 A name means what it meant where it was written

Here is the shape that breaks a careless implementation of functions:

<!-- file docs/book/code/fn/capture.oro -->
```oro
export fn run() {
    fn(n) {
        fn(m) { fn(n) { h(m, n) } }(n)
    }(x())
}
```

Read it slowly. The outer `n` is `x()`. It is passed as `m`. And `m` is used inside a function
whose own parameter is *also* called `n`. Replace `m` by the text `n` and the outer `n` lands
inside the inner binder, where it would be read as the inner one: `h(n, n)`, two different
variables merged because they share a spelling. That is **capture**, and it gives a wrong answer
that looks plausible.

<!-- oro tutorial docs/book/code/fn/capture.oro -->
```oro
run =
fn() { n = x(); fn(n1) { h(n, n1) } }
```

Correct: `h`'s first argument is the outer `n`, which is `x()`, and its second is the inner
parameter, renamed apart.

Careless implementations have shipped. The first Lisp, in 1960, looked a free variable up in
whatever bindings were live when the function ran, not where it was written, so a function passed
to another could pick up the wrong `n` exactly as above. John McCarthy later wrote that he had
regarded the difficulty "as just a bug" and expected it to be fixed quickly; it took Lisp fifteen
years, and a new dialect, Scheme, to make every name mean what its text says.

You do not have to think about this when writing programs. When the compiler meets a `fn`, the
value it makes is the function *together with the bindings in force at that spot*, its
**environment**. Calling the function later, from anywhere, runs its body under those bindings
plus its own parameters. So a free name in a function is looked up where the function was
written, never where it happens to be called, and two variables cannot be confused by their
spelling. This is *lexical scope*, and it is the rule in every language you are likely to use
today.

## 21.8 Arity is exact

<!-- file docs/book/code/fn/no-few.oro -->
```oro
export fn run() { fn(a, b) { h(a, b) }(1) }
```

<!-- oro tutorial docs/book/code/fn/no-few.oro -->
```oro
run =
oro: docs/book/code/fn/no-few.oro: run, line 1: a function of 2 argument(s) is given 1
```

<!-- file docs/book/code/fn/no-many.oro -->
```oro
export fn run() { fn(a, b) { h(a, b) }(1, 2, 3) }
```

<!-- oro tutorial docs/book/code/fn/no-many.oro -->
```oro
run =
oro: docs/book/code/fn/no-many.oro: run, line 1: a function of 2 argument(s) is given 3
```

A function of two parameters takes two arguments: not one, with the second `undefined` as in
JavaScript, and not one, giving back a function of the other as in Haskell.

JavaScript's leniency has a famous victim. `["1", "2", "3"].map(parseInt)` looks as if it must be
`[1, 2, 3]`, and it is `[1, NaN, NaN]`. `map` calls its function with three arguments, the element,
its index and the whole array; `parseInt` takes two, a string and a number base; and nothing
objects to the mismatch. So "2" is read in base 1 and "3" in base 2, where neither is a numeral.
Each function is correct and the call compiles. Here the same call is an arity error, at compile
time, quoting the application. There are no optional
parameters, no defaults, and no arguments passed by name:

<!-- file docs/book/code/fn/no-keyword.oro.txt -->
```oro
export fn run() { h(a = 1, 2) }
```

<!-- oro tutorial docs/book/code/fn/no-keyword.oro.txt -->
```
oro: docs/book/code/fn/no-keyword.oro.txt: line 1: "=" where ")" was expected
```

If you want a function that takes its arguments one at a time, write that function. It is a
different one:

<!-- file docs/book/code/fn/curry.oro -->
```oro
export fn both() { fn(a) { fn(b) { h(a, b) } }(1)(2) }

export fn first_only() { fn(a) { fn(b) { h(a, b) } }(1) }
```

<!-- oro tutorial docs/book/code/fn/curry.oro -->
```oro
both =
fn() { h(1, 2) }
first_only =
fn() { fn(b) { h(1, b) } }
```

`f(1)(2)` applies `f` to `1` and the result to `2`. Given only the first argument, a function is
left that remembers it.

## 21.9 The compiler runs a body before its inputs exist

Most languages leave a function's body alone until the function is called with real values. Here
the compiler runs the body of each `export` *without* them:

<!-- file docs/book/code/fn/under.oro -->
```oro
export fn run(n) { fn(m) { m * m }(n) }

fn square(v) { v * v }

export fn fourth(n) { square(square(n)) }
```

<!-- oro tutorial docs/book/code/fn/under.oro -->
```oro
run =
fn(n) { n * n }
fourth =
fn(n) { v = n * n; v * v }
```

Nobody has called `run`. The compiler ran its body anyway, with `n` standing for *whatever
integer arrives*. The inner function was called, as [§21.2](#applying-it)'s was; the multiplication could not be
done without `n`, so it was written down. This is the most important thing to understand about
the language:

> **Staging is compilation.** The compiler runs the program with its inputs unknown. What it had
> to write down is the program that runs. What it could do on the spot has no existence at run
> time.

`fourth` calls `square` twice and no `square` is left, not because an optimizer inlined it but
because the compiler *called* it, twice, and each call wrote down one multiplication. The idea of
running the known part of a program ahead of time and keeping the rest has a name, *partial
evaluation*, and a founding paper, Yoshihiko Futamura's of 1971; most compilers do a little of it
as an optimization. Here it is the whole design, and the reason an abstraction can be as
elaborate as you like and cost nothing. On a real target the same thing, compiled:

<!-- file docs/book/code/fn/helper.oro -->
```oro
fn square(v) { v * v }

fn twice(k, v) { k(k(v)) }

export fn fourth(n ∈ 0..100) (Int) { twice(square, n) }
```

```bash
oro gen -name=fn helper.oro
```

<!-- gen go docs/book/code/fn/helper.oro -->
```go
func FnFourth(v0 int) int {
    v1 := (v0 * v0)
    return (v1 * v1)
}
```

Three functions in the source, two multiplications in the output. Abstraction is free here, and
that is what the next section spends.

A function is **not** simplified to something merely equal to it, though. `fn(n) { f(n) }` behaves
exactly as `f` does, and stays as written; the rule that would rewrite it, η, is not one of the
language's:

<!-- file docs/book/code/fn/not-eta.oro -->
```oro
export fn wrapped() { fn(n) { f(n) } }

export fn applied() { fn(n) { f(n) }(3) }
```

<!-- oro tutorial docs/book/code/fn/not-eta.oro -->
```oro
wrapped =
fn() { fn(n) { f(n) } }
applied =
fn() { f(3) }
```

## 21.10 Functions as arguments, and as results

A function is a value, so it can be an argument. Every example below is a small higher-order
function, used, and gone.

<!-- file docs/book/code/fn/hof.oro -->
```oro
fn twice(k, v) { k(k(v)) }

export fn with_a_name() { twice(f, 3) }

export fn with_a_fn() { twice(fn(v) { h(v, 1) }, 3) }

fn compose(p, q) { fn(v) { p(q(v)) } }

export fn composed() { compose(f, g)(1) }

export fn composed_twice() { compose(compose(f, g), f)(z()) }

fn flip(k) { fn(a, b) { k(b, a) } }

export fn flipped() { flip(h)(1, 2) }

fn id(v) { v }

export fn identity() { id(id)(id)(7) }

fn pick(c, a, b) { if c { a } else { b } }

export fn picked() { pick(true, f, g)(1) }

export fn picked_later(c) { pick(c, f, g)(1) }

export fn used_twice() { fn(k) { h(k(1), k(2)) }(fn(v) { shout(v) }) }
```

<!-- oro tutorial docs/book/code/fn/hof.oro -->
```oro
with_a_name =
fn() { f(f(3)) }
with_a_fn =
fn() { h(h(3, 1), 1) }
composed =
fn() { f(g(1)) }
composed_twice =
fn() { f(g(f(z()))) }
flipped =
fn() { h(2, 1) }
identity =
fn() { 7 }
picked =
fn() { f(1) }
picked_later =
fn(c) { if c { f(1) } else { g(1) } }
used_twice =
fn() { h(shout(1), shout(2)) }
```

- `twice` takes a function `k` and applies it twice. In the output there is no `k` and no `twice`;
  only the work is left.
- `compose` *returns* a function. Applied at once, as in `composed`, that function is used up too.
  Composing three functions leaves three nested calls and nothing else.
- `id(id)(id)(7)` applies a function to itself, twice, and is `7`.
- `pick` chooses between two functions. With the choice known, one is left. With the choice a
  run-time value `c`, the *application* moves into the two branches: `if c { f(1) } else { g(1) }`.
  No function is ever a run-time value, even when which one is called is decided at run time.
- `used_twice` applies its argument twice. One function value, called twice, which is always
  safe: passing a function runs nothing, and each call writes down its own `shout`.

None of these says anything about types. `twice`, `compose` and `id` work at whatever they are
given, because each call is run with what it was given; that is all of generic programming here,
and it has no syntax.

[Chapter 22](def.md) ends by spending this: with nothing but functions and their names it builds booleans,
pairs, numbers and lists, as Church did, and none of them is left when staging is done.

### A function that would survive

When a returned function is *not* applied, it is still there when staging is done:

<!-- file docs/book/code/fn/survive.oro -->
```oro
fn compose(p, q) { fn(v) { p(q(v)) } }

export fn unapplied() { compose(f, g) }

export fn half_applied() { fn(a) { fn(b) { h(a, b) } }(x()) }
```

<!-- oro tutorial docs/book/code/fn/survive.oro -->
```oro
unapplied =
fn() { fn(v) { f(g(v)) } }
half_applied =
fn() { a = x(); fn(b) { h(a, b) } }
```

`oro` only prints what is left, so it shows them. `half_applied` is the telling one: a function that must
remember `a`, a value computed at run time. A real target would have to *build* that, a **closure**:
an allocation and an indirect call that the source never wrote. So a real target refuses it:

<!-- file docs/book/code/fn/no-closure.oro -->
```oro
fn scale(k) { fn(v) { v * k } }

export fn make(k ∈ 0..10) { scale(k) }
```

<!-- gen go docs/book/code/fn/no-closure.oro -->
```
oro: make: a function is a value of staging, and here the program would hold one (closures-direction.md)
```

The same holds
in the other direction. An entry point is called by the host, and the host cannot hand it one of
this language's functions:

<!-- file docs/book/code/fn/no-callback.oro -->
```oro
export fn apply(k, n ∈ 0..9) (Int) { k(n) }
```

<!-- gen go docs/book/code/fn/no-callback.oro -->
```
oro: apply, line 1: its parameter k states no set: a compiled entry point is called from outside the program, which cannot see what is asked of it (ADR 0206)
```

An entry point's header is all its callers have, so each of its parameters must state a set
([chapter 1](tour.md) [§1.6](tour.md#functions-vanish-unless-the-compiler-keeps-one)). A set of functions can be written ([chapter 37](proofs.md)), but not here: a host has none of
this language's functions to pass. `twice`, above, takes a function and is fine. It is not an entry point, and
every call of it is one the compiler runs itself.

So the language has **two levels** ([closures-direction.md](../closures-direction.md)). At compile
time functions are unrestricted: higher-order, nested, passed and returned freely, and free. At run
time there are none of yours as values, only the host's. **A function may do anything except outlive
staging as a value of the program's.**

Where a host calls a function back, the λ written at that place becomes a function of the host's,
compiled as one, and is no value of the program's:

- a λ at a host's callback parameter, applied only during the call, as Go's `strings.Map` applies its
  mapping to each character and a sort its comparator, on every target
  ([chapter 42](targets.md), [§42.6](targets.md#a-function-the-host-calls));
- a window procedure, a λ at a field of a struct that Windows calls with each message
  ([chapter 45](c.md), [§45.7](c.md#a-function-windows-calls)).

Both are written where the host takes them, so nothing has to remember a run-time value the host
cannot see: what the λ reads from around it is handed to the host's function along with it.

## 21.11 How often is an argument evaluated?

Once. Every argument is evaluated exactly once, where it is written, left to right, before the
function's body starts, whether the body uses it twice, once or never. That is the rule most
languages have, and it is this one's.

What makes it worth a section is what you see in the output, which depends on one more thing:
**can the argument be observed being evaluated?** `f` here is declared `pure`, having no effect;
`shout` is not.

<!-- file docs/book/code/fn/work.oro -->
```oro
export fn once() { fn(n) { h(n, 2) }(f(9)) }

export fn twice() { fn(n) { h(n, n) }(f(9)) }

export fn never() { fn(n) { h(1, 2) }(f(9)) }

export fn a_value(a) { fn(n) { h(n, n) }(a) }

export fn in_a_branch(c) { fn(n) { if c { n } else { 0 } }(f(1)) }
```

<!-- oro tutorial docs/book/code/fn/work.oro -->
```oro
once =
fn() { h(f(9), 2) }
twice =
fn() { n = f(9); h(n, n) }
never =
fn() { h(1, 2) }
a_value =
fn(a) { h(a, a) }
in_a_branch =
fn(c) { if c { f(1) } else { 0 } }
```

A **pure** call cannot be seen happening: it prints nothing, writes nothing, and gives the same
answer wherever it stands. So once the compiler has written `f(9)` down, it may tidy up, and no
program can tell:

| the parameter is used | what is left | |
|---|---|---|
| once | the call, written where its value is used | `once` |
| more than once | one call, its value shared, as `n = f(9)` | `twice` |
| never | nothing | `never` |
| on one path only | the call, under that path's test | `in_a_branch` |

**Work is never duplicated**, and work nobody reads is not done. `a_value` shows the simplest
case: `a` is already a value, and using a value twice costs nothing.

Now the same shapes with an argument that has an effect, where the rule shows through untouched:

<!-- file docs/book/code/fn/effects.oro -->
```oro
export fn never() { fn(n) { h(1, 2) }(shout(9)) }

export fn once() { fn(n) { h(n, 2) }(shout(9)) }

export fn twice() { fn(n) { h(n, n) }(shout(9)) }

export fn in_order() { fn(a, b) { h(b, a) }(shout(1), shout(2)) }

fn pick(c, a, b) { if c { a } else { b } }

export fn not_lazy() { pick(true, 1, shout(2)) }
```

<!-- oro tutorial docs/book/code/fn/effects.oro -->
```oro
never =
fn() { n = shout(9); h(1, 2) }
once =
fn() { n = shout(9); h(n, 2) }
twice =
fn() { n = shout(9); h(n, n) }
in_order =
fn() { a = shout(1); b = shout(2); h(b, a) }
not_lazy =
fn() { b = shout(2); 1 }
```

**An argument with an effect is evaluated exactly once, where it was written, in the order it was
written.** Not dropped when unused (`never`), not moved to where it is used (`once`), not
duplicated (`twice`), and not reordered though the body uses `b` before `a` (`in_order`).

The opposite choice was once the standard. ALGOL 60 passed an argument as its *text*, evaluated
again at each use of the parameter, effects and all. Jørn Jensen made a trick of it that every
textbook then taught: pass both `i` and an expression mentioning `i`, let the procedure change `i`
in a loop, and the "argument" takes a new value each time round, so one procedure sums any series.
It is ingenious, and it means no reader can tell from a call how many times its arguments run.
ALGOL's successors dropped it. Here the answer is always visible in the source: an effect happens
once, where you wrote it.

`not_lazy` is the one to remember. `pick(true, 1, shout(2))` chooses `1`, and `shout(2)` still
runs, because it was written as an argument and arguments are evaluated. An `if` does not evaluate
the branch it does not take; a function you wrote to stand for an `if` evaluates all of its
arguments. Purity is one declared bit on each of the target's operations, and
[chapter 25](effects.md) is about it.

### What a line says, it owes

There is one more thing an argument can do besides compute and have an effect: it can *require*
something. A division requires a divisor that is not zero ([chapter 5](integers.md)). Where is that owed, if the
value is never used?

<!-- file docs/book/code/fn/no-owed.oro -->
```oro
fn first(a, b) { a }

export fn share(total ∈ 0..100, people ∈ 0..10) (Int) { first(total, total / people) }
```

<!-- gen go docs/book/code/fn/no-owed.oro -->
```
oro: share, line 3: `/` requires people != 0, which does not follow here
  known: 0 <= people, people <= 10
  false at: people = 0
  run at total = 0, people = 0: false there
```

A refusal like this one has four lines.

- The first says where, the function and the line, and what was required there and could not be
  shown.
- **`known:`** says what the compiler does know about the values the requirement names: here that
  `people` is somewhere from 0 to 10.
- **`false at:`** gives an example, values that agree with everything on the line above and break the
  requirement.
- **`run at`** says what happened when the compiler tried it. It ran `share` at those values, with 0 for
  `total`, which the trouble does not depend on, and the requirement was false there. So this is not a
  compiler short of knowledge. There is a call that divides by zero, and you are looking at it.

The last two are there when the compiler finds such values and can run the function at them, which is
often and not always. Where they are missing, read `known:`. The fix is to make that line say more, or to
change the program. ([Chapter 36](claims.md) is about how the compiler uses what it knows, and about the case where
the last line says the opposite.)

`first` throws its second argument away, and the program is refused all the same. The division
was written, so it was evaluated, so what it requires is owed, *there*. Let `people` start at 1
and it compiles, and then the tidying of a pure value applies: the quotient is not in the output.

<!-- file docs/book/code/fn/owed.oro -->
```oro
fn first(a, b) { a }

export fn share(total ∈ 0..100, people ∈ 1..10) (Int) { first(total, total / people) }
```

<!-- gen go docs/book/code/fn/owed.oro -->
```go
func FnShare(v0 int, v1 int) int {
    _ = v1
    return v0
}
```

The other choice is tempting and wrong. If a requirement were owed only where its value is
finally used, then whether a program compiles would depend on how many times a name is read three
functions away, and a false statement could hide for ever in a line whose value nobody happened
to need. So: **a line owes what it says, where it says it, read or not.** Deleting the line is
how you stop owing it.

## 21.12 A block is a function, applied

[Chapter 1](tour.md) showed blocks binding names, `n = e`, with no keyword. Here is what that is:

<!-- file docs/book/code/fn/block.oro -->
```oro
export fn as_a_block() { n = f(2); h(n, n) }

export fn as_a_fn() { fn(n) { h(n, n) }(f(2)) }

export fn in_sequence() { a = f(1); b = h(a, a); h(b, b) }

export fn rebound() { a = f(1); a = g(a); a }

export fn a_statement() { shout(1); 2 }

export fn a_pair() { (q, r) = (f(1), g(2)); h(q, r) }

export fn a_local_fn() { sq = fn(n) { h(n, n) }; sq(sq(3)) }
```

<!-- oro tutorial docs/book/code/fn/block.oro -->
```oro
as_a_block =
fn() { n = f(2); h(n, n) }
as_a_fn =
fn() { n = f(2); h(n, n) }
in_sequence =
fn() { a = f(1); b = h(a, a); h(b, b) }
rebound =
fn() { g(f(1)) }
a_statement =
fn() { shout(1); 2 }
a_pair =
fn() { h(f(1), g(2)) }
a_local_fn =
fn() { n = h(3, 3); h(n, n) }
```

**`{ n = e; body }` is `fn(n) { body }(e)`.** The first two are the same program, and print the same.
A block is not a second binding construct; it is how an applied function is written when you want
the name first. Everything [§21.11](#how-often-is-an-argument-evaluated) said about arguments is therefore true of bindings.

- `in_sequence`: each binding sees the ones before it, because each is a function applied inside
  the one before.
- `rebound`: `a = g(a)` does not change `a`. It is a new, inner `a`, shadowing the outer one as in
  [§21.6](#shadowing-and-what-a-name-really-is); and since each is pure and used once, they are printed as `g(f(1))`.
- `a_statement`: an expression on a line of its own is a binding whose name nobody reads. That is
  all of sequencing; there is no `;` operator with a meaning of its own. `shout(1)` stays because
  it has an effect; a pure statement would vanish, after owing what it says ([§21.11](#how-often-is-an-argument-evaluated)).
- `a_pair`: a tuple on the left takes a tuple apart.
- `a_local_fn`: a function bound in a block is a local function. It was used twice and is gone.

A semicolon and a newline are the same separator.

A local function also has a *named* form, written the way a top-level function is. It is the same
binding as `a_local_fn`'s, `sq = fn(n) { h(n, n) }`, and compiles to the same thing:

<!-- file docs/book/code/fn/local-named.oro -->
```oro
export fn run() {
    fn sq(n) { h(n, n) }
    sq(3)
}
```

<!-- oro tutorial docs/book/code/fn/local-named.oro -->
```oro
run =
fn() { h(3, 3) }
```

Because it is a binding of the block, it sees what is above it and nothing below:

<!-- file docs/book/code/fn/no-local-later.oro -->
```oro
export fn run() {
    fn first(n) { second(n) }
    fn second(n) { n }
    first(1)
}
```

<!-- oro tutorial docs/book/code/fn/no-local-later.oro -->
```
oro: docs/book/code/fn/no-local-later.oro: in run, line 2: second is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

Swap the two lines and it compiles. Languages differ on this. Scheme's `let` works this way and its
`letrec` lets the bindings see each other; ML makes the same choice with `let` and `let rec`. This
language has only the first, for a reason [§22.8](def.md#a-definition-may-not-mention-itself) gives.

### Where a newline falls

Because a newline ends a statement, an application's parenthesis must open on the line its
function ends on:

<!-- file docs/book/code/fn/newline.oro -->
```oro
export fn one_line() { f (1) }

export fn two_lines() {
    f
    (1)
}

export fn arguments_wrap() {
    h(1,
      2)
}
```

<!-- oro tutorial docs/book/code/fn/newline.oro -->
```oro
one_line =
fn() { f(1) }
two_lines =
oro: docs/book/code/fn/newline.oro: two_lines, line 4: a statement's value is a function, f, which does nothing until it is applied: call it, `f(…)`, or discard it on purpose with ignore(…) (ADR 0116)
```

`two_lines` is two statements: the value `f`, read by nobody, then `(1)`. A function has no
effect until it is applied, so a statement whose value is one can only be a mistake, and it is
refused where it was written.
Inside parentheses a newline is only space, so arguments wrap freely, as `arguments_wrap` does.

## 21.13 A function cannot call itself

A `fn` has no name inside its own body, so it has no way to mention itself. The classical way
round that is to pass a function to itself:

<!-- file docs/book/code/fn/no-omega.oro -->
```oro
export fn run() { fn(k) { k(k) }(fn(k) { k(k) }) }
```

<!-- oro tutorial docs/book/code/fn/no-omega.oro -->
```oro
run =
oro: docs/book/code/fn/no-omega.oro: run, line 1: staging does not end: the depth limit, applying fn(k) { k(k) }
```

That term is Ω, the smallest program with no value: calling it calls it again, forever. It is the
seed of the famous Y combinator, which wraps the same self-application around a function to give
it recursion in a calculus that has none. Since the compiler runs the program, a program that
never finishes being run is one that cannot be compiled, and the compiler stops when its calls are
nested too deep and says which function it was calling. A *named* function that mentions
its own name is refused before staging starts ([chapter 22](def.md)). Repetition is `loop`, not
self-reference. ([Chapter 38](induction.md) has functions that do mention themselves. They belong to proofs, and no
program ever runs one.)

---

## 21.14 A λ carries a header

(This section uses sets, `0..9`, which [chapter 5](integers.md) introduces. It stands here until this
chapter is divided.)

**A λ carries a header too**, and it means what the same header means on a definition: a λ and a
definition differ only by a name ([chapter 22](def.md)), so the compiler gives the λ one, *the λ at
line 1* in a message, and checks it as one. Its result is a claim about every argument its
parameters accept, not about the one it is applied to. 1 is in `0..9`; `n` is not, for every `n`:

<!-- file docs/book/code/integers/no-lambda-result.oro -->
```oro
export fn run() (Int) { fn(n ∈ Int) (0..9) { n }(1) }
```

<!-- gen go docs/book/code/integers/no-lambda-result.oro -->
```
oro: the λ at line 1: the body does not establish 0 <= result && result <= 9; its result is [-inf, +inf]
…
```

and its parameter's set is an obligation where it is applied:

<!-- file docs/book/code/integers/no-lambda-arg.oro -->
```oro
export fn run() (Int) { fn(d ∈ 0..9) (Int) { d * 2 }(10) }
```

<!-- gen go docs/book/code/integers/no-lambda-arg.oro -->
```
oro: run: the λ at line 1's parameter d is declared in 0..9, and a call passes 10
```

A λ sees the names around it. A name it sees is, for its claim, a parameter it did not write, and
the claim is decided for every value that name may have: a parameter of the definition around it
has its set, so here `k` is in `0..5`, and `n + k` is in `0..14` for every `n` and every `k`:

<!-- file docs/book/code/integers/lambda.oro -->
```oro
export fn run(k ∈ 0..5) (Int) {
    fn(n ∈ 0..9) (0..14) { n + k }(3)
}
```

<!-- gen go docs/book/code/integers/lambda.oro -->
```go
func IntegersRun(v0 int) int {
    return (3 + v0)
}
```

Any other name it sees has no set there (the λ is lifted over the names it sees,
and only the definition's parameters bring their sets), so a claim that holds only by what the
body around it computed is refused, though `j` is `k + 1` and so in `1..6`:

<!-- file docs/book/code/integers/no-lambda-context.oro -->
```oro
export fn run(k ∈ 0..5) (Int) {
    j = k + 1
    fn(n ∈ 0..9) (0..15) { n + j }(3)
}
```

<!-- gen go docs/book/code/integers/no-lambda-context.oro -->
```
oro: the λ at line 3: the body does not establish 0 <= result && result <= 15; its result is [-inf, +inf]
…
```

Say what the claim rests on, as a parameter with its set, and pass the value:

<!-- file docs/book/code/integers/lambda-context.oro -->
```oro
export fn run(k ∈ 0..5) (Int) {
    j = k + 1
    fn(n ∈ 0..9, i ∈ 1..6) (0..15) { n + i }(3, j)
}
```

<!-- gen go docs/book/code/integers/lambda-context.oro -->
```go
func IntegersRun(v0 int) int {
    return (3 + (v0 + 1))
}
```

## What to remember

- **`fn(x) { body }` is a value.** Nothing runs until it is applied.
- **Applying it runs the body with the parameter standing for the argument** (β). That is all a
  function does.
- **Staging is compilation.** The compiler runs each `export`'s body with its inputs unknown, calls
  every function of yours it meets, and writes down only what needs those inputs. What it wrote
  down is the program; a function you defined and called leaves no call.
- **A parameter is a name**, not a literal, not repeated, not qualified, with an optional set
  after `∈`. `_` is one you will not use. The body is always in braces.
- **A name is free or bound**, and a free one must be a definition or the target's. A parameter
  shadows any name but the language's own: `+`, `if`, `len` and the rest are refused as binders.
- **A name means what it meant where it was written.** A function carries its environment, and
  the compiler names binders apart in what it prints.
- **Arity is exact.** No defaults, no named arguments, no partial application; curry by hand.
- **Functions are passed and returned freely at compile time, and none survives it.** A closure, or
  a function crossing an entry point, is refused.
- **An argument is evaluated once, where it is written, in order.** One with an effect shows
  exactly that. A pure one is then tidied: shared if used twice, gone if never read.
- **A line owes what it says, where it says it, read or not.**
- **A block is a function applied**: `{ n = e; body }` is `fn(n) { body }(e)`. A statement is a
  binding nobody reads.
- **A function, named or not, may carry a header**, saying what its parameters and result are.
  That is [chapter 5](integers.md)'s.
- **Integer arithmetic on literals is computed at compile time**, exactly, at any size; `7 / 0`,
  which has no answer, is left, and refused when compiled.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#fn).

Next: [definitions](def.md), what it means to give a term a name.

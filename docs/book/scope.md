# 29. Names and their scope

[Chapter 28](staging.md) ran functions and unfolded definitions. Both rest on a question that Part 1
answered by example and never asked outright: which thing does a name stand for? This chapter asks
it of parameters, of names bound around a function, and of blocks.

The examples are in [code/fn/](code/fn/), run as the last chapter's were.
`go run docs/book/check.go docs/book/scope.md` re-runs every block.

## 29.1 Parameters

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
the name ([chapter 32](def.md)):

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

## 29.2 Bound and free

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

## 29.3 Shadowing, and what a name really is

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

## 29.4 A name means what it meant where it was written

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

## 29.5 Arity is exact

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

JavaScript's leniency has a famous victim, which [chapter 2](functions.md) tells. There are no optional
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

## 29.6 A block is a function, applied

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
the name first. Everything [§30.2](function-values.md#how-often-is-an-argument-evaluated) said about arguments is therefore true of bindings.

- `in_sequence`: each binding sees the ones before it, because each is a function applied inside
  the one before.
- `rebound`: `a = g(a)` does not change `a`. It is a new, inner `a`, shadowing the outer one as in
  [§29.3](#shadowing-and-what-a-name-really-is); and since each is pure and used once, they are printed as `g(f(1))`.
- `a_statement`: an expression on a line of its own is a binding whose name nobody reads. That is
  all of sequencing; there is no `;` operator with a meaning of its own. `shout(1)` stays because
  it has an effect; a pure statement would vanish, after owing what it says ([§30.2](function-values.md#how-often-is-an-argument-evaluated)).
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
language has only the first, for a reason [§32.6](def.md#a-definition-may-not-mention-itself) gives.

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

## What to remember

- **A parameter is a name**, not a literal, not repeated, not qualified, with an optional set
  after `∈`. `_` is one you will not use. The body is always in braces.
- **A name is free or bound**, and a free one must be a definition or the target's. A parameter
  shadows any name but the language's own: `+`, `if`, `len` and the rest are refused as binders.
- **A name means what it meant where it was written.** A function carries its environment, and
  the compiler names binders apart in what it prints.
- **Arity is exact.** No defaults, no named arguments, no partial application; curry by hand.
- **A block is a function applied**: `{ n = e; body }` is `fn(n) { body }(e)`. A statement is a
  binding nobody reads.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#fn).

Next: [chapter 30](function-values.md), Functions as values.

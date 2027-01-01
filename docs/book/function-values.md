# 30. Functions as values

A function is a value ([chapter 28](staging.md)). This chapter is what follows from taking that
seriously: a function given to a function, a function that answers one, how often an argument is
worked out, the one function that cannot be written, and what a function with an effect in it is.

The examples are in [code/fn/](code/fn/), [code/integers/](code/integers/) and
[code/effects/](code/effects/). `go run docs/book/check.go docs/book/function-values.md` re-runs every block.

## 30.1 Functions as arguments, and as results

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

[Chapter 32](def.md) ends by spending this: with nothing but functions and their names it builds booleans,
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
([chapter 1](tour.md) [§1.6](tour.md#functions-vanish-unless-the-compiler-keeps-one)). A set of functions can be written ([chapter 46](proofs.md)), but not here: a host has none of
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
  ([chapter 64](targets.md), [§66.1](callbacks.md#a-function-the-host-calls));
- a window procedure, a λ at a field of a struct that Windows calls with each message
  ([chapter 74](c.md), [§77.2](windows-calls.md#a-function-windows-calls)).

Both are written where the host takes them, so nothing has to remember a run-time value the host
cannot see: what the λ reads from around it is handed to the host's function along with it.

## 30.2 How often is an argument evaluated?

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
[chapter 34](effects.md) is about it.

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
change the program. ([Chapter 44](claims.md) is about how the compiler uses what it knows, and about the case where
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

## 30.3 A function cannot call itself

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
its own name is refused before staging starts ([chapter 32](def.md)). Repetition is `loop`, not
self-reference. ([Chapter 52](induction.md) has functions that do mention themselves. They belong to proofs, and no
program ever runs one.)

## 30.4 A λ carries a header

(This section uses sets, `0..9`, which [chapter 5](integers.md) introduces. It stands here until this
chapter is divided.)

**A λ carries a header too**, and it means what the same header means on a definition: a λ and a
definition differ only by a name ([chapter 32](def.md)), so the compiler gives the λ one, *the λ at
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

## 30.5 A function is a value, whatever is in it

<!-- file docs/book/code/effects/value.oro -->
```oro
fn ignore_it(a) { h(1, 2) }

fn twice(k, v) { h(k(v), k(v)) }

fn pick(c, a, b) { if c { a } else { b } }

fn pick_later(c, a, b) { if c { a() } else { b() } }

export fn never_applied() { ignore_it(fn(v) { shout(v) }) }

export fn applied_twice() { twice(fn(v) { shout(v) }, 3) }

export fn both_run(c) { pick(c, shout(1), whisper(2)) }

export fn one_runs(c) { pick_later(c, fn() { shout(1) }, fn() { whisper(2) }) }
```

<!-- oro tutorial docs/book/code/effects/value.oro -->
```oro
never_applied =
fn() { h(1, 2) }
applied_twice =
fn() { h(shout(3), shout(3)) }
both_run =
fn(c) { a = shout(1); b = whisper(2); if c { a } else { b } }
one_runs =
fn(c) { if c { shout(1) } else { whisper(2) } }
```

- `never_applied`: a function whose body shouts was passed, never applied, and **dropped**.
  Nothing was lost. Writing a function runs nothing.
- `applied_twice`: the same function was **copied**, and there are two shouts. That is right:
  `twice` applies it twice. The function was copied; each *application* happens once.

> **A function is a value.** Its effects happen when it is applied, not when it is written. So a
> function may always be dropped, copied and moved, whatever its body does.

- `both_run`: `pick` looks like `if`, and is not. Its arguments are evaluated before it is
  applied, both of them, and then one *value* is chosen. This is [§35.4](choice-staged.md#if-is-not-a-function)'s lesson again, and with
  effects it is no longer only a matter of wasted work.
- `one_runs`: the cure. Wrap each argument in a function of no parameters, and apply only the one
  chosen. What is passed is now two values, and only one is ever run.

A function of no parameters, written to delay a computation, is called a **thunk**. The word is
Ingerman's (1961), for the way Algol 60's compilers passed an unevaluated argument: as a little
piece of code that had already been "thunk" about. It is the oldest trick for controlling *when*
something happens, and in this language it costs nothing at run time, as the result shows: the
two functions are gone, and what is left is the `if` you would have written by hand.

### The same rule, for a name

[Chapter 32](def.md) ([§28.6](staging.md#a-definition-is-unfolded-not-stored)) refused this, and can now say why:

<!-- file docs/book/code/def/no-effect.oro -->
```oro
noisy = shout(1)

export fn run() { h(noisy, noisy) }
```

<!-- oro tutorial docs/book/code/def/no-effect.oro -->
```
oro: docs/book/code/def/no-effect.oro: the body of noisy is a computation, not a value, so unfolding it would repeat its effects
…
```

A top-level name is an abbreviation, replaced by its definition wherever it appears (δ). That is
copying, and there is no place *before* the copies to do the effect once, since a file's
definitions are not in any order and do not run. So a top-level definition must be a value
(a constant is a value). Every
`fn` is one. Inside a function, `noisy = shout(1)` is fine: a block is in order, and the shout
happens at that line.

## 30.6 A function has an effect if applying it reaches one

You never mark your own functions. Whether applying one has an effect is computed from its body.

<!-- file docs/book/code/effects/journal.oro -->
```oro
pub fn note(n) { shout(n) }

pub fn twice(n) { n + n }
```

<!-- file docs/book/code/effects/inferred.oro -->
```oro
use journal

fn loud(n) { shout(n) }

fn quiet(n) { f(n) }

fn deep(n) { quiet(loud(n)) }

fn ignore_it(a) { h(1, 2) }

export fn calls_quiet() { ignore_it(quiet(5)) }

export fn calls_loud() { ignore_it(loud(5)) }

export fn calls_deep() { ignore_it(deep(5)) }

export fn from_a_module() { ignore_it(journal.note(5)) }

export fn pure_from_a_module() { ignore_it(journal.twice(x())) }
```

<!-- oro tutorial docs/book/code/effects/inferred.oro -->
```oro
calls_quiet =
fn() { h(1, 2) }
calls_loud =
fn() { a = shout(5); h(1, 2) }
calls_deep =
fn() { n = shout(5); h(1, 2) }
from_a_module =
fn() { a = shout(5); h(1, 2) }
pure_from_a_module =
fn() { h(1, 2) }
```

`ignore_it` ignores its argument, so each line shows whether the argument could be dropped.

- `quiet(5)` reaches only `f`. Dropped.
- `loud(5)` reaches `shout`. Kept.
- `deep(5)` reaches `shout` two calls down. Kept, as a block: the shout, then the `f` of it. The
  `f` is dead and still there: the compiler keeps an argument with an effect whole rather than
  taking it apart.
- A module changes nothing. `journal.note` has an effect, `journal.twice` has none, and the
  program using them never had to be told.

The rule is: applying a host operation has an effect unless the target says `pure`; applying a
function of yours has one if evaluating its body does; and a literal, a name or a function, just
standing there, has none.

This is a real limit, and it should be said plainly. Nothing in a definition's header says whether
it has an effect. You cannot write "this function does not print" on a function of yours and have
it checked: effect types were decided against, and [Coming from another language](languages.md#effects) says what was bought with that.

There is one place the word may be asked for, and it is the other way round: a function you
*receive*. A definition that takes a function as a parameter may require a pure one, `c ∈
fn(u ∈ Int, v ∈ Int) (Int) pure`, and then each call owes an argument that reaches no effect.
That is how a sort can reason about its comparator, which must also be proven to stop and to be an
order, and it is [chapter 46](proofs.md)'s, since it needs sets. The word is still a claim about what is called, never a declaration that makes
something so.

## What to remember

- **Functions are passed and returned freely at compile time, and none survives it.** A closure, or
  a function crossing an entry point, is refused.
- **An argument is evaluated once, where it is written, in order.** One with an effect shows
  exactly that. A pure one is then tidied: shared if used twice, gone if never read.
- **A line owes what it says, where it says it, read or not.**
- **A function, named or not, may carry a header**, saying what its parameters and result are.
  That is [chapter 5](integers.md)'s.
- **A function is a value.** Writing one runs nothing, so it may always be copied or dropped. A
  function of no parameters delays a computation: a thunk.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#fn).

Next: [chapter 31](church.md), Everything from nothing.

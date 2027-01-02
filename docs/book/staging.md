# 28. Staging

Part 1 wrote programs and ran them. This part looks underneath: at what the compiler does with a
program before the program runs, and at how a machine holds what the program computes with.

It starts with the smallest part of the language. A program is made of seven kinds of thing
([spec/state.md §1](../spec/state.md)): a name, an integer, a numeral, a string, `true` or `false`, a
function, and an application of one thing to others. Five of those are leaves. **`fn` makes a
function, and application uses one; everything the language does, it does with those two.** A block,
a `loop`, a `case` and a module's definition are all, underneath, a `fn` and an application.

And the compiler's whole method is to run them. It runs the program before the program's inputs
exist, and writes down what it could not do. That is **staging**, and this chapter shows it at work
on functions and on definitions. The examples stop being programs that print: each shows a piece
of a program, and what the compiler wrote down for it.

## 28.1 The seven stages

Between the file and the host's source the compiler does seven things, in order. Each can refuse
the program, and a refusal says which stage it came from by what it talks about. Here are the
seven, each with a program it stops.

**1. Reading.** The text becomes a tree of the language's forms. Only the spelling is checked: a
missing operand, an unbalanced brace. The book names a file the reader refuses `.oro.txt`, since it
is not yet a program:

<!-- file docs/book/code/compile/no-read.oro.txt -->
```oro
export fn run() (Int) { 1 + }
```

<!-- oro go docs/book/code/compile/no-read.oro.txt -->
```
oro: docs/book/code/compile/no-read.oro.txt: line 1: "}" begins no expression
```

**2. Loading.** The modules named by `use` are read, and every name is resolved: to a parameter,
a definition, a module's member, or something the target provides. A name that is none of these
is refused, even in code nothing calls:

<!-- file docs/book/code/compile/no-name.oro -->
```oro
export fn run() (Int) { totl + 1 }
```

<!-- oro go docs/book/code/compile/no-name.oro -->
```
oro: docs/book/code/compile/no-name.oro: in run, line 1: totl is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

**3. Staging.** This is the step the whole language is built around, and it is simpler than its
name. *The compiler runs your program.* It starts at each `export` and does what the lines say,
in order, exactly as an interpreter would. The one difference is that the program's inputs are
not there yet: `n` is "some integer from 0 to 100", not 20. So wherever a line needs a value that
only the real run will have, the compiler cannot do the line, and instead *writes it down*, as an
instruction for later. Everything else it does on the spot. A function you wrote is called and its
body run; a computation on known values is computed; a choice whose condition is known takes its
arm.

When it reaches the end, what has been written down is the program that is left to run, called
the **residual**. Your functions are not in it, because they have been run. This chapter and the seven after it are about this step. A function given the wrong number of arguments stops here, as it would stop an
interpreter:

<!-- file docs/book/code/compile/no-arity.oro -->
```oro
export fn run() { fn(a, b) { a }(1) }
```

<!-- oro go docs/book/code/compile/no-arity.oro -->
```oro
run =
oro: docs/book/code/compile/no-arity.oro: run, line 1: a function of 2 argument(s) is given 1
```

What the compiler writes down is in its own notation, the **IR** (for *intermediate
representation*), the same for every target: values numbered `%0`, `%1`, …, each with the set it
is known to lie in. `oro gen -ir=FILE` writes it out. For `twice_plus`, `%0` is `n`, and the four
`val` lines are the arithmetic that could not be done without it:

```bash
oro gen -ir=twice.ir -name=compile twice.oro
```

<!-- ir go docs/book/code/compile/twice.oro -->
```
(ir 1
  (target go)
  (stage P)
  (ops const add mul yield)
  (func compile-twice-plus (params (%0 (int 0 100))) (results int)
…
      (val (%1 (int 2 2)) (const 2))
      (val (%2 (int 0 200)) (mul exact %0 %1))
      (val (%3 (int 1 1)) (const 1))
      (val (%4 (int 1 201)) (add exact %2 %3))
      (yield %4))))
```

Some values exist only while the compiler runs: a function is one. It can be called, passed and
returned as often as you like during staging. It cannot be *written down*, because a host would
have to build it at run time, as a closure. A program that would hand one to the real run is
refused here:

<!-- file docs/book/code/compile/no-closure.oro -->
```oro
fn scale(k) { fn(v) { v * k } }

export fn make(k ∈ 0..10) { scale(k) }
```

<!-- gen go docs/book/code/compile/no-closure.oro -->
```
oro: make: a function is a value of staging, and here the program would hold one (closures-direction.md)
```

**4. Proving the claims.** A header's sets, `n ∈ 0..100` and the result's `(0..150)`, are claims.
During staging each became a line of its own in what was written down: *this must hold here.*
Now the compiler proves each one or refuses the program. (A flag, `-checked`, asks for a third
ending: what is not proven is tested while the program runs. [chapter 6](refusals.md) shows it and [§50.2](edge.md#sound-and-not-complete) explains
it.) This one says the result is at most 150,
and `n * 2` reaches 200:

<!-- file docs/book/code/compile/no-claim.oro -->
```oro
export fn grow(n ∈ 0..100) (0..150) { n * 2 }
```

<!-- gen go docs/book/code/compile/no-claim.oro -->
```
oro: grow, line 1: the body does not establish 0 <= result && result <= 150; its result is [0, 200]
```

A refusal opens with where it is: the function, and the line of the program it is about. Here
that is the line of what the body answers.

A program with several mistakes is told all of them in one run, each on its own line, in the
order of the program's lines. Three functions, each wrong in its own way:

<!-- file docs/book/code/compile/no-several.oro -->
```oro
fn twice(n ∈ 0..100) { n * 2 }

export fn grow(n ∈ 0..100) (0..150) { twice(n) }

export fn far(k ∈ 0..9) { twice(500) + k }

export fn chain(k ∈ 0..9) {
    a = twice(300)
    b = twice(a)
    b + k
}
```

<!-- gen go docs/book/code/compile/no-several.oro -->
```
oro: grow, line 3: the body does not establish 0 <= result && result <= 150; its result is [0, 200]
  known: 0 <= n, n <= 100
  false at: n = 76
oro: far, line 5: twice's parameter n is declared in 0..100, and a call passes 500
oro: chain, line 8: twice's parameter n is declared in 0..100, and a call passes 300
```

Three lines for three mistakes, so one compile is enough to see them all. Now look at what is
*not* there. Line 9 calls `twice(a)`, and `a` would be 600, well past 100. Nothing is said of
it, on purpose: line 8 was refused, so `a` has no value, and nothing is known of whatever reads
it. A mistake that only follows from another is never reported. Mend line 8 with a number that
`twice` accepts, and line 9 gets its turn:

<!-- part docs/book/code/compile/no-several-mended.oro -->
```oro
    a = twice(80)
    b = twice(a)
```

<!-- gen go docs/book/code/compile/no-several-mended.oro -->
```
oro: grow, line 3: the body does not establish 0 <= result && result <= 150; its result is [0, 200]
  known: 0 <= n, n <= 100
  false at: n = 76
oro: far, line 5: twice's parameter n is declared in 0..100, and a call passes 500
oro: chain, line 9: twice's parameter n is declared in 0..100, and a call passes 160
```

Now `a` is 160, a value the compiler knows, and it is too large for the second call. The list
stops at ten refusals and then says how many more there are. A file that cannot be read at all
(stage 1) gets one message only, since nothing after a misread line can be trusted.

**5. Deciding.** Each integer operation is proven to stay inside the machine word, or held as an
integer of any size, and each loop is proven to end where it can be. `(int 0 200)` above is that
proof for `n * 2`, and `mul exact` its consequence: the multiplication cannot overflow, so it is one
machine instruction. This is what `oro gen`'s note counts, *2 of 2 integer operations bounded*, and what
`oro check` lists. The note counts what the program wrote: an operation or a loop is counted once,
however many calls it ends up copied into, and it counts as proven only if it is proven at every
one of them. The same decision chooses each value's representation, so the Java signature
below has an `int` parameter, since `n` fits one, and a `long` result, since the result is declared
`Int`.

**6. Printing.** One printer per host writes the IR as that host's source. Four are the compiler's own. A target
may name another, a program in this language, which [chapter 70](printer.md) writes:

<!-- gen browser docs/book/code/compile/twice.oro -->
```javascript
export function compileTwicePlus(v0) {
    return ((v0 * 2) + 1);
}
```

<!-- gen java docs/book/code/compile/twice.oro -->
```java
    public static long compileTwicePlus(int v0) {
        final int v2 = (v0 * 2);
        final int v4 = (v2 + 1);
        return v4;
    }
```

<!-- gen windows docs/book/code/compile/twice.oro -->
```llvm
define i64 @compile_twice_plus(i64 range(i64 0, 101) %v0) #0 {
```

`range(i64 0, 101)` is the proof from stage 5 handed to LLVM, so its optimizer may use it too.

**7. The host's own compiler.** `oro build` hands the printed source to `go build`, to `javac`, to
`clang` and `lld-link`, or, for JavaScript, writes the module `node` will run. Nothing of the language's
is left at run time: no runtime library, no garbage collector of its own.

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
  the exported ones, and naming is [chapter 32](def.md). `export fn one() { e }` is a function of
  nothing whose body is `e`, so its output reads `fn() { … }` with what `e` became inside.
- **`tutorial` is a target that exists to teach**
  ([targets/tutorial.oro](../../targets/tutorial.oro)). It supplies arithmetic, and six names we
  know nothing about: `f` and `g` take one argument, `h` takes two, and `x()`, `y()`, `z()` stand
  for a value from outside. The compiler cannot run them, so they stay in the output and show
  its *shape*. It also has `shout`, which has a side effect, for [§30.2](function-values.md#how-often-is-an-argument-evaluated).
- **A file whose name begins `no-` is meant to be refused**, and its refusal is printed. One the
  *reader* refuses, before any meaning is involved, ends in `.oro.txt`.

`go run docs/book/check.go docs/book/staging.md` re-runs every block in this chapter and compares.
Checked 2026-12-23.

## 28.2 A function is a value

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
  any value, which is [§30.1](function-values.md#functions-as-arguments-and-as-results).

This is the λ of Alonzo Church's λ-calculus, `λn. n × n`, with the binder spelled `fn` and the body
in braces. Church published it in 1936 as an answer to a question in logic, what it means for a
function to be computable at all, a few months before Alan Turing, who then came to study under
him, answered the same question with a machine. Nobody had a computer to run either on. Every programming language since
has had Church's two ideas in it somewhere; this one has almost nothing else.

## 28.3 Applying it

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

## 28.4 What is computed, and what waits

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
`n` stands; it was bound once, as `n = x()`. [§30.2](function-values.md#how-often-is-an-argument-evaluated) is about exactly when that happens.

## 28.5 The compiler runs a body before its inputs exist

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
integer arrives*. The inner function was called, as [§28.3](#applying-it)'s was; the multiplication could not be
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

## 28.6 Naming a term

<!-- file docs/book/code/def/name.oro -->
```oro
fn square(n) { n * n }

cube = fn(n) { n * n * n }

two = 2

export fn run() { h(square(two), cube(two)) }
```

<!-- oro tutorial docs/book/code/def/name.oro -->
```oro
run =
fn() { h(4, 8) }
```

Three definitions and one use of each. Using a name is the same as writing its term, so
`square(two)` is `fn(n) { n * n }(2)`, a call the compiler makes: `2 * 2`, which is `4`.

- `fn square(n) { … }` and `cube = fn(n) { … }` are one form in two spellings. The first is the
  usual one for a function, and it is the way mathematics writes an equation, *f(n) = n²*.
- A definition's term need not be a function. `two` is a number.
- **A definition is not a computation.** It contributes a name to the file. Nothing happens
  because it is there, and `oro` printed only `run`.

A file holds declarations and nothing else. An expression on its own at the top level has nowhere
to go:

<!-- file docs/book/code/def/no-bare.oro.txt -->
```oro
h(1, 2)

export fn run() { 1 }
```

<!-- oro tutorial docs/book/code/def/no-bare.oro.txt -->
```
oro: docs/book/code/def/no-bare.oro.txt: line 1: "h" begins no declaration; a file holds fn, set, use, module and NAME = e (ADR 0064)
```

## 28.7 A definition is unfolded, not stored

This is the one that surprises people, so here it is early.

<!-- file docs/book/code/def/unfold.oro -->
```oro
one = 1

two = h(one, one)

four = h(two, two)

export fn run() { four }
```

<!-- oro tutorial docs/book/code/def/unfold.oro -->
```oro
run =
fn() { h(h(1, 1), h(1, 1)) }
```

`h(1, 1)` is there **twice**. `two` is not a variable holding a value that was computed once; it
is a name for the term `h(one, one)`, and each use of the name is replaced by the term. That
replacement is δ:

```
name   ⟶   the term it is defined as
```

Compare a name bound in a block, which [chapter 28](staging.md) showed is an application and is shared:

<!-- file docs/book/code/def/share.oro -->
```oro
costly = h(1, 2)

export fn at_the_top() { h(costly, costly) }

export fn in_a_block() { c = h(1, 2); h(c, c) }
```

<!-- oro tutorial docs/book/code/def/share.oro -->
```oro
at_the_top =
fn() { h(h(1, 2), h(1, 2)) }
in_a_block =
fn() { c = h(1, 2); h(c, c) }
```

The two sources read alike and mean different programs. **A definition is copied; a binding is
shared.** Both are written `name = term`, and what tells them apart is where they stand: at a
file's top level, or inside braces.

> **Which do you want?** For a function, a definition: copying a function is how it disappears
> into its uses. For a constant, a definition: copying `64` costs nothing. For a piece of *work*
> you want done once, a binding in a block, at the place the work belongs.

The compiler does not let the difference become a wrong answer. If a definition's term has an
effect, copying it would repeat the effect, so it is refused:

<!-- file docs/book/code/def/no-effect.oro -->
```oro
noisy = shout(1)

export fn run() { h(noisy, noisy) }
```

<!-- oro tutorial docs/book/code/def/no-effect.oro -->
```
oro: docs/book/code/def/no-effect.oro: the body of noisy is a computation, not a value, so unfolding it would repeat its effects
  Give it an empty parameter list — fn noisy() { … } — and apply it,
  or bind it in a block at the point of use.
```

C programmers know the wrong answer this prevents, because C's abbreviations allow it. A C macro
is also a name replaced by its text:

```c
#define SQUARE(x) ((x) * (x))

int n = 3;
int s = SQUARE(n++);   /* ((n++) * (n++)) */
```

The author meant *square n, then add one to it*. The text says to increment twice, and what `s` and
`n` hold afterwards the C standard declines to say. Every C textbook has warned about it since the
1970s and every large C program has met it anyway, because the call looks exactly like a function
call. Here the copying is the same and the accident cannot happen: a term whose copies would differ
from one evaluation is not allowed to be a definition.

The message names both repairs, and they are different programs:

<!-- file docs/book/code/def/effect.oro -->
```oro
fn noisy() { shout(1) }

export fn run() { h(noisy(), noisy()) }

export fn once() { n = noisy(); h(n, n) }
```

<!-- oro tutorial docs/book/code/def/effect.oro -->
```oro
run =
fn() { h(shout(1), shout(1)) }
once =
fn() { n = shout(1); h(n, n) }
```

A function may always be copied, because copying one runs nothing; the effect happens where it is
*applied*. `run` applies it twice and shouts twice, which is what it says. `once` applies it once
and uses the answer twice.

## 28.8 What reaches the host

`export` marks the definitions a host can call. `oro` prints them; a real target emits one host
function for each.

<!-- file docs/book/code/def/exports.oro -->
```oro
export limit = 64

export fn double(n) { n * 2 }

fn used(n) { h(n, limit) }

fn never_used(n) { g(n) }

export fn run() { used(1) }
```

<!-- oro tutorial docs/book/code/def/exports.oro -->
```oro
limit =
64
double =
fn(n) { n * 2 }
run =
fn() { h(1, 64) }
```

`used` is inside `run`, unfolded. `never_used` is nowhere. **A definition that is not exported
exists only in the places it was used.**

That file is the tutorial target's: `h` and `g` are names only it has, so a real target refuses it at
`never_used`, which is checked though nothing calls it ([§32.3](def.md#every-definition-is-checked)). The same exports in a file of the
language's own operations, compiled for Go:

<!-- file docs/book/code/def/exports-host.oro -->
```oro
export limit = 64

export fn double(n ∈ 0..100) (Int) { n * 2 }

export fn run() (Int) { limit + 1 }
```

<!-- gen go docs/book/code/def/exports-host.oro -->
```go
func DefDouble(v0 int) int {
    return (v0 * 2)
}

func DefLimit() int {
    return 64
}

func DefRun() int {
    return 65
}
```

One host function per export. An exported value is a function of no arguments that returns it,
`DefLimit()`. And on a real target an export's parameter carries its set, `n ∈ 0..100`: the host
calls it with an argument nothing in the program has seen, and the set is what the compiler knows
of it. Without one, `n * 2` could be any integer, and the word cannot be shown to hold it
([chapter 5](integers.md), [§6.5](refusals.md#a-header-carries-claims)). Here is what becomes of definitions that are not exported, compiled for Go:

<!-- file docs/book/code/def/emitted.oro -->
```oro
cap = 100

fn clamp(n) { if n > cap { cap } else { n } }

fn nobody_calls_this(n) { n + 1 }

export fn small(n ∈ 0..1000) (0..100) { clamp(n) }

export fn halved(n ∈ 0..1000) (0..100) { clamp(n / 2) }
```

<!-- gen go docs/book/code/def/emitted.oro -->
```go
func DefHalved(v0 int) int {
    v2 := (v0 >> 1)
    if (v2 > 100) {
        return 100
    }
    return v2
}
…
func DefSmall(v0 int) int {
    if (v0 > 100) {
        return 100
    }
    return v0
}
```

Two exports, two Go functions. There is no `clamp`, no `cap` and no `nobody_calls_this`: the
constant is the literal `100` in each place, and `clamp`'s body is in both. Each copy was then
compiled for where it stands, which is why one of them begins with a shift.

**Copying is real**, and you should know its price. A definition with a loop in it, used twice:

<!-- file docs/book/code/def/copies.oro -->
```oro
fn sum_below(n ∈ 0..65536) (Int) {
    loop i = 0, acc = 0 {
        i < n -> again(i + 1, acc + i)
        else  -> acc
    }
}

export fn both(a ∈ 0..65536, b ∈ 0..65536) (Int) { sum_below(a) - sum_below(b) }
```

<!-- gen go docs/book/code/def/copies.oro -->
```go
func DefBoth(v0 int, v1 int) int {
    var v5 int = 0
    var v6 int = 0
    for ; ; v5 = (v5 + 1) {
        if (v5 < v0) {
            v6 = (v6 + v5)
            continue
        }
        break
    }
    var v18 int = 0
    var v19 int = 0
    for ; ; v18 = (v18 + 1) {
        if (v18 < v1) {
            v19 = (v19 + v18)
            continue
        }
        break
    }
    return (v6 - v19)
}
```

Two loops, because the name was used twice. Nothing ran twice that the source did not ask to run
twice; what doubled is the *code*. For most definitions that is the right trade: no call, and
each copy proven and optimized for its own arguments. Where it is not, the compiler makes one host
function of a definition, where it can prove that this changes no answer and no verdict. The source
says nothing either way, and means the same.

It does so in a program of some size: a hundred statements or more, counted with every call written
out. This one counts primes six times:

<!-- file docs/book/code/def/once.oro -->
```oro
fn divides(d ∈ 2..1000, n ∈ 2..1000) (Bool) { n % d == 0 }

fn prime(n ∈ 2..1000) (Bool) {
    loop d = 2 {
        d * d > n     -> true
        divides(d, n) -> false
        else          -> again(d + 1)
    }
}

fn primes_to(n ∈ 0..1000) (Int) {
    loop k = 2, count = 0 {
        k > n    -> count
        prime(k) -> again(k + 1, count + 1)
        else     -> again(k + 1, count)
    }
}

export fn six(t ∈ Array(0..1000)) (Int) where len(t) == 6 {
    primes_to(t[0]) + primes_to(t[1]) + primes_to(t[2]) + primes_to(t[3]) + primes_to(t[4]) + primes_to(t[5])
}
```

<!-- gen go docs/book/code/def/once.oro -->
```go
note: six: 10 of 10 integer operations bounded; 2 of 2 loop(s) proven terminating
…
func DefPrime(v0 int) bool {
…
func DefPrimesTo(v0 int) int {
    var v4 int = 2
    var v5 int = 0
    for ; ; v4 = (v4 + 1) {
        if (v4 > v0) {
            break
        }
        if (DefPrime(v4)) {
            v5 = (v5 + 1)
            continue
        }
        continue
    }
    return v5
}

func DefSix(v0 []uint16) int {
    return (((((int(DefPrimesTo(int(v0[0]))) + int(DefPrimesTo(int(v0[1])))) + int(DefPrimesTo(int(v0[2])))) + int(DefPrimesTo(int(v0[3])))) + int(DefPrimesTo(int(v0[4])))) + int(DefPrimesTo(int(v0[5]))))
}
```

One function for each of the two, and six calls. `divides` is a line, and stays written where it is
called. The compiler takes what the six calls pass, any number in `0..1000`, and decides the body
once, for exactly those.

Below a hundred statements Go, JavaScript and Java get every copy. Windows, whose LLVM IR the
compiler writes with functions of its own, compares the finished code instead: two pieces of one
text, unless they are very short, become one function. With four calls the program is a small one:

<!-- file docs/book/code/def/kept.oro -->
```oro
fn divides(d ∈ 2..1000, n ∈ 2..1000) (Bool) { n % d == 0 }

fn prime(n ∈ 2..1000) (Bool) {
    loop d = 2 {
        d * d > n     -> true
        divides(d, n) -> false
        else          -> again(d + 1)
    }
}

fn primes_to(n ∈ 0..1000) (Int) {
    loop k = 2, count = 0 {
        k > n    -> count
        prime(k) -> again(k + 1, count + 1)
        else     -> again(k + 1, count)
    }
}

export fn four(a ∈ 0..1000, b ∈ 0..1000, c ∈ 0..1000, d ∈ 0..1000) (Int) {
    primes_to(a) + primes_to(b) + primes_to(c) + primes_to(d)
}
```

<!-- gen windows docs/book/code/def/kept.oro -->
```llvm
note: four: 8 of 8 integer operations bounded; 2 of 2 loop(s) proven terminating
…
  %v4 = call i64 @"primes_to~1a4e495bde"(i64 %v0)
  %v5 = call i64 @"primes_to~1a4e495bde"(i64 %v1)
…
define internal range(i64 0, 1000) i64 @"primes_to~1a4e495bde"(i64 range(i64 0, 1001) %v0) #0 {
```

The name after `~` is made of the code itself. For Go the same file is four pairs of loops in one
function. The note still says two loops and eight operations, because it counts what the program
wrote ([chapter 0](compiling.md)), each proven at every call it is copied into:

<!-- gen go docs/book/code/def/kept.oro -->
```go
note: four: 8 of 8 integer operations bounded; 2 of 2 loop(s) proven terminating
```

A definition can also be an alias, which costs nothing and leaves no trace:

<!-- file docs/book/code/def/alias.oro -->
```oro
fn square(n) { h(n, n) }

area = square

export fn run() { area(3) }
```

<!-- oro tutorial docs/book/code/def/alias.oro -->
```oro
run =
fn() { h(3, 3) }
```

## What to remember

- **`fn(x) { body }` is a value.** Nothing runs until it is applied.
- **Applying it runs the body with the parameter standing for the argument** (β). That is all a
  function does.
- **Staging is compilation.** The compiler runs each `export`'s body with its inputs unknown, calls
  every function of yours it meets, and writes down only what needs those inputs. What it wrote
  down is the program; a function you defined and called leaves no call.
- **Integer arithmetic on literals is computed at compile time**, exactly, at any size; `7 / 0`,
  which has no answer, is left, and refused when compiled.
- **A definition names a term**: `name = term`, or `fn name(…) { … }` for a function. There is no
  keyword, and it is not a computation.
- **δ: a name is replaced by its term, at every use.** A definition is copied; a binding in a
  block is shared.
- **A definition with an effect in it is refused**, since copying it would repeat the effect. Make
  it a function, or bind it where it is used.
- **Only `export`s reach the host** as functions of their own. Every other definition exists only
  where it was used, and a definition used twice is code written twice, except where windows keeps
  one called several times as a function, which changes no answer.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#fn).

Next: [chapter 29](scope.md), Names and their scope.

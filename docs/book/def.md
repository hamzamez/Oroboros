# 3. Definitions

[Chapter 2](fn.md) was about `fn`, which makes a function and gives it no name. This chapter is
the second brick: **giving a term a name.** It is a smaller step than it sounds, and a stranger
one, because a name here is not what it is in most languages. It is not a variable, not a memory
location, and not a function the program calls. It is an abbreviation.

There is no keyword for it. A definition is written the way mathematics writes one, a name and
what it stands for:

```oro
two = 2                      // a value
fn square(n) { n * n }       // a function; the same as  square = fn(n) { n * n }
```

Inside the compiler this form is called `def`, and the rule that uses one is called **δ**. Those
two words are all this chapter adds to [chapter 2](fn.md)'s β.

The examples are files in [code/def/](code/def/), run as [chapter 2](fn.md)'s were:

```bash
oro stage -target=tutorial name.oro
```

`oro stage` runs each `export` as far as it can and prints what is left. The `tutorial` target supplies arithmetic,
the opaque functions `f`, `g` (one argument) and `h` (two), the opaque values `x()`, `y()`, `z()`,
and `shout`, which has an effect. A file named `no-…` is meant to be refused; one the reader
itself refuses ends in `.oro.txt`. `go run docs/book/check.go docs/book/def.md` re-runs every
block. Checked 2026-12-23.

---

## 3.1 Naming a term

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

## 3.2 Order does not matter

<!-- file docs/book/code/def/order.oro -->
```oro
export fn run() { outer(4) }

fn outer(n) { inner(n) }

fn inner(m) { h(m, 3) }
```

<!-- oro tutorial docs/book/code/def/order.oro -->
```oro
run =
fn() { h(4, 3) }
```

A file's definitions are a **set**, not a sequence. Use a name before its definition, and put
definitions in whatever order reads best; there are no forward declarations and no prototypes.
This is the difference from a block ([§2.12](fn.md#a-block-is-a-function-applied)), whose bindings are applications, one inside the
other, and so are ordered.

Here is what that means. In a block, a name is bound on the lines below the one that binds it, to
the block's end, and nowhere above. Use one on a line above its binding, and it is not bound there:

<!-- file docs/book/code/def/no-block-order.oro -->
```oro
export fn reversed() {
    b = h(a, 2)
    a = f(1)
    b
}
```

<!-- oro tutorial docs/book/code/def/no-block-order.oro -->
```
oro: docs/book/code/def/no-block-order.oro: in reversed, line 2: a is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

The same two lines the other way round work. [§2.12](fn.md#a-block-is-a-function-applied) said a block is a function applied, `{ n = e;
body }` is `fn(n) { body }(e)`, and writing the block out that way shows why the order is the
meaning:

<!-- file docs/book/code/def/block-order.oro -->
```oro
export fn written_in_order() {
    a = f(1)
    b = h(a, 2)
    b
}

export fn as_functions() { fn(a) { fn(b) { b }(h(a, 2)) }(f(1)) }
```

<!-- oro tutorial docs/book/code/def/block-order.oro -->
```oro
written_in_order =
fn() { h(f(1), 2) }
as_functions =
fn() { h(f(1), 2) }
```

The two are one term. Each binding is a `fn` whose body is everything below it, so `h(a, 2)` sits
inside `fn(a)`, where `a` is bound. Reversed, it would be `fn(b) { fn(a) { b }(f(1)) }(h(a, 2))`:
`h(a, 2)` is now the *argument* of the outer function, outside `fn(a)`, and nothing there binds
`a`.

So a name used above its binding means whatever it meant outside the block. With a definition `a`
in the file, the reversed block compiles, and its `h(a, 2)` reads the definition, not the block's
`a`, which is then used by nothing:

<!-- file docs/book/code/def/block-outer.oro -->
```oro
a = 7

export fn reversed() {
    b = h(a, 2)
    a = f(1)
    b
}
```

<!-- oro tutorial docs/book/code/def/block-outer.oro -->
```oro
reversed =
fn() { h(7, 2) }
```

The block's own `a = f(1)` is gone: `f` is pure, and its result is read by nothing ([§2.11](fn.md#how-often-is-an-argument-evaluated)).

The order is also what lets a block bind a name again. Each `a` below is a new, inner one, and each
line reads the one bound above it:

<!-- file docs/book/code/def/block-rebound.oro -->
```oro
export fn rebound() {
    a = f(1)
    a = h(a, a)
    a
}
```

<!-- oro tutorial docs/book/code/def/block-rebound.oro -->
```oro
rebound =
fn() { a = f(1); h(a, a) }
```

A file can do neither. Its definitions are all in scope everywhere in it at once, so there is no
"above" for a use to be on, and no "the one before" for a second definition of a name to replace:
a name is defined once in a file, and [§3.4](#what-can-be-a-name) shows the second refused.

| | a block's bindings | a file's definitions |
|---|---|---|
| what they are | applications, one inside the next | a set of names, each with its term |
| a name is in scope | below its binding, to the block's end | in the whole file |
| used before it is written | not bound there: refused, or the outer meaning | fine |
| the same name twice | the second shadows the first, below it | refused |

## 3.3 A definition is unfolded, not stored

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

Compare a name bound in a block, which [chapter 2](fn.md) showed is an application and is shared:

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

## 3.4 What can be a name

The rules are a parameter's ([§2.4](fn.md#parameters)): a letter or `_`, then letters, digits and `_`, an optional
final `?`. Letters are Unicode's.

<!-- file docs/book/code/def/unicode.oro -->
```oro
Δ = 3

half_Δ = Δ / 2

fn small?(n) { n < half_Δ }

export fn run() { small?(0) }
```

<!-- oro tutorial docs/book/code/def/unicode.oro -->
```oro
run =
fn() { true }
```

(`3 / 2` is `1`: `/` is integer division.) What a definition's name may not be:

**A literal, a qualified name, or a name with a hyphen.** Each is refused by the reader in the same
words, since none of them begins a declaration: `a.b` is a member of *another* module, and
`half-x` is `half` minus `x`.

<!-- file docs/book/code/def/no-literal.oro.txt -->
```oro
1 = 2

export fn run() { 1 }
```

<!-- oro tutorial docs/book/code/def/no-literal.oro.txt -->
```
oro: docs/book/code/def/no-literal.oro.txt: line 1: "1" begins no declaration; a file holds fn, set, use, module and NAME = e (ADR 0064)
```

<!-- file docs/book/code/def/no-qualified.oro.txt -->
```oro
a.b = 2

export fn run() { 1 }
```

<!-- oro tutorial docs/book/code/def/no-qualified.oro.txt -->
```
oro: docs/book/code/def/no-qualified.oro.txt: line 1: "a" begins no declaration; a file holds fn, set, use, module and NAME = e (ADR 0064)
```

<!-- file docs/book/code/def/no-hyphen.oro.txt -->
```oro
half-x = 3

export fn run() { 1 }
```

<!-- oro tutorial docs/book/code/def/no-hyphen.oro.txt -->
```
oro: docs/book/code/def/no-hyphen.oro.txt: line 1: "half" begins no declaration; a file holds fn, set, use, module and NAME = e (ADR 0064)
```

**A name already defined.**

<!-- file docs/book/code/def/no-twice.oro -->
```oro
fn sq(n) { n * n }

fn sq(n) { n + n }

export fn run() { sq(1) }
```

<!-- oro tutorial docs/book/code/def/no-twice.oro -->
```
oro: docs/book/code/def/no-twice.oro: sq is defined twice
```

There is no redefinition and no "last one wins". A name means one thing in a file, and there is
no overloading either: `sq` cannot be one function on integers and another on strings.

**A name the language owns.** `len`, `if` and the operators are among the language's
own vocabulary, the same on every target, and a program may not redefine them:

<!-- file docs/book/code/def/no-language.oro -->
```oro
len = 3

export fn run() { len }
```

<!-- oro tutorial docs/book/code/def/no-language.oro -->
```
oro: docs/book/code/def/no-language.oro: the program defines len, which is the language's own: J's reader writes its constructs with these names (`if c { a } else { b }` is `if`, `a + b` is `+`), so a definition would capture them in its module or be ignored beside the target's. A definition introduces a fresh name; choose another
```

That includes the operators. The backquotes in `` `+` `` are only its spelling, so `` `+` `` is the
very name `a + b` is written with ([§2.6](fn.md#shadowing-and-what-a-name-really-is) shows `` `+`(1, 2) `` is `3`). [§2.6](fn.md#shadowing-and-what-a-name-really-is) refused a *parameter*
named `` `+` ``, which would have changed what `a + b` means inside one function. A *definition* of
`+` would change it in every line of the file, and is refused for the same reason: a definition
introduces a fresh name, as a binder does.

<!-- file docs/book/code/def/no-operator.oro -->
```oro
fn `+`(p, q) { p - q }

export fn run() { 10 + 1 }
```

<!-- oro tutorial docs/book/code/def/no-operator.oro -->
```
oro: docs/book/code/def/no-operator.oro: the program defines `+`, which is the language's own: J's reader writes its constructs with these names (`if c { a } else { b }` is `if`, `a + b` is `+`), so a definition would capture them in its module or be ignored beside the target's. A definition introduces a fresh name; choose another
```

**There is no operator overloading**, and this is where it is refused.

## 3.5 Every definition is checked

A definition's body follows [§2.5](fn.md#bound-and-free)'s rule: each free name must be a parameter, a definition, or the
target's. And it is checked whether or not anything uses it.

<!-- file docs/book/code/def/no-helper.oro -->
```oro
fn helper(n) { n + qq }

export fn run() { 1 * 2 }
```

<!-- oro tutorial docs/book/code/def/no-helper.oro -->
```
oro: docs/book/code/def/no-helper.oro: in helper, line 1: qq is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

`run` never mentions `helper`. A typo in a function you have not called yet is still a typo.

## 3.6 Which meaning a name has

Three things can give a name its meaning. When more than one does, the nearest wins.

<!-- file docs/book/code/def/shadow.oro -->
```oro
fn double(n) { h(n, 2) }

export fn plain() { double(5) }

export fn a_parameter() { fn(double) { double(5) } }

export fn a_binding() { double = f; double(5) }
```

<!-- oro tutorial docs/book/code/def/shadow.oro -->
```oro
plain =
fn() { h(5, 2) }
a_parameter =
fn() { fn(double) { double(5) } }
a_binding =
fn() { f(5) }
```

- In `plain`, `double` is the definition, and it unfolded.
- In `a_parameter`, `double` is the parameter. Nothing unfolds: the definition is not what is
  meant there.
- In `a_binding`, `double` is the block's binding, which is a parameter too ([§2.12](fn.md#a-block-is-a-function-applied)).

> **A parameter or a binding beats a definition.**

Nothing warns you when this happens, and that is a decision ([def.md §11](../spec/def.md)): the
meaning is the same on every target, and a program that shadows by mistake usually fails to type
check a line later. Prefer distinct names. The one shadowing that is refused is of a name the
language owns, `+` or `if`, as [§2.6](fn.md#shadowing-and-what-a-name-really-is) showed for a parameter: that is no name being shadowed but a
construct being captured.

The third thing that can supply a name is the target, and there the order runs the other way.

## 3.7 The target's own beats a definition, and that is the design

`f` is one of the `tutorial` target's own names. Define it anyway:

<!-- file docs/book/code/def/override.oro -->
```oro
fn f(n) { n * 2 }

export fn run() { f(5) }
```

<!-- oro tutorial docs/book/code/def/override.oro -->
```oro
note: f is defined here and provided natively by target "tutorial"; the target's is used
run =
fn() { f(5) }
```

The definition was not used. δ does not unfold a name the target provides, and the note is the
compiler saying so. That looks like a trap. It is the central mechanism of the language, and here
it is doing its work, on two targets that differ by one declaration
([targets/tutorial.oro](../../targets/tutorial.oro) and
[targets/tutorial-native.oro](../../targets/tutorial-native.oro)).

A library defines `area` out of arithmetic every target has ([code/geometry.oro](code/geometry.oro)):

<!-- part docs/book/code/geometry.oro -->
```oro
pub fn area(w, h) { w * h }
```

A program uses the library, and names no target ([code/box.oro](code/box.oro)):

<!-- part docs/book/code/box.oro -->
```oro
use geometry

export fn box(w, h) { geometry.area(w, h) }
```

On a target with no `geometry.area` of its own, the definition unfolds:

<!-- oro tutorial docs/book/code/box.oro -->
```oro
box =
fn(w, h) { w * h }
```

On a target that provides `geometry.area`, the same two files stop one step earlier:

<!-- oro tutorial-native docs/book/code/box.oro -->
```oro
note: geometry.area is defined here and provided natively by target "tutorial-native"; the target's is used
box =
fn(w, h) { geometry.area(w, h) }
```

[Chapter 2](fn.md) said the compiler writes down only what it cannot run, the target's own operations.
This is the other half of that sentence: **which names are the target's own is the target's
choice**, so the same program leaves different things on different targets, each run as far as
that target needs.

> **A definition is the fallback for a target that lacks the name.** Where a host already has the
> operation, tuned and native, the program reaches it; where it does not, the definition is the
> implementation.

That is how one source file becomes idiomatic code on four hosts without a line of it mentioning
a host. It is reported as a note, not an error, because being overridden is the intended outcome;
and it is reported at all because the file that decides it is one your program never names.

**One family of names is not the target's to offer.** A target that prints code also declares how
it *represents* integers. Go's has a function spelled `big_of`, the inclusion of a machine word into
its big integers, and the compiler writes calls to it after your program's meaning is fixed. It is
how the target works, not something it offers you, so a program cannot reach it:

<!-- file docs/book/code/def/no-realization.oro -->
```oro
use io

export fn main() { io.print_int(big_of(5)) }
```

<!-- build go docs/book/code/def/no-realization.oro -->
```
oro: docs/book/code/def/no-realization.oro: main, line 3: big_of is not bound — it is not a parameter, not a definition, and not a primitive on this target
```

And a program that happens to choose that spelling has simply chosen a name:

<!-- file docs/book/code/def/own-name.oro -->
```oro
use io

fn big_of(x) { x + 1 }

export fn main() { io.print_int(big_of(5)) }
```

<!-- run go docs/book/code/def/own-name.oro -->
```
6
```

Two theories are being combined here, the program's and the target's, and they share only the
language's names. Burstall and Goguen's specification language Clear (1977) made this a rule: when
theories are put together, a symbol of one is the same as a symbol of the other only if both came
from a part they share. Two authors who used one word by accident have agreed on nothing.
`geometry.area` above is different because the target offers that name on purpose, at that path.

`decimal`, the language's function from an integer to its text ([§7.10](integers.md#above-the-word)), is the one name of this kind
you may call without defining it. It works like a name in another language's *prelude*, the library
every program starts with: your own definition replaces it in your module, and nowhere else.

<!-- file docs/book/code/def/own-decimal.oro -->
```oro
use io

fn decimal(n) { n * 10 }

export fn main() { io.print_int(2^70 + decimal(4)) }
```

<!-- run go docs/book/code/def/own-decimal.oro -->
```
1180591620717411303464
```

The `40` is your `decimal`. The 22 digits are the language's, which `io.print_int` calls inside its
own module and which your definition did not disturb.

And if you want both in one file? The language's is also a library function, with a path like any
other, `int.decimal`:

<!-- file docs/book/code/def/int-decimal.oro -->
```oro
use io
use int

fn decimal(n) { n * 10 }

export fn main() { io.print_line(int.decimal(decimal(4))) }
```

<!-- run go docs/book/code/def/int-decimal.oro -->
```
40
```

Two functions, two names. In C++ or Java the two could share one name and the compiler would choose by
the kind of argument, which is called *overloading*. Here kinds are sets, and sets overlap: 5 is in
`0..9` and in `Int`. Of two functions called `f`, one for each set, which is `f(5)`? Either they agree,
and are one function, or 5 has two answers. So a name means one thing in a place, and where cases
really differ, a tag says which ([chapter 11](data.md)).

So the full order is:

> **parameter or binding**, then **what the target offers**, then **definition**.

## 3.8 A definition may not mention itself

<!-- file docs/book/code/def/no-countdown.oro -->
```oro
fn countdown(n) { if n < 1 { 0 } else { countdown(n - 1) } }

export fn run() { countdown(3) }
```

<!-- oro tutorial docs/book/code/def/no-countdown.oro -->
```
oro: docs/book/code/def/no-countdown.oro: countdown is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015).
  If the self-reference was not deliberate, this definition is shadowing the countdown you meant.
```

**Recursion is not in the language**, and [§3.3](#a-definition-is-unfolded-not-stored) is why. A definition is an abbreviation, and δ
replaces it by what it abbreviates. An abbreviation that contains itself never finishes being
written out, and since the compiler runs the program to compile it, a definition it could never
finish running is a program that never finishes compiling. It is refused at the definition,
before anything is run. (The rule is about what runs. [Chapter 20](induction.md) has functions that are only
reasoned about and never run, and those may call themselves.)

A cycle of any length is found the same way, through functions or values:

<!-- file docs/book/code/def/no-mutual.oro -->
```oro
fn even?(n) { odd?(n) }

fn odd?(n) { even?(n) }

export fn run() { even?(3) }
```

<!-- oro tutorial docs/book/code/def/no-mutual.oro -->
```
oro: docs/book/code/def/no-mutual.oro: even?, odd? are mutually recursive, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015)
```

<!-- file docs/book/code/def/no-cycle.oro -->
```oro
fn a() { b }

b = a

export fn run() { 1 }
```

<!-- oro tutorial docs/book/code/def/no-cycle.oro -->
```
oro: docs/book/code/def/no-cycle.oro: a, b are mutually recursive, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015)
```

A local function ([§2.12](fn.md#a-block-is-a-function-applied)) is held to the same rule, though its name could mean something else:

<!-- file docs/book/code/def/no-local-self.oro.txt -->
```oro
fn step(x) { x + 1 }

export fn run() {
    fn step(n) { step(n) * 2 }
    step(3)
}
```

<!-- oro tutorial docs/book/code/def/no-local-self.oro.txt -->
```
oro: docs/book/code/def/no-local-self.oro.txt: line 4: step is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015).
  To call an earlier step from a new one, bind it: `step = fn(…) { … }`
```

A binding's name is not in scope in its own value, so this program could have been read as calling
the outer `step`. Someone reading `fn step` expects a function that calls itself, so that reading
is refused and the other is spelled out. With `=`, the inner `step` is the earlier one:

<!-- file docs/book/code/def/local-wrap.oro -->
```oro
fn step(x) { x + 1 }

export fn run() {
    step = fn(n) { step(n) * 2 }
    step(3)
}
```

<!-- oro tutorial docs/book/code/def/local-wrap.oro -->
```oro
run =
fn() { 8 }
```

There is a second reason, about the hosts. A recursive function emitted as a host function that
calls itself can go only as deep as that host's stack, and that depth differs by orders of
magnitude between Go, the JVM and a browser, none of which promises tail calls. One program and
one input would finish on one target and crash on another, which is the thing this language
exists to prevent.

The language is in careful company. The first of the ten rules the Jet Propulsion Laboratory
gives for the software it sends to other planets (Gerard Holzmann's "Power of Ten", 2006) is: no
recursion, direct or indirect, so that the depth of the stack is known before launch. The
automotive standard MISRA C says the same. And when a jury in 2013 heard why a Toyota Camry's
throttle software could not be shown safe, one finding of the expert who had read the source was
recursion in a system whose stack had no margin and nothing watching for its overflow.

Repetition is `loop`, which the language owns and every target turns into its own loop:

<!-- file docs/book/code/def/loop.oro -->
```oro
fn total(n) {
    loop i = 0, acc = 0 {
        i < n -> again(i + 1, h(acc, i))
        else  -> acc
    }
}

export fn run(n) { total(n) }
```

<!-- oro tutorial docs/book/code/def/loop.oro -->
```oro
run =
fn(n) { loop i = 0, acc = 0 { i < n -> again(i + 1, h(acc, i)); else -> acc } }
```

`total` unfolded and the `loop` stayed: it is what runs.

The refusal's second sentence is for a case that has nothing to do with recursion:

<!-- file docs/book/code/def/no-size.oro -->
```oro
fn size(v) { size(v) }

export fn run() { 3 }
```

<!-- oro tutorial docs/book/code/def/no-size.oro -->
```
oro: docs/book/code/def/no-size.oro: size is recursive: it is defined in terms of itself, and recursion is not in the language, since δ unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with `again` (ADR 0015).
  If the self-reference was not deliberate, this definition is shadowing the size you meant.
```

That is rarely a recursive `size`. It is a `size` meant to call some *other* `size`, one you
forgot to `use` or spelled differently, and the definition being written took its name. The
message says so, and, as in [§3.5](#every-definition-is-checked), it says so though nothing calls `size`.

## 3.9 What reaches the host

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
`never_used`, which is checked though nothing calls it ([§3.5](#every-definition-is-checked)). The same exports in a file of the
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
([chapter 7](integers.md), [§7.12](integers.md#a-header-carries-claims)). Here is what becomes of definitions that are not exported, compiled for Go:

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

---

## 3.10 Everything from nothing

Now the part that is not about this language.

The λ-calculus has no numbers, no booleans, no pairs and no lists. It has functions. In the 1930s
Church showed that this is no limitation: each of those can be *encoded* as a function. We have
`fn` and definitions, which is enough to try it, and there is a reason to try it here and not on
paper, which the end of this section is about.

Two textbook names are taken: `true` and `false` are literals here, so the encodings below are
spelled `yes` and `no`. The connectives keep Church's names, `not`, `and` and `or`, with `xor`.
They are free to define because the language's own connectives are not these names: [chapter 5](choice.md)
writes them `!`, `&&` and `||`, which are `if`, and a definition of `and` here takes nothing from
them. The shapes are Church's.

### Booleans

A boolean is a choice between two things. So *be* the choice:

<!-- file docs/book/code/def/bool.oro -->
```oro
fn yes(t, e) { t }

fn no(t, e) { e }

fn not(b) { b(no, yes) }

fn and(p, q) { p(q, no) }

fn or(p, q) { p(yes, q) }

fn xor(p, q) { p(q(no, yes), q) }

export fn yes_xor_yes(a, b) { xor(yes, yes)(a, b) }

export fn yes_xor_no(a, b) { xor(yes, no)(a, b) }

export fn no_or_no(a, b) { or(no, no)(a, b) }

export fn yes_and_yes(a, b) { and(yes, yes)(a, b) }

export fn not_yes() { not(yes) }
```

<!-- oro tutorial docs/book/code/def/bool.oro -->
```oro
yes_xor_yes =
fn(a, b) { b }
yes_xor_no =
fn(a, b) { a }
no_or_no =
fn(a, b) { b }
yes_and_yes =
fn(a, b) { a }
not_yes =
fn() { fn(t, e) { e } }
```

`yes` takes two things and gives the first; `no` gives the second. A conditional is then just
application, and each connective is one line. Read the answers by which argument came back: *yes
xor yes* chose the second, so it is `no`; *yes xor no* is `yes`; *not yes* reduced to `no` itself,
printed as the function it is. No boolean type was involved, and the language's own `true`,
`false` and `if` were not used.

### Pairs

A pair is something that hands both halves to whoever asks:

<!-- file docs/book/code/def/pair.oro -->
```oro
fn pair(a, b) { fn(sel) { sel(a, b) } }

fn fst(p) { p(fn(a, b) { a }) }

fn snd(p) { p(fn(a, b) { b }) }

fn swap(p) { pair(snd(p), fst(p)) }

export fn first(u ∈ -2^63..2^63-1, v ∈ -2^63..2^63-1) { fst(pair(u, v)) }

export fn second(u ∈ -2^63..2^63-1, v ∈ -2^63..2^63-1) { snd(pair(u, v)) }

export fn swapped(u ∈ -2^63..2^63-1, v ∈ -2^63..2^63-1) { fst(swap(pair(u, v))) }
```

<!-- oro tutorial docs/book/code/def/pair.oro -->
```oro
first =
fn(u, v) { u }
second =
fn(u, v) { v }
swapped =
fn(u, v) { v }
```

Build a pair, swap it, take the first: `v`. No pair was ever built.

### Numbers

Church needed numbers in a calculus that has only functions, and found them: three is *do
something three times*. A Church numeral is *apply this function n times*:

<!-- file docs/book/code/def/numerals.oro -->
```oro
fn zero(s, z) { z }

fn two(s, z) { s(s(z)) }

fn three(s, z) { s(s(s(z))) }

fn plus(m, n) { fn(s, z) { m(s, n(s, z)) } }

fn mult(m, n) { fn(s, z) { m(fn(a) { n(s, a) }, z) } }

export fn show_three() { three(g, 0) }

export fn show_zero() { zero(g, 0) }

export fn two_plus_three() { plus(two, three)(g, 0) }

export fn two_times_three() { mult(two, three)(g, 0) }

export fn really_six() { mult(two, three)(fn(n) { n + 1 }, 0) }
```

<!-- oro tutorial docs/book/code/def/numerals.oro -->
```oro
show_three =
fn() { g(g(g(0))) }
show_zero =
fn() { 0 }
two_plus_three =
fn() { g(g(g(g(g(0))))) }
two_times_three =
fn() { g(g(g(g(g(g(0)))))) }
really_six =
fn() { 6 }
```

To see what a numeral is, hand it a successor and a zero. With the opaque `g` you can count: five
`g`s for 2 + 3, six for 2 × 3. With a real successor, `n + 1`, the six applications fold, and the
answer is the integer `6`: arithmetic done by a compiler that was never told what addition of
these numerals is.

### Lists

A list is the function that folds itself (the Böhm–Berarducci encoding, 1985; the numerals are its
special case):

<!-- file docs/book/code/def/list.oro -->
```oro
fn nil(c, n) { n }

fn cons(hd, tl) { fn(c, n) { c(hd, tl(c, n)) } }

fn total(l) { l(fn(a, b) { h(a, b) }, 0) }

fn mapl(k, l) { fn(c, n) { l(fn(a, b) { c(k(a), b) }, n) } }

export fn summed() { total(cons(1, cons(2, cons(3, nil)))) }

export fn mapped(u, v) { total(mapl(g, cons(u, cons(v, nil)))) }
```

<!-- oro tutorial docs/book/code/def/list.oro -->
```oro
summed =
fn() { h(1, h(2, h(3, 0))) }
mapped =
fn(u, v) { h(g(u), h(g(v), 0)) }
```

**Look at what is not there.** No list, no cells, and no second list between the `mapl` and the
`total`. In a language with lists at run time, `mapped` allocates a list, walks it to build
another, and walks that. Here the two traversals became one expression and the structure never
existed. Compiler writers call that *deforestation* (Wadler 1990) and write passes to do it; here
it is only the compiler calling your functions, because the list was only ever a way of writing
the program.

### Combinators

Three functions generate everything (Schönfinkel 1924; Curry):

<!-- file docs/book/code/def/ski.oro -->
```oro
fn I(a) { a }

fn K(a) { fn(b) { a } }

fn S(a) { fn(b) { fn(c) { a(c)(b(c)) } } }

export fn skk() { S(K)(K) }

export fn skk_of(v) { S(K)(K)(v) }
```

<!-- oro tutorial docs/book/code/def/ski.oro -->
```oro
skk =
fn() { fn(c) { c } }
skk_of =
fn(v) { v }
```

`S(K)(K)` came out as `fn(c) { c }`, the identity. The compiler proved *SKK = I* with no argument
in sight, because it runs a function's body before its inputs exist ([§2.9](fn.md#the-compiler-runs-a-body-before-its-inputs-exist)).

### Where it stops

Two limits, and both are honest.

**Arity is exact** ([§2.8](fn.md#arity-is-exact)). The textbook calculus is curried, every function taking one argument,
and some classic encodings lean on it. Exponentiation, *exp m n = n m*, applies a two-parameter
numeral to one argument:

<!-- file docs/book/code/def/no-exp.oro -->
```oro
fn two(s, z) { s(s(z)) }

fn exp(m, n) { n(m) }

export fn run() { exp(two, two)(g, 0) }
```

<!-- oro tutorial docs/book/code/def/no-exp.oro -->
```oro
run =
oro: docs/book/code/def/no-exp.oro: exp, line 3: a function of 2 argument(s) is given 1
```

The application it quotes is `n(m)` with both numerals unfolded: `two`, a function of `s` and `z`,
given `two` alone. Nothing is lost: write the currying yourself, as `S` and `K` do above, and
everything works.
Kleene's predecessor, famously the hard one, with curried numerals:

<!-- file docs/book/code/def/pred.oro -->
```oro
fn three(s) { fn(z) { s(s(s(z))) } }

fn pred(n) {
    fn(s) {
        fn(z) { n(fn(p) { fn(q) { q(p(s)) } })(fn(u) { z })(fn(u) { u }) }
    }
}

export fn run() { pred(three)(g)(0) }
```

<!-- oro tutorial docs/book/code/def/pred.oro -->
```oro
run =
fn() { g(g(0)) }
```

Two.

**A term with no normal form does not compile.** The fixed-point combinator Y is how the untyped
calculus gets recursion without naming anything:

<!-- file docs/book/code/def/no-y.oro -->
```oro
fn Y(k) { fn(a) { k(a(a)) }(fn(a) { k(a(a)) }) }

export fn run() { Y(f) }
```

<!-- oro tutorial docs/book/code/def/no-y.oro -->
```oro
run =
oro: docs/book/code/def/no-y.oro: Y, line 1: staging does not end: the depth limit, applying fn(a) { k(a(a)) }
```

No definition there mentions itself, so [§3.8](#a-definition-may-not-mention-itself)'s check has nothing to refuse; but running `Y(f)`
calls `f(f(f(…)))` without end, and the depth limit is the guard in front of that. It is the same
fact as [§3.8](#a-definition-may-not-mention-itself), met from the other side: recursion is not a thing you can smuggle in, because what
is missing is not a keyword but an end to the run.

### The encoding that is in the library

This section is not a curiosity. Look at the pair again, and then at three lines of
[lib/num/vec.oro](../../lib/num/vec.oro), which is library code:

<!-- part lib/num/vec.oro -->
```oro
pub fn vec(n, f) { fn(sel) { sel(n, f) } }
pub fn vlen(v) { v(fn(n, f) { n }) }
pub fn vindex(v, i) { v(fn(n, f) { f })(i) }
```

**That is a Church pair**: a length and a function from index to element. Give it a use:

<!-- file docs/book/code/def/vec.oro -->
```oro
fn vec(n, f) { fn(sel) { sel(n, f) } }

fn vlen(v) { v(fn(n, f) { n }) }

fn vindex(v, i) { v(fn(n, f) { f })(i) }

fn scale(v, k) { vec(vlen(v), fn(i) { k * vindex(v, i) }) }

export fn element() { vindex(scale(vec(10, fn(i) { h(i, i) }), 3), 4) }

export fn length() { vlen(scale(vec(10, fn(i) { h(i, i) }), 3)) }
```

<!-- oro tutorial docs/book/code/def/vec.oro -->
```oro
element =
fn() { 3 * h(4, 4) }
length =
fn() { 10 }
```

Element 4 of a ten-element vector scaled by 3 compiles to `3 * h(4, 4)`. The vector was never
built, the scaling never ran over anything, and the length is a constant.

Church's encodings are usually taught as a proof that functions are enough, and then dismissed as
hopelessly slow. That is true where they run. **An encoding costs nothing when the thing that takes
it apart is known at compile time**, and here it always is, since the compiler runs everything
but the target's operations. The language's own tuples, variants and tables by a rule
([chapter 1](tour.md)) are this idea, given syntax.

---

## What to remember

- **A definition names a term**: `name = term`, or `fn name(…) { … }` for a function. There is no
  keyword, and it is not a computation.
- **δ: a name is replaced by its term, at every use.** A definition is copied; a binding in a
  block is shared.
- **A definition with an effect in it is refused**, since copying it would repeat the effect. Make
  it a function, or bind it where it is used.
- **A file's definitions are a set.** Order does not matter; a name is defined once; there is no
  overloading, of names or of operators. A block's bindings are the opposite, applications one inside
  the next: a name there is bound only below its line.
- **Every definition is checked**, used or not.
- **A parameter or a binding beats the target's own name, which beats a definition.** The last is
  the design: a definition is the fallback for a target that lacks the name.
- **No definition may mention itself**, directly or round a cycle. An abbreviation that contains
  itself has no end; repetition is `loop`.
- **Only `export`s reach the host** as functions of their own. Every other definition exists only
  where it was used, and a definition used twice is code written twice, except where windows keeps
  one called several times as a function, which changes no answer.
- **Functions and definitions alone can encode booleans, pairs, numbers and lists**, and here the
  encodings cost nothing, because whatever takes one apart is known at compile time.

## Not built yet, and the decisions

Everything in this chapter is built. What it leaves open is a matter of where, not whether: only
the windows targets keep a definition as a function today, since only their output is
printed with functions of the compiler's own; Go, JavaScript and Java copy every definition.

The decisions behind the chapter, each with what was rejected: a file is a set of declarations
([ADR 0064](../decisions/0064-a-file-is-a-theory-and-a-declaration-is-a-header-and-one-body.md)) and
a definition is a named λ ([0051](../decisions/0051-a-definition-is-a-named-lambda.md)); no module
defines one of the language's own names, and no binder takes one
([0159](../decisions/0159-no-binder-binds-a-symbol-of-the-languages-signature.md),
[0160](../decisions/0160-the-language-signature-is-the-names-the-language-interprets.md)); a
program and its target share only the language's names
([0161](../decisions/0161-a-program-and-its-target-share-only-the-language.md)); recursion is not
in the language ([0014](../decisions/0014-recursion-is-not-in-the-language.md)) and `loop` is
([0015](../decisions/0015-loop-and-again.md)); a definition may be kept as a function where that
changes nothing
([0113](../decisions/0113-a-programs-definitions-are-kept-as-functions-where-the-target-prints-them.md),
[0102](../decisions/0102-factoring-never-changes-an-answer-or-a-verdict.md),
[0214](../decisions/0214-legality-per-instance-representation-per-shape.md)). Shadowing without a
warning is argued in [def.md §11](../spec/def.md).

---

Next: [modules](modules.md), how a name in another file is reached.

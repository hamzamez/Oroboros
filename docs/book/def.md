# 32. Definitions

[Chapter 28](staging.md) showed what a definition is to the compiler: a name that is replaced by its
term, wherever it is written. This chapter is the rest of it, each point shown by what staging
does: that a file's definitions have no order, what may be a name, that every definition is checked,
which of several meanings a name has, and why no definition may mention itself.

The examples are in [code/def/](code/def/), run as [chapter 28](staging.md)'s were. A file named `no-…`
is meant to be refused; one the reader itself refuses ends in `.oro.txt`.
`go run docs/book/check.go docs/book/def.md` re-runs every block.

## 32.1 Order does not matter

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
This is the difference from a block ([§29.6](scope.md#a-block-is-a-function-applied)), whose bindings are applications, one inside the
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

The same two lines the other way round work. [§29.6](scope.md#a-block-is-a-function-applied) said a block is a function applied, `{ n = e;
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

The block's own `a = f(1)` is gone: `f` is pure, and its result is read by nothing ([§30.2](function-values.md#how-often-is-an-argument-evaluated)).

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
a name is defined once in a file, and [§32.2](#what-can-be-a-name) shows the second refused.

| | a block's bindings | a file's definitions |
|---|---|---|
| what they are | applications, one inside the next | a set of names, each with its term |
| a name is in scope | below its binding, to the block's end | in the whole file |
| used before it is written | not bound there: refused, or the outer meaning | fine |
| the same name twice | the second shadows the first, below it | refused |

## 32.2 What can be a name

The rules are a parameter's ([§29.1](scope.md#parameters)): a letter or `_`, then letters, digits and `_`, an optional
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
very name `a + b` is written with ([§29.3](scope.md#shadowing-and-what-a-name-really-is) shows `` `+`(1, 2) `` is `3`). [§29.3](scope.md#shadowing-and-what-a-name-really-is) refused a *parameter*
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

## 32.3 Every definition is checked

A definition's body follows [§29.2](scope.md#bound-and-free)'s rule: each free name must be a parameter, a definition, or the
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

## 32.4 Which meaning a name has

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
- In `a_binding`, `double` is the block's binding, which is a parameter too ([§29.6](scope.md#a-block-is-a-function-applied)).

> **A parameter or a binding beats a definition.**

Nothing warns you when this happens, and that is a decision ([def.md §11](../spec/def.md)): the
meaning is the same on every target, and a program that shadows by mistake usually fails to type
check a line later. Prefer distinct names. The one shadowing that is refused is of a name the
language owns, `+` or `if`, as [§29.3](scope.md#shadowing-and-what-a-name-really-is) showed for a parameter: that is no name being shadowed but a
construct being captured.

The third thing that can supply a name is the target, and there the order runs the other way.

## 32.5 The target's own beats a definition, and that is the design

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

[Chapter 28](staging.md) said the compiler writes down only what it cannot run, the target's own operations.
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

`decimal`, the language's function from an integer to its text ([§36.3](word.md#above-the-word)), is the one name of this kind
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

## 32.6 A definition may not mention itself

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

**Recursion is not in the language**, and [§28.6](staging.md#a-definition-is-unfolded-not-stored) is why. A definition is an abbreviation, and δ
replaces it by what it abbreviates. An abbreviation that contains itself never finishes being
written out, and since the compiler runs the program to compile it, a definition it could never
finish running is a program that never finishes compiling. It is refused at the definition,
before anything is run. (The rule is about what runs. [Chapter 47](induction.md) has functions that are only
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

A local function ([§29.6](scope.md#a-block-is-a-function-applied)) is held to the same rule, though its name could mean something else:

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
message says so, and, as in [§32.3](#every-definition-is-checked), it says so though nothing calls `size`.

## What to remember

- **A file's definitions are a set.** Order does not matter; a name is defined once; there is no
  overloading, of names or of operators. A block's bindings are the opposite, applications one inside
  the next: a name there is bound only below its line.
- **Every definition is checked**, used or not.
- **A parameter or a binding beats the target's own name, which beats a definition.** The last is
  the design: a definition is the fallback for a target that lacks the name.
- **No definition may mention itself**, directly or round a cycle. An abbreviation that contains
  itself has no end; repetition is `loop`.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#definitions).

Next: [chapter 33](modules-staged.md), modules, as staging sees them.

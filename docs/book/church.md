# 31. Everything from nothing

The language of [chapter 28](staging.md) has functions, application and names, and this chapter takes
everything else away: no numbers, no `true` and `false`, no `if`, no pairs. What is left is the
λ-calculus as Alonzo Church published it in 1936, and the question is the one he answered: is that
enough to compute with?

The examples are in [code/def/](code/def/), run as the last chapters' were.
`go run docs/book/check.go docs/book/church.md` re-runs every block.

## 31.1 Booleans, numbers and pairs made of functions

Now the part that is not about this language.

The λ-calculus has no numbers, no booleans, no pairs and no lists. It has functions. In the 1930s
Church showed that this is no limitation: each of those can be *encoded* as a function. We have
`fn` and definitions, which is enough to try it, and there is a reason to try it here and not on
paper, which the end of this section is about.

Two textbook names are taken: `true` and `false` are literals here, so the encodings below are
spelled `yes` and `no`. The connectives keep Church's names, `not`, `and` and `or`, with `xor`.
They are free to define because the language's own connectives are not these names: [chapter 4](choice.md)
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
in sight, because it runs a function's body before its inputs exist ([§28.5](staging.md#the-compiler-runs-a-body-before-its-inputs-exist)).

### Where it stops

Two limits, and both are honest.

**Arity is exact** ([§29.5](scope.md#arity-is-exact)). The textbook calculus is curried, every function taking one argument,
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

No definition there mentions itself, so [§32.6](def.md#a-definition-may-not-mention-itself)'s check has nothing to refuse; but running `Y(f)`
calls `f(f(f(…)))` without end, and the depth limit is the guard in front of that. It is the same
fact as [§32.6](def.md#a-definition-may-not-mention-itself), met from the other side: recursion is not a thing you can smuggle in, because what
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

## What to remember

- **Functions and definitions alone can encode booleans, pairs, numbers and lists**, and here the
  encodings cost nothing, because whatever takes one apart is known at compile time.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#definitions).

Next: [chapter 32](def.md), Definitions.

# Binding: a block, several results, and the discarded name

Status: built. The surface is J's ([j.md](j.md) §2.6, [ADR 0054](../decisions/0054-let-and-local-are-one-scope.md)); the term is as it
was decided in [binding-surface.md](../binding-surface.md), 2026-09-19. Rewritten in J 2026-12-12; the document in the notation J
replaced is in git, at 5982cfeb. A block marked `oro` is read by the compiler's reader in `TestTheSpecificationsBlocksAreJ`.

A block binds names and ends in its value:

```oro
export fn area(w ∈ 0..1000, h ∈ 0..1000) (Int) {
    a = w * h
    b = a + 1
    b * 2
}
```

One construct is specified here, in three spellings of its left side: a name, `x = e`; several names, `(a, b) = e`; and none, a
statement `e` whose name is discarded.

---

## 1. What a binding is

`{ x = e; b }` is the application `(fn(x) { b })(e)`. It is **β's own redex**, so the construct adds nothing to staging, to the
analyses or to a printer: D ([abstract.md](abstract.md) §6) writes the application, and the evaluator reads it as it reads any other.

That is the whole of the semantics, and what follows are its consequences.

**A binding in what is emitted is another thing.** The evaluator gives a value a name of its own where the residual needs one: where
it is read more than once, or where its effect must stay in its place ([eval.md](eval.md), ADR 0071). Whether a name the program
wrote survives is its choice, and `area` above is one expression on every target.

## 2. Grammar

```
block  ::=  "{" item* value "}"          an item ends at a line break or `;`
item   ::=  NAME "=" value
         |  NAME ∈ set "=" value          a claim on what is bound
         |  "(" NAME, NAME … ")" "=" value
         |  value                         a statement: its name is discarded
NAME   ::=  an identifier  |  "_"
```

- **k ≥ 0 items, then exactly one value.** A block that ends in a binding has none, and is refused.
- **Sequential**: each item sees every name bound before it.

```
{ x = e; b }            ⟶  (fn(x) { b })(e)
{ (a, b) = e; body }    ⟶  e's product eliminated by fn(a, b) { body }
{ x = e; y = f; b }     =  { x = e; { y = f; b } }
{ b }                   =  b
```

`var`, a binder of state, is an item of a block too, and is [local.md](local.md)'s.

## 3. Sequential, and only sequential

Scheme carries three binding forms: `let`, parallel; `let*`, sequential; `letrec`. This language has the sequential one.

- **Parallel buys nothing.** Each continuation is nested inside the last, so a parallel binding is an α-renaming of a sequential one.
  With no recursion ([ADR 0014](../decisions/0014-recursion-is-not-in-the-language.md)) no program tells them apart.
- **`letrec` is refused** for the reason recursion is: there is no fixpoint to take.

## 4. Why a block holds any number of items, the empty case too

One law licenses it ([binding-surface.md §6](../binding-surface.md)):

| | law | consequence |
|---|---|---|
| nesting bindings | **associative**: `{ x = e; { y = f; b } }` and `{ x = e; y = f; b }` are one term | a block of many items is a notation, not a choice |
| a body with no items | the **identity**: `{ b }` is `b` | the empty case is forced |

An operation with no law gets no such form: `-` and `/` stay binary, since a left fold would be the reader's decision and not a
theorem.

## 5. Several results are the product's eliminator, not pattern matching

A tuple `(a, b)` is `fn(k) { k(a, b) }` ([products.md](products.md)), so taking one apart **is** applying it to a continuation, and

```oro
fn both(a ∈ 0..9) ((0..9, 0..10)) { (a, a + 1) }

export fn sum(a ∈ 0..9) (Int) {
    (x, y) = both(a)
    x + y
}
```

binds `x` and `y` by giving `both(a)` the function `fn(x, y) { x + y }`.

**Where the product is made decides what becomes of the eliminator:**

| the product comes from | the eliminator |
|---|---|
| a tuple, reached while staging | substitutes it: nothing survives |
| a conditional | is the join's: each component is one variable, the body after it once ([ADR 0198](../decisions/0198-a-conditional-that-writes-is-a-join-point.md)) |
| a host call | receives the call's results (ADR 0027) |
| a scope of state, or a loop's exits | is a **join point**: the scope and the loop in it are one producer, whose tails assign the components, and the body runs once after it, with the buffers frozen ([tables.md §2.5](tables.md), ADR 0031) |

In every row, what the analyses know of a component they know of the name that binds it (the component law, ADR 0031 §3).

**The line is refutability.** A product has **one** constructor, so its eliminator is total and belongs in a binding. A variant has
several, so `'some(v)` may not match, and belongs in `case`, whose arms cover the set ([sums.md](sums.md), ADR 0162).

> *Irrefutable patterns bind; refutable patterns branch.*

So a pattern of a binding holds names, and one inside another is a second binding.

## 6. A statement is a binding whose name is discarded

```oro
use io

export fn main() {
    io.print_int(1)
    io.print_int(2)
}
```

Each statement binds what it makes to a name no source can write, so nothing reads it. A call with an effect is kept and runs where it
is written, since β does not weaken an impure term ([effects.md §4–5](effects.md)); a pure value that nothing reads is dropped. That is
the whole of sequencing: the language has no statement form beside the binding.

`_` is the same discarded name written out, in a binding, `_ = e`, or in a pattern, `(x, _) = e`.

Two values may not be discarded by a statement, since doing so says nothing was meant: a function, which does nothing until it is
applied ([ADR 0116](../decisions/0116-a-statement-whose-value-is-a-function-is-refused.md)), and a relevant one, a failure nobody looked at
([ADR 0043](../decisions/0043-relevance-is-checked-where-a-binder-meets-its-value.md)). `ignore(e)` is the discard made on purpose.

**What is dropped is still owed.** A pure value nothing reads is not computed, and what its line claims is decided all the same
([ADR 0204](../decisions/0204-a-line-owes-what-it-says-where-it-says-it.md)): `x = a / 0` is refused whether or not `x` is read.

## 7. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `{ x = a }` | *"a block ends in a bind, not a value"* |
| `{ a }` | **accepted**, and is `a` (§4) |
| `{ x = a; x = x + 1; x }` | **accepted**: nested binders, the second shadowing the first |
| `(x, x) = (a, a)` | *"a tuple pattern binds x twice; a binder group may not repeat a name, because the second would silently shadow the first"* |
| `(x, (y, z)) = e` | not read: *""=" after a statement"*; write a second binding for the inner pattern |
| `(x) = a` | **accepted**, and is `x = a`: a parenthesis is no tuple of one |
| `(x, y) = (a, b, c)` | *"a pattern of 2 name(s) takes apart a value of 3 components: a product is its components, each named once"* |
| `(x, y) = a`, `a` an `Int` | *"a pattern of 2 names takes apart a product, and a is Int, one value"* |
| `'some(v) = o` | not read, as above: what may not match is `case`'s |
| `x ∈ 0..10 = a * 2`, `a ∈ 0..9` | *"the claim x ∈ 0..10 is not proven"*, and what is known |
| `_` read after `_ = a` | *"_ is not bound"* |
| `fn(x) { x }` as a statement | *"a statement's value is a function, a λ, which does nothing until it is applied: call it, `f(…)`, or discard it on purpose with ignore(…)"* |

**A jump under a binding.** A block's end is a tail where the block is ([iteration.md §2](iteration.md)), so a loop's arm may compute
names and then go round, with one name or with several:

```oro
export fn digits(n ∈ 0..999) (Int) {
    loop v = n, s = 0 {
        v == 0 -> s
        else -> {
            (q, r) = (v / 10, v % 10)
            again(q, s + r)
        }
    }
}
```

and so where the several are a host call's results or an inner loop's (ADR 0027, 0139): the continuation runs once, immediately, and
never escapes. A jump inside a λ handed to a function is refused, *"a λ's body is never a tail"*: the function may run it twice, never, or
later.

## 8. What this costs the compiler

Nothing below D, measured when it was built: the same terms, the same proof counts, the same emitted bytes
([letflat-2026-09-19](../../gauntlet/results/letflat-2026-09-19.md)).

## 9. Deliberately not specified

- **Parallel and recursive binding**: §3.
- **Refutable patterns in a binding**: §5; that is `case`'s.
- **User macros.** The reader is a closed expander ([theories.md §7](theories.md): *extend the rules, never the fragments*).

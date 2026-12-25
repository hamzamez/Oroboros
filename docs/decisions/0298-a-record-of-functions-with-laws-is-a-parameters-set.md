# 0298 — A record of functions with its laws is a set a definition's parameter may have

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26, with the library's design, [ADR 0297](0297-the-librarys-design.md))

## Context

The library's modules are algebras, so what a definition takes is often an algebra's model: a monoid to fold with, a codec to go there and back, an order. A lone function with a law was already a set, `set { c ∈ fn(u ∈ S, v ∈ S) (Int) pure : φ }` ([ADR 0178](0178-a-function-parameters-set-is-an-arrow-and-a-pure-one-is-a-symbol-of-the-logic.md), 0180, 0231). Two operations and a law that speaks of both were not: a monoid was passed as its parts, each header writing again the laws of every one, and a program could pass the sum's operation with the product's unit and be told of neither by name.

## Decision

**A record set may have a function's set among its labels, and may be the set of a definition's parameter**, with its laws a separation:

```oro
set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) &&
    (∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }
fn combine(t ∈ Array(Int), m ∈ Monoid(Int)) (Int) {
    loop i = 0, a = m.unit { i == len(t) -> a; else -> again(i + 1, m.op(a, t[i])) }
}
```

No word is new. **It is currying.** A record is a function on its labels ([ADR 0128](0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md)), so Π(m ∈ Π_l S_l) R(m) ≅ Π(m.l₁ ∈ S₁) … Π(m.lₖ ∈ Sₖ) R: the parameter is one parameter a label, `m.unit` and `m.op`, the laws conjuncts of the `where`, and each call takes its record apart the same way. Everything said of a lone function's parameter then holds with nothing added: a pure one is a symbol of the logic, its laws are known in the definition's proof and owed at each call, and it is erased by staging, so nothing of the record is in the program that runs. A label may be a record of functions itself: a semiring is two monoids and a law between them.

It is **a definition's parameter's set alone**. In a result, a table's element, a variant or a lent place it is refused, saying why; an entry point's is refused as every function there is.

Two things the lone function lacked and this met:

1. **A function's answer is in its declared set, in the proof of the definition that takes it.** `op ∈ fn(…) (0..100)` said so in the logic and not to the ranges, so a table could not keep an answer of it. Its application now has the range as its fact.
2. **A closed law over finite ranges is decided by its cases, run as arithmetic** (`ir/finite.go`), up to 2²⁴ of them. Associativity over `0..100` is 1,030,301; each was staged by the evaluator, 15 s, and the second such call met the step limit.

## Why not

- **A `class`, a `trait`, an instance found by the compiler.** Two monoids on `Int` are both right, and the one meant is the program's to say ([ADR 0235](0235-decimal-is-the-integers-own-function-by-its-path.md)'s refusal of overloading is the same argument). A model is a value with a name.
- **A record of functions as a value of the run.** It would be a table of closures, which the dynamic level has not ([closures-direction.md](../closures-direction.md)). An object the host calls is another thing, [ADR 0284](0284-an-object-the-host-calls-is-a-record-of-functions.md).
- **Laws as an axiom beside the declaration.** What is assumed and never owed is how a wrong model gives a wrong answer.
- **The prover's own rule for a product modulo a number**, in the place of the cases. It would say some laws and not others; the cases say every closed one that is small, whatever the operation.
- **Memoizing the staged cases.** The second call would be free and the first still 15 s.

## Consequences

A definition says `m ∈ algebra.Monoid(Int)` and is told by name what a wrong model breaks. A law the prover's procedures cannot say over an infinite set, an associativity of products over ℤ given as a program's own function say, is refused as not proven, which is no claim that it is false.

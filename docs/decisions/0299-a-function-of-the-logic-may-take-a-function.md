# 0299 — A function of the logic may take a function: one symbol for each it is given

Date: 2026-12-26
Status: Accepted (follows [0230](0230-a-spec-is-a-symbol-with-its-equation-and-a-lemma-a-definition-never-run.md), [0268](0268-a-proof-is-a-function-and-what-is-unsaid-of-a-function-is-the-top.md) and [0298](0298-a-record-of-functions-with-laws-is-a-parameters-set.md))

## Context

What a fold computes is said by a function that calls itself, `total(m, t, n)`, the first n of t by the monoid m. Such a function could take no function, so it was written again for each operation, and no law of a fold was said once: that a table's fold is the operation of its two halves', which is what lets a
fold be shared between processes, was a theorem for addition, another for the largest, and none for the reader's own monoid.

## Decision

**A definition that calls itself may take a pure function, or a record of them.** Its equation is one for each function it is given: the symbol of the logic is `total⟨op⟩`, of the parameters that are no functions, its right side the body with `op` in it. In the proof of a definition that takes the function
itself, `op` is that definition's symbol, and a law proven there is of every function there is; at a call, it is the λ.

It is staging, as a definition's own code is one for each function it is given (ADR 0178), so the logic stays first-order and every procedure of the prover's is as it was.

1. **Two givings are one symbol where the function's text is one**, its captured numbers and texts written in. A function that holds a value of the running program is refused: the symbol would be another at each run.
2. **What it hands to itself is the function it was given.** Another at each use would be a new equation at each, and is refused.
3. The laws of a function's set are no `where` of the programmer's, which such a definition still may not have: its equation defines one function whatever `op` is, since it is by the descent of a number.
4. A theorem takes one alike, and owes at its use the laws its header states.

```oro
fn total(m ∈ Monoid(Int), t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { m.unit } else { m.op(total(m, t, n - 1), t[n - 1]) } }
fn split(m ∈ Monoid(Int), t ∈ Array(Int), k ∈ Nat, n ∈ Nat) ()
    ensure total(m, t, k + n) == m.op(total(m, t, k), from(m, t, k, n))
{
    if n > 0 { split(m, t, k, n - 1) }
}
```

## Why not

- **A logic of higher order**, op a term like another. Its unification is undecidable (Huet 1973), and what a program states needs none of it: the functions are known when it is compiled.
- **Defunctionalization** (Reynolds 1972), op a number and one `apply` for all. One equation instead of several, and every proof would go through `apply`'s cases.
- **One symbol for λs that are equal and not alike**, `a + b` and `b + a`. Equality of functions is not decided; the two are told equal by a theorem.
- **`fold` as a word of the language's**, its laws known to the compiler. It is six lines of a library, and the next one, a scan or a fold from the right, would be another word.

## Consequences

The library states a fold's laws once. A proof that knows an associative law asks a loop's exits before its end (`ir/prove.go`, `lawOfThree`): a law of any three values has an instance at every three terms, and the join names all of them.

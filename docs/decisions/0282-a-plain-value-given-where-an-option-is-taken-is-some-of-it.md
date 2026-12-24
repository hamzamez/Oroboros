# 0282 — A plain value given where an `Option` is taken is `'some` of it

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "when receiving it is not 'none and it is a T it can only be a some"), built ([plainvalue](../../gauntlet/results/plainvalue-2026-12-24.md)).

## Context

JavaScript's `e.textContent = x` takes a text or `null`, and so do 400 functions of the browser. They were declared twice, `set_textContent(e, s)` and `set_textContent_null(e)`. Declared once with `Option(String)`, the null is `'none` and an answer that may be absent goes straight on; but every
ordinary call must then say `'some("hello")`, of which our own page programs have 56.

## Decision

1. `Option(T)` is `'none ∪ 'some(T)`, and x ↦ `'some(x)` is an injection of T into it. **An argument that is of T and no `Option(T)`, given at a parameter whose set is `Option(T)`, is `'some` of itself**: nothing else in the set can be meant. It is so at a host's parameter and at a definition's own.
2. **Nothing is put where T is itself an `Option`**: `'none` is then of T and of `Option(T)`, and which is meant is the program's to say.
3. **An answer says which it is.** What a function answers, what a table holds, a record's field and a message's payload are written `'some(x)`: there a `case` reads it, and the reader sees where the arm comes from.
4. What is put owes what it would have owed written: `f(12)` at `Option(0..9)` is refused, as `f('some(12))` is.
5. The browser's 400 `…_null` functions are gone: a null given is an `Option` in the one declaration.

## Why not

- **`'some` written everywhere**: one rule fewer, and a word at each call that can only be that word.
- **Everywhere an `Option` is wanted, answers and entries too**: a function answering `x` in one arm and `'none` in another reads as two sets, and a reader has to find the header to see one. The parameter's set is in the header the call names.
- **Inclusion, T ⊆ Option(T)**, a value of T being one of the Option's: then `'some(3) == 3`, and `Option(Option(T))` is `Option(T)`. A tagged sum keeps the two apart (ADR 0042), which a map of options needs.
- **For any variant with one constructor that takes a T**: `Result(T, E)`'s `'ok` would be one, and a failure's absence is what a reader must see (ADR 0043). Until a program asks.

## Consequences

- 37 of the 38 page programs are emitted as they were, byte for byte; one says `Element.set_ariaSort(e, 'none)` where it called `set_ariaSort_null`.
- Asking what is an Option's value and what is a plain pair found a wrong answer: a pair chosen by an `if`, or a host's two answers, passed for an `Option(Int)`, its first number read as the tag ([wrong-answers.md](../wrong-answers.md)).

# 0311 — A definition over sets is a family, and its member is made where it is called

Date: 2026-12-29
Status: Accepted (agreed as part of the library's design, [ADR 0297](0297-the-librarys-design.md), "a set as a parameter of a header"; the set left out was decided by [ADR 0066](0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md) item 2)
Completes: [ADR 0063](0063-a-type-is-a-static-value-and-instantiation-is-application.md), [0066](0066-a-definition-over-sets-is-a-lambda-returning-a-lambda.md)

## Context

A program could write a function over a set as long as its header did not say so: `fn put(t, x) { … }`, checked at each call and promising nothing. A header that named the set was refused, "names S, which is no set", so a list of integers, one of texts and one of records were three modules.
[setparam-research](../setparam-research.md) is the derivation: `push` is an element of Π(S : Set). (Array(S) × ℕ × S → …), Reynolds' and Girard's product over sets, of rank one, and each of its values at a set is a function as any other.

## Decision

1. **A parameter with no set of its own, which the header names as one, is a set**: `fn push(S, t ∈ Array(S) inout, n ∈ Nat inout, x ∈ S) ()`. No word marks it. It hides a set of the file's of its name.
2. **A call makes the member at the sets it gives**, once: `push(0..9, t, n, x)` calls `push(0..9)`, whose header, claims and body have 0..9 for S. It is a definition as any other: what it asks is owed at its calls and what it promises is proven once, at that set.
3. **A call may leave the sets out, all of them or none, and then each is the whole sort** of what stands in its place: `push(t, n, x)` is `push(Int, t, n, x)` where t holds integers. It is found by first-order matching of the header with what the arguments are, and by nothing the prover knows.
4. **What is found nowhere, or twice, is refused**, and the message says to write it.

## Why not

- **The least set that fits**, 3..4 for a table of 3 and 4. It says more, and it is said by how much the compiler has found out: a better compiler would change what a call claims. Two sorts have no element in common, so the sort is one, whoever asks.
- **One proof for all sets.** It is right where a body only moves and compares (Reynolds 1983, Wadler 1989), and it is a speed, not a meaning: no answer and no refusal changes with it. It is setparam-research §6's step 4.
- **The nested form of ADR 0066**, `fn push(S ⊆ any) { fn(t ∈ Array(S)) … }`, as the only one. It is the same function in two headers; the laws of the library read well in one.
- **A trait or a type class.** What is asked of a set beyond its elements is a record of functions with laws ([ADR 0298](0298-a-record-of-functions-with-laws-is-a-parameters-set.md)), and it is given, not looked up.

## Consequences

- `list`, `ring`, `heap` and `sort` can be written once each, over S.
- A monoid on Nat alone is refused where the set is left out, since it is asked on Int: `most(Nat, …)` is written.
- Not built: a set with a condition given to a header (`Even`); `S ⊆ B` in a program's header; a set written with `×` as an argument, which is given by a name; one proof for all sets.
- Built: [setfamily](../../gauntlet/results/setfamily-2026-12-29.md).

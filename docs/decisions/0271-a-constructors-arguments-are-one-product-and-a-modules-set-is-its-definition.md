# 0271 — A constructor's arguments are one product, and a module's set is its definition wherever it is named

Date: 2026-12-23
Status: Proposed, and built on `next`, for hamza to confirm before the merge: item 1 adds a way to write what was already sayable. It is the plan's item 1, and [concurrency-programs](../concurrency-programs.md) §4's third question.

## Context

A message of several parts is a pair (0247, as [payloadparts](../../gauntlet/results/payloadparts-2026-12-23.md) built it): `'say((0..999, String))`, made as `'say((n, "a"))` and matched as `'say((from, text))`. And a set a program's processes speak in is named by more than one module, where `pub set Point = record { … }` was refused, and with it every `pub` variant with such a payload.

## Decision

1. **`'c(a, b)` is `'c((a, b))`**, where it is declared, made and matched. An injection ι_c : P → S takes one value; the product's elements are pairs; so a constructor "of two arguments" is one of their product, and there is nothing else it could be. One rule in the reader, where an application is read, since a pattern is read as an expression first.
2. **A variant with parameters of its own takes such payloads too.** `set M(T) = 'one(T) ∪ 'two(T, 0..5)` is the generic M#sets(T, P) = 'one(T) ∪ 'two(P), and M(T) = M#sets(T, T × 0..5), a set-valued function (0180).
3. **`pub set N = S` is named from another module as N is in its own**: a definition is eliminable (Padoa), so `m.N` is S, unfolded where it is used. So are a `pub` variant with payloads of several parts, and the sets of a block of the same file or of a library's.
4. **What S names is its module's.** `n.Q` in m's set is of the module m imports as `n`, whatever the importer calls by that name; the reader writes it by an alias of the path that no program can write.
5. **A block's definitions end with it.** A block is a module (0064), so its sets and its constants are in scope inside it, shadow its file's, and are no name after it.

## Why not

- **Two slots, a constructor of arity two**, as ML's `'c of a * b` against `'c of (a * b)`: OCaml tells the two apart, for a representation's sake, and `'c p` is then refused of a pair p. Here a representation is ρ's, and one value has one meaning.
- **Refusing a set definition across modules until there is an algebra of sorts**, as typevalues.md §10 had it: nothing of the algebra is asked. A name for a set that is already sayable needs its definition and no more.
- **An abstract set**, whose definition another module may not see (ML's opaque ascription): of use, and another thing; the way it is said today is a function that alone makes its values.
- **Carrying a set by its text**, with the module's own aliases left in it: the importer's own `n` captured it, and a set meant another module's constant with no refusal.

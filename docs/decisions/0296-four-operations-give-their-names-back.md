# 0296 — Four operations give their names back to the program, and a fifth is no name

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-25, both sessions agreeing: `exchange/std-compare.md` §5)

## Context

Σ_L, the language's signature, is the names J's reader writes for its constructs, and no module may define one ([state.md](../spec/state.md) §1). Five of them were words a program or a library wants and that J itself never writes: `concat` for `++`, `insert` for `m[k] := v`, `build` for `var b := array {…}`, `table` for `array { e : k ∈ … }`, and `let` for a block. A library of containers has an `insert`, a library of texts a `concat`; each was refused, for a name the reader of a program never sees.

## Decision

- The language's own symbols are `#concat`, `#insert`, `#build` and `#table`. No program can write `#`, so the plain names are free, and what `++` means does not depend on what a module defines. It is hygiene as [ADR 0159](0159-no-binder-binds-a-symbol-of-the-languages-signature.md) states it: the operation's symbol is no name of the program's.
- `let` is no symbol at all: nothing has written it since a block is an application ([ADR 0054](0054-let-and-local-are-one-scope.md)).
- `map`, `keys`, `len` and `array` stay the language's, being written in J. A module that defines `map` is told what to write: the table's rule `array { f(t[i]) : i ∈ 0..len(t)-1 }`, or a fold's `mapping`.
- A target states the realization of `++` as `` realize `++` = … ``, as it does every operator's, and of a map's insertion as `realize insert = …`.

## Why not

- **Take the names out of the refusal and change nothing else.** D writes the symbols bare: a module's own `concat` would capture every `++` in it, which is the wrong answer the refusal was made against (`fn if(c, a, b) { 7 }`, state.md §2).
- **Free `map` too.** `map(cap)` is written in J, and a program with its own could no longer make one.
- **A prefix a program could write**, `lang.concat`. A module may be named `lang`.

## Consequences

A library names its functions by what they are. A name added to Σ_L is written in J or begins with `#`; a word J does not write is no reason to refuse a program one. Nothing emitted changes.

# 0276 — A process is begun with a computation, and a supervisor is a definition

Date: 2026-12-24
Status: Accepted by derivation, built; for hamza to read. Extends [0273](0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md), whose item 5 leaves the supervisor to the library.

## Context

A supervisor is given what it begins, and begins it again. `start(child())` was refused where `child` is a parameter: what `start` took was a call of a definition by its name, and a definition given a function could not be started at all. So the library's supervisor could not be written in the language, and the compiler would have had to know one.

## Decision

1. **`start(e)` is e not computed here.** What the new process needs of e is what e's free variables are, so it is a function of those begun with their values: λ-lifting (Johnsson 1985). A call of a definition, over values, is the case where nothing is to be done.
2. **A function crosses to another process as what it holds does**: a number, a text, a finished table, an address (0267 item 2). One that holds a `var` or a buffer of the process that begins it is refused, saying which.
3. **What it holds is of the set it is handed to.** `fn() { worker(n, p) }` hands n to a parameter of 0..100, so n ∈ 0..100 is owed where the process is begun, and known in it. It is the function's precondition said of what it holds.
4. **Who receives is who runs.** A function given to another is called under that one's clause (0272), asked at the call; `receive` and `watch` written in a λ that is given away are refused, being of the writer's messages. `self` is a name its header binds, so in such a λ it is still the writer's address.
5. **`supervise.keep(most, child)`** is a definition of the library, twelve lines of `start`, `watch`, `receive` and a count. Erlang's strategies are how it is nested: *one for one*, each child its own; *one for all*, a process that begins several, watches them and crashes where one does, each of them watching it; *rest for one*, a group of a child and the keep of the rest.
6. **A process may begin another of itself** (hamza, 2026-12-24), or two each other: `fn sieve(out) { … start(sieve(out)) … }`. `start(f(x))` calls no f, so nothing is unfolded, and ADR 0014's reason, that a cycle of δ has no normal form, does not reach it. A call of itself is refused as it was. What does not end is a function given that is larger each time, one more definition each, and that is refused. How many processes there are is not bounded, as it is not for a `start` in a loop.

## Why not

- **A supervisor of the compiler's, its tree declared as data** (concurrency-research C2): a second thing to learn, and no program of one could be written that the first did not think of.
- **A function value sent in a message**: it would need a representation, a code pointer and a record. Nothing asks for it: what is begun is known where it is begun, and staging makes one definition for each.
- **`one_for_all` and `rest_for_one` as functions of the library**: each takes a list of functions of different kinds, and is three lines of the program's own.
- **The count within a time**, Erlang's *intensity*: a run would then be a function of the clock. The count is of the keeper's life. Whoever wants the other has a keeper of keepers, or the clock.

## Consequences

- Each text of a function given, with the sets of what it holds, is one more piece of the program's one function, not one for each start.
- A call under another clause is now asked in two places: where the text says it (`CheckProcesses`), and where a function given is called (`underClause`).

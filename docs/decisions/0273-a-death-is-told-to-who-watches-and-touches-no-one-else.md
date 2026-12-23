# 0273 — A death is told to who watches, and touches no one else

Date: 2026-12-23
Status: Accepted (hamza, 2026-12-23: "we have 3 words and an address"; "I agree to watch"; "a fault tolerant system should allow flexibility"). Not built. Amends items 2, 3 and 5 of [0270](0270-the-world-is-processes-and-a-death-loses-what-it-held.md), with [0272](0272-what-a-process-takes-is-said-on-its-arrow.md).

## Context

0270 had a `call`, a `via`, a message for a death said at `start`, and a process that died untold take its starter with it. The three programs ([concurrency-programs](../concurrency-programs.md)) written with `start`, `send` and `receive` alone came out shorter, and lacked one thing: a worker that died told nobody, and its boss waited for ever.

## Decision

1. **`start(f(x))`** begins a process and answers its address, and nothing else is said there. **`send(a, m)`**, **`receive`** and **`self`** are 0272's.
2. **`watch(a, m)`**: the caller receives m when the process of a ends, at once if it has. Whoever has the address may ask, as with Erlang's `monitor`. m is a message of the caller's own set, or a constructor given how it ended, `'finished` or `'crashed`. It comes after all that the process had sent the watcher.
3. **A death touches no one else.** What it held is lost, as 0270 has it; its starter goes on, and so do those it started.
4. **To end together is written**: `watch(boss, 'stop)` in the worker. Erlang's `link` is two of them.
5. `call` and `run` are no operations, and `via` none: an answer is a message to an address, and a small process turns one set into another where that is needed. The supervisor and the clock stay the library's. With `call` goes 0270's rule that who waits for a dead process dies.
6. Only `receive` is syntax; the others are functions.

## Why not

- **A message for the death, said at `start`**: only the starter could be told, and who waits for a process it did not start has as much need.
- **A process's children die with it**, proposed for the orphans and refused: a worker may be meant to outlive who started it. The program knows and the language does not.
- **`link` beside `watch`**: it is two `watch`es, and brings exits that are trapped or not.
- **Silence and a clock**: they do not tell the dead from the slow.
- **`run(f(x))`**, a process run to its end and its answer given: "this is just programming patterns, shouldn't need a new keyword".

## Consequences

- A process nobody watches may die unseen, and one whose boss is gone may wait for ever. `oro check` is to say so where it can.
- A process ends by `watch(boss, 'stop)` when it next receives, not at any moment: one in a long step finishes it.
- Erlang's manual orders what one process sends another and does not say that a monitor's message comes after; item 2 promises it, and the pass has to keep it.

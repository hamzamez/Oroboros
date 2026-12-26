# 0301 — Several processors give one processor's run, and an exported function takes one

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26: "I agree", to starting with rounds and letting a timing on a real server decide, and to one processor for each call of an exported function; they had asked to be convinced, being for any order). Nothing is built, and nothing is until a program needs it. Settles questions 2 and 3 of [parallel-research.md](../parallel-research.md) §10; question 1 is [0293](0293-a-message-does-not-overtake-what-caused-it.md).

## Context

A program of processes has a set of runs ([processes.md](../spec/processes.md) §4), and today a target gives one of them, always the same. On several processors it could give any of the set, or be made to give that one still. And a function of ours called by a host's program shares the machine with it.

## Decision

1. **The language promises the set of runs**, as before. A program may not rely on more.
2. **The first lowering to several processors gives the run that one gives**, by turns shared out (parallel-research §3, theorem 2). Whether first come first done takes its place is decided by timing both on a real server, and not before.
3. **`export fn main` may take every processor of the machine**, less where who runs it says so. **An exported function that a host calls takes one**, unless who builds it asks for more.
4. **`oro run` in another order comes first**, with one processor: a seed, and any run the set allows. It is how an author finds that a program has two answers, and `oro check` says when one was found. **Built 2026-12-26** ([orders](../../gauntlet/results/orders-2026-12-26.md)): `oro run -order=SEED`, and `-orders=N`, which says when two answers differ; `oro check` runs nothing, so it is `oro run` that says it.

## Why not

- **Any run from the start.** It is what the promise is, and hamza leaned to it. But a fault of order is then met once in a thousand runs and on another's machine: the book's `rally` loses a line in 332 orders of 1,000, its `primes` had 16 answers, and nobody had seen either. It is not plainly faster: each message pays for a queue any thread may touch, where a turn pays at its end alone. And it is the choice that cannot be taken back: from one run to any no correct program breaks, from any to one is a promise nobody was given.
- **One run, promised.** Then the slowest process of a turn is waited for by meaning, and no better lowering is ever allowed.
- **An exported function takes the machine.** A server on Go that calls ours for sixteen requests has shared its processors out already; sixteen that each take sixteen are slower than sixteen that take one.

## Consequences

- Waiting for the slowest of a turn costs, by the count, 4.4 times one processor where 5.9 was to be had, eight uneven workers on sixteen; 11.9 of 16 with 64 (parallel-research §3). A second of arithmetic in one process holds the others, as it does today, until a step gives way by a count.
- The check may compare the outputs of programs of processes, as it does.

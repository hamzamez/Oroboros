# 0270 — The world is processes that send messages, and a death loses what it held

Date: 2026-12-23
Status: Accepted (hamza, 2026-12-23: "yes I agree to all three", "looks good so far", "I mostly agree", "yes I agree to both"), on [messages-research](../messages-research.md) §12 and §13. Not built. Its item 2 is amended by [0272](0272-what-a-process-takes-is-said-on-its-arrow.md): an inbox is no parameter, and the header says `receive Msg`; its items 2, 3 and 5 by [0273](0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md): `watch`, no `call`, and a death touches no one else. Gives [0081](0081-concurrency-is-typed-processes.md) its meaning and its surface; its lowering, item 5 there, stands.

## Context

0081 made a process a Mealy machine, a crash an effect and a supervisor its handler, and left the surface. The first surface written for it said sizes of inboxes, a `send` that answers *full*, waits with a time, and which tables are moved: the machine's, where the language's integers say nothing of a word (0026, 0079). hamza asked for "a clear model, that can reasoned about and lowers to the fastest implementation possible on any target".

## Decision

1. **The meaning.** A set of processes, each a state and a step that takes one message, changes its own state and sends; and the messages under way, in order between any two processes. A program's meaning is the set of its fair runs. A target's run is one of them, and `oro check` says where there is one answer.
2. **The surface** is `start`, `send` and `receive`; an inbox is a parameter, `in ∈ Inbox(Msg)`, its set stated and checked; an address may be in a message, a reply is an address used once; `call` is the library's.
3. **A process may die at any step, for a reason the program did not write, and its state and the messages that waited may die with it.** Inside one program a message is lost in no other way. Who waited for its answer dies too, unless it asked to be told.
4. **A size is no part of the program.** How an inbox is held is a representation; the share of memory past which a process dies is set where the program is run. An overload is a death like any other.
5. **Time, a refusal, a death told and a supervisor are messages and processes**, of a clock, of the one who is busy, of the one who died, of the one who started it.
6. **The host's concurrency is its layer's**, whole and with its meaning: Go's `go`, channels and `select`, and the `var` lent to a handler (0267).
7. **Parallelism is no process.** A table of a pure function may be computed in any order; how many processors is a representation.

## Why not

- **Any message may be lost**, Armstrong's rule: a pipeline that sums a file would have no answer to prove. Across machines it is the rule.
- **A restart keeps the messages that wait**, agreed the same day and withdrawn: after an overload they overload it again. It is allowed, and not promised.
- **A size at `start`, `offer`, `after`**: the machine's, in the program.
- **`async` and `await`**, Rust's and JavaScript's: a function then says whether it waits, and so does each that calls it. With no recursion the compiler finds the places itself.

## Consequences

- To be built first, being the language's without processes: a message of several values, a table in one, and a set that names itself through an address.
- On paper before the pass: a chat, a supervised pipeline, an overloaded server. Measured before it: a message between threads, a crash's catch, a count at back edges, code size, and a server whose steps do work, against Go, Erlang and Tokio.
- What would prove it wrong: a server that must refuse work sooner than a death does; an answer that depends on the messages kept; a program slower for our scheduler than for goroutines.

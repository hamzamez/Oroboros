# 0278 — Go's channels are values, in Go's layer

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "sure"), built ([channels](../../gauntlet/results/channels-2026-12-24.md)). Reverses [0265](0265-a-wait-for-a-channel-is-a-call-that-blocks.md) items 1 and 2; its items 3 and 4 stand.

## Context

hamza, 2026-12-23: the target layer "exposes the target fully, go has concurrency, we should be able to use go's concurrency as go would". The language's own model is processes ([0081](0081-concurrency-is-typed-processes.md)), the same on every target. Go's `go f()`, channels and `select` are Go's, and a program that says it is Go's may use them. ADR 0265 gave a wait for a channel a call each, `Timer.C(t)` being `<-t.C`, and left the channel out: two threads could then share one, and nothing said what may be shared. [0267](0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md) says it since.

## Decision

1. **A channel is a value**, `go.Chan(T)`, with its two ends `go.RecvChan(T)` and `go.SendChan(T)`, sets made of a set. As an object it is a word over T of at most n letters, and an end (Hoare 1985). `go.chan(T)(n)`, `go.send`, `go.receive`, `go.close` are Go's four, `receive` an `Option` that is `'none` once it is closed and empty.
2. **What goes through one is `Shared`**: who sent it may hold it still. A buffer sent is the sender's no more, as one given to any host that keeps it (ADR 0191).
3. **`go.go(f)` is `go f()`**: f is kept and run once beside everything, so it holds what is shared and nothing else.
4. **A channel of the host's is the channel**: `Timer.C(t)`, `Ticker.C(t)`, `time.After(d)` and `Context.Done(c)` answer theirs, and a wait is `go.receive` of it. Each may then stand in a choice.
5. **A choice is a declaration for each shape**, `select2`, `select_send`, `select_now`, `select_offer`, answering which it was and an `Option` of each; the library's `select` answers a variant, `either`, `send_or`, `poll`, `offer`.
6. **Three rules of the target language**, needed by it and by nothing of Go's alone: a set made of sets is a static argument as one with a name is; `axiom F(T) ⊆ G(T)` is of every T; and `comma_ok` is of each `Option` a declaration answers, a product's component as the answer itself.

## Why not

- **The language's `receive` over a channel**: a process has one queue and a channel is not it. The two models meet at a host call and nowhere else.
- **A `select` of any number of arms as syntax**: no word of the language is Go's alone. A choice of three is three goroutines that send to one channel, or a declaration more where a program needs it.
- **The number of the arm and each side's value as they are**: x is Go's zero where nothing came, and the declaration said x ∈ A, which 0 is not of 5..9. It was written so first.
- **Both, the wait and the channel**: two names for one member, and the checker of declarations holds a name to its host's meaning.

## Consequences

- `time.Tick` and `signal.Notify` have a type now. `rpc.Call.Done` stays the wait: a `Call` is written by the client until its answer is come, so it is not `Shared`, and what waits for it is given it alone.
- Nothing says that a send is received, or that a program does not stop: a send nobody receives waits for good, and a send on a closed channel is a panic. The logic claims neither, as of any host's call.

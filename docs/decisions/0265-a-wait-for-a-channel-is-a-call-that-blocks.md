# 0265 — A wait for a channel of the host's is a call that blocks

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: "yes to both"), built ([waits](../../gauntlet/results/waits-2026-12-22.md)). Before [0081](0081-concurrency-is-typed-processes.md), and nothing of it. **Items 1, 2 and 5 reversed by [0278](0278-gos-channels-are-values-in-gos-layer.md)**, 2026-12-24: the channel is a value and the wait its `go.receive`.

## Context

`time.Timer`, `time.Ticker`, `time.After` and `context.Context`'s `Done` answer by a channel, and were left out for concurrency. What a program of one thread of control does with such a channel is take its next element, which is a call that blocks, as `Accept`, `Read` and `Sleep` are. For want of it `examples/os/every.oro` asked fifty times a second whether it was interrupted.

## Decision

1. **The name of the channel is declared as the wait for its next element**: `Timer.C(t)` is `<-t.C`, and `Context.Done(c)`, whose channel is closed and carries nothing, answers nothing. It is impure, so it stands where it is written.
2. **No channel is a value.** None is given, made, sent on or chosen among: that is a process's mailbox, ADR 0081's. So `signal.Notify`, `rpc.Client.Go` and `Tick` stay out.
3. **A choice of two events is a context below both.** A deadline within an interrupt's context is over at whichever comes first, and `Cause` says which.
4. **That a wait ends is not claimed**, as of any host's call: of a timer that has given its instant, or a context nothing cancels, it does not. Go ends the program where nothing else runs.
5. The checker of declarations holds a wait to a channel: a template that begins `<-` where the host's method answers none, or the reverse, is refused.

## Why not

- **A set `chan T` with a call that receives**: it lets a program hold a channel, which two could then share, and its laws are the ones ADR 0081 has yet to build.
- **A name of ours, `wait`**: a host's names are the host's (ADR 0022); the header says that it blocks.
- **Nothing until concurrency**: these four ask for no process, and a program polled for want of one.

## Consequences

- With processes, a wait is a receive of a mailbox of one writer, the host; the four declarations need not change.

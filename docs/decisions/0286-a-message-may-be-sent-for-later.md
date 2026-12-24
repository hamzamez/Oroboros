# 0286 — A message may be sent for later

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24: "go ahead"), built. Reverses items 1, 3 and 5 of [0277](0277-to-wait-is-the-identity-and-only-the-clock-tells.md). Its research is [outside-research.md](../outside-research.md) §7 and §8.

## Context

0277 had a process wait, by an operation `idle` that the library's module `clock` alone could name. A name the compiler gives to one module is neither the language's nor a target's: no program can say it, and no specification has it. And no program had what time it is, though every target does.

## Decision

1. **What time it is is an observation**, in the library's `time`, with nothing of processes in it. There are two clocks, since there are two laws. `time.micros()` and `time.now()`, in thousandths of a second, are of one that only goes on: of two readings the later is not less, and its beginning is any. `time.unix()` is the wall's, and a person may set it back. Nothing more is claimed of a reading.
2. **`send(a, m, ms)`** sends m to a, to arrive no sooner than ms thousandths of a second from now; the library's `time.after(ms, a, m)` is it, with the time first. It is the language's `send` with a third argument, so a program may write either.
3. **In the meaning it is a message on its way by itself**: it arrives at any later step, in order with no other, not with what the same process sent before it. The world has no clock (0270), so a claim proven of a program holds whatever its times are.
4. **As it is built**, a message arrives not before its time, and two for one moment arrive as they were asked for. The times are the steady clock's. One to a process that has ended is dropped, as any.
5. **To wait is a message to oneself and a `receive`.** So `clock.wait`, `clock.later` and `idle` are gone, and the one place a step ends is a `receive`.
6. **How**: the message is written down at once among those left, and a heap has (when, which, its number). Between two turns those due are sent; with nothing else on its way the program itself pauses, until the first. A target gives two clocks and a pause, `proc/clock`, and nothing else. It is how Go keeps its own (`runtime/time.go`).

## Why not

- **`idle` made every program's**: two notions, a wait and a message, where the second has the first.
- **`time.after` a name the compiler knows in the library**: `idle`'s fault again. The language's `send` has the time, and the library a definition.
- **The host's own timer**, `time.AfterFunc` or `setTimeout`: a second scheduler beside the program's, on Go on another thread, with a lock. windows has none that is not a thread's.
- **A wheel of times**, Varghese and Lauck's (1987) and Erlang's: its gain is that starting and stopping one costs the same however many there are. Nothing is stopped here, and the program asks for the soonest at every turn, which a wheel does not know. Taken again where a program has so many that the heap is seen.
- **A handle to take one back**: a second kind of name, whose message may have come already. Who wants to know which answer it was puts a number in it.
- **One clock**: a length of time read off the wall's is wrong on the day it is set.
- **A date, a zone, a text of a time**: a calendar is its own algebra, and waits for a program.

## Consequences

- "Nothing can happen" is said where no message is on its way, one for later included.
- An address and a message are given now, so `time.after(ms, self, 'late(k))` keeps what is known of k, where 0277's function lost it.
- windows' `Sleep` counts in its own ticks, fifteen thousandths of a second unless a program asked for less, so a message may be so much later there.
- A page's program that sends for later answers a promise; one that does not is a plain function still.
- Go's clock is read as a length from when it was first of use, so its beginning is the program's.

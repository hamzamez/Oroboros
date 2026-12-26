# 0303 — Of two messages for later, the one due first arrives first

Date: 2026-12-26
Status: Accepted (hamza, 2026-12-26: "I don't mind, but what about time of arrival?", answered with the rule below), built. Amends items 3 and 4 of [0286](0286-a-message-may-be-sent-for-later.md).

## Context

A message for later was in order with no other, by the meaning; that two came by their times was the lowering's alone. A program run in another of its orders ([0301](0301-several-processors-give-one-processors-run.md)) showed it: the book's `in-order`, under the heading *By their times, not by their order*, said "third" before "second".

```oro
send(self, "third", 300)
send(self, "second", 100)
```

## Decision

1. **Of two messages for later to one process, the one due first arrives first, however late both are. Of two due at the same moment, the one asked for first.** Due is the moment it was sent and ms after it.
2. **`send(a, m, 0)` is `send(a, m)`**, the unit of the third argument: no time is now, in its order with what the process sends.
3. **Nothing is said of how late one is, nor of one for later and one for now.**

The world still has no clock that a proof may read. A run gives each step a moment, and moments do not go back along what causes what (→ of [0293](0293-a-message-does-not-overtake-what-caused-it.md)). So of `send(a, m, x)` before `send(a, n, y)` it is known without a clock that m is first where x ≤ y, and where x > y either may be, as a step may take any time.

## Why not

- **An order with messages for now**, each being due when it is sent. It holds on one processor, and among several only where all wait for each other at the end of a turn, which 0301 leaves open. A program that needs it sends both for later, or puts a number in the message.
- **How late at most.** No host gives it: windows counts in ticks, a page's tab may sleep.
- **A list for each process of what it asked for later**, in the order asked: `second` above would wait for `third`.
- **No third argument, and `time.after` alone** (hamza asked why it is there). The library's `time.after(ms, a, m)` is `send(a, m, ms)`; without it the library would need a name that no program has, which was `idle`'s fault, or the host's timer, a second scheduler beside the program's.

## Consequences

- The targets did so already, but for item 2: with 0 it went through the timers, behind what was sent after it. A time known only as the program runs is now asked whether it is 0.
- `oro run -order=SEED` draws no other order: one whose time has come waits for the one before it to the same process (`timeCame`, `ir/orders.go`). `in-order` has 3 answers left, by where "first", sent for now, comes.
- `TestAnOrderDrawnIsOneTheMeaningAllows` has four programs more, run by the meaning's own interpreter and by the program made to draw; `PlantTimesUnordered`, `PlantNoTimeIsATime`.

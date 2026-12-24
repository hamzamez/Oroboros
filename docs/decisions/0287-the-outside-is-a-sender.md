# 0287 — The outside is a sender

Date: 2026-12-24
Status: Accepted (the order hamza agreed, 2026-12-24: the time, a message for later, then the outside), built on Go and the browser. Its research is [outside-research.md](../outside-research.md). Lifts for `send` the refusal of [outsidesend](../../gauntlet/results/outsidesend-2026-12-24.md).

## Context

A process of [0270](0270-the-world-is-processes-and-a-death-loses-what-it-held.md)'s world hears only processes. A click, a request and a timer of the host's are none: they are functions the host keeps, and what one did reached the program only through a cell it was lent. A `send` in one was accepted, lost its message on Go, and is refused since.

## Decision

1. **`send(a, m)` may be written in a function the host keeps, or runs beside others.** m is an element of a's set, and only what may be shared crosses, as from a process.
2. **In the meaning the outside is one more name that sends and never receives.** What one run of such a function sends to a process arrives in the order it was sent; with everything else it is in no order. When the host runs it, and whether, nothing says.
3. **Only `send`**, and in the function itself. `start`, `watch`, `send(a, m, ms)` and a definition that has one of them are refused there, with the line: each touches the table of processes, which is the program's thread's.
4. **A program with such a `send` is open.** Where every process waits and nothing is on its way it waits too, since the host may still call. "Nothing can happen" is said of a closed program alone.
5. **It ends when `main` does**, as any. A page's program whose `main` waits for a press for ever is one that never ends, and gives the page back while it waits. What is sent after the end is heard by nobody.
6. **How**: a second queue, that a sender fills and the scheduler empties between two turns, behind a door the target makes, `proc/outside`: on Go a lock and a bell that holds one ring; on a page nothing to lock, since a page does one thing at a time. A closed program has none of it.

## Why not

- **The one queue behind a lock**: every message of every program would pay for it.
- **A process for the outside**, `send` made a message to it: the same queue with a hop more.
- **A channel of Go's for each address**: a message has no one type of the host's, and the page has no channels.
- **`start` from outside**: it is a `send` to a process that starts it, and says so who holds the new one.
- **To refuse an open program that may wait for ever**: whether the host calls again is not the program's to know.

## Consequences

- A page is written as one process that says what a press means by where it is taken, with no state kept beside (`examples/page/reflex.oro`).
- windows has no function kept after its call yet (not-built.md), so nothing sends there from outside.
- A page's program that always has something to do gives the page back never, and so hears no press: as any page's code.
- On Go, where every timer and goroutine is over and `main` waits, Go itself ends the program, "all goroutines are asleep".

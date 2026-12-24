# 0277 — To wait is the identity, and only the clock tells

Date: 2026-12-24
Status: Superseded in its items 1, 3 and 5 by [0286](0286-a-message-may-be-sent-for-later.md): a message is sent for later, and nothing waits but a `receive`. Items 2, 4 and 6 hold of it. Built the clock [0273](0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md) item 5 leaves to the library.

## Context

[0270](0270-the-world-is-processes-and-a-death-loses-what-it-held.md) says nothing of time: a process may take its next step at any moment. A program still has to wait: a tick once a second, an answer that may not come. messages-research has the clock as a process outside the program, `clock.wake(5s, …)`, whose message is one as any other.

## Decision

1. **`clock.wait(ms)`**: the process does nothing for ms thousandths of a second at least. In §4's world it is the identity, since the scheduler may leave a process alone for as long as it likes: the runs of a program with its waits are among those of the program without them. So a claim proven of the one holds of the other, and no proof reads a wait.
2. **What is sent to a process that waits stays**, as what no arm has taken does. The others go on.
3. **`clock.later(ms, act)`** begins a process that waits and then does act, and is written in the language. The clock's message is so the program's own, `clock.later(500, fn() { send(self, 'late) })`, of the set its receiver states.
4. **Nothing is cancelled.** A message that comes too late is one for an arm or for none; who wants to know which answer it was puts a number in it.
5. A wait is where a step ends, as a `receive` is, so `loop { clock.wait(1000); …; again() }` owes no descent.
6. **How**: those that wait are in a heap by their times. Between two turns, those whose time has come are sent a message of the scheduler's; with nothing else on its way the program itself waits: `time.Sleep`, `Sleep`, and on a page a promise, whose function is then `async`, because a page is stopped by nobody.

## Why not

- **`receive { … } after 500 -> e`**, Erlang's: a second form of the one new form, and its time begins again at each `receive`, so a deadline over two of them has to be counted by hand.
- **A process the program sends its times to**, `send(clock, 'wake(500, a, m))`: the clock's set would hold every program's messages.
- **`wait` a word of the language**: one function needs it, and a module names it. What stands beneath is an operation the library's `clock` alone may name.
- **A sleep of the host's**, `time.Sleep`: it stops every process of the program.
- **Handles to stop a timer**: a second kind of name, whose owner may be dead.

## Consequences

- **"Nothing can happen" is said where nobody waits for a time.** A program that waits for ever for a message, beside one that ticks, is not told.
- Two that go on at one microsecond do so in no stated order.
- Windows' `Sleep` counts in its own ticks, fifteen thousandths of a second unless a program asked for less, so a wait may be so much longer there.
- A page's program that waits answers a promise. One that waits for nothing is a plain function still, and holds the page until it ends.

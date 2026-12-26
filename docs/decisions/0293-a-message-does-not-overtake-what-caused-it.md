# 0293 — A message does not overtake what caused it

Date: 2026-12-25
Status: Accepted (hamza, 2026-12-25: "yes", asked by the book session in the words "Should the language promise that a message cannot overtake what caused it?", with three examples and the costs below). It holds on every target today, so nothing is built for it. Extends [0270](0270-the-world-is-processes-and-a-death-loses-what-it-held.md); the derivation is [parallel-research.md](../parallel-research.md) §1 and §10.

## Context

[processes.md](../spec/processes.md) §4 kept the order between any two processes, and said nothing of a sender and another. So of this program it allowed both answers:

```oro
send(p, 1)
send(q, 'pass(p))      // q, told this, sends 2 to p
```

p has 1 first on every target, since one queue holds all messages in the order they were sent. Programs lean on it. Run in every order the meaning allowed, the book's `primes` had 16 answers and its `keep` two, and none of their authors saw it. On several processors each would be wrong now and then.

## Decision

In a run, write a → b where a and b are steps of one process and a is before b, or a sends a message and b receives it, and close that under composition. It is Lamport's *happened before* (1978).

**If the sending of m is before the sending of n by →, and both are to q, then m arrives at q before n.**

- A process's end is its last step, and what is told of its death is sent by it. So a death told, and what was sent because of it, come after all that the dead one sent.
- A message for later ([0286](0286-the-time-is-read-and-a-message-may-be-sent-for-later.md)) and one from outside ([0287](0287-the-outside-is-a-sender.md)) are sent by no process. The law says nothing of when they arrive. What a process does once it has received one is under it as anything is.
- Of two senders neither of which wrote because of the other, nothing is said, as before.

→ is acyclic, so among the messages not yet arrived some one waits for no other, and a run can always go on.

## Why not

- **Leave it unsaid, and have `oro check` tell the author.** The report is wanted anyway, for the races that remain. But an author who starts a worker and then hears of it from another expects this order, and thirteen programs of ours were written so.
- **Promise the one run a target has today.** It is stronger, and forbids any second processor that is not made to wait for the first. Whether several processors keep to one run is another question, and open (parallel-research §10, 2).
- **Order by the clock.** Two machines have two clocks, and it would order messages that have nothing to do with each other.

## Consequences

- **A lowering that gathers messages by processor and hands each batch over on its own is not allowed**, since the batch for one processor may pass the batch that caused it. A message is put at once in the queue of whom it is for, or batches are handed over together at the end of a turn.
- Across two machines it would have to be paid for, by sending with each message what it comes after. 0270 leaves two machines out.
- `primes` and `keep` have one answer as written; `room` has two, found when a program could be run in another order ([orders](../../gauntlet/results/orders-2026-12-26.md) §4): two screens each tell `main` what they saw, and neither because of the other. A true race has two still: in `rally`, `main` hears that bob has ended and may end the program before ada says that she has won.
- The book teaches it as the second of §26.12's laws.

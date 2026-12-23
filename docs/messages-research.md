# Research: processes and messages, the surface

*2026-12-23, for hamza's reading before anything is decided. It gives [ADR 0081](decisions/0081-concurrency-is-typed-processes.md) (a process is a Mealy machine, a crash an effect, a supervisor its handler) its surface, on [concurrency-research](concurrency-research.md) and what [ADR 0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md) built.
Nothing here is built or measured except where a result is named. hamza, 2026-12-23: the model is Erlang's, "let it crash" with it, and "the idea behind all of this is (alan kays) messages".*

## 1. Agreed, 2026-12-23

1. **Sending is a function**, `send(c, m)`; `!` is the language's *not*.
2. **A restart keeps the messages that wait**, and loses the one whose handling crashed. The address stays the process's, so who sends need not know. Erlang loses them all.
3. **A process says the set of messages it takes**, and a message outside it is refused while compiling.

## 2. What is said, with one new word

```
set Msg = 'hit(Reply(Int)) ∪ 'add(0..100) ∪ 'stop

fn counter(in ∈ Inbox(Msg)) {
    var n := 0
    loop {
        receive in {
            'hit(from) -> { n := n + 1; send(from, n); again() }
            'add(k)    -> { n := n + k; again() }
            'stop      -> ()
        }
    }
}

c = start(100, counter)
send(c, 'add(3))
v = call(c, 'hit)
```

**What a process takes is an input, so it is a parameter.** The first sketch had a clause of the header, `receives Msg`. A header's clauses are claims, and this is none: it is where values come from. A set says it, `Inbox(Msg)`, and the header gains nothing. The two ends of one queue are two values:
- `Inbox(M)`, the end that receives. One process holds it: it is not in `Shared`, and it may not be copied.
- `Address(M)`, the end that sends. It is in `Shared`, so it may be captured, and put in a message (Milner's mobility, 1992).

`start(k, f)` makes a queue of k places, runs f on the one end as a process and answers the other.

**`reply` is `send`.** What differs is not what is done and is the address: a `Reply(R)` is an address of R used exactly once. So it is a set, and its once is checked as a buffer's use is: a path that drops it, or uses it twice, is refused (Honda's !R.end, 1993; ADR 0081 item 1).
Its queue has one place and takes one message, so **sending a reply never waits**.

**`call` is a definition**, and no operation:

```
fn call(c, m) { (from, in) = once(); send(c, m(from)); receive in { r -> r } }
```

It stays, in the library, for its one line would be written everywhere, and because it is where the death of the process asked is learnt (§4).

So the operations are three, `start`, `send` and `receive`: Hewitt's actors have them (create, send, and the behaviour for the next message), and Erlang's `spawn`, `!` and `receive` are they.

**`receive in { p₁ -> e₁; … }`** takes the first message in the queue that a pattern matches and leaves the others in their order. Where the patterns cover M, which the compiler knows, that is the queue's head and costs nothing more; where they do not it is Erlang's scan, paid where it is written. It is the one new word, since a `case` must cover its set and this need not.
A message of M that no `receive` of the process takes is reported. `after d -> e` is an arm, taken when d has passed; a program that has one is not determinate.

**Beneath it** is Hoare's conditional critical region (1972), whose proof rule is O'Hearn's (2007): a queue is a shared cell, `receive` a step that starts when a message matches, `send` one that starts when there is a place. No program writes it.

## 3. What a step already is

`hit(n)`, a definition a shared `var` is lent to, is a call answered at once: with no crash a process that only answers and a lock have the same behaviours ([kept-research](kept-research.md) §5), and on Go the lock is 32 times cheaper. So the `var` stays for that, and nothing built is undone. **They differ at a crash**: the `var` keeps what it held before the step, and the
caller dies; a process loses its state, and is started again from its first.

## 4. Letting it crash

A crash ends the process it is in (ADR 0267 item 5). Who learns of it:
- **the supervisor**, a library's function, whose tree is its nesting: `supervise.one_for_one(5, a, b)`, `one_for_all`, `rest_for_one`. A child is a function, and may be a supervisor. Past its count it crashes, and the one above decides.
- **who waits for its reply**: `call` crashes too, as Erlang's does, since the answer will not come. A reply dropped by a crash is not dropped by a path of the program, so the check of §2 stands.

What recovers is apart from what works: there is no `try` around a statement that catches a crash. Beneath the supervisor is one operation, a process run and how it ended answered.

Nothing is started that nobody waits for: `start` is within a supervisor or a scope that ends when its processes have.

## 5. What a message holds

What may be sent is in `Shared`, a number, a text, a frozen table, an address; or is given up by who sends it, a buffer, a `Reply`. So two processes never hold one thing that changes.

## 6. Per target

- **Go**: a goroutine and a channel where every `receive` covers its set; else a queue under a mutex.
- **Browser**: one thread, so a process that waits is an `async` function. Code that waits and code that does not are told apart by the effect ([ADR 0269](decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md)), and no program says it. The hard part.
- **Windows**: a thread each is too heavy for a process an activity, so the state machine of concurrency-research §2.2 is wanted from the start.

What cannot be had of Erlang: a process killed at any moment. Ours ends at its next wait, its loops being proven to end between two; one that is inside a call of the host is waited for.

## 7. The programs, first

1. **A cache filled on a miss**: two requests for one missing file read it once. Its step has to wait, which is what a lock cannot do.
2. **The supervised pipeline** (concurrency-research §6, M2): a reader, workers that crash on a bad input and are started again, one that adds up.

Each written by hand in Go and Erlang beside. **What would prove this wrong**: a program where the queue's size must be known and cannot be; one that needs a message no set could list; one where keeping the messages at a restart makes it crash again and again, by the messages together and not by one.

## 8. For hamza

1. `Inbox(Msg)` as a parameter, and no `receives` (§2).
2. `reply` gone, `send` to a `Reply(R)`; `call` kept as the library's (§2).
3. The state of a shared `var` after a crash, kept, beside a process's, lost (§3).

## References

Armstrong, *Making reliable distributed systems in the presence of software errors* (2003). Hewitt, Bishop and Steiger, *A universal modular ACTOR formalism* (1973). Hoare, *Towards a theory of parallel programming* (1972). Honda, *Types for dyadic interaction* (1993). Kay, *The early history of Smalltalk* (1993). Milner, Parrow and Walker, *A calculus of mobile processes* (1992).
O'Hearn, *Resources, concurrency, and local reasoning* (2007). Cited from memory where concurrency-research and kept-research do not cite them; none reread for this.

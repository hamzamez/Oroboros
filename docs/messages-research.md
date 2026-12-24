# Research: processes and messages, the surface

*2026-12-23, for hamza's reading before anything is decided. It gives [ADR 0081](decisions/0081-concurrency-is-typed-processes.md) (a process is a Mealy machine, a crash an effect, a supervisor its handler) its surface, on [concurrency-research](concurrency-research.md) and what [ADR 0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md) built.
Nothing here is built or measured except where a result is named. hamza, 2026-12-23: the model is Erlang's, "let it crash" with it, and "the idea behind all of this is (alan kays) messages".*

## 1. Agreed, 2026-12-23

1. **Sending is a function**, `send(c, m)`; `!` is the language's *not*.
2. **A death loses its state, and may lose the messages that waited**; the address stays the process's. Inside one program nothing else loses a message ([ADR 0270](decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md), which decides §12 and §13; where §2, §4, §9 and §10 differ, it holds). **An inbox is no value**: the set is said in the header, `receive M`, and the process's address is `self` ([ADR 0272](decisions/0272-what-a-process-takes-is-said-on-its-arrow.md), which replaces §2's `Inbox`).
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

## 6. How it is lowered

*Corrected 2026-12-23. The first form of this section gave each target its own way: a goroutine a process on Go, an `async` function on the browser, a state machine on windows. It was weaker than [ADR 0081](decisions/0081-concurrency-is-typed-processes.md) item 5, whose default is one translation for all.*

**What a process waits for decides what it is**, and each case is a theorem already here:

| it waits for | it is | because | measured, one message |
|---|---|---|---|
| nothing: it only answers | a step under a lock, on its caller's thread; on one thread, no lock | [kept-research](kept-research.md) §5's theorem | Go 14 ns, against 460 with a goroutine and an inbox |
| messages | a step function and a record of what is live | concurrency-research §2.2: with no recursion, the states are the receive points, each with its live values | Go 5.7 ns, browser's engine 13, against 275 and 53 for the host's own |
| the host, in a call that does not come back at once | the host's own unit: a goroutine, a thread; on the browser no call waits, and its answer is a message | §4 there: a scheduler of ours that makes such a call holds back every process | not measured (M4) |
| a window's messages | the host's loop, with our step its handler | the same | |

Each row is the most general that the row before cannot do, so the choice is the least one that a process's effect allows, made by the compiler and named by no program ([ADR 0269](decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md) finds the effect). The figures are [conc-ring](../gauntlet/results/conc-ring-2026-10-04.md)'s and kept-research's: one thread, and steps that do nothing.

**The second row is a pass on the IR, once.** After it a process is an ordinary first-order function, which all four printers print today. No target needs `async`, and the browser is not the hard part.

**What §2 and §10 ask of it.** `receive`, a `call` waiting for its reply, a `send` to a full inbox and an `after` are the four places a process stops, and each is a state. A `receive` that scans keeps its place in the queue. A process made as the program runs is one record more. A crash is caught where the scheduler calls the step, and what the process held is in its record, so it can be released:
Erlang frees a dead process's heap whole, and this is the nearest to it. A process is stopped by not being called again.

**What a scheduler of ours gives besides**: the same order of messages from the same seed on every target (M5), so a program that is not determinate can be tested, and a failure run again. A goroutine cannot give it.

**What is not known**, each to be measured before the pass is written:
1. **Code size.** A `receive` inside nested loops is entered again in their middle, and there is no `goto`: each receive point becomes the rest of the program from there, and the loops around it are written again. It is one of the three things ADR 0081 says would kill this.
2. **How many processes are of the third row on Go**, whose library waits in nearly every call that reads. If all are, the second row is worth little there.
3. **Whether a host call waits** is said by no declaration today. It is owed, as `pure` is, and what is unsaid must read as *may wait*.
4. **More than one processor.** The figures are of one thread. Several schedulers, each with its processes, need an inbox two threads may touch.

A long step holds back the others of its scheduler; a loop's back edge can be a place to stop as well, by the same translation, at a cost to measure (M6).

What cannot be had of Erlang: a process killed at any moment. Ours ends at its next wait, its loops being proven to end between two; one that is inside a call of the host is waited for.

## 7. The programs, first

1. **A cache filled on a miss**: two requests for one missing file read it once. Its step has to wait, which is what a lock cannot do.
2. **The supervised pipeline** (concurrency-research §6, M2): a reader, workers that crash on a bad input and are started again, one that adds up.

Each written by hand in Go and Erlang beside. **What would prove this wrong**: a program where the queue's size must be known and cannot be; one that needs a message no set could list; one where keeping the messages at a restart makes it crash again and again, by the messages together and not by one.

## 8. For hamza

Taken as agreed ("looks good so far", 2026-12-23): `Inbox(Msg)` as a parameter and no `receives`; `reply` gone, `send` to a `Reply(R)`, `call` the library's (§2); the state of a shared `var` kept after a crash, a process's lost (§3).

To decide: §10's six additions, and what a table in a message does on windows.

## References

Armstrong, *Making reliable distributed systems in the presence of software errors* (2003). Hewitt, Bishop and Steiger, *A universal modular ACTOR formalism* (1973). Hoare, *Towards a theory of parallel programming* (1972). Honda, *Types for dyadic interaction* (1993). Kay, *The early history of Smalltalk* (1993). Milner, Parrow and Walker, *A calculus of mobile processes* (1992).
O'Hearn, *Resources, concurrency, and local reasoning* (2007). Cited from memory where concurrency-research and kept-research do not cite them; none reread for this.

## 9. What the others learnt, judged

*2026-12-23, at hamza's asking: the lessons of Erlang and the rest, what the algebra says of each, and whether this restricts. Read for it: Discord's account of Elixir at five million users (2017), the Erlang team's on many senders (2021) and its Efficiency Guide, Hebert's "Handling Overload", the abstract, introduction and conclusions of Fowler, Attard, Marshall, Gay and Trinder's "Special Delivery" (mailbox types), the opening of
Fowler, Lindley and Wadler's "Mixing Metaphors" (2017), and the figures of Tu, Liu, Song and Zhang's study of Go's bugs (2019), these last by its abstract. Their numbers are theirs, on their machines.*

| lesson | the numbers | the algebra | here |
|---|---|---|---|
| **A message is copied**, since each process has a heap of its own | Discord read one table a process kept: 12 µs a question, 7 through a copying store, 0.3 where it was shared | what cannot change needs no copy: a frozen value's right to be read may be duplicated | shared by reference on Go and the browser. **Windows has no collector, and this is open** (§10) |
| **A process is one at a time** | one guild of 30,000 listeners took 0.9 to 2.1 s to publish an event | a process is a total order of its messages. Only steps that commute may be taken apart | the same limit, and no word lifts it. `oro check` can say which steps commute, which is where a process may be split |
| **An inbox without an end** takes the machine with it | Discord's outages: a request timed out, was asked again, and the old one stayed in the queue | a queue is a resource with a size | it has one. **Waiting is not enough** (Hebert): who sends must be able to be told no |
| **A scan of the inbox** | the whole queue at each receive; Erlang's compiler finds the pattern of a call and its answer, and starts there | an answer in a queue of its own needs no search | `call` waits on its own inbox of one place, so there is nothing to find. A `receive` that may scan is reported |
| **Many senders to one process** meet at its lock | rebuilt in OTP 25 | only the order of one sender's messages was ever promised, so different senders need not meet | promise that and no more, from the first day |
| **Messages do not end deadlock** | of 171 bugs in Go programs, 85 blocked, and 58% of those were of messages | a cycle of waits. Calls that only go down an order have none (Dijkstra, 1968). Mailbox types find a process that waits for itself, and not two that wait for each other | the graph of who calls whom is computed, and a cycle reported |
| **One set for all that a process hears** ("type pollution") | | an address is contravariant: with f : A → B, an address of B is an address of A | §10's `via` |

**And one that is ours.** That a step ends ([kept-research](kept-research.md) §8 item 4) says that no process is starved for ever; it does not say *soon*. Erlang takes the processor from a process after some thousands of steps. Go does as well. Where the scheduler is ours, on windows, a step of a second holds back every process of its thread: more than one thread,
or a yield at a long loop's back edge, its cost to be measured (concurrency-research's M6).

## 10. Is it as expressive as it can be?

Nearly, and not as §2 has it. In principle nothing is lost beside Erlang or Go: actors and channels translate into each other with types and meaning kept (Fowler, Lindley and Wadler). What a program meets is another matter. **Six things are missing from §2**, each needed by an ordinary server:

1. **A message that holds an address of its own kind.** `set Msg = 'join(Address(Msg)) ∪ …` has a set that names itself, which is refused today (*recursive data is a flat table and indices into it*); and two sets that name each other are refused too, at any length of the circle ([circle](../gauntlet/results/circle-2026-12-23.md)). The refusal is right of `'peer(Msg)`, whose values are made of Msg's. An address is a name and is made of no message, so under `Address` and `Reply` the equation is well founded, whatever Msg is. The rule is to be
   *no set contains itself but through an address*. Without it no ring, no chat and no process that introduces itself can be written.
2. **`offer(c, m)`**, `send` that answers whether there was room, and never waits.
3. **`via(c, 'got)`**, the address that puts what it is sent under a constructor: `via : Address(B) × (A → B) → Address(A)`, for f a constructor, so data and no closure. A library's process answers a client whose messages it cannot know, and a process asks without waiting.
4. **A question withdrawn.** A `call` that gives up takes its message out of the queue if nobody has taken it, and a server can ask whether a reply is still wanted. It is what broke Discord twice, and Erlang cannot: the queue is the receiver's.
5. **Processes made as the program runs**, one for a connection, and tables and maps of addresses.
6. **More than one plain value in a message, and a table.** Built for a pair, a record, a table and a map ([payloadparts](../gauntlet/results/payloadparts-2026-12-23.md)): each is the variant's parameter, applied. Left, `'get(key, from)` without the pair's own parentheses.

**What stays out, and what it costs:**
- *A function in a message.* No closure outlives staging. A program is closed, so its jobs are finitely many and a variant says them (Reynolds, 1972). A spelling is lost and no program.
- *A message no set lists.* Kay's late binding, given up for the proof (§1 item 3).
- *Waiting to send or to receive, whichever is first*, Go's `select` with both. No model of asynchronous sends has it (Palamidessi, 2003). `offer` and a `receive` are what is written.
- *Killing a process at any moment*, and *a process on another machine* (§6, concurrency-research §8).

**Decided: a table in a message on windows is moved where it is sent once, and counted where it is sent again** (hamza, 2026-12-24, [ownership-research](ownership-research.md)); not built. On Go the collector frees what two processes read. On windows a table is released at its owner's death (ADR 0096), and a message has two. By liveness: where the sender reads it no more it is moved, for nothing; else it is copied, or counted, as Pony's collector does. Moved and copied first, the copies reported; a count when a program is slow by one. Between processes of one scheduler (§6) a count needs no atomic operation, so it is cheaper there than Pony's. Not measured.

## 11. Sources of §9 and §10

[Discord](https://discord.com/blog/how-discord-scaled-elixir-to-5-000-000-concurrent-users), [many senders](https://www.erlang.org/blog/parallel-signal-sending-optimization/), [Efficiency Guide](https://www.erlang.org/doc/system/eff_guide_processes), [Hebert](https://ferd.ca/handling-overload.html), [Special Delivery](https://arxiv.org/abs/2306.12935), [Mixing Metaphors](https://arxiv.org/abs/1611.06276),
[Go's bugs](https://songlh.github.io/paper/go-study.pdf), [Pony on backpressure](https://tutorial.ponylang.io/runtime-basics/backpressure). Palamidessi, *Comparing the expressive power of the synchronous and asynchronous π-calculi* (2003), and Reynolds's *Definitional interpreters* (1972) from memory.

## 12. Held to the rule that settled the integers

*2026-12-23, after hamza: "a clear model, that can reasoned about and lowers to the fastest implementation possible on any target", the target's layer giving the target whole and the language's own saying nothing of the machine. A proposal; where it differs from §2, §9 and §10 it is meant to replace them.*

An integer is an element of ℤ; how it is held is chosen by what is proven, and changes no answer (ADR 0026, 0079). Put so:

**The meaning.** A *world* is a set of processes, each a state and a step δ : S × I → S × O\*, and the messages under way, each to one process, in order between any two. One thing happens at a time: some process takes the first message it can take, changes its own state, and sends. A program's meaning is the set of its runs, fair ones: a message is taken in the end if its process goes on
taking. (Agha's configurations, 1986; the chemical machine of Berry and Boudol, 1992.) **The law**: a target's run is one of them. Where there is one run up to the order of steps that commute, the answer is one, and `oro check` says so.

**What a proof is.** A process alone is a loop: a set that holds of its state at the start and after each message, proven as a loop's invariant is today, with what a message's set says assumed where it is taken and owed where it is sent. No proof mentions an order of threads.

**What leaves the surface**, being the machine's and no part of that:

| was proposed | is instead |
|---|---|
| a size, `start(100, c)` | **a representation.** A sender held back by a full inbox does what a slower sender does, so every run with bounded inboxes is a run without. What a bound can add is a stop the meaning has not: the one held back waits for one process, so the chain is walked, and where it ends at itself, or at a process none of whose messages can be taken, the inbox grows (Parks, 1995, for Kahn's networks). A bound that is proven, one question for each asker, is an array; else `oro check` says it may grow |
| `offer`, told no | **a message.** Who is busy answers `'busy`: the count of work accepted is a process's state, and the refusal its decision |
| `after d` | **a message**, of a clock, which is a process outside the program: `clock.wake(5s, via(me, 'late))` |
| a table moved, copied or counted | **a representation.** A message is a value. A table changed after it is sent is changed in a copy, as one put in a `var` is ([valuestore](../gauntlet/results/valuestore-2026-12-23.md)); where nobody reads the old one there is none |
| a question withdrawn | a message, `'forget(id)`, where a program wants it |
| `attempt` | **a message**: a process's death is told to the one who started it, `start(f, via(me, 'died))`; started with no such address it takes its starter with it |

What is left: **`start`, `send`, `receive`**, an address, `via`, a reply used once. A supervisor is a process as any other, written in the language, and the clock, the disk and the network are processes outside it.

**What this does not hide**, since it is no detail:
1. *There is more than one run.* `a + b` has one answer and two clients of one server have two. The language's promise is the set, and a program with one answer is told so.
2. *Deadlock* is the model's: two processes each waiting for the other's reply. Reported, by the graph of who asks whom.
3. *A process that dies inside a call of the system*, and *time*, are the world's.

**Parallelism is no part of it.** Summing a table on eight processors has one answer and no process: `array { f(k) : k ∈ 0..n-1 }` of a pure f may be computed in any order, so how many processors is a representation. Written as processes it is slower and says less.

**The host's layer.** Go's own is not whole today: `sync` is declared, and `go f()`, a channel and `select` are not. They are Go's, with Go's meaning and no claim of another target, and the logic reasons of them as it does of `http.HandleFunc`: `go f()` applies once, elsewhere, a function that captures only what is shared; a send on a channel gives up what it sends. A `var` lent to a handler
(`hits`) is of this layer too. A process of the language's never needs them, and its lowering on Go may use them.

**What would prove this wrong**: an inbox whose growth cannot be told from a program's need, so that `may grow` is said of every server; a `'busy` answered too late because the one who answers is the one overrun, when the refusal has to be the queue's; a program slower for a scheduler of ours than for goroutines.

## 13. Messages that may not arrive, and what is bought and paid

*2026-12-23, after hamza: parts crash and the others go on, a message is not guaranteed to arrive, as in the world; and what does it cost, and what is the best that can be had. A proposal.*

**The rule.** *A process may die at any step, for a reason the program did not write, and what it held is lost with it: its state and the messages that waited.* A message is lost in no other way. Armstrong's thesis promises less, that any may be lost; but then a pipeline that sums a file has no answer to be proven, and inside one program nothing loses a message but a death. Across machines his is the rule.

**It answers §12's overload.** A process that has outgrown its share of the memory dies by that rule, as by any other fault. Its supervisor starts it again, empty, and who waited is told. So no size is in the meaning and `'busy` is not needed for safety: it is a courtesy. §12's second line of doubt goes. Two things follow:
1. **The share is what contains the fault.** With no limit for each process the memory of all is what runs out, and every process dies: it is what happened to Discord, on Erlang. The limit is the machine's, set where the program is run, and no word of the program. On Go it can count the messages that wait and not all that a process allocates, and running out of memory there ends the program whatever is caught.
2. **"A restart keeps the messages that wait" (§1 item 2) cannot be a promise.** Kept after an overload, they overload it again; §7 named this as what would prove it wrong. The rule allows keeping them and does not require it: kept where one message caused the crash, dropped where their number did.

**What is proven still holds.** A safety claim is of every run, and a run in which a process died is one, so the claim holds at every start and after every message. What a death takes away is that an answer comes. `call` therefore dies with the process it asked, unless the program asks to be told; inside one program a death is known, so there is no guessing by a clock. **One thing is the program's**: a request sent again may be
done twice, if the first was done and only its answer lost. An identity in the message, or a request that may be repeated, as in the world.

**Bought**: a failure stays where it is; each process is proven alone; no races on memory; a run that can be replayed.

**Paid**, against a loop or a lock written by hand:

| | cost | known? |
|---|---|---|
| a message between processes of one thread | 2 to 13 ns, a write and a push | measured, steps that do nothing (conc-ring) |
| a question to a process that only answers | a lock, 14 ns on Go; on one thread a call | measured; the call is derived |
| an idle process | 76 to 152 bytes | measured |
| a message to another processor | 13 ns where many are in flight, 226 with a hundred, 16,000 alone | [conc-known](../gauntlet/results/conc-known-2026-12-24.md) |
| catching a crash | once for each turn of the scheduler, 0.2 ns a message; nothing for the program's own | [conc-known](../gauntlet/results/conc-known-2026-12-24.md) |
| the state at a crash | nothing: it is dropped, so there is nothing to undo | derived |
| counting a process's memory | an addition at each allocation or message | not measured |
| a long step on a scheduler of ours | the others wait, or a count at each back edge, whose cost is under the noise | [conc-known](../gauntlet/results/conc-known-2026-12-24.md) |

**The best there is.** Between two processes, each the other's only partner, whose rates are known, the order of steps cannot be seen (Kahn 1974; Lee and Messerschmitt 1987), so the two may be one loop and the message a variable: nothing at all. So the bound is the loop, the lock or the event loop that a good programmer writes, and each has a theorem that takes a process there. What no compiler takes away is that one process is one at a time: a hot one is split
by the program, by key.

**To measure first**, on a quiet machine, by hand, before any pass: a message between two threads, alone and sent in batches; the crash's catch; a count at the back edge; and a server whose every step does real work, against the same in Go with goroutines and in Erlang.

## 14. Beside Tokio

*2026-12-23, at hamza's asking; Tokio's [tutorial](https://tokio.rs/tokio/tutorial/spawning), [task module](https://docs.rs/tokio/latest/tokio/task/index.html), and its accounts of [the scheduler](https://tokio.rs/blog/2019-10-scheduler) and [the budget](https://tokio.rs/blog/2020-04-preemption). Measured: [conc-tokio](../gauntlet/results/conc-tokio-2026-12-23.md).*

**The same machine beneath**: Rust's compiler makes an `async` function a state machine, whose states are its waits, and a scheduler runs them. That is §6's second row, and Tokio is the proof that it carries real servers. **A different thing above**: Tokio is a library to run tasks, and the model is the programmer's.

| | Tokio | here |
|---|---|---|
| where a process stops | written, `.await`, and each caller `async` | found |
| a long step | holds back its thread: a budget of 128 operations is counted at Tokio's own operations alone, since it cannot put a count in a loop | can, the compiler being ours (M6) |
| a panic | an `Err` to who holds the task's handle, if anyone looks; supervision is another library's | a death, told; a supervisor in the language's library |
| what tasks share | anything `Send + 'static`, a lock among them | nothing but what cannot change |
| a full queue | the programmer's: bounded, its size chosen, or not | the compiler's, and a share |
| a call that blocks | the programmer must know, and write `spawn_blocking` | a declaration says it, owed (§6) |
| a task stopped from outside | dropped at any `.await` | not offered |
| many threads | work stealing, years of tuning | **not built, not measured** |

**What to take**: the fixed queue for each thread and stealing by halves; the slot for the task just woken, which is a message's receiver; few threads searching at once. They are the scheduler's and none is the program's. **On Rust as a target**: not one; if it were, Tokio would be its host layer.

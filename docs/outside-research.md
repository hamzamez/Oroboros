# The outside is a sender: the clock, and why `idle` should go

*2026-12-24, for hamza to decide §6. It asks what [ADR 0277](decisions/0277-to-wait-is-the-identity-and-only-the-clock-tells.md) should have asked: is time an operation of the language, or the host's? hamza: "if should be part of the language then it should be, otherwise our libraries can also reach for the target api".*

## 1. What is there, and what is wrong with it

`lib/clock.oro` has `pub fn wait(ms) () { idle(ms) }`, and `idle` is a name the compiler gives the module `clock` alone (`core/reduce.go`).

1. **A name is the language's or a target's.** `idle` is neither: no program may write it, and no target declares it. No other name is given to one module of the library alone (asked of the source).
2. **It departs from what was agreed.** [messages-research](messages-research.md) §10 has a delay as "a message, of a clock, which is a process outside the program", and the clock, the disk and the network as processes outside it. ADR 0277 cites it and builds something else.
3. **It hid a hole.** The outside was never built. Every target has a timer declared, and a program may give it a function that sends to a process. It compiles, and is wrong:

| program | what happens |
|---|---|
| Go: `time.AfterFunc(300000000, fn() { send(me, 'tick) })`, then `receive` | the program stops: "nothing can happen: every process waits for a message, and none is on its way", with the timer still due |
| Go: 20,000 such timers of a microsecond, half a second, then the messages counted | **897** received, one run. The function appends to the scheduler's queue on another goroutine, with no lock |
| the browser: `window.setTimeout(fn() { send(me, 'tick) }, 300)`, then `receive` | read in the emitted text and not run: the loop throws the same sentence before the page can call the function |

The first two are main's at 62c02efe.

## 2. The algebra

**The world is open.** A configuration of actors has an interface: *receptionists*, the actors the outside may send to, and *external actors*, those outside it knows (Agha, Mason, Smith and Talcott 1997). The outside acts on it in one way, by a message to a receptionist. So the runs of [processes.md](spec/processes.md) §4 need one more step:

    outside:   a message m ∈ M arrives for p, where p's address has been given to the host

An address is given to the host where a function the host keeps, or calls on another thread, holds it. That is a property of the text, so the compiler knows which programs are open.

- **A closed program** has no such step, and is what is built today. An empty queue means nothing can happen.
- **An open one** may always take one, so an empty queue means only that it is the outside's turn. "Nothing can happen" is false of it.

**What is proven stands.** A process's invariant assumes of a message only that it is in M, and a send from the outside owes that as any other does.

**Time needs nothing more.** Abadi and Lamport (1994) put time in a program as one ordinary variable, `now`, changed by a step of its own, with no logic of time. Here `now` is the outside's, and what a program sees of it is a message.

**Is `wait` an operation?** Let d be a delay.

- From a `wait`, `later` follows: `later(d, act) = start(fn() { wait(d); act() })`, which is what `lib/clock.oro` has.
- From a `later` of the host's, a wait follows in a process that takes the wake: `later(d, fn() { send(self, 'woke) }); receive { 'woke -> () }`. The other messages stay in the queue, since a `receive` takes the first that has an arm.

Each gives the other, and the second asks that `'woke` be in the process's set. So the question is which of the two is there already. **The outside's step is needed whatever is decided**: a click, a request, a file read and a timer are all of it. With it a `wait` adds nothing a program cannot write. Without it, a `wait` gives a clock and no other part of the outside.

## 3. The literature

| | time is | |
|---|---|---|
| Timed CSP (Reed and Roscoe 1986; Schneider 2000) | **an operator**, `WAIT t`, added to the language; it does nothing and ends after t | the one primitive added to CSP; timeouts are derived from it |
| Erlang | **syntax**, `receive … after d -> e`; and a function, `erlang:send_after(d, p, m)`, that sends a message | both; its manual calls `send_after` cheaper than its `timer` module's timers |
| Concurrent ML (Reppy) | **a value of the library**, `timeOutEvt t`, an event as those of channels are | |
| Akka Typed | **a library**, `startSingleTimer(m, d)`: a message the actor sends itself | |
| Abadi and Lamport 1994 | **a variable** of the program's world | no new logic |

The algebras and Erlang make it the language's, openly, with a name everyone may write. The libraries make it a message or an event. None has a word its own programs may not use. *Read in abstracts, manuals and search results, not in the full papers.*

## 4. The three designs

**A. A word of the language**, `wait(ms)`, for every program. Timed CSP's. Each target makes it, as today. It is the smallest change, one name's visibility. It is one more word, and the outside is still not built.

**B. The outside is built, and the clock is a library over each target's own timer.** Nothing is added to the language, and `idle` is deleted. `clock` is a module each target gives, as `io` and `os` are:

```
go        later(ms, act)  =  time.AfterFunc(ms * 1000000, act)
browser   later(ms, act)  =  window.setTimeout(act, ms)
windows   later(ms, act)  =  a timer of the system's (§5)
```

**C. As it is.** Refused by §1.

## 5. What B asks

- **The scheduler, of an open program only**: a second queue for the outside, read where a turn ends. On Go behind a lock, since a sender is another goroutine; on the browser none, there being one thread. Where both queues are empty the program waits for the outside and does not end: on Go it sleeps until a sender wakes it, on a page it gives the page back. A closed program is compiled as today, and its messages cost what they cost.
- **"Nothing can happen" is said of a closed program only.** An open one that waits for ever is not told, as ADR 0277 already says of one that ticks.
- **Windows is the hard one.** A function the host keeps has no representation there yet (not-built.md), and a timer's needs one. *A lead, from memory and not tried*: `SetWaitableTimer` with a completion routine, which the system runs on the program's own thread while it waits in `SleepEx`; no second thread, so no lock. Until then a windows program of the clock is refused, where today it runs.
- **What a program writes changes** where it calls `clock.wait`: one example, one chapter's.

```oro
// today
loop { clock.wait(1000); send(screen, 'tick); again() }

// with B, in a function `receive 'tick`
me = self
loop {
    clock.later(1000, fn() { send(me, 'tick) })
    receive { 'tick -> { send(screen, 'tick); again() } }
}
```

It is longer by a line, and says what is true: a process that waits is one that waits for a message.

## 6. For hamza

**Recommended: B.** The outside must be built whatever is decided about time, and then nothing is left for a word to do. `idle` stays until windows has its timer, so that no target loses its clock on the way, and is deleted in that step.

**First, whatever is decided**: a `send` in a function the host keeps, or may call on another thread, is refused until the outside is built. It loses messages today.

*Left open*: what of a page's or a server's program should end it, once `main` waits on the outside alone.

## 7. Three questions, and not one (hamza, 2026-12-24)

§2 mixed what hamza separates: **what time it is**, which has nothing to do with processes; **a function the host calls later**; and **how a program says it**.

**1. Now.** It is an observation, `now ∈ ℕ`, impure, and every target has it: `time.Now`, `Date.now` and `performance.now`, `QueryPerformanceCounter`. The library has none for a program: two of its own targets' files have one the compiler alone uses. There are two, with different laws. The *steady* one only goes on: of two readings the later is not less, and nothing else is known. The *wall's* has no law, since a person may set it. A length of time is of the first, a date of the second.

**A wait follows from now, in meaning.** A process that sends itself a message and looks at the time at each one, until enough has gone, is a wait; written with `go/time`'s `Now` and `Since` alone it runs and wakes (2026-12-24). No word is needed, and no timer. What it costs is a core that does nothing but look. So the host's timer is not a second notion of time: it is **the fast implementation of that loop**, which changes no run but how many looks there are. That is the reason `idle` had no right to be a word.

**2. A function the host calls later** is §2's outside, and is wanted for a click and a request with no clock in sight. Now does not give it: now answers who asks, and tells nobody.

**3. What a program writes.** Once the host's function may send, all it has to do is send, so a program should not write a function:

```oro
time.after(1000, me, 'tick)     // 'tick comes to me, no sooner than in a second
```

It is Erlang's `send_after`: how long, whom, what. It takes `clock.later`'s place, whose function ran in a process of its own and would now run on the host's thread, where only a send is safe. *Not yet possible as a library's definition*: a function given away may not hold a message of the program's set, refused today ("holds a value of M, a tuple of 2").

**The order**: 1 alone, now. 2 after it. 3 with 2, being what 2's function is for.

## 8. How a timer is made, and what that corrects (2026-12-24)

Read in Go 1.27.5's source, `time/sleep.go` and `runtime/time.go`. `AfterFunc(d, f)` asks no system timer for f. It puts (now + d, f) in a heap of the runtime's own, ordered by time. The scheduler looks at the heap's first before it picks what to run next; one that is due is taken out and run as `go f()`. Where nothing can run, the thread sleeps until the first is due, in the same call that waits for the network.
**So Go's timer is a heap, `now`, and one sleep.**

**Ours is the same already**, on all three targets (`ir/timers.go`): a heap of (when, process), looked at between two turns, and one pause where nothing else is to do. On windows `now` is `QueryPerformanceCounter` and the pause `Sleep`.

**§5 is therefore wrong of windows.** A timer needs no function the system keeps, no `SetWaitableTimer` with a routine, no second thread and no lock. And §4's table is wrong for the other two: over `time.AfterFunc` or `setTimeout` a program of processes would have a second scheduler beside its own, on Go with a lock. The heap is better on each, and is there.

**What is left of `idle`**: its name. The heap holds *who goes on*; it should hold *what is sent to whom*. Then `time.after(ms, a, m)` is a `send` that arrives no sooner than ms, a function of processes as `send` is, the same on every target, every program's to write; each target gives `now` and a pause. The wait it replaces is `after` and a `receive`.

**What the outside still needs**: a click, a request, a function given to `AfterFunc` by a program that wants Go's own. There the pause has to be one a sender can end: on Go a lock and a signal, on windows a wait for an event with a time and not `Sleep`, on a page nothing more, since the page calls.

**Built** ([0286](decisions/0286-a-message-may-be-sent-for-later.md)): `now` and `time.after`, the language's `send(a, m, ms)`; and the outside ([0287](decisions/0287-the-outside-is-a-sender.md)), on Go and the page.

**The order was**: `now`; `time.after` on the heap that is there, and `idle` deleted with it, on every target at once; the outside by itself.

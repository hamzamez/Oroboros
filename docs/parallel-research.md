# Research: a program of processes on several processors

*2026-12-24. Every process runs today on one scheduler in one thread, on every target ([lowering-research](lowering-research.md)). This asks when and how it should use more, with no word of it in the program. Nothing is built in the compiler. What was run is in [experiments/concurrency/turns](../experiments/concurrency/turns/), by hand, and it was run for its answers: **no time was taken**, and §8 says which are owed.*

The short version:
1. **Any number of processors can give the run that one gives**, message for message. A turn of today's scheduler is shared out, and what it sends is put where one processor would have put it (§3). So how many there are is a representation, as an integer's is, and no answer depends on it.
2. **A turn is worth sharing when it has well over 20 µs of work in it**, and none of the programs we have comes near. So the program comes first (§4, §9).
3. **A table of a pure function comes before any process** (§2): it is one turn in which nobody sends.
4. **Our own programs lean on more than the meaning promises**, and `oro check` does not say so (§1). It is found here, and matters with one processor too.

## 1. The law, and what is promised beyond it today

[processes.md](spec/processes.md) §4 gives a program a set of runs. One thing happens at a time; the order is kept between any two processes, and nothing is said of a sender and another.

**Theorem 1. Let each process do its steps one after another, each list ℒ(p, q) be one that a send and an arrival act on whole, and nobody else read what a process holds. Then what several processors do is a run of §4.**
*Why.* Two steps of different processes touch no place in common but the lists, and what is done to a list is in some order, which respects each processor's own. Take any one order of all the steps that extends both. In it each step finds what it found, since what it reads was written by its own process or came off a list. One thing at a time in that order is a run; it is fair if each processor goes on taking, since a step ends (§5 there). ∎
It is Bernstein's condition (1966) and Mazurkiewicz's traces (1977), which `oro check` uses already for a host's calls ([orderreport](../gauntlet/results/orderreport-2026-12-23.md)). Blelloch, Fineman, Gibbons and Shun (2012, theorem 1) prove the form §3 needs: where all that may happen at once commutes and each operation is whole, a program has one trace.

**One part of the theorem is not free: the outside.** Two processes that both write to the console are in no order with each other, so either order is a run; but the host may not bear two calls at once, and nothing we declare says of a call that it may be made by two. So:

> **A process that touches the outside, or a host's object nobody may share, is *tied*: the first processor does its steps, in the order of their messages.** The others may be done anywhere.

A process's footprint says which it is ([ADR 0269](decisions/0269-an-effect-is-a-footprint-and-the-ways-a-call-may-not-come-back.md)). In `examples/processes` it is `main` alone, in each of the six. It is also what a page and a window ask, whose objects belong to one thread.

### What the lowering promises besides

One queue in the order of sending is stronger than the meaning in four ways:

| today, of a program that hears nothing from outside | example, in `experiments/concurrency/turns` |
|---|---|
| a. **there is one run**, the same each time | |
| b. **an effect comes after its cause**: main sends 1 to p, then has q send 2 to p; p always has 1 first | `told.oro` |
| c. **the way of fewer hops is the faster**, whatever the steps cost | `hops.oro` |
| d. no two host calls overlap | |

Do programs lean on these? `orders.go` runs a program as §4 has it, any thing that can happen next. Of the programs of the book's chapter and of `examples/processes`, thirteen can be run by the interpreter, end, and read no clock; 400 to 2,000 orders each:

| | answers | what was met |
|---|---|---|
| `count`, `crash`, `mean`, `steps`, `urgent`, `walk`, `watch`, `total`, `group` | 1 | |
| the book's `primes` | **16** | 3 before 2, in 12 orders of 1,000 |
| `examples/processes/primes`, asked to 30 | **3** | "9 primes, the last 23" for 10 and 29, in 11 of 2,000 |
| the book's `keep` | **2** | a worker begins again before job 1 is said to be done |
| the book's `rally` | **2** | "ada has won" is never printed, in 332 of 1,000 |

And `left.oro`, the end of `room.oro` made small since the interpreter has no map: a member who was told to quit is still told what is said, in 9 orders of 2,000. **None of these is wrong today, on any target.** Each would be, now and then, on several processors that keep the meaning and no more.

**All but `rally` lean on b.** With one law more, *what was sent because of a message arrives after it*, `primes`, `keep`, `left` and `told` have one answer in 500 to 1,000 orders each (`causal.py`). It is Lamport's *happened before* (1978) and Pony promises it: msg1 to B, then msg2 to C, whose msg3 to B comes after msg1 (Clebsch and others 2017, §3.1). They need it too, to count references. It costs nothing where a message is put at once in the queue of whom it is for. **It is lost where messages are gathered for each processor and handed over together**,
as [conc-known](../gauntlet/results/conc-known-2026-12-24.md)'s form does: the batch for C's processor may go before the batch for B's. `rally` is a true race: `main` hears that bob has ended and ends the program before ada says that she has won.

**`oro check` says nothing of this.** It reports whether the order of a host's calls can matter, and for the six examples prints no line of the kind. Processors do not change what it should say, since the set of runs is the meaning's. They change what it costs to say nothing.

## 2. First, a table

```oro
fn steps(k ∈ 0..999999) (0..200) {
    loop n = k + 1, s = 0 {
        n == 1 || s == 200 || n > 2^40 -> s
        n % 2 == 0 -> again(n / 2, s + 1)
        else -> again(3 * n + 1, s + 1)
    }
}

t = alloc(array { steps(k) : k ∈ 0..999999 })
```

(`collatz.oro`, accepted on Go, the browser and windows, 8 of 8 operations proven and both loops; "2463 takes 200".)

**The law is purity's alone.** t is a function; its place k is steps(k), whoever finds it out and when. There is no message, no process and no order. ADR 0270 item 7 has said so.

**What has to be true, and is or is not known today:**
- *f is pure.* Known. *It ends*: proven.
- *f may fail*, `abandon("at " ++ …)`. Today the loop stops at the least k that fails, 3 where 3 and 7 do. **The least it stays**: runs of places are taken in order, no run after a failure is begun and those begun are ended, so every place below the least was found out. The first who fails in time gave another answer in 449 and 458 tables of 900 (`table.go same`, planted); the least gave the plain loop's in all.
- *Where the table is made.* `array { … }` without `alloc` is a rule, and each read finds its place out again: written so, `collatz.oro` counts every number twice. So what is shared out is a table that is stored.
- *Two processors do not write one line of the cache*: a byte a place here, so places are taken 64 at a time.

**When it pays.** Nobody knows steps(k)'s cost before. So **the loop begins on one processor, and the others are called when it has been at it for some wakings and has as much left**: Acar and others' heartbeat (2018). Their bound: with a thread made at most once in N of work, and τ its making, the work is at most (1 + τ/N) times that of the plain loop, for every program. They measured τ about 1.5 µs and took N = 30 µs for 5%. A small table then costs a look at the clock now and then, and no program is told how large is large.

**It is a turn in which nobody sends** (§3): the same processors, begun and waited for in the same way. So it is built first, and most of it is kept.

**What it does not have is a program.** The 40 tables written `alloc(array { … })` in `examples` were read, a line each: every one is a copy, a list of constants or a little arithmetic a place. `mandel.oro`'s picture is dear, and is a function that Go's encoder calls pixel by pixel. A sum over the table is the next thing asked, and is a loop today: `+` on ℤ is associative, so it may be cut, and on doubles it is not, so it may not.

## 3. Then processes, a turn at a time

**What is there.** `ir/schedule.go` has two lists. A *turn* takes the messages of `now` in order and puts what is sent in `next`; then the two change places. So within a turn no message sent is received.

**Theorem 2. Share the messages of a turn out by whom they are for, each process's done in their order by one processor. Put what the k-th send of message i sends at place base(i) + k, base(i) being how many the messages before i sent. Then `next` and every process are what one processor leaves.**
*Why.* The step of message i reads the message and its process's row, written before by the same process's steps, done by the same processor in order. It writes that row, rows it makes, and its sends. Steps of two processes touch nothing in common, so any order of them leaves the same rows (Bernstein). The place base(i) + k names no processor. ∎

By induction on turns the run is one: **the answer is one processor's, on any number of them.**

```
turn, one processor         turn, two
now:  a₁ b₁ a₂ c₁           first: a₁ a₂      second: b₁ c₁
next: what a₁ sent,         each writes how many it sent:  a₁ 2, b₁ 0, a₂ 1, c₁ 3
      b₁, a₂, c₁            base: 0, 2, 2, 3; each puts its own where they go
```

**Four things touch another process's row, or the world, and are done where the turn ends, in the order of the messages that asked:**
- `watch(a, m)`: a may end in the same turn. A place is kept in the watcher's sends for the case that a ended before.
- A process's end tells who watched, after all it sent.
- What came from outside, and what was sent for later, is added after a turn, as now.
- `main`'s end: tied steps are done in order, so nothing is said after it. What others did in that turn nobody sees.

A new process's address is needed at once, so a processor has names of its own to give. No program can print or compare one.

**Tried by hand** (`turns.go same`): 400 random programs, of processes that send, begin others, watch, crash, end and print, and the server, the jobs and the chain of below, each with three shares of a turn (below) and on 1, 2, 3, 4, 8 and 16 processors; 1.6 million messages in a round of them. What each process was sent, in order, and what was printed, in order, was that of one queue in every one. *Planted*: what is sent put in the order of the processors, 1,554 differences in a smaller round; a watcher told at once of an end of the same turn, 1,116. *What failed first*: an end told by a step that had sent nothing was put last of the turn and not in its place; found by the first seeds. *Not had*: Go's race detector, which needs a C compiler that is not here.

**It has been done.** Reactors in Lingua Franca are actors made determinate by the same means, all that is ready at one level done at once and waited for before the next. Menard, Lohstroh, Lee and others (2023) measure them on the Savina suite at 20 threads 1.85 times faster than Akka and 1.42 times faster than CAF, neither determinate, and say that the levels lose some parallelism and suffice in most cases. Pregel's supersteps (2010) are turns, and there a vertex's messages come in no promised order: base(i) + k is what is added.

### A process's share of a turn

A pipeline breaks the plain turn. `examples/processes/primes.oro` sends all the numbers to the first stage in one step; the first stage takes them all in one turn, the second in the next. No two stages ever work at once.

**So a process takes at most m messages in a turn, and what is left goes to the front of the next.** It is a run of §4 still, keeps causes in order, since what is left was sent before what is sent now, and is the same on any number of processors if one keeps it too. Counted, not timed: a step 10 and the work it says 100 (a job of `jobs`: 100 to 1,600), the most that 2, 4, 8 and 16 processors may gain:

| | share | turns, any process anywhere | turns, a process on the processor of its number | no turns, first come first done |
|---|---|---|---|---|
| server, 100 sessions | all | 2.0 4.0 8.0 15.8 | 2.0 3.9 7.4 13.5 | 2.0 4.0 8.0 16.0 |
| 8 workers who ask for jobs | all | 2.0 3.7 **4.4** 4.4 | 1.3 2.2 3.2 3.7 | 2.0 4.0 **5.9** 5.9 |
| 64 workers | all | 2.0 3.7 6.9 11.9 | 1.4 2.5 4.2 6.3 | 2.0 4.0 8.0 16.0 |
| the primes' chain, to 10,000 | all | **1.0 1.0 1.0 1.0** | 1.0 1.0 1.0 1.0 | 2.0 4.0 8.0 16.0 |
| | 256 | 2.0 3.9 7.4 12.2 | 1.9 3.5 6.1 9.3 | |
| | 16 | 2.0 4.0 8.0 15.7 | 2.0 3.7 6.9 12.1 | |
| 64 workers | 16 | 2.0 4.0 4.9 4.9 | 1.4 2.3 3.3 4.0 | |

- **256 is near the best of each**: 16 starves the boss that many ask, and all starves the pipeline.
- **A process is done by whoever is free.** Bound to a processor by its number, a program of a few busy processes loses a third to a half. A shared counter from which each takes the next eight processes is enough: a turn is a flat bag, with no deques and no thief. It also suits a machine whose cores are not alike, as this one and every phone.
- **Waiting for the slowest is the price**: 4.4 of 5.9 with eight workers, 11.9 of 16 with 64. Within a turn, sharing greedily takes at most the turn's work over P plus its longest process (Graham 1966).

These are bounds with no cost of sharing in them.

### What a turn does badly

**A long step holds the turn**, so a second of arithmetic in one process keeps the others waiting. It is so on one thread today. First come first done would let them pass. The mend is the one [concurrency-research](concurrency-research.md) names M6: a step gives way at a loop's back edge after a *count*, no clock, so all processors cut it at one place, and its rest is a message to itself. A count costs nothing measured (conc-known). It is the pass of `ir/cut.go` with one more kind of entry, and is not built.

**A step that waits in a call of the host** would hold it too. Such a call is made beside the turns, by a goroutine or a thread, and its answer is a message from the outside ([ADR 0287](decisions/0287-the-outside-is-a-sender.md) built the door). So messages-research §6's third row is not *a goroutine a process*, it is *a goroutine a call that waits*. It asks that a declaration say of a call that it may wait, which is owed there.

## 4. When it pays

The figures are conc-known's: a question from one thread to another and back is 16,200 ns alone, 226 with 100 in flight, 13 with 10,000. They are nearly one number: **an exchange is about 20 µs, and is divided by what goes with it.**

So a turn of n messages of w ns, on P processors, is n·w/P + 20 µs, no less than its longest process. Against what was measured there, 1,000 sessions:

| work | on 1 | 2: said, measured | 4 | 8 | 16 |
|---|---|---|---|---|---|
| none | 12.5 | 26, 17 | 23, 17 | 22, 18 | 21, 39 |
| 4 KB | 134 | 87, 81 | 54, 45 | 37, 38 | 28, 47 |
| 64 KB | 2,003 | 1,022, 1,042 | 521, 526 | 270, 402 | 145, 259 |

The measured form is not of turns, so this is a guide. It is off by nearly half at 16 processors, where the cores are not alike, and by a third or so with no work.

**It pays when n·w is well over 20 µs.** The rule: share a turn where its messages times what a message has cost of late is over K exchanges, else do it where you are. What is lost is then at most 1/K of the work where the guess is right. **The rule may read a clock, since the answer does not depend on it**: that is what theorem 2 buys.

`total.oro`'s shape has 12 messages a turn and `primes.oro` to 300 has 39 (`turns.go width`). At the 6 to 10 ns of [processes](../gauntlet/results/processes-2026-12-24.md) these are turns of under half a microsecond, forty times too small. **Two that ask and answer are a turn of one message**, so conc-known's rule, *who waits for whom stays together*, needs no graph and no guess.

### What is known when

| | known | how |
|---|---|---|
| whether a kind of process is tied | compiling | its footprint. A program all of whose kinds are tied gets no second processor's code |
| that a process has one asker, or a stage one sender and a fixed rate | compiling, sometimes | then the two are one loop, and the message a variable (Lee and Messerschmitt 1987, schedules on one or several processors made before the run). It beats any thread for a cheap stage, and is a pass of its own |
| a step's cost | running | compiling can say only that a step has no loop |
| how many messages there are, who is busy | running | the turn's length; the shared counter |
| where a process lives | never | it lives nowhere: its row is taken by whoever does it this turn. So nothing migrates |

### What the others do

| | who runs what | order | from here |
|---|---|---|---|
| Kahn 1974 | any schedule | one answer, each list one reader and one writer | where it holds, no order of ours is needed. *From memory* |
| Blumofe and Leiserson 1999 | an idle processor steals; T₁/P + O(T∞) expected, S₁·P space | fork and join, no messages between | the bound for §2's tables in tables. Abstract and introduction read |
| Go's scheduler | a queue a processor, an idle thread steals; one more is woken only if none is searching | none said | what waking too readily costs: it names three designs it rejects. Read in `runtime/proc.go`, Go 1.27.5 |
| Tokio 2019 | the same: a fixed queue, half of it stolen, at most half the threads searching | | the account read |
| Erlang | queues balanced at intervals, and stealing beside it | kept from one sender; *no ordering guarantee* of two | its manual and its blog on many senders read |
| Pony | an actor in one queue, stolen whole; 256 bytes an actor | causal | the tutorial and Orca's paper read |

**All of them are first come first done**, and each pays for it at every message: a queue that any thread may touch. Tokio's hop on one thread is 30 times ours ([conc-tokio](../gauntlet/results/conc-tokio-2026-12-23.md)), and most of the difference is that. **Turns pay at a turn's ends alone; inside one nothing is atomic, and with one processor the code is today's**, plus the count of a share.

**First come first done is not refused for good.** Of a program with one answer every run gives it, so there the compiler may choose the faster. It asks for that proof first.

## 5. The memory

**What crosses is a value.** Within a turn a finished table is read by any number and written by none, so no processor waits for another. What is written is a row, by who does its process, and what a step makes.

**On a target with a collector nothing is owed** but one thing: rows may not move while others read them. Today's table that grows does (`append`). It needs pieces that stay, or new rows set aside until the turn's end.

**On windows**, three lives, and an owner for each:

| | lives | owner | given back |
|---|---|---|---|
| what a step makes and neither keeps nor sends | the step | the processor | at the step's end, all at once |
| what a process keeps, its buffers | the process | its row | at its death, a slot at a time |
| a table in a message, or kept from one | as long as a row or a message has it | the world, by a count | at the end of a turn |

- **The count needs no atomic operation.** In a turn each processor writes down what it added and took away; at the end these are summed, and + does not care for order. A table at 0 is freed. (Deutsch and Bobrow's deferred counts, 1976, from memory; Pony's collector is of this family, *with no atomic operations*, and needs causal order for it.) No cycle can be: a finished table holds only what was finished before it.
- **On one processor it is a plain count**, and it is what windows owes already: a table sent is never given back today. So it is built there first, for one thread, and is not thrown away.
- *An arena for each process*, Erlang's, was the other choice. Then a message is copied; Discord read a shared table in 0.3 µs and a copied one in 7 (messages-research §9).
- *One heap for all*: `HeapAlloc` on the process's heap is one lock. A heap a processor, whose blocks another's wait for the turn's end to go home.

**A death takes** its row, its buffers, one from the count of each table it held or was sent, and its waiting messages. It cannot take more, on any number of processors: the turn's end is where it is done.

**A share of memory** (messages-research §13) is counted at the turn's end too.

## 6. Each target

| | threads | how a turn begins and ends | what stands in the way |
|---|---|---|---|
| **Go** | our own scheduler on P goroutines. Not a goroutine a process: 76 ns against 12.5 where steps are small, 82 against 38 where they are of 4 KB on 8 | atomics, then a wait | nothing. A call that waits is a goroutine and the door |
| **windows** | `CreateThread`, P of them, once | an atomic number and `WaitOnAddress` (Windows 8 and later) | **two walls**: a function the host keeps has no representation, and a thread's first is one; Σ_LLVM has no atomic operation declared. `CreateThread`, `WaitOnAddress` and `GetQueuedCompletionStatus` are not declared |
| **the browser** | workers | see below | stays on one thread |
| **Android** | the JVM's threads; the interface's process is tied to its first thread | *from memory*: a `Phaser` or `LockSupport` | its first program |

**A completion port** is no scheduler here. It is the outside's door on windows: what waits is the system's, and one thread takes the answers in.

**The browser stays on one thread.** A worker shares no object with the page, texts among them. `SharedArrayBuffer` shares numbers, and is there only in a page whose server sends the two headers of cross-origin isolation (MDN); a program cannot send them. And the page's own thread may not wait: `Atomics.wait` throws there, so a turn could not be waited for, only heard of later. What is left is §2: a dear table of numbers, by workers given their part and answering a buffer that is *moved*. It waits for a page that is slow for want of it.

## 7. The order of building

By dependence. Each step has a program and what would end it.

| | step | its program | what would end it |
|---|---|---|---|
| 1 | **The law of causes**, if it is agreed (§10), in processes.md, ir/world.go and the tests; the book's `rally` mended | `told`, `left`, `primes` | |
| 2 | **`oro run` in another order**, a seed, on one thread. M5 of concurrency-research. *Built ([orders](../gauntlet/results/orders-2026-12-26.md)): `oro run -order=SEED`, and `-orders=N` that says when two answers were met; `oro check` runs nothing, so it is not the one that says it* | the four of §1 | nothing: it is wanted with one processor |
| 3 | **windows gives back a table sent**, by the plain count | a server that sends tables for an hour | the count seen in a message's time |
| 4 | **A dear table on several**, Go | a picture computed whole and then written, against goroutines by hand | slower than the plain loop, for any size, by more than the noise; under 3 times faster on 4 like cores |
| 5 | **Turns shared out**, Go, with the share | a service whose every request is worth 100 µs: files read, checked, compressed; against `net/http` with a lock by hand | one thread more than 5% slower for the share; under 2.5 times faster on 4 where §4 says it pays |
| 6 | **A call that waits, beside the turns**; its word in the declarations | the same service, reading files | goroutines a process no slower |
| 7 | **A step that gives way by a count** | the service, one request a second long | the cut making loops slower |
| 8 | **windows**, 4 and 5 | the same two | the two walls of §6, hamza's first |

*Not next*: the browser's workers; first come first done; the fusion of a pipeline, which is worth its own note; processes on two machines.

## 8. What is owed a quiet machine

`experiments/concurrency/turns/all.sh`, two passes, each case its own process:
1. a turn's exchange, asleep and awake: the 20 µs of §4 was measured of another form;
2. the server, jobs and chain on 1 to 16 processors, a step's work of four sizes, bound to a number or not;
3. **what the count of a share costs one thread**: the one cost that a program that never uses a second processor would pay;
4. a table of 10³ to 10⁶ places, begun on one and shared after one waking or four;
5. beside them conc-known's three forms in the same window.

And, with no harness: memory, windows, code size of the second form of the scheduler.

## 9. The case against

**One thread is right for good** in each of these:
- *A page, and a program of windows and buttons.* Their objects have one thread, a message is a press, and a turn is a few of them. What is dear in one is a table.
- *A program that waits*: for the disk, for the network, for a person. It wants many calls under way (§7's step 6) and one thread of steps.
- *A server on Go*: `http.HandleFunc` runs requests on every processor already, a `var` lent to its handler behind a lock ([ADR 0267](decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md)), 24 ns a question of 4 KB where ours on 8 processors was 38. Processes on several threads win there only where a step waits for another.
- *Anything whose turns are under 20 µs*: all six of `examples/processes`.
- *Any program that may be started twice*, each on its half of the work. The machine then does it, and a crash takes half.

**So the honest state is that no program we have would be faster.** What argues for doing the design now is that three things decided on one thread would be hard to take back later: the order that programs may rest on (§1), rows that move, and who gives back a table. Steps 1 to 3 settle these and need no thread. **Step 4 waits for a program with a dear table, and step 5 for one whose requests are dear**, and if a year brings neither, one thread was the answer.

**What would show §3 wrong**: a program whose turns wait for one slow process in most of them, which first come first done would not; a share whose count is seen on one thread; an exchange that cannot be brought under 20 µs, with programs whose turns are of 50.

## 10. For hamza

*The book session's review (B67, 2026-12-25): **yes to both** of the first two, step 2 of §7 before any processor, and four things to add.* (a) A worker that reads a file is tied, and nothing says so: `oro check -v` is to say *worker is tied: io.read_file, line 12*. (b) A program whose calls to the host may be made by several at once has no longer one processor's run, so the page has to say which
a program is. (c) The sixth law's text says that a death is a send, and that a message for later and one from outside are not under it. (d) A host's `pure` was written by people thinking of one thread: the declarations are read again for *on any thread* before §2 is built.

**1. Does the language promise that what was sent because of a message arrives after it?** *Yes (hamza, 2026-12-25; [ADR 0293](decisions/0293-a-message-does-not-overtake-what-caused-it.md)).*

```oro
send(out, 'prime(p))              // to main
next = start(sieve(out))          // and next, told a number later, sends main its own prime
```

`main` may be told of 3 before 2 as the meaning stands, and never has been. *Recommended: yes*, as the sixth of processes.md §4's laws. It holds on every target today, turns keep it at no cost, and `primes`, `room` and the book's `keep` are then right as they are written, with one answer. What it costs: a later lowering that gathers messages by processor is not allowed; and across two machines it would have to be paid for, which 0270 left out.

**2. On several processors, one processor's run, or any run of the meaning?** *One processor's, first; both timed on a real server before that is settled for good (hamza, 2026-12-26; [ADR 0301](decisions/0301-several-processors-give-one-processors-run.md)).*

`rally` prints "ada has won" or does not. *Recommended: one processor's*, by turns. A program does the same thing each time and on each machine, a failure can be run again, and the check compares outputs as it does. What it costs: waiting for the slowest of a turn, 4.4 of a possible 5.9 with eight uneven workers. The *promise* stays the set of runs: a program that needs the order is told by step 2, and is not told that it may rely on it.

**3. Who may take the other processors?** *As recommended (the same).*

```oro
export fn main() { … }                             // a program
export fn thumbnail(p ∈ Array(0..255)) (…) { … }    // called by a Go server, once a request, on 16 goroutines
```

*Recommended*: a program, all the machine has, less where who runs it says so; an exported function that a host calls, one, unless who builds it asks. The host has shared its processors out already, and sixteen requests that each take sixteen are slower than sixteen that take one.

## References

Read for this, in the parts named: Blumofe and Leiserson, *Scheduling multithreaded computations by work stealing* (1999), abstract and introduction; Acar, Charguéraud, Guatto, Rainey and Sieczkowski, *Heartbeat scheduling* (2018), its bounds and its choice of N; Blelloch, Fineman, Gibbons and Shun, *Internally deterministic parallel algorithms can be fast* (2012), definitions and theorem 1; Menard, Lohstroh, Bateni and others, *High-performance deterministic concurrency using Lingua Franca* (2023), scheduler and results;
Clebsch, Franco, Drossopoulou and others, *Orca* (2017), on causality and counts; Lee and Messerschmitt, *Static scheduling of synchronous data flow programs* (1987), abstract; the [Pony tutorial](https://www.ponylang.io/learn/tutorial/types/actors/) on actors; Tokio's [scheduler](https://tokio.rs/blog/2019-10-scheduler); Erlang's [many senders](https://www.erlang.org/blog/parallel-signal-sending-optimization/) and [process management](https://www.erlang.org/doc/apps/erts/processmanagementoptimizations); the comment at the head of Go's `runtime/proc.go`; MDN on `SharedArrayBuffer` and `Atomics.wait`; Microsoft's page of `WaitOnAddress`.

At second hand: Malewicz and others, *Pregel* (2010), its messages' order, from texts that quote it; Graham's bound (1966), as Blumofe and Leiserson state it. From memory: Bernstein (1966), Deutsch and Bobrow (1976), Kahn (1974), Lamport (1978), Mazurkiewicz (1977).

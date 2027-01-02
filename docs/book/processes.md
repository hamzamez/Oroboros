# 57. Processes

Every program so far did one thing at a time. A server does not: a thousand people ask it
something in the same second, one of them asks for a page that breaks the code that reads it,
and the other nine hundred and ninety-nine should never know. A chat room has forty people
typing. A program that sums a thousand files would like eight helpers, and would like the sum
to be right when one of the helpers dies half way.

So the question of this chapter is: **how does a program do many things at once, and stay a
program you can reason about?**

The answer is four sentences.

> **A process is a function running on its own, with its own state, which nothing else can
> read or write.**
>
> **Processes talk by messages.** `send` never waits; `receive` takes the first message that
> one of its patterns matches. What a process takes is a set, written in its header.
>
> **A process that fails dies alone.** Whoever asked to `watch` it is told, by a message like
> any other, and decides what to do.
>
> **Nothing in the program says how it is run**: no thread, no lock, no queue size. The same
> source runs on Go, in the browser and on Windows.

**What runs it today.** A program cannot ask for a thread, a lock or shared memory, and how
processes are run is the target's business. Today every target runs a program of processes as one
loop that hands each message to the process it is for. Processes take turns, and no two run at
the same instant: this is many things at once without two things at the same time. A step that
takes long holds everyone else up meanwhile. Nothing in these chapters depends on it. What a
program of processes means is the same on the day they run on several threads.

Along the way: the afternoon in 2003 when fifty million people lost their electricity because
two parts of one program wrote the same data, a telephone company's laboratory in Stockholm, a
talk given in Cambridge in 1968 whose example every language with processes has shown since,
and a chat room in sixty lines.

This chapter uses variants and patterns ([chapter 11](data.md)), `loop`
([chapter 9](loop.md)), maps ([chapter 21](maps.md)), failures
([chapter 23](failures.md)) and one invariant ([chapter 44](claims.md)). The examples are
in [code/processes/](code/processes/). `go run docs/book/check.go docs/book/processes.md`
re-runs every block.


## 57.1 Two who write one number

On the afternoon of 14 August 2003 a power line in Ohio sagged into a tree and went out of
service. That happens, and a control room is there to see it and move the load elsewhere. The
control room saw nothing. Its alarm program had stopped an hour earlier and gave no sign that it
had: the screens simply showed no new alarms. More lines failed, nobody acted, and by evening
about fifty million people in the United States and Canada had no electricity.

It took weeks of testing to find why the alarms had stopped. Two parts of the alarm program
could, very rarely, write the same piece of data at the same moment. Each was correct alone.
Together, once in millions of hours of running, they left the data in a state neither would
have written, and the program went round a loop it had no way out of. The name for this is a **race**: the
answer depends on who gets there first, and nobody decided who should.

The usual repair is a lock: before writing, take the lock; after, give it back. It works when
every writer remembers, on every path, in the right order, for ever. This language takes the
other road, and it starts with a refusal. Here are two helpers given one buffer to count in:

<!-- file docs/book/code/processes/no-shared.oro -->
```oro
use io

fn work(b ∈ Array(Int) inout) () { b[0] := b[0] + 1 }

export fn main() () {
    var b := array { 0, 0 }
    ignore(start(work(b)))
    ignore(start(work(b)))
    io.print_int(b[0])
}
```

<!-- gen go docs/book/code/processes/no-shared.oro -->
```
oro: docs/book/code/processes/no-shared.oro: main, line 8: `start(work(…))`: work's parameter b is a place of the program that starts it, and a process has nothing of another's but what every process may hold at once: numbers, texts, finished tables and addresses (ADR 0267, 0270)
```

`start` begins a process (the next section says how). What it may be given is what cannot
change: a number, a text, a table that is finished, an address. A `var` is a place that
changes, and a place belongs to one process. **There is no way to write the race of 2003 in
this language**, because the sentence "two processes write the same data" has no spelling.

Then how do two helpers count together? One process owns the count, and the others ask it.

## 57.2 A process and its messages

A process takes messages, so the first thing it says is which. Without that, the compiler
refuses a `receive`:

<!-- file docs/book/code/processes/no-receive.oro -->
```oro
use io

fn wait() (Int) { receive { n -> n } }

export fn main() () { io.print_int(wait()) }
```

<!-- gen go docs/book/code/processes/no-receive.oro -->
```
oro: docs/book/code/processes/no-receive.oro: wait, line 3: `receive` in a function whose header does not say what its process takes: write it after the result, `fn wait(…) () receive M` (ADR 0272)
```

Here is the counter, said properly. Its messages are a set, as all data is
([chapter 11](data.md)): *add this much*, or *tell me the count*.

<!-- file docs/book/code/processes/count.oro -->
```oro
use io

set ToCount = 'add(0..100) ∪ 'ask(Address(Int))

fn count() () receive ToCount {
    loop n = 0 {
        receive {
            'add(k)    -> again((n + k) % 1000)
            'ask(from) -> { send(from, n); again(n) }
        }
    }
}

export fn main() () receive Int {
    c = start(count())
    send(c, 'add(3))
    send(c, 'add(4))
    send(c, 'ask(self))
    receive { n -> io.print_int(n) }
}
```

<!-- run go docs/book/code/processes/count.oro -->
```
7
```

There are five new words, and this program has four of them.

| | what it is | what it means |
|---|---|---|
| `receive ToCount` | a clause of the header, after the result | this function's process takes messages of the set `ToCount` |
| `receive { p -> e; … }` | an expression | wait for a message, and go on with the arm whose pattern matches it |
| `start(count())` | a function | a new process that does `count()`; the answer is its **address** |
| `send(c, m)` | a function, answers `()` | the message `m` goes to the process at `c` |
| `self` | a name, inside a function with a clause | this process's own address |

Read `count` as an ordinary loop. Its state is `n`, a loop variable. Each time round it waits
for one message. `'add(k)` goes round again with a larger `n`. `'ask(from)` sends `n` to
whoever asked, and goes round again unchanged. **The count is not a `var` anybody shares. It is
a loop variable of one function**, and the only way to it is a message.

`main` is a process too, the first one. Its header says `receive Int`, because the counter's
answer is an integer sent to it. It starts the counter, sends three messages, and waits for
the answer. The messages from one process to another **arrive in the order they were sent**,
so the counter sees `'add(3)`, `'add(4)` and then the question, and answers 7.

The same file runs unchanged in the browser and on Windows:

<!-- run browser docs/book/code/processes/count.oro -->
```
7
```

<!-- run windows docs/book/code/processes/count.oro -->
```
7
```

### What `start` is given

`start(count())` looks like a call of `count` whose result is passed to `start`. It is not:
`count()` is not called there. It is the call the *new process* will make. So `start` wants a
call, and the bare name is refused:

<!-- file docs/book/code/processes/no-start.oro -->
```oro
set ToCount = 'add(0..100) ∪ 'stop

fn count() () receive ToCount { receive { 'add(_) -> (); 'stop -> () } }

export fn main() () { ignore(start(count)) }
```

<!-- gen go docs/book/code/processes/no-start.oro -->
```
oro: docs/book/code/processes/no-start.oro: main, line 5: `start` is given a call of a definition or of a function, which the new process makes, `start(f(x))`, and count is none (spec/processes.md §3)
```

And a process's function answers `()`. There is nobody to give a result to: the process that
started it has gone on with its own work.

<!-- file docs/book/code/processes/no-answer.oro -->
```oro
fn double(n ∈ 0..10) (Int) { n * 2 }

export fn main() () { ignore(start(double(3))) }
```

<!-- gen go docs/book/code/processes/no-answer.oro -->
```
oro: docs/book/code/processes/no-answer.oro: main, line 3: `start(double(…))`: a process answers nobody, so what it does is a definition whose result is `()`; what it finds it sends (spec/processes.md §8)
```

*What it finds it sends.* That is why `'ask` carries an address: an answer is a message, and a
message needs somewhere to go.

## 57.3 What may be sent

An address knows which messages its process takes. `c` above is in the set
`Address(ToCount)`, and `send(c, m)` asks that `m` is in `ToCount`. A message for a lamp is
not a message for a counter:

<!-- file docs/book/code/processes/no-light.oro -->
```oro
set ToCount = 'add(0..100) ∪ 'stop
set ToLight = 'on ∪ 'off

fn count() () receive ToCount { receive { 'add(_) -> (); 'stop -> () } }

export fn main() () {
    c = start(count())
    send(c, 'on)
}
```

<!-- gen go docs/book/code/processes/no-light.oro -->
```
oro: main, line 8: in argument 2 of send is a value of ToLight, but ToCount is required here
```

The set goes all the way down. `'add` carries a number in `0..100`, and that is a claim like
any parameter's ([chapter 5](integers.md)): whoever sends owes it.

<!-- file docs/book/code/processes/no-big-add.oro -->
```oro
set ToCount = 'add(0..100) ∪ 'stop

fn count() () receive ToCount { receive { 'add(_) -> (); 'stop -> () } }

fn feed(c ∈ Address(ToCount), k ∈ 0..200) () { send(c, 'add(k)) }

export fn main() () {
    c = start(count())
    feed(c, 150)
}
```

<!-- gen go docs/book/code/processes/no-big-add.oro -->
```
oro: feed, line 5: what `'add` carries in the message sent is declared in 0..100, and a call passes 150
```

This is worth a moment. In most languages with messages, a message is checked when it
arrives, if at all, and a wrong one is a failure at run time in a process far from the
mistake. Here **the sender is refused, while compiling, at the line that sends**. The receiver
never sees a message outside its set, so an arm for `'add(k)` knows `0 <= k <= 100` and never
checks it.

The receiver has duties too. The counter of [§57.2](#a-process-and-its-messages) wrote `(n + k) % 1000`. Without the `%`:

<!-- file docs/book/code/processes/no-grow.oro -->
```oro
use io

set ToCount = 'add(0..100) ∪ 'ask(Address(Int))

fn count() () receive ToCount {
    loop n = 0 {
        receive {
            'add(k)    -> again(n + k)
            'ask(from) -> { send(from, n); again(n) }
        }
    }
}

export fn main() () receive Int {
    c = start(count())
    send(c, 'add(3))
    send(c, 'ask(self))
    receive { n -> io.print_int(n) }
}
```

<!-- gen go docs/book/code/processes/no-grow.oro -->
```
oro: count: 1 of 1 integer operation(s) cannot be proven to stay inside the word of target go, [-9223372036854775808, 9223372036854775807] and [0, 18446744073709551615]
  + [0, +inf] in n + `…`, line 8
```

A process may run for years, and a count that only grows has no bound. The rule of
[chapter 5](integers.md) holds inside a process as everywhere: an operation is proven
inside the word or the program is refused. The counter keeps its count below 1000; another
would stop counting at a limit, as `mean` does in [§59.1](process-proofs.md#what-is-proven).

The word is the bound of an *operation*, and not of a message. A set past the word is a set
([chapter 38](bits.md)), and a number in it may be sent:

<!-- file docs/book/code/processes/large.oro -->
```oro
use int
use io

set Ask = 'double(0..2^200) ∪ 'stop

fn doubler(to ∈ Address(0..2^201)) () receive Ask {
    loop n = 0 {
        receive {
            'double(x) -> { send(to, 2 * x); again(0) }
            'stop -> ()
        }
    }
}

export fn main() () receive 0..2^201 {
    d = start(doubler(self))
    send(d, 'double(2^199 + 1))
    receive { x -> io.print_line(int.decimal(x)) }
    send(d, 'stop)
}
```

<!-- run go docs/book/code/processes/large.oro -->
```
1606938044258990275541962092341162602522202993782792835301378
```

<!-- run browser docs/book/code/processes/large.oro -->
```
1606938044258990275541962092341162602522202993782792835301378
```

That is 2²⁰⁰ + 2, sixty-one digits, doubled in one process and printed in another. Inside a
function the compiler holds a number as narrowly as its proven range allows. Between two
processes it cannot, since each is compiled by itself and they would choose differently. So
**the set written in the message chooses**, as the header of an exported function does: `0..2^200`
travels as an integer of any size on every target, whatever each side does with it afterwards.

## 57.4 The first that matches

A process's messages wait in the order they came. `receive` does not take the oldest. It takes
**the oldest that one of its patterns matches**, and leaves the others where they were. So a
process chooses what to hear next.

<!-- file docs/book/code/processes/urgent.oro -->
```oro
use io
use int

set Mail = 'letter(0..99) ∪ 'urgent(0..99) ∪ 'go

fn say(what ∈ String, n ∈ 0..99) () { io.print_line(what ++ " " ++ int.decimal(n)) }

export fn main() () receive Mail {
    send(self, 'letter(1))
    send(self, 'letter(2))
    send(self, 'urgent(3))
    send(self, 'go)
    receive { 'go -> () }
    receive { 'urgent(n) -> say("urgent", n) }
    loop left = 2 {
        left == 0 -> ()
        else -> { receive { 'letter(n) -> say("letter", n); 'urgent(n) -> say("urgent", n) }; again(left - 1) }
    }
}
```

<!-- run go docs/book/code/processes/urgent.oro -->
```
urgent 3
letter 1
letter 2
```

`main` sends itself four messages (a process may write to `self`). The first `receive` has one
arm, `'go`, so the three before it stay. The second wants `'urgent` only and takes the third
message, passing over two letters. The loop then takes whatever is left, oldest first.

A `receive` need not have an arm for every message of the set, as a `case` must
([chapter 11](data.md)). A `case` looks at one value that is there; a `receive` looks at a
queue and may wait. A message that no `receive` of the process ever takes simply stays.

### A helper that waits for you

`receive` may stand in a helper, and the helper's header says what it takes, as a process's does.
It is the same process that waits: a helper has no mailbox of its own, so what it takes must be what its
caller takes. Written over a set, like the functions of [chapter 15](table-work.md), one helper serves every
process:

<!-- file docs/book/code/processes/newest.oro -->
```oro
use io

fn newest(M, first ∈ M, n ∈ 1..100) (M) receive M {
    loop i = 0, x = first {
        i >= n -> x
        else -> receive { m -> again(i + 1, m) }
    }
}

fn count(to ∈ Address(Int)) () {
    send(to, 1)
    send(to, 2)
    send(to, 3)
}

export fn main() () receive Int {
    ignore(start(count(self)))
    io.print_int(newest(Int, 0, 3))
}
```

<!-- run go docs/book/code/processes/newest.oro -->
```
3
```

Ask it for messages that `main` does not take, and the call is refused:

<!-- file docs/book/code/processes/no-newest.oro -->
```oro
use io

fn newest(M, first ∈ M, n ∈ 1..100) (M) receive M {
    loop i = 0, x = first {
        i >= n -> x
        else -> receive { m -> again(i + 1, m) }
    }
}

export fn main() () receive Int {
    io.print_line(newest(String, "", 3))
}
```

<!-- gen go docs/book/code/processes/no-newest.oro -->
```
oro: docs/book/code/processes/no-newest.oro: main, line 11: newest is given String, whose messages it takes, and is called in main, which takes Int (ADR 0272)
```

## 57.5 An answer needs an address

Two processes can talk both ways when each has the other's address. An address is a value, so
it travels in a message, and a set of messages may mention addresses of *its own* kind:

<!-- file docs/book/code/processes/rally.oro -->
```oro
use io
use int

set Ball = 'hit(0..9, Address(Ball)) ∪ 'won

fn player(name ∈ String) () receive Ball {
    loop {
        receive {
            'hit(left, from) ->
                if left == 0 { io.print_line(name ++ " misses"); send(from, 'won) }
                else {
                    io.print_line(name ++ " hits, " ++ int.decimal(left) ++ " to go")
                    send(from, 'hit(left - 1, self))
                    again()
                }
            'won -> io.print_line(name ++ " has won")
        }
    }
}

export fn main() () receive Ball {
    ada = start(player("ada"))
    bob = start(player("bob"))
    watch(ada, 'won)
    send(ada, 'hit(3, bob))
    receive { 'won -> (); 'hit(_, _) -> () }
}
```

<!-- run go docs/book/code/processes/rally.oro -->
```
ada hits, 3 to go
bob hits, 2 to go
ada hits, 1 to go
bob misses
ada has won
```

`set Ball = 'hit(0..9, Address(Ball)) ∪ 'won` names itself. [Chapter 11](data.md) refused
that, and still does where a value would have to contain a value of its own set:

<!-- file docs/book/code/processes/no-tree.oro -->
```oro
set Tree = 'node(Tree, Tree) ∪ 'leaf

export fn main() () { () }
```

<!-- gen go docs/book/code/processes/no-tree.oro -->
```
oro: docs/book/code/processes/no-tree.oro: line 1: set Tree mentions Tree itself, so the set contains itself. That is a recursive type, which is refused; recursive data is a flat table plus indices (type-algebra.md §3.1)
```

A tree inside a tree inside a tree has no end. An address is different: it is a *name* for a
process, as a street address is not the house. A ball that carries the address of someone who
takes balls contains no ball. So **a set may name itself through `Address`, and in no other
way.**

Two more things are in that program. `watch(ada, 'won)` asks that `main` be sent `'won` when
`ada` ends; [§57.6](#a-death-touches-no-one-else) is about it. And notice how the program stops: `ada` and `bob` each end
when their function does, and **when `main` ends, the program ends**, whoever else is still
running. A program that must wait for something waits for it in `main`, with a `receive`. That
is why `main` watches `ada` and not `bob`: she is the last to speak, and a `main` that left when
`bob` did might leave before she had said that she won.

## 57.6 A death touches no one else

Carl Hewitt, Peter Bishop and Richard Steiger proposed in 1973 that everything in a computation
be an *actor*, a thing that does nothing but receive messages and send them. The idea that
made it an engineering method came later, from a telephone company. In 1986 Joe Armstrong,
Robert Virding and Mike Williams, at Ericsson's Computer Science Laboratory in Stockholm, were
looking for a way to program telephone exchanges, machines that are expected not to stop for
years and whose software is too large to be free of mistakes. Their language, Erlang, first
written in Prolog, made processes so cheap that each telephone call had its own. And it made a
rule that sounds reckless: **a process that finds something wrong should not try to repair
itself. It should die**, and something else should start a fresh one. Ericsson's AXD301
switch, announced in 1998, held over a million lines of Erlang written that way.

The rule works because of what a process cannot do. It shares no data, so it cannot leave
anything half written. Here a worker divides, and one of its jobs is impossible:

<!-- file docs/book/code/processes/crash.oro -->
```oro
use io

set Job = 'divide(0..100) ∪ 'stop

fn worker(to ∈ Address(Int)) () receive Job {
    loop {
        receive {
            'divide(d) -> {
                if d == 0 { abandon("nothing is divided by zero") } else { () }
                send(to, 100 / d)
                again()
            }
            'stop -> ()
        }
    }
}

export fn main() () receive Int {
    w = start(worker(self))
    send(w, 'divide(4))
    receive { n -> io.print_int(n) }
    send(w, 'divide(0))
    send(w, 'divide(5))
    io.print_line("main goes on")
}
```

<!-- run go docs/book/code/processes/crash.oro -->
```
25
main goes on
```

`abandon("why")` is [chapter 23](failures.md)'s: stop here, this cannot go on. In a
program of one process that ends the program. **In a process that is not `main`, it ends that
process, and no other.** `main` goes on and prints its line. The message `'divide(5)`, sent to
a worker that no longer exists, is dropped: `send` never waits and never fails.

(One line there is easy to pass over. `100 / d` needs `d` not to be zero, and nothing says so
but the line before it: after `if d == 0 { abandon(…) } else { () }` the compiler knows
`d != 0` for the rest of the block, since the other way never gets there.)

That program has a fault of its own: nobody knows the worker died. `watch` is how one process
learns of another's end.

<!-- file docs/book/code/processes/watch.oro -->
```oro
use io

set Job    = 'divide(0..100) ∪ 'stop
set ToMain = 'is(0..100) ∪ 'ended(Ending)

fn worker(to ∈ Address(ToMain)) () receive Job {
    loop {
        receive {
            'divide(d) -> {
                if d == 0 { abandon("nothing is divided by zero") } else { () }
                send(to, 'is(100 / d))
                again()
            }
            'stop -> ()
        }
    }
}

fn report(w ∈ Address(Job)) () receive ToMain {
    watch(w, 'ended)
    loop {
        receive {
            'is(n)            -> { io.print_int(n); again() }
            'ended('crashed)  -> io.print_line("the worker crashed")
            'ended('finished) -> io.print_line("the worker finished")
        }
    }
}

export fn main() () receive ToMain {
    w = start(worker(self))
    send(w, 'divide(4))
    send(w, 'divide(0))
    send(w, 'divide(5))
    report(w)
    v = start(worker(self))
    send(v, 'divide(10))
    send(v, 'stop)
    report(v)
}
```

<!-- run go docs/book/code/processes/watch.oro -->
```
25
the worker crashed
10
the worker finished
```

- **`watch(w, 'ended)`** says: when the process at `w` ends, send *me* a message. The message is
  `'ended('crashed)` or `'ended('finished)`: `Ending` is the language's set of those two, and
  `'ended` is a constructor of the watcher's own set that carries one. Where the message
  carries nothing, as `'won` in [§57.5](#an-answer-needs-an-address), it is sent as it is.
- **The news comes after everything the dead process sent.** The worker answered 25 and then
  died, and `main` hears them in that order, always. The second worker answers 10, is told to
  stop, and its end is a `'finished`.
- **Watching a process that has already ended tells you at once.** So there is no moment at
  which a death can be missed, however late the `watch` is said.
- `report` is called twice by `main`. A function with a clause may be called by one with the
  same clause; it then takes its caller's messages.

A death is a message. Nothing interrupts the watcher: it reads the news when it next does a
`receive` with an arm for it, in a state it chose.

### When everyone waits

One failure belongs to the whole program. If every process is waiting for a message and none
is on its way, nothing can ever happen again:

<!-- file docs/book/code/processes/stuck.oro -->
```oro
use io

set Ping = 'ping ∪ 'pong

fn quiet() () receive Ping { receive { 'ping -> (); 'pong -> () } }

export fn main() () receive Int {
    ignore(start(quiet()))
    receive { n -> io.print_int(n) }
}
```

<!-- run windows docs/book/code/processes/stuck.oro -->
```
nothing can happen: every process waits for a message, and none is on its way
```

The program ends with a failure that says so. Most systems hang there silently.

## 57.7 Begin it again

"Something else should start a fresh one." That something is a process whose only work is that
another works. Erlang calls it a *supervisor*, and here it is a function of the library,
`supervise.keep(most, child)`: it starts `child`, watches it, and starts it again when it
crashes, `most` times at the most.

<!-- file docs/book/code/processes/keep.oro -->
```oro
use io
use int
use supervise

set ToJobs   = 'next(Address(ToWorker)) ∪ 'close
set ToWorker = 'job(0..99) ∪ 'no_more
set ToScreen = 'did(0..99) ∪ 'begun ∪ 'all

// hands out the jobs 0 to 4, each once
fn jobs() () receive ToJobs {
    loop n = 0 {
        receive {
            'next(w) -> if n < 5 { send(w, 'job(n)); again(n + 1) } else { send(w, 'no_more); again(n) }
            'close   -> ()
        }
    }
}

fn worker(from ∈ Address(ToJobs), screen ∈ Address(ToScreen)) () receive ToWorker {
    send(screen, 'begun)
    loop {
        send(from, 'next(self))
        receive {
            'job(n) -> {
                if n == 2 { abandon("job 2 cannot be read") } else { () }
                send(screen, 'did(n))
                again()
            }
            'no_more -> send(screen, 'all)
        }
    }
}

export fn main() () receive ToScreen {
    j = start(jobs())
    ignore(start(supervise.keep(3, fn() { worker(j, self) })))
    loop {
        receive {
            'begun  -> { io.print_line("a worker begins"); again() }
            'did(n) -> { io.print_line("job " ++ int.decimal(n) ++ " is done"); again() }
            'all    -> io.print_line("no job is left")
        }
    }
}
```

<!-- run go docs/book/code/processes/keep.oro -->
```
a worker begins
job 0 is done
job 1 is done
a worker begins
job 3 is done
job 4 is done
no job is left
```

Three processes. `jobs` hands out five jobs, one to each `'next`. A `worker` asks for a job,
does it, asks again. Job 2 kills whoever takes it. And `supervise.keep(3, fn() { worker(j,
self) })` is the third: it is given *a function that does the work*, calls it in a new
process, and calls it again when that one dies.

Read the output with that in mind. The first worker does jobs 0 and 1 and dies on 2. The
second worker **begins from nothing**: it does not know there was a first, it has a new
address, and what the first one held is gone. It asks for a job and is given 3, because the
count of jobs is not the worker's. It is the `jobs` process's, which never crashed. **Job 2 is
lost**, with the worker that held it, and that is the honest outcome: the job is what killed
it.

This is the design rule of every program in this style. **State that must survive lives in a
process that does little and so does not crash; work that may fail is done by a process that
holds nothing worth keeping.**

`keep` is ordinary code of this chapter, twelve lines of `start`, `watch`, `receive` and a
count. When the child has crashed more than `most` times, `keep` crashes itself, and whoever
watches *it* decides. So a failure climbs, one level at a time, until some level can deal with
it or `main` ends.

Inside `fn() { worker(j, self) }` the word `self` is still `main`'s address: a function's
`self` is that of the process that *wrote* it, whoever runs it. And a function given to
`start` may hold what a message may hold. `j` and `self` are addresses, so this one may.

## What to remember

- A process is a function with `receive M` in its header. `start(f(x))` begins one and answers
  its address, in `Address(M)`.
- `send(a, m)` never waits and never fails. `m` must be in the set of `a`, ranges included, and
  the sender is refused while compiling where it is not.
- `receive { p -> e; … }` takes the oldest waiting message that a pattern matches. The others
  stay.
- `self` is the process's own address. An answer is a message, so a question carries an
  address.
- A set may name itself through `Address`, and in no other way.
- What crosses between processes cannot change: numbers, texts, finished tables, addresses. A
  `var` never crosses.
- `abandon` in a process ends that process alone. `watch(a, m)` has the watcher told, after
  everything the dead one sent, at once if it is already dead. `Ending` is `'finished ∪
  'crashed`.
- When `main` ends, the program ends. When every process waits and nothing is on its way, the
  program ends with a failure that says so.
- `supervise.keep(most, child)` begins a crashed child again, from nothing. Keep what must
  survive in a process that does little.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#processes).

Next: [chapter 58](time.md), Time.

# 26. Processes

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

Along the way: the afternoon in 2003 when fifty million people lost their electricity because
two parts of one program wrote the same data, a telephone company's laboratory in Stockholm, a
talk given in Cambridge in 1968 whose example every language with processes has shown since,
and a chat room in sixty lines.

This chapter uses variants and patterns ([chapter 11](11-data.md)), `loop`
([chapter 13](13-loop.md)), maps ([chapter 16](16-maps.md)), failures
([chapter 17](17-failures.md)) and one invariant ([chapter 18](18-claims.md)). The examples are
in [code/processes/](code/processes/). `go run docs/book/check.go docs/book/26-processes.md`
re-runs every block. Checked 2026-12-24.

---

## 26.1 Two who write one number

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
    ignore(io.print_int(b[0]))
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

## 26.2 A process and its messages

A process takes messages, so the first thing it says is which. Without that, the compiler
refuses a `receive`:

<!-- file docs/book/code/processes/no-receive.oro -->
```oro
use io

fn wait() (Int) { receive { n -> n } }

export fn main() () { ignore(io.print_int(wait())) }
```

<!-- gen go docs/book/code/processes/no-receive.oro -->
```
oro: docs/book/code/processes/no-receive.oro: wait, line 3: `receive` in a function whose header does not say what its process takes: write it after the result, `fn wait(…) () receive M` (ADR 0272)
```

Here is the counter, said properly. Its messages are a set, as all data is
([chapter 11](11-data.md)): *add this much*, or *tell me the count*.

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
    receive { n -> ignore(io.print_int(n)) }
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

## 26.3 What may be sent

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
any parameter's ([chapter 7](07-integers.md)): whoever sends owes it.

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

The receiver has duties too. The counter of §26.2 wrote `(n + k) % 1000`. Without the `%`:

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
    receive { n -> ignore(io.print_int(n)) }
}
```

<!-- gen go docs/book/code/processes/no-grow.oro -->
```
oro: count: 1 of 1 integer operation(s) cannot be proven to stay inside the word of target go, [-9223372036854775808, 9223372036854775807] and [0, 18446744073709551615]
  + [0, +inf] in n + `…`, line 8
```

A process may run for years, and a count that only grows has no bound. The rule of
[chapter 7](07-integers.md) holds inside a process as everywhere: an operation is proven
inside the word or the program is refused. The counter keeps its count below 1000; another
would stop counting at a limit, as `mean` does in §26.9.

The word is the bound of an *operation*, and not of a message. A set past the word is a set
([chapter 8](08-bits.md)), and a number in it may be sent:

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
    receive { x -> ignore(io.print_line(int.decimal(x))) }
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

## 26.4 The first that matches

A process's messages wait in the order they came. `receive` does not take the oldest. It takes
**the oldest that one of its patterns matches**, and leaves the others where they were. So a
process chooses what to hear next.

<!-- file docs/book/code/processes/urgent.oro -->
```oro
use io
use int

set Mail = 'letter(0..99) ∪ 'urgent(0..99) ∪ 'go

fn say(what ∈ String, n ∈ 0..99) () { ignore(io.print_line(what ++ " " ++ int.decimal(n))) }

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
([chapter 11](11-data.md)). A `case` looks at one value that is there; a `receive` looks at a
queue and may wait. A message that no `receive` of the process ever takes simply stays.

## 26.5 An answer needs an address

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
                if left == 0 { ignore(io.print_line(name ++ " misses")); send(from, 'won) }
                else {
                    ignore(io.print_line(name ++ " hits, " ++ int.decimal(left) ++ " to go"))
                    send(from, 'hit(left - 1, self))
                    again()
                }
            'won -> ignore(io.print_line(name ++ " has won"))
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

`set Ball = 'hit(0..9, Address(Ball)) ∪ 'won` names itself. [Chapter 11](11-data.md) refused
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
`ada` ends; §26.6 is about it. And notice how the program stops: `ada` and `bob` each end
when their function does, and **when `main` ends, the program ends**, whoever else is still
running. A program that must wait for something waits for it in `main`, with a `receive`. That
is why `main` watches `ada` and not `bob`: she is the last to speak, and a `main` that left when
`bob` did might leave before she had said that she won.

## 26.6 A death touches no one else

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
    receive { n -> ignore(io.print_int(n)) }
    send(w, 'divide(0))
    send(w, 'divide(5))
    ignore(io.print_line("main goes on"))
}
```

<!-- run go docs/book/code/processes/crash.oro -->
```
25
main goes on
```

`abandon("why")` is [chapter 17](17-failures.md)'s: stop here, this cannot go on. In a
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
            'is(n)            -> { ignore(io.print_int(n)); again() }
            'ended('crashed)  -> ignore(io.print_line("the worker crashed"))
            'ended('finished) -> ignore(io.print_line("the worker finished"))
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
  carries nothing, as `'won` in §26.5, it is sent as it is.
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
    receive { n -> ignore(io.print_int(n)) }
}
```

<!-- run windows docs/book/code/processes/stuck.oro -->
```
nothing can happen: every process waits for a message, and none is on its way
```

The program ends with a failure that says so. Most systems hang there silently.

## 26.7 Begin it again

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
            'begun  -> { ignore(io.print_line("a worker begins")); again() }
            'did(n) -> { ignore(io.print_line("job " ++ int.decimal(n) ++ " is done")); again() }
            'all    -> ignore(io.print_line("no job is left"))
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

## 26.8 Time

A process sometimes has to do something *at a time*: try again in a second, give up after five.
Most languages answer with a way for a thread to sleep. A sleeping thread hears nothing, and
that is what is wrong with it: whatever happens meanwhile waits until it wakes.

Here a time is told as everything else in this chapter is, by a message. `send` takes a third
argument, and the library's `time` has the rest:

| | |
|---|---|
| `send(a, m, ms)` | `m` is sent to `a`, and arrives no sooner than `ms` milliseconds from now; the sender goes on at once |
| `time.after(ms, a, m)` | the same, as a function of the library, with the time written first |
| `time.now()` | the milliseconds so far on a clock that only goes on |
| `time.unix()` | the milliseconds since 1970 began, by the clock on the wall |

The time is a claim like any other, so a time nobody bounded is refused:

<!-- file docs/book/code/processes/no-nap.oro -->
```oro
use time

set Wake = 'up ∪ 'stop

export fn nap(ms ∈ Int) () receive Wake {
    time.after(ms, self, 'up)
    receive { 'up -> (); 'stop -> () }
}
```

<!-- gen go docs/book/code/processes/no-nap.oro -->
```
oro: nap, line 6: time.after's parameter ms is in 0..2^31-1, which is not proven here
```

A time is not negative, and it is at most 2,147,483,647 milliseconds, a little under 25 days.
The number is an old acquaintance of anyone who has written for a browser: its own `setTimeout`
keeps the delay in a signed word of 32 bits, and a page that asks for a longer one is, in most
browsers, called back at once. Here the same mistake does not compile. With `ms ∈ 0..60000` in
the header, `nap` is accepted.

`Wake` has a second message that nothing sends, because a variant of one constructor is refused:
one alone says nothing. A process that only waits needs a message that says nothing, and there
is a set for that, the one whose single element is `()`:

<!-- file docs/book/code/processes/wake.oro -->
```oro
use io
use time

export fn main() () receive () {
    time.after(50, self, ())
    receive { () -> ignore(io.print_line("up")) }
}
```

<!-- run go docs/book/code/processes/wake.oro -->
```
up
```

### By their times, not by their order

<!-- file docs/book/code/processes/in-order.oro -->
```oro
use io

export fn main() () receive String {
    send(self, "third", 300)
    send(self, "second", 100)
    send(self, "first")
    loop n = 0 {
        n >= 3 -> ()
        else -> { receive { s -> ignore(io.print_line(s)) }; again(n + 1) }
    }
}
```

<!-- run go docs/book/code/processes/in-order.oro -->
```
first
second
third
```

Three sends, one after the other, and none of them waits. The messages arrive by their times.
§26.2 said that two messages from one process to another arrive in the order they were sent:
that is a rule about messages sent for *now*. A message for later is on its way by itself, and
comes when its time has come.

What is promised of it is one rule. A message for later is *due* at the moment it was sent plus
its milliseconds. **Of two messages for later to the same process, the one due first arrives
first**, however late both are. Of two due at the same moment, the one asked for first arrives
first. And `send(a, m, 0)` is `send(a, m)`: no time at all is now.

Two things are not promised, and the program above leans on both of them.

Nothing is said between a message for later and one for now. "first" was sent for now, and on
any machine it will usually be there before a message a tenth of a second away. No rule says it
must be. The same program can be run so that it is not, and §26.12 says what this flag asks
for:

<!-- run go docs/book/code/processes/in-order.oro -order=1 -->
```
second
third
first
```

And the rule orders two messages by when they are *due*, which is not the same as by their
numbers. "third" was sent before "second", so its clock started earlier. Its 300 milliseconds
end later than the other's 100 unless the machine stood still for a fifth of a second between
the two lines. It almost never does, and nothing forbids it.

Send them the other way round, the smaller time first, and all three for later, and the order
is certain whatever the machine does. A message sent later with a larger time is due later, and
that needs no clock to know:

<!-- file docs/book/code/processes/by-due.oro -->
```oro
use io

export fn main() () receive String {
    send(self, "first", 1)
    send(self, "second", 100)
    send(self, "third", 300)
    loop n = 0 {
        n >= 3 -> ()
        else -> { receive { s -> ignore(io.print_line(s)) }; again(n + 1) }
    }
}
```

<!-- run go docs/book/code/processes/by-due.oro -->
```
first
second
third
```

### To wait is to send yourself a message

There is no `sleep`. A process that wants to do nothing for a fifth of a second sends itself a
message for a fifth of a second from now, and receives it:

<!-- file docs/book/code/processes/beats.oro -->
```oro
use io

set Beat = 'beat ∪ 'stop

fn metronome(beats ∈ 0..1000, screen ∈ Address(String)) () receive Beat {
    loop n = 1 {
        n > beats -> send(screen, "done")
        else -> {
            send(self, 'beat, 200)
            receive {
                'beat -> { send(screen, "beat"); again(n + 1) }
                'stop -> send(screen, "stopped")
            }
        }
    }
}

export fn main() () receive String {
    ignore(start(metronome(3, self)))
    loop n = 0 { n >= 4 -> (); else -> { receive { line -> ignore(io.print_line(line)) }; again(n + 1) } }
    m = start(metronome(1000, self))
    send(m, 'stop, 500)
    loop n = 0 { n >= 3 -> (); else -> { receive { line -> ignore(io.print_line(line)) }; again(n + 1) } }
}
```

<!-- run go docs/book/code/processes/beats.oro -->
```
beat
beat
beat
done
beat
beat
stopped
```

The first metronome is asked for three beats and gives them, a fifth of a second apart. The
second is asked for a thousand, and `main` sends it `'stop` for half a second later: two beats,
and it stops.

Look at what the second one was doing when `'stop` came. It was waiting for its third beat, and
**it was not asleep**. Waiting is a `receive`, `'stop` is one of its messages, and so it heard.
A thread that sleeps has to be *interrupted* to be told anything, which is a second mechanism
with failures of its own. Here there is one mechanism, and the wait is only the case where the
message you are waiting for is your own.

Three smaller things are in this program.

- **The third beat still comes.** It was sent before `'stop` arrived, to a process that has
  ended since, and it is dropped there, as any message to the dead is.
- **"Nothing can happen" is not said.** Between two beats every process of this program is
  waiting. But a message is on its way, and §26.6's failure is said only where none is. The
  program waits for it.
- **The library has no `sleep(ms)`, and could not have one that every process may call.** The
  message that ends the wait has to be in the process's own set, so the wait is written in the
  process, with its own name for it.

Nothing that is proven of a program depends on its times. The proofs of §26.9 hold if every
message for later comes a year late.

### The question that may never be answered

The famous use of a time is this one. A program asks a server for a page. The server may be
slow, or dead. What the asker wants to say is "I will wait this long", and it says it with two
messages and a `receive`:

<!-- file docs/book/code/processes/late.oro -->
```oro
use int
use io
use time

set ToAsker = 'page(String) ∪ 'late

fn server(takes ∈ 0..10000, to ∈ Address(ToAsker)) () {
    time.after(takes, to, 'page("read in " ++ int.decimal(takes)))
}

fn asks(name ∈ String, takes ∈ 0..10000, patience ∈ 0..10000, screen ∈ Address(String)) () receive ToAsker {
    ignore(start(server(takes, self)))
    time.after(patience, self, 'late)
    receive {
        'page(text) -> send(screen, name ++ ": " ++ text)
        'late       -> send(screen, name ++ ": not in " ++ int.decimal(patience))
    }
}

export fn main() () receive String {
    ignore(start(asks("a", 20, 400, self)))
    ignore(start(asks("b", 1200, 300, self)))
    ignore(start(asks("c", 100, 600, self)))
    loop n = 0 {
        n >= 3 -> ()
        else -> { receive { line -> ignore(io.print_line(line)) }; again(n + 1) }
    }
}
```

<!-- run go docs/book/code/processes/late.oro -->
```
a: read in 20
c: read in 100
b: not in 300
```

A `server` here is a process that answers after `takes` milliseconds, which it does by sending
its answer for later. `asks` starts one and, beside it, sets an alarm:
`time.after(patience, self, 'late)`, a message to itself. Then it waits for *either*. Its set
has both messages, and whichever comes first decides. `a` and `c` get their pages. `b`'s server
takes 1200 milliseconds and `b` has 300, so `'late` comes first.

**Nothing is stopped.** `b`'s page is still on its way when `b` ends. It comes to a process that
has ended, where it is dropped. A process ends by its own act only. That is less than it
sounds like: one that should not outlive another watches it and stops when told, as the
workers of a group do.

A program that prints by the clock is the one kind whose output this chapter cannot promise in
general. In these three programs the times are far apart, so the order is the same on every
machine that keeps up. §26.12 comes back to what that is worth.

### What time it is, and how long it took

At midnight on the first of January 2017 the world's clocks were given one second more: the
last minute of 2016 had sixty-one. Cloudflare's servers of names, a program in Go called
RRDNS, measured how long each of the servers it asks takes to answer, by reading the clock
before the question and after the answer and taking the difference. That night the clock on
the wall was put back one second while questions were on their way. Some answers appeared to
come before their questions, and a length of time came out negative. The number was used as a
weight in choosing a server at random, Go's `rand.Int63n` panics when it is given a number
that is not positive, and names stopped being answered for some of Cloudflare's customers. The
mend, that morning, was one character: an `==` that became `<=`.

Go's own mend was larger. Since Go 1.9, later that year, every reading of `time.Now()` carries
a second reading, of a clock that only goes on, and the difference of two times is taken from
that one.

There are two clocks because there are two questions.

- **How long did it take?** is asked of a clock that only goes on. Of two readings the later
  is not less, whatever anybody does to the machine meanwhile, and where it began does not
  matter. That is `time.now()`, and a length of time is the difference of two of them.
- **What day is it?** is asked of the clock on the wall, which agrees with other machines, and
  which a person, or a leap second, may put back. That is `time.unix()`. A date is made of
  it, and a length of time never is.

A reading is a number in a range, and that is all the compiler knows of it:

<!-- file docs/book/code/processes/no-since.oro -->
```oro
use time

export fn since(t ∈ 0..2^43-1) (Nat) { time.now() - t }
```

<!-- gen go docs/book/code/processes/no-since.oro -->
```
oro: since, line 3: the body does not establish 0 <= result; its result is [-8796093022207, 4503599627370]
```

`t` is said to be an earlier reading, and nothing in the header can say so: it is a number
that fits. That the later reading is not less is the clock's promise, kept by the machine. It
is not a fact the compiler has. So where the sign of a length matters, the program looks, which
is the look RRDNS did not take:

<!-- file docs/book/code/processes/since.oro -->
```oro
use io
use time

set Wake = 'up ∪ 'stop

fn since(t ∈ 0..2^43-1) (Nat) {
    d = time.now() - t
    if d >= 0 { d } else { 0 }
}

export fn main() () receive Wake {
    t = time.now()
    send(self, 'up, 50)
    receive { 'up -> (); 'stop -> () }
    ignore(io.print_line(if since(t) >= 50 { "at least 50" } else { "less than 50" }))
}
```

<!-- run windows docs/book/code/processes/since.oro -->
```
at least 50
```

"No sooner than" is the promise of a message for later, and here it is measured: fifty
milliseconds were asked for, and at least fifty went by. How many more is the machine's
business. Windows counts its waits in ticks of about fifteen.

The clock on the wall answers the other question:

<!-- file docs/book/code/processes/today.oro -->
```oro
use io
use time

NEW_YEAR_2026 = 1767225600000

export fn main() {
    io.print_line(if time.unix() >= NEW_YEAR_2026 { "2026 or later" } else { "before 2026: set the clock" })
}
```

<!-- run browser docs/book/code/processes/today.oro -->
```
2026 or later
```

`time.unix()` answers a number of milliseconds from the year 1601 to the year 9999. A machine
whose clock says another year has no clock anyone can use, and the program ends there saying
so. Neither function has anything to do with processes: a program without one may ask the
time.

### A message from outside

Everything so far was sent by a process. But a program does not live among processes only. A
press of a button, a timer of the host's, a goroutine that finishes: each of these is a
function the program gave its host ([chapter 23](23-targets.md)), which the host calls when it
likes, and on Go perhaps on another thread.

Erlang met this first, and its answer is worth knowing. An Erlang program talks to a file, a
socket or a program written in C through a *port*, and to the process that owns it a port
looks like one more process: what comes from outside arrives as a message, in the same
mailbox as every other, and waits its turn there. The outside is a sender. So it is here.

Such a function is outside every process, and may not do what a process does:

<!-- file docs/book/code/processes/no-alarm.oro -->
```oro
use go/time

set Msg = 'rang ∪ 'closed

fn rings(to ∈ Address(Msg)) () { send(to, 'rang) }

export fn main() () receive Msg {
    me = self
    ignore(time.AfterFunc(20000000, fn() { ignore(start(rings(me))) }))
    receive { 'rang -> () }
}
```

<!-- gen go docs/book/code/processes/no-alarm.oro -->
```
oro: main: line 9, `start` in a function the host calls later, or on another thread (`go/time`.AfterFunc): what is done there is outside every process, which can only send to one, `send(a, m)` written in the function itself (ADR 0287)
```

`time` here is Go's own package, `go/time`, and `time.AfterFunc(d, f)` is Go's timer: it calls
`f` after `d` nanoseconds, on a goroutine of its own. That goroutine is nobody's process. It
can do one thing, and it is enough: `send` to an address.

<!-- file docs/book/code/processes/alarm.oro -->
```oro
use go/time
use io

set Msg = 'rang(0..9) ∪ 'closed

export fn main() () receive Msg {
    me = self
    ignore(time.AfterFunc(20000000, fn() { send(me, 'rang(1)) }))
    ignore(time.AfterFunc(60000000, fn() { send(me, 'closed) }))
    loop {
        receive {
            'rang(n) -> { ignore(io.print_int(n)); again() }
            'closed  -> ignore(io.print_line("closed"))
        }
    }
}
```

<!-- run go docs/book/code/processes/alarm.oro -->
```
1
closed
```

`main` cannot tell these messages from any others, and has no need to. The rules are few.

- **Only `send(a, m)`.** Not `start`, not `watch`, and not a message for later. A function
  that wants one of them sends a plain message to a process, and the process does it.
- **What crosses is what may cross between processes** (§26.3): the message is in the set of
  the address, and a `var` stays where it is.
- **Order is promised for one call only.** Two messages that one call of the function sends
  to one process arrive in the order they were sent. Between them and anything else, nothing
  is said.

A goroutine's answer is the same thing. [Chapter 23](23-targets.md) started goroutines with
`go.go(f)` and heard from them through Go's channels. With an address they need no channel:

<!-- file docs/book/code/processes/ends.oro -->
```oro
use go
use io

set Msg = 'square(0..81) ∪ 'stop

export fn main() () receive Msg {
    me = self
    loop k = 1 {
        k > 3 -> ()
        else -> { go.go(fn() { send(me, 'square(k * k)) }); again(k + 1) }
    }
    loop sum = 0, n = 0 {
        n >= 3 -> ignore(io.print_int(sum))
        else -> receive { 'square(s) -> again(sum + s, n + 1) }
    }
}
```

<!-- run go docs/book/code/processes/ends.oro -->
```
14
```

Three goroutines, each on a thread Go chooses, each sends one square. `main` counts three
messages and adds them: 1 + 4 + 9. Which came first is not said, and a sum does not care. A
program that printed each as it came would be one of §26.12's, with more than one right
output.

### A program that is open

A program that gives its host such a function is **open**: where every process waits and no
message is on its way, it waits too, since the host may still call. "Nothing can happen" is a
thing only a closed program can know. This one waits for a second message that nobody will
send:

<!-- file docs/book/code/processes/asleep.oro -->
```oro
use go/time
use io

set Msg = 'rang ∪ 'closed

export fn main() () receive Msg {
    me = self
    ignore(time.AfterFunc(20000000, fn() { send(me, 'rang) }))
    receive { 'rang -> ignore(io.print_line("rang")) }
    receive { 'closed -> ignore(io.print_line("closed")) }
}
```

<!-- run go docs/book/code/processes/asleep.oro -->
```
rang
fatal error: all goroutines are asleep - deadlock!
…
```

The second line is Go's, in Go's words. This language said nothing, because it could not
know: a timer might still have been running. Go could, since the timers are its own, and when
the last one was over and `main` still waited, it ended the program.

A page is the other open program, and there nobody ever says it: a page that waits for a press
that never comes is simply a page. Here is one, with two buttons and a number:

<!-- file docs/book/code/processes/presses.oro -->
```oro
use browser/EventTarget
use browser/Node
use browser/document
use int

set Msg = 'press ∪ 'reset

export fn main() () receive Msg {
    me = self
    case document.getElementById("count") {
        'none -> ()
        'some(out) -> {
            case document.getElementById("press") { 'none -> (); 'some(b) -> EventTarget.addEventListener(b, "click", fn(v) { send(me, 'press) }) }
            case document.getElementById("reset") { 'none -> (); 'some(b) -> EventTarget.addEventListener(b, "click", fn(v) { send(me, 'reset) }) }
            loop n = 0 {
                Node.set_textContent(out, int.decimal(n))
                receive {
                    'press -> again(if n < 999 { n + 1 } else { n })
                    'reset -> again(0)
                }
            }
        }
    }
}
```

Each button is given a function that sends, and one process owns the count. Compare
[chapter 23](23-targets.md)'s pages, where the listeners wrote a cell they were lent: here
there is no cell. The count is `n`, a loop's own variable, which no listener can reach, and
two presses are two messages, taken one at a time. `main` never ends, which on a page is
right.

What the browser is given shows how a page stays alive under a `main` that never returns:

<!-- gen browser docs/book/code/processes/presses.oro -->
```
…
                    await new Promise((go) => { v7.bell = go; });
…
                        const v74 = (v75) => {
                            void v7;
                            v8.push(v56);
                            v8.push(1);
                            void v7;
                            v7.bell();
                            return;
                        };
                        v72.addEventListener("click", v74);
…
```

The listener puts its message in a list and rings a bell. And where every process waits, the
program `await`s that bell, which in JavaScript means: give the page back to the browser, and
go on when it rings. So the page scrolls, paints and takes presses while `main` waits.
[reflex.oro](../../examples/page/reflex.oro) is a larger page written this way, which times
your hand with `time.after` and `time.now()`.

A function that sends works on Go and on a page. On windows no function is kept after its call
yet.

## 26.9 What is proven

Everything [chapters 18](18-claims.md) to [20](20-induction.md) said about proof holds inside
a process, by one observation: **no other process can touch its state.** So between one
`receive` and the next, a process is a sequential program, and its messages are its inputs.

Here is a process that keeps a mean. It answers `sum / count` to an address that takes
`0..100`, so it owes that the quotient is at most 100:

<!-- file docs/book/code/processes/no-mean.oro -->
```oro
use io

set ToMean = 'score(0..100) ∪ 'ask(Address(0..100))

fn mean() () receive ToMean {
    loop count = 0, sum = 0 {
        receive {
            'score(s) -> if count < 1000 { again(count + 1, sum + s) } else { again(count, sum) }
            'ask(from) -> {
                if count > 0 { send(from, sum / count) } else { send(from, 0) }
                again(count, sum)
            }
        }
    }
}

export fn main() () receive 0..100 {
    m = start(mean())
    send(m, 'score(70))
    send(m, 'score(85))
    send(m, 'score(91))
    send(m, 'ask(self))
    receive { n -> ignore(io.print_int(n)) }
}
```

<!-- gen go docs/book/code/processes/no-mean.oro -->
```
oro: mean, line 10: the message sent is in 0..100, which is not proven here
  known: count <= 1000, 0 <= sum, 0 < count
  false at: count = 1, sum = 101
```

The compiler's counterexample is one score of 101. No sender can send that, and the loop does
not say so: what it needs is the sentence that ties the sum to the count. It is a loop
invariant, exactly [chapter 18](18-claims.md)'s:

<!-- file docs/book/code/processes/mean.oro -->
```oro
use io

set ToMean = 'score(0..100) ∪ 'ask(Address(0..100))

fn mean() () receive ToMean {
    loop count = 0, sum = 0 invariant 0 <= sum && sum <= 100 * count && count <= 1000 {
        receive {
            'score(s) -> if count < 1000 { again(count + 1, sum + s) } else { again(count, sum) }
            'ask(from) -> {
                if count > 0 { send(from, sum / count) } else { send(from, 0) }
                again(count, sum)
            }
        }
    }
}

export fn main() () receive 0..100 {
    m = start(mean())
    send(m, 'score(70))
    send(m, 'score(85))
    send(m, 'score(91))
    send(m, 'ask(self))
    receive { n -> ignore(io.print_int(n)) }
}
```

<!-- gen go docs/book/code/processes/mean.oro -->
```
note: mean: 3 of 3 integer operations bounded; 1 of 1 loop(s) proven terminating
```

<!-- run go docs/book/code/processes/mean.oro -->
```
82
```

`sum <= 100 * count` holds at the start, 0 ≤ 0. A `'score(s)` keeps it, because
`s <= 100` is what the set of the message says. An `'ask` changes nothing. So it holds at every
`receive`, whatever arrives and in whatever order, and the division is proven. **The proof
never mentions another process.** It could not: the fact is about `count` and `sum`, and they
are this loop's own.

That is the whole of how a concurrent program is proven here. A message is an input, known by
its set and nothing more. What is sent is owed its set, where it is sent. And an invariant of a
process's loop is proven as any loop's.

One word in that note deserves a look: the loop is "proven terminating", and it never ends.
What is proven to end is **a step**, the work between one `receive` and the next. A process
may live for ever; it may not think for ever, since while it does, nothing it was sent is read.

### A step ends

The alarm program of §26.1 finished in exactly that state. The data its two writers had spoiled
sent it round a loop with no way out. It was running, it read nothing, and the alarms it was sent
piled up behind it until the machine under it failed as well.

So **a step that is not proven to end is refused.** Here is a walker on a ring of a hundred
places, asked to go from the place it is told to place 50, two places at a time:

<!-- file docs/book/code/processes/no-end.oro -->
```oro
use io

set ToWalker = 'walk(0..99) ∪ 'stop

fn walker(to ∈ Address(Int)) () receive ToWalker {
    loop {
        receive {
            'walk(from) -> {
                send(to, loop i = from { i == 50 -> i; else -> again((i + 2) % 100) })
                again()
            }
            'stop -> ()
        }
    }
}

export fn main() () receive Int {
    w = start(walker(self))
    send(w, 'walk(4))
    receive { n -> ignore(io.print_int(n)) }
}
```

<!-- gen go docs/book/code/processes/no-end.oro -->
```
note: walker: 1 of 1 integer operations bounded; 1 of 2 loop(s) proven terminating
oro: walker, line 9: a process has a step that is not proven to end, and every other process waits for it (spec/processes.md §9). Give the loop a bound it counts to, `i >= n` and not `i == n`, or take a message in each round
```

`main` sends 4, and from 4 the walker arrives. But `'walk(0..99)` lets anybody send 3, and from 3
it visits every odd place, comes round to 3 and goes on for ever. The note counts two loops and
one proof. The outer loop takes a message in each round, which is all that is asked of it. The
inner one is the step, and nothing says it ends.

In a function that is no process, a loop not proven to end is a note and no refusal
([chapter 13](13-loop.md)): whoever called it waits, and that is their affair. Here everyone
waits, the ones who never heard of the walker included.

The refusal offers two repairs. The first is chapter 13's answer to the loop nobody can prove:
count the trips, and let "it did not arrive" be an answer somebody sees.

<!-- file docs/book/code/processes/walk.oro -->
```oro
use io

set ToWalker = 'walk(0..99) ∪ 'stop

fn walker(to ∈ Address(Int)) () receive ToWalker {
    loop {
        receive {
            'walk(from) -> {
                send(to, loop i = from, left = 100 { i == 50 || left == 0 -> i; else -> again((i + 2) % 100, left - 1) })
                again()
            }
            'stop -> ()
        }
    }
}

export fn main() () receive Int {
    w = start(walker(self))
    send(w, 'walk(4))
    send(w, 'walk(3))
    receive { n -> ignore(io.print_int(n)) }
    receive { n -> ignore(io.print_int(n)) }
}
```

<!-- gen go docs/book/code/processes/walk.oro -->
```
note: walker: 2 of 2 integer operations bounded; 2 of 2 loop(s) proven terminating
```

<!-- run go docs/book/code/processes/walk.oro -->
```
50
3
```

After a hundred trips it answers where it stands, and 3 is not 50: the one who asked can tell.

The second repair is for work that really is long, or that nobody can bound. **Cut it into steps,
and take a message between two of them.** The walker sends itself where it is and reads that like
any other message, so whatever else it was sent has its turn in between:

<!-- file docs/book/code/processes/steps.oro -->
```oro
use io

set ToWalker = 'walk(0..99) ∪ 'on(0..99) ∪ 'stop
set ToMain   = 'at(0..99) ∪ 'ended(Ending)

fn walker(to ∈ Address(ToMain)) () receive ToWalker {
    loop {
        receive {
            'walk(from) -> { send(self, 'on(from)); again() }
            'on(i) -> {
                if i == 50 { send(to, 'at(i)) } else { send(self, 'on((i + 2) % 100)) }
                again()
            }
            'stop -> ()
        }
    }
}

export fn main() () receive ToMain {
    w = start(walker(self))
    watch(w, 'ended)
    send(w, 'walk(4))
    receive { 'at(n) -> ignore(io.print_int(n)) }
    send(w, 'walk(3))
    send(w, 'stop)
    receive { 'ended(_) -> ignore(io.print_line("stopped on its way")) }
}
```

<!-- run go docs/book/code/processes/steps.oro -->
```
50
stopped on its way
```

<!-- run windows docs/book/code/processes/steps.oro -->
```
50
stopped on its way
```

The walk from 3 still never arrives, and the program is accepted, because no *step* of it is
long: each is one comparison and one `send`. And the walker can be stopped on its way, which the
first two forms could not offer. `'stop` waits behind one `'on` and is read after it. A walk that
never ends has become a process that is busy and still listens.

## 26.10 One process for each prime

In 1968 Doug McIlroy gave a talk at Cambridge on programs made of parts that pass values to
one another, and showed a sieve of Eratosthenes unlike the one in the textbooks. There is no
table. There is a line of workers. The first is handed the numbers 2, 3, 4, … in turn. Each
worker remembers the first number it was given, which is a prime, and from then on passes
along every number that prime does not divide. Whatever reaches the end of the line is a new
prime, and a new worker is hired for it. The example first appeared in print ten years later,
in Tony Hoare's paper "Communicating Sequential Processes", and it has been the standard
demonstration of every language with processes since. Dennis Ritchie wrote the first version
McIlroy saw run.

<!-- file docs/book/code/processes/primes.oro -->
```oro
use io
use int

set ToSieve = 'number(2..100000) ∪ 'end
set ToMain  = 'prime(2..100000) ∪ 'done

fn sieve(out ∈ Address(ToMain)) () receive ToSieve {
    receive {
        'end -> send(out, 'done)
        'number(p) -> {
            send(out, 'prime(p))
            next = start(sieve(out))
            loop {
                receive {
                    'number(n) -> { if n % p != 0 { send(next, 'number(n)) } else { () }; again() }
                    'end -> send(next, 'end)
                }
            }
        }
    }
}

export fn main() () receive ToMain {
    first = start(sieve(self))
    loop n = 2 { n > 50 -> (); else -> { send(first, 'number(n)); again(n + 1) } }
    send(first, 'end)
    loop {
        receive {
            'prime(p) -> { ignore(io.print_int(p)); again() }
            'done     -> ()
        }
    }
}
```

<!-- run go docs/book/code/processes/primes.oro -->
```
2
3
5
7
11
13
17
19
23
29
31
37
41
43
47
```

`sieve` waits for its first number, `p`. That is its prime: it tells `main`, and then
`start(sieve(out))` hires the next worker. From there it is a filter, sending on what `p` does
not divide.

**A process may start another of itself.** [Chapter 13](13-loop.md) said a function may not
call itself, and that still holds: `start(sieve(out))` does not call `sieve`. It writes down a
call that a new process will make. Nothing is waiting for it to return, so nothing piles up.
And nowhere does the program say how many processes there are. There is one for each prime
below 50, fifteen of them, because fifteen were needed.

`'end` walks down the line when the numbers are finished: each worker hands it to the next and
ends, and the last one, who never got a number, tells `main` `'done`.

It is not a fast way to find primes. [Chapter 14](14-tables.md)'s table is, and
[chapter 20](20-induction.md) proved it. It is here because it is the clearest picture there
is of what a process is for: each one knows one thing and does one thing, and the program is
how they are joined.

## 26.11 A room

Here is a whole program: a chat room. Whoever joins is heard by everyone in it.

It has three kinds of process. A **room** knows who is in it. A **member** stands for one
person in the room. A **screen** is what that person looks at; in this program no one is
looking, so a screen reports what it shows to `main`, which prints it.

<!-- file docs/book/code/processes/room.oro -->
```oro
// A room where what one says every other hears (docs/concurrency-programs.md §1): a process each for the room, for who is in it, and for the screen each reads.
use io
use int

set ToScreen = 'here(Address(ToMember)) ∪ 'line(String) ∪ 'full
set ToMember = 'heard(String) ∪ 'typed(String) ∪ 'quit
set ToRoom   = 'join(Address(ToScreen)) ∪ 'say(String) ∪ 'left(0..999)
set ToMain   = 'at(0..9, Address(ToMember)) ∪ 'saw(0..9, String)

fn member(me ∈ 0..999, screen ∈ Address(ToScreen), room ∈ Address(ToRoom)) () receive ToMember {
    send(screen, 'here(self))                 // where what is typed is to be sent
    loop {
        receive {
            'heard(text) -> { send(screen, 'line(text)); again() }
            'typed(text) -> { send(room, 'say(text)); again() }
            'quit        -> send(room, 'left(me))
        }
    }
}

fn room() () receive ToRoom {
    var members := map(1000)
    loop next = 0 {
        receive {
            'join(screen) ->
                if next > 999 || len(members) >= 1000 { send(screen, 'full); again(next) }
                else { members[next] := start(member(next, screen, self)); again(next + 1) }
            'say(text) -> {
                loop i = 0 { i >= next -> (); else -> { case members[i] { 'some(m) -> send(m, 'heard(text)); 'none -> () }; again(i + 1) } }
                again(next)
            }
            'left(k) -> { remove(members, k); again(next) } // what is sent to one that has gone is dropped anyway
        }
    }
}

// a screen no one looks at: what it is told is said to main
fn screen(k ∈ 0..9, room ∈ Address(ToRoom), to ∈ Address(ToMain)) () receive ToScreen {
    send(room, 'join(self))
    loop {
        receive {
            'here(m)    -> { send(to, 'at(k, m)); again() }
            'line(text) -> { send(to, 'saw(k, text)); again() }
            'full       -> ()
        }
    }
}

export fn main() () receive ToMain {
    r = start(room())
    ignore(start(screen(1, r, self)))
    a = receive { 'at(_, m) -> m }
    ignore(start(screen(2, r, self)))
    b = receive { 'at(_, m) -> m }
    send(a, 'typed("hello"))
    loop i = 0 { i == 2 -> (); else -> { receive { 'saw(k, text) -> ignore(io.print_line(int.decimal(k) ++ " " ++ text)) }; again(i + 1) } }
    send(a, 'quit)
    send(b, 'typed("anyone?"))
    receive { 'saw(k, text) -> ignore(io.print_line(int.decimal(k) ++ " " ++ text)) }
}
```

<!-- run go docs/book/code/processes/room.oro -->
```
1 hello
2 hello
2 anyone?
```

Follow one line of text. `main` tells member `a` that its person typed "hello". The member
tells the room `'say("hello")`. The room walks its map and sends `'heard("hello")` to every
member. Each member tells its screen `'line("hello")`, and each screen tells `main`, which
prints the screen's number and the text. Then `a` quits, `b` types, and only screen 2 shows
it.

Now look at what each process holds, because that is the design.

- **The room** holds `members`, a map from a number to an address
  ([chapter 16](16-maps.md)), in a `var`. No other process can see it. Joining and leaving are
  messages to the room, so they happen one at a time, in some order, and the map is never
  half changed. `remove(members, k)` takes a key out; `len(members) >= 1000` is the map's
  promise of room, said where it is needed.
- **A member** holds three addresses and no data. If one crashed, the room would lose nothing
  but that member.
- **A screen** holds its number.

There are four sets of messages and each says who may be told what. A member cannot be sent
`'join`; a screen cannot be sent `'say`. The compiler checked every `send` in the file against
them, and the ranges inside them: `'left(me)` owes `0 <= me <= 999`, which `member`'s header
gives.

And what happens to a message for a member who has left? `'left(k)` removes the address from
the map, so the room stops sending. If a `'heard` was already on its way, it reaches a process
that has ended and is dropped. Nothing waits, nothing fails, and no lock was taken anywhere in
the sixty lines.

## 26.12 One meaning, many runs

A program of one process has one run. A program of several has many: which of two processes
takes its next step first is not said anywhere, and must not be, since that is what lets a
target use one thread or forty.

What the language does promise is short enough to learn by heart.

1. **Between two processes, order is kept.** What `a` sent `b` first, `b` is given first.
2. **A message cannot overtake what caused it.** If `c` wrote to `b` because of something `a`
   did after writing to `b`, then `a`'s message is given first.
3. **Between senders that have nothing to do with each other, nothing is said.** If `a` and
   `c` both send to `b`, and neither wrote because of the other, either may arrive first.
4. **A death is told after everything the dead process sent.**
5. **A message is lost only when the process it was for has ended.**
6. **A death touches no one else.**

### What caused it

The second law wants a program. `main` sends 1 to `p`. Then it tells `q` where `p` is, and `q`,
because it was told, sends 2 to `p`:

<!-- file docs/book/code/processes/told.oro -->
```oro
use io

// q is told whom to write to, and writes 2
fn q() () receive Address(Int) { receive { p -> send(p, 2) } }

// p passes on the two numbers it is given, in the order it is given them
fn p(screen ∈ Address(Int)) () receive Int {
    loop k = 0 { k >= 2 -> (); else -> { receive { n -> send(screen, n) }; again(k + 1) } }
}

export fn main() () receive Int {
    to_p = start(p(self))
    to_q = start(q())
    send(to_p, 1)
    send(to_q, to_p)
    loop k = 0 { k >= 2 -> (); else -> { receive { n -> ignore(io.print_int(n)) }; again(k + 1) } }
}
```

<!-- run windows docs/book/code/processes/told.oro -->
```
1
2
```

The two numbers come to `p` from two senders, `main` and `q`, and the first law speaks of one
sender only. It is the second that makes this output the only one. `q` wrote because `main`
told it to, and `main` told it *after* sending 1. So 2 cannot pass 1, on any target, on one
processor or forty.

"Because" has an exact meaning here, which Leslie Lamport gave in 1978 under the name *happened
before*. One thing is before another when the same process did both, in that order; or when the
first is the sending of a message and the second is anything its receiver did after taking it;
or when a chain of such steps leads from the one to the other. The law says: where the sending
of one message is before the sending of another in that sense, and both are for the same
process, they are given in that order. Not every language of processes promises it. Erlang
promises the first law and no more; Pony promises this one too.

Three things about it.

- **A process's end is its last act.** So what its death caused comes after everything it
  sent. In `keep.oro` the first worker reports job 1 and then dies on job 2; the second worker
  exists only because of that death, so its "a worker begins" cannot come before "job 1 is
  done", though the two lines have two senders.
- **A message for later is on its way by itself** (§26.8). Of two for later the one due first
  arrives first, and between one for later and one for now this law says nothing.
- **So is a message from outside.** When the host calls is nobody's to say.

### Every run

A program is right when *every* run allowed by those six gives an answer you accept. Most of
the programs of this chapter were written so that every run gives the same output. In
`primes.oro` each stage tells `main` its own prime, so 2 and 3 come from two senders; but 3
was only found because the first stage passed it on, after it had reported 2, and the second
law puts them in order. In `keep.oro` it is the same law, as above. In `rally.oro` every line
is caused by the one before it, and `main` waits for the last.

So the habit to form is this: **when two processes send to a third, and neither wrote because
of the other, ask whether the answer depends on who is first.** If it does and should not, the
program is wrong on every target, including the one where it happens to pass.

### Asking for another run

A target gives one run of the many, and the same one every time you ask. That is pleasant, and
it is how a wrong program lives for years: its one run happens to be a good one.

Go met this with its maps. The order in which a loop walks a map was never promised, but each
early implementation had one, programs came to lean on it, and tests that passed on one machine
failed on another. Go 1, in 2012, made the order unpredictable on purpose, so that a program
leaning on it fails early, at home.

`oro run` does the same for processes, when asked. `-order=7` runs the program in another of
its runs, chosen by the number: one number is one run, the same on every target. `-orders=30`
runs it in thirty drawn orders and compares what was printed.

Two workers each square a number and tell `main`, which prints what it is told as it comes:

<!-- file docs/book/code/processes/as-they-come.oro -->
```oro
use io

// a worker squares its number and tells whoever asked
fn worker(n ∈ 0..99, to ∈ Address(Int)) () { send(to, n * n) }

export fn main() () receive Int {
    ignore(start(worker(3, self)))
    ignore(start(worker(4, self)))
    loop k = 0 { k >= 2 -> (); else -> { receive { n -> io.print_int(n) }; again(k + 1) } }
}
```

<!-- run go docs/book/code/processes/as-they-come.oro -->
```
9
16
```

It prints that today, tomorrow, and on Windows and in the browser. Now ask:

<!-- orders go docs/book/code/processes/as-they-come.oro 30 -->
```
as-they-come.oro: 2 answers in 30 orders
      12  without -order
      18  -order=1
they differ first in line 1:
  without -order   9
  -order=1         16
```

Two answers. Twelve of the thirty orders printed what the plain run prints, and eighteen
printed something else, of which `-order=1` is an example to look at:

<!-- run go docs/book/code/processes/as-they-come.oro -order=1 -->
```
16
9
```

This is the third law. The two squares come to `main` from two senders, and neither wrote
because of the other, so either may be first. Both outputs are right runs of this program. If
the order matters to whoever reads them, the program was wrong on the day it printed 9 and 16,
and on every day since. The command ends with status 1 when two answers differ, so a script can
ask it too.

What to do about it depends on what was meant. If it was the total, add them up:

<!-- file docs/book/code/processes/summed.oro -->
```oro
use io

// a worker squares its number and tells whoever asked
fn worker(n ∈ 0..99, to ∈ Address(Int)) () { send(to, n * n) }

export fn main() () receive Int {
    ignore(start(worker(3, self)))
    ignore(start(worker(4, self)))
    sum = loop k = 0, s = 0 {
        k >= 2 -> s
        else -> { n = receive { n -> n }; again(k + 1, s + n) }
    }
    ignore(io.print_int(sum))
}
```

<!-- orders go docs/book/code/processes/summed.oro 30 -->
```
summed.oro: one answer in 30 orders
```

**One answer in thirty orders proves nothing.** Thirty were drawn from a set that may hold
millions, and the one bad run need not be among them. Edsger Dijkstra said it of all testing in
his Turing lecture of 1972: a test can show that a bug is there, and can never show that none
is. Two answers are a proof: there they are, each with a number to see it again. That `summed`
has one answer in *every* run is known the other way, by an argument. The two squares arrive
in some order, and 9 + 16 is 16 + 9.

**The room has two answers.** Ask the same of the chat room of §26.11:

<!-- orders go docs/book/code/processes/room.oro 30 -->
```
room.oro: 2 answers in 30 orders
      15  without -order
      15  -order=1
they differ first in line 1:
  without -order   1 hello
  -order=1         2 hello
```

§26.11 printed "1 hello" above "2 hello", and an earlier state of this chapter said that every
run of its programs prints the same. The room does not, and the six laws say why. The room
tells member 1 and then member 2. From there each line goes through its own member and its own
screen to `main`: two senders to `main`, neither of which wrote because of the other. For a
chat room that is as it should be, since nobody was promised to see a line before their
neighbour does. But the output shown there is one run of two, and it was written by someone
who knew the laws and had applied the habit above to every other program. A tool that asks for
the other runs is for exactly that.

**A program that leans on time has more.** The meaning has no clock: a step may take any time.
So among the runs of `late.oro` there is one where a quick server is slow and `c`, with all its
patience, is told `'late`; and among those of `beats.oro` one where the stop is due before the
first beat.
`-orders` draws such runs, and finds several answers for each. They are not faults of those
programs. They are what the programs do on a machine that does not keep up, and a time limit
never promised more than that. A program whose *rightness* must not depend on the machine uses
times in rising order, as `by-due.oro` does, and that one has a single answer:

<!-- orders go docs/book/code/processes/by-due.oro 30 -->
```
by-due.oro: one answer in 30 orders
```

## 26.13 What is not here

- **No shared memory, no lock, no thread.** A program cannot ask for them. How processes are
  run is the target's business: today a program of processes is one loop that gives each
  message to the process it is for, on every target. A consequence worth knowing: a step that
  takes long holds everyone else up meanwhile.
- **No stopping another process.** A process ends by finishing or failing. One that must stop
  when another does watches it.
- **No comparing two addresses.** `a == b` on addresses is not built.
- **No taking a message by who sent it.** A `receive` matches on what a message is. To know
  the sender, put an address in the message.
- **No `sleep`, and no taking back a message for later.** A wait is a message to oneself. One
  that is no longer wanted comes anyway: give it a number, and let who takes it look at the
  number.
- **No date, no zone, no time written out.** `time.unix()` is a number of milliseconds, and a
  calendar is an algebra of its own, waiting for a program.
- **No function kept on windows** after the call that was given it, so nothing sends from
  outside there. Messages for later are on every target.
- **No limit on waiting messages** that a program can state, and no way to ask how many wait.
- **No report yet of a message no arm takes**, of a process nobody watches, or of two
  processes that each wait for the other. The first two are quiet mistakes; the third is
  found when it happens, by the failure of §26.6.
- **No step that goes on for ever, and no proof that a whole process ends.** A step is proven
  to end or the program is refused (§26.9). A process that sends itself a message in every round
  is accepted and may never stop: each of its steps ends.
- **Not on the plain JVM**: a program of processes is checked there and not built.
- **Go's own goroutines and channels** are Go's, and [chapter 23](23-targets.md) has them. A
  program that uses them runs on Go alone; a program of this chapter runs everywhere.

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
- `send(a, m, ms)` sends for later, and `time.after(ms, a, m)` is the same. No sooner than asked.
  Of two for later to one process, the one due first arrives first; between one for later and one
  for now nothing is promised.
- To wait is to send oneself a message and receive it, so a process that waits still hears. A
  thing that may come too late is raced against a message to oneself.
- `time.now()` is for how long, on a clock that only goes on; `time.unix()` is for what day, on
  the clock on the wall. The compiler knows a reading's range and nothing more.
- A function the host keeps is outside every process. It can `send(a, m)`, and do nothing else
  of this chapter. A program that has one is open, and is never told that nothing can happen.
- A process's state is its own, so its loop's invariant is proven as any loop's, and a message
  is an input known by its set.
- A step, the work between two `receive`s, is proven to end, or the program is refused. Long
  work counts its trips, or is cut into steps by messages to `self`.
- Order is kept between two processes, and a message cannot overtake what caused it. Between
  senders that have nothing to do with each other nothing is said: ask of every program whether
  its answer depends on who was first.
- `oro run -orders=30` runs a program in thirty of its orders and says when two answers differ;
  `-order=N` shows one of them again. Two answers prove a race. One answer proves nothing.

## Not built yet, and the decisions

The specification is [spec/processes.md](../spec/processes.md), and the research behind the
surface is [messages-research.md](../messages-research.md) and
[concurrency-research.md](../concurrency-research.md). The decisions: what a process is and
what a death loses
([0270](../decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md)); the
clause on the header
([0272](../decisions/0272-what-a-process-takes-is-said-on-its-arrow.md)); `watch`
([0273](../decisions/0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md)); what
`start` is given, and the supervisor as a definition
([0276](../decisions/0276-a-process-is-begun-with-a-computation-and-a-supervisor-is-a-definition.md));
a message for later
([0286](../decisions/0286-a-message-may-be-sent-for-later.md)), which of two arrives first
([0303](../decisions/0303-of-two-messages-for-later-the-one-due-first-arrives-first.md)), and one from outside
([0287](../decisions/0287-the-outside-is-a-sender.md)); what may be
shared
([0267](../decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md));
`remove`
([0279](../decisions/0279-a-key-is-removed-by-writing-that-it-is-absent.md),
[0288](../decisions/0288-a-key-is-removed-by-a-function-that-is-lent-the-map.md)); a run in another
order ([0301](../decisions/0301-several-processors-give-one-processors-run.md), built and held to a
second judge in [orders-2026-12-26](../../gauntlet/results/orders-2026-12-26.md), which also says
which orders are drawn and which are not). How it is built,
and what was measured, is in
[processes-2026-12-24](../../gauntlet/results/processes-2026-12-24.md).

Not built: the reports of §26.13, equality of addresses, the catch of a host's own failure
(which ends the program), and the plain JVM. Findings 360 to 362 in the
[index](README.md) are this chapter's, all three mended; 361 is the refusal of §26.9. Findings
369 to 371 are §26.8's, all three mended: a process whose one message is `()`, which is
`wake.oro` now, and two refusals of a function the host keeps that said less than they could.
A number past the word in a message is
[bigmessages-2026-12-25](../../gauntlet/results/bigmessages-2026-12-25.md).

The history: the final report of the U.S.–Canada Power System Outage Task Force (April 2004)
for the blackout, and K. Poulsen, "Tracking the blackout bug", SecurityFocus, April 2004, where
the program's maker says what the spoiled data did to it; C. Hewitt, P. Bishop and R. Steiger, "A Universal Modular ACTOR Formalism for
Artificial Intelligence", IJCAI 1973; J. Armstrong, "A History of Erlang", HOPL III, 2007;
C. A. R. Hoare, "Communicating Sequential Processes", *Communications of the ACM* 21(8), 1978,
§6.1; M. D. McIlroy's note on the sieve, at cs.dartmouth.edu/~doug/sieve. For the order of causes: L. Lamport, "Time, Clocks, and the Ordering of Events in a
Distributed System", *Communications of the ACM* 21(7), 1978; that it is a law of this
language is hamza's decision of 2026-12-25, and the specification's §4 is to gain it. For the leap second:
J. Graham-Cumming, "How and why the leap second affected Cloudflare DNS", Cloudflare's blog,
1 January 2017, and R. Cox, "Proposal: Monotonic Elapsed Time Measurements in Go" (design
12914, January 2017), built in Go 1.9. Erlang's ports are in its reference manual, under
`open_port`. The limit of `setTimeout` is in MDN's page for it.

---

Next: [chapter 27](27-whole.md), a whole program, read line by line.

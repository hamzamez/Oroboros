# 62. Time

A process waits for a message, and so far every message was sent at once ([chapter 61](processes.md)).
This chapter adds the clock: a message for later, waiting, a question that may never be answered,
what time it is, and a message that comes from outside the program.

The examples are in [code/processes/](code/processes/). `go run docs/book/check.go docs/book/time.md` re-runs every block.

## 62.1 A message for later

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
    receive { () -> io.print_line("up") }
}
```

<!-- run go docs/book/code/processes/wake.oro -->
```
up
```

## 62.2 By their times, not by their order

<!-- file docs/book/code/processes/in-order.oro -->
```oro
use io

export fn main() () receive String {
    send(self, "third", 300)
    send(self, "second", 100)
    send(self, "first")
    loop n = 0 {
        n >= 3 -> ()
        else -> { receive { s -> io.print_line(s) }; again(n + 1) }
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
[§61.2](processes.md#a-process-and-its-messages) said that two messages from one process to another arrive in the order they were sent:
that is a rule about messages sent for *now*. A message for later is on its way by itself, and
comes when its time has come.

What is promised of it is one rule. A message for later is *due* at the moment it was sent plus
its milliseconds. **Of two messages for later to the same process, the one due first arrives
first**, however late both are. Of two due at the same moment, the one asked for first arrives
first. And `send(a, m, 0)` is `send(a, m)`: no time at all is now.

Two things are not promised, and the program above leans on both of them.

Nothing is said between a message for later and one for now. "first" was sent for now, and on
any machine it will usually be there before a message a tenth of a second away. No rule says it
must be. The same program can be run so that it is not, and [§63.4](process-proofs.md#one-meaning-many-runs) says what this flag asks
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
        else -> { receive { s -> io.print_line(s) }; again(n + 1) }
    }
}
```

<!-- run go docs/book/code/processes/by-due.oro -->
```
first
second
third
```

## 62.3 To wait is to send yourself a message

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
    loop n = 0 { n >= 4 -> (); else -> { receive { line -> io.print_line(line) }; again(n + 1) } }
    m = start(metronome(1000, self))
    send(m, 'stop, 500)
    loop n = 0 { n >= 3 -> (); else -> { receive { line -> io.print_line(line) }; again(n + 1) } }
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
  waiting. But a message is on its way, and [§61.6](processes.md#a-death-touches-no-one-else)'s failure is said only where none is. The
  program waits for it.
- **The library has no `sleep(ms)`, and could not have one that every process may call.** The
  message that ends the wait has to be in the process's own set, so the wait is written in the
  process, with its own name for it.

Nothing that is proven of a program depends on its times. The proofs of [§63.1](process-proofs.md#what-is-proven) hold if every
message for later comes a year late.

## 62.4 The question that may never be answered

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
        else -> { receive { line -> io.print_line(line) }; again(n + 1) }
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
machine that keeps up. [§63.4](process-proofs.md#one-meaning-many-runs) comes back to what that is worth.

## 62.5 What time it is, and how long it took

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
    io.print_line(if since(t) >= 50 { "at least 50" } else { "less than 50" })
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

## 62.6 A message from outside

Everything so far was sent by a process. But a program does not live among processes only. A
press of a button, a timer of the host's, a goroutine that finishes: each of these is a
function the program gave its host ([chapter 64](targets.md)), which the host calls when it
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
            'rang(n) -> { io.print_int(n); again() }
            'closed  -> io.print_line("closed")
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
- **What crosses is what may cross between processes** ([§61.3](processes.md#what-may-be-sent)): the message is in the set of
  the address, and a `var` stays where it is.
- **Order is promised for one call only.** Two messages that one call of the function sends
  to one process arrive in the order they were sent. Between them and anything else, nothing
  is said.

A goroutine's answer is the same thing. [Chapter 64](targets.md) started goroutines with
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
        n >= 3 -> io.print_int(sum)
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
program that printed each as it came would be one of [§63.4](process-proofs.md#one-meaning-many-runs)'s, with more than one right
output.

## 62.7 A program that is open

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
    receive { 'rang -> io.print_line("rang") }
    receive { 'closed -> io.print_line("closed") }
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
[chapter 64](targets.md)'s pages, where the listeners wrote a cell they were lent: here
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

## What to remember

- `send(a, m, ms)` sends for later, and `time.after(ms, a, m)` is the same. No sooner than asked.
  Of two for later to one process, the one due first arrives first; between one for later and one
  for now nothing is promised.
- To wait is to send oneself a message and receive it, so a process that waits still hears. A
  thing that may come too late is raced against a message to oneself.
- `time.now()` is for how long, on a clock that only goes on; `time.unix()` is for what day, on
  the clock on the wall. The compiler knows a reading's range and nothing more.
- A function the host keeps is outside every process. It can `send(a, m)`, and do nothing else
  of this chapter. A program that has one is open, and is never told that nothing can happen.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#processes).

Next: [chapter 63](process-proofs.md), What is proven of processes.

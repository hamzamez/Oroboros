# 60. Two programs of processes

Part 1 ended with two whole programs read line by line. This part ends the same way. The first
program here is the oldest demonstration there is of what a process is for. The second is a chat
room in sixty lines, read a function at a time, and then run in thirty orders, where it turns out
to have two answers.

The examples are in [code/processes/](code/processes/). `go run docs/book/check.go docs/book/process-programs.md`
re-runs every block.

## 60.1 One process for each prime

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
            'prime(p) -> { io.print_int(p); again() }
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

**A process may start another of itself.** [Chapter 9](loop.md) said a function may not
call itself, and that still holds: `start(sieve(out))` does not call `sieve`. It writes down a
call that a new process will make. Nothing is waiting for it to return, so nothing piles up.
And nowhere does the program say how many processes there are. There is one for each prime
below 50, fifteen of them, because fifteen were needed.

`'end` walks down the line when the numbers are finished: each worker hands it to the next and
ends, and the last one, who never got a number, tells `main` `'done`.

It is not a fast way to find primes. [Chapter 14](tables.md)'s table is, and
[chapter 52](induction.md) proved it. It is here because it is the clearest picture there
is of what a process is for: each one knows one thing and does one thing, and the program is
how they are joined.

## 60.2 A room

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
    loop i = 0 { i == 2 -> (); else -> { receive { 'saw(k, text) -> io.print_line(int.decimal(k) ++ " " ++ text) }; again(i + 1) } }
    send(a, 'quit)
    send(b, 'typed("anyone?"))
    receive { 'saw(k, text) -> io.print_line(int.decimal(k) ++ " " ++ text) }
}
```

<!-- run go docs/book/code/processes/room.oro -->
```
1 hello
2 hello
2 anyone?
```

## 60.3 The room's messages

<!-- part docs/book/code/processes/room.oro -->
```oro
set ToScreen = 'here(Address(ToMember)) ∪ 'line(String) ∪ 'full
set ToMember = 'heard(String) ∪ 'typed(String) ∪ 'quit
set ToRoom   = 'join(Address(ToScreen)) ∪ 'say(String) ∪ 'left(0..999)
set ToMain   = 'at(0..9, Address(ToMember)) ∪ 'saw(0..9, String)
```

Four sets: one for each kind of process, and one for `main`. Read them as the program's table of
who may be told what. A screen may be told where its member is, a line to show, or that the room
is full. A member may be told what it heard, what its person typed, or to quit. The room may be
told that a screen wants to join, that something was said, or that member number k has left. And
`main` is told where a member is and what a screen saw. `Address(ToMember)` inside `ToScreen` is
an address as data: it can be sent like a number, and whoever holds it can send there.

There are four sets of messages and each says who may be told what. A member cannot be sent
`'join`; a screen cannot be sent `'say`. The compiler checked every `send` in the file against
them, and the ranges inside them: `'left(me)` owes `0 <= me <= 999`, which `member`'s header
gives.

## 60.4 A member

<!-- part docs/book/code/processes/room.oro -->
```oro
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
```

The room starts a member with three things: its number, its screen's address and the room's own.
The member's first line tells its screen where it is. `self` is its own address, and from then on
the screen can send it what its person types.

Then it is a loop with no variable, because a member holds nothing that changes. Three messages,
three arms. What it heard goes to its screen. What was typed goes to the room. `'quit` tells the
room that it has left, and that arm has no `again()`: the loop ends, the function ends, and the
process with it.

## 60.5 The room itself

<!-- part docs/book/code/processes/room.oro -->
```oro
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
```

The room is the only process that remembers anything: `members`, a map from a member's number to
its address, and `next`, the number the next member will get.

- **`'join`.** Where there is no number left, or no room in the map, the screen is told `'full`.
  Otherwise a member is started and its address stored under `next`. The test is there for the
  compiler as much as for the reader: `member`'s header takes a number of 0..999, and a store in a
  map needs room for one more.
- **`'say`.** The inner loop walks the numbers 0 to `next` − 1 and looks each up. A member who has
  left is `'none`, and is passed over. Every other is sent what was said, the one who said it
  included.
- **`'left`.** The number is taken out of the map.

Joining, saying and leaving are messages to one process, so they happen one at a time, in some
order, and the map is never half changed.

## 60.6 A screen, and `main`

<!-- part docs/book/code/processes/room.oro -->
```oro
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
    loop i = 0 { i == 2 -> (); else -> { receive { 'saw(k, text) -> io.print_line(int.decimal(k) ++ " " ++ text) }; again(i + 1) } }
    send(a, 'quit)
    send(b, 'typed("anyone?"))
    receive { 'saw(k, text) -> io.print_line(int.decimal(k) ++ " " ++ text) }
}
```

Follow one line of text. `main` tells member `a` that its person typed "hello". The member
tells the room `'say("hello")`. The room walks its map and sends `'heard("hello")` to every
member. Each member tells its screen `'line("hello")`, and each screen tells `main`, which
prints the screen's number and the text. Then `a` quits, `b` types, and only screen 2 shows
it.

## 60.7 What each process holds

Now look at what each process holds, because that is the design.

- **The room** holds `members`, a map from a number to an address
  ([chapter 21](maps.md)), in a `var`. No other process can see it. Joining and leaving are
  messages to the room, so they happen one at a time, in some order, and the map is never
  half changed. `remove(members, k)` takes a key out; `len(members) >= 1000` is the map's
  promise of room, said where it is needed.
- **A member** holds three addresses and no data. If one crashed, the room would lose nothing
  but that member.
- **A screen** holds its number.

And what happens to a message for a member who has left? `'left(k)` removes the address from
the map, so the room stops sending. If a `'heard` was already on its way, it reaches a process
that has ended and is dropped. Nothing waits, nothing fails, and no lock was taken anywhere in
the sixty lines.

## 60.8 In thirty orders

The output above was printed by one run. [Chapter 59](process-proofs.md) said to ask of every program
whether its answer depends on who was first, so ask:

<!-- orders go docs/book/code/processes/room.oro 30 -->
```
room.oro: 2 answers in 30 orders
      15  without -order
      15  -order=1
they differ first in line 1:
  without -order   1 hello
  -order=1         2 hello
```

Two answers. The room sent `'heard("hello")` to member 1 and then to member 2. Each member told
its screen, and each screen told `main`: two chains of messages that have nothing to do with each
other. Order is kept between two processes, and nothing is said of which chain reaches `main`
first. Fifteen of the thirty runs print screen 2's line before screen 1's.

The room is not wrong. Both screens show the line, which is all a chat room promises. What
depended on who was first is `main`, which printed each report as it came and so made a
promise about their order that nobody keeps. Take both reports before printing either:

<!-- part docs/book/code/processes/room-in-order.oro -->
```oro
    (k1, t1) = receive { 'saw(k, text) -> (k, text) }     // the two screens report in either order,
    (k2, t2) = receive { 'saw(k, text) -> (k, text) }     // so both are taken before either is printed
    if k1 < k2 { show(k1, t1); show(k2, t2) } else { show(k2, t2); show(k1, t1) }
```

<!-- run go docs/book/code/processes/room-in-order.oro -->
```
1 hello
2 hello
2 anyone?
```

<!-- orders go docs/book/code/processes/room-in-order.oro 30 -->
```
room-in-order.oro: one answer in 30 orders
```

One answer in thirty orders proves nothing by itself. The argument does: the two reports are
taken in whatever order they come, and printed by their screens' numbers. The third line was never
in question, since by then member 1 has quit and one screen is left.

This book printed the first version's output for a long time without asking. The question costs
one flag.

## What to remember

- **A process may start another of itself**, and a program need not say how many processes there
  are.
- **Each process holds what is its own**, and the sets of messages say who may be told what.
- **Run a program of processes in many orders before believing its output.** Where two answers
  come, find the process that made a promise about an order nobody keeps.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#processes).

Next: Part 5, Larger designs, which begins with [chapter 61](every-set.md).

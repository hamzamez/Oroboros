# 63. What is proven of processes

The last two chapters ran processes. This one asks what is known of them before they run: what the
compiler proves of a process, two programs made of many, and what it means that a program of
processes has one meaning and many runs.

The examples are in [code/processes/](code/processes/). `go run docs/book/check.go docs/book/process-proofs.md` re-runs every block.

## 63.1 What is proven

Everything [chapters 44](claims.md) to [52](induction.md) said about proof holds inside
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
    receive { n -> io.print_int(n) }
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
invariant, exactly [chapter 44](claims.md)'s:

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
    receive { n -> io.print_int(n) }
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

The alarm program of [§61.1](processes.md#two-who-write-one-number) finished in exactly that state. The data its two writers had spoiled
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
    receive { n -> io.print_int(n) }
}
```

<!-- gen go docs/book/code/processes/no-end.oro -->
```
oro: walker, line 9: a process has a step that is not proven to end, and every other process waits for it (spec/processes.md §9). Give the loop a bound it counts to, `i >= n` and not `i == n`, or take a message in each round
```

`main` sends 4, and from 4 the walker arrives. But `'walk(0..99)` lets anybody send 3, and from 3
it visits every odd place, comes round to 3 and goes on for ever. There are two loops. The
outer one takes a message in each round, which is all that is asked of it. The inner one is the
step, and nothing says it ends.

In a function that is no process, a loop not proven to end is a note and no refusal
([chapter 9](loop.md)): whoever called it waits, and that is their affair. Here everyone
waits, the ones who never heard of the walker included.

The refusal offers two repairs. The first is [chapter 9](loop.md)'s answer to the loop nobody can prove:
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
    receive { n -> io.print_int(n) }
    receive { n -> io.print_int(n) }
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
    receive { 'at(n) -> io.print_int(n) }
    send(w, 'walk(3))
    send(w, 'stop)
    receive { 'ended(_) -> io.print_line("stopped on its way") }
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

## 63.2 One process for each prime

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

## 63.3 A room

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

Follow one line of text. `main` tells member `a` that its person typed "hello". The member
tells the room `'say("hello")`. The room walks its map and sends `'heard("hello")` to every
member. Each member tells its screen `'line("hello")`, and each screen tells `main`, which
prints the screen's number and the text. Then `a` quits, `b` types, and only screen 2 shows
it.

Now look at what each process holds, because that is the design.

- **The room** holds `members`, a map from a number to an address
  ([chapter 21](maps.md)), in a `var`. No other process can see it. Joining and leaving are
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

## 63.4 One meaning, many runs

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
    loop k = 0 { k >= 2 -> (); else -> { receive { n -> io.print_int(n) }; again(k + 1) } }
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
- **A message for later is on its way by itself** ([chapter 62](time.md)). Of two for later the one due first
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
    io.print_int(sum)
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

**The room has two answers.** Ask the same of the chat room of [§63.3](#a-room):

<!-- orders go docs/book/code/processes/room.oro 30 -->
```
room.oro: 2 answers in 30 orders
      15  without -order
      15  -order=1
they differ first in line 1:
  without -order   1 hello
  -order=1         2 hello
```

[§63.3](#a-room) printed "1 hello" above "2 hello", and an earlier state of this chapter said that every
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

## What to remember

- A process's state is its own, so its loop's invariant is proven as any loop's, and a message
  is an input known by its set.
- A step, the work between two `receive`s, is proven to end, or the program is refused. Long
  work counts its trips, or is cut into steps by messages to `self`.
- Order is kept between two processes, and a message cannot overtake what caused it. Between
  senders that have nothing to do with each other nothing is said: ask of every program whether
  its answer depends on who was first.
- `oro run -orders=30` runs a program in thirty of its orders and says when two answers differ;
  `-order=N` shows one of them again. Two answers prove a race. One answer proves nothing.

---

What is not built yet, and the decisions behind this chapter, are in [What is not built](not-built.md#processes).

Next: Part 5, Hosts and targets, which begins with [chapter 64](targets.md).

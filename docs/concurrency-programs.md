# Three concurrent programs, on paper

*2026-12-23, the plan's third item, asked for by [ADR 0270](decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md): "on paper before the pass: a chat, a supervised pipeline, an overloaded server". Nothing here compiles today. What is agreed is ADR 0270's; what a program was found to need and is not agreed is in §4.*

The surface used is the agreed one: `start`, `send`, `receive`; the set a process takes said in its header, `receive M`, and `self` its address ([ADR 0272](decisions/0272-what-a-process-takes-is-said-on-its-arrow.md)); an address in a message. No size, no time, no thread is written.

## 1. A chat

A room, and a process for each member. Whoever wants to join gives the address of its screen. A member's death is told to the room, and the others go on.

```oro
set ToScreen = 'here(Address(ToMember)) ∪ 'line(String) ∪ 'full
set ToMember = 'heard(String) ∪ 'typed(String)
set ToRoom   = 'join(Address(ToScreen)) ∪ 'say(0..999, String) ∪ 'left(0..999)

fn member(me ∈ 0..999, screen ∈ Address(ToScreen), room ∈ Address(ToRoom)) () receive ToMember {
    send(screen, 'here(self))                 // where what is typed is to be sent
    loop {
        receive {
            'heard(text) -> { send(screen, 'line(text)); again() }
            'typed(text) -> { send(room, 'say(me, text)); again() }
        }
    }
}

fn room() () receive ToRoom {
    var members := map(1000)                  // who is here, by the number the room gave each
    var next := 0
    loop {
        receive {
            'join(screen) -> {
                if next > 999 { send(screen, 'full) }
                else {
                    members[next] := start(member(next, screen, self), via(self, 'left(next)))
                    next := next + 1
                }
                again()
            }
            'say(from, text) -> {
                ks = keys(members)
                loop i = 0 { i >= len(ks) -> (); else -> { case members[ks[i]] { 'some(m) -> send(m, 'heard(text)); 'none -> () }; again(i + 1) } }
                again()
            }
            'left(k) -> { delete(members, k); again() }
        }
    }
}
```

**What it shows.**
- *Each header says what its process hears*, and it is all that who sends to it has to read. `self` is an address of ToMember in one and of ToRoom in the other.
- *An address in a message, both ways*: a screen's goes to the room, a member's to its screen. No set here names itself; two processes of one kind that introduce themselves to each other would need it.
- *The room numbers its members.* Nothing compares two addresses and none is a key of a map, so an address needs no equality. Erlang programs compare process names all the time; this one does not have to.
- *A claim that holds at every moment*: each key of `members` is below `next`. It is the room's loop's invariant, proven of the room alone.
- *One order for all*: every member hears the lines in the order the room took them, since the messages from one process to another stay in order.

## 2. A supervised pipeline

The numbers of a file's lines are summed by several workers; a line that is no number kills the worker that has it.

```oro
set ToBoss   = 'ready(0..7) ∪ 'sum(0..7, Int) ∪ 'died(0..7)
set ToWorker = 'job(String) ∪ 'stop

fn worker(me ∈ 0..7, boss ∈ Address(ToBoss)) () receive ToWorker {
    send(boss, 'ready(me))
    loop {
        receive {
            'job(line) -> { send(boss, 'sum(me, expect(parse_int(line)))); again() }   // no number: the worker dies here
            'stop -> ()
        }
    }
}

fn total(lines ∈ Array(String), to ∈ Address((Int, Nat))) () receive ToBoss {
    …                                          // starts 8 workers, start(worker(k, self), via(self, 'died(k)))
    loop given = 0, done = 0, sum = 0, bad = 0 {
        done >= len(lines) -> send(to, (sum, bad))
        else -> receive {
            'ready(k)  -> …                    // the next line is given to k
            'sum(k, x) -> …                    // one more done, and the next line to k
            'died(k)   -> …                    // one more done, one more bad, and k started again
        }
    }
}
```

**What it shows.**
- **What must not be lost is held by one who does not die of it.** The first form gave each worker many lines at once. A bad line then lost the good ones that waited behind it, which the rule allows, and the sum was wrong with nothing said. Here the boss gives one line at a time, so it knows
  what a death took with it: one line, which it counts. The rule of ADR 0270 item 3 decides the shape of the program, as it should.
- **There is one answer**, `(sum, bad)`, whichever worker takes which line, since + commutes. This is what `oro check` is to say.
- *It ends*, and the proof is a count: each message either raises `done` or hands out a line, and there are finitely many of both.

## 3. A server given more than it can do

```oro
set ToFront = 'ask(String, Reply(Answer)) ∪ 'done
set Answer  = 'page(String) ∪ 'busy

fn front(workers ∈ Array(Address(ToWorker))) () receive ToFront {
    loop at_work = 0, turn = 0 {
        else -> receive {
            'ask(path, from) ->
                if at_work >= 200 { send(from, 'busy); again(at_work, turn) }
                else { send(workers[turn], 'work(path, from)); again(at_work + 1, (turn + 1) % len(workers)) }
            'done -> again(at_work - 1, turn)
        }
    }
}
```

**What it shows.**
- *The limit is the program's and says what it means*: 200 pages at work at once, and one more is told so. It is no size of an inbox.
- *`'busy` is a courtesy*, and safety does not rest on it. If the front itself is overrun, its inbox passes its share of memory and it dies, with those who waited; its supervisor starts it again.
- **`at_work - 1` is not proven to stay above 0.** It is so only if each `'done` follows an `'ask`, which is a claim of two processes and not of one. A worker that dies sends no `'done` either, and the count then never comes down. So the count is wrong as written. The form that works holds the
  jobs by number, as the pipeline's boss does, and a worker's death gives back its jobs. The pipeline's lesson again.

## 4. What the programs ask for that is not agreed

1. **How an answer comes back: a message, as in Erlang.** `total` is given an address to send its answer to, and is started. Nothing new is needed.

   ```oro
   fn total(lines ∈ Array(String), to ∈ Address((Int, Nat))) () receive ToBoss { …; send(to, (sum, bad)) }

   start(total(lines, via(self, 'counted(_))))      // in the room, which goes on serving
   'counted(sum, bad) -> …                          // and has the answer when it comes
   ```

   `via` says how the answer is named where it is heard, so `total` knows nothing of the room. A program's `main` receives as any process does. To wait on the spot, a `receive` of that one message: the others stay in their order. *Rejected here* (hamza, 2026-12-23: "this is just programming patterns, shouldn't need a new keyword"): `run(f(x))`, a process
   run to its end and its answer given. It would keep an answer out of the set of who asks, which is what typed actors add an operation for (Akka's `ask`; an extension of Fowler, Lindley and Wadler's calculus). It returns when a program's set is crowded with answers it does not mean, or a library has to ask on its caller's behalf.
   **What follows, to be agreed**: `call` goes too, being the same thing, and with it the rule that who waits for a dead process dies. An answer that may not come is waited for as in the world, with the clock's message beside it.
2. **What `start` is given.** `start(member(next, who))`: a call that is not made here, and is what the process does. It is a form of the language, as Go's `go f(x)` is, and its arguments are computed by who starts it.
3. **What is said of a death.** `start(p, via(self, 'left(next)))`: the message to be sent when p dies. Where the reason is wanted, `_` is where it goes, `via(self, 'died(next, _))`. It is data, a constructor and the values it was given (Reynolds, 1972), so nothing is stored but them.
4. **A message to a dead process** is dropped, and whoever has to know has asked to be told. This follows from ADR 0270 and is said nowhere.

Agreed since the first form of this page: the clause `receive M` and `self` ([ADR 0272](decisions/0272-what-a-process-takes-is-said-on-its-arrow.md)), and a constructor of several values ([ADR 0271](decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)).

Nothing here needs a size, a time, a way to stop another process, or a comparison of addresses.

## 5. What is next

Written by hand in Go and in Erlang, the same three, for the measurements of the plan's fourth item.

# Three concurrent programs, on paper

*2026-12-23, the plan's third item, asked for by [ADR 0270](decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md): "on paper before the pass: a chat, a supervised pipeline, an overloaded server". Nothing here compiles today. What is agreed is ADR 0270's; what a program was found to need and is not agreed is in §4.*

The surface used is the agreed one: `start`, `send`, `receive`, an inbox as a parameter, an address in a message, `call` from the library. No size, no time, no thread is written.

## 1. A chat

A room, and a process for each member. A member's death is told to the room, and the others go on.

```oro
set ToMember = 'heard(String) ∪ 'typed(String) ∪ 'full
set ToRoom   = 'join(Address(ToMember)) ∪ 'say(0..999, String) ∪ 'left(0..999)

fn room(in ∈ Inbox(ToRoom)) () {
    var members := map(1000)                  // who is here, by the number the room gave each
    var next := 0
    loop {
        receive in {
            'join(who) -> {
                if next > 999 { send(who, 'full) }
                else {
                    start(member(next, who, address(in)), via(address(in), 'left(next)))
                    members[next] := who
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
- *Two sets that name each other through an address.* Here the circle is short, `ToRoom` holds an address of `ToMember`; a member that asks the room something needs the other direction.
- *The room numbers its members.* Nothing compares two addresses and none is a key of a map, so an address needs no equality. Erlang programs compare process names all the time; this one does not have to.
- *A claim that holds at every moment*: each key of `members` is below `next`. It is the room's loop's invariant, proven of the room alone.
- *One order for all*: every member hears the lines in the order the room took them, since the messages from one process to another stay in order.

## 2. A supervised pipeline

The numbers of a file's lines are summed by several workers; a line that is no number kills the worker that has it.

```oro
set ToBoss   = 'ready(0..7) ∪ 'sum(0..7, Int) ∪ 'died(0..7)
set ToWorker = 'job(String) ∪ 'stop

fn worker(in ∈ Inbox(ToWorker), me ∈ 0..7, boss ∈ Address(ToBoss)) () {
    send(boss, 'ready(me))
    loop {
        receive in {
            'job(line) -> { send(boss, 'sum(me, expect(parse_int(line)))); again() }   // no number: the worker dies here
            'stop -> ()
        }
    }
}

fn total(lines ∈ Array(String), in ∈ Inbox(ToBoss)) (sum ∈ Int, bad ∈ Nat) {
    …                                          // starts 8 workers, each with via(address(in), 'died(k))
    loop given = 0, done = 0, sum = 0, bad = 0 {
        done >= len(lines) -> (sum, bad)
        else -> receive in {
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

fn front(in ∈ Inbox(ToFront), workers ∈ Array(Address(ToWorker))) () {
    loop at_work = 0, turn = 0 {
        else -> receive in {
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

1. **`via` with part of a message given.** `via(c, 'left)` puts what arrives under a constructor. Every program here needs to say *which* one died: `via(c, 'left(next))`. It is still data, a constructor and the values it was given (Reynolds, 1972), so nothing is stored but them. In the
   programs, what the death itself says, its reason, is dropped.
2. **Its own address**, `address(in)`, of the inbox a process was given.
3. **A constructor of several values**, `'say(0..999, String)`: the pair is built ([payloadparts](../gauntlet/results/payloadparts-2026-12-23.md)), and these are its second parentheses left out: built, `'say(a, b)` = `'say((a, b))` ([ADR 0271](decisions/0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md)), to be confirmed.
4. **How a process's other parameters are given**: `start(member(next, who, …), …)`. A function applied to all but its inbox is no value of the language, so `start` has to be read as a form, its call written without the inbox, or the parameters go in a first message. The first is
   shorter; it is what `go f(x)` is in Go.
5. **An address of a dead process.** A message sent to one is dropped, and whoever has to know has asked to be told. This follows from ADR 0270 and is said nowhere.

Nothing here needs a size, a time, a way to stop another process, or a comparison of addresses.

## 5. What is next

Written by hand in Go and in Erlang, the same three, for the measurements of the plan's fourth item.

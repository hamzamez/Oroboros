# Three concurrent programs, on paper

*2026-12-23, asked for by [ADR 0270](decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md). Nothing here compiles today. This is the second form, at hamza's asking: "only using these 3, receive, send and start, start return the address of the process it started. that is it". The first form had also a `call`, a `via`, a message for a death, and was longer; the two programs it had wrong are §2 and §3.*

`start(f(x))` begins a process that does f(x), and answers its address. `send(a, m)` sends m to a. `receive { … }` takes the process's next message, whose set its header says, `receive M` ([ADR 0272](decisions/0272-what-a-process-takes-is-said-on-its-arrow.md)). `self` is the process's own address. `watch(a, m)` has the process that calls it receive m when the process of a ends, at once if it has; m is a message, or a constructor given how it ended, `set Ending = 'finished ∪ 'crashed` ([ADR 0273](decisions/0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md)). §1 needs no `watch`; §2 and §3 were first written without it.

## 1. A chat

```oro
set ToScreen = 'here(Address(ToMember)) ∪ 'line(String) ∪ 'full
set ToMember = 'heard(String) ∪ 'typed(String) ∪ 'quit
set ToRoom   = 'join(Address(ToScreen)) ∪ 'say(String) ∪ 'left(0..999)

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
                if next > 999 { send(screen, 'full); again(next) }
                else { members[next] := start(member(next, screen, self)); again(next + 1) }
            'say(text) -> {
                ks = keys(members)
                loop i = 0 { i >= len(ks) -> (); else -> { case members[ks[i]] { 'some(m) -> send(m, 'heard(text)); 'none -> () }; again(i + 1) } }
                again(next)
            }
            'left(k) -> { delete(members, k); again(next) }
        }
    }
}
```

- **The three words are enough.** A member that dies without a word is still in the room's map; what is sent to it is dropped, and the others go on. What is lost is its place among the thousand.
- *One order for all*: every member hears the lines in the order the room took them.
- *A claim that holds at every moment*: each key of `members` is below `next`, an invariant of the room's loop, proven of the room alone.

## 2. A pipeline

The numbers of a file's lines, summed by eight workers. **The workers ask for work**, each giving its address.

```oro
set ToBoss   = 'ready(Address(ToWorker)) ∪ 'sum(Int) ∪ 'ended(Ending)
set ToWorker = 'job(String) ∪ 'stop
set Report   = 'counted(Int, Nat)

fn worker(boss ∈ Address(ToBoss)) () receive ToWorker {
    watch(boss, 'stop)                        // no boss, no work
    loop {
        send(boss, 'ready(self))
        receive {
            'job(line) -> { case parse_int(line) { 'some(x) -> send(boss, 'sum(x)); 'none -> () }; again() }
            'stop      -> ()
        }
    }
}

fn total(lines ∈ Array(String), to ∈ Address(Report)) () receive ToBoss {
    loop i = 0 { i < 8 -> { watch(start(worker(self)), 'ended); again(i + 1) }; else -> () }
    loop given = 0, summed = 0, at_work = 8, sum = 0 {
        at_work == 0 -> send(to, 'counted(sum, len(lines) - summed))
        else -> receive {
            'ready(w) ->
                if given < len(lines) { send(w, 'job(lines[given])); again(given + 1, summed, at_work, sum) }
                else { send(w, 'stop); again(given, summed, at_work, sum) }
            'sum(x)           -> again(given, summed + 1, at_work, sum + x)
            'ended('finished) -> again(given, summed, at_work - 1, sum)
            'ended('crashed)  -> { watch(start(worker(self)), 'ended); again(given, summed, at_work, sum) }
        }
    }
}

export fn main() receive Report {
    start(total(lines_of(input), self))
    receive { 'counted(sum, bad) -> print(sum, bad) }
}
```

- **A line lost is counted whatever lost it**: the lines less those summed. A bad number, or a worker that died with a line in hand, or one that died with none.
- **A worker's end comes after all it sent**, so when none is at work every sum is in. It is promised here; Erlang's manual promises the order of what one process sends another, and does not say it of the end.
- **There is one answer** whichever worker takes which line, since + commutes.
- **`watch(boss, 'stop)` is what Erlang's `link` is for**, written by who wants it: a worker that should outlive its boss leaves the line out. Both ways round, two processes that watch each other are linked.
- *Without `watch`* a worker that died of what nobody expected said nothing, and the program waited for ever. A clock does not mend it: silence does not tell the dead from the slow.
- *Not bounded*: workers that crash at once are started again for ever. A supervisor of the library counts.

## 3. A server given more than it can do

The same pattern: a worker says when it is free, and the front holds those who are.

```oro
set Answer   = 'page(String) ∪ 'busy
set ToFront  = 'ask(String, Address(Answer)) ∪ 'ready(Address(ToWorker)) ∪ 'ended(Ending)
set ToWorker = 'work(String, Address(Answer))

fn worker(front ∈ Address(ToFront)) () receive ToWorker {
    loop { send(front, 'ready(self)); receive { 'work(path, from) -> { send(from, 'page(read(path))); again() } } }
}

fn front() () receive ToFront {
    var idle := map(200)
    loop i = 0 { i < 200 -> { watch(start(worker(self)), 'ended); again(i + 1) }; else -> () }
    loop n = 0 {
        receive {
            'ready(w) -> { if n < 200 { idle[n] := w; again(n + 1) } else { again(n) } }
            'ended(how) -> { watch(start(worker(self)), 'ended); again(n) }
            'ask(path, from) ->
                if n == 0 { send(from, 'busy); again(0) }
                else {
                    case idle[n - 1] { 'some(w) -> send(w, 'work(path, from)); 'none -> send(from, 'busy) }
                    delete(idle, n - 1)
                    again(n - 1)
                }
        }
    }
}

fn client(path ∈ String, front ∈ Address(ToFront), out ∈ Connection) () receive Answer {
    send(front, 'ask(path, self))
    receive { 'page(text) -> write(out, text); 'busy -> write(out, "try again") }
}
```

- **It mends the first form**, which counted the pages at work. A worker that died sent no `'done` and the count never came down, nor could it be proven to stay above 0. Here nothing is counted but who is free, and `n ≥ 0` is by the `if`.
- *Each connection is a process*, whose messages are answers, so no address has to be turned into another.
- **It mends itself**: a worker that ends is another started. Without `watch` each death cost one, and after two hundred every answer was `'busy`.
- **Who asked the worker that died is not answered**, and cannot watch it, not knowing which had its question. It waits with the clock's message beside it, or is given the worker's address first.

## 4. What was learnt

1. **`start`, `send`, `receive`, `self` and `watch` write all three.** None needs `call`, `run`, `via`, a size, a time, a way to stop another process, or a comparison of addresses. Each had made a program longer.
2. **`self` cannot be spared.** `start` tells the starter; a process that gives its own address must know it. It is an address, and no act.
3. **Nor can `watch`**: a death is told, or §2 waits for ever. Everything else of a death is written with it: a group that ends together, one that is started again, a supervisor.
4. **An address of another set**, where a process asks one that does not know it and hears more than its answer: a small process that passes the answer on, written with the rest. None of these programs met it.

## 5. What is next

Written by hand in Go and in Erlang, the same three, for the measurements of the plan's third item.

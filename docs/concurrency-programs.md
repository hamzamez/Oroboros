# Three concurrent programs, on paper

*2026-12-23, asked for by [ADR 0270](decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md). Nothing here compiles today. This is the second form, at hamza's asking: "only using these 3, receive, send and start, start return the address of the process it started. that is it". The first form had also a `call`, a `via`, a message for a death, and was longer; the two programs it had wrong are §2 and §3.*

`start(f(x))` begins a process that does f(x), and answers its address. `send(a, m)` sends m to a. `receive { … }` takes the process's next message, whose set its header says, `receive M` ([ADR 0272](decisions/0272-what-a-process-takes-is-said-on-its-arrow.md)). `self` is the process's own address.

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
set ToBoss   = 'ready(Address(ToWorker)) ∪ 'sum(Int) ∪ 'bad
set ToWorker = 'job(String) ∪ 'stop
set Report   = 'counted(Int, Nat)

fn worker(boss ∈ Address(ToBoss)) () receive ToWorker {
    loop {
        send(boss, 'ready(self))
        receive {
            'job(line) -> { case parse_int(line) { 'some(x) -> send(boss, 'sum(x)); 'none -> send(boss, 'bad) }; again() }
            'stop      -> ()
        }
    }
}

fn total(lines ∈ Array(String), to ∈ Address(Report)) () receive ToBoss {
    loop i = 0 { i < 8 -> { start(worker(self)); again(i + 1) }; else -> () }
    loop given = 0, stopped = 0, sum = 0, bad = 0 {
        stopped >= 8 -> send(to, 'counted(sum, bad))
        else -> receive {
            'ready(w) ->
                if given < len(lines) { send(w, 'job(lines[given])); again(given + 1, stopped, sum, bad) }
                else { send(w, 'stop); again(given, stopped + 1, sum, bad) }
            'sum(x) -> again(given, stopped, sum + x, bad)
            'bad    -> again(given, stopped, sum, bad + 1)
        }
    }
}

export fn main() receive Report {
    start(total(lines_of(input), self))
    receive { 'counted(sum, bad) -> print(sum, bad) }
}
```

- **It is shorter and says less**: no worker has a number, and nothing counts what is done. A worker's `'sum` comes before its next `'ready`, one sender's messages being in order, so when all eight were told to stop every sum is in.
- **There is one answer** whichever worker takes which line, since + commutes.
- **A bad line is no crash.** It is expected, so the worker says it. The first form let the worker die of it, and needed to be told.
- **What the three words do not do.** A worker that dies of what nobody expected says nothing: `stopped` never reaches eight and the program waits for ever. With three words alone, the boss asks a clock to wake it and takes silence for a death. It then has to number the lines, to know which was lost, and to drop a sum that comes late from a worker that was slow and not dead: silence does not tell the two apart.

## 3. A server given more than it can do

The same pattern: a worker says when it is free, and the front holds those who are.

```oro
set Answer   = 'page(String) ∪ 'busy
set ToFront  = 'ask(String, Address(Answer)) ∪ 'ready(Address(ToWorker))
set ToWorker = 'work(String, Address(Answer))

fn worker(front ∈ Address(ToFront)) () receive ToWorker {
    loop { send(front, 'ready(self)); receive { 'work(path, from) -> { send(from, 'page(read(path))); again() } } }
}

fn front() () receive ToFront {
    var idle := map(200)
    loop i = 0 { i < 200 -> { start(worker(self)); again(i + 1) }; else -> () }
    loop n = 0 {
        receive {
            'ready(w) -> { if n < 200 { idle[n] := w; again(n + 1) } else { again(n) } }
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
- **A death costs a worker**: it is never free again, and the others serve. After two hundred deaths every answer is `'busy`. The server is right, and does not mend itself.

## 4. What was learnt

1. **Three words and `self` write all three.** None needs `call`, `run`, `via`, a size, a time, a way to stop another process, or a comparison of addresses. Each had made a program longer.
2. **`self` cannot be spared.** `start` tells the starter; a process that gives its own address must know it. Its starter could send it, `a = start(room()); send(a, 'you(a))`, and every set would hold that message and every process wait for it first. It is an address, and no act.
3. **One thing cannot be written: knowing that a process died.** Silence is not it (§2). It matters where something is to be put back: a worker's place, a job. The least addition is no word: `start(worker(self), 'died)`, a message of the starter's own set, which it receives when that process ends without finishing. In §2 it is one arm, `'died -> { start(worker(self), 'died); again(given, stopped, sum, bad + 1) }`, and in §3 the same.
   It is what a supervisor is made of.
4. **An address of another set**, where a process asks one that does not know it and hears more than its answer: a small process that passes the answer on, written with the three. None of these programs met it.

For hamza: whether `start` may be given that message; and that a process that dies takes nobody with it, where ADR 0270 has it take its starter when nobody is told.

## 5. What is next

Written by hand in Go and in Erlang, the same three, for the measurements of the plan's third item.

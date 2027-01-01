# 23. State machines

The programs so far computed an answer and stopped. Many programs do not. They wait, something
happens, they change what they remember, and they wait again. Most programs that matter are like
that: a lift, a lock, a bank, a protocol between two computers. This chapter is about writing such a program so that
the compiler can check *what it will never do*, on every run, however long.

It needs no new word of the language. Everything here is chapters [11](data.md), [12](records.md) and [18](claims.md) to 22, used on
one shape of program.

> **A machine is a set of states and a step.** The step is a function from the state now, and what
> happens, to the state next.
>
> **A claim that every step keeps is true for as long as the machine runs.**

Every block below is checked: `go run docs/book/check.go docs/book/machines.md` re-runs it.
Checked 2026-12-23.

---

## 23.1 A state and a step

A turnstile at a station is locked until someone pays. A coin opens it. A push lets one person
through and locks it again. That is the whole machine, and it has two states and two things that
can happen to it:

<!-- file docs/book/code/machines/gate.oro -->
```oro
use io

set Gate = 'locked ∪ 'open
set Event = 'coin ∪ 'push

// one step: where the gate is, what happens, where it is next
fn step(g ∈ Gate, e ∈ Event) (Gate) {
    case g {
        'locked -> case e { 'coin -> 'open; 'push -> 'locked }
        'open -> case e { 'coin -> 'open; 'push -> 'locked }
    }
}

// how many people got through
fn passed(events ∈ Array(Event)) (Int) where len(events) <= 1000 {
    loop i = 0, g = 'locked, n = 0 {
        i >= len(events) -> n
        g == 'open && events[i] == 'push -> again(i + 1, step(g, events[i]), n + 1)
        else -> again(i + 1, step(g, events[i]), n)
    }
}

export fn main() {
    io.print_int(passed(array { 'push, 'coin, 'push, 'push, 'coin, 'coin, 'push }))
}
```

<!-- run go docs/book/code/machines/gate.oro -->
```
2
```

Seven things happened and two people got through. The first push met a locked gate. The second
push followed a coin. The third met a gate that had locked again. Two coins in a row bought one
passage, as they do at a real turnstile.

Read `step` as a table with a row for each state and a column for each event. Each cell says
where the machine goes. Engineers have drawn such tables since the 1950s: George Mealy's paper of
1955, in the Bell System Technical Journal, gave a method for designing circuits from them, and
Edward Moore's of 1956 studied what an observer can learn about such a machine from outside. A
machine whose output depends on the state *and* the event, like `passed` counting a push only at an
open gate, is still called a Mealy machine.

Two things about this program are worth noticing before going on.

**The machine is `step`, and `step` is an ordinary function.** It has no memory. The loop holds
the state, in `g`, and hands it back each time round. So the machine can be run, as here, or
reasoned about, as in the rest of the chapter, and it is the same text.

**A cell left empty is refused.** [Chapter 11](data.md)'s rule that a `case` covers every tag means a state
machine cannot forget a combination:

<!-- file docs/book/code/machines/no-gate.oro -->
```oro
set Gate = 'locked ∪ 'open
set Event = 'coin ∪ 'push

fn step(g ∈ Gate, e ∈ Event) (Gate) {
    case g {
        'locked -> case e { 'coin -> 'open }
        'open -> case e { 'coin -> 'open; 'push -> 'locked }
    }
}

export fn main() (Bool) { step('locked, 'push) == 'locked }
```

<!-- gen go docs/book/code/machines/no-gate.oro -->
```
oro: step, line 5: case on Event is not exhaustive: push is unmatched. Add it a clause, or an `else`
```

"What if someone pushes a locked gate?" is the question whoever wrote this did not ask. In most
languages the program would find out at the station.

---

## 23.2 The states are a set, and the set is a claim

Leslie Lamport's book on specifying systems (2002) opens its examples with a clock that shows
only the hour. It is the smallest machine with a number in it, and it is enough to show the first
thing a compiler can check: that a step never leaves the set of states.

<!-- file docs/book/code/machines/no-hour.oro -->
```oro
set Hour = 1..12

fn next(h ∈ Hour) (Hour) { h + 1 }

export fn after(h ∈ 1..12) (Int) { next(h) }
```

<!-- gen go docs/book/code/machines/no-hour.oro -->
```
oro: next, line 3: the body does not establish 1 <= result && result <= 12; its result is [2, 13]
```

There is no thirteen o'clock. `next` says it takes an `Hour` to an `Hour`, and [chapter 18](claims.md)'s rule is
that a header's result is a claim the compiler proves or refuses. The step after twelve was
forgotten:

<!-- file docs/book/code/machines/hour.oro -->
```oro
use io

set Hour = 1..12

fn next(h ∈ Hour) (Hour) { if h == 12 { 1 } else { h + 1 } }

export fn main() {
    loop h = 10, k = 0 {
        k >= 5 -> ()
        else -> { io.print_int(h); again(next(h), k + 1) }
    }
}
```

<!-- run go docs/book/code/machines/hour.oro -->
```
10
11
12
1
2
```

That one line, `(Hour)`, is already a statement about every run of the clock: start it at any
hour, tick it a million times, and it shows an hour. Nobody ran it a million times. The argument is
two steps long. The clock starts in the set. Every step from inside the set lands inside the set.
So it never leaves.

That argument has a name, **induction**, and [chapter 20](induction.md) used it on numbers. Here it is used on
time. The rest of this chapter is the same argument with stronger claims in place of "is an hour".

---

## 23.3 A choice from outside

In the film *Die Hard with a Vengeance* (1995), John McClane and Zeus Carver stand at a fountain
with a bomb, a 3-gallon jug and a 5-gallon jug. The bomb stops if exactly 4 gallons are put on its
scale. Lamport uses the scene in his course on specifications, and it is a good second machine,
because here the machine does not decide what happens next. The two men do.

The state is two numbers, and there are six things one can do with two jugs and a fountain:

<!-- file docs/book/code/machines/jugs.oro -->
```oro
use io

set Jugs = record { small ∈ 0..3, big ∈ 0..5 }
set Act = 'fill_small ∪ 'fill_big ∪ 'empty_small ∪ 'empty_big ∪ 'small_to_big ∪ 'big_to_small

fn least(a ∈ Int, b ∈ Int) (Int) { if a < b { a } else { b } }

fn step(s ∈ Jugs, a ∈ Act) (Jugs) {
    case a {
        'fill_small -> s with { small : 3 }
        'fill_big -> s with { big : 5 }
        'empty_small -> s with { small : 0 }
        'empty_big -> s with { big : 0 }
        'small_to_big -> { p = least(s.small, 5 - s.big); record { small : s.small - p, big : s.big + p } }
        'big_to_small -> { p = least(s.big, 3 - s.small); record { small : s.small + p, big : s.big - p } }
    }
}

export fn main() {
    plan = array { 'fill_big, 'big_to_small, 'empty_small, 'big_to_small, 'fill_big, 'big_to_small }
    loop i = 0, s = record { small : 0, big : 0 } {
        i >= len(plan) -> ()
        else -> {
            t = step(s, plan[i])
            io.print_line(decimal(t.small) ++ " and " ++ decimal(t.big))
            again(i + 1, t)
        }
    }
}
```

<!-- run go docs/book/code/machines/jugs.oro -->
```
0 and 5
3 and 2
0 and 2
2 and 0
2 and 5
3 and 4
```

Six steps, and the big jug holds 4. `main` plays one plan. But `step` describes *every* plan: it
takes any state and any of the six actions. **A choice the machine does not make is an argument of
its step.** The same holds for a button a person may press, a message that may arrive, or which of
two programs runs next.

Pouring is the only action that needs thought: what moves is the lesser of what the one jug has
and what the other has room for. Get it wrong, and the set of states catches it, as it caught
thirteen o'clock:

<!-- part docs/book/code/machines/no-pour.oro -->
```oro
        'small_to_big -> record { small : 0, big : s.big + s.small }
```

<!-- gen go docs/book/code/machines/no-pour.oro -->
```
oro: step, line 9: the body does not establish that its result is in record { big ∈ 0..5, small ∈ 0..3 }
```

This pour empties the small jug into the big one whether or not it fits. With 3 gallons in the
small and 4 in the big, the big jug would hold 7. The compiler did not try that state. It proved
the correct `step` for all 24 states and all 6 actions at once, by arithmetic on `least`, and could
not prove this one.

---

## 23.4 Something every step keeps

A set of states says where each number may be. The interesting claims say how the numbers stand
*to each other*. A bank with two accounts moves money between them, and whatever else happens,
moving money must not make any:

<!-- file docs/book/code/machines/no-total.oro -->
```oro
set Bank = record { a ∈ 0..1000, b ∈ 0..1000 }

// move money from a to b, and take a fee of one on the way
fn pay(s ∈ Bank, amount ∈ 1..1000) (t ∈ Bank) where s.a + s.b == 1000 ensure t.a + t.b == 1000 {
    if amount <= s.a { record { a : s.a - amount, b : s.b + amount - 1 } } else { s }
}

export fn main() (Int) { pay(record { a : 1000, b : 0 }, 300).b }
```

<!-- gen go docs/book/code/machines/no-total.oro -->
```
oro: pay, line 5: the body does not establish its `ensure`, result.a + result.b == 1000
```

The header is [chapter 19](proofs.md)'s, read in a new way. `where s.a + s.b == 1000` is what is true before
the step. `ensure t.a + t.b == 1000` is the same sentence about the state after it. Together they
say: **if the total was 1000, it still is.** A claim of that shape, the same before and after, is
called an **invariant**. The fee breaks it, and the compiler says so.

Without the fee:

<!-- file docs/book/code/machines/total.oro -->
```oro
use io

set Bank = record { a ∈ 0..1000, b ∈ 0..1000 }

// move money from a to b; a payment that a cannot make changes nothing
fn pay(s ∈ Bank, amount ∈ 1..1000) (t ∈ Bank) where s.a + s.b == 1000 ensure t.a + t.b == 1000 {
    if amount <= s.a { record { a : s.a - amount, b : s.b + amount } } else { s }
}

export fn main() {
    s = pay(pay(record { a : 1000, b : 0 }, 300), 900)
    io.print_int(s.a)
    io.print_int(s.b)
}
```

<!-- run go docs/book/code/machines/total.oro -->
```
700
300
```

The second payment, of 900, was more than `a` had, and changed nothing. Notice what the two sets
of the record could not have said alone: `a ∈ 0..1000` and `b ∈ 0..1000` allow 1000 in each. Only
the invariant knows there is one thousand in the bank and not two.

Robert Floyd gave this method its form in 1967, in a paper called "Assigning meanings to
programs": attach a statement to each point of a program, and show that each step carries the
statement at one point to the statement at the next. His programs were flowcharts and his points
were the arrows. Here the point is "between two steps" and there is one statement for it.

### The first state

An invariant proves nothing about a machine that starts in the wrong place. The other half of the
induction is the first state, and it is checked where the machine is started, by the rule that a
`where` is owed at every call:

<!-- part docs/book/code/machines/no-start.oro -->
```oro
export fn main() {
    io.print_int(pay(record { a : 600, b : 300 }, 100).b)
}
```

<!-- gen go docs/book/code/machines/no-start.oro -->
```
oro: main, line 10: pay's `where` is false at a call: pay requires s.a + s.b == 1000, which is false
```

### A day of payments nobody has seen

`main` above made two payments that the compiler could simply compute. The claim is about every
sequence of payments, so here is a function that takes one from outside:

<!-- file docs/book/code/machines/day.oro -->
```oro
set Bank = record { a ∈ 0..1000, b ∈ 0..1000 }

fn pay(s ∈ Bank, amount ∈ 1..1000) (t ∈ Bank) where s.a + s.b == 1000 ensure t.a + t.b == 1000 {
    if amount <= s.a { record { a : s.a - amount, b : s.b + amount } } else { s }
}

// a day's payments, whatever they are: what is left in a
export fn day(pays ∈ Array(1..1000)) (0..1000) {
    loop i = 0, s = record { a : 1000, b : 0 } {
        i >= len(pays) -> s.a
        else -> again(i + 1, pay(s, pays[i]))
    }
}
```

<!-- gen go docs/book/code/machines/day.oro -->
```go
note: day: 2 of 2 integer operations bounded; 1 of 1 loop(s) proven terminating
…
func MachinesDay(v0 []uint16) int {
    var v5 int = 0
    var v6 int = 1000
    for ; ; v5 = (v5 + 1) {
        if (v5 >= len(v0)) {
            break
        }
        v15 := int(v0[v5])
        var v17 int
        if (v15 <= v6) {
            v17 = (v6 - v15)
        } else {
            v17 = v6
        }
        v6 = v17
        continue
    }
    return v6
}
```

Two things happened that the source does not show.

**The compiler found the loop's invariant itself.** Each trip calls `pay`, and `pay` requires the
total to be 1000. The loop never says it is. [Chapter 18](claims.md) [§18.5](claims.md#where-facts-come-from) showed the compiler looking for a
fact that holds at a loop's start and is kept by each trip; here the fact it needed was written on
`pay`'s own header, on both sides, so it tried that and it held. You may write `invariant s.a +
s.b == 1000` on the loop, and where the fact a loop needs is on no header you will have to.

**Account `b` is gone.** The Go has one number, `v6`, which is `a`. Nothing reads `b`, so nothing
computes it. The invariant was used to prove the program and then, like every claim, it was erased.
A checked machine costs what an unchecked one costs.

---

## 23.5 True, and still not kept

Two programs share a printer, or a file, or a beam of radiation. Only one may use it at a time.
Edsger Dijkstra posed this problem in 1965, in a paper of a single page, and it has been called
*mutual exclusion* since. The stretch of a program that uses the shared thing is its *critical
section*.

It matters outside computer science. Between June 1985 and January 1987 a radiation therapy
machine, the Therac-25, gave six patients massive overdoses. Nancy Leveson and Clark Turner's
investigation (1993) traced accidents to the machine's software: among its faults, one part of the
program could act on settings that another part was still changing, when the operator edited them
quickly. An earlier model had hardware that stopped the beam in such a case. The Therac-25 relied
on the program alone.

Here is the simplest cure, a lock, as a machine. Each of two processes, `a` and `b`, is idle,
waiting, or in its critical section. A process asks; it enters if the lock is free, and takes it;
it leaves, and frees it. Which process moves next is not the machine's choice, so by [§23.3](#a-choice-from-outside) it is an
argument, `who`.

The claim wanted is that the two are never in their critical sections together. Write it as [§23.4](#something-every-step-keeps)
wrote the bank's:

<!-- file docs/book/code/machines/no-lock.oro -->
```oro
set Pc = 'idle ∪ 'waiting ∪ 'critical
set State = record { a ∈ Pc, b ∈ Pc, locked ∈ Bool }
set Turn = 'a_moves ∪ 'b_moves

// one process's move: ask, enter if the lock is free, leave and free it
fn move(pc ∈ Pc, locked ∈ Bool) (Pc, Bool) {
    case pc {
        'idle -> ('waiting, locked)
        'waiting -> if locked { ('waiting, locked) } else { ('critical, true) }
        'critical -> ('idle, false)
    }
}

fn step(s ∈ State, who ∈ Turn) (t ∈ State)
    where !(s.a == 'critical && s.b == 'critical)
    ensure !(t.a == 'critical && t.b == 'critical)
{
    case who {
        'a_moves -> { (pc, l) = move(s.a, s.locked); s with { a : pc, locked : l } }
        'b_moves -> { (pc, l) = move(s.b, s.locked); s with { b : pc, locked : l } }
    }
}

export fn main() (Bool) { step(record { a : 'idle, b : 'idle, locked : false }, 'a_moves).locked }
```

<!-- gen go docs/book/code/machines/no-lock.oro -->
```
oro: step, line 18: the body does not establish its `ensure`, !(result.a == 'critical && result.b == 'critical)
```

Refused. And yet the machine is right: this lock does keep the two apart. What went wrong is in
the question.

The `where` says only "not both inside". The compiler must prove the `ensure` for *every* state
that satisfies it. One such state has `a` inside, `b` waiting, and the lock free. From there `b`
sees a free lock and walks in, and both are inside. The machine can never be in that state, since
whoever is inside holds the lock. But nothing written says so. **The claim is true of every state
the machine reaches, and is not kept by every state that satisfies it.**

This is the usual experience of proving a machine, and its remedy is always the same. Say more.
Write down the fact that made you believe the claim in the first place:

> the lock is taken exactly when someone is inside.

<!-- file docs/book/code/machines/lock.oro -->
```oro
use io

set Pc = 'idle ∪ 'waiting ∪ 'critical
set State = record { a ∈ Pc, b ∈ Pc, locked ∈ Bool }
set Turn = 'a_moves ∪ 'b_moves

// one process's move: ask, enter if the lock is free, leave and free it
fn move(pc ∈ Pc, locked ∈ Bool) (Pc, Bool) {
    case pc {
        'idle -> ('waiting, locked)
        'waiting -> if locked { ('waiting, locked) } else { ('critical, true) }
        'critical -> ('idle, false)
    }
}

fn step(s ∈ State, who ∈ Turn) (t ∈ State)
    where !(s.a == 'critical && s.b == 'critical) && s.locked == (s.a == 'critical || s.b == 'critical)
    ensure !(t.a == 'critical && t.b == 'critical) && t.locked == (t.a == 'critical || t.b == 'critical)
{
    case who {
        'a_moves -> { (pc, l) = move(s.a, s.locked); s with { a : pc, locked : l } }
        'b_moves -> { (pc, l) = move(s.b, s.locked); s with { b : pc, locked : l } }
    }
}

fn name(pc ∈ Pc) (String) { case pc { 'idle -> "idle"; 'waiting -> "waiting"; 'critical -> "critical" } }

export fn main() {
    turns = array { 'a_moves, 'b_moves, 'a_moves, 'b_moves, 'a_moves, 'b_moves, 'b_moves }
    loop i = 0, s = record { a : 'idle, b : 'idle, locked : false } {
        i >= len(turns) -> ()
        else -> {
            t = step(s, turns[i])
            io.print_line(name(t.a) ++ ", " ++ name(t.b))
            again(i + 1, t)
        }
    }
}
```

<!-- run go docs/book/code/machines/lock.oro -->
```
waiting, idle
waiting, waiting
critical, waiting
critical, waiting
idle, waiting
idle, critical
idle, idle
```

Accepted, and the run shows the fourth line doing its work: `b` moved, found the lock taken, and
stayed waiting. The stronger sentence rules out the state that broke the weaker one, and it is
itself kept by every step, so the pair is an invariant. The claim that was wanted is half of it.

The loop in `main` does not state the invariant, and need not. Each trip calls `step`, and `step`
requires it of the state it is given. As with the bank, the compiler takes what `step` requires,
whole, two sentences about three fields, and tries it as the loop's invariant: it holds of the
first state, where both are idle and the lock is free, and `step`'s `ensure` gives it of the next.
So the full argument is there, though you wrote it once: the first state satisfies the invariant,
`step` keeps it, and the loop that runs the machine carries it from one trip to the next. An
`invariant` line is for a fact no header states, as in [§23.7](#every-run-at-once)'s ledger.

### Three bugs

A proof that accepts everything proves nothing, so here are three locks that are wrong. Each
changes one line of the program above.

A process that enters without looking at the lock:

<!-- part docs/book/code/machines/no-enter.oro -->
```oro
        'waiting -> ('critical, true)
```

<!-- gen go docs/book/code/machines/no-enter.oro -->
```
oro: step, line 18: the body does not establish its `ensure`, !(result.a == 'critical && result.b == 'critical)
```

A machine started with someone inside and the lock free:

<!-- part docs/book/code/machines/no-first.oro -->
```oro
export fn main() (Bool) { step(record { a : 'critical, b : 'waiting, locked : false }, 'b_moves).locked }
```

<!-- gen go docs/book/code/machines/no-first.oro -->
```
oro: main, line 24: step's `where` is false at a call: step requires false == (s.a == 'critical || s.b == 'critical), which does not hold
```

The third bug is a process that leaves without freeing the lock. It does not break this
invariant's first half at all: nobody is ever inside together, because after the first visit nobody
is ever inside again. That is a different kind of fault, and the next section's.

---

## 23.6 Nothing gets stuck

"Never both inside" is satisfied by a machine that does nothing. A lock must also let someone
through. The least one can ask is that the machine is never *stuck*: in every state it can be in,
some move changes something. A machine with no such move is in **deadlock**.

That is one more function with a claim. It tries both moves and says whether either changed its
process:

<!-- part docs/book/code/machines/moves.oro -->
```oro
// in every state the invariant allows, somebody can move
fn somebody(s ∈ State) (r ∈ Bool)
    where !(s.a == 'critical && s.b == 'critical) && s.locked == (s.a == 'critical || s.b == 'critical)
    ensure r
{
    (pa, la) = move(s.a, s.locked)
    (pb, lb) = move(s.b, s.locked)
    pa != s.a || pb != s.b
}

export fn main() (Bool) { somebody(record { a : 'idle, b : 'idle, locked : false }) }
```

<!-- gen go docs/book/code/machines/moves.oro -->
```go
…
func MachinesMain() bool {
    return true
}
```

`ensure r` says the answer is always true, and it is proven: wherever the invariant holds, at
least one of the two can move.

Now the process that forgets to free the lock. Its machine has a weaker invariant, since the lock
can be taken with nobody inside, so the `where` is changed to the one that is true of it:

<!-- part docs/book/code/machines/no-release.oro -->
```oro
        'critical -> ('idle, locked)
```

<!-- part docs/book/code/machines/no-release.oro -->
```oro
    where !(s.a == 'critical && s.b == 'critical) && (s.locked || !(s.a == 'critical || s.b == 'critical))
```

<!-- gen go docs/book/code/machines/no-release.oro -->
```
oro: somebody, line 19: the body does not establish its `ensure`, r
```

Both waiting, the lock taken, nobody inside to free it: neither can move, and the claim that
somebody can is refused.

---

## 23.7 Every run at once

So far the argument "it starts true and every step keeps it, so it is always true" has been made
in prose, by this book. [Chapter 20](induction.md) has the means to make it a theorem the compiler checks: a
function of the logic to say what a run *is*, and a theorem to prove something of every run by
induction.

A run of the bank is a table of payments. Account `a` after the first n of them is defined the way
[chapter 20](induction.md) defined a sum: after none, 1000; after n, what one more payment does to what was there
after n − 1.

<!-- file docs/book/code/machines/always.oro -->
```oro
use io

// account a after the first n payments of a behaviour: it starts with 1000, and a payment it cannot make is skipped
fn left(pays ∈ Array(0..1000), n ∈ Nat) (Int) {
    if n == 0 { 1000 } else { if pays[n - 1] <= left(pays, n - 1) { left(pays, n - 1) - pays[n - 1] } else { left(pays, n - 1) } }
}

// in every behaviour, at every step, the account is between 0 and 1000
fn always(pays ∈ Array(0..1000), n ∈ Nat) () where n <= len(pays) ensure 0 <= left(pays, n) && left(pays, n) <= 1000 {
    if n > 0 { assert always(pays, n - 1) }
}

// the program: the same machine, run
fn run(pays ∈ Array(0..1000)) (r ∈ 0..1000) ensure r == left(pays, len(pays)) {
    loop i = 0, a = 1000 invariant 0 <= i && i <= len(pays) && a == left(pays, i) {
        i >= len(pays) -> { assert always(pays, len(pays)); a }
        pays[i] <= a -> again(i + 1, a - pays[i])
        else -> again(i + 1, a)
    }
}

export fn main() { io.print_int(run(array { 300, 900, 200 })) }
```

<!-- run go docs/book/code/machines/always.oro -->
```
500
```

Three things are stated, and each is proven.

- `left` says what the machine does, as mathematics. It is never run.
- `always` says that for **every** table of payments and **every** n, the account is within its
  bounds. The proof is one line: it holds after n steps because it held after n − 1. No table was
  tried. A tool that explores runs one by one could not do this, because there is no longest run.
- `run` is the loop a machine would actually execute, and its `ensure` says it computes exactly
  `left`. So what was proven of the mathematics is proven of the program.

And a claim that is slightly too strong fails where it should, at the very first state:

<!-- part docs/book/code/machines/no-always.oro -->
```oro
fn always(pays ∈ Array(0..1000), n ∈ Nat) () where n <= len(pays) ensure 0 <= left(pays, n) && left(pays, n) < 1000 {
```

<!-- gen go docs/book/code/machines/no-always.oro -->
```
oro: always, line 10: the body does not establish its `ensure`, left(pays, n) < 1000, which does not hold
```

Before anything is paid, the account holds exactly 1000.

---

## 23.8 One machine in place of another

The owner asked for an hour clock, [§23.2](#the-states-are-a-set-and-the-set-is-a-claim)'s. What the engineer built counts the hours since it was
switched on, in one growing number, and computes what to show. Is the thing that was built the
thing that was asked for?

It is if every step of the one, looked at through its face, is a step of the other:

<!-- file docs/book/code/machines/ticks.oro -->
```oro
use io

// what the owner asked for: an hour clock
set Hour = 1..12
fn next(h ∈ Hour) (Hour) { if h == 12 { 1 } else { h + 1 } }

// what was built: a count of the hours since it was started, and what its face shows
fn shown(count ∈ 0..10^9) (Hour) { count % 12 + 1 }

// one tick of the count is one step of the clock
fn tick(count ∈ 0..10^9 - 1) (t ∈ 0..10^9) ensure shown(t) == next(shown(count)) { count + 1 }

export fn main() { io.print_int(shown(tick(tick(10)))) }
```

<!-- run go docs/book/code/machines/ticks.oro -->
```
1
```

`tick`'s `ensure` is the whole statement: showing the count after a tick is the same as showing
it before and then advancing the clock. `shown` is the map from the machine that was built to the
machine that was asked for, and the claim says the map carries steps to steps. A count that
advanced by two would show a clock that skips, and is refused:

<!-- part docs/book/code/machines/no-ticks.oro -->
```oro
fn tick(count ∈ 0..10^9 - 2) (t ∈ 0..10^9) ensure shown(t) == next(shown(count)) { count + 2 }
```

<!-- gen go docs/book/code/machines/no-ticks.oro -->
```
oro: tick, line 11: the body does not establish its `ensure`, shown(t) == next(shown(count))
```

### A step that shows nothing

A real clock counts something faster than hours. Count minutes, and fifty-nine ticks in sixty
leave the face as it was. Demand that every tick advance the hour and the claim is false:

<!-- part docs/book/code/machines/no-minutes.oro -->
```oro
fn tick(minutes ∈ 0..10^9 - 1) (t ∈ 0..10^9)
    ensure shown(t) == next(shown(minutes))
{ minutes + 1 }
```

<!-- gen go docs/book/code/machines/no-minutes.oro -->
```
oro: tick, line 11: the body does not establish its `ensure`, shown(t) == next(shown(minutes))
```

The right statement allows a step of the finer machine to be *no step* of the coarser one:

<!-- file docs/book/code/machines/minutes.oro -->
```oro
use io

set Hour = 1..12
fn next(h ∈ Hour) (Hour) { if h == 12 { 1 } else { h + 1 } }

// a count of minutes: most of its ticks leave the hour where it was
fn shown(minutes ∈ 0..10^9) (Hour) { minutes / 60 % 12 + 1 }

fn tick(minutes ∈ 0..10^9 - 1) (t ∈ 0..10^9)
    ensure shown(t) == shown(minutes) || shown(t) == next(shown(minutes))
{ minutes + 1 }

export fn main() {
    io.print_int(shown(tick(58)))
    io.print_int(shown(tick(59)))
}
```

<!-- run go docs/book/code/machines/minutes.oro -->
```
1
2
```

Minute 58 to 59 leaves the hour at 1, and 59 to 60 moves it to 2. Either the face is unchanged or
it advanced by one hour, on every tick of a billion. Lamport's name for the unchanged case is a
*stuttering* step, and he built his whole method so that a specification always allows them, for
this reason: any machine, looked at closely enough, is made of steps that its description does not
mention.

---

## 23.9 Looking at every state

Back to the fountain. Suppose the plan of [§23.3](#a-choice-from-outside) had not occurred to anyone, and the question were
whether 4 gallons can be measured at all. Try the tool of this chapter: claim the big jug *never*
holds 4, as something every step keeps.

<!-- part docs/book/code/machines/no-never.oro -->
```oro
// the claim that the big jug never holds 4, written as something every step keeps
fn step(s ∈ Jugs, a ∈ Act) (t ∈ Jugs) where s.big != 4 ensure t.big != 4 {
```

<!-- gen go docs/book/code/machines/no-never.oro -->
```
oro: step, line 8: the body does not establish its `ensure`, result.big != 4
```

Refused. But [§23.5](#true-and-still-not-kept) taught what that is worth: a refusal says the claim is *not kept*, which is not
the same as *false*. Some state with something other than 4 in the big jug steps to one with 4.
Whether the machine ever reaches that state, from two empty jugs, the refusal does not say. For the
lock the answer was "no, say more". Here nobody knows what more to say.

There is another way to settle it, and it needs no cleverness. The jugs have 4 × 6 = 24 states.
Look at all of them. Start from the empty jugs; find every state one step away; then every state
one step from those; and stop when a round finds nothing new.

<!-- part docs/book/code/machines/search.oro -->
```oro
fn act(k ∈ 0..5) (Act) {
    case { k == 0 -> 'fill_small; k == 1 -> 'fill_big; k == 2 -> 'empty_small; k == 3 -> 'empty_big; k == 4 -> 'small_to_big; else -> 'big_to_small }
}

// Every state that can be reached from two empty jugs, a round at a time. A state is numbered
// small * 6 + big, and reached[c] is the round that first reached state c, or -1.
// The answer is the fewest steps after which the big jug holds `goal`, or -1 if it never does.
fn fewest(goal ∈ 0..9) (-1..24) {
    var reached := array { -1 : _ ∈ 0..23 }
    reached[0] := 0
    loop depth = 0 {
        depth >= 24 -> -1
        else -> {
            found = loop c = 0, found = false {
                c >= 24 -> found
                reached[c] != depth -> again(c + 1, found)
                else -> {
                    s = record { small : c / 6, big : c % 6 }
                    loop k = 0 {
                        k >= 6 -> ()
                        else -> {
                            n = step(s, act(k))
                            code = n.small * 6 + n.big
                            if reached[code] < 0 { reached[code] := depth + 1 }
                            again(k + 1)
                        }
                    }
                    again(c + 1, found || s.big == goal)
                }
            }
            if found { depth } else { again(depth + 1) }
        }
    }
}

export fn main() {
    io.print_int(fewest(4))
    io.print_int(fewest(2))
    io.print_int(fewest(6))
}
```

<!-- run go docs/book/code/machines/search.oro -->
```
6
2
-1
```

The file's `Jugs`, `Act` and `step` are [§23.3](#a-choice-from-outside)'s, unchanged. The search treats `step` as what it
is, a function, and calls it on every state it has found with every action there is. Four gallons
are six steps away, so the film's plan is as short as any. Two gallons take two steps. Six gallons
never happen, which the set `0..5` could have told us.

So "the big jug never holds 4" is false, with a number to show for it, and "it never holds 6" is
true, because every state the machine can reach was looked at. Nothing was proven by argument.
Everything was checked by visiting.

This is **model checking**. Edmund Clarke and Allen Emerson in the United States, and Jean-Pierre
Queille and Joseph Sifakis in France, came to it independently around 1981, and Clarke, Emerson and
Sifakis received the Turing Award for it in 2007. It finds what people do not. Engineers at Amazon
wrote in 2015 that a model of one of their databases, checked this way, showed a fault in its
replication whose shortest path from the start was 35 steps long. Nobody draws a 35-step path on a
whiteboard.

The two methods of this chapter have opposite strengths:

| | an invariant, proven | every state, visited |
|---|---|---|
| how many states | any number, even without end | as many as fit in memory |
| what you must supply | the invariant, which may take thought | nothing but the machine |
| when the claim is false | "not kept", and no more | the state, and how far away it is |
| when the claim is true | a proof for every size | a result for this size |

They are used together. Search a small machine until the claim survives, then look for the
invariant that makes it true of the large one.

---

## 23.10 The search, while compiling

`search.oro` finds its answer when the program runs. But the machine, the start and the goal are
all in the source. [Chapter 22](notations.md) has the means to ask the question earlier: a notation is computed
while compiling, and may refuse its text.

Put the machine and the search in a module, and give it two notations:

<!-- part docs/book/code/machines/diehard.oro -->
```oro
// steps { 4 }: the fewest steps until the big jug holds 4
pub notation steps(w ∈ String) (Int) { fewest(digit(w)) }

// never { 4 }: the claim that the big jug never holds 4, asked of every state that can be reached
pub notation never(w ∈ String) {
    d = fewest(digit(w))
    if d < 0 { result.'ok(0) } else { result.'err((0, "the big jug holds it after " ++ decimal(d) ++ " steps")) }
}
```

`digit` reads the block's one digit, and the rest of the module is [§23.9](#looking-at-every-state)'s, word for word. A
program uses them like any notation:

<!-- file docs/book/code/machines/plan.oro -->
```oro
use diehard
use io

export fn main() {
    io.print_int(diehard.steps { 4 })
    io.print_int(diehard.never { 6 })
}
```

<!-- gen go docs/book/code/machines/plan.oro -->
```go
…
func MachinesMain() {
    fmt.Println("6")
    fmt.Println("0")
    return
}
```

The whole search ran inside the compiler. What is left is the digit 6 in a string. And a claim
that is false does not print a wrong number at run time. It stops the build:

<!-- file docs/book/code/machines/no-plan.oro -->
```oro
use diehard
use io

export fn main() {
    io.print_int(diehard.never { 4 })
}
```

<!-- gen go docs/book/code/machines/no-plan.oro -->
```
oro: main, line 5: the notation's text is refused at line 5, column 33, `4`: the big jug holds it after 6 steps
```

A model checker, of this one machine, written as a library, whose verdict is a compile error at
the line that made the claim. A program that ships with `diehard.never { 6 }` in it was built by
a compiler that had looked.

---

## 23.11 It gets there

Everything so far has the form "something bad never happens": never thirteen o'clock, never two
inside, never a lost coin. Lamport named these **safety** properties in 1977, and in the same
paper named the other kind: **liveness**, "something good eventually happens". The lift arrives.
The waiting process gets in. The message is delivered. Bowen Alpern and Fred Schneider showed in
1985 that every property of a machine's runs is one of each kind, joined by "and".

The two kinds are proven differently, and this language is much stronger on the first. Here is
what it has for the second. A lift is called from one floor to another:

<!-- file docs/book/code/machines/lift.oro -->
```oro
// a lift at floor `at`, called to floor `to`
fn ride(at ∈ 0..100, to ∈ 0..100) (r ∈ 0..100) ensure r == to {
    up = loop f = at { f < to -> again(f + 1); else -> f }
    loop f = up { f > to -> again(f - 1); else -> f }
}

export fn call(at ∈ 0..100, to ∈ 0..100) (0..100) { ride(at, to) }
```

<!-- gen go docs/book/code/machines/lift.oro -->
```
note: call: 2 of 2 integer operations bounded; 2 of 2 loop(s) proven terminating
…
```

"It gets there" is two facts. `ensure r == to` says that *if* the ride ends, it ends at the right
floor. That is safety, and it is proven or refused like every claim of this chapter. And *2 of 2
loop(s) proven terminating* says the ride ends: [chapter 13](loop.md)'s measure, a whole number that shrinks
each trip and has a floor, here the distance still to go.

Now a lift whose way down goes up:

<!-- part docs/book/code/machines/lost.oro -->
```oro
    loop f = up { f > to -> again(f + 1); else -> f }
```

<!-- gen go docs/book/code/machines/lost.oro -->
```
note: call: 1 operation(s) past every word and the double word, held exactly: f + 1
note: call: 2 operation(s) in arbitrary precision
note: call: 1 of 1 integer operations bounded; 1 of 2 loop(s) proven terminating
…
```

It compiles. `ensure r == to` is still true, for the plain reason that a ride which never ends
never ends at the wrong floor. What changed is the count, *1 of 2*, and a floor number that the
compiler now holds as an integer of any size, because it has no bound. **A loop that is not proven
to end is counted, not refused** ([chapter 13](loop.md) [§13.8](loop.md#does-it-stop)). For a machine, read that count as you would
read a refusal.

That is the whole of what the language says about "eventually" today. It cannot say "if `b` keeps
getting turns, `b` gets in", because that is a statement about an endless run and about a scheduler
being fair, and the language has no way to state either. For the lock of [§23.5](#true-and-still-not-kept) the honest summary
is: proven never to let two in, proven never to be stuck, and not proven to be fair to `b`.

---

## 23.12 What other tools do

| | what you write | how it is checked | is it the program that runs? |
|---|---|---|---|
| Oroboros | the machine, as functions; claims on their headers | invariants proven; a search you write, run while compiling | yes |
| TLA+ (Lamport) | a specification in mathematics: a first state, a step relation, properties in temporal logic | TLC visits every state of a small instance; TLAPS checks written proofs | no: the program is written separately |
| SPIN (Holzmann) | a model in its own language, Promela | visits every state; properties in temporal logic | no |
| Alloy (Jackson) | relations and constraints | a solver searches all instances up to a size | no |
| tests | the program | the runs you thought of | yes |

The tools in the middle of the table are far ahead on what can be *said*: fairness, "eventually",
"until", many processes at once, sets and sequences of any size as a state. This chapter's method
says less. What it has that they do not is the last column. The `step` that was proven is the
`step` in the binary, so there is no second text to drift away from the first.

---

## What to remember

- **A machine is a set of states and a step function.** A loop holds the state and hands it back.
  A choice made from outside, an event, a button, whose turn it is, is an argument of the step.
- **The set of states is a claim** on the step's result, and so is proven for every state and
  every event at once. A `case` must cover every combination.
- **An invariant is a claim written the same way on both sides of a step**: `where` before,
  `ensure` after. With a first state that satisfies it, it holds for as long as the machine runs.
  The loop that runs the machine need not repeat it: the compiler tries what the step requires.
- **A true claim may not be kept.** The compiler proves the step from every state the `where`
  allows, reachable or not. Add the fact that made you believe the claim.
- **Not stuck** is a function that tries every move, with `ensure` that one of them changes
  something.
- **Every run at once**: a function of the logic for the state after n steps, and a theorem by
  induction.
- **One machine stands for another** when a map from its states carries each of its steps to a
  step of the other, or to no step at all.
- **A small machine can be searched whole**, and a notation runs the search while compiling, so a
  false claim is a refusal at its line.
- **Safety is proven or refused. "It ends" is counted.** Nothing is said yet about fairness or
  "eventually" in a run without end.

## Not built yet, and the decisions

Not built, each waiting for a program that needs it:

- **Processes as machines.** Here two processes are two fields of one record and a `who`. A
  process as a thing of the language, with messages and a supervisor that restarts it, is
  [chapter 28](processes.md)'s. Searching every order in which such processes may take their
  steps, as this chapter searches a machine's states, is not built.
- **"Eventually", "until" and fairness**, the statements of temporal logic, and a check of them
  over a finite machine.
- **The state that breaks a claim.** A refused `ensure` names the claim and not a state; a refused
  `where` or index does say where it is false ([chapter 18](claims.md)).
- **A search the compiler writes.** [§23.9](#looking-at-every-state)'s is a program, with the states numbered by hand, and
  nothing checks that it visits them all.
- **Sets and sequences as states**, such as "the messages in flight": a state here has a fixed
  shape, of records, variants, and tables and maps of a stated size.
- **Requiring that a loop ends.** It is counted ([§23.11](#it-gets-there)).

The decisions behind the chapter, each with what was rejected: a header's sets are claims, and a
declared result is decided at its definition
([ADR 0072](../decisions/0072-a-declared-result-is-a-claim-decided-at-its-definition.md)); the
logic is the language's own and its procedures decide what they can
([0049](../decisions/0049-types-are-sets-and-the-logic-never-prints.md),
[0145](../decisions/0145-the-logic-quantified-formulas-over-sets-proven-by-own-procedures.md)); a
notation is computed while compiling
([0251](../decisions/0251-a-notation-is-a-keyword-applied-to-a-block-of-text-while-compiling.md));
and concurrency is typed processes, each a machine of this chapter's kind
([0081](../decisions/0081-concurrency-is-typed-processes.md)), with its reasons in
[concurrency-research](../concurrency-research.md). What the design took from TLA+, and what it
declined, is in [settypes-research](../settypes-research.md) §4.1.

The sources of the chapter's history: G. H. Mealy, "A Method for Synthesizing Sequential
Circuits", *Bell System Technical Journal* 34(5), 1955; E. F. Moore, "Gedanken-experiments on
Sequential Machines", in *Automata Studies*, Princeton, 1956; R. W. Floyd, "Assigning Meanings to
Programs", *Proc. Symposia in Applied Mathematics* 19, 1967; E. W. Dijkstra, "Solution of a Problem
in Concurrent Programming Control", *Communications of the ACM* 8(9), 1965; L. Lamport, "Proving the
Correctness of Multiprocess Programs", 1977, and *Specifying Systems*, 2002; B. Alpern and F. B.
Schneider, "Defining Liveness", *Information Processing Letters* 21(4), 1985; N. G. Leveson and C.
S. Turner, "An Investigation of the Therac-25 Accidents", *IEEE Computer* 26(7), 1993; C. Newcombe
and others, "How Amazon Web Services Uses Formal Methods", *Communications of the ACM* 58(4), 2015.

---

Next: [chapter 24](targets.md), Targets. Where `io.print_line` comes from, and how to describe a host's
function so that the compiler can check what you say about it.

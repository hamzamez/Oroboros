# Processes

Status: **built on Go, the browser and windows** (2026-12-24, [processes](../../gauntlet/results/processes-2026-12-24.md)); on the plain JVM a program of processes is decided and refused as not made into a program. What a process means and what is refused, from [ADR 0270](../decisions/0270-the-world-is-processes-and-a-death-loses-what-it-held.md), [0272](../decisions/0272-what-a-process-takes-is-said-on-its-arrow.md), [0273](../decisions/0273-a-death-is-told-to-who-watches-and-touches-no-one-else.md) and [0267](../decisions/0267-a-function-whose-calls-may-overlap-holds-only-what-is-shared.md).
A line marked † is this document's reading of what those leave unsaid, for hamza to agree to or not; §8 gathers them. The examples are programs: [examples/processes](../../examples/processes/).

## 1. What a program writes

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
    receive { n -> io.print_int(n) }  // 7
}
```

| | is | what it means |
|---|---|---|
| `receive M` | a clause of a header, after the result | the function's own messages are elements of M, which may be a set that the function is given, `fn newest(M, first ∈ M) (M) receive M` ([0334](../decisions/0334-a-function-may-receive-a-set-it-is-given.md)) |
| `receive { p -> e; … }` | an expression, the one new form | the first of the process's messages that a pattern matches, taken out; the others stay as they were |
| `self` | a name the clause binds, in `Address(M)` | the process's own address |
| `start(f(x))` | a function, whose argument is a call not made here; f or x may be a function | a new process that does f(x); its address |
| `send(a, m)` | a function, answers `()` | m goes to the process of a. It never waits, and never fails |
| `send(a, m, ms)` | the same, ms ∈ 0..2^31−1 | m goes to the process of a, to arrive no sooner than in ms thousandths of a second ([0286](../decisions/0286-a-message-may-be-sent-for-later.md)); `send(a, m, 0)` is `send(a, m)` |
| `watch(a, m)` | a function, answers `()` | the caller is sent m when the process of a ends, or at once where it has |
| `Address(M)` | a set | who may be sent an element of M |

The library has two more, written over these: `time.after(ms, a, m)`, which is `send(a, m, ms)`, beside the two clocks a program may read, `time.now()` and `time.unix()`; and `supervise.keep(most, child)`, a process that begins another again where it crashes ([0276](../decisions/0276-a-process-is-begun-with-a-computation-and-a-supervisor-is-a-definition.md)). To wait is a message to oneself and a `receive`.

## 2. Sets

**`Address(M)` is contravariant**: M ⊆ N ⇒ Address(N) ⊆ Address(M). Who takes all of N takes all of M. So an address may be given where fewer messages will be sent.

**A set may name itself through an address, and in no other way.** `set Peer = 'hello(Address(Peer)) ∪ 'bye` is well founded, since an address is a name and is made of none of Peer's elements: under `Address` the equation X = F(X) asks nothing of X. `set T = 'node(T) ∪ 'leaf` is refused, as today.

**What crosses from a process to another is in `Shared`** (0267 item 2): a number, a text, a frozen table, an address, a product or a variant of such, and a host's object whose type is declared so. It is asked of what `start` is given and of what is sent. A `var` is not, nor a buffer.
An address is in `Shared` whatever its M is.

**A number is held in a message as its set says** ([bigmessages](../../gauntlet/results/bigmessages-2026-12-25.md)): one of a set past the machine's word as an integer of any size, whatever each process would choose for it alone, and so is what a process is begun with. A table's numbers are held the same way, by the set of its entries ([widetables](../../gauntlet/results/widetables-2026-12-26.md)).

## 3. What is well formed

Γ ⊢_M e ∈ R: in a function whose clause is `receive M`, e is in R. With no clause the judgement is Γ ⊢ e ∈ R, of no M.

```
  pᵢ patterns of M,  Γ, vars(pᵢ) ⊢_M eᵢ ∈ R          
  ─────────────────────────────────────────          ─────────────────────
  Γ ⊢_M receive { p₁ -> e₁; … } ∈ R                  Γ ⊢_M self ∈ Address(M)

  f ∈ S → R, no clause,  x ∈ S                       f ∈ S → R receive M,  x ∈ S
  ────────────────────────────                       ───────────────────────────
  Γ ⊢_M f(x) ∈ R                                     Γ ⊢_M f(x) ∈ R

  f ∈ S → () receive N,  x ∈ S ∩ Shared              a ∈ Address(N),  m ∈ N ∩ Shared
  ─────────────────────────────────────              ───────────────────────────────
  Γ ⊢_M start(f(x)) ∈ Address(N)                     Γ ⊢_M send(a, m) ∈ ()

  a ∈ Address(N),  m ∈ M  or  m ∈ Ending → M
  ──────────────────────────────────────────         set Ending = 'finished ∪ 'crashed
  Γ ⊢_M watch(a, m) ∈ ()
```

- `start` and `send` stand in any function; `receive`, `self` and `watch` only under a clause, and a call of a function with a clause only under the same one.
- **A process may begin another of itself**, or two each other: `start(f(x))` calls no f, so no definition is in terms of itself there (0276 item 6, `examples/processes/primes.oro`). How many there are is bounded by nothing.
- What `start` is given is **a call**, of a definition whose result is `()`†, or of a function. The arguments are computed by the process that starts it. **A function among them, or called, crosses as what it holds does**: each of those is in `Shared`, and of the set the function hands it to, `fn() { f(x) }` owing x ∈ S where it is started (0276). Its `self` is its writer's; a `receive` in it is refused, and a definition it calls is under the clause of who runs it. A function with no clause may be started: its address is in `Address(∅)`†, so it can be watched and be sent nothing.
- A `receive` need not cover M. A message of M that no `receive` of the process has an arm for is reported by `oro check`†, since it would wait for ever.
- A λ given to a host, and a function whose calls may overlap, are under no clause: a host's thread is no process of the program.

## 4. What it means

A **world** is
- 𝒫, a finite map from names to processes, each the rest of what it has to do and its **waiting** messages, a list;
- ℒ, for each two names p and q the list of what p sent and q has not been given yet;
- 𝒲, a set of (a, w, m): w is to be told m when a ends.

It begins with one process, `main`. One thing happens at a time:

| | from | to |
|---|---|---|
| *compute* | p has a step that is none of the below | p after it. An effect on the outside happens here |
| *start* | p does `start(f(v))` | a new name q, doing f(v), none waiting; p has q |
| *send* | p does `send(q, v)` | v at the end of ℒ(p, q), or nothing where q has ended; p has `()` |
| *later* | p does `send(a, v, ms)`, a the name q | v at the end of a list of its own, ℒ of no process and q, so it arrives at any later step, in order with no message sent for now; ms = 0 is *send*. Of two for later to q the one due first arrives first, and of two due at one moment the one asked for first ([0303](../decisions/0303-of-two-messages-for-later-the-one-due-first-arrives-first.md)). How late one comes is not said: that none comes before its time is the lowering's |
| *outside* | the host runs a function it was given, whose `send`s are of v₁, v₂, … | each vᵢ at the end of a list of that run's own, one for each it sends to. The host may do so at any step, or never ([0287](../decisions/0287-the-outside-is-a-sender.md)), so "nothing can happen" is said only of a program that gives it no such function |
| *arrive* | ℒ(p, q) begins with v, and nothing sent to q before v, by → below, is still on its way | v is taken off it and put at the end of q's waiting |
| *receive* | p does `receive { pᵢ -> eᵢ }` and v is the first waiting that some pᵢ matches | v out of the waiting; p goes on as eᵢ, for the first such i |
| *watch* | p does `watch(q, m)` | (q, p, m) in 𝒲; where q has ended, m's message at the end of ℒ(q, p) instead |
| *end* | p has nothing left, or crashes | p and its waiting out of 𝒫. For each (p, w, m) in 𝒲: m, or m('finished) or m('crashed), at the end of ℒ(p, w) |

**A run** is a sequence of these that is *fair*: what can happen from some moment on for ever does happen. **A program's meaning is the set of its runs**, by what each does on the outside, in order.

A **crash** is an `abandon`, a check that fails under `-checked`, or something the program did not write: the host's, or memory past its share. The last may happen at any step, so it is a transition always there, and no proof assumes it does not come.

What follows of it, and a program may rest on:
1. **Between two processes the order is kept**: ℒ(p, q) is a list.
2. **A message does not overtake what caused it** ([0293](../decisions/0293-a-message-does-not-overtake-what-caused-it.md)). a → b where they are steps of one process and a is before b, or a sends what b receives, and through any chain of these; of two messages to q, the one whose sending is before the other's by → arrives first. Of two senders neither of which wrote because of the other, nothing is said; nor of a message for later or from outside, which no process sends.
3. **A death told comes after all the dead one sent**, being at the end of the same list; and so does what was sent because of it. All that it tells is sent by one step, the *end*: none of it is before another, and what comes of telling one arrives after what it tells another ([0293](../decisions/0293-a-message-does-not-overtake-what-caused-it.md)). So who began a worker again and whoever hears of the new one hear first that the old one died.
4. **Of two messages for later to one process, the one due first arrives first**, however late both are ([0303](../decisions/0303-of-two-messages-for-later-the-one-due-first-arrives-first.md)). Due is the moment of sending and ms after it, and the moments of a run do not go back along →; so where `send(a, m, x)` is before `send(a, n, y)` by → and x ≤ y, m is first in every run. Of one for later and one for now nothing is said.
5. **A message is lost only by the death of who would take it.**
6. **A death touches no one else**: only p leaves 𝒫.
7. **A process alone is a program alone.** What it holds no other reads or writes, so its steps are those of a sequential program whose messages are inputs.

`main`'s end ends the world†: the others stop where they are, and are told nothing. A `main` that crashes ends it with the program's failure.

## 5. What is proven

**A message is an input**: at an arm, what is known of it is what its set says and its pattern, and no more. **What is sent is owed its set**, where it is sent, as an argument is; so `send(room, 'left(k))` with `'left(0..999)` owes 0 ≤ k ≤ 999.

By item 7 of §4 every fact of a process's own state stands across a `receive`: an invariant of its loop is proven as any loop's, and no proof mentions another process. A count that only grows, in a loop that never ends, has no bound: the program keeps it in a set, as `% 1000` does in §1, or claims one above the word.

**What must end is a step**: what a process does from one `receive` to the next. A back edge that a `receive` stands before owes no descent; every other does. A loop may so run for ever, and no process keeps another from its turn for ever.

**What is reported, and refused by nothing**: a message no arm takes; a process nobody watches; two processes that each wait for the other, where the graph of who sends whom shows it; and whether the program has one answer, as `oro check` does today for calls that may overlap.

## 6. On each target

The meaning is one, and **a target's run is one of §4's**. The language promises the set, and no more: two targets, or two runs of one, may differ where the set has more than one answer. A conformance case has one.

So `start`, `send`, `receive`, `watch`, `self` and `Address` are Tier 1. A target's own, Go's `go f()`, a channel, `select`, a browser's `Worker`, are its layer's names, with its meaning, and no part of this.

**How it is held is no part of the meaning** (0270 item 4): how long the waiting list may be, which thread takes a step, whether a table in a message is moved, copied or counted.

**A program may be run in another of its runs** ([0301](../decisions/0301-several-processors-give-one-processors-run.md) item 4, `ir/orders.go`), on Go, the browser and windows. `oro run -order=SEED` takes the one drawn from the seed, the same for a seed on each target; `oro run -orders=N` takes those of seeds 1 to N, says whether two gave two answers, with a seed for each answer and the first line where two differ, and ends with status 1 where they did. `oro build -order=SEED` makes a program that does so, and the variable `ORO_ORDER` of its environment says another seed. Without the flag nothing of this is in what is built.
What is drawn is each choice §4 leaves: which *arrive* comes next, of those it allows, and which process goes on. A process is stopped before each thing it does on the outside, a call of the target's being one thing whatever it is made of, and `main` before its end; to stop it elsewhere would show nothing more ([orders](../../gauntlet/results/orders-2026-12-26.md) §1). Not drawn, though §4 allows it: a crash the program did not write; a message for later before its time, or while others are on their way more than a second before it; two runs of the host's functions in another order than they came. A program that reads a clock or the outside may do otherwise under one seed.
**That N orders give one answer proves nothing of the others.**

## 7. How it is lowered

By default as [0081](../decisions/0081-concurrency-is-typed-processes.md) item 5 has it, one translation for every target, on the IR. With no recursion a process waits at finitely many places, its `receive`s, so it is

```
  Σ = Σ_r (r a receive of it) × (what is live at r)          δ : Σ × M → Σ + 1
```

a record of what is live and a step function, called by a scheduler when a message that matches has come. A list ℒ(p, q) need not be: a scheduler of one thread puts what is sent at once at the end of q's waiting, which is a run where *arrive* follows each *send*.

What waits for nothing but its caller's question is a step under a lock ([kept-research](../kept-research.md) §5); a process whose step waits in a call of the host is a goroutine, or a thread. Which it is, is chosen, reported, and named by no program.

## 8. What the decisions did not say

*All four as recommended (hamza, 2026-12-24). A fifth, what a program does when every process waits and nothing is on its way: it ends with a failure that says so, as built; explained to hamza, the answer awaited.*

1. **When the program ends.** Here: when `main` does. *Recommended*, and Go's. The other is Erlang's, when all have: a program with one process waiting for ever would then never end, and a death nobody watches is the usual way to get one. What must be finished is waited for, by a `receive` in `main`.
2. **What may be started**: a definition whose result is `()`. A result nobody could read is refused, and an answer is a message.
3. **An address nobody may send to**, `Address(∅)`, for a process that takes none. The other is to refuse to start it.
4. **A message that no arm takes** is reported. It could be refused; but a process may take a set because another of its kind does, and leave a part of it.

## 9. Refusals

| program | refused, because |
|---|---|
| `receive` in a function with no clause | nothing says what may come |
| a call of `member(…)`, `receive ToMember`, from a function `receive ToRoom` | what comes to the room would have to be taken by the member |
| `send(room, 'typed("a"))`, `'typed` no element of ToRoom | m ∉ M |
| `send(c, 'add(k))` with k ∈ 0..200 known, `'add(0..100)` | the set is owed |
| `start(count)` | it is given a call, `start(count())` |
| `start(keep(2, fn() { work(c) }))`, c a `var` | the function holds a `var` of the process that starts it |
| `start(keep(2, fn() { receive { … } }))` | those are the messages of who wrote it, and another runs it |
| `start(work(b))`, b a `var` | b is not in `Shared` |
| `start`, `watch` or `send(a, m, ms)` in a function a host keeps or may run at once with others, or in a definition it calls | it runs outside every process, which can only send to one, `send(a, m)` written in the function itself ([0287](../decisions/0287-the-outside-is-a-sender.md)) |
| `set T = 'node(T) ∪ 'leaf` | T is in itself, through no address |
| a loop round a `receive` with, inside it, one that may not end | a step has to end |

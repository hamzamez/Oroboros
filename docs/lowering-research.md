# A process lowered: one loop over the places it can stop

*2026-12-24. How [spec/processes.md](spec/processes.md) §7 is done, on the IR, once for every target. [concurrency-research](concurrency-research.md) §2.2 proved that a process is a step function on a record; it left open how large that function is, what the record is made of, and what a crash costs. This derives them. What is measured is said to be; §8 says what is built.*

## 1. The question

A `receive` may stand anywhere: in the middle of a loop inside a loop. The step function begins there, where the process stopped, and structured code cannot be entered in its middle. The obvious way is to write, for each `receive`, the rest of the program from it, with the loops around it written again. A `receive` in k nested loops is then copied by each of the others, and
[ADR 0081](decisions/0081-concurrency-is-typed-processes.md) names that growth as one of three things that would end the plan.

```
loop i = 0 {
    i < n -> {
        a = receive { 'x(v) -> v }          // stops here
        b = loop j = 0, s = a {
            j < a -> { c = receive { 'y(v) -> v }; again(j + 1, s + c) }      // and here
            else  -> s
        }
        again(i + b)
    }
    else -> ()
}
```

## 2. No code is written twice

Call an **entry** of a process:
1. its beginning;
2. each `receive`;
3. the head of each loop that has a `receive` in it;
4. what follows each `if` or loop that has a `receive` in it, where something does.

**Theorem.** Cut the body at its entries. Each piece is code with no `receive` inside, that ends by going to an entry, by stopping at one that is a `receive`, or by ending the process. Every statement is in exactly one piece.
*Why.* Go through the body from its beginning in order. A statement with no `receive` in it follows the last entry before it in its own region, or is the first of an arm, whose piece is the one the `if` is in. By 3 and 4 a statement after one that may stop is behind an entry of its own. Control reaches a statement of a structured program only through what stands before it in its region or through the head of
its loop, and both are cut. ∎

So the step is one loop with one switch, and the code of each piece is there once:

```
step(row, m):
    at = row's entry
    loop {
        case at {
            head_i(i, n)      -> if i < n { stop at recv_a(i, n) } else { end }
            recv_a(i, n)      -> a = m's; go to head_j(i, n, a, 0, a)
            head_j(i,n,a,j,s) -> if j < a { stop at recv_c(i, n, a, j, s) } else { go to after_j(i, n, s) }
            recv_c(i,n,a,j,s) -> c = m's; go to head_j(i, n, a, j + 1, s + c)
            after_j(i, n, s)  -> go to head_i(i + s, n)
        }
    }
```

**The growth is linear**: a process of R receives and K constructs that hold one has at most 1 + R + 2K entries, each a case. It is Böhm and Jacopini's normal form (1966), taken only where a `receive` asks for it: a loop with none in it stays the loop it was, with its proof and its speed. Ramsey's *Beyond Relooper* (2022) is the converse, control flow made structured.

**What it costs is a turn of the switch at a transition that does not stop.** Two rules remove most:
- **an entry whose piece begins by stopping is that stop**: `loop n = 0 { receive { … } }`, which is nearly every process, has one entry and no transition;
- **an entry with one way in is put where it is gone to**, being then no entry: `after_j` above is an arm of `head_j`.

After both, an entry left has two ways in at least, or is a `receive`.

**It is one function and no continuation is built**, so nothing is allocated by a step. The entries are a closed variant, the one §2.2's defunctionalisation gives.

## 3. The record

**What an entry needs is what is live there.** The record is not the sum of the entries' environments but their union: a slot of each representation for as many values as are live at once.

- Two entries have no value in common in time, so any two names not live at one entry may share a slot: at each entry the slots are given apart, and the number of a representation is the greatest number live at one entry. No graph is coloured.
- **A name live at two entries keeps its slot**, so what a turn does not change is not written. `n` and `i` above are written once.
- A constant, and what is the same in every process of its kind, is in no slot.

With a slot's representation chosen before the pass, it is a value's as it is today; the ranges proven of the names in a slot are joined, and asserted of what is read back, which the judge reads.

**Where the records are.** A kind of process, one definition started, is rows: a table for each representation, a process's slots of it a segment. A row is taken when one is started and given back when it ends. Where a kind is started once, at a place no loop runs again, it has one row, and its slots are variables.

*Measured* ([conc-known](../gauntlet/results/conc-known-2026-12-24.md)): a segment of one table of words is as fast as Go's struct a row, at every size, and a column for each slot is 1.2 to 2 times slower, a line of the cache a slot. This said columns before.

## 4. The address and the message

**`Address(M)` is contravariant, so an address is given where a set with fewer messages is asked, with no conversion.** Then the sender, who knows M, and the receiver, who knows N ⊇ M, must write and read a message alike. So **a message's layout is its constructor's, and no set's**: a constructor has one number in the whole program and its payload's places are its own. A set that is no variant, `Int`, is one unnamed constructor.
This differs from a variant in a variable, whose tags are numbered in its set (ADR 0042).

An address is (row of the table of processes, its generation). A row used again has the next generation, so an address of the dead is known to be one, and what is sent to it is dropped where it is read.

**One queue.** On one thread *arrive* may follow each *send* at once (processes.md §7). The scheduler has one queue of messages, in the order they were sent, not a queue of processes with an inbox each: a run where each message is taken as it comes is fair, and the order between two processes is kept because the order of all is.

**Who has to wait.** A message that comes to a process stopped at a `receive` with no arm for it is put on that process's own list, and looked at again when it stops elsewhere. **A process each of whose `receive`s has an arm for all of M has no such list**, and that is known from its text. Only the others pay.

## 5. A crash of the program's own is no exception

An `abandon`, or a check that fails, in a piece is a statement control does not leave. The step is one function with nothing on a stack above it, so *this process ends, crashed* is said by leaving the step with that answer: **a jump, on every target, windows too**, with no unwinding and nothing to pay where none happens. What it held is in its row and in the names live there, which are released as at any end.

What is left is the **host's**: a panic in a function of Go's library, an exception of the browser's. One catch stands round a turn of the scheduler, and is entered again after one. 1.4 ns a step with none, 1.6 with a catch every 256 steps, 2.8 with one a step ([conc-known](../gauntlet/results/conc-known-2026-12-24.md)).
A target whose host cannot throw has none.

*This answers messages-research §13's line "catching a crash: once for each turn": for the program's own it is nothing.*

## 6. What waits

- **A table in a message** is read by the sender and by who takes it. Where a collector frees it there is nothing to do. On windows it is moved where the sender reads it no more, and else copied, the first form; a count is a later one, if a program is slower for the copy.
- **A `var` table held across a `receive`** is in the row, and taken out of it for the step and put back. The row is one process's, so the buffer has one owner and its stores stay in place. The IR has no operation that takes a buffer out of a table, and needs that one.
- **A host call that waits**, more than one thread, a count at the back edges: after the first form, which is one thread and is right without them. A step in a call of the host holds the others back, which is a run of processes.md §4.

## 7. What it means that nothing can happen

`main` waits, no message is on its way and no other process can take a step. Erlang waits for ever. Go ends the program with "all goroutines are asleep". Here a scheduler of one thread knows it, at an empty queue. **For hamza**: *recommended*, the program ends with a failure that says which processes wait, and where. On the browser an empty queue is the page at rest, and the host's next event is a message.

## 8. In what order it is built

1. **The reader and the judgement**: the clause, `receive`, `self`, `start`, `send`, `watch`, `Address(M)` and the set that names itself through one; processes.md §3 and §9's refusals, each with its fault.
2. **The evaluator stages them to six operations of the IR**, and the decision proves the pieces as they stand, before anything is cut: a `receive`'s result is known by its set, a loop's invariant is a loop's.
3. **The interpreter of the IR** gives §4's meaning for a chosen order, so a program's runs are had before any lowering, and the lowering is tested against them.
4. **The cut** (§2 and §3), after the representations are chosen: a process is then an ordinary function of its row.
5. **The scheduler**, on Go first, then the browser, where both free memory for us; windows after §6's first two.
6. `watch` and the supervisor.

**Built** (2026-12-24, [processes](../gauntlet/results/processes-2026-12-24.md)): 1 to 5 on Go, the browser and windows, and `watch`. As it was built:

- **The scheduler is a function of the IR, and the program's one function** (`ir/schedule.go`): a loop over what was sent, whose body is the pieces, each written once where its entry's number leads. No runtime is linked, and a target gives one module, a table that grows (`proc/vec`: ε, push, at, take, put, size, cut).
- *One queue is two tables*: what is sent in a turn is written to the second, and at the first's end they change places. So nothing is moved to the front, and the order is that of sending.
- *A row is one stride for every kind of process*, the greatest: a table a representation, not a table a kind and a representation. A kind of one row whose slots are variables is not made apart. Both are leads, for a program they slow.
- *What waits for a later `receive`* is in one table for the program, each linked to the next of its process, and those to be told of an end are in the same.
- *A name is never given twice*: a row whose names are all given is no one's again.
- *A buffer kept across a `receive`* is `take`n out of its row, the operation §6 says the IR needs, and put back finished.
- *On windows the growing table is three words on the entry's stack* (`targets/llvm/proc.oro`), read and written where it is used; growing it, the one path seldom taken, is a function of values, which never has their address, so LLVM may keep the three in registers.
- *What is sent is kept*: a table or a text in a message is not given back by who sent it, nor yet by who read it, so on windows a program that sends them for ever grows (§6's move, or a copy, is what is owed).
- **Not built**: the catch of the host's own failures (§5), which end the program; a crash inside a λ given to a host, or in a table's rule; a message no arm takes, reported; a row of the dead holds its texts until it is used again.

**What would show this wrong**: a process whose switch is slower than the goroutine it replaces; a program where most `receive`s leave messages behind; a host whose compiler does badly with a large switch in a loop, which the gauntlet's method would show.

# What a turn, a crash, a message between threads and a server cost, by hand (2026-12-24)

The plan's item 3: what [messages-research](../../docs/messages-research.md) §13 and [lowering-research](../../docs/lowering-research.md) §3 and §5 left to be measured before a pass is written. Go 1.27.5, Erlang's newest emulator installed here, no other job running, two passes each its own process, medians of the second pass; the first agrees within 15% but where said.
The programs are `experiments/concurrency/known/` (`all.sh`) and `experiments/concurrency/rows/rows.go`.

## A crash caught

| a step of a process on a scheduler of ours | ns a step |
|---|---|
| nothing caught | 1.4 |
| one catch a turn of 256 messages | 1.6 |
| of 16 | 1.9 |
| of 1 | 4.1 |
| a catch round every step | 2.8 |

So one catch round a turn, as derived: 0.2 ns a message where a turn is long. It is the host's crash only; the program's own is a jump (lowering-research §5).

## A count at each back edge

A sum over a table 0.23 ns an element, with the count 0.24, its trips counted at once 0.23; a generator 1.38 and 1.37. **No cost seen above the noise.** A long step can be asked to give way, on Go. The loops are two; a loop that Go's compiler turns into vectors is not among them, since it makes none of these.

## A message to another thread

Two schedulers, sessions on one and stores on the other, so every message crosses; messages gathered and handed over under one lock at a turn's end:

| sessions | crossing | one thread | goroutines |
|---|---|---|---|
| 1 | 16,200 ns a question | 12.6 | 550 |
| 100 | 226 | 11.3 | 73 |
| 10,000 | 13 | 15.3 | 66 |

**One question alone across two threads of ours is 30 times a goroutine's**: a thread is put to sleep and woken by the system, where Go hands the goroutine over. With many in flight nothing is left of it, 13 ns, less than one thread's 15. So the first form is one thread; and **where there are more, two processes that wait for each other are kept on one**, which is a rule for the scheduler and not a taste.

## A server that works

1,000 sessions, each question a request's CRC-32 and an addition to a count in one of 64 stores. ns a question:

| request | goroutines | a lock a store, by hand | ours, 1 thread | 2 | 4 | 8 | 16 | Erlang |
|---|---|---|---|---|---|---|---|---|
| none | 76 | **8.8** | 12.5 | 17 | 17 | 18 | 39 | 401 |
| 4 KB | 82 | **24** | 134 | 81 | 45 | 38 | 47 | 419 |
| 64 KB | 298 | 332 | 2,003 | 1,042 | 526 | 402 | **259** | 1,761 |

- **With no work, a step of ours is a sixth of a goroutine's switch** and 1.4 times a lock by hand. More threads only cost.
- **With work, one thread is one thread**: 134 ns is the CRC of 4 KB. Goroutines spread over the cores, so ours has to; on 8 threads it is half of a goroutine's cost and 1.6 times the lock's.
- **The lock by hand wins where nothing has to wait**, by 1.4 to 5.6 times over one thread of ours. A store that only answers is that lock (messages-research §12's theorem), so the pass owes a program that form.
- Erlang is at 400 and 1,760: its CRC is its own library's, so the second is mostly not its scheduler.

## A process's record

A step reads its place and three of eight words and writes two, the processes asked in an order no cache guesses:

| processes | a struct a row | a row a segment of one table of words | a column a slot |
|---|---|---|---|
| 1,000 | 4.8 | 4.9 | 5.6 |
| 10,000 | 5.4 | 5.4 | 6.4 |
| 100,000 | 6.8 | 6.9 | 10.9 |
| 1,000,000 | 12.0 | 12.2 | 24.8 |

**A row, not columns.** lowering-research §3 said "a column for each slot", since the IR has that; at a million it is twice the time, each slot being another line of the cache. **And the row needs no struct**: a segment of one table of words is as fast as Go's struct, and the IR has it today. A table a representation, then, and a row a segment of each: the words of a process in one table, its strings in another.

## What changes

1. lowering-research §3: a row is a segment, a table for each representation, no column a slot.
2. One catch a turn; a count at the back edges costs nothing measured, so a long step need not hold the others.
3. The first scheduler is one thread's. The second has work to win and one thing to be careful of: who waits for whom stays together.
4. The lock for a process that only answers is worth its pass after the first form.

## What failed first

The first timing of the records was of rounds of 5 ms against a clock that steps by half of one or more: it gave minima of 0.00 ns. Rounds are 24 times longer. A pass taken while the full check ran gave 29 ns for a step on one thread, against 12.5: nothing measured beside a check is quoted.

## Paid and bought

Paid: four programs by hand and 60 seconds of a quiet machine. No compiler line, no emitted text, no rule. Bought: four figures that were guesses, and a record's layout changed before it was built. **Not measured**: code size, which has no pass to come from; memory a process, taken from [conc-ring](conc-ring-2026-10-04.md); windows and the browser.

# Processes against programs by hand

Five programs of Oroboros's processes, each beside the same program as a good programmer writes it in Go, in JavaScript and in C. One command builds them all, asks every answer, times whole runs and writes the tables in [processes-byhand-2026-12-27](../results/processes-byhand-2026-12-27.md):

```bash
go run gauntlet/processes/bench.go
```

Run it from the root of the tree, from a terminal in front, with nothing else running. `-smoke` is the same at a hundredth of the size, once, with the document untouched; `-plant` builds one form to answer wrongly, which must be refused; `-rounds N` is 15 without it.

| program | what it does |
|---|---|
| [ping](ping.oro) | two processes, a question and its answer n times, each question made of the answer before |
| [begin](begin.oro) | n processes begun and ended, a thousand at a time, one message each |
| [pool](pool.oro) | n pieces of work given to eight workers, one at a time each |
| [table](table.oro) | n messages that each carry a new table of 1,000 numbers |
| [store](store.oro) | a process that keeps a map of 50,000 keys, asked n times by a hundred others |

The forms by hand, in [hand](hand/):

| | with messages, the program's own shape | the form expected to win |
|---|---|---|
| Go | `channels`: goroutines and channels | `lock`, a mutex (ping, table, store); `slots`, a `WaitGroup` and a place for each answer (begin); `counter`, an atomic counter (pool) |
| JavaScript | `mailbox`: async functions, each at a queue | `calls`, plain functions; `all`, `Promise.all` (begin) |
| C | `queue`: records and steps on one thread's queue | `calls`, plain functions; `threads`, the system's (ping, begin, pool) |

Each takes its size as an argument and prints one number. `lib/arg.oro` reads the size on each host, the browser's from the engine that runs it here.

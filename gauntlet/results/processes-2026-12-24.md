# Programs of processes run

The plan's item 4, stages 4 to 6 of [lowering-research](../../docs/lowering-research.md) §8. A program that says `start`, `send`, `receive`, `self` and `watch` is made into a program of Go, of the browser and of windows, x86_64 and i686. Before, it was decided and refused.

```
$ oro run examples/processes/total.oro
4340 and 20 lines lost
```

A thousand lines, eight workers, ten of whom die at a line and are started again; the sum of what the others read, and how many lines were lost. The three programs of [concurrency-programs](../../docs/concurrency-programs.md) are in `examples/processes/`, whole, one source for every target.

## What it is

**A process is a step function on a record** (concurrency-research §2.2), and a program of them is one loop over the messages in the order they were sent.

1. **The cut** (`ir/cut.go`): a process's body is cut where it begins, at each `receive`, at the head of each loop that holds one, and at what follows a choice or a loop that holds one. A piece with one way to it is written where it is gone to; one that only goes to another is none. What a piece needs is the least fixed point of what is read later, and that is the record.
2. **The scheduler** (`ir/schedule.go`) is a function of the IR like any other, and the verifier asks of it what it asks of any. It links no runtime. A target gives one module of seven operations, a table that grows (`targets/go/proc.oro`, `targets/js/proc.oro`, `targets/llvm/proc.oro`).

What is printed is what one would write:

```go
v125 := ((*v1)[(v35 + 2)])       // whom this one sends to, out of its row
v128 := ((*v19)[(v23 + 2)])      // the message
if (v128 > 0) {
	*v20 = append(*v20, v125, 1, (v128 - 1))
	v21 = (v21 + 1)
	continue
}
```

**What the lowering is held to**: the interpreter of ir/world.go runs a program as [processes.md](../../docs/spec/processes.md) §4 says, by any order; the one function runs one way; and every program of `ir/staged/process_test.go` asks that this way is one of those. Faults planted: a message left and lost, two names in one slot, every entry a piece, a name given to two processes, an address's set forgotten.

## What the programs found

- **An address lost its set** where it was read back out of a table, a map or a loop's variable, and `send` refused it. The set is part of the shape of what holds it, as a variant's is, so it is a leaf of the shape; two sets in one table are refused.
- **`loop { receive { … } }`**, which ADR 0272's first example writes, was refused: a loop asked for a variable and an arm. A body that says `again` in its tail is now the one arm `else`, and a loop may have no variable.
- **A program with no process was scheduled**, any name beginning with `#` taken for a process's operation; a test of `emit` found it before anything was merged.
- **A map typed as a buffer** answered `undefined` on JavaScript, whose printer asks a map by its type. A buffer comes out of its row by an operation of its own, `take`, and keeps its type.
- **A map has no `delete`**, which the room of the paper used. Not built: the room does without, since what is sent to one that has gone is dropped.
- *A map's capacity*, where its keys are in a range of as many: `idle[n] := w` under `n < 20`, `map(20)`, wants `len(idle) < 20` said beside it. It follows from the keys, and the prover does not know it.

**On windows, five faults**, each found by the three programs and none by a construct's test:
- a table of one process stored in another's place, the storage of a table not numbered again where functions are gathered into one;
- **a sum of 4371 where Go says 4340**: a line sent was given back at once by its sender, a call being taken to lend, and the worker read what was written there next. An operation says what it does with what it is given (ADR 0239), and `send` had not said;
- a worker's crash was the program's, `abandon` made the target's own before the cut;
- a message's `Int` had no bound, though `send` refuses what is past the word;
- an address in a map's cell is a number, which the verifier asked to be an address still.

## Measured, roughly

A ring of 1,000 processes, 20 million messages: 6 to 10 ns a message on Go, 6 on windows, 48 on Node, with tests running beside it, so these are the size of it and no more. By hand last night: 8.8 ns for a lock, 76 for goroutines, 401 for Erlang, on a server's question ([conc-known](conc-known-2026-12-24.md)). **Owed**: the same, on a quiet machine, against programs by hand.

## Paid and bought

- **Paid**: 1,800 lines of `ir` (the cut and the scheduler), 110 of `eval`, 25 of declarations; a rule that asks each program's functions whether they hold a process's operation. Compile time: not measured.
- **Emitted text changed**: none of any program without processes, to be shown by the check.
- **Bought**: concurrency, on every target but the plain JVM, from one source.
- **Owed**: on windows a table or a text in a message is never given back, so a server that sends them grows.
- **Not built**: the catch of a host's own failure, which ends the program; a crash inside a λ given to a host; `oro check` on a message no arm takes; equality of addresses.

# A process begins another of itself

2026-12-24, hamza's decision. [ADR 0276](../../docs/decisions/0276-a-process-is-begun-with-a-computation-and-a-supervisor-is-a-definition.md) item 6.

**What was done.** The graph the compiler asks for recursion has an edge from f to g where a run of f calls g; `start(g(x))` computes x and calls no g, so it is no edge. One function of the reader's of what a term computes (`called`, core/reduce.go), read by the rule against recursion and by what
makes a definition the logic's own.

**What shows it.** `examples/processes/primes.oro`: the primes as a chain of processes, each holding one and beginning the next (Hoare 1978, after McIlroy), 62 of them to 300 on Go, the browser, windows and windows32. `TestAProcessBeginsAnotherOfItself`: a chain of 100, two that begin each other, against
the world of the meaning in twenty orders; and refused still, a call of itself beside a start, a call inside what is begun with, and a function larger each time.

**What failed first.** That last one did not end: the compiler refused the thousandth such definition, and a function that calls the last one twice is of 2ⁿ parts by then, five gigabytes before it was stopped. The bound is of the text too, a megabyte in all. It could not be met before, since such a
program was refused as recursion.

## Paid and bought

- **Emitted text, run time, proofs**: of no program that compiled before. `room.oro` gives a member's place back with `remove`.
- **Lines**: 25 of Go. **Refusals changed**: recursion through `start` alone is none.
- **Compile time**: not measured; one question more at each application of the recursion walk.
- **Not bounded**: how many processes there are, as with a `start` in a loop.

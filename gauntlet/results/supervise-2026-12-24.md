# A supervisor is a definition, a clock, and what is known after an arm that ends

2026-12-24, on `sup`. Item 5 of the plan ([ADR 0276](../../docs/decisions/0276-a-process-is-begun-with-a-computation-and-a-supervisor-is-a-definition.md), [0277](../../docs/decisions/0277-to-wait-is-the-identity-and-only-the-clock-tells.md)).

## 1. The supervisor

`lib/supervise.oro`, one function, and `examples/processes/group.oro`: a counter that crashes above twelve and who feeds it, begun together and begun again together. On Go, in Chrome, on Windows and Windows 32: `the sum is 10`, `begun 4 times`.

To write it, `start` had to take a function (`eval/suspend.go`). What was asked beside it: a keeper of keepers; a child that gives its address; one that holds a number, a text, a table; and refused, a `var`, a buffer, a `receive` of its writer's, a call under another clause by the function it is given to.

**What failed first**: a table's set was lost on the way, so the child could not prove what its parent knew; the answer is ADR 0276's item 3. A refusal said `keep's parameter m`, which keep has not; it says `m, held by the function given to keep, is in 0..100`.

## 2. What is known after an arm that ends

The supervisor's count was held in arbitrary precision. In

```oro
if n >= most { abandon("too often") } else { () }
again(n + 1)
```

the compiler knew nothing of n after the choice. It is the plainest way to say what must hold, and it said it in the arm alone; written `else { again(n + 1) }` it was proven.

⊥ followed by k is ⊥ (ADR 0090), so `(if c { ⊥ } else { a }); k` is `if c { ⊥ } else { a; k }`, and k knows what the arm does. The rewrite would nest the rest of a function at every such line. The fact is enough: after the choice the evaluator writes an assumption of the condition, or of its negation, which holds from where it stands
([holds](holds-2026-12-14.md)). The intervals and the prover read it as they read a `where`.

- **What is read by what is not printed is no read.** The condition was then read twice, once by an assumption nobody prints, and the emitted text gave it a name. The printers count the reads of what they print.

`TestWhatIsKnownAfterAnArmThatEnds`: seven programs proven, on three targets; six false ones refused beside them, for their reason (one less than is known; a value made before; `&&` said of both; another table's length; the arm beside it; after the arm it is in). `PlantAfterOneUnknown` refuses the seven, `PlantAfterOneOther` proves a false one.

## 3. The clock

`lib/clock.oro`: `wait` and `later`. `examples/processes/late.oro`: three questions, each with the time its asker will wait, and one answer that is too late. The same on Go, in Chrome, on Windows and Windows 32.

A wait is cut as a `receive` is, and takes the scheduler's own message and no other, so nothing was added to how a process stops or goes on. Those that wait are in a heap written on the IR once for every target (`ir/timers.go`); a target gives a clock, and a wait of its own (`proc/clock`: three lines on Go and in JavaScript, two system calls on Windows).

`TestAProcessWaits`, with a clock that goes on by what is waited: eleven whose times are a permutation go on in their order; what is sent meanwhile stays; in the world either of two comes first, a wait being the identity there. `PlantLastIsSoonest` and `PlantWokenByAny` fail it.

**What failed first**: the library's name for the operation held an underscore, which J reads as a hyphen; the loader did not bring `proc/clock`, which no program names; the realization of Windows' clock divided by the language's `/`, itself a term there.

## Paid and bought

| | |
|---|---|
| bought | a supervisor and a clock, each a file of the library; a process begun with a function; a test of the arguments before the work, whose facts the work then has |
| run time | nothing of a program without processes. Of one with them, a turn asks whether anyone waits, where a wait is written |
| compile time | **not measured**, owed to a quiet machine |
| compiler | 631 lines added and 55 taken out, and 194 of tests |
| library, targets, programs | 178 lines |
| language | two functions, no word |
| emitted text | of 512 sources on three targets, 3 say the same and 150 another thing beside 1,383 that never differed: 85 by LLVM's `samesign` alone, 3 by a digest or an order, 61 shorter by 1 to 103 lines, and one, `net/smoke` on Go, 3 lines longer |
| made less general | nothing |

**The sweep's first run found a fault of this step**: 141 of 512 programs on Windows were longer, by 3,135 lines at most. What is known after a choice was computed there as a truth value nobody read; and at a function's end it stood between the choice and the return, so that Go and the browser wrote a variable where they had written a `return`.
Neither is so now (`TestWhatIsKnownAfterAnArmIsNoCode`, with `PlantTailSaidKept` and `PlantUnreadChoicePrinted`).

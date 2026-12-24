# A supervisor is a definition, and what is known after an arm that ends

2026-12-24, on `sup`. Item 5 of the plan, its first half ([ADR 0276](../../docs/decisions/0276-a-process-is-begun-with-a-computation-and-a-supervisor-is-a-definition.md)).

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

## Paid and bought

LEDGER

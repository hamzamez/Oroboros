# 0321 — A draft runs what is not quickly proven

Date: 2026-12-30
Status: Accepted (hamza, 2026-12-30). Not built: after the loop solver
Follows: [ADR 0232](0232-a-claim-not-proven-is-run-where-it-can-be-under-checked.md), [0019](0019-precision-by-declaration.md), [0079](0079-a-declared-set-is-a-claim-and-the-facts-choose-the-representation.md)

## Context

Shen's types may be turned off, for work that moves fast, and on when the assurance is wanted. hamza asked for the same here.

Shen can turn them off because its values carry their kind while running: what is not checked before is met then. Ours carry nothing. A set chooses how a value is stored, and a proven index has no check left in the code. So a claim here is
proven, or run, or it cannot be left out: believed without either, it is a wrong answer or a write outside a table.

`-checked` already runs what is not proven. It is not what a draft wants, for it seeks every proof first, for as long as without it: a merge sort without its fifth invariant takes 5.6 s with it and 5.1 s without. It also refuses a claim that cannot
be run.

## Decision

1. **`-draft`, asked for on the command line of `run`, `build`, `check` and `gen`.** Without it nothing changes: strict is what a program is held to.
2. **What is quick to prove is proven, and the rest is run.** The search for a proof is given a small share of steps, counted and not timed, so that one program always gives one answer. What it leaves open is run as ADR 0232 runs it, and stops the
   program with the claim's sentence where it is false.
3. **A claim that cannot be run is said, once, as not checked**: one of every integer, one of a function of the logic, a theorem. It is not taken as known by anything after it, so no storage is chosen by it and no check is dropped because of it.
4. **What is seen to be false is refused**, as everywhere.
5. **The compiler ends by saying what a draft owes**: how many claims are run, and which are not checked.

## Why not

- **Sets turned off**, as Shen's types are: the storage and the missing checks rest on them.
- **The claim believed**: then a draft would be faster than the program proven, and wrong where it matters.
- **`-checked` made to do it**: `-checked` is for a program that ships, whose answer is easier to see right than to prove found right. Its reader wants every proof that can be had.
- **A word in the program**, for a definition that is a draft: the claim is the same claim, and the word would have to be taken out again.
- **Time as the limit**: a slower machine would run what a faster one proves.

## Consequences

- A draft may be slower than the program proven, by its checks, and may keep a number in a larger form where a bound was not found.
- It is built after the loops are solved ([solve-research](../solve-research.md)), which decides what is quick.

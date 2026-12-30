# 0321 — A draft runs what is not quickly proven

Date: 2026-12-30
Status: Accepted (hamza, 2026-12-30). Built, [draft](../../gauntlet/results/draft-2026-12-30.md), but for item 2's shorter search, which was measured and taken out (As built)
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
3. **A claim that cannot be run is said, once, as not checked**: one of every integer, one of a function of the logic, a theorem. It is not taken as known by anything after it, so no storage is chosen by it and no check is dropped because of it. **What was proven of it is not proven**: a claim that rests on one left is asked again without it, and named too (the book's finding 417). An exported function's own claim is left as any other's is. Each is named by its function and line.
4. **What is seen to be false is refused**, as everywhere.
5. **The compiler ends by saying what a draft owes**: how many claims are run, and which are not checked.

## As built

- **A draft is the program, where it is proven.** It is compiled first as any program is, and where every claim is proven that is the end of it: the same code, in the same time (292 of the 293 examples; the other is proven, and compiled the second way). Only where one is not is it compiled as `-checked` compiles, what
  the first compile found open known to be. Begun as `-checked`, a large program took twice as long, and four of the corpus were refused that are proven.
- **The proofs are sought as long as ever** (item 2 is not). Stopping the search a step earlier, of ten programs, saved one second of ten in one and half a second in another, and left claims open that take no time to prove. What a draft saves is the second search for one proof, and
  the reason of a refusal, which nobody reads: a merge without its invariant runs after 1.2 s, where its refusal took 5.7.
- **A loop does without the part of its invariant that is left** (item 3): it was taken as known at the loop's head before it was asked, so the program is staged once more without that part.
- **A theorem whose `where` is left says nothing** where it is used, and a call whose `where` is left has its body proven of itself no more: each claim in it is asked at the call.
- **Refused still**: a host's `where`, what a message is, what a function given to another is said to answer. Nothing asks these again where they are relied on.

## Why not

- **The shorter search**, of item 2: above. The question may be long where its facts are many, and it is bounded already, by the work it does ([guardbounds](../../gauntlet/results/guardbounds-2026-12-30.md)).

- **Sets turned off**, as Shen's types are: the storage and the missing checks rest on them.
- **The claim believed**: then a draft would be faster than the program proven, and wrong where it matters.
- **`-checked` made to do it**: `-checked` is for a program that ships, whose answer is easier to see right than to prove found right. Its reader wants every proof that can be had.
- **A word in the program**, for a definition that is a draft: the claim is the same claim, and the word would have to be taken out again.
- **Time as the limit**: a slower machine would run what a faster one proves.

## Consequences

- A draft may be slower than the program proven, by its checks, and may keep a number in a larger form where a bound was not found.

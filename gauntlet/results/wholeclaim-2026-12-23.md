# A claim is tried whole as a loop's invariant

2026-12-23. The book's finding 338: a machine's step takes a state its `where` holds of and ensures the next is one, so the loop that runs it has its invariant written already, in the step's own header. The compiler found it where it is one equation (the bank's `s.a + s.b == 1000`) and not where it is two sentences about three fields (the lock's), which had to be written again at the loop.

**Why.** The candidates of a loop (Houdini, Flanagan and Leino 2001) were each a number's bound, `l ≥ 0` or `l = 0`, taken from the terms of the claims not yet proven. An equation is one. A disjunction, or a truth value's equivalence, is none.

**What.** A claim that is not proven in a loop, of the loop's variables alone, is a candidate as it stands ([ir/invariant.go](../../ir/invariant.go), `claimed`): asked of the first state, and of each next one with it assumed of the last, and dropped where either fails. At most eight, and only where a claim is open, so a program already proven pays nothing. It is the oldest reading of an induction, that what is to be proven is the hypothesis, tried where the search for a stronger one had nothing.

**What failed first.** A claim's argument is often the variable under another name (a range's claim gives it one), and the first version knew it by its name: of `where !s.l || s.a == 2`, the next state was asked of the *new* l and the *old* a. A flag raised as what it says ends was accepted, a false program. The variable is known by its value now, and a claim of anything else made from the state, `i + 1`, is no candidate. The fault is planted.

`TestACalleesWhereIsALoopsInvariant`, with `PlantClaimNotWhole` and `PlantVariableByName`: locks right and wrong, a flag, two numbers.

It is also what a process needs (ADR 0270): its state is a loop's variable, and what a message's handler requires of it is this claim.

**Left**: a claim that is true only with another beside it, neither of them in a header, is still written (`invariant`).

## Paid and bought

| | |
|---|---|
| compile time | the same: a program of 2,709 lines 18.0 s, and 18.2 without |
| run time, code size, emitted text | none of eight programs on four targets, nor of that one |
| proofs | loops whose body calls a machine's step need no `invariant` |
| compiler lines | 125 |
| rule made less general | none |

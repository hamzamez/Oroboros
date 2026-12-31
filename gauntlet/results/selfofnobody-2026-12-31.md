# `self` in a body compiled once, and a request Windows refused

2026-12-31. Two things the merge check of the batch found, the second by ending itself.

## `self` was the address of a process that takes nothing

Since the same day a windows program of 100 statements or more has each definition's body compiled once
([ADR 0325](../../docs/decisions/0325-one-way-of-sharing-a-body.md)). `examples/processes/group.oro` is one, and `oro build` refused it:

> `group's screen: here is Address(∅), but Address(ToScreen) is required here`

A body compiled once is a function of what it is given, and whose process runs it is not among that. `receive` and `watch` said so, a refusal
that has the call written out, where the process is known. `self` did not: with no messages known it answered an address of the empty set, right
for a definition decided alone and wrong here. It now refuses as the other two, and the call is written out.

**Not seen before the check** because the sweeps of the batch compile by `gen`, whose entry is `main` itself. A build's entry calls `main`, which is
then a body like another. So a sweep for a change to how bodies are shared builds too: 225 of the corpus's 437 programs with a `main` compile for
windows, and all 225 build.

**Witness**: `TestABodyKnowsNoProcess`, on windows, windows32 and go, with `eval.PlantSelfOfNobody` the old answer.

## A request that was refused is not memory held

The check ended itself, its processes having "reached 2434.4 GB". Windows adds a request to a job's peak before it refuses it: a program that
asks for 2,400 GB in one piece, is told no and goes on leaves a peak of 2,404.7 GB. A peak past what the machine can commit at all was
never held, so where it is one the guard asks what is held now (`mostHeld`, `cmd/check/memory.go`).

**Witness**: a helper that asks so and goes on, in `TestTheCheckEndsPastItsMemory`, with `PlantRefusedIsHeld`. A first one, in Go, was no
witness: its runtime asks again in smaller pieces and does fill the budget.

## Paid and bought

| | |
|---|---|
| emitted text | the same in all 488 examples on windows (by `gen`) |
| refusals | one program accepted again |
| compiler | 5 lines; the check, 15 |
| language | nothing |
| run time | none |
| compile time | not measured: one comparison at each `self` |

**Not built**: a body of a definition that says `receive M` compiled once under M, which its header states, instead of written out at each call.
**Owed**: which program asks for 2,400 GB; the check no longer minds it.

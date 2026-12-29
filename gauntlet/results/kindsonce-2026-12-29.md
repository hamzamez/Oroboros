# The kinds of what nothing calls are asked once

2026-12-29. A program that writes and reads JSON (a library being tried, not in main yet) took 12 s to `gen` and 41 s to `build`, 38 with everything it had proven in the store.

## What it was

A definition that nothing calls is still asked whether its body takes a value of one kind for another ([ADR 0204](../../docs/decisions/0204-a-line-owes-what-it-says-where-it-says-it.md)). `build` and `run` asked it at the end of *each body compiled apart*, and not of
the whole program. There, whatever is called later is not called yet: so nearly every definition was asked, forty times over, 0.8 s each time. `gen` asked once.

It is asked once now, when the entry is compiled (`eval/entry.go`).

## Measured

One run each, on a machine in use; the second build of each finds its proofs in the store.

| `build -target=go`, second build | before | after |
|---|---:|---:|
| the JSON program | 38.0 s | 8.8 s |
| `examples/lines/weblog.oro` | 2.20 s | 2.15 s |
| `examples/types/infer.oro` | 5.12 s | 5.01 s |
| `examples/io/freq.oro` | 0.96 s | 0.96 s |

**The corpus gains nothing.** Its programs have few bodies apart, or few definitions that wait. What it is worth is to a program that calls much of a library.

## Paid and bought

| | |
|---|---|
| compiler | 12 lines in `eval/entry.go` |
| emitted text, proofs, refusals | none changed: the JSON program is the same binary; `gen`, which the sweep compares, was not touched |
| made less general | nothing |
| witness | `TestTheKindsAreAskedOnce`, with `PlantKindsAtEachBody` |

# A function receives a set that it is given

*2027-01-02. [ADR 0334](../../docs/decisions/0334-a-function-may-receive-a-set-it-is-given.md).*

What was there: a definition at the sets a call gives has them in its `receive` too, since [0272](../../docs/decisions/0272-what-a-process-takes-is-said-on-its-arrow.md) was built. Three things stood before it.

- The check of who may receive, made before any call is staged, read `M` as a set of that name. It now leaves to the call what only the call says, and asks what the call says outright, so a wrong call in a function that nobody calls is refused still.
- A set that `receive` alone names, `fn drain(M, n ∈ 0..100) () receive M`, was no set of the header's.
- `start(echo(Int, …))` began the definition as it is written and not the one at `Int`.

Two messages were mended on the way: it is `main` that is named and not `oro_main`, and what to write is `start(newest(Int, …))` where it was `start(newest(Int)(…))`.

## Checked

`TestAFunctionReceivesTheSetItIsGiven`: six right programs, on Go, the browser and windows among them, and five wrong; `PlantGivenClauseIsItsName` seen.

## Paid and bought

| | |
|---|---|
| bought | a library may hold a function that receives |
| compiler | about 60 lines |
| rules made less general | none |
| compile time, emitted text | none of a program that compiled before: see the sweep in [falseinvariant](falseinvariant-2027-01-02.md) |

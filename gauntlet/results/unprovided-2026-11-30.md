# A host the target has not: 2026-11-30

The book's findings 163 and 162, two refusals that were true and said the wrong thing.

**163.** The browser's counter on Go was told that a function mentions a cell. The scope is checked on the environment, after the
state translation, and the translation reads a call by its declaration; with none, the λ at `addEventListener` is a function
over a cell. "This target cannot do it" is the capability graph's answer (ADR 0002) and comes first: what the translation refuses is
asked whether a name of an imported module is neither a file's nor the target's (`core/unprovided.go`).

**162.** `f ∈ browser.EventListener` at a definition's parameter names a callback's claim, a host declaration's. It is refused with the
arrow it is, `fn(event ∈ browser.Event) ()`, which the parameter takes. Unfolding it there is not built: a program writes the arrow.

**132.** A C string's 0 in `alloc(array { 116, …, 0 })` was unknown at a definition's `where`. alloc(t) is t, extensionally (ADR
0115): the logic reads a let-bound `alloc` of a literal as the literal, and a store makes another version under another name, so
the entry it replaces is not read.

Faults: `core.PlantUnprovidedLast` (`cmd/gen/unprovided_test.go`), `emit.PlantAllocOpaque` (`TestAllocIsItsArgument`, with the 0
absent and the 0 replaced, each refused).

## Paid and bought

| | |
|---|---|
| bought | two refusals that say what to do |
| refusals | the same programs, and one fewer (132) |
| emitted text | none |
| compiler | 80 lines |
